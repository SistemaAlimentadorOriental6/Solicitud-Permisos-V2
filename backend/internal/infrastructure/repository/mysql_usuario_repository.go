package repository

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/sao6/backend/internal/domain"
)

type mysqlUsuarioRepository struct {
	db *sql.DB
}

func NewMysqlUsuarioRepository() (domain.UsuarioRepository, error) {
	host := os.Getenv("MYSQL_HOST")
	port := os.Getenv("MYSQL_PORT")
	user := os.Getenv("MYSQL_USER")
	password := os.Getenv("MYSQL_PASSWORD")
	dbname := os.Getenv("MYSQL_DB")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", user, password, host, port, dbname)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &mysqlUsuarioRepository{db: db}, nil
}

func (r *mysqlUsuarioRepository) ObtenerPorCodigoYCedula(codigo, cedula string) (*domain.Usuario, error) {
	// Columnas reales de la tabla: id, nombre, codigo, cedula, area
	query := `
		SELECT id, nombre, codigo, cedula, area
		FROM usuarios 
		WHERE cedula = ? AND (
			codigo = ? 
			OR (codigo <> '' AND CAST(codigo AS UNSIGNED) = CAST(? AS UNSIGNED))
			OR (? = '0000' AND (codigo = '' OR codigo IS NULL))
		)
		LIMIT 1
	`

	var u domain.Usuario
	var id int
	var area sql.NullString

	err := r.db.QueryRow(query, cedula, codigo, codigo, codigo).Scan(
		&id,
		&u.Nombre,
		&u.Codigo,
		&u.Cedula,
		&area,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		log.Printf("[MYSQL REPO ERROR] Query falló: %v", err)
		return nil, err
	}

	// Mapear campos adicionales
	u.ID = fmt.Sprintf("%d", id)
	u.Cargo = "Administrador"
	u.CentroCosto = "Administración"
	if area.Valid {
		u.Area = area.String
	}

	return &u, nil
}
