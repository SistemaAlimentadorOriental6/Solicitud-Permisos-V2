package usecase

import (
	"errors"
	"log"
	"strings"

	"github.com/sao6/backend/internal/domain"
)

type AutenticacionUsecase interface {
	Login(codigo, cedula string) (*domain.Usuario, error)
}

type autenticacionService struct {
	repo       domain.UsuarioRepository // Valliu o Principal
	enrichRepo domain.UsuarioRepository // SQL Server
	mysqlRepo  domain.UsuarioRepository // MySQL (Tabla usuarios)
}

func NewAutenticacionUsecase(repo domain.UsuarioRepository, enrichRepo domain.UsuarioRepository, mysqlRepo domain.UsuarioRepository) AutenticacionUsecase {
	return &autenticacionService{
		repo:       repo,
		enrichRepo: enrichRepo,
		mysqlRepo:  mysqlRepo,
	}
}

func (s *autenticacionService) Login(codigo, cedula string) (*domain.Usuario, error) {
	log.Printf("[LOGIN] Iniciando validación para Codigo: %s, Cedula: %s", codigo, cedula)

	// 1. Intentar validar contra Valliu si hay código (Prioridad 1)
	if codigo != "" && codigo != "0000" {
		log.Printf("[LOGIN] Paso 1: Intentando validar contra Valliu...")
		usuario, err := s.repo.ObtenerPorCodigoYCedula(codigo, cedula)
		if err == nil && usuario != nil {
			log.Printf("[LOGIN] Éxito en Valliu: Usuario %s encontrado", usuario.Nombre)
			usuario.Codigo = codigo
			// Enriquecer con SQL Server
			if s.enrichRepo != nil {
				log.Printf("[LOGIN] Enriqueciendo datos con SQL Server...")
				detalles, _ := s.enrichRepo.ObtenerPorCodigoYCedula("", cedula)
				if detalles != nil {
					usuario.Cargo = detalles.Cargo
					usuario.NDC = detalles.NDC
					usuario.Parametro = detalles.Parametro
					usuario.CentroCosto = detalles.CentroCosto
					if detalles.Nombre != "" {
						usuario.Nombre = detalles.Nombre
					}
				}
			}
			return usuario, nil
		}
		log.Printf("[LOGIN] Valliu no encontró el usuario o hubo error: %v", err)
	}

	// 2. Intentar validar por Cédula en SQL Server (Personal Administrativo/Mantenimiento)
	if s.enrichRepo != nil {
		log.Printf("[LOGIN] Paso 2: Intentando validar contra SQL Server (Mantenimiento/Admin)...")
		usuario, err := s.enrichRepo.ObtenerPorCodigoYCedula("", cedula)
		if err == nil && usuario != nil {
			cc := strings.TrimSpace(usuario.CentroCosto)
			log.Printf("[LOGIN] Usuario encontrado en SQL Server. Centro Costo: %s", cc)

			esMantenimiento := strings.EqualFold(cc, "Gestion de Mantenimiento") ||
				strings.EqualFold(cc, "Gerencia Mantenimiento") ||
				strings.Contains(strings.ToLower(cc), "mantenimiento")

			if esMantenimiento {
				log.Printf("[LOGIN] Éxito en SQL Server: Acceso concedido por Mantenimiento")
				return usuario, nil
			}
			log.Printf("[LOGIN] SQL Server: El centro de costo no tiene permisos automáticos")
		} else {
			log.Printf("[LOGIN] SQL Server no encontró el usuario o hubo error: %v", err)
		}
	}

	// 3. Finalmente, intentar validar contra MySQL (Tabla usuarios - Administradores)
	if s.mysqlRepo != nil {
		log.Printf("[LOGIN] Paso 3: Intentando validar contra MySQL (Tabla usuarios)...")
		usuario, err := s.mysqlRepo.ObtenerPorCodigoYCedula(codigo, cedula)
		if err == nil && usuario != nil {
			log.Printf("[LOGIN] Éxito en MySQL: Administrador %s validado (Area: %s)", usuario.Nombre, usuario.Area)
			return usuario, nil
		}
		log.Printf("[LOGIN] MySQL no encontró el usuario o hubo error: %v", err)
	}

	log.Printf("[LOGIN] ERROR: No se encontró el usuario en ninguna fuente de datos")
	return nil, errors.New("credenciales inválidas o acceso no autorizado")
}
