package domain

import (
	"time"

	"github.com/google/uuid"
)

// ActiveSession — оперативное состояние сессии.
type ActiveSession struct {
	SessionID       uuid.UUID  `json:"-"`
	CharacterID     uuid.UUID  `json:"character_id"`
	Revision        int64      `json:"revision"`
	Status          string     `json:"status"`
	LastPlayedAt    time.Time  `json:"last_played_at"` // При маршалинге даст RFC 3339
	State           Snapshot   `json:"state"`
	ActiveRequestID *uuid.UUID `json:"active_request_id"` // nil, если нет активного запроса
	RequestUntil    time.Time  `json:"request_until,omitzero"`
	PendingMemory   []*Turn    `json:"pending_memory,omitempty"`
}

// TryAcquireRequest — защита от параллельных запросов (идемпотентность).
func (s *ActiveSession) TryAcquireRequest(requestID uuid.UUID) bool {
	now := time.Now().UTC()
	if requestID == uuid.Nil || (s.ActiveRequestID != nil && (s.RequestUntil.IsZero() || now.Before(s.RequestUntil))) ||
		(s.State.LastTurn != nil && s.State.LastTurn.RequestID == requestID) {
		return false
	}
	s.ActiveRequestID = &requestID
	s.RequestUntil = now.Add(75 * time.Second)
	return true
}

// ApplyTurn — применяет ход, обновляет ревизию и время.
func (s *ActiveSession) ApplyTurn(turn *Turn) {
	s.Revision++
	s.LastPlayedAt = time.Now().UTC()
	s.State.LastTurn = turn
	s.ActiveRequestID = nil // Сброс после успешного применения
	s.RequestUntil = time.Time{}
}
