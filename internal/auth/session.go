package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"time"

	sqlc "trackinv.com/db/sqlc"
)

const (
	CookieName      = "session_token"
	SessionDuration = 24 * time.Hour // si querés más duración: 7 * 24 * time.Hour o 30 * 24 * time.Hour
)

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func CrearSesion(ctx context.Context, w http.ResponseWriter, queries *sqlc.Queries, userID int32, secure bool) error {
	token, err := generateToken()
	if err != nil {
		return err
	}

	expiration := time.Now().Add(SessionDuration)

	if err := queries.CreateSession(ctx, sqlc.CreateSessionParams{
		TokenHash: hashToken(token),
		UserID:    userID,
		ExpiresAt: expiration,
	}); err != nil {
		return err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Expires:  expiration,
		MaxAge:   int(SessionDuration.Seconds()),
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})

	return nil
}

func CerrarSesion(ctx context.Context, w http.ResponseWriter, r *http.Request, queries *sqlc.Queries, secure bool) {
	if cookie, err := r.Cookie(CookieName); err == nil {
		_ = queries.DeleteSession(ctx, hashToken(cookie.Value))
	}

	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// EstaAutenticado indica si la request trae una cookie de sesión vigente y de un usuario activo.
func EstaAutenticado(r *http.Request, queries *sqlc.Queries) bool {
	cookie, err := r.Cookie(CookieName)
	if err != nil || cookie.Value == "" {
		return false
	}

	user, err := queries.GetSessionUser(r.Context(), hashToken(cookie.Value))
	if err != nil {
		return false
	}

	return user.Estado != "INACTIVO"
}
