export interface Usuario {
    nombre: string;
    cargo: string;
    cedula: string;
    codigo: string;
    area: string;
    centro_costo?: string;
}

export interface Estadisticas {
    totales: number;
    aprobadas: number;
    pendientes: number;
    rechazadas: number;
}
