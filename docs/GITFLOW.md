# Guía de GitFlow y Controles de Calidad

Este proyecto sigue estrictamente **GitFlow** con validación automatizada en cada Pull Request.

## Ramas Principales
* `main`: código estable listo para producción. Nunca se hacen commits directos de features.
* `develop`: rama principal de integración donde convergen todos los features aprobados.

## Ramas de Soporte
* `feature/<nombre>`: nace desde `develop` y se integra mediante Pull Request hacia `develop`.
* `fix/<nombre>` o `bugfix/<nombre>`: correcciones sobre `develop`.
* `release/vX.Y.Z`: nace desde `develop`, congela cambios para pruebas finales y se integra a `main` (con tag `vX.Y.Z`) y back-merge a `develop`.
* `hotfix/<nombre>`: nace desde `main` para correcciones urgentes y se integra tanto a `main` como a `develop`.

## Ciclo de Desarrollo por Feature
1. Crear rama desde `develop`:
   ```bash
   git checkout develop
   git pull origin develop
   git checkout -b feature/<nombre>
   ```
2. Implementar dominio, puertos, casos de uso, adaptadores, **pruebas unitarias** y **pruebas E2E**.
3. Crear o actualizar la documentación en `docs/features/<nombre>.md`.
4. Ejecutar auditoría local con los agentes:
   * `.agents/skills/code-reviewer/SKILL.md`
   * `.agents/skills/quality-auditor/SKILL.md`
5. Abrir Pull Request hacia `develop` usando la plantilla `.github/pull_request_template.md`.
6. Verificar que todos los workflows de GitHub Actions (`CI` y `PR Quality & GitFlow Guard`) pasen en verde antes de fusionar.
