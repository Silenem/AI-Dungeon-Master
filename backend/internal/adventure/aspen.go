// Package adventure defines the authored scenes and consequences of the v0 adventure.
package adventure

import (
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"

	data "github.com/Silenem/AI-Dungeon-Master/backend/DataBase"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/game"
	"github.com/google/uuid"
)

const (
	ID      = "aspen-ford"
	Version = 5
)

type Option struct {
	ID      string `json:"id"`
	Example string `json:"example"`
}

type Scene struct {
	Title          string        `json:"title"`
	Description    string        `json:"description"`
	Objective      string        `json:"objective,omitempty"`
	Options        []Option      `json:"options"`
	Opponent       string        `json:"-"`
	Targets        []SceneTarget `json:"-"`
	Speakers       []SceneTarget `json:"-"`
	CombatDistance int           `json:"-"`
}

type Outcome struct {
	game.Result
	Confirmed string         `json:"confirmed"`
	Location  string         `json:"location"`
	Ending    string         `json:"ending,omitempty"`
	Speech    *SpeechContext `json:"-"`
	Brief     bool           `json:"-"`
}

func (s *Story) Initial(character *data.Character) (domain.Snapshot, error) {
	snapshot := domain.Snapshot{
		SchemaVersion: 1, World: json.RawMessage(`{"game_day":1}`),
		Adventure: &domain.AdventureProgress{Location: s.Start},
	}
	state := &game.State{
		Mode: "story", HeroID: character.ID.String(),
		Hero: game.Hero{
			Attributes: character.Stats, ClassID: character.ClassID, SubclassID: character.SubclassID,
			Level: character.Level, HP: character.MaxHP(), Inventory: character.StartingGear.Inventory,
			Equipment: character.StartingGear.Equipment,
		},
		World: game.World{
			GameDay: 1, Facts: make(map[string]bool), Actors: map[string]*game.Actor{},
			Objects: make(map[string]game.SceneObject), DistanceFeet: map[string]int{},
		},
	}
	maps.Copy(state.World.Facts, s.InitialFacts)
	for id, definition := range s.Objects {
		state.World.Objects[id] = object(definition.Item)
		state.World.DistanceFeet[state.HeroID+":"+id] = 5
	}
	return state.SaveInto(snapshot)
}

func object(itemID string) game.SceneObject {
	return game.SceneObject{Item: &data.ItemInstance{InstanceID: uuid.New(), ItemDefID: itemID, Quantity: 1}}
}

func (s *Story) Describe(snapshot domain.Snapshot, state *game.State) Scene {
	progress := snapshot.Adventure
	if progress == nil {
		return Scene{}
	}
	place := s.Locations[progress.Location]
	scene := Scene{Title: place.Title, Description: place.describe(state.World.Facts), Options: []Option{}}
	if progress.Ending != "" {
		scene.Description = s.Endings[progress.Ending]
		return scene
	}
	add := func(id, example string) { scene.Options = append(scene.Options, Option{id, example}) }
	for _, npc := range s.presentNPCs(progress.Location, state) {
		scene.Speakers = append(scene.Speakers, npc.SceneTarget)
	}
	if state.Mode == "combat" {
		enemy := s.combatEncounter(state, progress.Location)
		scene.Opponent = enemy.Name
		scene.Targets = []SceneTarget{{ID: enemy.ID, Name: enemy.Name}}
		scene.CombatDistance = state.World.DistanceFeet[state.HeroID+":"+enemy.ID]
		target, approach := "противника", "Подхожу вплотную"
		if enemy.ID == "klim" {
			target, approach = "Клима", "Подхожу к Климу вплотную"
		}
		if state.Combat != nil && state.Combat.MovementLeft > 0 {
			feet := scene.CombatDistance
			if feet > 5 {
				add("move_close", approach)
			}
			if feet < 60 {
				add("move_back", "Отхожу от "+target)
			}
		}
		if state.Combat != nil && state.Combat.ActionAvailable {
			add("attack", "Атакую "+target+" оружием")
			add("attack_unarmed", "Бью "+target+" кулаком")
			if state.Hero.ClassID == data.ClassMystic {
				add("cast_fire", "Применяю Огненный снаряд на "+target)
				add("cast_ice", "Применяю Луч холода на "+target)
				add("heal_spell", "Применяю Лечение ран на себя")
			}
			if inventoryItem(state, "healing_potion") != nil {
				add("drink", "Пью зелье лечения")
			}
			if inventoryItem(state, "shortsword") != nil && state.Hero.Equipment["main_hand"] != *inventoryItem(state, "shortsword") {
				add("equip_sword", "Экипирую короткий меч")
			}
		}
		add("end_turn", "Завершаю боевой ход")
		return scene
	}
	scene.Targets = scene.Speakers
	for _, option := range place.Options {
		if option.When.Match(state.World.Facts) &&
			(option.Object == "" || state.World.Objects[option.Object].Item != nil) &&
			(option.Class == "" || option.Class == state.Hero.ClassID) &&
			!s.defeatedDialogue(progress.Location, option.ID, state) {
			scene.Options = append(scene.Options, option.Option)
		}
	}
	if s.Metadata.ID == ID && s.Metadata.Version >= 5 {
		addOpenSceneOptions(&scene, progress.Location, s.Tavern != nil)
		if !state.World.Facts["tina_safe"] && !state.World.Facts["curse_ended"] {
			switch progress.Location {
			case "tavern", "square", "well":
				add("follow_mill", "Ищу дорогу к старой мельнице вдоль канала")
			}
		}
	}
	if inventoryItem(state, "healing_potion") != nil && state.Hero.HP < heroMaxHP(state.Hero) {
		add("drink", "Пью зелье лечения")
	}
	add("observe", "Осматриваюсь и жду")
	return scene
}

func heroMaxHP(hero game.Hero) int {
	character := data.Character{ClassID: hero.ClassID, Level: hero.Level, Stats: hero.Attributes}
	return character.MaxHP()
}

func (s *Story) Resolve(snapshot domain.Snapshot, state *game.State, decision Decision, input string, roll func(int) int) (domain.Snapshot, Outcome, error) {
	if snapshot.Adventure == nil || snapshot.Adventure.Ending != "" {
		return snapshot, Outcome{}, errors.New("adventure is not active")
	}
	progress := *snapshot.Adventure
	snapshot.Adventure = &progress
	if s.Metadata.Version >= 5 {
		if progress.Visits == nil {
			progress.Visits = make(map[string]int)
		} else {
			progress.Visits = maps.Clone(progress.Visits)
		}
		_, seen := s.Locations[progress.Location].description(state.World.Facts)
		progress.Visits[progress.Location] = seen
	}
	scene := s.Describe(snapshot, state)
	var result game.Result
	var confirmed string
	var speech *SpeechContext
	resolver := game.Resolver{Rules: s.rules, RollDie: roll}
	decision = s.resolveIntent(scene, progress.Location, decision, input)
	switch {
	case decision.Action == talkNPC:
		speech = s.speech(progress.Location, state, decision, "")
		if speech == nil {
			result, confirmed = rejected("speaker_unavailable", "Этого собеседника сейчас нет рядом. Можно обратиться к присутствующим.")
		} else {
			result = game.Result{Status: game.StatusResolved, Outcome: talkNPC}
			confirmed = speech.Canon
			if confirmed == "" {
				confirmed = "Разговор с персонажем «" + speech.Name + "»."
			}
		}
	case state.Mode != "combat" && IsAttackAction(decision.Action):
		result, confirmed = s.attackFromScene(state, progress.Location, resolver, decision)
	case state.Mode == "combat" && IsAttackAction(decision.Action) && decision.TargetID != "" &&
		decision.TargetID != s.combatEncounter(state, progress.Location).ID:
		result, confirmed = rejected("wrong_combat_target", "Эта цель не участвует в текущем бою.")
	case state.Mode == "combat":
		result, confirmed = s.resolveCombatTurn(state, progress.Location, resolver, decision)
	case hasOption(scene, decision.Action) || (decision.Action == tavernStatus && hasOption(scene, tavernDrink)):
		result, confirmed = s.apply(state, &progress, resolver, decision.Action, input)
		if result.Status == game.StatusResolved {
			speech = s.speech(progress.Location, state, decision, confirmed)
		}
	default:
		result, confirmed = s.resolveUnlisted(state, progress.Location, decision.Action, input)
	}
	if result.Status == game.StatusResolved {
		s.applyEvents(state, &progress, &result)
	}
	if progress.Ending != "" {
		confirmed += " " + s.Endings[progress.Ending]
	}
	outcome := Outcome{
		Result: result, Confirmed: strings.TrimSpace(confirmed), Location: progress.Location, Ending: progress.Ending,
		Speech: speech, Brief: snapshot.Mode == "combat" || state.Mode == "combat" ||
			strings.HasPrefix(decision.Action, "go_") || decision.Action == "follow_mill" ||
			decision.Action == "observe" || result.Status != game.StatusResolved,
	}
	snapshot, err := state.SaveInto(snapshot)
	return snapshot, outcome, err
}

func (s *Story) apply(state *game.State, progress *domain.AdventureProgress, resolver game.Resolver, action, input string) (game.Result, string) {
	facts := state.World.Facts
	ok := game.Result{Status: game.StatusResolved, Outcome: "applied"}
	if result, message, handled := s.applyOpenScene(state, progress, resolver, action, input); handled {
		return result, message
	}
	for _, line := range s.Dialogue[action] {
		if line.When.Match(facts) {
			for _, fact := range line.Set {
				facts[fact] = true
			}
			return ok, line.Text
		}
	}
	if strings.HasPrefix(action, "go_") {
		description := s.arrive(progress, state, strings.TrimPrefix(action, "go_"))
		if progress.Location == "well" && strings.Contains(normalized(input), "бензин") {
			description += " Бензина здесь нет, и герой не приносил его с собой."
		}
		if progress.Location == "square" && strings.Contains(normalized(input), "бочк") {
			description = "Хозяин придерживает бочку: «Бочкой не угощаю». Герой выходит без неё. " + description
		}
		return ok, description
	}
	if enemy, ok := s.Encounters[action]; ok {
		return startCombat(state, resolver, enemy)
	}
	if target, ok := strings.CutPrefix(action, "take_"); ok {
		result := resolver.Interact(state, game.InteractArgs{ActionID: "pick_up", TargetID: target})
		if result.Status != game.StatusResolved {
			return result, result.Message
		}
		object := s.Objects[target]
		if object.PickupFact != "" {
			facts[object.PickupFact] = true
		}
		return result, object.PickupText
	}
	switch action {
	case "follow_mill":
		return s.followMill(state, progress, resolver, input)
	case "observe":
		return ok, s.arrive(progress, state, progress.Location)
	case "force_door", "pick_lock", "freeze_lock":
		return s.openStorehouse(state, resolver, action, input)
	case "ring_bell":
		if reminder := s.Messages["bell_needs_names"]; reminder != "" {
			text := strings.ReplaceAll(normalized(input), "ё", "е")
			if !containsAny(text, "имен", "отпева", "отпеть", "помина") ||
				containsAny(text, "не называ", "без имен", "не отпева", "не помина") {
				return rejected("names_not_spoken", reminder)
			}
		}
		id := inventoryItem(state, "bell_clapper")
		if id == nil {
			return rejected("missing_clapper", "У героя нет языка колокола.")
		}
		state.Hero.Inventory = slices.DeleteFunc(state.Hero.Inventory, func(item data.ItemInstance) bool { return item.InstanceID == *id })
		ok.Changes = append(ok.Changes, game.Change{Kind: "inventory", TargetID: state.HeroID, ItemID: id.String(), Amount: -1})
		facts["bell_restored"] = true
		return ok, s.Messages["bell_rite"]
	case "rite":
		if state.Hero.SpellSlots[1] < 1 {
			return rejected("no_spell_slot", "Для отпевания без языка нужна свободная ячейка первого круга.")
		}
		result := resolver.Check(state, game.CheckArgs{ActionID: "rite", TargetID: "well", Ability: "willpower", Approach: input})
		if result.Status == game.StatusResolved {
			state.Hero.SpellSlots[1]--
			result.Changes = append(result.Changes, game.Change{Kind: "spell_slot", TargetID: state.HeroID, Level: 1, Amount: -1})
		}
		if facts["rest_spirit"] {
			if facts["ritual_cost"] {
				before := state.Hero.HP
				state.Hero.HP = max(1, before-1)
				result.Changes = append(result.Changes, game.Change{Kind: "hp", TargetID: state.HeroID, Amount: state.Hero.HP - before})
				return result, s.Messages["rite_cost"]
			}
			return result, s.Messages["rite_success"]
		}
		return result, s.Messages["rite_failed"]
	case "start_fight":
		enemy := s.Encounter
		enemy.StartText = s.Messages["fight"]
		return startCombat(state, resolver, enemy)
	case "drink":
		if state.Mode != "combat" {
			id := inventoryItem(state, "healing_potion")
			if id == nil {
				return rejected("no_potion", "У героя нет зелья лечения.")
			}
			result := resolver.UseItem(state, game.UseItemArgs{ItemInstanceID: *id, TargetID: state.HeroID})
			if result.Status != game.StatusResolved {
				return result, result.Message
			}
			return result, "Герой выпивает зелье и восстанавливает здоровье."
		}
	}
	return rejected("unknown_action", "Обстановка не позволяет выполнить это действие здесь.")
}

func startCombat(state *game.State, resolver game.Resolver, enemy encounter) (game.Result, string) {
	result := resolver.StartCombat(state, enemy.opponent(state.World.Facts))
	if result.Status != game.StatusResolved {
		return result, result.Message
	}
	if enemy.ID == "klim" {
		state.World.Facts["klim_called"] = true
	}
	return finishCombat(state, enemy, result, strings.TrimSpace(enemy.StartText+" "+result.Message))
}

func rejected(code, message string) (game.Result, string) {
	return game.Rejected(code, message), message
}

func inventoryItem(state *game.State, id string) *uuid.UUID {
	for _, item := range state.Hero.Inventory {
		if item.ItemDefID == id && item.Quantity > 0 {
			return &item.InstanceID
		}
	}
	return nil
}

func (s *Story) openStorehouse(state *game.State, resolver game.Resolver, action, input string) (game.Result, string) {
	check := s.Checks[action]
	args := game.CheckArgs{ActionID: action, TargetID: check.Target, Approach: input, Ability: check.Ability}
	if check.Tool != "" {
		args.ItemInstanceID = inventoryItem(state, check.Tool)
		if args.ItemInstanceID == nil {
			return rejected("missing_tool", "Для взлома нужны воровские инструменты. Бросок не требуется.")
		}
	}
	if check.Spell != "" && !slices.Contains(state.Hero.KnownSpells, check.Spell) {
		return rejected("spell_unknown", "Герой не знает нужного заклинания. Бросок не требуется.")
	}
	result := resolver.Check(state, args)
	if result.Message != "" {
		return result, result.Message
	}
	if state.World.Facts["storehouse_open"] {
		return result, s.Messages["door_open"]
	}
	return result, s.Messages["door_closed"]
}

func combatAction(state *game.State, resolver game.Resolver, enemy game.Opponent, action string) (game.Result, string) {
	var result game.Result
	switch action {
	case "move_close":
		result = resolver.MoveInCombat(state, enemy.ID, true)
	case "move_back":
		result = resolver.MoveInCombat(state, enemy.ID, false)
	case "end_turn":
		result = resolver.EndCombatTurn(state, enemy)
	case "attack":
		id := state.Hero.Equipment["main_hand"]
		kind, hands := "melee", 0
		for _, item := range state.Hero.Inventory {
			if item.InstanceID == id {
				def, found := data.LookupItem(item.ItemDefID)
				if found && def.Weapon != nil {
					if !def.Weapon.Melee {
						kind = "ranged"
					} else if def.Weapon.TwoHandedDamage != nil && state.Hero.Equipment["off_hand"] == uuid.Nil {
						hands = 2
					}
				}
			}
		}
		result = resolver.Attack(state, game.AttackArgs{Kind: kind, TargetID: enemy.ID, SourceID: id.String(), Hands: hands})
	case "attack_unarmed":
		result = resolver.Attack(state, game.AttackArgs{Kind: "unarmed", TargetID: enemy.ID, SourceID: "unarmed"})
	case "cast_fire", "cast_ice":
		spell := "fire_bolt"
		if action == "cast_ice" {
			spell = "ray_of_frost"
		}
		result = resolver.Attack(state, game.AttackArgs{Kind: "magic", TargetID: enemy.ID, SourceID: spell})
	case "heal_spell":
		result = resolver.CastSpell(state, game.CastSpellArgs{SpellID: "cure_wounds", TargetIDs: []string{state.HeroID}})
	case "drink":
		id := inventoryItem(state, "healing_potion")
		if id == nil {
			return rejected("no_potion", "У героя нет зелья лечения.")
		}
		result = resolver.UseItem(state, game.UseItemArgs{ItemInstanceID: *id, TargetID: state.HeroID})
	case "equip_sword":
		id := inventoryItem(state, "shortsword")
		if id == nil {
			return rejected("no_sword", "У героя нет короткого меча.")
		}
		result = resolver.SetEquipment(state, game.EquipmentArgs{SlotID: "main_hand", ItemInstanceID: id})
	default:
		return rejected("unknown_combat_action", "Выбери действие, доступное в бою.")
	}
	if result.Status == game.StatusResolved && action != "move_close" && action != "move_back" && action != "end_turn" {
		state.SpendAction()
	}
	if result.Message != "" {
		return result, result.Message
	}
	switch result.Outcome {
	case "moved":
		if action == "move_close" {
			return result, "Герой сократил расстояние до противника."
		}
		return result, "Герой отступил от противника."
	case "miss":
		return result, "Атака не попала в противника."
	case "hit", "critical_hit":
		return result, "Атака попала. Противник получил урон."
	case "used":
		return result, "Герой выпивает зелье и восстанавливает здоровье."
	default:
		return result, "Действие выполнено. Бой продолжается."
	}
}

func finishCombat(state *game.State, enemy encounter, result game.Result, message string) (game.Result, string) {
	actor := state.World.Actors[enemy.ID]
	switch {
	case state.Hero.HP <= 0:
		state.World.Facts["hero_fallen"] = true
		if enemy.sceneFight {
			state.World.Facts["scene_fight_hero_fallen"] = true
		}
	case actor != nil && actor.HP <= 0:
		defeatFact := enemy.DefeatFact
		if defeatFact == "" {
			defeatFact = "klim_defeated"
		}
		state.World.Facts[defeatFact] = true
		message = strings.TrimSpace(message + " " + enemy.VictoryText)
	default:
		return result, message
	}
	state.Combat, state.Mode = nil, "story"
	return result, message
}
