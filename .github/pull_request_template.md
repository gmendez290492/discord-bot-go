## Resumen del Cambio
Describe qué funcionalidad o corrección introduce este Pull Request y a qué feature corresponde.

## Tipo de Cambio (GitFlow)
- [ ] `feature/*` → Nueva funcionalidad hacia `develop`
- [ ] `fix/*` / `bugfix/*` → Corrección hacia `develop`
- [ ] `release/*` → Preparación de release hacia `main`
- [ ] `hotfix/*` → Corrección urgente hacia `main` y `develop`
- [ ] `chore/*` / `docs/*` → Mantenimiento o documentación

## Checklist de Calidad Obligatorio
- [ ] Respeta Arquitectura Limpia (`internal/domain` y `internal/application` sin imports de SDKs externos de Discord).
- [ ] Incluye pruebas unitarias (`*_test.go`) ejecutadas con `-race`.
- [ ] Incluye o actualiza pruebas E2E (`tests/e2e/*_test.go`).
- [ ] Documentación del feature creada o actualizada en `docs/`.
- [ ] Sin secretos, tokens ni credenciales hardcodeadas.
- [ ] Revisión ejecutada con los agentes `.agents/skills/code-reviewer` y `.agents/skills/quality-auditor`.
