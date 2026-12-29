# discord-bot-go

Bot de Discord desarrollado en **Go 1.25** con **Arquitectura Limpia (Hexagonal + Event-Driven)**, flujo **GitFlow**, agentes automatizados de revisión/calidad y pipelines de **CI/CD** en GitHub Actions.

## Features Principales

1. **Modo Ponencia Virtual (`internal/application/lecture`):** Silencia automáticamente (`Server Mute`) a todos los asistentes de un canal de voz excepto a la lista blanca de ponentes/roles autorizados, reaccionando en tiempo real a entradas y salidas.
2. **Reproductor de Música Multi-Fuente (`internal/application/music`):** Arquitectura plug-in con soporte para YouTube, Spotify, Tidal y más a través de **Lavalink v4 + LavaSrc (`DisGoLink`)**, con gestión de colas y control de reproducción.
3. **Sistema de Puntuación + Audios Personalizados (`internal/application/scoring`):** Motor de puntos por interacciones (mensajes con anti-spam, reacciones y actividad en voz) canjeables para subir audios al **Soundboard de Discord** con validación estricta de formato, tamaño y duración.

## Documentación

* [Requisitos de Cuentas, Claves y Permisos](docs/REQUIREMENTS.md)
* [Arquitectura Limpia y Decisiones de Diseño (ADRs)](docs/ARCHITECTURE.md)
* [Guía de GitFlow y Controles de Calidad](docs/GITFLOW.md)

## Ejecución Rápida con Docker (Sin instalar Go local)

```bash
# Ejecutar todas las pruebas (unitarias + E2E) con race detector
docker run --rm -v "${PWD}:/src" -w /src golang:1.25 go test -race -v -cover ./...

# Compilar binario
docker run --rm -v "${PWD}:/src" -w /src golang:1.25 go build ./cmd/bot

# Levantar bot + Lavalink v4
cp .env.example .env
cp lavalink/application.yml.example lavalink/application.yml
docker compose up --build
```

## Agentes de Revisión y Calidad
El repositorio incluye reglas y skills especializados bajo `.agents/`:
* **Code Reviewer:** `.agents/skills/code-reviewer/SKILL.md`
* **Quality Auditor:** `.agents/skills/quality-auditor/SKILL.md`
* **Reglas de Arquitectura y GitFlow:** `AGENTS.md`, `.agents/rules/`
