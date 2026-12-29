# Feature 1: Modo Ponencia Virtual (Mute Selectivo por Canal)

## Descripción
Permite convertir cualquier canal de voz de Discord en una sala de ponencia virtual donde **todos los asistentes quedan silenciados en servidor (`Server Mute`) automáticamente excepto los usuarios y roles incluidos en la lista blanca** (ponentes y moderadores).

## Comandos Previstos (Slash Commands)
* `/ponencia iniciar canal:<voice> ponentes:<usuarios/roles>` — Activa la ponencia y silencia a los participantes actuales fuera de la whitelist.
* `/ponencia permitir canal:<voice> usuario:<@usuario>` — Otorga la palabra en vivo (ronda de preguntas) y desmutea inmediatamente.
* `/ponencia revocar canal:<voice> usuario:<@usuario>` — Retira la palabra y vuelve a silenciar si continúa en el canal.
* `/ponencia detener canal:<voice>` — Finaliza la ponencia y desmutea únicamente a quienes fueron silenciados por el bot.
* `/ponencia estado canal:<voice>` — Consulta ponentes autorizados y asistentes silenciados.

## Eventos Escuchados
* `voice.state_changed` (`VoiceStateUpdate` de Discord):
  * **Ingreso al canal en ponencia:** silencia automáticamente si no es bot, no está en la lista blanca y no estaba silenciado manualmente.
  * **Salida hacia otro canal normal:** desmutea automáticamente si fue silenciado por el bot (`muted_by_bot`).

## Permisos Requeridos en Discord
* `MUTE_MEMBERS` (`Mute Members`)
* Intent `GuildVoiceStates` (estándar) y `GuildMembers` (recomendado para validación por roles)
* El rol del bot debe ubicarse por encima de los roles de los asistentes.

## Casos Borde Contemplados
* **Silencios manuales previos:** el bot rastrea `MutedByBotUser` para nunca quitar un silencio que un moderador humano haya aplicado manualmente.
* **Concurrencia y Rate Limits:** un *worker pool* limitado (`maxConcurrency = 4`) y locks por canal (`guildID:channelID`) evitan condiciones de carrera y saturación de la API REST.
* **Bots en el canal:** otros bots (p. ej. música) son ignorados por defecto.

## Pruebas
* **Unitarias:** `internal/application/lecture/service_test.go`
* **E2E:** `tests/e2e/lecture_e2e_test.go`
