# Plan de incorporación — nueva persona en el proyecto

Responsable de acompañar: ⚠️ [COMPLETAR]. Regla: todo lo que la persona pregunte y no esté en `RUNBOOK.md` se **añade al runbook** ese mismo día.

## Día 1 — Que pueda ver la app funcionando
- [ ] Accesos: invitación a GitHub con 2FA (RUNBOOK §8), acceso al gestor de contraseñas.
- [ ] Instalar Node, pnpm, Go (RUNBOOK §1) y VS Code (el repo recomienda extensiones en `.vscode/extensions.json`).
- [ ] Clonar y levantar frontend + backend siguiendo **solo** el RUNBOOK §2. Sin ayuda salvo bloqueo > 30 min.
- [ ] Ver `curl /api/estadisticas` y la pantalla de login.
- [ ] Leer `README-DESING.md` (diseño) y la sección 0 del runbook.
- [ ] Entregable: mensaje al responsable con "funciona" o la lista de pasos que fallaron.

## Semana 1 — Que entienda el sistema
- [ ] Recorrer el código: `src/pages` (pantallas), `src/services/api.service.ts`, `backend/internal/{domain,usecase,infrastructure}`.
- [ ] Seguir un flujo completo: login → estadísticas → listado de solicitudes (de la pantalla al SQL).
- [ ] Conocer las 3 fuentes de datos y quién administra cada una.
- [ ] Ejecutar `pnpm build` y `go build` y hacer el despliegue de prueba (RUNBOOK §3) en un entorno no productivo.
- [ ] Primera tarea pequeña (p. ej. corregir un ítem de RUNBOOK §9) con PR revisado.
- [ ] Hacer una restauración de respaldo en entorno de prueba (RUNBOOK §6).

## Mes 1 — Que pueda operar con autonomía
- [ ] Entrega una funcionalidad o corrección mediana con PR revisado.
- [ ] Participa en un despliegue a producción acompañada/o y luego lo hace sola/o.
- [ ] Sabe diagnosticar con los logs `[LOGIN]` y las advertencias de conexión.
- [ ] Revisa el runbook y propone al menos 3 mejoras (se aplican en el documento).
- [ ] Conversación de cierre: qué le costó, qué faltaba → actualizar este plan.
