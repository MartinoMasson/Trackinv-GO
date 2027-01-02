package handlers

import (
	"database/sql"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/crypto/bcrypt"
	sqlc "trackinv.com/db/sqlc"
	"trackinv.com/internal/auth"
	views "trackinv.com/internal/views/account"
)

func PerfilHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UsuarioActual(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		info, err := queries.GetUserDashboardInfo(r.Context(), user.ID)
		if err != nil {
			slog.Error("error cargando perfil", "user_id", user.ID, "err", err)
			http.Error(w, "Error al cargar el perfil", http.StatusInternalServerError)
			return
		}

		planNombre := "Gratuito"
		if withPlan, err := queries.GetUserWithPlan(r.Context(), user.ID); err == nil && withPlan.PlanNombre.Valid {
			planNombre = withPlan.PlanNombre.String
		}

		q := r.URL.Query()
		data := views.PerfilData{
			UserName:         info.Name,
			UserEmail:        info.Email,
			Role:             info.Role,
			Estado:           info.Estado,
			MemberSince:      info.CreatedAt.Format("02 / 01 / 2006"),
			PlanNombre:       planNombre,
			TotalOperaciones: info.TotalOperaciones,
			TotalDepositos:   info.TotalDepositos,
			FlashError:       strings.TrimSpace(q.Get("error")),
			FlashSuccess:     strings.TrimSpace(q.Get("ok")),
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := views.PerfilPage(data).Render(r.Context(), w); err != nil {
			slog.Error("error renderizando perfil", "err", err)
		}
	}
}

func UpdatePerfilHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UsuarioActual(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		if err := r.ParseForm(); err != nil {
			http.Redirect(w, r, "/perfil?error="+url.QueryEscape("Formulario inválido."), http.StatusSeeOther)
			return
		}
		name := strings.TrimSpace(r.FormValue("name"))
		if name == "" {
			http.Redirect(w, r, "/perfil?error="+url.QueryEscape("El nombre no puede quedar vacío."), http.StatusSeeOther)
			return
		}

		if _, err := queries.UpdateUserProfile(r.Context(), sqlc.UpdateUserProfileParams{
			ID:   user.ID,
			Name: name,
		}); err != nil {
			slog.Error("error actualizando perfil", "user_id", user.ID, "err", err)
			http.Redirect(w, r, "/perfil?error="+url.QueryEscape("No se pudo actualizar el perfil."), http.StatusSeeOther)
			return
		}

		http.Redirect(w, r, "/perfil?ok="+url.QueryEscape("Perfil actualizado correctamente."), http.StatusSeeOther)
	}
}

func DeleteAccountHandler(queries *sqlc.Queries, isProd bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UsuarioActual(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		auth.CerrarSesion(r.Context(), w, r, queries, isProd)
		if _, err := queries.DeleteUser(r.Context(), user.ID); err != nil {
			slog.Error("error eliminando cuenta", "user_id", user.ID, "err", err)
			http.Redirect(w, r, "/perfil?error="+url.QueryEscape("No se pudo eliminar la cuenta."), http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func PasswordPageHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UsuarioActual(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		pwHash, err := queries.GetUserPasswordHash(r.Context(), user.ID)
		hasPw := err == nil && pwHash.Valid && pwHash.String != ""

		q := r.URL.Query()
		data := views.PasswordData{
			UserName:     user.Name,
			UserEmail:    user.Email,
			HasPassword:  hasPw,
			FlashError:   strings.TrimSpace(q.Get("error")),
			FlashSuccess: strings.TrimSpace(q.Get("ok")),
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := views.PasswordPage(data).Render(r.Context(), w); err != nil {
			slog.Error("error renderizando cambiar contraseña", "err", err)
		}
	}
}

func UpdatePasswordHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UsuarioActual(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		if err := r.ParseForm(); err != nil {
			http.Redirect(w, r, "/password?error="+url.QueryEscape("Formulario inválido."), http.StatusSeeOther)
			return
		}

		actual := r.FormValue("actual")
		nueva := r.FormValue("nueva")
		repetir := r.FormValue("repetir")

		if nueva != repetir {
			http.Redirect(w, r, "/password?error="+url.QueryEscape("Las contraseñas nuevas no coinciden."), http.StatusSeeOther)
			return
		}
		if err := validarPassword(nueva); err != nil {
			http.Redirect(w, r, "/password?error="+url.QueryEscape(err.Error()), http.StatusSeeOther)
			return
		}

		pwHash, err := queries.GetUserPasswordHash(r.Context(), user.ID)
		if err != nil || !pwHash.Valid {
			http.Redirect(w, r, "/password?error="+url.QueryEscape("Tu cuenta no tiene contraseña local."), http.StatusSeeOther)
			return
		}
		if err := bcrypt.CompareHashAndPassword([]byte(pwHash.String), []byte(actual)); err != nil {
			http.Redirect(w, r, "/password?error="+url.QueryEscape("La contraseña actual es incorrecta."), http.StatusSeeOther)
			return
		}

		newHash, err := bcrypt.GenerateFromPassword([]byte(nueva), bcrypt.DefaultCost)
		if err != nil {
			http.Redirect(w, r, "/password?error="+url.QueryEscape("Error interno al encriptar la contraseña."), http.StatusSeeOther)
			return
		}

		if _, err := queries.UpdateUserPassword(r.Context(), sqlc.UpdateUserPasswordParams{
			ID:       user.ID,
			Password: sql.NullString{String: string(newHash), Valid: true},
		}); err != nil {
			slog.Error("error actualizando contraseña", "user_id", user.ID, "err", err)
			http.Redirect(w, r, "/password?error="+url.QueryEscape("No se pudo actualizar la contraseña."), http.StatusSeeOther)
			return
		}

		http.Redirect(w, r, "/password?ok="+url.QueryEscape("Contraseña cambiada correctamente."), http.StatusSeeOther)
	}
}
