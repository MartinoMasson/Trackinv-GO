(() => {
    "use strict";

    const root = document.getElementById("auth-container");

    if (!root || root.dataset.initialized === "true") {
        return;
    }

    root.dataset.initialized = "true";

    // ==========================================
    // ELEMENTOS DEL DOM
    // ==========================================

    const tabs = root.querySelectorAll("[data-auth-tab]");

    const loginSection = root.querySelector("#login-section");
    const registroSection = root.querySelector("#registro-section");

    const loginForm = root.querySelector("#login-form");
    const registroForm = root.querySelector("#registro-form");

    const loginError = root.querySelector("#login-error");
    const registroError = root.querySelector("#registro-error");

    const loginVerification = root.querySelector("#login-verification");

    const googleContainer = root.querySelector("#google-login");
    const googleError = root.querySelector("#google-error");
    const googleClientID = root.dataset.googleClientId;

    // ==========================================
    // UTILIDADES
    // ==========================================

    function limpiarErrores() {
        loginError.replaceChildren();
        registroError.replaceChildren();
        googleError.replaceChildren();
    }

    function mostrarError(elemento, mensaje) {
        if (!elemento) return;

        const alerta = document.createElement("div");
        alerta.className = "auth-alert-error";
        alerta.setAttribute("role", "alert");
        alerta.textContent = mensaje;

        elemento.replaceChildren(alerta);
    }

    // ==========================================
    // CAMBIO LOGIN / REGISTRO
    // ==========================================

    function cambiarModo(modo) {
        const registro = modo === "registro";

        loginSection.hidden = registro;
        registroSection.hidden = !registro;

        tabs.forEach(tab => {
            tab.setAttribute(
                "aria-selected",
                String(tab.dataset.authTab === modo)
            );
        });

        limpiarErrores();

        if (loginVerification) {
            loginVerification.hidden = true;
        }

        renderGoogle(modo);
    }

    tabs.forEach(tab => {
        tab.addEventListener("click", () => {
            cambiarModo(tab.dataset.authTab);
        });
    });

    // ==========================================
    // MOSTRAR / OCULTAR CONTRASEÑAS
    // ==========================================

    root.querySelectorAll("[data-password-toggle]").forEach(button => {
        button.addEventListener("click", () => {
            const input = root.querySelector(
                `#${CSS.escape(button.dataset.passwordToggle)}`
            );

            if (!input) return;

            const mostrar = input.type === "password";

            input.type = mostrar ? "text" : "password";

            button.setAttribute(
                "aria-label",
                mostrar
                    ? "Ocultar contraseña"
                    : "Mostrar contraseña"
            );

            button.setAttribute(
                "aria-pressed",
                String(mostrar)
            );

            const eyeOpen = button.querySelector(".eye-open");
            const eyeClosed = button.querySelector(".eye-closed");

            if (eyeOpen) {
                eyeOpen.hidden = mostrar;
            }

            if (eyeClosed) {
                eyeClosed.hidden = !mostrar;
            }
        });
    });

    // ==========================================
    // VALIDACIÓN DE CONTRASEÑAS
    // ==========================================

    function cumpleRequisitos(password) {
        const caracteres = [...password].length;
        const bytes = new TextEncoder().encode(password).length;

        return (
            caracteres >= 8 &&
            bytes <= 72 &&
            /\p{Lu}/u.test(password) &&
            /\p{Ll}/u.test(password) &&
            /\p{Nd}/u.test(password) &&
            /[\p{P}\p{S}]/u.test(password)
        );
    }

    registroForm?.addEventListener("submit", event => {
        const password = registroForm.elements.namedItem("password")?.value;
        const confirmar = registroForm.elements.namedItem("confirm_password")?.value;

        registroError.replaceChildren();

        if (!password || !confirmar) {
            event.preventDefault();
            event.stopPropagation();

            mostrarError(
                registroError,
                "Completá todos los campos."
            );

            return;
        }

        if (password !== confirmar) {
            event.preventDefault();
            event.stopPropagation();

            mostrarError(
                registroError,
                "Las contraseñas no coinciden."
            );

            return;
        }

        if (!cumpleRequisitos(password)) {
            event.preventDefault();
            event.stopPropagation();

            mostrarError(
                registroError,
                "La contraseña debe tener al menos 8 caracteres, una mayúscula, una minúscula, un número y un símbolo. Máximo 72 bytes."
            );
        }
    }, { capture: true });

    // ==========================================
    // GOOGLE LOGIN
    // ==========================================

    let googleInicializado = false;

    function extraerMensajeError(html, fallback) {
        if (!html) return fallback;
        try {
            const doc = new DOMParser().parseFromString(html, "text/html");
            const text = doc.body?.textContent?.trim();
            return text || fallback;
        } catch {
            return fallback;
        }
    }

    async function handleGoogleSuccess(response) {
        if (!response?.credential) {
            mostrarError(
                googleError,
                "Google no devolvió una credencial."
            );
            return;
        }

        googleError.replaceChildren();

        try {
            const body = new URLSearchParams({
                credential: response.credential
            });

            const result = await fetch("/auth/logingoogle", {
                method: "POST",
                headers: {
                    "Content-Type": "application/x-www-form-urlencoded"
                },
                credentials: "same-origin",
                body
            });

            // Tu handler Go utiliza http.Redirect
            // para solicitudes que no son HTMX.
            if (result.redirected) {
                window.location.replace(result.url);
                return;
            }

            if (!result.ok) {
                const html = await result.text();
                throw new Error(
                    extraerMensajeError(html, "No se pudo iniciar sesión con Google.")
                );
            }

            throw new Error(
                "El servidor no confirmó el inicio de sesión."
            );

        } catch (error) {
            mostrarError(
                googleError,
                error.message || "No se pudo iniciar con Google."
            );
        }
    }

    function renderGoogle(modo) {
        if (!googleInicializado || !googleContainer) {
            return;
        }

        googleContainer.replaceChildren();

        const ancho = Math.min(
            380,
            Math.max(200, googleContainer.clientWidth || 320)
        );

        const isDark = document.documentElement.classList.contains("dark");

        google.accounts.id.renderButton(googleContainer, {
            theme: isDark ? "filled_black" : "outline",
            size: "large",
            shape: "pill",
            width: ancho,
            text: modo === "registro"
                ? "signup_with"
                : "signin_with"
        });
    }

    function initGoogle() {
        if (googleInicializado) return;

        if (!window.google?.accounts?.id) {
            return;
        }

        if (!googleClientID) {
            mostrarError(
                googleError,
                "No se configuró Google Client ID."
            );
            return;
        }

        google.accounts.id.initialize({
            client_id: googleClientID,
            callback: handleGoogleSuccess
        });

        googleInicializado = true;

        renderGoogle(
            registroSection.hidden ? "login" : "registro"
        );
    }

    // Re-renderizar botón de Google al cambiar entre modo claro y oscuro
    new MutationObserver(() => {
        if (!googleInicializado) return;
        renderGoogle(registroSection.hidden ? "login" : "registro");
    }).observe(document.documentElement, {
        attributes: true,
        attributeFilter: ["class"]
    });

    // Disponible para el evento onload del SDK de Google.
    window.initGoogleAuth = initGoogle;

    // Si Google ya cargó, inicializar inmediatamente.
    initGoogle();

    // ==========================================
    // HTMX: ANTES DE ENVIAR
    // ==========================================

    document.body.addEventListener("htmx:beforeRequest", event => {
        const form = event.detail.elt;

        if (!root.contains(form)) return;

        if (form === loginForm) {
            loginError.replaceChildren();

            if (loginVerification) {
                loginVerification.hidden = true;
            }
        }

        if (form === registroForm) {
            registroError.replaceChildren();
        }
    });

    // ==========================================
    // HTMX: RESPUESTAS DE ERROR
    // ==========================================

    document.body.addEventListener("htmx:beforeSwap", event => {
        const form = event.detail.requestConfig?.elt;

        if (form !== loginForm && form !== registroForm) {
            return;
        }

        const status = event.detail.xhr.status;

        // Permitir que HTMX muestre el HTML de errores
        // devuelto por los handlers.
        if (status >= 400) {
            event.detail.shouldSwap = true;
            event.detail.isError = false;
        }
    });

    // ==========================================
    // HTMX: DESPUÉS DE LA RESPUESTA
    // ==========================================

    document.body.addEventListener("htmx:afterRequest", event => {
        const form = event.detail.elt;

        if (form !== loginForm) return;

        const xhr = event.detail.xhr;

        if (xhr.status === 0) {
            mostrarError(
                loginError,
                "No se pudo conectar con el servidor. Intentá nuevamente."
            );
            return;
        }

        const requiereVerificacion = xhr.getResponseHeader(
            "X-Requiere-Verificacion"
        );

        if (requiereVerificacion === "true" && loginVerification) {
            loginVerification.hidden = false;
        }
    });

    // ==========================================
    // ESTADO INICIAL
    // ==========================================

    const modoInicial = registroSection.hidden
        ? "login"
        : "registro";

    tabs.forEach(tab => {
        tab.setAttribute(
            "aria-selected",
            String(tab.dataset.authTab === modoInicial)
        );
    });

})();