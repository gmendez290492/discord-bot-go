---
description: Reglas de GitFlow, pruebas unitarias/E2E y documentación obligatoria por feature.
---

# GitFlow & Testing Standards

1. **Ramas GitFlow:**
   - `main`: código estable de producción.
   - `develop`: rama de integración de features.
   - `feature/<slug>`: nueva funcionalidad derivada de `develop` con PR hacia `develop`.
   - `release/vX.Y.Z`: preparación de release hacia `main` y back-merge a `develop`.
   - `hotfix/<slug>`: corrección crítica desde `main` con merge a `main` y `develop`.
2. **Pruebas obligatorias por feature:**
   - Unitarias table-driven en `internal/application/<feature>/*_test.go` y `internal/domain/*_test.go`.
   - End-to-End en `tests/e2e/<feature>_e2e_test.go` ejercitando el EventBus y adaptadores fake/in-memory sin dependencia de red externa.
3. **Documentación obligatoria:**
   - Cada feature debe documentarse en `docs/features/<feature>.md` incluyendo: comandos, eventos escuchados, permisos Discord, diagrama o flujo y casos borde.
