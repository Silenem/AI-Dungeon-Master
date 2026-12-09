package adventure

import (
	"strings"
	"testing"

	data "github.com/Silenem/AI-Dungeon-Master/backend/DataBase"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/game"
	"github.com/google/uuid"
)

func playStoryActions(t *testing.T, story *Story, id uuid.UUID, snapshot domain.Snapshot, actions ...string) domain.Snapshot {
	t.Helper()
	for _, action := range actions {
		var result Outcome
		snapshot, result = runAction(t, story, id, snapshot, action, func(sides int) int { return sides })
		if result.Status != game.StatusResolved {
			t.Fatalf("%s at %s: %+v", action, snapshot.Adventure.Location, result)
		}
	}
	return snapshot
}

func TestInquestRescueAndPublicBellEnding(t *testing.T) {
	story := testStoryFromMigration(t, "000008_aspen_inquest.up.sql", 5)
	id, snapshot := startTestStory(t, story, data.ClassFighter)
	snapshot = playStoryActions(t, story, id, snapshot, "read_letter", "go_square", "talk_vara", "go_well", "inspect_well")
	for _, shortcut := range []string{"start_klim", "go_mill"} {
		_, result := runAction(t, story, id, snapshot, shortcut, nil)
		if result.Status != game.StatusClarify {
			t.Fatalf("%s must be unavailable at this stage: %+v", shortcut, result)
		}
	}
	snapshot = playStoryActions(t, story, id, snapshot, "trace_sluice", "go_mill", "raise_gate", "fight_sluice")
	restored, err := game.LoadState(id, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if scene := story.Describe(snapshot, restored); scene.Opponent != "Сторож затвора" ||
		restored.World.Actors["sluice_warden"].ArmorClass != 9 {
		t.Fatalf("the saved encounter must use its own opponent and preparation: %+v", scene)
	}
	snapshot = playStoryActions(t, story, id, snapshot, "move_close", "attack")
	if snapshot.Mode != "story" || snapshot.Adventure.Ending != "" {
		t.Fatal("defeating the warden should allow rescue and continue the adventure")
	}
	snapshot = playStoryActions(t, story, id, snapshot, "rescue_tina", "go_chapel", "talk_tina", "read_register",
		"go_square", "go_gurda", "show_evidence", "write_testimony", "take_clapper", "go_square",
		"go_tower", "inspect_bell", "ring_bell")
	if snapshot.Adventure.Ending != "" {
		t.Fatal("ringing the bell should open the dawn scene")
	}
	snapshot = playStoryActions(t, story, id, snapshot, "go_square", "hear_vara")
	public := playStoryActions(t, story, id, snapshot, "publish_truth")
	quiet := playStoryActions(t, story, id, snapshot, "finish_quiet")
	if public.Adventure.Ending != "bell_rite_public" || quiet.Adventure.Ending != "bell_rite" {
		t.Fatalf("dawn choices should have distinct endings: %s and %s", public.Adventure.Ending, quiet.Adventure.Ending)
	}
}

func TestInquestSecondFightAndRitualRemainDistinct(t *testing.T) {
	story := testStoryFromMigration(t, "000008_aspen_inquest.up.sql", 5)
	id, snapshot := startTestStory(t, story, data.ClassMystic)
	snapshot = playStoryActions(t, story, id, snapshot, "go_square", "go_well", "inspect_well", "trace_sluice",
		"go_mill", "fight_sluice", "cast_fire", "rescue_tina", "go_chapel", "read_register", "go_square", "go_well")
	ritual := playStoryActions(t, story, id, snapshot, "rite", "go_square", "hear_vara", "finish_quiet")
	if ritual.Adventure.Ending != "spirit_rite" {
		t.Fatalf("unexpected ritual ending: %s", ritual.Adventure.Ending)
	}
	fight := playStoryActions(t, story, id, snapshot, "start_klim")
	state, err := game.LoadState(id, fight)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(story.PromptWorld(fight, state).Combat, "Клим") || !state.World.Facts["sluice_defeated"] {
		t.Fatal("the second fight must target Klim and remember the previous victory")
	}
	fight = playStoryActions(t, story, id, fight, "cast_fire", "go_square", "hear_vara", "finish_quiet")
	if fight.Adventure.Ending != "spirit_defeated" {
		t.Fatalf("unexpected combat ending: %s", fight.Adventure.Ending)
	}
}

func TestInquestLosingToWardenUsesItsOwnEnding(t *testing.T) {
	story := testStoryFromMigration(t, "000008_aspen_inquest.up.sql", 5)
	id, snapshot := startTestStory(t, story, data.ClassMystic)
	snapshot = playStoryActions(t, story, id, snapshot, "go_square", "go_well", "inspect_well", "trace_sluice", "go_mill")
	rolls := 0
	next, result := runAction(t, story, id, snapshot, "fight_sluice", func(sides int) int {
		rolls++
		if rolls == 1 {
			return 1
		}
		return sides
	})
	if next.Combat != nil || result.Ending != "hero_defeated_sluice" {
		t.Fatalf("expected the warden's defeat ending: %+v", result)
	}
}
