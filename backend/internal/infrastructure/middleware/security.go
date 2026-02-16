package middleware

import "net/http"

// SecurityHeaders añade cabeceras de seguridad recomendadas
func SecurityHeaders(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Content Security Policy
		// 'self' permite recursos del mismo origen
		// data: permite imágenes en base64
		// https://admon.sao6.com.co permite fotos de empleados
		csp := "default-src 'self'; " +
			"script-src 'self' 'unsafe-inline' 'unsafe-eval'; " +
			"style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; " +
			"img-src 'self' data: https://admon.sao6.com.co; " +
			"font-src 'self' https://fonts.gstatic.com; " +
			"connect-src 'self' http://localhost:8080;"

		w.Header().Set("Content-Security-Policy", csp)

		// X-Frame-Options: Evita que el sitio sea puesto en un iframe (prevención de Clickjacking)
		w.Header().Set("X-Frame-Options", "DENY")

		// Referrer-Policy: Controla cuánta información de referencia se envía
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

		// X-Content-Type-Options: Evita que el navegador intente adivinar el tipo de contenido
		w.Header().Set("X-Content-Type-Options", "nosniff")

		// X-XSS-Protection: Filtro contra Cross-Site Scripting
		w.Header().Set("X-XSS-Protection", "1; mode=block")

		next.ServeHTTP(w, r)
	}
}

// CorsMiddleware añade cabeceras CORS de forma global
func CorsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}
