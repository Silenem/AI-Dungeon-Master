package adventure

import (
	"strings"
	"testing"

	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
)

func TestNarrationKeepsOutcomeAndFiltersDetails(t *testing.T) {
	story := &Story{Details: map[string][]detailRule{
		"well": {
			{Detail: Detail{ID: "rope", Text: "Верёвка мокрая."}},
			{Detail: Detail{ID: "chain", Text: "Цепь Клима."}, When: domain.FactConditions{All: []string{"klim_called"}}},
		},
		"square": {{Detail: Detail{ID: "bells", Text: "Звон с площади."}}},
	}}
	state := domain.Snapshot{Adventure: &domain.AdventureProgress{Location: "well"}}
	facts := map[string]bool{}
	options := story.AvailableDetails(state, facts)
	result := Outcome{Confirmed: "На бирке имя Клима."}
	got := ComposeNarration(result, options, "rope")
	if got.Text != "На бирке имя Клима. Верёвка мокрая." || got.DetailID != "rope" {
		t.Fatalf("the outcome and allowed detail were not preserved: %+v", got)
	}
	for _, invalidID := range []string{"chain", "bells", "Новый персонаж"} {
		got := ComposeNarration(result, options, invalidID)
		if got.Text != result.Confirmed || got.DetailID != "" {
			t.Fatalf("unexpected detail from another scene: %+v", got)
		}
	}
	state.RecentTurns = []*domain.Turn{{DetailID: "rope"}}
	facts["klim_called"] = true
	got = ComposeNarration(result, story.AvailableDetails(state, facts), "chain")
	if got.DetailID != "chain" || !strings.HasPrefix(got.Text, result.Confirmed) {
		t.Fatalf("the newly visible actor detail was not added: %+v", got)
	}
	if choices := story.AvailableDetails(state, facts); len(choices) != 1 || choices[0].ID != "chain" {
		t.Fatalf("recent narration detail should not repeat: %+v", choices)
	}
	state.Adventure.Ending = "bell_rite"
	if got := story.AvailableDetails(state, facts); len(got) != 0 {
		t.Fatalf("the authored ending must stand on its own: %+v", got)
	}
}
