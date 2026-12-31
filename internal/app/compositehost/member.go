package compositehost

import (
	"errors"
	"fmt"
	"strings"
)

var errTooManyOutbounds = fmt.Errorf("a group may contain at most %d outbounds after expanding addresses, SNIs, ports and routes", MaxOutbounds)

// Selections checks stored choices against the current host before expanding
// them. A nil result without an error means reuse the host's ordinary links.
// The caller expands each pair over the effective ports.
func (m Member) Selections(h HostOptions) ([]Pair, error) {
	m, count, err := m.normalize(h)
	if err != nil {
		return nil, err
	}
	switch m.Mode {
	case ModeInherit:
		return nil, nil
	case ModePairs:
		return m.Pairs, nil
	}
	if len(m.SNIs) == 0 {
		m.SNIs = []string{""}
	}
	pairs := make([]Pair, 0, count/h.OutputsPerSelection())
	for _, address := range m.Addresses {
		for _, sni := range m.SNIs {
			pairs = append(pairs, Pair{Address: address, SNI: sni})
		}
	}
	return pairs, nil
}

// normalize counts the product before allocating selections. The order in
// each list is significant for both round-robin and fallback selection.
func (m Member) normalize(h HostOptions) (Member, int, error) {
	if h.OutputsPerSelection() < 1 || len(h.Addresses) == 0 {
		return Member{}, 0, errors.New("host requires an address and an effective port")
	}
	limit := MaxOutbounds / h.OutputsPerSelection()
	if limit == 0 {
		return Member{}, 0, errTooManyOutbounds
	}
	switch m.Mode {
	case ModeInherit:
		if len(m.Pairs)+len(m.Addresses)+len(m.SNIs) != 0 {
			return Member{}, 0, errors.New("inherit cannot specify pairs, addresses or snis")
		}
		return m, h.OutputsPerSelection(), nil
	case ModePairs:
		if len(m.Pairs) == 0 || len(m.Addresses) != 0 || len(m.SNIs) != 0 {
			return Member{}, 0, errors.New("pairs requires a non-empty pairs list and no addresses or snis lists")
		}
		if len(m.Pairs) > limit {
			return Member{}, 0, errTooManyOutbounds
		}
		pairs := make([]Pair, len(m.Pairs))
		seen := make(map[Pair]struct{}, len(m.Pairs))
		for i, pair := range m.Pairs {
			address, ok := choice(pair.Address, h.Addresses)
			if !ok {
				return Member{}, 0, fmt.Errorf("pairs[%d].address is not a host option", i)
			}
			sni := ""
			if len(h.SNIs) > 0 || pair.SNI != "" {
				sni, ok = choice(pair.SNI, h.SNIs)
				if !ok {
					return Member{}, 0, fmt.Errorf("pairs[%d].sni is not a host option", i)
				}
			}
			pairs[i] = Pair{Address: address, SNI: sni}
			if _, duplicate := seen[pairs[i]]; duplicate {
				return Member{}, 0, fmt.Errorf("pairs[%d] is a duplicate", i)
			}
			seen[pairs[i]] = struct{}{}
		}
		m.Pairs = pairs
		return m, len(pairs) * h.OutputsPerSelection(), nil
	case ModeProduct:
		if len(m.Pairs) > 0 || len(m.Addresses) == 0 {
			return Member{}, 0, errors.New("product requires addresses and cannot specify pairs")
		}
		if (len(m.SNIs) == 0) != (len(h.SNIs) == 0) {
			return Member{}, 0, errors.New("product requires snis exactly when the host has SNI options")
		}
		sniCount := max(1, len(m.SNIs))
		if len(m.Addresses) > limit/sniCount {
			return Member{}, 0, errTooManyOutbounds
		}
		var err error
		m.Addresses, err = choices("addresses", m.Addresses, h.Addresses)
		if err != nil {
			return Member{}, 0, err
		}
		m.SNIs, err = choices("snis", m.SNIs, h.SNIs)
		if err != nil {
			return Member{}, 0, err
		}
		return m, len(m.Addresses) * sniCount * h.OutputsPerSelection(), nil
	default:
		return Member{}, 0, errors.New("mode must be inherit, pairs or product")
	}
}

// Store the host's raw spelling even when the request uses different casing.
// In particular, variable names are case-sensitive during link generation.
func choice(value string, available []string) (string, bool) {
	value = strings.TrimSpace(value)
	for _, v := range available {
		if value != "" && strings.EqualFold(value, v) {
			return v, true
		}
	}
	return "", false
}

func choices(field string, values, available []string) ([]string, error) {
	result := make([]string, len(values))
	seen := make(map[string]struct{}, len(values))
	for i, raw := range values {
		v, ok := choice(raw, available)
		if !ok {
			return nil, fmt.Errorf("%s[%d] is not a host option", field, i)
		}
		if _, duplicate := seen[v]; duplicate {
			return nil, fmt.Errorf("%s[%d] is a duplicate", field, i)
		}
		seen[v] = struct{}{}
		result[i] = v
	}
	return result, nil
}

func (h HostOptions) OutputsPerSelection() int { return h.PortCount * max(1, h.RouteCount) }
