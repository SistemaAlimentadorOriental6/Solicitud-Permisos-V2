package repository

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/sao6/backend/internal/domain"
)

type valliuRepository struct {
	baseURL         string
	client          *http.Client
	cachedEmployees []employeeData
	lastFetch       time.Time
	mu              sync.RWMutex
}

func NewValliuRepository() domain.UsuarioRepository {
	jar, _ := cookiejar.New(nil)
	return &valliuRepository{
		baseURL: os.Getenv("VALLIU_BASE_URL"),
		client: &http.Client{
			Jar:     jar,
			Timeout: 10 * time.Second, // Timeout de 10 segundos
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			},
		},
	}
}

type loginResponse struct {
	Status int    `json:"status"`
	Key    string `json:"key"`
}

type employeeResponse struct {
	Status bool           `json:"status"`
	Count  int            `json:"count"`
	Data   []employeeData `json:"data"`
}

type employeeData struct {
	IdEmpleado     string `json:"IdEmpleado"`
	Cedula         string `json:"Cedula"`
	Nombres        string `json:"Nombres"`
	CodigoOperador string `json:"CodigoOperador"`
	Foto           string `json:"Foto"`
	Email          string `json:"Email"`
}

func (r *valliuRepository) ObtenerPorCodigoYCedula(codigo, cedula string) (*domain.Usuario, error) {
	apiKey, err := r.loginSystem()
	if err != nil {
		return nil, err
	}

	employees, err := r.fetchEmployees(apiKey)
	if err != nil {
		return nil, err
	}

	for _, emp := range employees {
		match := false
		if codigo != "" && cedula != "" {
			match = emp.CodigoOperador == codigo && emp.Cedula == cedula
		} else if codigo != "" {
			match = emp.CodigoOperador == codigo
		} else if cedula != "" {
			match = emp.Cedula == cedula
		}

		if match {
			return &domain.Usuario{
				ID:     emp.IdEmpleado,
				Nombre: strings.TrimSpace(emp.Nombres),
				Codigo: emp.CodigoOperador,
				Cedula: emp.Cedula,
				Foto:   emp.Foto,
				Email:  emp.Email,
			}, nil
		}
	}

	return nil, nil
}

func (r *valliuRepository) loginSystem() (string, error) {
	user := os.Getenv("VALLIU_SYS_USER")
	pass := os.Getenv("VALLIU_SYS_PASS")
	url := fmt.Sprintf("%s/login/user", r.baseURL)

	credentials := map[string]string{
		"username": user,
		"password": pass,
	}
	bodyJson, _ := json.Marshal(credentials)

	req, _ := http.NewRequest("POST", url, strings.NewReader(string(bodyJson)))
	r.setHeaders(req, "")

	resp, err := r.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	var res loginResponse
	if err := json.Unmarshal(bodyBytes, &res); err != nil {
		return "", err
	}

	if res.Status != 1 {
		return "", fmt.Errorf("error de autenticación en sistema externo")
	}

	return res.Key, nil
}

func (r *valliuRepository) fetchEmployees(apiKey string) ([]employeeData, error) {
	r.mu.RLock()
	if time.Since(r.lastFetch) < 30*time.Minute && len(r.cachedEmployees) > 0 {
		data := r.cachedEmployees
		r.mu.RUnlock()
		return data, nil
	}
	r.mu.RUnlock()

	r.mu.Lock()
	defer r.mu.Unlock()

	// Doble check por si otro hilo ya actualizó mientras esperábamos el lock
	if time.Since(r.lastFetch) < 30*time.Minute && len(r.cachedEmployees) > 0 {
		return r.cachedEmployees, nil
	}

	url := fmt.Sprintf("%s/employee?x-api-key=%s", r.baseURL, apiKey)

	req, _ := http.NewRequest("GET", url, nil)
	r.setHeaders(req, apiKey)
	req.Header.Del("Content-Type")

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var res employeeResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, err
	}

	// Actualizar caché
	if res.Status && len(res.Data) > 0 {
		r.cachedEmployees = res.Data
		r.lastFetch = time.Now()
	}

	return res.Data, nil
}

func (r *valliuRepository) setHeaders(req *http.Request, apiKey string) {
	if apiKey != "" {
		// Algunos servidores antiguos/configurados a mano son sensibles a mayúsculas.
		// En Go, Header.Set("x-api-key") lo convierte a "X-Api-Key".
		// Usamos el mapa directamente para forzar minúsculas si el servidor es muy estricto.
		req.Header["x-api-key"] = []string{apiKey}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "PostmanRuntime/7.51.1")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Connection", "keep-alive")
}
