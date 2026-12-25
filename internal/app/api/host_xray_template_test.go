package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
	platformdb "github.com/rebeccapanel/rebecca/internal/platform/db"
)

// Adding one space per comma, as MySQL does, pushes this document over 256 KiB.
func largeHostTemplate() json.RawMessage {
	var b strings.Builder
	b.WriteString(`{"routing":{"rules":[{"domain":[`)
	for i := 0; i < 15200; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `"d%05d.example"`, i)
	}
	b.WriteString(`],"outboundTag":"proxy"}]}}`)
	return json.RawMessage(b.String())
}

func TestHostXrayJSONTemplateSubmissionLimit(t *testing.T) {
	host := hostPayload{Remark: "edge", Address: "edge.example", XrayJSONTemplate: largeHostTemplate()}
	if err := validateHostPayload(host); err != nil {
		t.Fatal(err)
	}
	spaced := strings.ReplaceAll(string(host.XrayJSONTemplate), ",", ", ")
	if len(spaced) <= maxHostXrayJSONTemplateBytes {
		t.Fatal("expected database representation larger than the submission limit")
	}
	host.XrayJSONTemplate = json.RawMessage(spaced)
	var invalid statusError
	if err := validateHostPayload(host); !errors.As(err, &invalid) || invalid.status != http.StatusBadRequest || !strings.Contains(invalid.detail, "256 KiB") {
		t.Fatalf("oversized submission: %v", err)
	}
	if _, err := xrayconfig.ParseHostXrayJSONTemplate(host.XrayJSONTemplate); err != nil {
		t.Fatalf("could not read database representation: %v", err)
	}
	broken := strings.Replace(spaced, `"proxy"`, `"missing"`, 1)
	if _, err := xrayconfig.ParseHostXrayJSONTemplate([]byte(broken)); err == nil || !strings.Contains(err.Error(), "outboundTag") {
		t.Fatalf("stored template must still pass routing validation: %v", err)
	}
}

func TestHostXrayJSONTemplateExternalMySQL(t *testing.T) {
	url := os.Getenv("REBECCA_TEST_DATABASE_URL")
	if !strings.HasPrefix(url, "mysql+") {
		t.Skip("external MySQL or MariaDB is not configured")
	}
	pool, err := platformdb.Open(url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.DB.Close()
	ctx := t.Context()
	tx, err := pool.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	const tag = "test-host-xray-template"
	if err := ensureHostInboundRecordTx(ctx, tx, tag); err != nil {
		t.Fatal(err)
	}
	host := normalizeHostPayload(hostPayload{Remark: "edge", Address: "edge.example", XrayJSONTemplate: largeHostTemplate()})
	if err := validateHostPayload(host); err != nil {
		t.Fatal(err)
	}
	id, err := insertHostTx(ctx, tx, tag, host)
	if err != nil {
		t.Fatal(err)
	}
	host.ID = &id
	for _, update := range []json.RawMessage{nil, json.RawMessage("null"), host.XrayJSONTemplate} {
		host.XrayJSONTemplate = update
		if err := updateHostTx(ctx, tx, tag, host); err != nil {
			t.Fatal(err)
		}
		row, err := scanHostResponse(tx.QueryRowContext(ctx, hostSelectSQL()+" WHERE id = ?", id))
		if err != nil {
			t.Fatal(err)
		}
		if string(update) == "null" {
			if row.XrayJSONTemplate != nil {
				t.Fatal("explicit null did not clear the template")
			}
			continue
		}
		if _, err := xrayconfig.ParseHostXrayJSONTemplate(row.XrayJSONTemplate); err != nil {
			t.Fatalf("cannot read stored template (%d bytes): %v", len(row.XrayJSONTemplate), err)
		}
	}
}
