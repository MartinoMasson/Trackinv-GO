document.addEventListener("DOMContentLoaded", () => {
    const modal = document.getElementById("auth-modal");
    if (!modal) return;

    const closeButton = document.getElementById("close-auth-modal");

    document.querySelectorAll("[data-open-auth]").forEach(button => {
        button.addEventListener("click", () => {
            const modo = button.dataset.openAuth;

            if (!modal.open) {
                modal.showModal();
            }

            const tab = modal.querySelector(
                `[data-auth-tab="${modo}"]`
            );

            tab?.click();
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