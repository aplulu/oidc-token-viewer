package config

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type config struct {
	// Listen is the listen address.
	Listen string `envconfig:"LISTEN" default:""`
	// Port is the port number.
	Port string `envconfig:"PORT" default:"8080"`

	OIDCIssuerURL    string   `envconfig:"OIDC_ISSUER_URL" required:"true"`
	OIDCClientID     string   `envconfig:"OIDC_CLIENT_ID" required:"true"`
	OIDCClientSecret string   `envconfig:"OIDC_CLIENT_SECRET" required:"true"`
	OIDCRedirectURL  string   `envconfig:"OIDC_REDIRECT_URL" default:"http://localhost:8080/callback"`
	OIDCScopes       []string `envconfig:"OIDC_SCOPES" default:"openid,profile"`
}

var conf config

// LoadConf loads the configuration from the environment variables.
func LoadConf() error {
	if err := envconfig.Process("", &conf); err != nil {
		return fmt.Errorf("config.LoadConf: failed to load config: %w", err)
	}

	return nil
}

// Listen returns the listen address.
func Listen() string {
	return conf.Listen
}

// Port returns the port number.
func Port() string {
	return conf.Port
}

// OIDCIssuerURL returns the OIDC issuer URL.
func OIDCIssuerURL() string {
	return conf.OIDCIssuerURL
}

// OIDCClientID returns the OIDC client ID.
func OIDCClientID() string {
	return conf.OIDCClientID
}

// OIDCClientSecret returns the OIDC client secret.
func OIDCClientSecret() string {
	return conf.OIDCClientSecret
}

// OIDCRedirectURL returns the OIDC redirect URL.
func OIDCRedirectURL() string {
	return conf.OIDCRedirectURL
}

// OIDCScopes returns the list of OIDC scopes.
func OIDCScopes() []string {
	return conf.OIDCScopes
}
