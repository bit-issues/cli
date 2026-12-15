// Package auth boots the client session and owns login/logout persistence.
package auth

import (
	"fmt"
	"time"

	"github.com/bit-issues/cli/internal/config"
	"github.com/bit-issues/cli/internal/credential"
	clientgo "github.com/bit-issues/client-go"
)

// Session is a booted client session plus the save-on-exit hook for rotated
// tokens. Static mode has no save hook.
type Session struct {
	Client     *clientgo.Session
	StaticMode bool
	save       func() error
}

// Save persists rotated tokens. It is a no-op in static mode.
func (s *Session) Save() error {
	if s.save == nil {
		return nil
	}

	return s.save()
}

// Boot constructs the client session using the documented precedence: a static
// BITISSUES_TOKEN wins, otherwise the stored credentials are loaded and bound to
// the configured base URL.
func Boot(cfg config.Config) (*Session, error) {
	if cfg.StaticMode() {
		session, err := clientgo.NewSession(
			cfg.BaseURL,
			clientgo.Tokens{AccessToken: cfg.Token, RefreshToken: ""},
		)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalidBaseURL, err)
		}

		return &Session{Client: session, StaticMode: true, save: nil}, nil
	}

	record, state, err := credential.LoadWithState()
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}
	if bindErr := credential.CheckBaseURL(record.BaseURL, cfg.BaseURL); bindErr != nil {
		return nil, fmt.Errorf("%w: re-run auth login", bindErr)
	}

	session, err := clientgo.NewSession(cfg.BaseURL, record.Tokens.ClientTokens())
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidBaseURL, err)
	}

	baseURL := credential.CanonicalURL(cfg.BaseURL)

	return &Session{
		Client:     session,
		StaticMode: false,
		save: func() error {
			return save(session, record.Profile, state, baseURL)
		},
	}, nil
}

// save writes rotated tokens only when the on-disk file still matches the state
// captured at boot, so a concurrent login is never clobbered.
func save(session *clientgo.Session, profile credential.Profile, state credential.State, baseURL string) error {
	if !state.Matches() {
		return nil
	}

	record := credential.Credentials{
		BaseURL: baseURL,
		Tokens:  credential.TokenPairFrom(session.Tokens()),
		Profile: profile,
		SavedAt: time.Now().UTC(),
	}
	if err := credential.SaveTo(state.Path(), record); err != nil {
		return fmt.Errorf("%w: %w", ErrSaveFailed, err)
	}

	return nil
}
