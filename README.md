# Solicitud de Permisos V2 (SAO6)

Ficha técnica y guía de arranque del sistema de solicitud de permisos y novedades laborales.

> **Convención:** todo lo marcado con **`VERIFICAR`** es una deducción hecha a partir del código y la estructura del repositorio, no un dato confirmado. No hay credenciales ni datos personales en este documento: los secretos se leen de variables de entorno.
>
> **Nota:** no se encontró en el repositorio la plantilla de ficha técnica adjunta. Se usaron como secciones los puntos pedidos (propósito, módulos, tecnologías, integraciones, ejecución, despliegue, dependencias, respaldos, riesgos, responsables). Si hay una plantilla oficial, hay que reubicar este contenido en ella (`VERIFICAR`).

---

## 1. Propósito y usuarios

**Propósito.** Aplicación web para que el personal registre solicitudes de permisos/novedades (con fecha, hora, tipo de novedad, descripción y soportes adjuntos), consulte su estado (Pendiente, Aceptada, Rechazada) y para que el personal administrativo las gestione. Incluye consulta del Reglamento Interno de Trabajo.

**Usuarios** (deducido de la lógica de login en `autenticacion_usecase.go`; `VERIFICAR` con RR. HH.):

| Perfil | Cómo se autentica (orden de validación) | Fuente |
|---|---|---|
| Operadores | Código + cédula | Valliu (API externa) |
| Personal administrativo / Mantenimiento | Cédula; se acepta solo si el centro de costo contiene "mantenimiento" | SQL Server (ERP) |
| Administradores | Código + cédula | Tabla `usuarios` en MySQL |

El campo `tipo_usuario` de cada solicitud segmenta las vistas y estadísticas (valores exactos: `VERIFICAR`).

## 2. Módulos

**Frontend (`src/`)**

| Módulo | Ubicación | Función |
|---|---|---|
| Login | `pages/login.astro`, `pages/index.astro` | Ingreso con código/cédula |
| Inicio / dashboard | `pages/inicio.astro`, `components/dashboard/*` | Tarjetas de servicios y estadísticas personales |
| Permisos | `pages/permisos.astro` | Creación de solicitud con adjuntos (FilePond) |
| Solicitudes | `pages/solicitudes.astro` | Historial y estado de solicitudes |
| Reglamento interno | `pages/reglamento-interno.astro` | Visor del PDF en `public/` |
| Administración | `pages/admin/panel-general`, `permisos-extemporaneos`, `registro-historico` + `components/admin/*` | Panel, filtros, detalle, gráfico semanal, selección de empleado y tipo de novedad |
| Estado y servicios | `store/permisosStore.ts`, `services/api.service.ts`, `domain/models`, `utils/` | Zustand, cliente HTTP, modelos, fechas, toasts |

**Backend (`backend/`, Clean Architecture)**

| Capa | Contenido |
|---|---|
| `cmd/api` | Punto de entrada, inyección de dependencias, rutas |
| `internal/domain` | Entidades `Permiso`, `Usuario` e interfaces de repositorio |
| `internal/usecase` | `Autenticacion`, `Estadisticas`, `Solicitudes` (enriquecimiento concurrente, máx. 5 hilos) |
| `internal/infrastructure/handler` | Handlers HTTP |
| `internal/infrastructure/middleware` | CORS y cabeceras de seguridad |
| `internal/infrastructure/repository` | MySQL (permisos, usuarios), SQL Server, cliente Valliu |

**Endpoints:** `POST /api/login`, `GET /api/estadisticas`, `GET /api/estadisticas/semanal`, `GET /api/solicitudes`.

**Funcionalidad incompleta (visible en el código):** crear solicitud en el frontend está simulada (`solicitudService.crearSolicitud` solo espera 1,5 s y devuelve `true`); en el backend `Crear` y `ActualizarEstado` del repositorio MySQL no hacen nada. Aprobar/rechazar y cargar adjuntos aún no persisten (`VERIFICAR` si existe otro componente que lo haga).

## 3. Tecnologías y versiones

| Componente | Tecnología | Versión (según manifiestos) |
|---|---|---|
| Frontend | Astro | ^5.17.1 |
| Estado | Zustand | ^5.0.11 |
| Carga de archivos | FilePond + plugins validate-type e image-preview | ^4.32.11 / ^1.2.9 / ^4.6.12 |
| Notificaciones | sileo | ^0.1.0 |
| Lenguaje frontend | TypeScript (`astro/tsconfigs/strict`) | `VERIFICAR` versión |
| Gestor de paquetes | pnpm | `VERIFICAR` versión (hay `pnpm-lock.yaml`) |
| Backend | Go | 1.25.1 (`go.mod`; el README del backend dice 1.23+, inconsistente) |
| Drivers BD | go-sql-driver/mysql 1.9.3, microsoft/go-mssqldb 1.9.6 | |
| Configuración | joho/godotenv 1.5.1 | |
| Servidor HTTP | `net/http` de la librería estándar | |
| Base de datos propia | MySQL | `VERIFICAR` versión y si es MariaDB |
| Fuente ERP | SQL Server | `VERIFICAR` versión |

Estilos: CSS propio con guía de diseño en `README-DESING.md` (paleta verde, bordes redondeados, glassmorphism).

## 4. Integraciones

| Integración | Uso | Evidencia | Estado |
|---|---|---|---|
| **Valliu** (API REST externa) | Valida operador por código/cédula; devuelve nombre, foto y correo. Caché en memoria de 30 min de la lista de empleados | `valliu_repository.go`, vars `VALLIU_*` | Confirmado en código; `VERIFICAR` qué es Valliu y su dueño |
| **SQL Server (ERP)** | Consulta de la tabla `SE_W0550` por cédula: cargo, centro de costo, NDC, parámetro | `sqlserver_repository.go`, vars `SQL_SERVER_*` | Confirmado que es SQL Server; que sea el ERP/nómina es **`VERIFICAR`** |
| **MySQL** | Base propia: tabla `solicitudes_permisos` y tabla `usuarios` (administradores) | repos MySQL, vars `MYSQL_*` | Confirmado |
| **Portal `admon.sao6.com.co`** | Origen de fotos de empleados (permitido en la CSP) | `security.go`, vistas | `VERIFICAR` |
| **Power BI** | No hay conexión ni referencia en el código | — | **No evidenciada.** `VERIFICAR` si se conecta directo a MySQL u otro origen fuera del repo |
| Fuentes de Google | Tipografías | CSP | Confirmado |

## 5. Dónde corre

No hay evidencia en el repo (sin Dockerfile, CI, manifiestos de infraestructura ni URLs de producción). Todo lo siguiente es `VERIFICAR`:

- Frontend: probablemente servidor web/hosting estático (Astro sin adaptador genera sitio estático).
- Backend: servicio Go en puerto `PORT` (por defecto 8080), posiblemente en un servidor Windows (se versionó `backend/tmp_build.exe`).
- Bases de datos y Valliu: servidores internos o de terceros, accesibles desde el backend.
- URL del API fija en el frontend: `http://localhost:8080/api` → hoy solo funciona en desarrollo.

## 6. Cómo se despliega

No hay pipeline definido (`VERIFICAR` el proceso real). Procedimiento deducido:

```bash
# Frontend
pnpm install
pnpm build        # genera ./dist (estático)

# Backend
cd backend
go build -o sao6-api ./cmd/api
```

Pendiente para un despliegue real: parametrizar la URL del API (hoy fija), servir `dist/` con un servidor web/proxy inverso con HTTPS, ejecutar el API como servicio y definir variables de entorno en el servidor.

### Ejecución local

```bash
# Backend (crear backend/.env a partir de la lista de variables de abajo)
cd backend && go run ./cmd/api        # http://localhost:8080

# Frontend
pnpm install && pnpm dev              # http://localhost:4321
```

**Variables de entorno del backend** (solo nombres; los valores los entrega el responsable):

```text
PORT
MYSQL_HOST  MYSQL_PORT  MYSQL_USER  MYSQL_PASSWORD  MYSQL_DB
SQL_SERVER_NAME  SQL_SERVER_PORT  SQL_SERVER_USER  SQL_SERVER__PASSWORD  SQL_SERVER_DB
VALLIU_BASE_URL  VALLIU_SYS_USER  VALLIU_SYS_PASS
```

> Ojo: el código lee `SQL_SERVER__PASSWORD` (doble guion bajo). Parece un error tipográfico (`VERIFICAR`).

## 7. Arquitectura

```mermaid
flowchart LR
    subgraph Cliente["Navegador (usuario / admin)"]
        FE["Frontend Astro 5<br/>TypeScript + Zustand + FilePond<br/>sesión en localStorage"]
    end

    subgraph Backend["Backend Go (net/http) :8080"]
        MW["Middleware<br/>CORS + cabeceras de seguridad"]
        H["Handlers<br/>login · estadisticas · semanal · solicitudes"]
        UC["Casos de uso<br/>Autenticación · Estadísticas · Solicitudes"]
        DOM["Dominio<br/>Permiso · Usuario"]
        subgraph Repos["Repositorios"]
            RV["Valliu repo<br/>caché 30 min"]
            RS["SQL Server repo"]
            RM["MySQL repo<br/>permisos y usuarios"]
        end
        MW --> H --> UC --> DOM
        UC --> RV
        UC --> RS
        UC --> RM
    end

    FE -- "HTTP JSON /api/*" --> MW

    RV -- "HTTPS REST" --> VAL[("Valliu<br/>API externa de empleados")]
    RS -- "TDS" --> ERP[("SQL Server<br/>tabla SE_W0550<br/>ERP VERIFICAR")]
    RM -- "TCP 3306 VERIFICAR" --> MY[("MySQL<br/>solicitudes_permisos · usuarios")]

    FE -. "fotos de empleados" .-> ADM["admon.sao6.com.co<br/>VERIFICAR"]
    BI["Power BI<br/>VERIFICAR: no evidenciado en el repo"] -. "posible lectura" .-> MY
```

**Flujo de login:** 1) Valliu (código + cédula) y enriquecimiento con SQL Server → 2) cédula en SQL Server si es de Mantenimiento → 3) tabla `usuarios` de MySQL (administradores). Si ninguna valida, se rechaza.

## 8. Dependencias

- **Runtime:** Node.js (versión `VERIFICAR`; Astro 5 requiere Node 18.20+/20.3+/22+) y Go 1.25.1.
- **Servicios externos:** Valliu, SQL Server, MySQL, `admon.sao6.com.co`, Google Fonts.
- **Librerías:** ver sección 3. En `go.mod` todas aparecen como `// indirect`; conviene ejecutar `go mod tidy`.
- **Archivos estáticos:** `public/` incluye el PDF del Reglamento Interno y logos.

## 9. Respaldos

No hay scripts ni documentación de respaldos en el repo. Todo `VERIFICAR`:

- **MySQL** es la única fuente de datos propia (solicitudes y administradores): requiere respaldo programado (dump/snapshot) y prueba de restauración periódica.
- **SQL Server y Valliu** son fuentes externas, de solo lectura desde esta app; su respaldo depende de sus dueños.
- **Adjuntos:** la tabla guarda nombres de archivos (`archivos_cargados`); no se encontró dónde se almacenan físicamente (`VERIFICAR`), y esa ubicación también debe respaldarse.
- **Configuración:** los `.env` no están versionados (correcto); guardar las variables en un gestor de secretos.
- **Código:** repositorio Git. RPO/RTO: `VERIFICAR`.

## 10. Riesgos

| # | Riesgo | Severidad | Evidencia | Mitigación sugerida |
|---|---|---|---|---|
| 1 | Los endpoints no validan sesión ni token; la identidad (cédula/código) viaja por query string y la sesión vive en `localStorage` | Alta | handlers, `api.service.ts` | Emitir token firmado (JWT/sesión) y autorizar por rol en backend |
| 2 | Verificación TLS desactivada hacia Valliu (`InsecureSkipVerify`) | Alta | `valliu_repository.go` | Instalar la CA correcta y activar la verificación |
| 3 | CORS abierto (`*`) y CSP con `unsafe-inline`/`unsafe-eval` y `localhost` | Media | `security.go` | Restringir al dominio del frontend |
| 4 | API key de Valliu enviada en la URL (queda en logs) y User-Agent suplantado como Postman | Media | `valliu_repository.go` | Usar solo cabecera; identificar el cliente |
| 5 | Logs con cédula y código de usuarios (datos personales) | Media | `autenticacion_usecase.go` | Enmascarar o eliminar datos personales de los logs |
| 6 | Fallos de conexión a BD solo se registran como advertencia; el API arranca degradado y responde ceros/vacío sin avisar | Media | `main.go` | Health check y fallar al iniciar o alertar |
| 7 | Funciones de crear/aprobar/rechazar sin implementar | Alta (funcional) | repo MySQL, `api.service.ts` | Completar y probar antes de producción |
| 8 | URL del API fija a `localhost` | Media | `api.service.ts` | Variable de entorno de build |
| 9 | Binario `backend/tmp_build.exe` versionado | Baja | árbol del repo | Eliminarlo y agregarlo a `.gitignore` |
| 10 | Sin pruebas, CI/CD, Dockerfile ni monitoreo | Media | árbol del repo | Pipeline mínimo (build + test + lint) |
| 11 | Sin dueño/suplente documentados: riesgo de dependencia en una persona | Media | — | Completar sección 11 |
| 12 | Los adjuntos pueden contener datos sensibles (incapacidades, etc.); almacenamiento sin definir | `VERIFICAR` | — | Definir ubicación, cifrado y retención |
| 13 | Poca separación `.env`: solo se ignoran `.env` y `.env.production` | Baja | `.gitignore` | Ignorar `.env.*` |

## 11. Responsables

| Rol | Nombre | Área / contacto |
|---|---|---|
| Dueño del sistema | `VERIFICAR` | `VERIFICAR` |
| Suplente | `VERIFICAR` | `VERIFICAR` |
| Dueño funcional (RR. HH.) | `VERIFICAR` | `VERIFICAR` |
| Dueños de Valliu / SQL Server / MySQL | `VERIFICAR` | `VERIFICAR` |

*(No se incluyen nombres ni correos personales; completarlos con roles o buzones institucionales.)*

## 12. Pendientes para cerrar la ficha

1. Confirmar la plantilla oficial y mover este contenido a ella.
2. Confirmar dueño, suplente y áreas.
3. Confirmar infraestructura (servidores, URLs, red) y proceso de despliegue.
4. Confirmar qué es "Valliu", si `SE_W0550` pertenece al ERP, y si Power BI consume estos datos.
5. Definir respaldos, almacenamiento de adjuntos, RPO y RTO.
6. Corregir los riesgos 1, 2, 7 y 8 antes de salir a producción.
