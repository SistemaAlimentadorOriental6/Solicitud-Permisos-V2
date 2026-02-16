package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/sao6/backend/internal/infrastructure/handler"
	"github.com/sao6/backend/internal/infrastructure/middleware"
	"github.com/sao6/backend/internal/infrastructure/repository"
	"github.com/sao6/backend/internal/usecase"
)

func main() {
	// Cargar variables de entorno
	if err := godotenv.Load(); err != nil {
		log.Println("No se pudo cargar el archivo .env, usando variables de sistema")
	}

	// Inyeccion de dependencias (SOLID)
	valliuRepo := repository.NewValliuRepository()
	sqlRepo, err := repository.NewSqlServerRepository()
	if err != nil {
		log.Printf("Advertencia: No se pudo conectar a SQL Server: %v", err)
	}

	mysqlUserRepo, err := repository.NewMysqlUsuarioRepository()
	if err != nil {
		log.Printf("Advertencia: No se pudo conectar a MySQL para usuarios: %v", err)
	}

	uc := usecase.NewAutenticacionUsecase(valliuRepo, sqlRepo, mysqlUserRepo)
	authHandler := handler.NewAutenticacionHandler(uc)

	// Repositorio y usecase para estadísticas de permisos
	mysqlRepo, err := repository.NewMysqlPermisoRepository()
	if err != nil {
		log.Printf("Advertencia: No se pudo conectar a MySQL: %v", err)
		// Crear un handler de estadísticas que devuelva ceros si no hay MySQL
	}

	var statsHandler *handler.EstadisticasHandler
	var solicitudesHandler *handler.SolicitudesHandler

	if mysqlRepo != nil {
		estadisticasUC := usecase.NewEstadisticasUsecase(mysqlRepo)
		statsHandler = handler.NewEstadisticasHandler(estadisticasUC)

		solicitudesUC := usecase.NewSolicitudesUsecase(mysqlRepo, valliuRepo, sqlRepo)
		solicitudesHandler = handler.NewSolicitudesHandler(solicitudesUC)
	}

	// Rutas protegidas con middleware de seguridad y CORS
	http.HandleFunc("/api/login", middleware.CorsMiddleware(middleware.SecurityHeaders(authHandler.Login)))

	http.HandleFunc("/api/estadisticas", middleware.CorsMiddleware(middleware.SecurityHeaders(func(w http.ResponseWriter, r *http.Request) {
		if statsHandler == nil {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"estadisticas":{"totales":0,"aprobadas":0,"pendientes":0,"rechazadas":0}}`))
			return
		}
		statsHandler.ObtenerEstadisticas(w, r)
	})))

	http.HandleFunc("/api/estadisticas/semanal", middleware.CorsMiddleware(middleware.SecurityHeaders(func(w http.ResponseWriter, r *http.Request) {
		if statsHandler == nil {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"semana":[]}`))
			return
		}
		statsHandler.ObtenerEstadisticasSemanales(w, r)
	})))

	http.HandleFunc("/api/solicitudes", middleware.CorsMiddleware(middleware.SecurityHeaders(func(w http.ResponseWriter, r *http.Request) {
		if solicitudesHandler == nil {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"solicitudes":[]}`))
			return
		}
		solicitudesHandler.ObtenerSolicitudes(w, r)
	})))

	// Servidor
	puerto := os.Getenv("PORT")
	if puerto == "" {
		puerto = "8080"
	}
	puerto = ":" + puerto
	log.Printf("Servidor iniciado en http://localhost%s", puerto)
	if err := http.ListenAndServe(puerto, nil); err != nil {
		log.Fatal("Error iniciando servidor: ", err)
	}
}
