package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/joaosantos86/applya-backend/internal/auth"
	"github.com/joaosantos86/applya-backend/internal/github"
	"github.com/joaosantos86/applya-backend/internal/http/response"
	"github.com/joaosantos86/applya-backend/internal/resume"
)

// GitHubRepositories é a fonte de repositórios para a prévia.
type GitHubRepositories interface {
	ListRepositories(context.Context, string) ([]github.Repository, bool, error)
}

type githubPreview struct {
	GitHub    string           `json:"github"`
	Projects  []resume.Project `json:"projects"`
	Skills    []resume.Skill   `json:"skills"`
	Truncated bool             `json:"truncated"`
}

// GitHubImportPreview monta sugestões sem gravar alterações no currículo.
func GitHubImportPreview(source GitHubRepositories, limiter *auth.RateLimiter, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		requestID := chimiddleware.GetReqID(ctx)
		user, ok := auth.UserFromContext(ctx)
		if !ok {
			_ = response.Error(w, http.StatusUnauthorized, response.CodeAuthenticationRequired, "autenticação necessária", requestID)
			return
		}
		if err := limiter.Allow(ctx, "github-import:"+user.ID); err != nil {
			_ = response.Error(w, http.StatusTooManyRequests, response.CodeRateLimited, "aguarde antes de tentar outra importação", requestID)
			return
		}

		username := strings.TrimPrefix(strings.TrimSpace(r.URL.Query().Get("username")), "@")
		repos, truncated, err := source.ListRepositories(ctx, username)
		switch {
		case errors.Is(err, github.ErrInvalidUsername):
			_ = response.Error(w, http.StatusBadRequest, response.CodeValidationFail, "informe um usuário válido do GitHub", requestID)
		case errors.Is(err, github.ErrProfileNotFound):
			_ = response.Error(w, http.StatusNotFound, "github_profile_not_found", "perfil do GitHub não encontrado", requestID)
		case errors.Is(err, github.ErrRateLimited):
			_ = response.Error(w, http.StatusServiceUnavailable, "github_rate_limited", "limite de consultas ao GitHub atingido, tente mais tarde", requestID)
		case err != nil:
			logger.WarnContext(ctx, "consulta ao GitHub falhou", slog.String("request_id", requestID), slog.Any("error", err))
			_ = response.Error(w, http.StatusBadGateway, "github_unavailable", "não foi possível consultar o GitHub", requestID)
		default:
			_ = response.JSON(w, http.StatusOK, buildGitHubPreview(username, repos, truncated))
		}
	}
}

func buildGitHubPreview(username string, repos []github.Repository, truncated bool) githubPreview {
	result := githubPreview{
		GitHub:    "https://github.com/" + username,
		Projects:  []resume.Project{},
		Skills:    []resume.Skill{},
		Truncated: truncated,
	}
	skills := make(map[string]struct{})
	for _, repo := range repos {
		if repo.Private || repo.Fork || repo.Archived {
			continue
		}
		if len(result.Projects) == resume.MaxProjects {
			result.Truncated = true
			break
		}

		id := "github-" + strconv.FormatInt(repo.ID, 10)
		project := resume.Project{
			ID:           id,
			Name:         repo.Name,
			Description:  repo.Description,
			URL:          importURL(repo.Homepage),
			Repository:   repo.URL,
			Technologies: []string{},
			DisplayOrder: len(result.Projects),
		}
		language := strings.TrimSpace(repo.Language)
		if language != "" && utf8.RuneCountInString(language) <= resume.MaxTechnologyLength {
			project.Technologies = append(project.Technologies, language)
			key := strings.ToLower(language)
			if _, exists := skills[key]; !exists {
				skills[key] = struct{}{}
				result.Skills = append(result.Skills, resume.Skill{
					ID:           id,
					Name:         language,
					DisplayOrder: len(result.Skills),
				})
			}
		}
		result.Projects = append(result.Projects, project)
	}
	return result
}

func importURL(raw string) string {
	raw = strings.TrimSpace(raw)
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Hostname() == "" || parsed.User != nil ||
		(parsed.Scheme != "https" && parsed.Scheme != "http") || utf8.RuneCountInString(raw) > resume.MaxURLLength {
		return ""
	}
	return raw
}
