export const toastService = {
    show: (mensaje: string, tipo: "error" | "exito" = "error") => {
        const toastContainer = document.getElementById("toast-container");
        if (!toastContainer) return;

        const toast = document.createElement("div");
        toast.className = `toast-notif toast-${tipo} animar-entrada-toast`;

        const icon = tipo === "error"
            ? '<svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"></path><line x1="12" y1="9" x2="12" y2="13"></line><line x1="12" y1="17" x2="12.01" y2="17"></line></svg>'
            : '<svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"></path><polyline points="22 4 12 14.01 9 11.01"></polyline></svg>';

        toast.innerHTML = `
            <div class="toast-icon">${icon}</div>
            <div class="toast-content">
                <span class="toast-title">${tipo === "error" ? "¡Atención!" : "¡Excelente!"}</span>
                <span class="toast-mensaje">${mensaje}</span>
            </div>
        `;

        toastContainer.appendChild(toast);

        // Auto eliminar después de 4.5s
        setTimeout(() => {
            toast.classList.add("toast-salida");
            setTimeout(() => toast.remove(), 400);
        }, 4500);
    }
};
