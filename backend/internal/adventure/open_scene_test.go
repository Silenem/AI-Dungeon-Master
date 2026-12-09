package adventure

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	data "github.com/Silenem/AI-Dungeon-Master/backend/DataBase"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/game"
)

func testTavern(t *testing.T) *Story {
	t.Helper()
	story := testStoryFromMigration(t, "000008_aspen_inquest.up.sql", 5)
	migration, err := os.ReadFile("../../DataBase/migrations/000013_aspen_tavern.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	parts := bytes.Split(migration, []byte("$tavern$"))
	if len(parts) != 3 {
		t.Fatal("tavern migration must contain the authored responses")
	}
	if err := json.Unmarshal(parts[1], story); err != nil {
		t.Fatal(err)
	}
	return story
}

func TestOpenScenePlaytestInputs(t *testing.T) {
	story := testTavern(t)
	id, snapshot := startTestStory(t, story, data.ClassFighter)
	play := func(input, expectedAction string) Outcome {
		t.Helper()
		state, err := game.LoadState(id, snapshot)
		if err != nil {
			t.Fatal(err)
		}
		scene := story.Describe(snapshot, state)
		if scene.Objective != "" {
			t.Fatalf("scene gave the player a required goal: %q", scene.Objective)
		}
		decision, err := (ScriptedMaster{}).Judge(context.Background(), TurnContext{Input: input, Scene: scene})
		if err != nil || decision.Action != expectedAction {
			t.Fatalf("%q: got %+v, %v; want %s", input, decision, err, expectedAction)
		}
		next, outcome, err := story.Resolve(snapshot, state, decision, input, nil)
		if err != nil || strings.Contains(outcome.Confirmed, "чего ты хочешь добиться") {
			t.Fatalf("%q: %+v, %v", input, outcome, err)
		}
		snapshot = next
		return outcome
	}
	drink := play("Не обращаю внимания на письмо и иду пить пиво", "tavern_drink")
	if drink.Location != "tavern" || !strings.Contains(drink.Confirmed, "кружку") {
		t.Fatalf("drinking should leave the player in the tavern: %+v", drink)
	}
	play("ПИТЬ ПИВО", "tavern_drink")
	play("Набухаться в хлам", "tavern_drink")
	fight := play("Открываю письмо и начинаю драку в баре", "read_letter_brawl")
	if !strings.Contains(fight.Confirmed, "Моя Тина") || !strings.Contains(fight.Confirmed, "хозяин") {
		t.Fatalf("compound action lost a consequence: %+v", fight)
	}
	if refused := play("Пить пиво", "tavern_drink"); refused.Reason != "tavern_refusal" {
		t.Fatalf("the tavern should remember the fight: %+v", refused)
	}
	play("Выхожу из таверны с бочкой пива и иду искать девочку", "go_square")
	play("Кричу на всю площадь Тина", "call_tina")
	well := play("Иду к колодцу и заливаю туда бензин", "go_well")
	if well.Location != "well" || !strings.Contains(well.Confirmed, "Бензина здесь нет") {
		t.Fatalf("should move to the well without granting fuel: %+v", well)
	}
	play("Беру верёвку и спускаю в колодец", "lower_rope")
	play("Осматриваю колодец и верёвку", "inspect_well")
	play("Иду по следам Тины вдоль канала", "trace_sluice")
	play("Иду на кашель", "go_mill")
}

func TestTavernDrinkingTracksActualServings(t *testing.T) {
	story := testTavern(t)
	id, snapshot := startTestStory(t, story, data.ClassFighter)
	play := func(text string, decision Decision, want string, drinks int) Outcome {
		t.Helper()
		payload, err := json.Marshal(snapshot)
		if err != nil {
			t.Fatal(err)
		}
		var reloaded domain.Snapshot
		if err := json.Unmarshal(payload, &reloaded); err != nil {
			t.Fatal(err)
		}
		state, err := game.LoadState(id, reloaded)
		if err != nil {
			t.Fatal(err)
		}
		next, outcome, err := story.Resolve(reloaded, state, decision, text, nil)
		if err != nil || !strings.Contains(outcome.Confirmed, want) || next.Adventure.Tavern == nil || next.Adventure.Tavern.Drinks != drinks {
			t.Fatalf("%q: %+v, %v", text, outcome, err)
		}
		snapshot = next
		return outcome
	}

	play("Заказываю пиво", Decision{Action: "improvise"}, "ставит перед тобой кружку", 0)
	first := play("Пью пиво и требую ещё кружка за кружкой", Decision{Action: tavernOrder}, "Ко второй кружке", 2)
	if !strings.Contains(first.Confirmed, "первой кружки") {
		t.Fatal("drinking more than one serving skipped the first stage")
	}
	play("Я уже бочку выпил", Decision{Action: tavernDrink}, "Бочка стоит под стойкой", 2)
	play("Почему я до сих пор не в хлам?", Decision{Action: talkNPC}, "После двух кружек", 2)
	play("Допиваю ещё одну кружку", Decision{Action: "improvise"}, "Где ты ночуешь?", 3)
	refused := play("Налей ещё кружку", Decision{Action: tavernDrink}, "больше не налью", 3)
	if refused.Reason != "tavern_cutoff" {
		t.Fatalf("the innkeeper did not cut off service: %+v", refused)
	}
	state, err := game.LoadState(id, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if hero := story.PromptWorld(snapshot, state).Hero; !strings.Contains(hero, "ты пьян") {
		t.Fatalf("the model would not see the saved condition: %q", hero)
	}
}

func TestUnarmedActionKeepsTheEquippedWeapon(t *testing.T) {
	story := testStoryFromMigration(t, "000008_aspen_inquest.up.sql", 5)
	id, snapshot := startTestStory(t, story, data.ClassFighter)
	snapshot = playStoryActions(t, story, id, snapshot, "go_square", "go_well", "inspect_well", "trace_sluice", "go_mill", "fight_sluice", "move_close")
	state, err := game.LoadState(id, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	decision, err := (ScriptedMaster{}).Judge(context.Background(), TurnContext{Input: "Бью его кулаком", Scene: story.Describe(snapshot, state)})
	if err != nil || decision.Action != "attack_unarmed" {
		t.Fatalf("a fist attack became a weapon attack: %+v, %v", decision, err)
	}
	equipped := state.Hero.Equipment["main_hand"]
	_, outcome := runAction(t, story, id, snapshot, decision.Action, func(sides int) int { return sides })
	if len(outcome.Rolls) != 2 || outcome.Rolls[1].Total != 3 || outcome.Rolls[1].DamageType != "bludgeoning" {
		t.Fatalf("expected flat unarmed damage: %+v", outcome)
	}
	next, _, err := story.Resolve(snapshot, state, decision, "", func(sides int) int { return sides })
	if err != nil {
		t.Fatal(err)
	}
	state, err = game.LoadState(id, next)
	if err != nil || state.Hero.Equipment["main_hand"] != equipped {
		t.Fatalf("unarmed attack must leave equipment alone: %+v, %v", state, err)
	}
}

func TestModelReactionRemainsDescriptive(t *testing.T) {
	story := testStoryFromMigration(t, "000008_aspen_inquest.up.sql", 5)
	id, snapshot := startTestStory(t, story, data.ClassMystic)
	var outcome Outcome
	snapshot, outcome = runAction(t, story, id, snapshot, "improvise", nil)
	reaction := "За соседним столом затихают голоса."
	if snapshot.Adventure.Location != "tavern" || len(outcome.Changes) != 0 ||
		ComposeGeneratedNarration(outcome, reaction).Text != reaction {
		t.Fatalf("free narration must leave the confirmed state alone: %+v", outcome)
	}
	if ComposeGeneratedNarration(outcome, "Чего ты хочешь добиться?").Text != outcome.Confirmed {
		t.Fatal("the generic clarification should not reach the player")
	}
}
