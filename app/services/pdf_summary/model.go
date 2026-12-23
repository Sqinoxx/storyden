package pdf_summary

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/Southclaws/storyden/internal/infrastructure/ai"
)

const largeCooldown = time.Hour

// LargeModel names the larger model for night-time summaries, or is empty when
// none is configured apart from the chat model.
func (s *Service) LargeModel() string {
	if ai.IsDisabled(s.prompter) {
		return ""
	}
	m := s.cfg.LanguageModelBackgroundModel
	if m == "" || m == s.cfg.LanguageModelChatModel {
		return ""
	}
	return m
}

func (s *Service) largeUsable() bool {
	if s.LargeModel() == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.now().Before(s.largeBlockedUntil)
}

func (s *Service) unloadLarge(ctx context.Context) error {
	m := s.LargeModel()
	if m == "" || s.cfg.OpenAIBaseURL == "" {
		return nil
	}
	return ai.UnloadModel(ctx, s.cfg.OpenAIBaseURL, m)
}

func (s *Service) largeFailed(err error) {
	s.mu.Lock()
	s.largeBlockedUntil = s.now().Add(largeCooldown)
	s.mu.Unlock()
	s.logger.Warn("large pdf summary model failed, using the chat model for now",
		slog.String("model", s.LargeModel()),
		slog.Duration("cooldown", largeCooldown),
		slog.String("error", err.Error()))
}

// job is the model choice for one summary. It falls back to the chat model for
// the rest of the job once the larger model fails.
type job struct {
	large bool
}

func ask[T any](ctx context.Context, s *Service, j *job, description, prompt string, schema T, opts ...ai.Option) (*T, error) {
	opts = append([]ai.Option{ai.WithFeature("pdf_summary")}, opts...)
	if j.large {
		large := append(append([]ai.Option{}, opts...), ai.WithBackgroundModel())
		v, err := ai.PromptObject(ctx, s.prompter, description, prompt, schema, large...)
		if err == nil || errors.Is(err, ai.ErrInvalidAnswer) || interrupted(ctx, err) {
			return v, err
		}
		s.largeFailed(err)
		j.large = false
	}
	return ai.PromptObject(ctx, s.prompter, description, prompt, schema, opts...)
}
