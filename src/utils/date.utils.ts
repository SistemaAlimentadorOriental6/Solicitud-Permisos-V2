export const dateUtils = {
    getBogotaDate(): Date {
        const now = new Date();
        return new Date(now.toLocaleString("en-US", { timeZone: "America/Bogota" }));
    },

    getDatesForSolicitud() {
        const bogotaTime = this.getBogotaDate();
        const dayOfWeek = bogotaTime.getDay();
        const diffToMonday = (dayOfWeek + 6) % 7;
        const currentMonday = new Date(bogotaTime);
        currentMonday.setDate(bogotaTime.getDate() - diffToMonday);
        currentMonday.setHours(0, 0, 0, 0);

        const threshold = new Date(currentMonday);
        threshold.setDate(currentMonday.getDate() + 2);
        threshold.setHours(12, 0, 0, 0);

        let weeksToAdd = bogotaTime >= threshold ? 2 : 1;

        const targetMonday = new Date(currentMonday);
        targetMonday.setDate(currentMonday.getDate() + weeksToAdd * 7);

        return Array.from({ length: 7 }, (_, i) => {
            const d = new Date(targetMonday);
            d.setDate(targetMonday.getDate() + i);
            return {
                label: d
                    .toLocaleDateString("es-ES", { weekday: "short" })
                    .toUpperCase()
                    .replace(".", ""),
                day: d.getDate(),
                month: d
                    .toLocaleDateString("es-ES", { month: "short" })
                    .toUpperCase()
                    .replace(".", ""),
                year: d.getFullYear(),
                fullMonth: d
                    .toLocaleDateString("es-ES", { month: "short" })
                    .toLowerCase()
                    .replace(".", ""),
                isFirst: i === 0,
            };
        });
    },

    formatLongDate(date: Date): string {
        const formatted = date.toLocaleDateString("es-ES", {
            weekday: "long",
            day: "numeric",
            month: "long",
        });
        return formatted.charAt(0).toUpperCase() + formatted.slice(1);
    },

    formatSolicitudFecha(fecha: string): string {
        const meses = [
            "ENERO", "FEBRERO", "MARZO", "ABRIL", "MAYO", "JUNIO",
            "JULIO", "AGOSTO", "SEPTIEMBRE", "OCTUBRE", "NOVIEMBRE", "DICIEMBRE",
        ];
        const date = new Date(fecha);
        const dia = date.getDate();
        const mes = meses[date.getMonth()];
        const año = date.getFullYear();
        return `${dia} DE ${mes}, ${año}`;
    }
};
