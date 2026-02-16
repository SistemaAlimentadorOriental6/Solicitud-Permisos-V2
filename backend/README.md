# SAO6 Backend

Backend desarrollado en Go siguiendo arquitectura **SOLID/Clean Architecture** para una máxima escalabilidad y mantenibilidad.

## Estructura del Proyecto
- `cmd/api`: Punto de entrada de la aplicación.
- `internal/domain`: Entidades de negocio e interfaces de repositorio (Núcleo).
- `internal/usecase`: Lógica de negocio y casos de uso.
- `internal/infrastructure`: Implementaciones concretas (Handlers HTTP, Repositorios).

## Requisitos
- Go 1.23+ (Compatible con versiones futuras solicitadas)

## Ejecución
```bash
cd backend
go run cmd/api/main.go
```

## API Endpoints
### Login
- **URL**: `/api/login`
- **Método**: `POST`
- **Cuerpo**:
```json
{
  "codigo": "1234",
  "cedula": "1010"
}
```
