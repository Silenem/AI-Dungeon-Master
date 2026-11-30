package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	items "github.com/Silenem/AI-Dungeon-Master/backend/DataBase"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/game"
	sessionredis "github.com/Silenem/AI-Dungeon-Master/backend/internal/storage/redis"
	"github.com/google/uuid"
)

func TestDefinitionsMatchExecutableTools(t *testing.T) {
	wantNames := []string{"attack", "ability_check", "use_item", "set_equipment", "interact", "cast_spell"}
	definitions := ToolDefinitions()
	if len(definitions) != len(wantNames) {
		t.Fatalf("unexpected definitions: %+v", definitions)
	}
	for i, tool := range definitions {
		if tool.Type != "function" || tool.Function.Name != wantNames[i] || tool.Function.Description == "" {
			t.Fatalf("invalid function: %+v", tool)
		}
		schema := tool.Function.Parameters
		if schema.Type != "object" || schema.AdditionalProperties || len(schema.Required) == 0 {
			t.Fatalf("invalid input schema: %+v", schema)
		}
		for field, property := range schema.Properties {
			if property.Description == "" {
				t.Fatalf("missing description for %s.%s", tool.Function.Name, field)
			}
		}
	}
	if _, err := json.Marshal(definitions); err != nil {
		t.Fatal(err)
	}
}

func TestAttackCalculatesCriticalAndPreservesSnapshot(t *testing.T) {
	session, spear, _ := fixture(t, true)
	req := reserve(t, session)
	args := fmt.Sprintf(`{"kind":"melee","target_id":"guard","source_id":%q,"hands":2}`, spear.String())
	result, next := executeTool(t, session, req, Tools{Resolver: game.Resolver{RollDie: dice(t, 20, 4, 5)}},
		"attack", string(rawJSON(t, args)))
	if result.Outcome != "critical_hit" || len(result.Rolls) != 2 || result.Rolls[1].Sides != 8 || result.Rolls[1].Total != 11 {
		t.Fatalf("incorrect critical attack: %+v", result)
	}
	saved, err := game.LoadState(next.CharacterID, next.State)
	if err != nil {
		t.Fatal(err)
	}
	if saved.World.Actors["guard"].HP != 4 || next.State.Combat.ActionAvailable || !session.State.Combat.ActionAvailable {
		t.Fatalf("attack did not change only the new snapshot: %+v", saved)
	}
	if next.Revision != 1 || next.ActiveRequestID != nil || next.State.LastTurn.GameDay != 3 ||
		!strings.Contains(string(next.State.Hero), `"metamagic_slots":2`) ||
		!strings.Contains(string(next.State.World), `"name":"Guard"`) {
		t.Fatalf("unexpected saved turn or lost state: %+v", next.State)
	}
}

func TestAttackAtRangeAndWithSpell(t *testing.T) {
	t.Run("ranged shot consumes an arrow", func(t *testing.T) {
		session, _, _ := fixture(t, true)
		state, err := game.LoadState(session.CharacterID, session.State)
		if err != nil {
			t.Fatal(err)
		}
		bow, arrows := uuid.New(), uuid.New()
		state.Hero.Inventory = append(state.Hero.Inventory,
			items.ItemInstance{InstanceID: bow, ItemDefID: "longbow", Quantity: 1},
			items.ItemInstance{InstanceID: arrows, ItemDefID: "arrow", Quantity: 2})
		state.Hero.Equipment["main_hand"] = bow
		state.World.DistanceFeet = map[string]int{session.CharacterID.String() + ":guard": 200}
		session.State, err = state.SaveInto(session.State)
		if err != nil {
			t.Fatal(err)
		}
		result, _ := executeTool(t, session, reserve(t, session), Tools{Resolver: game.Resolver{RollDie: dice(t, 20, 3)}},
			"attack", fmt.Sprintf(`{"kind":"ranged","target_id":"guard","source_id":%q}`, bow.String()))
		if result.Outcome != "miss" || result.Rolls[0].Natural != 3 ||
			len(result.Changes) != 1 || result.Changes[0].ItemID != arrows.String() || result.Changes[0].Amount != -1 {
			t.Fatalf("unexpected shot: %+v", result)
		}
	})
	t.Run("magic attack uses spell damage and spends a slot", func(t *testing.T) {
		session, _, _ := fixture(t, true)
		resolver := game.Resolver{
			RollDie: dice(t, 16, 3),
			Rules: game.Rules{Spells: map[string]game.SpellRule{
				"bolt": {Kind: "attack", Level: 1, RangeFeet: 30, Dice: items.Dice{Count: 1, Sides: 4}},
			}},
		}
		result, _ := executeTool(t, session, reserve(t, session), Tools{resolver},
			"attack", `{"kind":"magic","target_id":"guard","source_id":"bolt"}`)
		if result.Outcome != "hit" || result.Rolls[0].Total != 18 || result.Rolls[1].Total != 3 ||
			len(result.Changes) != 2 || result.Changes[1].Kind != "spell_slot" {
			t.Fatalf("unexpected magic attack: %+v", result)
		}
	})
}

func TestMysticV0Spells(t *testing.T) {
	mystic, err := items.NewCharacter(uuid.New(), "Маг", items.ClassMystic, 1)
	if err != nil {
		t.Fatal(err)
	}
	if slots := mystic.MaxSpellSlots(); slots != 2 {
		t.Fatalf("level 1 has %d slots, want 2", slots)
	}
	if err := mystic.LevelUp(); err != nil {
		t.Fatal(err)
	}
	if slots := mystic.MaxSpellSlots(); slots != 3 {
		t.Fatalf("level 2 has %d slots, want 3", slots)
	}
	if err := mystic.LevelUp(); err == nil || mystic.Level != 2 {
		t.Fatal("v0 progression must stop at level 2")
	}
	if err := mystic.SetSubclass(items.SubclassWizard); err == nil || mystic.SubclassID != nil {
		t.Fatal("v0 should not open a subclass")
	}

	session, _, _ := fixture(t, true)
	state, err := game.LoadState(session.CharacterID, session.State)
	if err != nil {
		t.Fatal(err)
	}
	state.Hero = game.Hero{ClassID: mystic.ClassID, Attributes: mystic.Stats, Level: mystic.Level, HP: 2}
	state.World.Actors["guard"].Dexterity = 12
	session.State, err = state.SaveInto(session.State)
	if err != nil {
		t.Fatal(err)
	}
	type cast struct {
		name, spell, outcome string
		rolls                []int
		change               int
		remaining            int
	}
	cases := []cast{
		{"cast_spell", "cure_wounds", "cast", []int{4}, 6, 2},
		{"cast_spell", "burning_hands", "cast", []int{11, 3, 4, 2}, -4, 1},
		{"attack", "ice_shard", "hit", []int{12, 4, 3}, -7, 0},
		{"attack", "fire_bolt", "hit", []int{12, 2}, -2, 0},
		{"attack", "ray_of_frost", "hit", []int{12, 1}, -1, 0},
	}
	for _, tc := range cases {
		t.Run(tc.spell, func(t *testing.T) {
			args := fmt.Sprintf(`{"kind":"magic","source_id":%q,"target_id":"guard"}`, tc.spell)
			if tc.name == "cast_spell" {
				target := "guard"
				if tc.spell == "cure_wounds" {
					target = session.CharacterID.String()
				}
				args = fmt.Sprintf(`{"spell_id":%q,"target_ids":[%q]}`, tc.spell, target)
			}
			session.State.Combat.ActionAvailable = true
			resolver := game.Resolver{RollDie: dice(t, tc.rolls...)}
			result, next := executeTool(t, session, reserve(t, session), Tools{resolver}, tc.name, args)
			session = next
			saved, err := game.LoadState(next.CharacterID, next.State)
			if err != nil {
				t.Fatal(err)
			}
			if result.Outcome != tc.outcome || len(result.Changes) == 0 || result.Changes[0].Amount != tc.change ||
				len(saved.Hero.KnownSpells) != 5 || saved.Hero.SpellSlots[1] != tc.remaining {
				t.Fatalf("unexpected spell result or slots: %+v, %+v", result, saved.Hero.SpellSlots)
			}
		})
	}

	session.State.Combat.ActionAvailable = true
	req := reserve(t, session)
	result, next, err := (Tools{game.Resolver{RollDie: dice(t)}}).execute(session, req, ToolCall{
		Function: FunctionCall{"attack", json.RawMessage(`{"kind":"magic","source_id":"ice_shard","target_id":"guard"}`)},
	})
	if err != nil || next != nil || result.Reason != "spell_unavailable" {
		t.Fatalf("exhausted slot should stay exhausted: %+v, %v", result, err)
	}
}

func TestResolveNonAttackActions(t *testing.T) {
	session, spear, potion := fixture(t, false)
	actionRules := game.Rules{
		Checks: map[game.ActionKey]game.CheckRule{
			{ActionID: "lift", TargetID: "gate"}: {Ability: "strength", DC: 25,
				Bonuses: map[string]game.BonusRule{"lever": {Value: 1, RequiredFact: "lever_present"}}},
		},
		Interactions: map[game.ActionKey]game.InteractionRule{
			{ActionID: "open", TargetID: "gate"}: {SuccessFact: "gate_open"},
		},
		Spells: map[string]game.SpellRule{
			"heal": {Kind: "heal", Level: 1, RangeFeet: 5, Dice: items.Dice{Count: 1, Sides: 4}},
		},
	}
	cases := []struct {
		name, args, outcome string
		dice                []int
		changes             []game.Change
	}{
		{"ability_check", `{"ability":"dexterity","approach":"Поднимаю решётку рычагом","action_id":"lift","target_id":"gate","bonus_source_ids":["lever"]}`,
			"failure", []int{20}, nil},
		{"use_item", fmt.Sprintf(`{"item_instance_id":%q}`, potion.String()),
			"used", []int{1, 2}, []game.Change{{Kind: "hp", TargetID: session.CharacterID.String(), Amount: 5},
				{Kind: "inventory", TargetID: session.CharacterID.String(), ItemID: potion.String(), Amount: -1}}},
		{"set_equipment", `{"slot_id":"main_hand","item_instance_id":null}`,
			"unequipped", nil, []game.Change{{Kind: "equipment", TargetID: session.CharacterID.String(), SlotID: "main_hand"}}},
		{"set_equipment", fmt.Sprintf(`{"slot_id":"main_hand","item_instance_id":%q}`, spear.String()),
			"equipped", nil, []game.Change{{Kind: "equipment", TargetID: session.CharacterID.String(), SlotID: "main_hand", ItemID: spear.String()}}},
		{"interact", `{"action_id":"open","target_id":"gate"}`,
			"applied", nil, []game.Change{{Kind: "fact_set", FactID: "gate_open"}}},
		{"cast_spell", fmt.Sprintf(`{"spell_id":"heal","target_ids":[%q]}`, session.CharacterID.String()),
			"cast", []int{3}, []game.Change{{Kind: "hp", TargetID: session.CharacterID.String(), Amount: 1},
				{Kind: "spell_slot", TargetID: session.CharacterID.String(), Level: 1, Amount: -1}}},
	}
	for _, tc := range cases {
		t.Run(tc.name+"/"+tc.outcome, func(t *testing.T) {
			resolver := game.Resolver{Rules: actionRules, RollDie: dice(t, tc.dice...)}
			result, next := executeTool(t, session, reserve(t, session), Tools{resolver}, tc.name, tc.args)
			if result.Outcome != tc.outcome || !reflect.DeepEqual(result.Changes, tc.changes) {
				t.Fatalf("unexpected result: %+v", result)
			}
			if tc.name == "ability_check" && (result.Rolls[0].Ability != "strength" || result.Rolls[0].Total != 23) {
				t.Fatalf("check must use its configured ability and bonus: %+v", result.Rolls)
			}
			session = next
		})
	}
}

func TestRejectMalformedArgumentsBeforeRolling(t *testing.T) {
	session, _, _ := fixture(t, false)
	req := reserve(t, session)
	tools := Tools{Resolver: game.Resolver{RollDie: dice(t)}}
	const basic = `{"ability":"strength","approach":"Проверка","action_id":"lift"`
	cases := []ToolCall{
		{Function: FunctionCall{"ability_check", json.RawMessage(basic + `,"dc":1}`)}},
		{Function: FunctionCall{"ability_check", json.RawMessage(basic + `,"bonus_source_ids":[null]}`)}},
		{Function: FunctionCall{"ability_check", json.RawMessage(basic + `,"ability":"willpower"}`)}},
		{Function: FunctionCall{"set_equipment", json.RawMessage(`{"slot_id":"main_hand"}`)}},
		{Function: FunctionCall{"attack", json.RawMessage(`{"kind":"unknown","target_id":"guard","source_id":"bolt"}`)}},
		{Function: FunctionCall{"cast_spell", json.RawMessage(`{"spell_id":"bolt","target_ids":["guard","guard"]}`)}},
	}
	for _, call := range cases {
		result, next, err := tools.execute(session, req, call)
		if err != nil || next != nil || result.Status != game.StatusRejected || result.Reason != "invalid_arguments" {
			t.Fatalf("bad arguments should be rejected: %+v, %+v, %v", call, result, err)
		}
	}
}

func TestRunPersistsAndReplaysWithRedis(t *testing.T) {
	addr := os.Getenv("AIDM_TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("set AIDM_TEST_REDIS_ADDR for a disposable Redis instance")
	}
	ctx := context.Background()
	store := sessionredis.NewRedisStore(addr, "", 0)
	session, spear, _ := fixture(t, true)
	if err := store.SaveActiveSession(ctx, session); err != nil {
		t.Fatal(err)
	}
	tools := Tools{Resolver: game.Resolver{RollDie: dice(t, 14, 4)}}
	req := Request{ID: uuid.New(), ExpectedRevision: 0}
	unavailable := ToolCall{Function: FunctionCall{"unknown", nil}}
	result, err := tools.Run(ctx, store, session.SessionID, req, unavailable)
	if err != nil || result.Status != game.StatusRejected {
		t.Fatalf("unknown tool: %+v, %v", result, err)
	}
	// Use another request so a leaked reservation cannot be mistaken for the active request.
	req.ID = uuid.New()
	call := ToolCall{Function: FunctionCall{"attack", json.RawMessage(fmt.Sprintf(
		`{"kind":"melee","target_id":"guard","source_id":%q,"hands":2}`, spear.String()))}}
	result, err = tools.Run(ctx, store, session.SessionID, req, call)
	if err != nil || result.Outcome != "hit" {
		t.Fatalf("initial call: %+v, %v", result, err)
	}
	repeated, err := tools.Run(ctx, store, session.SessionID, req, call)
	if err != nil || !reflect.DeepEqual(repeated, result) {
		t.Fatalf("replayed call: %+v, %v", repeated, err)
	}
	req.ID = uuid.New()
	if _, err := tools.Run(ctx, store, session.SessionID, req, call); !errors.Is(err, sessionredis.ErrStaleRevision) {
		t.Fatalf("stale request returned %v", err)
	}
}

func fixture(t *testing.T, combat bool) (*domain.ActiveSession, uuid.UUID, uuid.UUID) {
	t.Helper()
	heroID, spear, potion := uuid.New(), uuid.New(), uuid.New()
	hero := rawJSON(t, map[string]any{
		"class_id": items.ClassFighter, "level": 1, "hp": 5,
		"strength": 14, "dexterity": 10, "willpower": 14, "constitution": 12,
		"inventory": []items.ItemInstance{
			{InstanceID: spear, ItemDefID: "spear", Quantity: 1},
			{InstanceID: potion, ItemDefID: "healing_potion", Quantity: 2},
		},
		"equipment":    map[string]uuid.UUID{"main_hand": spear},
		"known_spells": []string{"heal", "bolt"}, "spell_slots": map[int]int{1: 1}, "metamagic_slots": 2,
	})
	session := &domain.ActiveSession{SessionID: uuid.New(), CharacterID: heroID, Status: "active",
		State: domain.Snapshot{Mode: "story", Hero: hero, World: json.RawMessage(
			`{"game_day":3,"facts":{"lever_present":true},"location_id":"castle","actors":{"guard":{"name":"Guard","hp":15,"max_hp":15,"armor_class":16}}}`)}}
	if combat {
		session.State.EnterCombat()
		session.State.Combat.ActiveActorID = heroID.String()
		session.State.Combat.DistanceZones[heroID.String()+":guard"] = "adjacent"
		session.State.Combat.ActionAvailable = true
	}
	return session, spear, potion
}

func reserve(t *testing.T, session *domain.ActiveSession) Request {
	t.Helper()
	id := uuid.New()
	if !session.TryAcquireRequest(id) {
		t.Fatal("cannot reserve test session")
	}
	return Request{ID: id, ExpectedRevision: session.Revision}
}

func executeTool(t *testing.T, session *domain.ActiveSession, req Request, tools Tools, name, args string) (game.Result, *domain.ActiveSession) {
	t.Helper()
	result, next, err := tools.execute(session, req, ToolCall{Function: FunctionCall{name, json.RawMessage(args)}})
	if err != nil || next == nil || result.Status != game.StatusResolved {
		t.Fatalf("%s did not resolve: %+v, %v", name, result, err)
	}
	return result, next
}

func dice(t *testing.T, rolls ...int) func(int) int {
	t.Helper()
	return func(sides int) int {
		t.Helper()
		if len(rolls) == 0 || rolls[0] < 1 || rolls[0] > sides {
			t.Fatalf("unexpected d%d roll with %v remaining", sides, rolls)
		}
		value := rolls[0]
		rolls = rolls[1:]
		return value
	}
}

func rawJSON(t *testing.T, value any) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}
