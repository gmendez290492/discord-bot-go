---
description: Reglas de Arquitectura Limpia y estilo idiomático en Go para discord-bot-go.
---

# Go Clean Architecture Rules

1. **Regla de dependencias:**
   - `internal/domain` NO puede importar ningún otro paquete de `internal/` ni SDKs externos (`disgo`, `disgolink`, etc.).
   - `internal/ports` solo puede importar `internal/domain` y paquetes de la biblioteca estándar (`context`, `time`, etc.).
   - `internal/application` solo puede importar `internal/domain`, `internal/ports` y biblioteca estándar.
   - `internal/adapters/*` implementa las interfaces de `internal/ports` y traduce DTOs externos hacia entidades de `internal/domain`.
2. **Concurrencia y Contexto:**
   - Todo método que interactúe con red, almacenamiento o el EventBus debe aceptar `ctx context.Context` como primer parámetro.
   - Toda estructura mutable compartida entre goroutines debe protegerse con `sync.RWMutex` / `sync.Mutex` o canales y validarse con `go test -race`.
3. **Manejo de Errores:**
   - Nunca ignorar errores (`_ = ...` prohibido salvo en `defer Close()` documentado).
   - Envolver errores con contexto usando `fmt.Errorf("contexto: %w", err)` y errores centinela en `internal/domain/errors.go`.
4. **Logging y Seguridad:**
   - Usar `log/slog` inyectado por constructor; nunca loguear tokens, secretos ni cabeceras de autorización.
