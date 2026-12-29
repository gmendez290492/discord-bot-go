# Feature 2: Reproductor de Música Multi-Fuente (Arquitectura Plug-in + Lavalink v4)

## Alternativas Evaluadas (System Design)

| Alternativa | Descripción | Ventajas | Desventajas |
| :--- | :--- | :--- | :--- |
| **A. Lavalink v4 + LavaSrc (Elegida)** | Servidor dedicado de audio Opus en Docker controlado desde Go vía REST/WS (`LavalinkAdapter` / `DisGoLink`). | Baja carga en CPU de Go, soporte unificado para YouTube, Spotify, Tidal, Apple Music, Deezer y SoundCloud; escalable. | Requiere contenedor Lavalink adicional (`docker-compose.yml`). |
| **B. Pipeline local (`yt-dlp` + `ffmpeg`)** | Subprocesos nativos ejecutados desde el binario Go. | Sin dependencia de JVM/Lavalink. | Alto consumo de CPU por canal simultáneo, más frágil ante bloqueos de YouTube y requiere integraciones manuales por plataforma. |
| **C. Arquitectura Plug-in (`ports.MusicEngine`)** | Combina la interfaz agnóstica del dominio con el adaptador principal Lavalink v4 y permite añadir otros adaptadores después. | Máxima testabilidad y cero acoplamiento del dominio al proveedor de audio. | Ninguna relevante. |

> **Nota sobre Spotify y Tidal:** Por restricciones de DRM/ToS, Spotify y Tidal no entregan streams de audio crudo a bots de Discord. **LavaSrc** extrae los metadatos oficiales (título, artista, ISRC, carátula) y realiza *mirroring* automático hacia los `providers` configurados en `lavalink/application.yml` (`ytmsearch:` / `ytsearch:`).

## Arquitectura y Puertos
* **Dominio:** `internal/domain/music.go` (`AudioSource`, `DetectAudioSource`, `Track`, `GuildQueue`)
* **Puertos:** `internal/ports/music.go` (`TrackResolver`, `AudioStreamer`, `MusicEngine`, `QueueRepository`)
* **Casos de uso:** `internal/application/music/service.go` (`Enqueue`, `Skip`, `OnTrackEnded`, `Pause`, `Resume`, `Stop`, `SetVolume`, `GetQueue`)
* **Adaptador Lavalink v4:** `internal/adapters/music/lavalink_adapter.go` (API REST v4 `/v4/loadtracks` y `/v4/sessions/{id}/players/{guildId}`)

## Comandos Previstos (Slash Commands)
* `/music play query:<url|busqueda>` — Soporta YouTube, Spotify, Tidal, Apple Music, Deezer, SoundCloud o búsqueda por texto.
* `/music pause` / `/music resume` — Pausa o reanuda la reproducción.
* `/music skip` — Salta a la siguiente pista de la cola.
* `/music queue` — Muestra la pista actual y las siguientes en cola.
* `/music volume nivel:<0-100>` — Ajusta el volumen.
* `/music stop` — Detiene el reproductor y limpia la cola.

## Requisitos de Configuración
Ver `docs/REQUIREMENTS.md` y `lavalink/application.yml.example`:
* `LAVALINK_HOST`, `LAVALINK_PASSWORD`
* `SPOTIFY_CLIENT_ID`, `SPOTIFY_CLIENT_SECRET` (para Spotify)
* `TIDAL_TOKEN` (opcional para consultas autenticadas en Tidal)
* Permisos Discord: `Connect`, `Speak` + Intent `GuildVoiceStates`.

## Pruebas
* **Unitarias:** `internal/domain/music_test.go`, `internal/adapters/storage/memory_queue_repo_test.go`, `internal/adapters/music/lavalink_adapter_test.go`, `internal/application/music/service_test.go`
* **E2E:** `tests/e2e/music_e2e_test.go`
