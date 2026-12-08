package gmail

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const ScopeReadOnly = "https://www.googleapis.com/auth/gmail.readonly"

type Authenticator struct {
	CredentialsPath string
	TokenPath       string
}

func NewAuthenticator(credentialsPath, tokenPath string) *Authenticator {
	return &Authenticator{
		CredentialsPath: credentialsPath,
		TokenPath:       tokenPath,
	}
}

func (a *Authenticator) Client(ctx context.Context) (*http.Client, error) {
	credentials, err := os.ReadFile(a.CredentialsPath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", a.CredentialsPath, err)
	}

	config, err := google.ConfigFromJSON(credentials, ScopeReadOnly)
	if err != nil {
		return nil, fmt.Errorf("parse OAuth credentials: %w", err)
	}

	token, err := loadToken(a.TokenPath)
	if err == nil {
		return config.Client(ctx, token), nil
	}

	token, err = requestToken(ctx, config)
	if err != nil {
		return nil, err
	}

	if err := saveToken(a.TokenPath, token); err != nil {
		return nil, err
	}

	return config.Client(ctx, token), nil
}

func requestToken(ctx context.Context, config *oauth2.Config) (*oauth2.Token, error) {
	authURL := config.AuthCodeURL("state", oauth2.AccessTypeOffline)

	fmt.Println("Open this URL in your browser:")
	fmt.Println(authURL)
	fmt.Print("Paste the authorization code: ")

	var code string
	if _, err := fmt.Scan(&code); err != nil {
		return nil, fmt.Errorf("read authorization code: %w", err)
	}

	token, err := config.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("exchange authorization code: %w", err)
	}

	return token, nil
}

func loadToken(path string) (*oauth2.Token, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var token oauth2.Token
	if err := json.Unmarshal(data, &token); err != nil {
		return nil, err
	}

	return &token, nil
}

func saveToken(path string, token *oauth2.Token) error {
	data, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o600)
}