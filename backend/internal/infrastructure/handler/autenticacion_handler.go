package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/sao6/backend/internal/usecase"
)

type AutenticacionHandler struct {
	usecase usecase.AutenticacionUsecase
}

func NewAutenticacionHandler(u usecase.AutenticacionUsecase) *AutenticacionHandler {
	return &AutenticacionHandler{usecase: u}
}

type LoginRequest struct {
	Codigo string `json:"codigo"`
	Cedula string `json:"cedula"`
}

// formatearCodigo convierte un código a formato de 4 dígitos con ceros a la izquierda
func formatearCodigo(codigo string) string {
	// Convertir a número para eliminar cualquier cero inicial incorrecto
	num, err := strconv.Atoi(codigo)
	if err != nil {
		return codigo // Si no es número, devolver tal cual
	}
	// Formatear a 4 dígitos con ceros a la izquierda
	return fmt.Sprintf("%04d", num)
}

func (h *AutenticacionHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Error al decodificar solicitud", http.StatusBadRequest)
		return
	}

	// Limpiar espacios en blanco
	req.Codigo = strings.TrimSpace(req.Codigo)
	req.Cedula = strings.TrimSpace(req.Cedula)

	// Formatear el código a 4 dígitos si no está vacío
	codigoFormateado := req.Codigo
	if req.Codigo != "" {
		codigoFormateado = formatearCodigo(req.Codigo)
	}

	usuario, err := h.usecase.Login(codigoFormateado, req.Cedula)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"mensaje": "Login exitoso",
		"usuario": usuario,
	})
}
