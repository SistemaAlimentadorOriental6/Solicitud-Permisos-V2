# Runbook — Solicitud de Permisos SAO6

Audiencia: una persona que no conoce la app. Si algo de este documento falla o es ambiguo, **se corrige el documento** (ver `SIMULACRO.md`), no se explica de palabra.

Leyenda: ✅ verificado ejecutando los comandos · ⚠️ [COMPLETAR] dato que solo el dueño del proyecto conoce.

## 0. Qué es
- **Frontend**: Astro 5 (sitio estático) en la raíz. Páginas: login, inicio, permisos, solicitudes, reglamento-interno, admin.
- **Backend**: Go (`backend/`, módulo `github.com/sao6/backend`, Clean Architecture). Puerto por defecto `8080`.
- **Fuentes de datos** (el backend usa las tres):
  | Fuente | Para qué | Variables |
  |---|---|---|
  | MySQL | tablas `solicitudes_permisos` y `usuarios` | `MYSQL_*` |
  | SQL Server | tabla `SE_W0550`; login de mantenimiento/admin | `SQL_SERVER_*` |
  | Valliu (API externa) | validar empleados | `VALLIU_*` |
- Endpoints: `POST /api/login`, `GET /api/estadisticas`, `GET /api/estadisticas/semanal`, `GET /api/solicitudes`.
- **No existe** archivo de despliegue automático (`.github/workflows` no está en el repo). El despliegue hoy es manual (sección 3).

## 1. Requisitos
| Herramienta | Versión | Verificar |
|---|---|---|
| Node.js | 20+ (probado con 22) | `node -v` |
| pnpm | 10+ | `pnpm -v` (instalar: `npm i -g pnpm`) |
| Go | 1.24+ (`go.mod` dice 1.25.1; con 1.24.7 compiló ✅) | `go version` |
| Acceso de red a MySQL, SQL Server y Valliu | — | ⚠️ [COMPLETAR: VPN/IP permitidas] |
| Credenciales de las 3 fuentes | — | ⚠️ [COMPLETAR: quién las entrega y cómo] |

## 2. Instalar y correr en local
```bash
git clone https://github.com/sistemaalimentadororiental6/solicitud-permisos-v2.git
cd solicitud-permisos-v2
```
Frontend:
```bash
pnpm install --frozen-lockfile   # ✅ ignora el aviso "Ignored build scripts"; no hace falta aprobar nada
pnpm dev                          # http://localhost:4321
```
Backend (otra terminal):
```bash
cd backend
cp .env.example .env              # completar valores (ver sección 7)
go run ./cmd/api                  # http://localhost:8080
```
**Verificación**
```bash
curl http://localhost:8080/api/estadisticas
```
- Con MySQL conectado → cifras reales.
- Sin MySQL → responde `{"estadisticas":{"totales":0,...}}` y el log dice `Advertencia: No se pudo conectar a MySQL`. **El backend arranca igual aunque fallen las bases**: respuesta en ceros ≠ sistema sano; revisar el log.
- Login sin credenciales válidas → `401 credenciales inválidas`. Log `[LOGIN] Paso 1/2` indica qué fuente falló.

## 3. Desplegar (manual)
⚠️ [COMPLETAR: dónde corre producción — servidor/hosting, URL, sistema operativo, proceso (systemd/IIS/Docker), quién tiene acceso].

Pasos genéricos, ya comprobados que compilan:
1. Actualizar código: `git pull origin main` (⚠️ [COMPLETAR: rama de producción; hoy solo se conoce el commit inicial].)
2. Frontend: `pnpm install --frozen-lockfile && pnpm build` → carpeta `dist/` (✅ 9 páginas). Servir `dist/` con cualquier servidor web estático.
3. Backend: `cd backend && go build -o sao6-api ./cmd/api` → binario `sao6-api`. Ejecutarlo con `backend/.env` junto al binario (o con las variables en el entorno).
4. **Bloqueante antes de producción**: el frontend llama a `http://localhost:8080` fijo (`src/services/api.service.ts:3`, `src/pages/login.astro:208`) y el CSP lo repite (`backend/internal/infrastructure/middleware/security.go`, `connect-src`). Hay que cambiar esas URLs a la de producción y reconstruir, o poner un proxy inverso en el mismo dominio. Pendiente de convertir en variable de entorno (`PUBLIC_API_URL`).
5. Verificar (sección 4).

## 4. Revisar que está sano
```bash
curl -i https://<dominio>/api/estadisticas
```
Checklist: responde 200 · el log del backend NO contiene `Advertencia: No se pudo conectar` · login con un usuario de prueba entra · la tarjeta de estadísticas muestra cifras distintas de cero (si hay datos).
Logs: salida estándar del proceso del backend ⚠️ [COMPLETAR: dónde se guardan].

## 5. Respaldo
El código vive en GitHub. **Lo que hay que respaldar son los datos y los secretos**, no el binario:
| Qué | Cómo | Frecuencia |
|---|---|---|
| MySQL (`solicitudes_permisos`, `usuarios`) | `mysqldump -h $MYSQL_HOST -u $MYSQL_USER -p --single-transaction $MYSQL_DB > respaldo_$(date +%F).sql` | ⚠️ [COMPLETAR] diaria sugerida |
| SQL Server (`SE_W0550`) y Valliu | Son sistemas de otros; confirmar quién los respalda | ⚠️ [COMPLETAR] |
| `backend/.env` | Guardar en gestor de contraseñas del equipo (no en Git) | al cambiar |
Guardar respaldos fuera del servidor de producción. Probar una restauración al menos 1 vez por trimestre.

## 6. Restaurar
1. Parar el backend.
2. Restaurar MySQL en una base vacía: `mysql -h $MYSQL_HOST -u $MYSQL_USER -p $MYSQL_DB < respaldo_AAAA-MM-DD.sql`
3. Colocar `backend/.env`, arrancar backend, ejecutar la sección 4.
4. Código: `git clone` + sección 2/3. Volver a una versión anterior: `git checkout <commit>` y recompilar.
⚠️ [COMPLETAR] el esquema SQL (CREATE TABLE) no está en el repo; sin un dump no se puede recrear la base desde cero. Añadir `docs/schema.sql`.

## 7. Variables de entorno (`backend/.env`)
Ver `backend/.env.example`. Trampas conocidas:
- `SQL_SERVER__PASSWORD` lleva **doble** guion bajo (así lo lee el código).
- `VALLIU_BASE_URL` debe incluir `https://`; vacío da `unsupported protocol scheme ""`.
- Vacíos en `SQL_SERVER_PORT` dan `invalid tcp port ''`.
- `.env` está en `.gitignore`; nunca subirlo.

## 8. Dar y quitar accesos (GitHub)
Repositorio: `sistemaalimentadororiental6/solicitud-permisos-v2`.
**Dar acceso**
1. Quien aprueba (⚠️ [COMPLETAR: nombre/cargo]) confirma por escrito el motivo y el rol.
2. GitHub → repo → Settings → Collaborators and teams → Add people → rol: `Read` (consulta), `Write` (desarrolla), `Admin` (solo dueños). Mínimo necesario.
3. La persona debe tener 2FA activo.
4. Entregar secretos de `.env` solo si va a correr el backend, por el gestor de contraseñas, nunca por chat/correo.
**Quitar acceso** (el mismo día de la salida)
1. Remover en Settings → Collaborators (o del equipo de la organización).
2. Si conocía `.env` o claves de producción: **rotar** contraseñas MySQL/SQL Server/Valliu y actualizar `.env`.
3. Revisar ramas/PRs abiertos suyos y reasignar.
4. Registrar fecha y quién lo hizo ⚠️ [COMPLETAR: dónde].
**Auditoría trimestral**: Settings → Collaborators; quitar a quien ya no trabaja en el proyecto.

## 9. Problemas conocidos (deuda)
- `backend/tmp_build.exe` está versionado: debería borrarse y ponerse en `.gitignore`.
- CORS abierto (`Access-Control-Allow-Origin: *`) — restringir al dominio de producción.
- `README.md` raíz es la plantilla de Astro; apuntar a este runbook.
- Sin CI: añadir `.github/workflows` con `pnpm build` y `go build ./...` como mínimo.
