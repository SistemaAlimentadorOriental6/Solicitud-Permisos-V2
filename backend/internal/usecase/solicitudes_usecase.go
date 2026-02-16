package usecase

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/sao6/backend/internal/domain"
)

type SolicitudesUsecase interface {
	ObtenerSolicitudes(id string) ([]domain.Permiso, error)
	ObtenerTodasLasSolicitudes(tipoUsuario, estado string) ([]domain.Permiso, error)
}

type solicitudesService struct {
	repo       domain.PermisoRepository
	valliuRepo domain.UsuarioRepository
	sqlRepo    domain.UsuarioRepository
}

func NewSolicitudesUsecase(repo domain.PermisoRepository, valliuRepo domain.UsuarioRepository, sqlRepo domain.UsuarioRepository) SolicitudesUsecase {
	return &solicitudesService{
		repo:       repo,
		valliuRepo: valliuRepo,
		sqlRepo:    sqlRepo,
	}
}

func (s *solicitudesService) enriquecerSolicitudes(solicitudes []domain.Permiso) []domain.Permiso {
	if len(solicitudes) == 0 {
		return solicitudes
	}

	var wg sync.WaitGroup
	// Semáforo para limitar concurrencia (evita saturar DB/API)
	sem := make(chan struct{}, 5)

	log.Printf("[USECASE] Enriqueciendo %d solicitudes en paralelo...", len(solicitudes))

	for i := range solicitudes {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			sem <- struct{}{}        // Adquirir
			defer func() { <-sem }() // Liberar

			identificador := solicitudes[idx].Cedula // Este es el código de 4 dígitos (ej: 2809)
			realCedula := ""

			// 1. Obtener Cédula Real y Foto desde Valliu usando el CÓDIGO
			if s.valliuRepo != nil {
				info, err := s.valliuRepo.ObtenerPorCodigoYCedula(identificador, "")
				if err == nil && info != nil {
					if solicitudes[idx].Nombre == "" {
						solicitudes[idx].Nombre = info.Nombre
					}
					realCedula = info.Cedula
					solicitudes[idx].CedulaReal = realCedula
					solicitudes[idx].Email = info.Email

					if info.Foto != "" {
						solicitudes[idx].Foto = info.Foto
					} else if realCedula != "" {
						// Validar qué extensión funciona en el servidor de SAO6
						solicitudes[idx].Foto = s.verificarRutaFoto(realCedula)
					}
				}
			}

			// 2. Obtener Nombre y Cargo desde SQL Server usando la CÉDULA REAL
			// Si no logramos sacar la cédula real de Valliu, intentamos con el ID que tenemos
			cedulaParaSql := realCedula
			if cedulaParaSql == "" {
				cedulaParaSql = identificador
			}

			if s.sqlRepo != nil {
				info, err := s.sqlRepo.ObtenerPorCodigoYCedula("", cedulaParaSql)
				if err == nil && info != nil {
					solicitudes[idx].Nombre = info.Nombre
					solicitudes[idx].Cargo = info.Cargo
				}
			}
		}(i)
	}

	wg.Wait()
	log.Printf("[USECASE] Enriquecimiento completado.")
	return solicitudes
}

func (s *solicitudesService) ObtenerSolicitudes(id string) ([]domain.Permiso, error) {
	solicitudes, err := s.repo.ObtenerPorCedula(id)
	if err != nil {
		return nil, err
	}
	return s.enriquecerSolicitudes(solicitudes), nil
}

func (s *solicitudesService) ObtenerTodasLasSolicitudes(tipoUsuario, estado string) ([]domain.Permiso, error) {
	solicitudes, err := s.repo.ObtenerTodos(tipoUsuario, estado)
	if err != nil {
		return nil, err
	}
	return s.enriquecerSolicitudes(solicitudes), nil
}

// verificarRutaFoto prueba diferentes extensiones para encontrar la foto correcta del empleado
func (s *solicitudesService) verificarRutaFoto(cedula string) string {
	if cedula == "" {
		return ""
	}

	extensiones := []string{"jpg", "png", "jpeg"}
	for _, ext := range extensiones {
		url := fmt.Sprintf("https://admon.sao6.com.co/web/uploads/empleados/%s.%s", cedula, ext)
		resp, err := http.Head(url)
		if err == nil {
			status := resp.StatusCode
			resp.Body.Close()
			if status == http.StatusOK {
				return url
			}
		}
	}

	// Si no se encuentra ninguna, devolvemos un placeholder de perfil
	return "https://cdn.pixabay.com/photo/2015/10/05/22/37/blank-profile-picture-973460_1280.png"
}
