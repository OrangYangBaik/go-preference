package utils

import (
	"context"
	"fmt"

	"golang.org/x/oauth2"
)

func RefreshAccessToken(ctx context.Context, config *oauth2.Config, refreshToken string) (*oauth2.Token, error) {
	tok := &oauth2.Token{
		RefreshToken: refreshToken,
	}

	tokenSource := config.TokenSource(ctx, tok)

	newToken, err := tokenSource.Token()
	if err != nil {
		return nil, fmt.Errorf("failed to refresh token: %w", err)
	}

	return newToken, nil
}
