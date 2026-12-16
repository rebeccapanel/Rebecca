package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func (s Sender) ensureTopics(ctx context.Context, settings Settings, destinations []Destination, req DestinationRequest) []Destination {
	if req.ChatID != nil && *req.ChatID != 0 {
		return destinations
	}
	category := reportCategory(req.Category)
	topic, known := settings.ForumTopics[category]
	title := strings.TrimSpace(topic.Title)
	if !known || title == "" {
		return destinations
	}
	for index, destination := range destinations {
		if destination.ThreadID != nil {
			continue
		}
		forum := false
		switch destination.Source {
		case "logs_chat_id":
			forum = settings.LogsChatIsForum
		case "backup_chat_id":
			forum = settings.BackupChatIsForum
		}
		if !forum {
			continue
		}
		threadID, err := s.createForumTopic(ctx, *settings.APIToken, settings.ProxyURL, destination.ChatID, title)
		if err != nil {
			_ = s.repo.RecordError(ctx, err.Error())
			continue
		}
		topic.TopicID = &threadID
		settings.ForumTopics[category] = topic
		if encoded, err := json.Marshal(settings.ForumTopics); err == nil {
			_, _ = s.repo.UpdateSettings(ctx, map[string]json.RawMessage{"forum_topics": encoded})
		}
		destinations[index].ThreadID = &threadID
	}
	return destinations
}

func (s Sender) createForumTopic(ctx context.Context, token string, proxyURL *string, chatID int64, name string) (int64, error) {
	payload, err := json.Marshal(map[string]any{"chat_id": chatID, "name": name})
	if err != nil {
		return 0, err
	}
	var body []byte
	err = s.withRetry(ctx, proxyURL, func(ctx context.Context, client *http.Client) (*http.Response, error) {
		endpoint := fmt.Sprintf("%s/bot%s/createForumTopic", s.apiBaseURL, strings.TrimSpace(token))
		httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
		if err != nil {
			return nil, err
		}
		httpReq.Header.Set("Content-Type", "application/json")
		res, err := client.Do(httpReq)
		if err != nil {
			return nil, err
		}
		raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
		_ = res.Body.Close()
		body = raw
		res.Body = io.NopCloser(bytes.NewReader(raw))
		return res, nil
	})
	if err != nil {
		return 0, err
	}
	var parsed struct {
		Result struct {
			MessageThreadID int64 `json:"message_thread_id"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil || parsed.Result.MessageThreadID == 0 {
		return 0, fmt.Errorf("telegram createForumTopic returned no topic id")
	}
	return parsed.Result.MessageThreadID, nil
}
