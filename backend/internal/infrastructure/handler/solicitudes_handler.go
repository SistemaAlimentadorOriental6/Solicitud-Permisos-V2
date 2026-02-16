package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/sao6/backend/internal/usecase"
)

type SolicitudesHandler struct {
	uc usecase.SolicitudesUsecase
}

func NewSolicitudesHandler(uc usecase.SolicitudesUsecase) *SolicitudesHandler {
	return &SolicitudesHandler{uc: uc}
}

// formatearCodigoSol convierte un código a formato de 4 dígitos con ceros a la izquierda
func formatearCodigoSol(codigo string) string {
	num, err := strconv.Atoi(codigo)
	if err != nil {
		return codigo
	}
	return fmt.Sprintf("%04d", num)
}

func (h *SolicitudesHandler) ObtenerSolicitudes(w http.ResponseWriter, r *http.Request) {
	codigo := r.URL.Query().Get("codigo")
	cedula := r.URL.Query().Get("cedula")
	tipoUsuario := r.URL.Query().Get("tipo_usuario")
	estado := r.URL.Query().Get("estado")

	if codigo == "" && cedula == "" {
		// Petición global (Panel Admin)
		solicitudes, err := h.uc.ObtenerTodasLasSolicitudes(tipoUsuario, estado)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"solicitudes": solicitudes,
		})
		return
	}

	var identificador string
	if codigo != "" {
		identificador = formatearCodigoSol(codigo)
	} else {
		identificador = cedula
	}

	solicitudes, err := h.uc.ObtenerSolicitudes(identificador)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"solicitudes": solicitudes,
	})
}
