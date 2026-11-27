package github

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestListRepositories(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		username string
		token    string
		status   int
		wantErr  error
	}{
		{"público", "octocat", "", http.StatusOK, nil},
		{"autenticado", "octocat", "test-token", http.StatusOK, nil},
		{"usuário inválido", "octocat/../test", "", 0, ErrInvalidUsername},
		{"perfil inexistente", "octocat", "", http.StatusNotFound, ErrProfileNotFound},
		{"quota", "octocat", "", http.StatusForbidden, ErrRateLimited},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := NewClient(tc.token)
			client.http.Transport = transportFunc(func(req *http.Request) (*http.Response, error) {
				if tc.status == 0 {
					t.Fatal("usuário inválido fez requisição")
				}
				if req.URL.Host != "api.github.com" || req.URL.Path != "/users/octocat/repos" ||
					req.URL.Query().Get("type") != "owner" {
					t.Fatalf("endpoint inesperado: %s", req.URL)
				}
				wantAuthorization := ""
				if tc.token != "" {
					wantAuthorization = "Bearer " + tc.token
				}
				if req.Header.Get("Authorization") != wantAuthorization {
					t.Fatal("cabeçalho Authorization inesperado")
				}
				headers := make(http.Header)
				headers.Set("X-RateLimit-Remaining", "0")
				headers.Set("Link", `<https://api.github.com/page>; rel="next"`)
				return &http.Response{
					StatusCode: tc.status,
					Header:     headers,
					Body:       io.NopCloser(strings.NewReader(`[{"id":1,"name":"demo","language":"Go","homepage":null}]`)),
				}, nil
			})
			repos, more, err := client.ListRepositories(t.Context(), tc.username)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("erro = %v, esperado %v", err, tc.wantErr)
			}
			if err == nil && (!more || len(repos) != 1 || repos[0].Language != "Go") {
				t.Fatalf("resposta inesperada: %v, mais = %v", repos, more)
			}
		})
	}
}
