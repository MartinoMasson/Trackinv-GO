document.addEventListener("DOMContentLoaded", () => {
    const modal = document.getElementById("auth-modal");
    if (!modal) return;

    const closeButton = document.getElementById("close-auth-modal");
    const mobileMenu = document.getElementById("mobile-menu");
    const menuToggle = document.getElementById("mobile-menu-toggle");
    const menuIcon = document.getElementById("menu-icon");
    const closeIcon = document.getElementById("close-icon");

    function cerrarMenuMovil() {
        if (!mobileMenu || mobileMenu.classList.contains("hidden")) return;

        mobileMenu.classList.add("hidden");
        menuToggle?.setAttribute("aria-expanded", "false");
        menuToggle?.setAttribute("aria-label", "Abrir menú");
        menuIcon?.classList.remove("hidden");
        closeIcon?.classList.add("hidden");
    }

    document.querySelectorAll("[data-open-auth]").forEach(button => {
        button.addEventListener("click", () => {
            const modo = button.dataset.openAuth || "login";

            cerrarMenuMovil();

            if (!modal.open) {
                modal.showModal();
            }

            const tab = modal.querySelector(
                `[data-auth-tab="${modo}"]`
            );

            tab?.click();

            requestAnimationFrame(() => {
                const sectionId = modo === "registro" ? "#registro-section" : "#login-section";
                modal.querySelector(`${sectionId} input`)?.focus();
            });
        });
    });

    closeButton?.addEventListener("click", () => {
        modal.close();
    });

    modal.addEventListener("click", event => {
        if (event.target === modal) {
            modal.close();
        }
    });
});