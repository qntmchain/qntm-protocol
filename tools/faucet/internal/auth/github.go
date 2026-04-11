// Package auth handles GitHub OAuth for the QNTM testnet faucet.
//
// Flow:
//  1. User clicks "Login with GitHub" on the faucet page
//  2. Browser redirects to GitHub OAuth with our client ID
//  3. User approves → GitHub redirects back with a one-time code
//  4. We exchange the code for an access token (server-side, secret never exposed)
//  5. We call GitHub API to get the user's numeric ID
//  6. Rate limit is per GitHub user ID — not per IP, not per address
//
// The GitHub user ID is stable (doesn't change if they rename their account)
// and requires a real GitHub account (not easy to create thousands of).
package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

const (
	githubAuthURL    = "https://github.com/login/oauth/authorize"
	githubTokenURL   = "https://github.com/login/oauth/access_token"
	githubUserURL    = "https://api.github.com/user"
	requiredScope    = "read:user"
	callbackPath     = "/auth/callback"
)

// GitHubOAuth handles GitHub OAuth authentication.
type GitHubOAuth struct {
	clientID     string
	clientSecret string
	httpClient   *http.Client
}

// GitHubUser holds the fields we care about from the GitHub user API.
type GitHubUser struct {
	ID    int64  `json:"id"`
	Login string `json:"login"`
}

// NewGitHubOAuth creates a GitHubOAuth handler.
func NewGitHubOAuth(clientID, clientSecret string) *GitHubOAuth {
	return &GitHubOAuth{
		clientID:     clientID,
		clientSecret: clientSecret,
		httpClient:   &http.Client{},
	}
}

// AuthURL returns the GitHub OAuth authorization URL.
// The state parameter is a CSRF token that must be verified in the callback.
func (g *GitHubOAuth) AuthURL(state string) string {
	params := url.Values{
		"client_id":    {g.clientID},
		"scope":        {requiredScope},
		"state":        {state},
		"redirect_uri": {callbackPath},
	}
	return githubAuthURL + "?" + params.Encode()
}

// ExchangeCode exchanges a GitHub OAuth callback code for the GitHub user.
// Returns the authenticated GitHub user or an error.
func (g *GitHubOAuth) ExchangeCode(ctx context.Context, code string) (GitHubUser, error) {
	// Step 1: Exchange code for access token.
	token, err := g.getAccessToken(ctx, code)
	if err != nil {
		return GitHubUser{}, fmt.Errorf("auth: exchange code: %w", err)
	}

	// Step 2: Use access token to get user identity.
	user, err := g.getUser(ctx, token)
	if err != nil {
		return GitHubUser{}, fmt.Errorf("auth: get user: %w", err)
	}

	if user.ID == 0 {
		return GitHubUser{}, fmt.Errorf("auth: GitHub returned user ID 0")
	}

	return user, nil
}

func (g *GitHubOAuth) getAccessToken(ctx context.Context, code string) (string, error) {
	params := url.Values{
		"client_id":     {g.clientID},
		"client_secret": {g.clientSecret},
		"code":          {code},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, githubTokenURL,
		strings.NewReader(params.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	if result.Error != "" {
		return "", fmt.Errorf("github: %s", result.Error)
	}
	if result.AccessToken == "" {
		return "", fmt.Errorf("github: empty access token")
	}
	return result.AccessToken, nil
}

func (g *GitHubOAuth) getUser(ctx context.Context, token string) (GitHubUser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, githubUserURL, nil)
	if err != nil {
		return GitHubUser{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return GitHubUser{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return GitHubUser{}, fmt.Errorf("github: user API returned %d", resp.StatusCode)
	}

	var user GitHubUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return GitHubUser{}, err
	}
	return user, nil
}
