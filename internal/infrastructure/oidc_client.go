package infrastructure

import (
	"context"
	"fmt"

	"github.com/aplulu/oidc-token-viewer/internal/config"
	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

type OIDCClient interface {
	AuthCodeURL(state string, opts ...oauth2.AuthCodeOption) string
	Exchange(ctx context.Context, code string, opts ...oauth2.AuthCodeOption) (*oauth2.Token, error)
	VerifyIDToken(ctx context.Context, rawIDToken string) (*oidc.IDToken, error)
}

type oidcClient struct {
	provider     *oidc.Provider
	oauth2Config *oauth2.Config
	verifier     *oidc.IDTokenVerifier
}

func NewOIDCClient(ctx context.Context) (OIDCClient, error) {
	provider, err := oidc.NewProvider(ctx, config.OIDCIssuerURL())
	if err != nil {
		return nil, fmt.Errorf("failed to get provider: %w", err)
	}

	oauth2Config := &oauth2.Config{
		ClientID:     config.OIDCClientID(),
		ClientSecret: config.OIDCClientSecret(),
		RedirectURL:  config.OIDCRedirectURL(),
		Endpoint:     provider.Endpoint(),
		Scopes:       config.OIDCScopes(),
	}

	verifier := provider.Verifier(&oidc.Config{ClientID: config.OIDCClientID()})

	return &oidcClient{
		provider:     provider,
		oauth2Config: oauth2Config,
		verifier:     verifier,
	}, nil
}

func (c *oidcClient) AuthCodeURL(state string, opts ...oauth2.AuthCodeOption) string {
	return c.oauth2Config.AuthCodeURL(state, opts...)
}

func (c *oidcClient) Exchange(ctx context.Context, code string, opts ...oauth2.AuthCodeOption) (*oauth2.Token, error) {
	return c.oauth2Config.Exchange(ctx, code, opts...)
}

func (c *oidcClient) VerifyIDToken(ctx context.Context, rawIDToken string) (*oidc.IDToken, error) {
	return c.verifier.Verify(ctx, rawIDToken)
}
