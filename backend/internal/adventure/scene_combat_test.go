package adventure

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	data "github.com/Silenem/AI-Dungeon-Master/backend/DataBase"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/game"
)

func storyWithSceneNPCs(t *testing.T) *Story {
	t.Helper()
	scenario, err := os.ReadFile("../../DataBase/migrations/000008_aspen_inquest.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	migration, err := os.ReadFile("../../DataBase/migrations/000010_scene_npcs.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	var definition map[string]json.RawMessage
	if err := json.Unmarshal(bytes.Split(scenario, []byte("$aspen$"))[1], &definition); err != nil {
		t.Fatal(err)
	}
	parts := bytes.Split(migration, []byte("$scene_npcs$"))
	npcs := make(map[string][]sceneNPC)
	for _, part := range [][]byte{parts[1], parts[3]} {
		if err := json.Unmarshal(part, &npcs); err != nil {
			t.Fatal(err)
		}
	}
	profileMigration, err := os.ReadFile("../../DataBase/migrations/000011_innkeeper_profile.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	for i, npc := range npcs["tavern"] {
		if npc.ID == "innkeeper" {
			npc.HP, npc.ArmorClass = 0, 0
			if err := json.Unmarshal(bytes.Split(profileMigration, []byte("$innkeeper$"))[1], &npc); err != nil {
				t.Fatal(err)
			}
			npcs["tavern"][i] = npc
		}
	}
	definition["scene_npcs"], err = json.Marshal(npcs)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(definition)
	if err != nil {
		t.Fatal(err)
	}
	story, err := Load(&domain.Scenario{VersionedEntity: domain.VersionedEntity{ID: ID, Version: Version}, Definition: raw})
	if err != nil {
		t.Fatal(err)
	}
	return story
}

func TestSceneAttackStartsCombatAndSurvivesReload(t *testing.T) {
	story := storyWithSceneNPCs(t)
	id, snapshot := startTestStory(t, story, data.ClassFighter)
	snapshot = playStoryActions(t, story, id, snapshot, "read_letter_brawl")
	state, err := game.LoadState(id, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	input := "С размаха бью кулаком трактирщика по лицу"
	decision, err := (ScriptedMaster{}).Judge(context.Background(), TurnContext{Input: input, Scene: story.Describe(snapshot, state)})
	if err != nil || decision.Action != "attack_unarmed" || decision.TargetID != "innkeeper" {
		t.Fatalf("attack recognition: %+v, %v", decision, err)
	}
	next, result, err := story.Resolve(snapshot, state, decision, input, func(sides int) int { return sides })
	if err != nil || result.Outcome != "combat_started" || len(result.Rolls) != 4 {
		t.Fatalf("first combat turn: %+v, %v", result, err)
	}
	if next.Mode != "combat" || next.Combat.ActionAvailable || !slices.Contains(next.Combat.InitiativeOrder, "innkeeper") ||
		next.Combat.DistanceZones[id.String()+":innkeeper"] != "adjacent" {
		t.Fatalf("invalid combat state: %+v", next.Combat)
	}
	reloaded, err := game.LoadState(id, next)
	if err != nil {
		t.Fatal(err)
	}
	host := reloaded.World.Actors["innkeeper"]
	if host == nil || host.CombatProfile != commonerProfile || host.HP != 1 || host.MaxHP != 4 ||
		host.ArmorClass != 10 || story.Describe(next, reloaded).Opponent != "Трактирщик" {
		t.Fatalf("opponent was lost on reload: %+v, %v", reloaded, err)
	}
	after, result := runAction(t, story, id, next, "end_turn", func(sides int) int { return sides })
	if result.Status != game.StatusResolved || !strings.Contains(result.Confirmed, "Трактирщик бьёт кулаком") ||
		after.Combat.Round != 2 || len(result.Rolls) != 2 || result.Rolls[1].Total != 1 || len(result.Rolls[1].Dice) != 0 {
		t.Fatalf("wrong opponent or round after reload: %+v", result)
	}
}

func TestSceneAttackChecksPresenceAndUsesTheSameEngineForOtherNPCs(t *testing.T) {
	story := storyWithSceneNPCs(t)
	id, snapshot := startTestStory(t, story, data.ClassFighter)
	state, err := game.LoadState(id, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	decision := Decision{Action: "attack_unarmed", TargetID: "sava"}
	next, result, err := story.Resolve(snapshot, state, decision, "", nil)
	if err != nil || result.Reason != "target_unavailable" || next.Combat != nil {
		t.Fatalf("off-scene target opened combat: %+v, %v", result, err)
	}
	next = playStoryActions(t, story, id, next, "go_square", "go_chapel")
	state, err = game.LoadState(id, next)
	if err != nil {
		t.Fatal(err)
	}
	next, result, err = story.Resolve(next, state, decision, "", func(sides int) int { return sides })
	if err != nil || result.Outcome != "combat_started" || next.Combat == nil ||
		!slices.Contains(next.Combat.InitiativeOrder, "sava") || state.World.Actors["sava"].HP != 1 {
		t.Fatalf("present non-encounter NPC did not fight: %+v, %v", result, err)
	}
}

func TestGuardProfileUsesWornGearAndWeapon(t *testing.T) {
	story := storyWithSceneNPCs(t)
	story.SceneNPCs["tavern"] = append(story.SceneNPCs["tavern"], sceneNPC{
		SceneTarget: SceneTarget{ID: "watchman", Name: "Стражник"},
		Role:        guardProfile,
	})
	id, snapshot := startTestStory(t, story, data.ClassFighter)
	state, err := game.LoadState(id, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	opening := []int{20, 1, 17}
	next, result, err := story.Resolve(snapshot, state, Decision{Action: "attack_unarmed", TargetID: "watchman"}, "", func(int) int {
		roll := opening[0]
		opening = opening[1:]
		return roll
	})
	guard := state.World.Actors["watchman"]
	if err != nil || result.Outcome != "combat_started" || guard == nil || guard.CombatProfile != guardProfile ||
		guard.MaxHP != 11 || guard.HP != 8 || guard.ArmorClass != 16 {
		t.Fatalf("guard profile: %+v, %+v, %v", guard, result, err)
	}
	_, result = runAction(t, story, id, next, "end_turn", func(sides int) int {
		if sides == 20 {
			return 13
		}
		return 3
	})
	if len(result.Rolls) != 2 || result.Rolls[0].Total != 16 || result.Rolls[1].Sides != 6 ||
		result.Rolls[1].Total != 4 || result.Rolls[1].DamageType != "piercing" {
		t.Fatalf("guard spear: %+v", result)
	}
	npc := sceneNPC{Role: "innkeeper", CombatTraining: true}
	trained := npc.newCombatActor()
	if trained.CombatProfile != guardProfile || len(trained.EquipmentIDs) != 0 || trained.ArmorClass != 11 {
		t.Fatalf("training should not supply a uniform: %+v", trained)
	}
}

func TestExistingFightKeepsItsSavedStats(t *testing.T) {
	story := storyWithSceneNPCs(t)
	id, snapshot := startTestStory(t, story, data.ClassFighter)
	state, err := game.LoadState(id, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	state.World.Actors["innkeeper"] = &game.Actor{
		Attributes: data.Attributes{Strength: 10, Dexterity: 10, Willpower: 10, Constitution: 10},
		HP:         10, MaxHP: 10, ArmorClass: 11,
	}
	next, result, err := story.Resolve(snapshot, state, Decision{Action: "attack_unarmed", TargetID: "innkeeper"}, "", func(sides int) int { return sides })
	if err != nil || result.Outcome != "combat_started" || state.World.Actors["innkeeper"].HP != 7 {
		t.Fatalf("legacy actor changed: %+v, %v", result, err)
	}
	_, result = runAction(t, story, id, next, "end_turn", func(sides int) int { return sides })
	if len(result.Rolls) != 2 || result.Rolls[1].Sides != 4 {
		t.Fatalf("legacy attack changed: %+v", result)
	}
}
