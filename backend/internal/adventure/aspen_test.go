package adventure

import (
	"bytes"
	"os"
	"slices"
	"testing"

	data "github.com/Silenem/AI-Dungeon-Master/backend/DataBase"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/game"
	"github.com/google/uuid"
)

func testStory(t *testing.T) *Story {
	t.Helper()
	return testStoryFromMigration(t, "000004_scenarios.up.sql", 1)
}

func testStoryFromMigration(t *testing.T, name string, version int) *Story {
	t.Helper()
	migration, err := os.ReadFile("../../DataBase/migrations/" + name)
	if err != nil {
		t.Fatal(err)
	}
	parts := bytes.Split(migration, []byte("$aspen$"))
	if len(parts) != 3 {
		t.Fatal("migration must seed the versioned story definition")
	}
	story, err := Load(&domain.Scenario{VersionedEntity: domain.VersionedEntity{ID: ID, Version: version}, Definition: parts[1]})
	if err != nil {
		t.Fatal(err)
	}
	return story
}

func startTestStory(t *testing.T, story *Story, class string) (uuid.UUID, domain.Snapshot) {
	t.Helper()
	character, err := data.NewCharacter(uuid.New(), "Торвальд", class, 1)
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := story.Initial(character)
	if err != nil {
		t.Fatal(err)
	}
	return character.ID, snapshot
}

func runAction(t *testing.T, story *Story, id uuid.UUID, snapshot domain.Snapshot, action string, dice func(int) int) (domain.Snapshot, Outcome) {
	t.Helper()
	state, err := game.LoadState(id, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	next, result, err := story.Resolve(snapshot, state, Decision{Action: action}, "Действие героя", dice)
	if err != nil {
		t.Fatal(err)
	}
	return next, result
}

func TestBellReturnedThroughStoredGlobalEvents(t *testing.T) {
	story := testStory(t)
	id, snapshot := startTestStory(t, story, data.ClassFighter)
	for _, action := range []string{"go_square", "go_well", "inspect_well", "go_square", "go_gurda", "show_evidence", "take_clapper", "go_square", "go_tower"} {
		var result Outcome
		snapshot, result = runAction(t, story, id, snapshot, action, nil)
		if result.Status != game.StatusResolved {
			t.Fatalf("%s: %+v", action, result)
		}
	}
	historical, err := game.LoadState(id, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	openDoor := "Дверь кладовой открыта. Под половицей виден сундук."
	if !historical.World.Facts["storehouse_open"] || !slices.Contains(story.Known(historical), openDoor) {
		t.Fatal("the current door state must be available to the narrator after leaving the house")
	}
	next, ending := runAction(t, story, id, snapshot, "ring_bell", nil)
	if ending.Ending != "bell_rite" || snapshot.Adventure.Ending != "" {
		t.Fatalf("ending or immutable source snapshot is wrong: %+v", ending)
	}
	if !slices.ContainsFunc(ending.Changes, func(change game.Change) bool { return change.FactID == "bell_returned" }) {
		t.Fatalf("the stored global event was not applied: %+v", ending.Changes)
	}
	hero, err := game.LoadState(id, next)
	if err != nil || inventoryItem(hero, "bell_clapper") != nil {
		t.Fatal("returning the bell clapper must remove it from the hero's inventory")
	}
}

func TestInquestBellRequiresThePlayerToNameTheDead(t *testing.T) {
	story := testStoryFromMigration(t, "000008_aspen_inquest.up.sql", 5)
	story.Messages["bell_needs_names"] = "Сначала назови погибших."
	id, snapshot := startTestStory(t, story, data.ClassFighter)
	snapshot.Adventure.Location = "tower"
	state, err := game.LoadState(id, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	for _, fact := range []string{"bell_empty", "clapper_taken", "register_read", "tina_safe"} {
		state.World.Facts[fact] = true
	}
	state.Hero.Inventory = append(state.Hero.Inventory, *object("bell_clapper").Item)
	decision := Decision{Action: "ring_bell"}
	next, refused, err := story.Resolve(snapshot, state, decision, "Звоню в колокол, имён не называю", nil)
	if err != nil || refused.Reason != "names_not_spoken" || state.World.Facts["curse_ended"] || inventoryItem(state, "bell_clapper") == nil {
		t.Fatalf("ringing without naming changed the world: %+v, %v", refused, err)
	}
	_, completed, err := story.Resolve(next, state, decision, "Называю имена погибших и звоню в колокол", nil)
	if err != nil || completed.Status != game.StatusResolved || !state.World.Facts["curse_ended"] {
		t.Fatalf("the named rite did not lift the curse: %+v, %v", completed, err)
	}
}

func TestStorehouseUsesTheApproachAndRequiresTools(t *testing.T) {
	story := testStory(t)
	for _, tc := range []struct {
		class, action, ability string
		tool                   bool
	}{
		{data.ClassFighter, "force_door", "strength", false},
		{data.ClassRanger, "pick_lock", "dexterity", true},
		{data.ClassMystic, "freeze_lock", "willpower", false},
	} {
		t.Run(tc.action, func(t *testing.T) {
			id, snapshot := startTestStory(t, story, tc.class)
			snapshot, _ = runAction(t, story, id, snapshot, "go_square", nil)
			if tc.tool {
				atDoor, _ := runAction(t, story, id, snapshot, "go_gurda", nil)
				_, denied := runAction(t, story, id, atDoor, tc.action, func(int) int { t.Fatal("missing tool must not roll"); return 0 })
				if denied.Reason != "missing_tool" {
					t.Fatalf("expected a missing-tool explanation: %+v", denied)
				}
				snapshot, _ = runAction(t, story, id, snapshot, "take_tools", nil)
			}
			snapshot, _ = runAction(t, story, id, snapshot, "go_gurda", nil)
			_, result := runAction(t, story, id, snapshot, tc.action, func(int) int { return 18 })
			if len(result.Rolls) != 1 || result.Rolls[0].Ability != tc.ability || result.Outcome != "success" {
				t.Fatalf("wrong check for %s: %+v", tc.action, result)
			}
		})
	}
}

func TestCombatHandsTurnBackAfterOpponentAndEndsOnDefeat(t *testing.T) {
	story := testStory(t)
	id, snapshot := startTestStory(t, story, data.ClassFighter)
	for _, action := range []string{"go_square", "go_well", "inspect_well"} {
		snapshot, _ = runAction(t, story, id, snapshot, action, nil)
	}
	snapshot, start := runAction(t, story, id, snapshot, "start_fight", func(int) int { return 10 })
	if snapshot.Mode != "combat" || len(start.Rolls) != 2 || snapshot.Combat.ActiveActorID != id.String() {
		t.Fatalf("combat was not initialized: %+v", snapshot.Combat)
	}
	snapshot, _ = runAction(t, story, id, snapshot, "move_close", nil)
	snapshot, _ = runAction(t, story, id, snapshot, "attack", func(int) int { return 4 })
	if snapshot.Combat.ActionAvailable {
		t.Fatal("attacking must consume the main action")
	}
	snapshot, opponent := runAction(t, story, id, snapshot, "end_turn", func(sides int) int {
		if sides == 20 {
			return 16
		}
		return 3
	})
	if snapshot.Combat.Round != 2 || !snapshot.Combat.ActionAvailable || len(opponent.Rolls) != 2 {
		t.Fatalf("opponent must act before the next hero turn: %+v", opponent)
	}
	next, last := runAction(t, story, id, snapshot, "attack", func(sides int) int { return sides })
	if last.Ending != "spirit_defeated" || next.Mode != "story" || next.Combat != nil {
		t.Fatalf("combat should finish when the NPC falls: %+v", last)
	}
}
