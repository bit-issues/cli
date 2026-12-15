package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/bit-issues/cli/internal/config"
	"github.com/bit-issues/cli/internal/credential"
	clientgo "github.com/bit-issues/client-go"
	restkit "github.com/capcom6/go-restkit"
)

// Logout revokes the stored refresh token and deletes the credentials file.
func Logout(ctx context.Context, cfg config.Config) error {
	record, err := credential.Load()
	if err != nil {
		return fmt.Errorf("%w", err)
	}
	if bindErr := credential.CheckBaseURL(record.BaseURL, cfg.BaseURL); bindErr != nil {
		return fmt.Errorf("%w: re-run auth login", bindErr)
	}

	client, err := clientgo.New(cfg.BaseURL)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidBaseURL, err)
	}

	if revokeErr := client.Logout(ctx, record.Tokens.ClientTokens().RefreshToken); revokeErr != nil &&
		!revokedAlready(revokeErr) {
		return fmt.Errorf("%w: %w", ErrRevokeFailed, revokeErr)
	}

	if deleteErr := credential.Delete(); deleteErr != nil {
		return fmt.Errorf("%w: %w", ErrDeleteFailed, deleteErr)
	}

	return nil
}

func revokedAlready(err error) bool {
	if errors.Is(err, clientgo.ErrSessionExpired) {
		return true
	}

	apiErr, ok := restkit.AsAPIError(err)

	return ok && (apiErr.StatusCode == http.StatusUnauthorized || apiErr.StatusCode == http.StatusForbidden)
}
