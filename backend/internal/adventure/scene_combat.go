package adventure

import (
	"slices"
	"strings"

	data "github.com/Silenem/AI-Dungeon-Master/backend/DataBase"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/game"
	"github.com/google/uuid"
)

const sceneDefeatEnding = "hero_defeated_in_scene"

type SceneTarget struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Aliases []string `json:"aliases,omitempty"`
}

type sceneNPC struct {
	SceneTarget
	When       domain.FactConditions `json:"when"`
	Distance   int                   `json:"distance"`
	HP         int                   `json:"hp"`
	ArmorClass int                   `json:"armor_class"`
	Dialogue   []string              `json:"dialogue"`
}

func npcDefeated(state *game.State, id string) bool {
	actor := state.World.Actors[id]
	return actor != nil && actor.HP <= 0
}

func (s *Story) presentNPCs(location string, state *game.State) []sceneNPC {
	var npcs []sceneNPC
	for _, npc := range s.SceneNPCs[location] {
		if npc.When.Match(state.World.Facts) && !npcDefeated(state, npc.ID) {
			npcs = append(npcs, npc)
		}
	}
	return npcs
}

func (s *Story) defeatedDialogue(location, action string, state *game.State) bool {
	return slices.ContainsFunc(s.SceneNPCs[location], func(npc sceneNPC) bool {
		return npcDefeated(state, npc.ID) && slices.Contains(npc.Dialogue, action)
	})
}

// A scene actor uses an authored combat profile when it has one. Everyone
// else uses the regular civilian profile, with per-NPC HP and armor overrides.
func (s *Story) encounterForNPC(npc sceneNPC) encounter {
	distance := npc.Distance
	if distance == 0 {
		distance = 5
	}
	for _, enemy := range s.Encounters {
		if npc.ID == enemy.ID {
			enemy.distance = distance
			return enemy
		}
	}
	if npc.ID == s.Encounter.ID {
		enemy := s.Encounter
		enemy.distance = distance
		return enemy
	}
	hp, ac := npc.HP, npc.ArmorClass
	if hp == 0 {
		hp = 6
	}
	if ac == 0 {
		ac = 10
	}
	return encounter{
		ID: npc.ID, Name: npc.Name, distance: distance, sceneFight: true,
		Actor: game.Actor{Attributes: data.Attributes{Strength: 10, Dexterity: 10, Willpower: 10, Constitution: 10}, HP: hp, MaxHP: hp, ArmorClass: ac},
		Reach: 5, Movement: 30, DamageSides: 4,
		StartText:   "Начинается бой. Противник — " + npc.Name + ".",
		DefeatFact:  "npc_defeated:" + npc.ID,
		VictoryText: npc.Name + " больше не может продолжать бой.",
	}
}

func IsAttackAction(action string) bool {
	switch action {
	case "attack", "attack_unarmed", "cast_fire", "cast_ice":
		return true
	default:
		return false
	}
}

func namedSceneAttack(scene Scene, input string) (Decision, bool) {
	if scene.Opponent != "" || strings.Contains(input, "не бью") || strings.Contains(input, "не атакую") || strings.Contains(input, "не ударяю") ||
		!strings.Contains(input, "бью") && !strings.Contains(input, "атакую") && !strings.Contains(input, "ударяю") {
		return Decision{}, false
	}
	var matched string
	for _, target := range scene.Targets {
		if !strings.Contains(input, normalized(target.Name)) {
			found := false
			for _, alias := range target.Aliases {
				if alias != "" && strings.Contains(input, normalized(alias)) {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		if matched != "" && matched != target.ID {
			return Decision{}, false
		}
		matched = target.ID
	}
	if matched == "" {
		return Decision{}, false
	}
	action := "attack"
	if strings.Contains(input, "кулак") || strings.Contains(input, "без оружия") || strings.Contains(input, "пощёчин") {
		action = "attack_unarmed"
	}
	decision := scriptedDecision(action)
	decision.TargetID = matched
	return decision, true
}

func (s *Story) attackFromScene(state *game.State, location string, resolver game.Resolver, decision Decision) (game.Result, string) {
	for _, npc := range s.presentNPCs(location, state) {
		if npc.ID != decision.TargetID {
			continue
		}
		if decision.Action == "attack" && state.Hero.Equipment["main_hand"] == uuid.Nil {
			return rejected("weapon_not_equipped", "У героя нет оружия в основной руке.")
		}
		if (decision.Action == "cast_fire" || decision.Action == "cast_ice") && state.Hero.ClassID != data.ClassMystic {
			return rejected("spell_unknown", "Герой не знает этого заклинания.")
		}
		enemy := s.encounterForNPC(npc)
		result, confirmed := startCombat(state, resolver, enemy)
		if result.Status != game.StatusResolved || state.Mode != "combat" {
			return result, confirmed
		}
		if location == "tavern" {
			state.World.Facts["tavern_brawl"] = true
		}
		// StartCombat resolves the opponent first when it wins initiative.
		// The hero's declared attack then uses the same checks as later turns.
		attack, detail := combatAction(state, resolver, enemy.opponent(state.World.Facts), decision.Action)
		result.Rolls = append(result.Rolls, attack.Rolls...)
		result.Changes = append(result.Changes, attack.Changes...)
		result.Reason = attack.Reason
		return finishCombat(state, enemy, result, strings.TrimSpace(confirmed+" "+detail))
	}
	if decision.TargetID == "" {
		return rejected("target_required", "Для атаки нужна конкретная цель в этой сцене.")
	}
	return rejected("target_unavailable", "Этой цели сейчас нет среди доступных участников сцены.")
}
