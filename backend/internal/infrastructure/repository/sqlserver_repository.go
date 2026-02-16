package repository

import (
	"database/sql"
	"fmt"
	"os"
	"strings"

	_ "github.com/microsoft/go-mssqldb"
	"github.com/sao6/backend/internal/domain"
)

type sqlServerRepository struct {
	db *sql.DB
}

func NewSqlServerRepository() (domain.UsuarioRepository, error) {
	server := os.Getenv("SQL_SERVER_NAME")
	port := os.Getenv("SQL_SERVER_PORT")
	user := os.Getenv("SQL_SERVER_USER")
	password := os.Getenv("SQL_SERVER__PASSWORD")
	database := os.Getenv("SQL_SERVER_DB")

	connString := fmt.Sprintf("server=%s;user id=%s;password=%s;port=%s;database=%s;encrypt=disable",
		server, user, password, port, database)

	db, err := sql.Open("sqlserver", connString)
	if err != nil {
		return nil, err
	}

	return &sqlServerRepository{db: db}, nil
}

func (r *sqlServerRepository) ObtenerPorCodigoYCedula(codigo, cedula string) (*domain.Usuario, error) {
	query := `
		SELECT TOP 1 f_nombre_empl, f_desc_cargo, f_ndc, f_parametro, f_desc_Ccosto
		FROM SE_W0550
		WHERE f_nit_empl = @p1
		ORDER BY f_ndc DESC, f_parametro DESC
	`

	var nombre, cargo, ndc, parametro, centroCosto string
	err := r.db.QueryRow(query, cedula).Scan(&nombre, &cargo, &ndc, &parametro, &centroCosto)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &domain.Usuario{
		Nombre:      strings.TrimSpace(nombre),
		Cargo:       strings.TrimSpace(cargo),
		NDC:         strings.TrimSpace(ndc),
		Parametro:   strings.TrimSpace(parametro),
		CentroCosto: strings.TrimSpace(centroCosto),
		Cedula:      cedula,
	}, nil
}
