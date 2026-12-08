package adventure

import (
	"context"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
)

type Master interface {
	Judge(ctx context.Context, turn TurnContext) (Decision, error)
	Narrate(ctx context.Context, turn TurnContext, result Outcome) (Narration, error)
}

type TurnContext struct {
	Input           string
	Scene           Scene
	World           WorldFrame
	Recent          []string
	Memory          *RecalledTurn
	Details         []Detail
	LastSpeakerID   string
	DialogueHistory []string
}

type RecalledTurn struct {
	Outcome string `json:"outcome"`
	Thesis  string `json:"thesis,omitempty"`
}

type Detail struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type detailRule struct {
	Detail
	When domain.FactConditions `json:"when"`
}

type Narration struct {
	Text     string
	DetailID string
}

func ComposeNarration(result Outcome, options []Detail, id string) Narration {
	for _, detail := range options {
		if detail.ID == id {
			return Narration{Text: result.Confirmed + " " + detail.Text, DetailID: id}
		}
	}
	return Narration{Text: result.Confirmed}
}

func (s *Story) AvailableDetails(snapshot domain.Snapshot, facts map[string]bool) []Detail {
	if snapshot.Adventure == nil || snapshot.Adventure.Ending != "" {
		return nil
	}
	recent := snapshot.RecentTurns
	var options []Detail
	for _, entry := range s.Details[snapshot.Adventure.Location] {
		if entry.When.Match(facts) && !slices.ContainsFunc(recent, func(turn *domain.Turn) bool { return turn.DetailID == entry.ID }) {
			options = append(options, entry.Detail)
		}
	}
	return options
}

type Decision struct {
	Action   string `json:"action"`
	TargetID string `json:"target_id,omitempty"`
	Topic    string `json:"topic,omitempty"`
	Address  string `json:"address,omitempty"`
	Move     string `json:"move,omitempty"`
	domain.StoryCheckpoint
}

// Generated narration supplements the verified outcome and never mutates state.
func ComposeGeneratedNarration(outcome Outcome, text string) Narration {
	text = strings.TrimSpace(text)
	if utf8.RuneCountInString(text) > 900 ||
		strings.ContainsFunc(text, func(r rune) bool { return r != '\n' && unicode.IsControl(r) }) ||
		strings.Contains(normalized(text), "чего ты хочешь добиться") {
		text = ""
	}
	if text == "" || text == outcome.Confirmed {
		return Narration{Text: outcome.Confirmed}
	}
	if outcome.Outcome == Improvised || outcome.Reason == "scene_limit" {
		return Narration{Text: text}
	}
	return Narration{Text: outcome.Confirmed + "\n\n" + text}
}

type ScriptedMaster struct{}

func (ScriptedMaster) Judge(_ context.Context, turn TurnContext) (Decision, error) {
	input := normalized(turn.Input)
	if decision, ok := namedSceneAttack(turn.Scene, input); ok {
		return decision, nil
	}
	for _, option := range turn.Scene.Options {
		if input == normalized(option.Example) {
			return scriptedDecision(option.ID), nil
		}
	}
	if action := localIntent(turn.Scene, input); action != "" {
		return scriptedDecision(action), nil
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
	return scriptedDecision("improvise"), nil
}

func scriptedDecision(action string) Decision {
	return Decision{Action: action, StoryCheckpoint: domain.StoryCheckpoint{Rationale: "Сопоставление действия с текущей сценой."}}
}

func normalized(text string) string {
	return strings.ToLower(strings.Trim(strings.TrimSpace(text), "!?.,"))
}

func (ScriptedMaster) Narrate(_ context.Context, _ TurnContext, result Outcome) (Narration, error) {
	if result.Speech != nil {
		return ComposeSpeech(result, ""), nil
	}
	return Narration{Text: result.Confirmed}, nil
}
