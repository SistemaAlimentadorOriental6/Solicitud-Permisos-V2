package repository

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/sao6/backend/internal/domain"
)

type mysqlPermisoRepository struct {
	db *sql.DB
}

func NewMysqlPermisoRepository() (domain.PermisoRepository, error) {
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

	return &mysqlPermisoRepository{db: db}, nil
}

func (r *mysqlPermisoRepository) Crear(permiso *domain.Permiso) error {
	// Implementación opcional por ahora si solo quieres consultar
	return nil
}

func (r *mysqlPermisoRepository) ObtenerPorCedula(cedula string) ([]domain.Permiso, error) {
	query := `
		SELECT id, cedula, fecha_solicitud, hora_solicitud, tipo_novedad, 
		       descripcion, archivos_cargados, fecha_creacion, estado, 
		       respuesta_admin, tipo_usuario
		FROM solicitudes_permisos 
		WHERE cedula = ?
		ORDER BY fecha_creacion DESC
	`

	rows, err := r.db.Query(query, cedula)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var permisos []domain.Permiso
	for rows.Next() {
		var p domain.Permiso
		var archivosStr string
		var respuestaAdmin sql.NullString

		err := rows.Scan(
			&p.ID,
			&p.Cedula,
			&p.FechaSolicitud,
			&p.HoraSolicitud,
			&p.TipoNovedad,
			&p.Descripcion,
			&archivosStr,
			&p.FechaCreacion,
			&p.Estado,
			&respuestaAdmin,
			&p.TipoUsuario,
		)
		if err != nil {
			return nil, err
		}

		// Convertir archivos_cargados de string a array
		if archivosStr != "" {
			p.Archivos = strings.Split(archivosStr, ",")
		}

		// Manejar respuesta_admin que puede ser NULL
		if respuestaAdmin.Valid {
			p.RespuestaAdmin = respuestaAdmin.String
		}

		permisos = append(permisos, p)
	}

	return permisos, nil
}

func (r *mysqlPermisoRepository) ObtenerTodos(tipoUsuario, estado string) ([]domain.Permiso, error) {
	query := `
		SELECT id, cedula, fecha_solicitud, hora_solicitud, tipo_novedad, 
		       descripcion, archivos_cargados, fecha_creacion, estado, 
		       respuesta_admin, tipo_usuario
		FROM solicitudes_permisos
		WHERE 1=1
	`
	var args []interface{}
	if tipoUsuario != "" {
		query += " AND tipo_usuario = ?"
		args = append(args, tipoUsuario)
	}
	if estado != "" {
		query += " AND estado = ?"
		args = append(args, estado)
	}

	query += " ORDER BY fecha_creacion DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var permisos []domain.Permiso
	for rows.Next() {
		var p domain.Permiso
		var archivosStr string
		var respuestaAdmin sql.NullString

		err := rows.Scan(
			&p.ID,
			&p.Cedula,
			&p.FechaSolicitud,
			&p.HoraSolicitud,
			&p.TipoNovedad,
			&p.Descripcion,
			&archivosStr,
			&p.FechaCreacion,
			&p.Estado,
			&respuestaAdmin,
			&p.TipoUsuario,
		)
		if err != nil {
			return nil, err
		}

		if archivosStr != "" {
			p.Archivos = strings.Split(archivosStr, ",")
		}

		if respuestaAdmin.Valid {
			p.RespuestaAdmin = respuestaAdmin.String
		}

		permisos = append(permisos, p)
	}

	return permisos, nil
}

func (r *mysqlPermisoRepository) ActualizarEstado(id int, estado domain.EstadoPermiso, respuesta string) error {
	return nil
}

func (r *mysqlPermisoRepository) ObtenerEstadisticasPorCedula(cedula string) (*domain.EstadisticasPermisos, error) {
	query := `
		SELECT 
			COUNT(*) as totales,
			IFNULL(SUM(CASE WHEN estado = 'Aceptada' THEN 1 ELSE 0 END), 0) as aprobadas,
			IFNULL(SUM(CASE WHEN estado = 'Pendiente' THEN 1 ELSE 0 END), 0) as pendientes,
			IFNULL(SUM(CASE WHEN estado = 'Rechazada' THEN 1 ELSE 0 END), 0) as rechazadas
		FROM solicitudes_permisos 
		WHERE cedula = ?
	`

	var stats domain.EstadisticasPermisos
	err := r.db.QueryRow(query, cedula).Scan(&stats.Totales, &stats.Aprobadas, &stats.Pendientes, &stats.Rechazadas)

	// Si no hay registros, devolvemos estadísticas en cero
	if err == sql.ErrNoRows {
		return &domain.EstadisticasPermisos{
			Totales:    0,
			Aprobadas:  0,
			Pendientes: 0,
			Rechazadas: 0,
		}, nil
	}

	if err != nil {
		return nil, err
	}

	return &stats, nil
}
func (r *mysqlPermisoRepository) ObtenerEstadisticas(tipoUsuario string) (*domain.EstadisticasPermisos, error) {
	query := `
		SELECT 
			COUNT(*) as totales,
			IFNULL(SUM(CASE WHEN estado = 'Aceptada' THEN 1 ELSE 0 END), 0) as aprobadas,
			IFNULL(SUM(CASE WHEN estado = 'Pendiente' THEN 1 ELSE 0 END), 0) as pendientes,
			IFNULL(SUM(CASE WHEN estado = 'Rechazada' THEN 1 ELSE 0 END), 0) as rechazadas
		FROM solicitudes_permisos
	`
	var args []interface{}
	if tipoUsuario != "" {
		query += " WHERE tipo_usuario = ?"
		args = append(args, tipoUsuario)
	}

	var stats domain.EstadisticasPermisos
	err := r.db.QueryRow(query, args...).Scan(&stats.Totales, &stats.Aprobadas, &stats.Pendientes, &stats.Rechazadas)
	if err != nil {
		return nil, err
	}
	return &stats, nil
}

func (r *mysqlPermisoRepository) ObtenerEstadisticasSemanales(offset int, tipoUsuario string) ([]domain.DiaStats, error) {
	// 1. Calcular el rango de la semana (Lunes a Domingo)
	now := time.Now()
	// Ajustar al lunes de la semana actual (lunes = 1, domingo = 0 en Go, pero queremos L=1...D=7)
	daysSinceMonday := int(now.Weekday()) - 1
	if daysSinceMonday < 0 {
		daysSinceMonday = 6 // Domingo
	}

	// Lunes de la semana deseada
	inicioSemana := now.AddDate(0, 0, -daysSinceMonday-(offset*7))
	inicioSemana = time.Date(inicioSemana.Year(), inicioSemana.Month(), inicioSemana.Day(), 0, 0, 0, 0, time.Local)

	// Mapa para guardar resultados de la DB
	resultadosDb := make(map[string]int)

	// 2. Consultar la DB filtrando por el rango de la semana completa
	finSemana := inicioSemana.AddDate(0, 0, 7)

	query := `
		SELECT DATE(fecha_creacion) as fecha, COUNT(*) as valor 
		FROM solicitudes_permisos 
		WHERE fecha_creacion >= ? AND fecha_creacion < ?
	`
	var args []interface{}
	args = append(args, inicioSemana.Format("2006-01-02"), finSemana.Format("2006-01-02"))

	if tipoUsuario != "" {
		query += " AND tipo_usuario = ?"
		args = append(args, tipoUsuario)
	}

	query += " GROUP BY DATE(fecha_creacion)"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var fecha string
		var valor int
		if err := rows.Scan(&fecha, &valor); err == nil {
			resultadosDb[fecha] = valor
		}
	}

	// 3. Construir el array final de 7 días (Lunes a Domingo)
	nombresDias := []string{"LUN", "MAR", "MIÉ", "JUE", "VIE", "SÁB", "DOM"}
	stats := make([]domain.DiaStats, 7)

	for i := 0; i < 7; i++ {
		fechaDia := inicioSemana.AddDate(0, 0, i)
		fechaKey := fechaDia.Format("2006-01-02")

		stats[i] = domain.DiaStats{
			Dia:   nombresDias[i],
			Fecha: fechaDia.Format("02/01/2006"),
			Valor: resultadosDb[fechaKey],
		}
	}

	return stats, nil
}
