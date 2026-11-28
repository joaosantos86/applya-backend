// Package settings gerencia as preferências individuais dos usuários.
package settings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Contact struct {
	LinkedIn string `json:"linkedin"`
	GitHub   string `json:"github"`
	Website  string `json:"website"`
}
type Editor struct {
	Autosave           bool    `json:"autosave"`
	WarnUnsavedChanges bool    `json:"warn_unsaved_changes"`
	OpenLastStep       bool    `json:"open_last_step"`
	LastStep           *string `json:"last_step"`
}
type ResumeDefaults struct {
	Language           string  `json:"language"`
	PaperSize          string  `json:"paper_size"`
	Template           string  `json:"template"`
	Contact            Contact `json:"contact"`
	GitHubUsername     string  `json:"github_username"`
	PDFFilenamePattern string  `json:"pdf_filename_pattern"`
}
type Settings struct {
	Editor         Editor         `json:"editor"`
	ResumeDefaults ResumeDefaults `json:"resume_defaults"`
}

func Defaults() Settings {
	return Settings{Editor: Editor{Autosave: true, WarnUnsavedChanges: true}, ResumeDefaults: ResumeDefaults{Language: "pt-BR", PaperSize: "A4", Template: "default", PDFFilenamePattern: "{nome}-Curriculo"}}
}

var ErrValidation = errors.New("preferências inválidas")
var stepPattern = regexp.MustCompile(`^[a-z0-9_-]{1,32}$`)
var githubPattern = regexp.MustCompile(`^[A-Za-z0-9]+(?:-[A-Za-z0-9]+)*$`)
var placeholders = regexp.MustCompile(`\{(?:nome|versao|data)\}`)

// ValidatePatch valida o JSON parcial sem aceitar campos ou tipos desconhecidos.
func ValidatePatch(raw json.RawMessage) (map[string]any, error) {
	var patch map[string]any
	if json.Unmarshal(raw, &patch) != nil || patch == nil {
		return nil, ErrValidation
	}
	for group, value := range patch {
		obj, ok := value.(map[string]any)
		if !ok {
			return nil, ErrValidation
		}
		switch group {
		case "editor":
			for k, v := range obj {
				switch k {
				case "autosave", "warn_unsaved_changes", "open_last_step":
					if _, ok := v.(bool); !ok {
						return nil, ErrValidation
					}
				case "last_step":
					if v != nil {
						s, ok := v.(string)
						if !ok || !stepPattern.MatchString(s) {
							return nil, ErrValidation
						}
					}
				default:
					return nil, ErrValidation
				}
			}
		case "resume_defaults":
			for k, v := range obj {
				if k == "contact" {
					contacts, ok := v.(map[string]any)
					if !ok {
						return nil, ErrValidation
					}
					for key, val := range contacts {
						s, ok := val.(string)
						if !ok || (key != "linkedin" && key != "github" && key != "website") || !validURL(s) {
							return nil, ErrValidation
						}
					}
					continue
				}
				s, ok := v.(string)
				if !ok {
					return nil, ErrValidation
				}
				switch k {
				case "language":
					if s != "pt-BR" && s != "en" {
						return nil, ErrValidation
					}
				case "paper_size":
					if s != "A4" && s != "Letter" {
						return nil, ErrValidation
					}
				case "template":
					if s != "default" {
						return nil, ErrValidation
					}
				case "github_username":
					if s != "" && (len(s) > 39 || !githubPattern.MatchString(s)) {
						return nil, ErrValidation
					}
				case "pdf_filename_pattern":
					if !validPattern(s) {
						return nil, ErrValidation
					}
				default:
					return nil, ErrValidation
				}
			}
		default:
			return nil, ErrValidation
		}
	}
	return patch, nil
}
func validURL(s string) bool {
	if s == "" {
		return true
	}
	if len(s) > 2048 || strings.ContainsFunc(s, unicode.IsControl) {
		return false
	}
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && u.User == nil
}
func validPattern(s string) bool {
	if utf8.RuneCountInString(s) > 100 || strings.ContainsAny(s, `/\`) || strings.Contains(s, "..") || strings.ContainsRune(s, '.') || strings.ContainsFunc(s, unicode.IsControl) {
		return false
	}
	rest := placeholders.ReplaceAllString(s, "")
	return !strings.ContainsAny(rest, "{}")
}
func merge(dst, patch map[string]any) {
	for k, v := range patch {
		if sub, ok := v.(map[string]any); ok {
			old, ok := dst[k].(map[string]any)
			if !ok {
				old = map[string]any{}
				dst[k] = old
			}
			merge(old, sub)
		} else {
			dst[k] = v
		}
	}
}
func decode(raw []byte) (Settings, error) {
	result := Defaults()
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &result); err != nil {
			return Settings{}, err
		}
	}
	return result, nil
}

type Store struct{ pool *pgxpool.Pool }

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }
func (s *Store) Get(ctx context.Context, id string) (Settings, error) {
	var raw []byte
	err := s.pool.QueryRow(ctx, `SELECT data FROM user_settings WHERE user_id=$1::text::uuid`, id).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return Defaults(), nil
	}
	if err != nil {
		return Settings{}, fmt.Errorf("ler preferências: %w", err)
	}
	return decode(raw)
}
func (s *Store) Patch(ctx context.Context, id string, patch map[string]any) (Settings, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Settings{}, err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `INSERT INTO user_settings(user_id) VALUES($1::text::uuid) ON CONFLICT DO NOTHING`, id); err != nil {
		return Settings{}, err
	}
	var raw []byte
	if err = tx.QueryRow(ctx, `SELECT data FROM user_settings WHERE user_id=$1::text::uuid FOR UPDATE`, id).Scan(&raw); err != nil {
		return Settings{}, err
	}
	var stored map[string]any
	if err = json.Unmarshal(raw, &stored); err != nil {
		return Settings{}, err
	}
	merge(stored, patch)
	raw, err = json.Marshal(stored)
	if err != nil {
		return Settings{}, err
	}
	if _, err = tx.Exec(ctx, `UPDATE user_settings SET data=$2 WHERE user_id=$1::text::uuid`, id, raw); err != nil {
		return Settings{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return Settings{}, err
	}
	return decode(raw)
}
