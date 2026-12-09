package adventure

import (
	"strings"
	"testing"

	data "github.com/Silenem/AI-Dungeon-Master/backend/DataBase"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/game"
)

func TestOtherScenarioDoesNotGetAspenMillInstructions(t *testing.T) {
	story := testStoryFromMigration(t, "000008_aspen_inquest.up.sql", 5)
	story.Metadata.ID = "other-scenario"
	story.NPCAnswers = map[string]npcAnswer{"mill": {NPCs: []string{"innkeeper"}, Text: "Дорога из другого сценария."}}
	id, snapshot := startTestStory(t, story, data.ClassFighter)
	state, err := game.LoadState(id, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	scene := story.Describe(snapshot, state)
	if hasOption(scene, "follow_mill") {
		t.Fatal("the model would get Aspen Ford's mill route as an available action")
	}
	decision := story.resolveIntent(scene, "tavern", Decision{Action: "improvise"}, "Где мельница?")
	if decision.Action != "improvise" || decision.TargetID != "" || decision.Topic != "" {
		t.Fatalf("Aspen Ford's mill shortcut overrode the other scenario: %+v", decision)
	}
}

func TestMillQuestionAndCanalLeadThroughTheStory(t *testing.T) {
	story := testStoryFromMigration(t, "000008_aspen_inquest.up.sql", 5)
	story.SceneNPCs = map[string][]sceneNPC{"tavern": {{SceneTarget: SceneTarget{ID: "innkeeper", Name: "Трактирщик"}}}}
	story.NPCAnswers = map[string]npcAnswer{"mill": {NPCs: []string{"innkeeper"}, Text: "Через колодец вдоль канала."}}
	story.Revisits = map[string][]sceneLine{"square": {{Text: "Снова на площади."}}}
	id, snapshot := startTestStory(t, story, data.ClassFighter)
	play := func(text, expectedPlace string, decision Decision) Outcome {
		t.Helper()
		state, err := game.LoadState(id, snapshot)
		if err != nil {
			t.Fatal(err)
		}
		next, got, err := story.Resolve(snapshot, state, decision, text, nil)
		if err != nil || got.Location != expectedPlace || got.Status != game.StatusResolved {
			t.Fatalf("%q: %+v, %v", text, got, err)
		}
		snapshot = next
		return got
	}
	question := play("Где мельница?", "tavern", Decision{Action: "go_square", Address: "Хочет узнать дорогу."})
	if question.Speech == nil || question.Speech.SpeakerID != "innkeeper" || question.Speech.Brief == "" ||
		!strings.Contains(question.Confirmed, "Через колодец") {
		t.Fatalf("the NPC lost the route or the main model's brief: %+v", question)
	}
	first := play("Иду искать старую мельницу", "square", Decision{Action: "go_tower"})
	play("Поднимаюсь на колокольню", "tower", Decision{Action: "go_tower"})
	second := play("Спускаюсь на площадь", "square", Decision{Action: "go_square"})
	if first.Confirmed == second.Confirmed || second.Confirmed != "Снова на площади." {
		t.Fatalf("repeat visit: %q, first visit: %q", second.Confirmed, first.Confirmed)
	}
	play("Иду дальше искать мельницу", "well", Decision{Action: "improvise"})
	mill := play("Спускаюсь к каналу по следам", "mill", Decision{Action: "go_square"})
	if !strings.Contains(mill.Confirmed, "Клим, звонарь") || !strings.Contains(mill.Confirmed, "кашель") {
		t.Fatalf("the route skipped authored clues: %+v", mill)
	}
}

func TestFreeTextKeepsMovementAndCombatActionSeparate(t *testing.T) {
	story := testStoryFromMigration(t, "000008_aspen_inquest.up.sql", 5)
	id, snapshot := startTestStory(t, story, data.ClassFighter)
	snapshot = playStoryActions(t, story, id, snapshot, "go_square", "go_well", "inspect_well", "trace_sluice", "go_mill", "fight_sluice")
	state, err := game.LoadState(id, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	next, attack, err := story.Resolve(snapshot, state, Decision{Action: "improvise"},
		"Подбегаю вплотную и колю Сторожа копьём", func(int) int { return 1 })
	if err != nil || attack.Status != game.StatusResolved || len(attack.Rolls) == 0 || !strings.Contains(attack.Confirmed, "сократил") {
		t.Fatalf("move and attack: %+v, %v", attack, err)
	}
	state, err = game.LoadState(id, next)
	if err != nil {
		t.Fatal(err)
	}
	_, spent, err := story.Resolve(next, state, Decision{Action: "blocked"}, "Снова бью копьём", nil)
	if err != nil || spent.Reason != "action_spent" || !strings.Contains(spent.Confirmed, "заканчиваю ход") {
		t.Fatalf("spent action: %+v, %v", spent, err)
	}
}
