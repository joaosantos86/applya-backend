// Package github consulta repositórios públicos para importação de currículos.
package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var (
	ErrInvalidUsername = errors.New("usuário do GitHub inválido")
	ErrProfileNotFound = errors.New("perfil do GitHub não encontrado")
	ErrRateLimited     = errors.New("limite de consultas do GitHub atingido")
)

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9]+(-[A-Za-z0-9]+)*$`)

// Repository contém os campos usados na prévia de importação.
type Repository struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Homepage    string `json:"homepage"`
	URL         string `json:"html_url"`
	Language    string `json:"language"`
	Fork        bool   `json:"fork"`
	Archived    bool   `json:"archived"`
	Private     bool   `json:"private"`
}

// Client consulta a API REST com credencial opcional.
type Client struct {
	http  *http.Client
	token string
}

// NewClient configura timeout e restringe as consultas ao host oficial.
func NewClient(token string) *Client {
	return &Client{
		token: token,
		http: &http.Client{
			Timeout:       5 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// ListRepositories devolve até 100 repositórios recentes e indica se há outra página.
func (c *Client) ListRepositories(ctx context.Context, username string) ([]Repository, bool, error) {
	if len(username) > 39 || !usernamePattern.MatchString(username) {
		return nil, false, ErrInvalidUsername
	}
	endpoint := "https://api.github.com/users/" + username + "/repos?type=owner&sort=pushed&direction=desc&per_page=100"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "applya-api")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, false, fmt.Errorf("consultar API do GitHub: %w", err)
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusNotFound:
		return nil, false, ErrProfileNotFound
	case resp.StatusCode == http.StatusTooManyRequests,
		resp.StatusCode == http.StatusForbidden && (resp.Header.Get("X-RateLimit-Remaining") == "0" || resp.Header.Get("Retry-After") != ""):
		return nil, false, ErrRateLimited
	case resp.StatusCode != http.StatusOK:
		return nil, false, fmt.Errorf("API do GitHub retornou HTTP %d", resp.StatusCode)
	}

	var repos []Repository
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&repos); err != nil {
		return nil, false, fmt.Errorf("decodificar repositórios do GitHub: %w", err)
	}
	return repos, strings.Contains(resp.Header.Get("Link"), `rel="next"`), nil
}
