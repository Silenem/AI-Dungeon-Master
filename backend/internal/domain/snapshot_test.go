package domain

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

func TestLegacySnapshotUsesCanonicalWireFormat(t *testing.T) {
	const old = `{"mode":"normal","zero_hp_mode":"dead","combat":{"round":2,"current_turn_id":"guard"},"last_turn":{"request_id":"5270e596-5061-4f7e-9d9a-7338167983ad","player_input":"Осматриваю дверь"}}`
	var snapshot Snapshot
	if err := json.Unmarshal([]byte(old), &snapshot); err != nil {
		t.Fatal(err)
	}
	if snapshot.Combat == nil || snapshot.Combat.ActiveActorID != "guard" || snapshot.LastTurn == nil {
		t.Fatalf("legacy snapshot lost combat or turn: %+v", snapshot)
	}
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	var wire struct {
		Mode       string `json:"mode"`
		ZeroHPMode string `json:"zero_hp_mode"`
		LastTurn   struct {
			RequestID uuid.UUID      `json:"request_id"`
			Input     map[string]any `json:"player_input"`
		} `json:"last_turn"`
	}
	if err := json.Unmarshal(encoded, &wire); err != nil {
		t.Fatal(err)
	}
	if wire.Mode != "story" || wire.ZeroHPMode != "hardcore" ||
		wire.LastTurn.RequestID == uuid.Nil || wire.LastTurn.Input["text"] != "Осматриваю дверь" {
		t.Fatalf("unexpected canonical payload: %s", encoded)
	}
}
