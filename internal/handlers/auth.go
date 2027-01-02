package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"unicode"
	"unicode/utf8"

	"log/slog"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/api/idtoken"
	sqlc "trackinv.com/db/sqlc"
	"trackinv.com/internal/auth"
	views "trackinv.com/internal/views/auth"
)

func renderAuthError(w http.ResponseWriter, r *http.Request, status int, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := views.AlertError(message).Render(r.Context(), w); err != nil {
		slog.Error("error renderizando alerta de auth", "err", err)
	}
}

// --- LOGIN ---
func ProcessLoginHandler(queries *sqlc.Queries, isProd bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			renderAuthError(w, r, http.StatusBadRequest, "Error leyendo datos del formulario.")
			return
		}

		email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
		password := r.FormValue("password")

		if email == "" || password == "" {
			renderAuthError(w, r, http.StatusBadRequest, "Completa email y contraseña.")
			return
		}

		user, err := queries.GetUserForAuth(r.Context(), email)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				renderAuthError(w, r, http.StatusUnauthorized, "Email incorrectos.")
				return
			}
			slog.Error("error consultando usuario para login", "err", err)
			renderAuthError(w, r, http.StatusInternalServerError, "Ocurrió un error interno. Intenta más tarde.")
			return
		}

		// 1. Verificar bloqueo temporal
		if user.BloqueadoHasta.Valid && user.BloqueadoHasta.Time.After(time.Now()) {
			renderAuthError(w, r, http.StatusTooManyRequests, "Cuenta bloqueada temporalmente. Intenta más tarde.")
			slog.Warn("login fallido: cuenta bloqueada temporalmente", "email", email)
			return
		}

		// 2. Verificar estado de la cuenta
		if user.Estado == "INACTIVO" {
			renderAuthError(w, r, http.StatusForbidden, "Tu cuenta se encuentra inactiva.")
			slog.Warn("login fallido: cuenta inactiva", "email", email)
			return
		}

		// 3. Cuenta creada solo con Google (sin password)
		if !user.Password.Valid {
			renderAuthError(w, r, http.StatusForbidden, "Esta cuenta usa inicio de sesión con Google.")
			slog.Warn("login fallido: cuenta de Google", "email", email)
			return
		}

		// 4. Validar contraseña con bcrypt
		if err := bcrypt.CompareHashAndPassword([]byte(user.Password.String), []byte(password)); err != nil {
			if _, errLock := queries.RegisterFailedLogin(r.Context(), user.ID); errLock != nil && !errors.Is(errLock, sql.ErrNoRows) {
				slog.Error("error registrando intento fallido", "user_id", user.ID, "err", errLock)
			}
			renderAuthError(w, r, http.StatusUnauthorized, "Contraseña incorrectos.")
			return
		}

		// 5. Verificar email (si corresponde)
		// if !user.EmailVerified && (!user.VerificationExpira.Valid || user.VerificationExpira.Time.Before(time.Now())) {
		// 	w.Header().Set("X-Requiere-Verificacion", "true")
		// 	renderAuthError(w, r, http.StatusForbidden, "Verificá tu email para continuar.")
		// 	return
		// }

		// 6. Resetear intentos fallidos si tenía
		if user.IntentosFallidos > 0 {
			if err := queries.ResetFailedLogin(r.Context(), user.ID); err != nil {
				slog.Error("error reseteando intentos fallidos", "user_id", user.ID, "err", err)
			}
		}

		if err := auth.CrearSesion(r.Context(), w, queries, user.ID, isProd); err != nil {
			slog.Error("error creando sesión", "user_id", user.ID, "err", err)
			renderAuthError(w, r, http.StatusInternalServerError, "No se pudo iniciar la sesión.")
			return
		}

		w.Header().Set("HX-Redirect", "/dashboard")
		w.WriteHeader(http.StatusOK)
	}
}

func ProcessLoginGoogleHandler(queries *sqlc.Queries, googleClientID string, isProd bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			renderAuthError(w, r, http.StatusBadRequest, "Error leyendo datos de Google.")
			return
		}

		if googleClientID == "" {
			slog.Error("login con Google fallido: GOOGLE_CLIENT_ID no configurada")
			renderAuthError(w, r, http.StatusServiceUnavailable, "El inicio de sesión con Google no está configurado.")
			return
		}

		// Google Identity Services manda el ID Token en el campo "credential"
		credential := r.FormValue("credential")
		if credential == "" {
			slog.Warn("login fallido: token de Google faltante")
			renderAuthError(w, r, http.StatusBadRequest, "Token de Google faltante.")
			return
		}

		payload, err := idtoken.Validate(r.Context(), credential, googleClientID)
		if err != nil {
			slog.Warn("token de Google inválido", "err", err)
			renderAuthError(w, r, http.StatusUnauthorized, "No se pudo validar tu cuenta de Google.")
			return
		}

		googleID := payload.Subject
		emailRaw, _ := payload.Claims["email"].(string)
		email := strings.ToLower(strings.TrimSpace(emailRaw))
		emailVerified, _ := payload.Claims["email_verified"].(bool)
		name, _ := payload.Claims["name"].(string)
		if name == "" {
			name = strings.Split(email, "@")[0]
		}

		if googleID == "" || email == "" || !emailVerified {
			slog.Warn("login fallido: datos de Google inválidos", "googleID", googleID, "email", email, "emailVerified", emailVerified)
			renderAuthError(w, r, http.StatusForbidden, "Tu cuenta de Google no tiene el email verificado.")
			return
		}

		nullGoogleID := sql.NullString{String: googleID, Valid: true}

		var userID int32

		// 1. Buscar si ya existe por google_id
		user, err := queries.AuthUserGoogle(r.Context(), nullGoogleID)
		if err == nil {
			if user.Estado == "INACTIVO" {
				slog.Warn("login fallido: cuenta inactiva", "user_id", user.ID)
				renderAuthError(w, r, http.StatusForbidden, "Tu cuenta se encuentra inactiva.")
				return
			}
			userID = user.ID
		} else if !errors.Is(err, sql.ErrNoRows) {
			slog.Error("error consultando usuario de Google", "err", err)
			renderAuthError(w, r, http.StatusInternalServerError, "Ocurrió un error interno. Intenta más tarde.")
			return
		} else {
			// 2. No existe por google_id: revisar si ya existe por email para vincular la cuenta
			existing, errEmail := queries.GetUserByEmail(r.Context(), email)
			if errEmail == nil {
				if existing.Estado == "INACTIVO" {
					slog.Warn("login fallido: cuenta inactiva", "user_id", existing.ID)
					renderAuthError(w, r, http.StatusForbidden, "Tu cuenta se encuentra inactiva.")
					return
				}
				if existing.GoogleID.Valid && existing.GoogleID.String != googleID {
					slog.Warn("login fallido: email vinculado a otra cuenta de Google", "user_id", existing.ID)
					renderAuthError(w, r, http.StatusConflict, "Este email ya está vinculado a otra cuenta de Google.")
					return
				}
				slog.Info("vinculando cuenta existente con Google", "user_id", existing.ID)
				linked, errLink := queries.LinkGoogleAccount(r.Context(), sqlc.LinkGoogleAccountParams{
					ID:       existing.ID,
					GoogleID: nullGoogleID,
				})
				if errLink != nil {
					slog.Error("error vinculando cuenta con Google", "user_id", existing.ID, "err", errLink)
					renderAuthError(w, r, http.StatusInternalServerError, "Ocurrió un error interno. Intenta más tarde.")
					return
				}
				userID = linked.ID
			} else if errors.Is(errEmail, sql.ErrNoRows) {
				// 3. Usuario nuevo: crear cuenta
				created, errCreate := queries.CreateUserForGoogle(r.Context(), sqlc.CreateUserForGoogleParams{
					GoogleID: nullGoogleID,
					Email:    email,
					Name:     name,
				})
				if errCreate != nil {
					slog.Error("error creando usuario de Google", "err", errCreate)
					renderAuthError(w, r, http.StatusInternalServerError, "Ocurrió un error interno. Intenta más tarde.")
					return
				}
				userID = created.ID
			} else {
				slog.Error("error consultando email para Google", "err", errEmail)
				renderAuthError(w, r, http.StatusInternalServerError, "Ocurrió un error interno. Intenta más tarde.")
				return
			}
		}

		if err := auth.CrearSesion(r.Context(), w, queries, userID, isProd); err != nil {
			slog.Error("error creando sesión de Google", "user_id", userID, "err", err)
			renderAuthError(w, r, http.StatusInternalServerError, "No se pudo iniciar la sesión.")
			return
		}

		// Funciona tanto si el POST viene de HTMX como si viene directo del botón oficial de Google
		if r.Header.Get("HX-Request") == "true" {
			w.Header().Set("HX-Redirect", "/dashboard")
			w.WriteHeader(http.StatusOK)
			return
		}
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
	}
}

// --- LOGOUT ---
func LogoutHandler(queries *sqlc.Queries, isProd bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth.CerrarSesion(r.Context(), w, r, queries, isProd)

		if r.Header.Get("HX-Request") == "true" {
			w.Header().Set("HX-Redirect", "/")
			w.WriteHeader(http.StatusOK)
			return
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

// --- SIGNUP ---
func validarPassword(pw string) error {
	if utf8.RuneCountInString(pw) < 8 {
		return errors.New("La contraseña debe tener al menos 8 caracteres.")
	}
	if len(pw) > 72 {
		return errors.New("La contraseña no puede superar los 72 bytes.")
	}

	var hasUpper, hasLower, hasDigit, hasSymbol bool
	for _, r := range pw {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsDigit(r):
			hasDigit = true
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			hasSymbol = true
		}
	}

	switch {
	case !hasUpper:
		return errors.New("La contraseña debe incluir al menos una letra mayúscula.")
	case !hasLower:
		return errors.New("La contraseña debe incluir al menos una letra minúscula.")
	case !hasDigit:
		return errors.New("La contraseña debe incluir al menos un número.")
	case !hasSymbol:
		return errors.New("La contraseña debe incluir al menos un símbolo.")
	}

	return nil
}

func generateVerificationToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func ProcessSignupHandler(queries *sqlc.Queries, isProd bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			slog.Error("error parseando formulario", "err", err)
			renderAuthError(w, r, http.StatusBadRequest, "Error leyendo datos del formulario.")
			return
		}

		// Verificá que coincidan con el atributo name="..." de cada <input>
		nombre := strings.TrimSpace(r.FormValue("name"))
		email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
		password := r.FormValue("password")
		confirmPassword := r.FormValue("confirm_password")

		if nombre == "" || email == "" || password == "" || confirmPassword == "" {
			renderAuthError(w, r, http.StatusBadRequest, "Completa todos los campos.")
			return
		}

		if _, err := mail.ParseAddress(email); err != nil {
			renderAuthError(w, r, http.StatusBadRequest, "Ingresá un email válido.")
			return
		}

		if password != confirmPassword {
			renderAuthError(w, r, http.StatusBadRequest, "Las contraseñas no coinciden.")
			return
		}

		if err := validarPassword(password); err != nil {
			renderAuthError(w, r, http.StatusBadRequest, err.Error())
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			slog.Error("error generando hash de contraseña", "err", err)
			renderAuthError(w, r, http.StatusInternalServerError, "Ocurrió un error interno. Intenta más tarde.")
			return
		}

		verifyToken, err := generateVerificationToken()
		if err != nil {
			slog.Error("error generando token de verificación", "err", err)
			renderAuthError(w, r, http.StatusInternalServerError, "Ocurrió un error interno. Intenta más tarde.")
			return
		}
		verifyExp := time.Now().Add(24 * time.Hour)

		user, err := queries.CreateUser(r.Context(), sqlc.CreateUserParams{
			Email:              email,
			Password:           sql.NullString{String: string(hash), Valid: true},
			Name:               nombre,
			VerificationToken:  sql.NullString{String: verifyToken, Valid: true},
			VerificationExpira: sql.NullTime{Time: verifyExp, Valid: true},
		})
		if err != nil {
			var pqErr *pq.Error
			if errors.As(err, &pqErr) && pqErr.Code == "23505" {
				renderAuthError(w, r, http.StatusConflict, "Ya existe una cuenta con ese email.")
				return
			}
			slog.Error("error creando usuario", "err", err)
			renderAuthError(w, r, http.StatusInternalServerError, "Ocurrió un error interno. Intenta más tarde.")
			return
		}

		// TODO: enviar email con el link de verificación usando verifyToken

		slog.Info("usuario registrado", "user_id", user.ID)

		if err := auth.CrearSesion(r.Context(), w, queries, user.ID, isProd); err != nil {
			slog.Error("error creando sesión tras registro", "user_id", user.ID, "err", err)
			renderAuthError(w, r, http.StatusInternalServerError, "Cuenta creada, pero no se pudo iniciar sesión. Probá loguearte.")
			return
		}

		w.Header().Set("HX-Redirect", "/dashboard")
		w.WriteHeader(http.StatusOK)
	}
}
