package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/sao6/backend/internal/usecase"
)

type EstadisticasHandler struct {
	uc usecase.EstadisticasUsecase
}

func NewEstadisticasHandler(uc usecase.EstadisticasUsecase) *EstadisticasHandler {
	return &EstadisticasHandler{uc: uc}
}

// formatearCodigo convierte un código a formato de 4 dígitos con ceros a la izquierda
func formatearCodigoStats(codigo string) string {
	num, err := strconv.Atoi(codigo)
	if err != nil {
		return codigo
	}
	return fmt.Sprintf("%04d", num)
}

func (h *EstadisticasHandler) ObtenerEstadisticas(w http.ResponseWriter, r *http.Request) {
	codigo := r.URL.Query().Get("codigo")
	cedula := r.URL.Query().Get("cedula")

	tipoUsuario := r.URL.Query().Get("tipo_usuario")

	if codigo == "" && cedula == "" {
		// Petición global (por ejemplo para el panel admin)
		stats, err := h.uc.ObtenerEstadisticasGlobales(tipoUsuario)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"estadisticas": stats,
		})
		return
	}

	var identificador string
	if codigo != "" {
		identificador = formatearCodigoStats(codigo)
	} else {
		identificador = cedula
	}

	stats, err := h.uc.ObtenerEstadisticas(identificador)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"estadisticas": stats,
	})
}
func (h *EstadisticasHandler) ObtenerEstadisticasSemanales(w http.ResponseWriter, r *http.Request) {
	offsetStr := r.URL.Query().Get("offset")
	tipoUsuario := r.URL.Query().Get("tipo_usuario")
	offset, _ := strconv.Atoi(offsetStr)

	stats, err := h.uc.ObtenerEstadisticasSemanales(offset, tipoUsuario)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"semana": stats,
	})
}
