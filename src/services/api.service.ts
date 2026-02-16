import type { Estadisticas, Usuario } from "../domain/models";

const API_BASE_URL = "http://localhost:8080/api";

export const authService = {
    getUserSession(): Usuario | null {
        const sessionData = localStorage.getItem("user_session");
        if (!sessionData) return null;
        try {
            return JSON.parse(sessionData);
        } catch {
            return null;
        }
    },

    logout(): void {
        localStorage.removeItem("user_session");
    }
};

export const statsService = {
    async getEstadisticas(codigo?: string, cedula?: string, tipoUsuario?: string): Promise<Estadisticas> {
        try {
            let url = `${API_BASE_URL}/estadisticas?`;
            const params = new URLSearchParams();
            if (codigo) params.append("codigo", codigo);
            if (cedula) params.append("cedula", cedula);
            if (tipoUsuario) params.append("tipo_usuario", tipoUsuario);

            url += params.toString();

            const response = await fetch(url);
            if (!response.ok) throw new Error("Error al cargar estadísticas");
            const data = await response.json();
            return data.estadisticas;
        } catch (error) {
            console.error(error);
            return { totales: 0, aprobadas: 0, pendientes: 0, rechazadas: 0 };
        }
    },

    async getSemanaStats(offset: number = 0, tipoUsuario?: string): Promise<any[]> {
        try {
            let url = `${API_BASE_URL}/estadisticas/semanal?offset=${offset}`;
            if (tipoUsuario) url += `&tipo_usuario=${tipoUsuario}`;

            const response = await fetch(url);
            if (!response.ok) throw new Error("Error al cargar estadísticas semanales");
            const data = await response.json();
            return data.semana || [];
        } catch (error) {
            console.error(error);
            return [];
        }
    }
};

export const solicitudService = {
    async crearSolicitud(payload: any): Promise<boolean> {
        try {
            await new Promise(resolve => setTimeout(resolve, 1500));
            return true;
        } catch (error) {
            console.error(error);
            return false;
        }
    },

    async getSolicitudes(codigo?: string, cedula?: string, tipoUsuario?: string, estado?: string): Promise<any[]> {
        try {
            let url = `${API_BASE_URL}/solicitudes?`;
            const params = new URLSearchParams();
            if (codigo) params.append("codigo", codigo);
            if (cedula) params.append("cedula", cedula);
            if (tipoUsuario) params.append("tipo_usuario", tipoUsuario);
            if (estado) params.append("estado", estado);

            url += params.toString();

            const response = await fetch(url);
            if (!response.ok) throw new Error("Error al cargar solicitudes");
            const data = await response.json();
            return data.solicitudes || [];
        } catch (error) {
            console.error(error);
            return [];
        }
    }
};
