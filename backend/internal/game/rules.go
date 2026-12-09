package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"sort"
	"strings"

	items "github.com/Silenem/AI-Dungeon-Master/backend/DataBase"
	"github.com/google/uuid"
)

type ActionKey struct {
	ActionID, TargetID string
}

type BonusRule struct {
	Value        int
	RequiredFact string
}

type CheckRule struct {
	Ability         string
	DC              int
	RequiresTool    bool
	SuccessFact     string
	SuccessWithCost *CostRule
	Bonuses         map[string]BonusRule
}

type CostRule struct {
	Minimum int    `json:"minimum"`
	Fact    string `json:"fact"`
	Message string `json:"message"`
}

type InteractionRule struct {
	RequiredItemID string
	SuccessFact    string
	Pickup         bool
}

type SpellRule struct {
	Kind        string // attack, save, heal or effect
	Level       int    // 0 is a cantrip
	Targets     int    // 0 defaults to one
	RangeFeet   int
	Dice        items.Dice
	DamageType  string
	Bonus       int
	SaveAbility string
	SaveDC      int
	HalfOnSave  bool
	Effect      *EffectRule
	mysticSpell bool
}

type EffectRule struct {
	ID     string `json:"id"`
	Rounds int    `json:"rounds"`
}

// Rules come from the server/scenario, never from a tool call.
type Rules struct {
	Checks       map[ActionKey]CheckRule
	Interactions map[ActionKey]InteractionRule
	Spells       map[string]SpellRule
}

type Resolver struct {
	Rules   Rules
	RollDie func(sides int) int
}

func (r Resolver) dice(kind, target string, dice items.Dice, modifiers []Modifier) Roll {
	result := Roll{Kind: kind, TargetID: target, Sides: dice.Sides, Bonuses: modifiers}
	for range dice.Count {
		value := r.die(dice.Sides)
		result.Dice = append(result.Dice, value)
		result.Total += value
	}
	for _, modifier := range modifiers {
		result.Total += modifier.Value
	}
	return result
}

func (r Resolver) die(sides int) int {
	if r.RollDie != nil {
		return r.RollDie(sides)
	}
	return rand.IntN(sides) + 1
}

func (r Resolver) d20(kind, target, ability string, dc int, bonuses []Modifier, disadvantage bool) Roll {
	result := r.dice(kind, target, items.Dice{Count: 1, Sides: 20}, bonuses)
	result.Ability, result.Threshold = ability, dc
	result.Natural = result.Dice[0]
	if disadvantage {
		second := r.die(20)
		result.Dice = append(result.Dice, second)
		result.Natural = min(result.Natural, second)
		result.Total += result.Natural - result.Dice[0]
	}
	success := result.Total >= dc
	result.Success = &success
	return result
}

type CheckArgs struct {
	Ability        string     `json:"ability"`
	ActionID       string     `json:"action_id"`
	Approach       string     `json:"approach"`
	TargetID       string     `json:"target_id,omitempty"`
	ItemInstanceID *uuid.UUID `json:"item_instance_id,omitempty"`
	BonusSourceIDs []string   `json:"bonus_source_ids,omitempty"`
}

func (r Resolver) Check(s *State, args CheckArgs) Result {
	if denied := s.canAct(); denied != nil {
		return *denied
	}
	if !ValidID(args.ActionID) || strings.TrimSpace(args.Approach) == "" || len(args.Approach) > 2000 ||
		(args.TargetID != "" && !ValidID(args.TargetID)) || len(args.BonusSourceIDs) > 16 {
		return Rejected("invalid_check", "Укажите действие, цель при необходимости и способ проверки.")
	}
	if _, ok := abilityScore(s.Hero.Attributes, args.Ability); !ok {
		return Rejected("invalid_ability", "Выберите одну из четырёх характеристик героя.")
	}
	rule, ok := r.Rules.Checks[ActionKey{args.ActionID, args.TargetID}]
	if !ok {
		return Clarify("unknown_check", "Уточни цель и способ действия. Для этой попытки нет правила в текущей сцене.")
	}
	score, valid := abilityScore(s.Hero.Attributes, rule.Ability)
	if !valid || score < 1 || rule.DC < 1 {
		return Rejected("check_unconfigured", "Порог или характеристика проверки не настроены для сцены.")
	}
	if rule.RequiresTool && args.ItemInstanceID == nil {
		return Clarify("missing_tool", "Укажи предмет, которым герой выполняет проверку.")
	}
	if args.ItemInstanceID != nil {
		_, item, ok := s.item(*args.ItemInstanceID)
		if !ok || item.Tool == nil || !slices.Contains(item.Tool.Actions, args.ActionID) {
			return Rejected("wrong_tool", "У героя нет подходящего инструмента для этой попытки.")
		}
	}
	for _, source := range args.BonusSourceIDs {
		bonus, ok := rule.Bonuses[source]
		if !ok || (bonus.RequiredFact != "" && !s.World.Facts[bonus.RequiredFact]) {
			return Rejected("unknown_bonus", "Указанный источник бонуса недоступен.")
		}
	}
	keys := make([]string, 0, len(rule.Bonuses))
	for source, bonus := range rule.Bonuses {
		if bonus.RequiredFact == "" || s.World.Facts[bonus.RequiredFact] {
			keys = append(keys, source)
		}
	}
	sort.Strings(keys)
	bonuses := []Modifier{{SourceID: rule.Ability, Value: s.Hero.Attributes.Modifier(score)}}
	for _, source := range keys {
		bonuses = append(bonuses, Modifier{SourceID: source, Value: rule.Bonuses[source].Value})
	}
	roll := r.d20("check", args.TargetID, rule.Ability, rule.DC, bonuses, false)
	result := Result{Status: StatusResolved, Outcome: "failure", Rolls: []Roll{roll}}
	cost := rule.SuccessWithCost
	switch {
	case *roll.Success:
		result.Outcome = "success"
		s.setFact(rule.SuccessFact, &result)
	case cost != nil && roll.Total >= cost.Minimum:
		result.Outcome, result.Message = "success_with_cost", cost.Message
		s.setFact(rule.SuccessFact, &result)
		s.setFact(cost.Fact, &result)
	}
	return result
}

type InteractArgs struct {
	ActionID       string     `json:"action_id"`
	TargetID       string     `json:"target_id"`
	ItemInstanceID *uuid.UUID `json:"item_instance_id,omitempty"`
}

func (r Resolver) Interact(s *State, args InteractArgs) Result {
	if denied := s.canAct(); denied != nil {
		return *denied
	}
	if !ValidID(args.ActionID) || !ValidID(args.TargetID) {
		return Rejected("invalid_interaction", "Укажите действие и цель из текущей сцены.")
	}
	rule, ok := r.Rules.Interactions[ActionKey{args.ActionID, args.TargetID}]
	if !ok && args.ActionID == "pick_up" {
		if object, exists := s.World.Objects[args.TargetID]; exists && object.Item != nil {
			rule, ok = InteractionRule{Pickup: true}, true
		}
	}
	if !ok {
		return Rejected("unknown_interaction", "Такое взаимодействие не предусмотрено для этой цели.")
	}
	if rule.RequiredItemID != "" || args.ItemInstanceID != nil {
		if args.ItemInstanceID == nil {
			return Clarify("missing_item", "Укажи предмет для этого действия.")
		}
		_, item, available := s.item(*args.ItemInstanceID)
		if !available || item.ID != rule.RequiredItemID {
			return Rejected("wrong_item", "Указанный предмет не подходит для действия.")
		}
	}
	result := Result{Status: StatusResolved, Outcome: "applied"}
	if rule.Pickup {
		distance, known := s.distance(args.TargetID)
		if !known || distance > 5 {
			return Rejected("target_out_of_reach", "Чтобы подобрать предмет, нужно подойти к нему.")
		}
		object := s.World.Objects[args.TargetID]
		item := object.Item
		if item == nil || item.InstanceID == uuid.Nil || item.Quantity <= 0 {
			return Rejected("item_gone", "На этом месте предмета уже нет.")
		}
		for _, owned := range s.Hero.Inventory {
			if owned.InstanceID == item.InstanceID {
				return Rejected("item_already_owned", "Предмет уже в инвентаре героя.")
			}
		}
		s.Hero.Inventory = append(s.Hero.Inventory, *item)
		object.Item = nil
		s.World.Objects[args.TargetID] = object
		result.Changes = append(result.Changes, Change{
			Kind: "inventory", TargetID: s.HeroID, ItemID: item.InstanceID.String(), Amount: item.Quantity,
		})
	}
	s.setFact(rule.SuccessFact, &result)
	return result
}

func (s *State) setFact(id string, result *Result) {
	if id == "" || s.World.Facts[id] {
		return
	}
	s.World.Facts[id] = true
	result.Changes = append(result.Changes, Change{Kind: "fact_set", FactID: id})
}

type EquipmentArgs struct {
	SlotID         string     `json:"slot_id"`
	ItemInstanceID *uuid.UUID `json:"item_instance_id"`
}

func (r Resolver) SetEquipment(s *State, args EquipmentArgs) Result {
	if denied := s.canAct(); denied != nil {
		return *denied
	}
	switch args.SlotID {
	case "body", "main_hand", "off_hand":
	default:
		return Rejected("unknown_slot", "Доступные слоты: тело, основная и вторая рука.")
	}
	change := Change{Kind: "equipment", TargetID: s.HeroID, SlotID: args.SlotID}
	equipped := s.Hero.Equipment[args.SlotID]
	if args.ItemInstanceID == nil {
		if equipped == uuid.Nil {
			return Rejected("slot_empty", "В этом слоте уже нет предмета.")
		}
		delete(s.Hero.Equipment, args.SlotID)
		return Result{Status: StatusResolved, Outcome: "unequipped", Changes: []Change{change}}
	}
	id := *args.ItemInstanceID
	_, item, ok := s.item(id)
	if !ok || item.Equipment == nil || item.Equipment.Slot != args.SlotID {
		return Rejected("wrong_slot", "Этот предмет недоступен или не подходит для выбранного слота.")
	}
	if equipped == id {
		return Rejected("already_equipped", "Предмет уже экипирован.")
	}
	character := s.Hero.character()
	if armor := item.Equipment.Armor; armor != nil && !character.CanWearArmor(armor.Category) {
		return Rejected("armor_restricted", "Герой не может носить этот доспех.")
	}
	if item.Equipment.ACBonus > 0 && !character.CanUseShield() {
		return Rejected("shield_restricted", "Герой не может экипировать щит.")
	}
	if item.Weapon != nil && item.Weapon.Hands == 2 && s.Hero.Equipment["off_hand"] != uuid.Nil {
		return Rejected("hands_busy", "Для этого оружия нужны две свободные руки.")
	}
	if args.SlotID == "off_hand" {
		_, main, exists := s.item(s.Hero.Equipment["main_hand"])
		if exists && main.Weapon != nil && main.Weapon.Hands == 2 {
			return Rejected("hands_busy", "Обе руки заняты двуручным оружием.")
		}
	}
	s.Hero.Equipment[args.SlotID] = id
	change.ItemID = id.String()
	return Result{Status: StatusResolved, Outcome: "equipped", Changes: []Change{change}}
}

type UseItemArgs struct {
	ItemInstanceID uuid.UUID `json:"item_instance_id"`
	TargetID       string    `json:"target_id,omitempty"`
}

func (r Resolver) UseItem(s *State, args UseItemArgs) Result {
	if denied := s.canAct(); denied != nil {
		return *denied
	}
	index, item, ok := s.item(args.ItemInstanceID)
	if !ok || item.Consumable == nil || item.Consumable.Trigger != items.ConsumeOnUse ||
		item.Consumable.Healing == nil {
		return Rejected("item_not_usable", "У героя нет подходящего расходника для применения.")
	}
	if args.TargetID == "" {
		args.TargetID = s.HeroID
	}
	target, ok := s.vitals(args.TargetID)
	distance, known := s.distance(args.TargetID)
	if !ok || !known || distance > 5 {
		return Rejected("target_out_of_reach", "Цель применения должна быть рядом.")
	}
	if *target.status == "dead" || *target.hp >= target.maxHP {
		return Rejected("cannot_heal", "Цель сейчас нельзя лечить этим предметом.")
	}
	spec := item.Consumable.Healing
	roll := r.dice("healing", args.TargetID, spec.Dice, []Modifier{{SourceID: item.ID, Value: spec.Bonus}})
	return Result{
		Status: StatusResolved, Outcome: "used", Rolls: []Roll{roll},
		Changes: []Change{target.heal(roll.Total), s.takeOne(index)},
	}
}

type vitals struct {
	id         string
	hp         *int
	maxHP      int
	status     *string
	attributes items.Attributes
	effects    *[]json.RawMessage
	ac         int
	zeroHPMode items.ZeroHPMode
}

func (s *State) vitals(id string) (vitals, bool) {
	if id == s.HeroID {
		h := &s.Hero
		character := h.character()
		return vitals{id, &h.HP, character.MaxHP(), &h.Status, h.Attributes, &h.Effects, s.heroAC(), s.ZeroHPMode}, true
	}
	a := s.World.Actors[id]
	if a == nil || a.MaxHP < 1 || a.ArmorClass < 1 {
		return vitals{}, false
	}
	return vitals{id, &a.HP, a.MaxHP, &a.Status, a.Attributes, &a.Effects, a.ArmorClass, items.ZeroHPHardcore}, true
}

func (s *State) heroAC() int {
	dex := s.Hero.Attributes.Modifier(s.Hero.Dexterity)
	var armor *items.ArmorSpec
	if _, def, ok := s.item(s.Hero.Equipment["body"]); ok && def.Equipment != nil && def.Equipment.Armor != nil {
		armor = def.Equipment.Armor
	}
	shield := 0
	if _, def, ok := s.item(s.Hero.Equipment["off_hand"]); ok && def.Equipment != nil {
		shield = def.Equipment.ACBonus
	}
	return EquippedArmorClass(dex, armor, shield)
}

func EquippedArmorClass(dex int, armor *items.ArmorSpec, shield int) int {
	if armor == nil {
		return 10 + dex + shield
	}
	switch armor.Category {
	case items.ArmorHeavy:
		dex = 0
	case items.ArmorMedium:
		dex = min(dex, 2)
	}
	return armor.BaseAC + dex + shield
}

func (v vitals) heal(amount int) Change {
	before := *v.hp
	*v.hp = min(v.maxHP, before+max(amount, 0))
	if *v.hp > 0 && *v.status == "unconscious" {
		*v.status = "alive"
	}
	return Change{Kind: "hp", TargetID: v.id, Amount: *v.hp - before, Status: *v.status}
}

func (v vitals) damage(amount int) Change {
	before := *v.hp
	newHP, status := items.ApplyDamage(before, amount, v.zeroHPMode)
	*v.hp, *v.status = newHP, status
	return Change{Kind: "hp", TargetID: v.id, Amount: newHP - before, Status: status}
}
