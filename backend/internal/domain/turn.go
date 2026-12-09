package domain

import (
	"encoding/json"

	"github.com/google/uuid"
)

// Turn — игровой ход.
type Turn struct {
	RequestID   uuid.UUID        `json:"request_id"`
	TurnNo      int64            `json:"turn_no"`
	GameDay     int              `json:"game_day"`
	PlayerInput json.RawMessage  `json:"player_input"`
	Result      json.RawMessage  `json:"result"`
	Narration   *string          `json:"narration"`
	DetailID    string           `json:"detail_id,omitempty"`
	SpeakerID   string           `json:"speaker_id,omitempty"`
	Checkpoint  *StoryCheckpoint `json:"checkpoint,omitempty"`
}

type StoryCheckpoint struct {
	Rationale string   `json:"rationale,omitempty"`
	Theses    []string `json:"theses"`
}

// NewTurn — конструктор хода по player_input.
func NewTurn(reqID uuid.UUID, turnNo int64, day int, input json.RawMessage) *Turn {
	return &Turn{
		RequestID:   reqID,
		TurnNo:      turnNo,
		GameDay:     day,
		PlayerInput: input,
	}
}

func (t *Turn) UnmarshalJSON(data []byte) error {
	type wireTurn Turn
	var value wireTurn
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	value.PlayerInput = normalizeInput(value.PlayerInput)
	*t = Turn(value)
	return nil
}

func (t Turn) MarshalJSON() ([]byte, error) {
	type wireTurn Turn
	t.PlayerInput = normalizeInput(t.PlayerInput)
	return json.Marshal(wireTurn(t))
}

func normalizeInput(input json.RawMessage) json.RawMessage {
	if len(input) > 0 && input[0] == '"' {
		// Старый Redis-формат хранил обычную реплику строкой.
		return append(append(json.RawMessage(`{"text":`), input...), '}')
	}
	return input
}
