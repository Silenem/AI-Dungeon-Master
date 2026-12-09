package adventure

import (
	"strings"

	"github.com/Silenem/AI-Dungeon-Master/backend/internal/game"
)

func combatIntent(scene Scene, decision Decision, input string) Decision {
	if containsAny(input, "не бью", "не атакую", "не отхожу", "не подхожу") {
		if IsAttackAction(decision.Action) || decision.Action == "move_close" || decision.Action == "move_back" {
			decision.Action = "blocked"
		}
		decision.Move = ""
		return decision
	}
	move := ""
	switch {
	case containsAny(input, "отхожу", "отхожу назад", "отступаю", "отступить", "разрываю дистанцию"):
		move = "move_back"
	case containsAny(input, "подхожу", "подбегаю", "подбираюсь", "приближаюсь", "сокращаю дистанцию", "шаг ближе", "вплотную"):
		move = "move_close"
	}
	switch {
	case containsAny(input, "заканчиваю ход", "заканчиваю свой ход", "завершаю ход", "завершаю боевой ход",
		"передаю ход", "пропускаю ход", "даю противнику сходить", "даю ему сходить", "на этом мой ход закончен"):
		decision.Action = "end_turn"
	case containsAny(input, "огненный снаряд", "снарядом огня"):
		decision.Action = "cast_fire"
	case containsAny(input, "луч холода", "лучом холода"):
		decision.Action = "cast_ice"
	case containsAny(input, "лечение ран", "подлечиваю себя"):
		decision.Action = "heal_spell"
	case containsAny(input, "пью зелье", "выпиваю зелье"):
		decision.Action = "drink"
	case containsAny(input, "бью", "ударяю", "атакую", "наношу", "пинаю", "колю", "стреляю", "тычок"):
		switch {
		case containsAny(input, "кулак", "кулаком", "без оружия", "голыми руками", "локтем", "пинаю", "пинок"):
			decision.Action = "attack_unarmed"
		case containsAny(input, "посох", "копь", "меч", "оруж", "лук", "стреляю"):
			decision.Action = "attack"
		}
	}
	if move != "" {
		if !hasOption(scene, move) && (IsAttackAction(decision.Action) || decision.Action == "end_turn") {
			// A hero already within reach can still use the attack that follows.
			if move == "move_close" && scene.CombatDistance == 5 {
				move = ""
			}
		}
		if decision.Action == "blocked" || decision.Action == "improvise" || decision.Action == "" || decision.Action == move {
			decision.Action, decision.Move = move, ""
		} else {
			decision.Move = move
		}
	} else {
		// The separate movement can only be used when the player stated it.
		decision.Move = ""
	}
	if IsAttackAction(decision.Action) && len(scene.Targets) == 1 {
		if named := addressedSpeaker(scene.Speakers, input); named != "" {
			decision.TargetID = named
		} else if decision.TargetID == "" {
			decision.TargetID = scene.Targets[0].ID
		}
	}
	return decision
}

func (s *Story) resolveCombatTurn(state *game.State, location string, resolver game.Resolver, decision Decision) (game.Result, string) {
	enemy := s.combatEncounter(state, location)
	if state.Combat == nil || enemy.ID == "" {
		return rejected("combat_unavailable", "Не удалось восстановить очередь боя.")
	}
	opponent := enemy.opponent(state.World.Facts)
	var movement game.Result
	var moved string
	if decision.Move != "" && decision.Move != decision.Action {
		movement, moved = combatAction(state, resolver, opponent, decision.Move)
		if movement.Status != game.StatusResolved {
			return movement, moved
		}
	}
	var result game.Result
	var message string
	switch decision.Action {
	case "move_close", "move_back", "end_turn":
		result, message = combatAction(state, resolver, opponent, decision.Action)
	case "attack", "attack_unarmed", "cast_fire", "cast_ice", "heal_spell", "drink", "equip_sword":
		if !state.Combat.ActionAvailable {
			result, message = rejected("action_spent", "Основное действие уже потрачено. Скажи «заканчиваю ход», чтобы дать противнику сходить.")
		} else {
			result, message = combatAction(state, resolver, opponent, decision.Action)
		}
	default:
		if !state.Combat.ActionAvailable {
			result, message = rejected("action_spent", "Основное действие уже потрачено. Скажи «заканчиваю ход», чтобы дать противнику сходить.")
		} else {
			result, message = rejected("combat_intent_required", "Скажи, чем атакуешь, куда перемещаешься или что заканчиваешь ход.")
		}
	}
	if movement.Status == game.StatusResolved {
		if result.Status != game.StatusResolved {
			movement.Reason = result.Reason
			return movement, moved + " " + message
		}
		result.Rolls = append(movement.Rolls, result.Rolls...)
		result.Changes = append(movement.Changes, result.Changes...)
		message = strings.TrimSpace(moved + " " + message)
	}
	return finishCombat(state, enemy, result, message)
}
