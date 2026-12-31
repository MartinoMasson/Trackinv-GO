document.addEventListener("DOMContentLoaded", () => {
    const themeToggle = document.getElementById("theme-toggle");
    const themeMoon = document.getElementById("theme-moon");
    const themeSun = document.getElementById("theme-sun");

    const menuToggle = document.getElementById("mobile-menu-toggle");
    const mobileMenu = document.getElementById("mobile-menu");
    const menuIcon = document.getElementById("menu-icon");
    const closeIcon = document.getElementById("close-icon");

    // Tema oscuro
    function actualizarTema() {
        const dark = document.documentElement.classList.contains("dark");

        themeMoon.classList.toggle("hidden", dark);
        themeSun.classList.toggle("hidden", !dark);

        themeToggle.setAttribute(
            "aria-label",
            dark ? "Activar modo claro" : "Activar modo oscuro"
        );
    }

    actualizarTema();

    themeToggle.addEventListener("click", () => {
        const dark = document.documentElement.classList.toggle("dark");

        localStorage.setItem("theme", dark ? "dark" : "light");

        actualizarTema();
    });

    // Menú móvil
    menuToggle.addEventListener("click", () => {
        const open = menuToggle.getAttribute("aria-expanded") === "true";

        menuToggle.setAttribute("aria-expanded", String(!open));
        menuToggle.setAttribute(
            "aria-label",
            open ? "Abrir menú" : "Cerrar menú"
        );

        mobileMenu.classList.toggle("hidden", open);
        menuIcon.classList.toggle("hidden", !open);
        closeIcon.classList.toggle("hidden", open);
    });

    // Cerrar menú al seleccionar un enlace
    mobileMenu.querySelectorAll("a").forEach(link => {
        link.addEventListener("click", () => {
            mobileMenu.classList.add("hidden");
            menuToggle.setAttribute("aria-expanded", "false");
            menuToggle.setAttribute("aria-label", "Abrir menú");

            menuIcon.classList.remove("hidden");
            closeIcon.classList.add("hidden");
        });
    });
});