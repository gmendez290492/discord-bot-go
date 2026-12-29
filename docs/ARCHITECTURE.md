# Arquitectura del Sistema (Arquitectura Limpia + Event-Driven)

## 1. Principios de Diseño

El bot sigue **Arquitectura Hexagonal (Puertos y Adaptadores)** combinada con un **Event Bus interno tipado**. El objetivo es que toda la lógica de negocio sea 100% agnóstica al SDK de Discord y pueda probarse tanto con pruebas unitarias como con pruebas End-to-End (E2E) en memoria sin depender de red externa.

### Capas del Proyecto

| Capa | Paquete | Responsabilidad | Dependencias permitidas |
| :--- | :--- | :--- | :--- |
| **Dominio** | `internal/domain` | Entidades, invariantes, tipos de eventos y errores tipados | Solo biblioteca estándar de Go |
| **Puertos** | `internal/ports` | Interfaces de entrada y salida (`EventBus`, `VoiceModerator`, `MusicEngine`, `SoundboardUploader`, repositorios) | `internal/domain` + stdlib |
| **Aplicación** | `internal/application/*` | Casos de uso, orquestación concurrente y suscriptores de eventos | `internal/domain`, `internal/ports` + stdlib |
| **Adaptadores** | `internal/adapters/*` | Implementaciones reales (`DisGo`, `Lavalink`, persistencia) y adaptadores `fake` para E2E | Cualquier librería externa + `ports` / `domain` |
| **Composición** | `cmd/bot` | Inyección de dependencias, carga de configuración y apagado limpio (`SIGTERM`/`SIGINT`) | Todos los paquetes internos |

---

## 2. Flujo de Eventos

```mermaid
flowchart LR
    DiscordGW["Discord Gateway / Slash Commands"] --> AdapterIn["Discord Inbound Adapter"]
    AdapterIn --> EventBus["InMemory EventBus (Pub/Sub)"]
    EventBus --> Lecture["Lecture Service (Feature 1)"]
    EventBus --> Scoring["Scoring Service (Feature 3)"]
    AdapterIn --> Music["Music Service (Feature 2)"]
    Lecture --> PortsOut["Outbound Ports"]
    Music --> PortsOut
    Scoring --> PortsOut
    PortsOut --> DiscordOut["Discord REST / Lavalink / Storage"]
```

### Garantías del Event Bus (`internal/application/eventbus`)
* Seguro para concurrencia (`sync.RWMutex` + copia de slice de suscriptores al publicar).
* Aislamiento de fallos: si un suscriptor retorna error o hace `panic`, se recupera (`recover`), se registra con `log/slog` y el resto de suscriptores continúa ejecutándose.
* Respeta cancelación de `context.Context`.

---

## 3. Decisiones de Arquitectura (ADRs)

### ADR-001: Elección de `DisGo` frente a `DiscordGo` como adaptador Discord
* **Decisión:** Adoptar `github.com/disgoorg/disgo` como adaptador oficial de Discord, siempre detrás de interfaces en `internal/ports`.
* **Razones:** Modularidad basada en structs/interfaces, soporte nativo a `log/slog` y `context.Context`, cobertura moderna del Soundboard API y compatibilidad directa con `DisGoLink v4`.

### ADR-002: Reproductor de Música con Arquitectura Plug-in + Lavalink v4 / LavaSrc
* **Decisión:** Definir un puerto `ports.MusicEngine` y usar **Lavalink v4** con `youtube-plugin` + `LavaSrc` como motor principal vía cliente HTTP/WS compatible con Lavalink v4 / `DisGoLink`.
* **Razones:** Descarga el procesamiento de audio Opus fuera del proceso Go, unifica YouTube, Spotify, Tidal, Apple Music y Deezer bajo una sola API de carga de pistas y permite sustituir o simular el motor en pruebas E2E mediante `FakeMusicEngine`.

### ADR-003: Validación Local + Rollback Atómico en Subida de Audios (Soundboard)
* **Decisión:** Validar formato (MP3/OGG), tamaño (≤ 512 KB), duración (≤ 5.2 s) y nombre (2–32 caracteres) en dominio antes de invocar la API REST de Discord; descontar puntos y reembolsar automáticamente si Discord rechaza la subida.
* **Razones:** Evita pérdida de puntos ante errores transitorios de red o límites de slots del servidor.
