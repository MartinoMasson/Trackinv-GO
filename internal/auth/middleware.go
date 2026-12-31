package auth

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"

	sqlc "trackinv.com/db/sqlc"
)

type contextKey string

const userContextKey contextKey = "auth_user"

// UsuarioActual devuelve el usuario cargado por RequireAuth.
func UsuarioActual(r *http.Request) (sqlc.GetSessionUserRow, bool) {
	u, ok := r.Context().Value(userContextKey).(sqlc.GetSessionUserRow)
	return u, ok
}

// RequireAuth protege una ruta validando la cookie de sesión en PostgreSQL.
func RequireAuth(queries *sqlc.Queries, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(CookieName)
		if err != nil {
			redirigirLogin(w, r)
			return
		}

		user, err := queries.GetSessionUser(r.Context(), hashToken(cookie.Value))
		if err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				slog.Error("error validando sesión", "err", err)
			}
			redirigirLogin(w, r)
			return
		}

		if user.Estado == "INACTIVO" {
			redirigirLogin(w, r)
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func redirigirLogin(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", "/login")
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
