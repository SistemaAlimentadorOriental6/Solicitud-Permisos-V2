package domain

type Usuario struct {
	ID          string `json:"id"`
	Nombre      string `json:"nombre"`
	Codigo      string `json:"codigo"`
	Cedula      string `json:"cedula"`
	Foto        string `json:"foto"`
	Email       string `json:"email"`
	Cargo       string `json:"cargo"`
	NDC         string `json:"ndc"`
	Parametro   string `json:"parametro"`
	CentroCosto string `json:"centro_costo"`
	Area        string `json:"area"`
}

type UsuarioRepository interface {
	ObtenerPorCodigoYCedula(codigo, cedula string) (*Usuario, error)
}
