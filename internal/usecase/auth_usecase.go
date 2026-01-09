package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/aplulu/oidc-token-viewer/internal/infrastructure"
)

type TokenResponse struct {
	AccessToken  string                 `json:"access_token"`
	TokenType    string                 `json:"token_type"`
	RefreshToken string                 `json:"refresh_token,omitempty"`
	Expiry       time.Time              `json:"expiry"`
	IDToken      string                 `json:"id_token,omitempty"`
	Claims       map[string]interface{} `json:"claims,omitempty"`
}

type AuthUsecase interface {
	GetLoginURL(state string) string
	ExchangeCode(ctx context.Context, code string) (*TokenResponse, error)
}

type authUsecase struct {
	oidcClient infrastructure.OIDCClient
}

func NewAuthUsecase(oidcClient infrastructure.OIDCClient) AuthUsecase {
	return &authUsecase{
		oidcClient: oidcClient,
	}
}

func (u *authUsecase) GetLoginURL(state string) string {
	return u.oidcClient.AuthCodeURL(state)
}

func (u *authUsecase) ExchangeCode(ctx context.Context, code string) (*TokenResponse, error) {
	oauth2Token, err := u.oidcClient.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code: %w", err)
	}

	rawIDToken, ok := oauth2Token.Extra("id_token").(string)
	var claims map[string]interface{}

	if ok {
		idToken, err := u.oidcClient.VerifyIDToken(ctx, rawIDToken)
		if err != nil {
			return nil, fmt.Errorf("failed to verify ID token: %w", err)
		}

		if err := idToken.Claims(&claims); err != nil {
			return nil, fmt.Errorf("failed to parse claims: %w", err)
		}
	}

	return &TokenResponse{
		AccessToken:  oauth2Token.AccessToken,
		TokenType:    oauth2Token.TokenType,
		RefreshToken: oauth2Token.RefreshToken,
		Expiry:       oauth2Token.Expiry,
		IDToken:      rawIDToken,
		Claims:       claims,
	}, nil
}
