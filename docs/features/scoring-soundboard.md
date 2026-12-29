# Feature 3: Sistema de Puntuación por Interacciones y Audios Personalizados (Soundboard)

## Descripción
Recompensa la participación activa en el servidor mediante puntos con protección anti-spam y permite canjearlos para subir audios personalizados directamente al **Soundboard oficial de Discord**.

## Reglas de Puntuación (Configurables por Variables de Entorno)
* **Mensaje en canal de texto (`message.created`):** +5 pts por mensaje (cooldown por defecto: `60s`, ignora bots).
* **Reacción recibida (`reaction.added`):** +3 pts para el autor del mensaje (ignora bots y auto-reacciones).
* **Tope diario (`DailyCap`):** máximo 500 pts por usuario por día UTC (se reinicia automáticamente a las `00:00 UTC`).
* **Costo de subida de audio (`AudioUploadCost`):** 100 pts por defecto.

## Validaciones Previas a la API de Discord Soundboard
Antes de consumir `POST /api/v10/guilds/{guild.id}/soundboard-sounds`:
1. Nombre entre `2` y `32` caracteres.
2. Formato soportado: `MP3` (`audio/mpeg`) o `OGG` (`audio/ogg`).
3. Tamaño máximo: `512 KB`.
4. Duración máxima: `5.2 segundos`.
5. Volumen en rango `[0.0, 1.0]`.

## Protección Transaccional (Rollback Atómico)
* Lock por usuario (`guildID:userID`) para evitar condiciones de carrera (*double-spend*).
* Si la API de Discord falla (slots de Soundboard llenos, `403 Missing Permissions`, timeout de red), los puntos descontados se **reembolsan automáticamente**.
* Cada subida exitosa se registra en `SoundAuditRepository` y publica `soundboard.sound_uploaded` en el EventBus.

## Comandos Previstos (Slash Commands)
* `/puntos [usuario]` — Consulta saldo actual, puntos ganados hoy y audios subidos.
* `/leaderboard` — Muestra el top de usuarios del servidor.
* `/audio subir archivo:<mp3|ogg> nombre:<str> [emoji]` — Canjea puntos y sube el audio al Soundboard.

## Requisitos en Discord
* Permisos: `Create Guild Expressions` (`CREATE_GUILD_EXPRESSIONS`) y `Manage Guild Expressions`.
* Intents estándar: `GuildMessages`, `GuildMessageReactions`.

## Pruebas
* **Unitarias:** `internal/domain/scoring_test.go`, `internal/adapters/storage/memory_scoring_repo_test.go`, `internal/adapters/discord/soundboard_adapter_test.go`, `internal/application/scoring/service_test.go`
* **E2E:** `tests/e2e/scoring_e2e_test.go`
