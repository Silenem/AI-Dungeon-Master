package game

import (
	"encoding/json"
	"slices"

	items "github.com/Silenem/AI-Dungeon-Master/backend/DataBase"
	"github.com/google/uuid"
)

const mysticProficiencyBonus = 2 // Levels 1 and 2 use the same bonus.

type AttackArgs struct {
	Kind             string `json:"kind"`
	TargetID         string `json:"target_id"`
	SourceID         string `json:"source_id"`
	Hands            int    `json:"hands,omitempty"`
	PreferredAbility string `json:"preferred_ability,omitempty"`
}

func (r Resolver) Attack(s *State, args AttackArgs) Result {
	if s.Mode != "combat" {
		return Rejected("combat_required", "Для атаки сначала нужно начать бой.")
	}
	if denied := s.canAct(); denied != nil {
		return *denied
	}
	if !ValidID(args.TargetID) || !ValidID(args.SourceID) || args.TargetID == s.HeroID {
		return Rejected("invalid_target", "Укажите противника и источник атаки из текущей сцены.")
	}
	target, ok := s.vitals(args.TargetID)
	feet, known := s.distance(args.TargetID)
	if !ok || *target.hp <= 0 {
		return Rejected("invalid_target", "Выбранный противник недоступен для атаки.")
	}
	if !known {
		return Rejected("unknown_distance", "Для этой цели в сцене ещё не задана дистанция.")
	}
	if args.Kind == "magic" {
		return r.magicAttack(s, args, target, feet)
	}
	if args.Kind == "unarmed" {
		if args.SourceID != "unarmed" || args.Hands != 0 || args.PreferredAbility != "" {
			return Rejected("invalid_unarmed_attack", "Для удара без оружия выбери только противника.")
		}
		if feet > 5 {
			return Rejected("target_out_of_reach", "Для удара кулаком цель должна быть вплотную.")
		}
		return r.unarmedAttack(target, s.Hero.Attributes)
	}
	if args.Kind != "melee" && args.Kind != "ranged" {
		return Rejected("unknown_attack", "Укажите ближнюю, дальнюю или магическую атаку.")
	}
	id, err := uuid.Parse(args.SourceID)
	if err != nil || id != s.Hero.Equipment["main_hand"] {
		return Rejected("weapon_not_equipped", "Укажи UUID оружия, экипированного в основной руке.")
	}
	weaponIndex, def, ok := s.item(id)
	if !ok || def.Weapon == nil {
		return Rejected("weapon_missing", "Этот экземпляр оружия недоступен герою.")
	}
	weapon := def.Weapon
	dice, hands := weapon.Damage, weapon.Hands
	disadvantage, thrown := false, false
	switch args.Kind {
	case "melee":
		if !weapon.Melee || feet > 5 {
			return Rejected("target_out_of_reach", "Цель должна быть вплотную к герою.")
		}
		switch {
		case args.Hands == 0 || args.Hands == weapon.Hands:
		case args.Hands == 2 && weapon.TwoHandedDamage != nil:
			dice, hands = *weapon.TwoHandedDamage, 2
		default:
			return Rejected("invalid_grip", "Оружие не поддерживает указанный хват.")
		}
	case "ranged":
		if args.Hands != 0 || weapon.Range == nil || feet > weapon.Range.LongFeet {
			return Rejected("target_out_of_range", "Эта дальняя атака недоступна с выбранной дистанции или хватом.")
		}
		disadvantage = feet > weapon.Range.NormalFeet
		thrown = weapon.Melee && weapon.AmmunitionID == ""
	}
	if hands == 2 && s.Hero.Equipment["off_hand"] != uuid.Nil {
		return Rejected("hands_busy", "Для атаки нужны две свободные руки.")
	}
	ability, bonus, ok := weaponBonus(&s.Hero, def.ID, weapon.AttackStats, args.PreferredAbility)
	if !ok {
		return Rejected("invalid_attack_ability", "Оружие не поддерживает указанную характеристику.")
	}
	ammoIndex := -1
	if weapon.AmmunitionID != "" {
		for i, item := range s.Hero.Inventory {
			if item.ItemDefID == weapon.AmmunitionID && item.Quantity > 0 {
				ammoIndex = i
				break
			}
		}
		if ammoIndex < 0 {
			return Rejected("no_ammunition", "У героя нет боеприпасов для этого оружия.")
		}
	}
	droppedID := ""
	if thrown {
		droppedID = "dropped-" + id.String()
		if s.Hero.Inventory[weaponIndex].Quantity != 1 || s.World.Objects[droppedID].Item != nil {
			return Rejected("invalid_throw", "Метание требует отдельного экипированного экземпляра оружия.")
		}
	}
	var weaponModifiers []Modifier
	if ability != "" {
		weaponModifiers = []Modifier{{SourceID: ability, Value: bonus}}
	}
	result := r.resolveAttack(target, ability, weaponModifiers, weaponModifiers, dice, weapon.DamageType, disadvantage)
	if ammoIndex >= 0 {
		result.Changes = append(result.Changes, s.takeOne(ammoIndex))
	}
	if thrown {
		weapon := s.Hero.Inventory[weaponIndex]
		if s.World.Objects == nil {
			s.World.Objects = make(map[string]SceneObject)
		}
		s.World.Objects[droppedID] = SceneObject{Item: &weapon}
		if s.World.DistanceFeet == nil {
			s.World.DistanceFeet = make(map[string]int)
		}
		s.World.DistanceFeet[s.HeroID+":"+droppedID] = feet
		result.Changes = append(result.Changes, s.takeOne(weaponIndex),
			Change{Kind: "dropped_item", TargetID: droppedID, ItemID: id.String()})
	}
	return result
}

func weaponBonus(hero *Hero, itemID string, allowed []string, preferred string) (string, int, bool) {
	if preferred != "" && (len(allowed) < 2 || !slices.Contains(allowed, preferred)) {
		return "", 0, false
	}
	if hero.SubclassID != nil && *hero.SubclassID == items.SubclassSlayer && itemID == "quarterstaff" {
		return "", 0, true
	}
	selected, best := "", 0
	for _, ability := range allowed {
		if preferred != "" && ability != preferred {
			continue
		}
		score, ok := abilityScore(hero.Attributes, ability)
		if !ok || score < 1 {
			continue
		}
		modifier := hero.Attributes.Modifier(score)
		if selected == "" || modifier > best {
			selected, best = ability, modifier
		}
	}
	return selected, best, selected != ""
}

func (r Resolver) unarmedAttack(target vitals, attributes items.Attributes) Result {
	bonus := attributes.Modifier(attributes.Strength)
	return r.resolveAttack(target, "strength", []Modifier{{SourceID: "strength", Value: bonus}},
		[]Modifier{{SourceID: "unarmed", Value: max(0, 1+bonus)}}, items.Dice{}, "bludgeoning", false)
}

func (r Resolver) resolveAttack(target vitals, ability string, attackModifiers, damageModifiers []Modifier, dice items.Dice, damageType string, disadvantage bool) Result {
	attack := r.d20("attack", target.id, ability, target.ac, attackModifiers, disadvantage)
	hit := attack.Natural == 20 || (attack.Natural != 1 && *attack.Success)
	attack.Success = &hit
	result := Result{Status: StatusResolved, Outcome: "miss", Rolls: []Roll{attack}}
	if !hit {
		return result
	}
	result.Outcome = "hit"
	if attack.Natural == 20 {
		result.Outcome = "critical_hit"
		dice.Count *= 2
	}
	damage := r.dice("damage", target.id, dice, damageModifiers)
	damage.DamageType = damageType
	result.Rolls = append(result.Rolls, damage)
	result.Changes = append(result.Changes, target.damage(damage.Total))
	return result
}

func (r Resolver) magicAttack(s *State, args AttackArgs, target vitals, distance int) Result {
	if args.Hands != 0 || args.PreferredAbility != "" {
		return Rejected("invalid_spell_arguments", "Для магической атаки хват и выбор характеристики не указываются.")
	}
	spell, slot, ok := r.spell(s, args.SourceID)
	count := max(1, spell.Targets)
	if !ok || spell.Kind != "attack" || count != 1 || !validDice(spell.Dice) || spell.RangeFeet < distance || s.Hero.Willpower < 1 {
		return Rejected("spell_unavailable", "Магическая атака недоступна герою, цели или текущей дистанции.")
	}
	bonus := s.Hero.Attributes.Modifier(s.Hero.Willpower)
	attackModifiers := []Modifier{{SourceID: "willpower", Value: bonus}}
	if spell.mysticSpell {
		attackModifiers = append(attackModifiers, Modifier{SourceID: "proficiency", Value: mysticProficiencyBonus})
	}
	var damageModifiers []Modifier
	if spell.Bonus != 0 {
		damageModifiers = []Modifier{{SourceID: "spell", Value: spell.Bonus}}
	}
	result := r.resolveAttack(target, "willpower", attackModifiers, damageModifiers, spell.Dice, spell.DamageType, false)
	s.spendSlot(slot, &result)
	return result
}

type CastSpellArgs struct {
	SpellID   string   `json:"spell_id"`
	TargetIDs []string `json:"target_ids"`
}

func (r Resolver) CastSpell(s *State, args CastSpellArgs) Result {
	if denied := s.canAct(); denied != nil {
		return *denied
	}
	spell, slot, ok := r.spell(s, args.SpellID)
	if !ok || spell.RangeFeet < 0 || !validSpellEffect(spell) {
		return Rejected("spell_unavailable", "Заклинание недоступно или требует вызов инструмента атаки.")
	}
	if len(args.TargetIDs) != max(1, spell.Targets) || len(args.TargetIDs) > 8 {
		return Rejected("wrong_target_count", "Число целей не соответствует заклинанию.")
	}
	targets := make([]vitals, 0, len(args.TargetIDs))
	for _, id := range args.TargetIDs {
		target, ok := s.vitals(id)
		distance, known := s.distance(id)
		if !ValidID(id) || !ok || !known || *target.status == "dead" || distance > spell.RangeFeet {
			return Rejected("invalid_spell_target", "Выбранная цель недоступна для заклинания.")
		}
		for _, existing := range targets {
			if existing.id == id {
				return Rejected("duplicate_target", "Каждую цель указывай один раз.")
			}
		}
		if spell.Kind == "save" {
			score, ok := abilityScore(target.attributes, spell.SaveAbility)
			if !ok || score < 1 || *target.hp <= 0 {
				return Rejected("invalid_save_target", "У выбранной цели нет данных для спасброска.")
			}
		}
		targets = append(targets, target)
	}
	result := Result{Status: StatusResolved, Outcome: "cast"}
	for _, target := range targets {
		r.applySpellEffect(spell, target, &result)
	}
	s.spendSlot(slot, &result)
	return result
}

func (r Resolver) spell(s *State, id string) (SpellRule, int, bool) {
	spell, ok := r.Rules.Spells[id]
	if !ok && s.Hero.ClassID == items.ClassMystic && s.Hero.Level <= items.MaxCharacterLevel {
		spell, ok = mysticSpells[id]
		if ok {
			spell.mysticSpell = true
			will := s.Hero.Attributes.Modifier(s.Hero.Willpower)
			switch spell.Kind {
			case "heal":
				spell.Bonus = will
			case "save":
				spell.SaveDC = 8 + mysticProficiencyBonus + will
			}
		}
	}
	if !ok || !ValidID(id) || !slices.Contains(s.Hero.KnownSpells, id) || spell.Level < 0 || spell.Level > 9 {
		return SpellRule{}, 0, false
	}
	if spell.Level == 0 {
		return spell, 0, true
	}
	for level := spell.Level; level <= 9; level++ {
		if s.Hero.SpellSlots[level] > 0 {
			return spell, level, true
		}
	}
	return SpellRule{}, 0, false
}

func validDice(dice items.Dice) bool {
	return dice.Count >= 1 && dice.Count <= 50 && dice.Sides >= 2 && dice.Sides <= 100
}

func validSpellEffect(spell SpellRule) bool {
	switch spell.Kind {
	case "heal":
		return validDice(spell.Dice)
	case "save":
		return validDice(spell.Dice) && spell.SaveDC > 0
	case "effect":
		return spell.Effect != nil && ValidID(spell.Effect.ID) && spell.Effect.Rounds > 0
	default:
		return false
	}
}

func (r Resolver) applySpellEffect(spell SpellRule, target vitals, result *Result) {
	bonuses := []Modifier{{SourceID: "spell", Value: spell.Bonus}}
	switch spell.Kind {
	case "heal":
		roll := r.dice("healing", target.id, spell.Dice, bonuses)
		result.Rolls = append(result.Rolls, roll)
		result.Changes = append(result.Changes, target.heal(roll.Total))
	case "save":
		score, _ := abilityScore(target.attributes, spell.SaveAbility)
		save := r.d20("saving_throw", target.id, spell.SaveAbility, spell.SaveDC,
			[]Modifier{{SourceID: spell.SaveAbility, Value: target.attributes.Modifier(score)}}, false)
		result.Rolls = append(result.Rolls, save)
		if *save.Success && !spell.HalfOnSave {
			return
		}
		damage := r.dice("damage", target.id, spell.Dice, bonuses)
		damage.DamageType = spell.DamageType
		result.Rolls = append(result.Rolls, damage)
		amount := damage.Total
		if *save.Success {
			amount /= 2
		}
		result.Changes = append(result.Changes, target.damage(amount))
	case "effect":
		effect, _ := json.Marshal(spell.Effect)
		*target.effects = append(*target.effects, effect)
		result.Changes = append(result.Changes, Change{Kind: "effect", TargetID: target.id, EffectID: spell.Effect.ID})
	}
}

func (s *State) spendSlot(level int, result *Result) {
	if level > 0 {
		s.Hero.SpellSlots[level]--
		result.Changes = append(result.Changes, Change{Kind: "spell_slot", TargetID: s.HeroID, Level: level, Amount: -1})
	}
}
