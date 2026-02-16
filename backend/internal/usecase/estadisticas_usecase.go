package usecase

import (
	"github.com/sao6/backend/internal/domain"
)

type EstadisticasUsecase interface {
	ObtenerEstadisticas(id string) (*domain.EstadisticasPermisos, error)
	ObtenerEstadisticasGlobales(tipoUsuario string) (*domain.EstadisticasPermisos, error)
	ObtenerEstadisticasSemanales(offset int, tipoUsuario string) ([]domain.DiaStats, error)
}

type estadisticasService struct {
	repo domain.PermisoRepository
}

func NewEstadisticasUsecase(repo domain.PermisoRepository) EstadisticasUsecase {
	return &estadisticasService{repo: repo}
}

func (s *estadisticasService) ObtenerEstadisticas(id string) (*domain.EstadisticasPermisos, error) {
	// El id puede ser el código (formateado) o la cédula
	return s.repo.ObtenerEstadisticasPorCedula(id)
}

func (s *estadisticasService) ObtenerEstadisticasGlobales(tipoUsuario string) (*domain.EstadisticasPermisos, error) {
	return s.repo.ObtenerEstadisticas(tipoUsuario)
}

func (s *estadisticasService) ObtenerEstadisticasSemanales(offset int, tipoUsuario string) ([]domain.DiaStats, error) {
	return s.repo.ObtenerEstadisticasSemanales(offset, tipoUsuario)
}
