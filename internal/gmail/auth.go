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
		return nil, fmt.Errorf(
			"could not read %q: %w\nPlace your Google OAuth client JSON at this path",
			a.CredentialsPath, err,
		)
	}

	config, err := google.ConfigFromJSON(credentials, ScopeReadOnly)
	if err != nil {
		return nil, fmt.Errorf("invalid Google OAuth credentials: %w", err)
	}

	token, err := loadToken(a.TokenPath)
	if err == nil && token.Valid() {
		return config.Client(ctx, token), nil
	}

	token, err = authorizeWithLocalServer(ctx, config)
	if err != nil {
		return nil, err
	}

	if err := saveToken(a.TokenPath, token); err != nil {
		return nil, fmt.Errorf("could not save token: %w", err)
	}

	return config.Client(ctx, token), nil
}

func authorizeWithLocalServer(ctx context.Context, config *oauth2.Config) (*oauth2.Token, error) {
	const redirectPort = "53682"

	redirectURL := "http://127.0.0.1:" + redirectPort
	config.RedirectURL = redirectURL

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")

		if code == "" {
			http.Error(w, "Missing authorization code", http.StatusBadRequest)
			errCh <- fmt.Errorf("Google did not return an authorization code")
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `
			<html>
				<body style="font-family: sans-serif; text-align: center; padding: 40px;">
					<h1>MailBrief authorized</h1>
					<p>You can close this tab and return to your terminal.</p>
				</body>
			</html>
		`)

		codeCh <- code
	})

	server := &http.Server{
		Addr:    "127.0.0.1:" + redirectPort,
		Handler: mux,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- fmt.Errorf("could not start local OAuth server: %w", err)
		}
	}()

	defer func() {
		_ = server.Shutdown(context.Background())
	}()

	authURL := config.AuthCodeURL(
		"state",
		oauth2.AccessTypeOffline,
		oauth2.ApprovalForce,
	)

	fmt.Println("\nOpening Google authorization page...")
	fmt.Println(authURL)
	fmt.Println("\nIf your browser does not open automatically, copy and paste this URL:")
	fmt.Println(authURL)

	_ = openBrowser(authURL)

	select {
	case code := <-codeCh:
		token, err := config.Exchange(ctx, code)
		if err != nil {
			return nil, fmt.Errorf("could not exchange authorization code: %w", err)
		}

		return token, nil

	case err := <-errCh:
		return nil, err

	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func openBrowser(url string) error {
	return execOpen(url)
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
