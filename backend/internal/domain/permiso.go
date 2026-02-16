package domain

type EstadoPermiso string

const (
	EstadoPendiente EstadoPermiso = "Pendiente"
	EstadoAceptada  EstadoPermiso = "Aceptada"
	EstadoRechazada EstadoPermiso = "Rechazada"
)

type Permiso struct {
	ID             int           `json:"id"`
	Cedula         string        `json:"cedula"`
	CedulaReal     string        `json:"cedula_real,omitempty"`
	Nombre         string        `json:"nombre,omitempty"`
	Cargo          string        `json:"cargo,omitempty"`
	Foto           string        `json:"foto,omitempty"`
	Email          string        `json:"email,omitempty"`
	FechaSolicitud string        `json:"fecha_solicitud"`
	HoraSolicitud  string        `json:"hora_solicitud"`
	TipoNovedad    string        `json:"tipo_novedad"`
	Descripcion    string        `json:"descripcion"`
	Archivos       []string      `json:"archivos"`
	FechaCreacion  string        `json:"fecha_creacion"`
	Estado         EstadoPermiso `json:"estado"`
	RespuestaAdmin string        `json:"respuesta_admin"`
	TipoUsuario    string        `json:"tipo_usuario"`
}

type EstadisticasPermisos struct {
	Totales    int `json:"totales"`
	Aprobadas  int `json:"aprobadas"`
	Pendientes int `json:"pendientes"`
	Rechazadas int `json:"rechazadas"`
}

type DiaStats struct {
	Dia   string `json:"dia"`
	Fecha string `json:"fecha"`
	Valor int    `json:"valor"`
}

type PermisoRepository interface {
	Crear(permiso *Permiso) error
	ObtenerPorCedula(cedula string) ([]Permiso, error)
	ObtenerTodos(tipoUsuario, estado string) ([]Permiso, error)
	ActualizarEstado(id int, estado EstadoPermiso, respuesta string) error
	ObtenerEstadisticasPorCedula(cedula string) (*EstadisticasPermisos, error)
	ObtenerEstadisticas(tipoUsuario string) (*EstadisticasPermisos, error)
	ObtenerEstadisticasSemanales(offset int, tipoUsuario string) ([]DiaStats, error)
}
