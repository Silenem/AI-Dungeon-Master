package adventure

import (
	"context"
	"strings"

	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
)

type Master interface {
	Judge(ctx context.Context, turn TurnContext) (Decision, error)
	Narrate(ctx context.Context, turn TurnContext, result Outcome) (string, error)
}

type TurnContext struct {
	Input  string   `json:"player_input"`
	Scene  Scene    `json:"scene"`
	Known  []string `json:"established_facts"`
	Recent []string `json:"recent_events"`
	Memory []string `json:"retrieved_checkpoints"`
}

type Decision struct {
	Action string `json:"action"`
	domain.StoryCheckpoint
}

type ScriptedMaster struct{}

func (ScriptedMaster) Judge(_ context.Context, turn TurnContext) (Decision, error) {
	input := normalized(turn.Input)
	for _, option := range turn.Scene.Options {
		if input == normalized(option.Example) {
			return scriptedDecision(option.ID), nil
		}
	}
	switch {
	case strings.Contains(input, "письм") && (strings.Contains(input, "чита") || strings.Contains(input, "вскрыв")):
		return scriptedDecision("read_letter"), nil
	case strings.Contains(input, "выхожу") && strings.Contains(input, "таверн"):
		return scriptedDecision("go_square"), nil
	case strings.Contains(input, "отмычк"):
		return scriptedDecision("pick_lock"), nil
	case strings.Contains(input, "замок") && strings.Contains(input, "луч"):
		return scriptedDecision("freeze_lock"), nil
	case strings.Contains(input, "вылом") && strings.Contains(input, "двер"):
		return scriptedDecision("force_door"), nil
	}
	return scriptedDecision("clarify"), nil
}

func scriptedDecision(action string) Decision {
	return Decision{Action: action, StoryCheckpoint: domain.StoryCheckpoint{Rationale: "Сопоставление действия с текущей сценой."}}
}

func normalized(text string) string {
	return strings.ToLower(strings.Trim(strings.TrimSpace(text), "!?.,"))
}

func (ScriptedMaster) Narrate(_ context.Context, _ TurnContext, result Outcome) (string, error) {
	return result.Confirmed, nil
}
