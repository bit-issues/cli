package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/bit-issues/cli/internal/config"
	"github.com/bit-issues/cli/internal/credential"
	clientgo "github.com/bit-issues/client-go"
)

// Login exchanges the credentials, persists the resulting record and returns it.
func Login(ctx context.Context, cfg config.Config, email, password string) (credential.Credentials, error) {
	client, err := clientgo.New(cfg.BaseURL)
	if err != nil {
		return credential.Credentials{}, fmt.Errorf("%w: %w", ErrInvalidBaseURL, err)
	}

	result, err := client.Login(ctx, email, password)
	if err != nil {
		return credential.Credentials{}, fmt.Errorf("%w", err)
	}

	record := credential.Credentials{
		BaseURL: credential.CanonicalURL(cfg.BaseURL),
		Tokens:  credential.TokenPairFrom(result.Tokens),
		Profile: credential.Profile{
			ID:     result.User.ID,
			Email:  result.User.Email,
			Name:   result.User.Name,
			Role:   result.User.Role,
			Status: result.User.Status,
		},
		SavedAt: time.Now().UTC(),
	}
	if saveErr := credential.Save(record); saveErr != nil {
		return credential.Credentials{}, fmt.Errorf("%w: %w", ErrSaveFailed, saveErr)
	}

	return record, nil
}
