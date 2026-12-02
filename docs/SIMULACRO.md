# Simulacro de empleado nuevo — registro de atascos

Método: ejecutar el RUNBOOK literalmente, sin conocimiento previo, en un contenedor limpio (Linux, Node 22, pnpm 10, Go 1.24.7, sin `.env` ni acceso a las bases). Cada atasco = un hueco del documento. **Estado "Corregido" = ya se editó el documento/repo; no se resuelve de palabra.**

## Resultado de la ejecución (2026-12-02)
| Paso | Resultado |
|---|---|
| `pnpm install --frozen-lockfile` | OK, con aviso "Ignored build scripts" |
| `pnpm build` | OK, 9 páginas |
| `go build ./cmd/api` | OK (descarga módulos; go.mod pide 1.25.1, funcionó con 1.24.7) |
| Arrancar backend sin `.env` | Arranca; log "No se pudo conectar a MySQL ... :0" |
| `GET /api/estadisticas` | 200 con ceros (parece "sano" pero no lo está) |
| Login | 401; log: Valliu `unsupported protocol scheme ""`, SQL Server `invalid tcp port ''` |
| Despliegue real / backup / restore | **No ejecutable**: faltan datos (ver huecos H1–H4) |

## Huecos encontrados y su corrección
| # | Atasco | Corrección |
|---|---|---|
| A1 | No existía `.env` de ejemplo; imposible saber qué variables poner | Creado `backend/.env.example` |
| A2 | `README.md` es la plantilla de Astro, no dice nada del backend ni del despliegue | Runbook creado; pendiente apuntar README a `docs/RUNBOOK.md` |
| A3 | Respuesta en ceros parece éxito | RUNBOOK §2 y §4 explican que ceros + advertencia en log = fallo |
| A4 | Variable `SQL_SERVER__PASSWORD` (doble `_`) induce a error | Documentada en §7 y en `.env.example` |
| A5 | `VALLIU_BASE_URL` sin `https://` da error críptico | Documentado en §7 |
| A6 | Aviso de pnpm "approve-builds" asusta | RUNBOOK §2: se ignora |
| A7 | URL `http://localhost:8080` fija en frontend y CSP: el despliegue "funciona" local y falla en producción | RUNBOOK §3 paso 4 como bloqueante; **pendiente de código** (`PUBLIC_API_URL`) |
| A8 | `.vscode/launch.json` y README hablan solo de frontend | Cubierto en RUNBOOK §2 |

## Huecos que solo el dueño puede cerrar (marcados ⚠️ en el runbook)
- H1: dónde/cómo corre producción (servidor, proceso, URL, rama).
- H2: dónde están los logs y quién respalda SQL Server/Valliu.
- H3: esquema SQL de `solicitudes_permisos` y `usuarios` (no está en el repo) → `docs/schema.sql`.
- H4: quién aprueba accesos y dónde se registran altas/bajas; red/VPN necesaria; cómo se entregan credenciales.
**Siguiente simulacro**: cuando H1–H4 estén completos, una persona real que no conozca la app despliega solo con el runbook y anota cada atasco en esta tabla.

## Revisión "IA como lector nuevo" — qué falta o es ambiguo
1. **Despliegue sin destino** (H1): "servir `dist/` con cualquier servidor" no es un paso ejecutable; falta el comando/ubicación exacta.
2. **Rama de producción**: el repo solo tiene un commit (`Init`); no se define flujo de ramas ni cómo se versiona un release ni cómo volver atrás (solo `git checkout`).
3. **Backend como servicio**: no hay unidad systemd/IIS/Docker; no se dice cómo reiniciarlo ni que se reinicie solo.
4. **Sin endpoint de salud**: la verificación depende de leer logs; sugerir `/api/health` que haga ping a las 3 fuentes.
5. **Respaldo**: "frecuencia sugerida" no es decisión tomada; falta retención, ubicación y dueño. Falta probar que el `mysqldump` funciona con los permisos del usuario `MYSQL_USER`.
6. **Restauración imposible desde cero** sin esquema (H3).
7. **Secretos**: se dice "gestor de contraseñas" pero no cuál; ⚠️ definir.
8. **Rotación de claves** al quitar accesos: faltan los pasos concretos por cada sistema (MySQL `ALTER USER`, SQL Server, Valliu).
9. **Versiones**: `go.mod` exige 1.25.1 pero se probó 1.24.7; confirmar cuál es la oficial y fijarla.
10. **Seguridad**: CORS `*`, `tmp_build.exe` versionado, sin CI (RUNBOOK §9).
11. **Roles GitHub**: ¿protección de rama `main` y revisión obligatoria de PR? No definido.
12. Términos sin definir: "Valliu", "SE_W0550", "Mantenimiento/Admin" — añadir un glosario de una línea cada uno.
