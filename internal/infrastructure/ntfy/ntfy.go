package ntfy

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Southclaws/storyden/internal/config"
)

type Priority string

const (
	PriorityDefault Priority = "default"
	PriorityHigh    Priority = "high"
	PriorityUrgent  Priority = "urgent"
)

type Message struct {
	Title    string
	Body     string
	Priority Priority
	Tags     []string
	Click    string
}

type Sender struct {
	url    string
	token  string
	client *http.Client
}

func New(cfg config.Config) *Sender {
	return &Sender{
		url:    strings.TrimSpace(cfg.NtfyURL),
		token:  strings.TrimSpace(cfg.NtfyToken),
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *Sender) Enabled() bool {
	return s.url != ""
}

func (s *Sender) Send(ctx context.Context, m Message) error {
	if !s.Enabled() {
		return nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.url, strings.NewReader(m.Body))
	if err != nil {
		return err
	}

	if m.Title != "" {
		req.Header.Set("Title", m.Title)
	}
	if m.Priority != "" {
		req.Header.Set("Priority", string(m.Priority))
	}
	if len(m.Tags) > 0 {
		req.Header.Set("Tags", strings.Join(m.Tags, ","))
	}
	if m.Click != "" {
		req.Header.Set("Click", m.Click)
	}
	if s.token != "" {
		req.Header.Set("Authorization", "Bearer "+s.token)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("ntfy responded with %s", resp.Status)
	}

	return nil
}
