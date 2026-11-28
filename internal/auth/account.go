package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

var ErrEmailChanged = errors.New("endereço de e-mail alterado")

var ErrCurrentPassword = errors.New("senha atual incorreta")
var ErrConfirmation = errors.New("confirmação inválida")

type AccountPatch struct {
	Name            *string `json:"name"`
	Email           *string `json:"email"`
	CurrentPassword string  `json:"current_password"`
}

// accountTx bloqueia o usuário e confirma que a sessão ainda está ativa.
func (s *Service) accountTx(ctx context.Context, userID, token string) (pgx.Tx, User, error) {
	tx, err := s.store.pool.Begin(ctx)
	if err != nil {
		return nil, User{}, err
	}
	u, err := scanUser(tx.QueryRow(ctx, `SELECT `+userColumns+` FROM users WHERE id=$1::text::uuid FOR UPDATE`, userID))
	if err != nil {
		tx.Rollback(ctx)
		return nil, User{}, err
	}
	var exists bool
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM sessions WHERE user_id=$1::text::uuid AND token_hash=$2 AND revoked_at IS NULL AND expires_at>now())`, userID, HashToken(token)).Scan(&exists)
	if err != nil || !exists {
		tx.Rollback(ctx)
		if err != nil {
			return nil, User{}, err
		}
		return nil, User{}, ErrSessionNotFound
	}
	return tx, u, nil
}
func (s *Service) checkAccountLimit(ctx context.Context, action, userID, ip string) error {
	limiter := NewRateLimiter(s.store, 15*time.Minute, 5, s.now, s.logger)
	if err := limiter.Allow(ctx, action+":user:"+userID); err != nil {
		return err
	}
	return limiter.Allow(ctx, action+":ip:"+ip)
}
func (s *Service) checkPassword(password, hash string) error {
	if len(password) > MaxPasswordLength || password == "" {
		return ErrCurrentPassword
	}
	ok, err := s.hasher.Verify(password, hash)
	if err != nil {
		return fmt.Errorf("verificar senha: %w", err)
	}
	if !ok {
		return ErrCurrentPassword
	}
	return nil
}
func (s *Service) UpdateAccount(ctx context.Context, id, session, ip string, p AccountPatch) (PublicUser, error) {
	if p.Name == nil && p.Email == nil {
		return PublicUser{}, NewValidationError("informe nome ou e-mail")
	}
	if p.Name != nil {
		if err := ValidateName(*p.Name); err != nil {
			return PublicUser{}, err
		}
	}
	var email string
	var err error
	if p.Email != nil {
		email, err = NormalizeEmail(*p.Email)
		if err != nil {
			return PublicUser{}, err
		}
	}
	if p.Email != nil {
		if err = s.checkAccountLimit(ctx, "account-email", id, ip); err != nil {
			return PublicUser{}, err
		}
	}
	tx, u, err := s.accountTx(ctx, id, session)
	if err != nil {
		return PublicUser{}, err
	}
	defer tx.Rollback(ctx)
	name := u.Name
	if p.Name != nil {
		name = strings.TrimSpace(*p.Name)
	}
	changed := p.Email != nil && email != u.Email
	var token, hash string
	if changed {
		if err = s.checkPassword(p.CurrentPassword, u.PasswordHash); err != nil {
			return PublicUser{}, err
		}
		token, hash, err = NewToken()
		if err != nil {
			return PublicUser{}, err
		}
	} else {
		email = u.Email
	}
	updated, err := scanUser(tx.QueryRow(ctx, `UPDATE users SET name=$2,email=$3,email_verified_at=CASE WHEN $4 THEN NULL ELSE email_verified_at END,updated_at=now() WHERE id=$1::text::uuid RETURNING `+userColumns, id, name, email, changed))
	if err != nil {
		if isUniqueViolation(err, "users_email_key") {
			return PublicUser{}, ErrEmailTaken
		}
		return PublicUser{}, err
	}
	if changed {
		if _, err = tx.Exec(ctx, `DELETE FROM auth_tokens WHERE user_id=$1::text::uuid AND purpose IN ('email_verification','password_reset')`, id); err != nil {
			return PublicUser{}, err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO auth_tokens(user_id,purpose,token_hash,expires_at) VALUES($1::text::uuid,$2,$3,$4)`, id, PurposeEmailVerification, hash, s.now().Add(VerificationTokenTTL)); err != nil {
			return PublicUser{}, err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return PublicUser{}, err
	}
	if changed {
		if err = s.mailer.SendVerification(ctx, updated.Email, updated.Name, token); err != nil {
			s.logger.WarnContext(ctx, "falha ao enviar confirmação de e-mail")
		}
	}
	if changed {
		if err = s.mailer.SendEmailChanged(ctx, u.Email); err != nil {
			s.logger.WarnContext(ctx, "falha ao notificar alteracao de email")
		}
	}
	return updated.Public(), nil
}
func (s *Service) ChangePassword(ctx context.Context, id, session, ip, current, newPassword string) error {
	if err := s.checkAccountLimit(ctx, "change-password", id, ip); err != nil {
		return err
	}
	if err := ValidatePassword(newPassword); err != nil {
		return err
	}
	tx, u, err := s.accountTx(ctx, id, session)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err = s.checkPassword(current, u.PasswordHash); err != nil {
		return err
	}
	hash, err := s.hasher.Hash(newPassword)
	if err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE users SET password_hash=$2,updated_at=now() WHERE id=$1::text::uuid`, id, hash); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE sessions SET revoked_at=now() WHERE user_id=$1::text::uuid AND token_hash<>$2 AND revoked_at IS NULL`, id, HashToken(session)); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `DELETE FROM auth_tokens WHERE user_id=$1::text::uuid AND purpose='password_reset'`, id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (s *Service) DeleteAccount(ctx context.Context, id, session, ip, password, confirmation string) error {
	if err := s.checkAccountLimit(ctx, "delete-account", id, ip); err != nil {
		return err
	}
	tx, u, err := s.accountTx(ctx, id, session)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err = s.checkPassword(password, u.PasswordHash); err != nil {
		return err
	}
	if confirmation != u.Email {
		return ErrConfirmation
	}
	if _, err = tx.Exec(ctx, `DELETE FROM users WHERE id=$1::text::uuid`, id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
