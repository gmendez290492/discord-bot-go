# Requisitos para Desarrollar y Operar el Bot

Este documento detalla todas las cuentas, claves, permisos, intents y herramientas necesarias para desarrollar, probar y desplegar las funcionalidades del bot.

---

## 1. Cuentas y Credenciales Externas

### A. Discord Developer Portal (Obligatorio)
1. Ingresa al [Discord Developer Portal](https://discord.com/developers/applications) con tu cuenta de Discord.
2. Haz clic en **New Application** y asigna un nombre al bot.
3. En **General Information**, copia el **Application ID** → variable `DISCORD_APP_ID`.
4. En la pestaña **Bot**:
   * Haz clic en **Reset Token** y guarda el token generado → variable `DISCORD_BOT_TOKEN`.
   * *(Seguridad)* Nunca subas el token a Git. Usa `.env` (ignorado por `.gitignore`) o GitHub Secrets.
5. Activa el **Modo Desarrollador** en tu cliente de Discord (*Ajustes → Avanzado → Modo desarrollador*) para copiar el ID de tu servidor de pruebas → variable `DISCORD_TEST_GUILD_ID`.

### B. Spotify Developer Dashboard (Requerido para Feature 2 — Spotify en LavaSrc)
1. Ingresa al [Spotify Developer Dashboard](https://developer.spotify.com/dashboard).
2. Crea una aplicación nueva (tipo Web API).
3. Copia **Client ID** y **Client Secret** → variables `SPOTIFY_CLIENT_ID` y `SPOTIFY_CLIENT_SECRET`.
4. Configúralas en `lavalink/application.yml` (copiando `lavalink/application.yml.example`).

### C. Tidal / YouTube en Lavalink v4 (Opcional según fuente en Feature 2)
* **YouTube:** Gestionado por `dev.lavalink.youtube:youtube-plugin` dentro de Lavalink v4. Para producción con alto tráfico se recomienda configurar OAuth/PO-Token según la documentación oficial del plugin.
* **Tidal:** Habilitado en `LavaSrc` (`sources.tidal: true`). Puede requerir un `TIDAL_TOKEN` si se desean consultas autenticadas; las pistas se resuelven vía metadatos/ISRC hacia los `providers` configurados en Lavalink.
* **Lavalink Password:** Contraseña compartida entre el contenedor de Lavalink y el bot → variable `LAVALINK_PASSWORD`.

---

## 2. Permisos de Discord (OAuth2 URL Generator)

En **Developer Portal → OAuth2 → URL Generator**, selecciona:

### Scopes
* `bot`
* `applications.commands` (indispensable para Slash Commands `/ponencia`, `/music`, `/puntos`, `/audio`)

### Permisos por Feature
| Feature | Permisos de Discord Requeridos | Motivo |
| :--- | :--- | :--- |
| **Base** | `View Channels`, `Send Messages`, `Embed Links`, `Read Message History` | Responder comandos y leer eventos en canales permitidos |
| **Feature 1: Modo Ponencia** | `Mute Members` (`MUTE_MEMBERS`) | Aplicar y retirar `Server Mute` en canales de voz |
| **Feature 2: Música** | `Connect`, `Speak` | Conectarse al canal de voz y transmitir audio desde Lavalink |
| **Feature 3: Audios Personalizados** | `Create Guild Expressions`, `Manage Guild Expressions` | Subir y gestionar sonidos en el Soundboard del servidor (`POST /guilds/{id}/soundboard-sounds`) |

> **Jerarquía de roles:** El rol del bot en el servidor debe estar **por encima** de los roles de los usuarios que necesite silenciar en Modo Ponencia; de lo contrario, Discord devolverá `403 Missing Permissions`.

---

## 3. Gateway Intents

### Intents Estándar (sin aprobación especial)
* `Guilds`
* `GuildVoiceStates` (esencial para Feature 1 y Feature 2)
* `GuildMessages` (esencial para Feature 3 — puntuación por actividad)
* `GuildMessageReactions` (esencial para Feature 3 — puntuación por reacciones)

### Intents Privilegiados (activar en Developer Portal → Bot)
* `Server Members Intent` (`GUILD_MEMBERS`): recomendado para consultar roles de usuarios en la whitelist de Modo Ponencia.
* `Message Content Intent` (`MESSAGE_CONTENT`): **NO es obligatorio** gracias al uso de Slash Commands y conteo de eventos sin inspeccionar el cuerpo del mensaje.

> Bajo la política actual de Discord, los bots con alcance inferior a **10,000 usuarios únicos** pueden activar intents privilegiados libremente; al superar ese umbral se requiere solicitud y renovación anual.

---

## 4. Restricciones Técnicas de Discord Soundboard (Feature 3)
* **Formatos admitidos:** `MP3` y `OGG` (Opus).
* **Tamaño máximo:** `512 KB`.
* **Duración máxima:** `5.2 segundos` (se recomienda `≤ 5.0 s`).
* **Longitud del nombre:** entre `2` y `32` caracteres.
* **Límite de slots:** depende del nivel de Boost del servidor (8 slots base sin boost).

---

## 5. Herramientas Locales de Desarrollo
* **Git** (`>= 2.40`) configurado con cuenta de GitHub.
* **Docker / Rancher Desktop** (permite compilar, probar con `golang:1.25` y levantar `Lavalink v4` sin instalar Go ni Java en el sistema anfitrión) **o** instalación nativa de **Go 1.25+**.
* **GitHub CLI (`gh`)** conectado para gestión de PRs y monitoreo de CI/CD.
