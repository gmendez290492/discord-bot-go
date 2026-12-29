package domain

import "errors"

var (
	// ErrInvalidInput indica que los datos proporcionados no cumplen las reglas de validación.
	ErrInvalidInput = errors.New("invalid input")
	// ErrNotFound indica que el recurso solicitado no existe.
	ErrNotFound = errors.New("resource not found")
	// ErrAlreadyExists indica un conflicto por recurso ya existente.
	ErrAlreadyExists = errors.New("resource already exists")
	// ErrUnauthorized indica que el usuario no tiene permisos para ejecutar la acción.
	ErrUnauthorized = errors.New("unauthorized action")
	// ErrInsufficientPoints indica que el usuario no cuenta con puntos suficientes.
	ErrInsufficientPoints = errors.New("insufficient points")
	// ErrAudioValidation indica que el archivo de audio incumple restricciones de Discord Soundboard.
	ErrAudioValidation = errors.New("audio validation failed")
	// ErrEmptyQueue indica que la cola de reproducción está vacía.
	ErrEmptyQueue = errors.New("music queue is empty")
	// ErrSourceUnavailable indica que la fuente de audio no devolvió resultados reproducibles.
	ErrSourceUnavailable = errors.New("audio source unavailable")
)
