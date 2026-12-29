# Reglas del Proyecto — Discord Bot en Go

Este repositorio implementa un bot de Discord en **Go** siguiendo **Arquitectura Limpia (Hexagonal + Event-Driven)**, **GitFlow** y controles estrictos de calidad.

## Principios Obligatorios
1. **Separación estricta de capas:**
   - `internal/domain`: entidades, reglas de negocio y errores tipados. Cero dependencias externas (solo biblioteca estándar de Go).
   - `internal/ports`: interfaces que definen los contratos con el mundo exterior (Discord, almacenamiento, música, event bus).
   - `internal/application`: casos de uso y suscriptores de eventos que dependen únicamente de `domain` y `ports`.
   - `internal/adapters`: implementaciones concretas (DisGo, Lavalink/DisGoLink, almacenamiento, adaptadores fake para E2E).
2. **Pruebas obligatorias:** Todo feature debe incluir pruebas unitarias (`*_test.go`) y pruebas E2E (`tests/e2e/*_test.go`) que pasen con `-race`.
3. **Documentación obligatoria:** Cada feature debe tener su documento técnico en `docs/features/` y actualizar `docs/REQUIREMENTS.md` si requiere nuevos permisos, intents o credenciales.
4. **GitFlow:** Nunca commitear features directamente en `main`. Desarrollar en `feature/<nombre>` desde `develop` e integrar mediante Pull Request sujeto a CI/CD.
5. **Revisión por Agentes:** Antes de aprobar o fusionar cualquier PR, aplicar los checklists de los agentes:
   - `.agents/skills/code-reviewer/SKILL.md`
   - `.agents/skills/quality-auditor/SKILL.md`
