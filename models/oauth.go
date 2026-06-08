package models

import "time"

// OAuthConfig holds OAuth2 credential configuration.
type OAuthConfig struct {
	ClientID     string `json:"client_id"     mapstructure:"client_id"     yaml:"client_id"`
	ClientSecret string `json:"client_secret" mapstructure:"client_secret" yaml:"client_secret"`
	RedirectURI  string `json:"redirect_uri"  mapstructure:"redirect_uri"  yaml:"redirect_uri"`
	TokenFile    string `json:"token_file"    mapstructure:"token_file"    yaml:"token_file"`
}

// Scopes returns the required OAuth2 scopes for the application.
func (o *OAuthConfig) Scopes() []string {
	return []string{
		"https://www.googleapis.com/auth/youtube.readonly",
		"https://www.googleapis.com/auth/yt-analytics-monetary.readonly",
	}
}

// Token represents an OAuth2 token stored locally after user authorization.
// Serialized to JSON at the path specified in OAuthConfig.TokenFile.
type Token struct {
	AccessToken  string    `json:"access_token"`
	TokenType    string    `json:"token_type"`
	RefreshToken string    `json:"refresh_token"`
	Expiry       time.Time `json:"expiry"`
}

// IsValid returns true if the access token exists and has not expired.
func (t *Token) IsValid() bool {
	return t.AccessToken != "" && time.Now().Before(t.Expiry)
}
