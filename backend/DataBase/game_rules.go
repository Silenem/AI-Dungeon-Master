package domain

import (
	"errors"
	"math/rand/v2"
)

// --- ТИПЫ ДОСПЕХОВ И РЕЖИМЫ 0 HP ---

type ArmorType string

const (
	ArmorNone   ArmorType = "none"
	ArmorLight  ArmorType = "light"
	ArmorMedium ArmorType = "medium"
	ArmorHeavy  ArmorType = "heavy"
)

type ZeroHPMode string

const (
	ZeroHPUnconscious ZeroHPMode = "unconscious" // Потеря сознания (нарративное поражение)
	ZeroHPDeathSaves  ZeroHPMode = "death_saves" // Спасброски от смерти
	ZeroHPDead        ZeroHPMode = "dead"        // Мгновенная смерть
	ZeroHPHardcore    ZeroHPMode = "hardcore"
	ZeroHPInjury      ZeroHPMode = "severe_injury"
)

// --- ПРАВИЛА КЛАССОВ И ПОДКЛАССОВ (Дерево классов v0) ---

type ClassRule struct {
	ID            string
	HitDie        int // d10, d8, d6
	BaseAC        int // Стартовый КД с базовым снаряжением
	PrimaryStat   string
	IsSpellcaster bool
}

type SubclassRule struct {
	ID            string
	ParentClassID string
	AllowedArmor  []ArmorType
	CanUseShield  bool
}

var ClassRules = map[string]ClassRule{
	ClassFighter: {
		ID:            ClassFighter,
		HitDie:        10, // 10 + мод. Телосложения (+1) = 11 хитов на 1 ур.
		BaseAC:        14,
		PrimaryStat:   "strength",
		IsSpellcaster: false,
	},
	ClassRanger: {
		ID:            ClassRanger,
		HitDie:        8, // 8 + мод. Телосложения (+1) = 9 хитов на 1 ур.
		BaseAC:        13,
		PrimaryStat:   "dexterity",
		IsSpellcaster: false,
	},
	ClassMystic: {
		ID:            ClassMystic,
		HitDie:        6, // 6 + мод. Телосложения (+1) = 7 хитов на 1 ур.
		BaseAC:        10,
		PrimaryStat:   "willpower",
		IsSpellcaster: true,
	},
}

var SubclassRules = map[string]SubclassRule{
	SubclassGuardian: {
		ID:            SubclassGuardian,
		ParentClassID: ClassFighter,
		AllowedArmor:  []ArmorType{ArmorNone, ArmorLight, ArmorMedium, ArmorHeavy},
		CanUseShield:  true,
	},
	SubclassSlayer: {
		ID:            SubclassSlayer,
		ParentClassID: ClassFighter,
		AllowedArmor:  []ArmorType{ArmorNone, ArmorLight, ArmorMedium},
		CanUseShield:  false,
	},
	SubclassRogue: {
		ID:            SubclassRogue,
		ParentClassID: ClassRanger,
		AllowedArmor:  []ArmorType{ArmorNone, ArmorLight},
		CanUseShield:  false,
	},
	SubclassHunter: {
		ID:            SubclassHunter,
		ParentClassID: ClassRanger,
		AllowedArmor:  []ArmorType{ArmorNone, ArmorLight, ArmorMedium},
		CanUseShield:  true,
	},
	SubclassWizard: {
		ID:            SubclassWizard,
		ParentClassID: ClassMystic,
		AllowedArmor:  []ArmorType{ArmorNone},
		CanUseShield:  false,
	},
	SubclassSorcerer: {
		ID:            SubclassSorcerer,
		ParentClassID: ClassMystic,
		AllowedArmor:  []ArmorType{ArmorNone},
		CanUseShield:  false,
	},
}

// --- ПРЕДМЕТЫ ---

// ItemDef описывает свойства предмета. Его экземпляр в инвентаре ссылается на ID.
type ItemDef struct {
	ID         string
	Name       string
	Weapon     *WeaponSpec
	Equipment  *EquipmentSpec
	Tool       *ToolSpec
	Consumable *ConsumableSpec
}

type Dice struct {
	Count int
	Sides int
}

type WeaponRange struct {
	NormalFeet int
	LongFeet   int
}

type WeaponSpec struct {
	Damage          Dice
	DamageType      string
	Hands           int
	TwoHandedDamage *Dice
	Melee           bool
	Range           *WeaponRange
	AttackStats     []string
	AmmunitionID    string
}

type ArmorSpec struct {
	Category            ArmorType
	BaseAC              int
	StealthDisadvantage bool
}

type EquipmentSpec struct {
	Slot    string
	Armor   *ArmorSpec
	ACBonus int
}

type ToolSpec struct {
	Actions []string
}

type ConsumeTrigger string

const (
	ConsumeOnUse  ConsumeTrigger = "on_use"
	ConsumeOnShot ConsumeTrigger = "on_shot"
)

type HealingSpec struct {
	Dice  Dice
	Bonus int
}

type ConsumableSpec struct {
	Trigger ConsumeTrigger
	Healing *HealingSpec
}

// Дальности в футах взяты из SRD 5.1. Их перевод в игровые зоны пока не задан.
var itemDefs = map[string]ItemDef{
	"bell_clapper": {Name: "Язык колокола"},
	"scale_mail": {
		Name: "Чешуйчатый доспех",
		Equipment: &EquipmentSpec{Slot: "body", Armor: &ArmorSpec{
			Category: ArmorMedium, BaseAC: 14, StealthDisadvantage: true,
		}},
	},
	"chain_shirt": {
		Name: "Кольчужная рубаха",
		Equipment: &EquipmentSpec{Slot: "body", Armor: &ArmorSpec{
			Category: ArmorMedium, BaseAC: 13,
		}},
	},
	"club": {
		Name:      "Дубинка",
		Equipment: &EquipmentSpec{Slot: "main_hand"},
		Weapon: &WeaponSpec{
			Damage: Dice{Count: 1, Sides: 4}, DamageType: "bludgeoning", Hands: 1, Melee: true,
			AttackStats: []string{"strength"},
		},
	},
	"spear": {
		Name:      "Копьё",
		Equipment: &EquipmentSpec{Slot: "main_hand"},
		Weapon: &WeaponSpec{
			Damage: Dice{Count: 1, Sides: 6}, DamageType: "piercing", Hands: 1, Melee: true,
			TwoHandedDamage: &Dice{Count: 1, Sides: 8},
			Range:           &WeaponRange{NormalFeet: 20, LongFeet: 60},
			AttackStats:     []string{"strength"},
		},
	},
	"leather_armor": {
		Name: "Кожаный доспех",
		Equipment: &EquipmentSpec{Slot: "body", Armor: &ArmorSpec{
			Category: ArmorLight, BaseAC: 11,
		}},
	},
	"longbow": {
		Name:      "Длинный лук",
		Equipment: &EquipmentSpec{Slot: "main_hand"},
		Weapon: &WeaponSpec{
			Damage: Dice{Count: 1, Sides: 8}, DamageType: "piercing", Hands: 2,
			Range:        &WeaponRange{NormalFeet: 150, LongFeet: 600},
			AttackStats:  []string{"dexterity"},
			AmmunitionID: "arrow",
		},
	},
	"arrow": {
		Name:       "Стрелы",
		Consumable: &ConsumableSpec{Trigger: ConsumeOnShot},
	},
	"quiver": {Name: "Колчан"},
	"shortsword": {
		Name:      "Короткий меч",
		Equipment: &EquipmentSpec{Slot: "main_hand"},
		Weapon: &WeaponSpec{
			Damage: Dice{Count: 1, Sides: 6}, DamageType: "piercing", Hands: 1, Melee: true,
			AttackStats: []string{"strength", "dexterity"},
		},
	},
	"common_clothes": {
		Name: "Обычная одежда",
		Equipment: &EquipmentSpec{Slot: "body", Armor: &ArmorSpec{
			Category: ArmorNone, BaseAC: 10,
		}},
	},
	"quarterstaff": {
		Name:      "Боевой посох",
		Equipment: &EquipmentSpec{Slot: "main_hand"},
		Weapon: &WeaponSpec{
			Damage: Dice{Count: 1, Sides: 6}, DamageType: "bludgeoning", Hands: 1, Melee: true,
			TwoHandedDamage: &Dice{Count: 1, Sides: 8},
			AttackStats:     []string{"strength"},
		},
	},
	"shield": {
		Name:      "Щит",
		Equipment: &EquipmentSpec{Slot: "off_hand", ACBonus: 2},
	},
	"thieves_tools": {
		Name: "Воровские инструменты",
		Tool: &ToolSpec{Actions: []string{"pick_lock", "disarm_trap"}},
	},
	"healing_potion": {
		Name: "Зелье лечения",
		Consumable: &ConsumableSpec{
			Trigger: ConsumeOnUse,
			Healing: &HealingSpec{Dice: Dice{Count: 2, Sides: 4}, Bonus: 2},
		},
	},
}

// LookupItem возвращает определение предмета. Свойства справочника используются как данные только для чтения.
func LookupItem(id string) (ItemDef, bool) {
	def, ok := itemDefs[id]
	if ok {
		def.ID = id
	}
	return def, ok
}

// --- РАСЧЁТ БОЕВЫХ ПАРАМЕТРОВ ПЕРСОНАЖА ---

// MaxHP рассчитывает максимум хитов: 1-й уровень = кость хитов + мод. Телосложения,
// каждый следующий уровень = (кость/2 + 1) + мод. Телосложения (минимум +1 за уровень).
func (c *Character) MaxHP() int {
	rule, ok := ClassRules[c.ClassID]
	if !ok {
		return 1
	}

	conMod := c.Stats.Modifier(c.Stats.Constitution)
	hp := max(1, rule.HitDie+conMod)

	if c.Level > 1 {
		perLevel := max(1, (rule.HitDie/2+1)+conMod)
		hp += int(c.Level-1) * perLevel
	}
	return hp
}

// BaseAC возвращает базовый класс доспеха (с учётом щита, если экипирован и разрешён).
func (c *Character) BaseAC(withShield bool) int {
	rule, ok := ClassRules[c.ClassID]
	if !ok {
		return 10
	}

	ac := rule.BaseAC
	if withShield && c.CanUseShield() {
		ac += 2
	}
	return ac
}

// InitiativeBonus возвращает бонус к инициативе (модификатор Ловкости).
func (c *Character) InitiativeBonus() int {
	return c.Stats.Modifier(c.Stats.Dexterity)
}

// PrimaryStatMod возвращает модификатор основной характеристики класса.
func (c *Character) PrimaryStatMod() int {
	switch c.ClassID {
	case ClassFighter:
		return c.Stats.Modifier(c.Stats.Strength)
	case ClassRanger:
		return c.Stats.Modifier(c.Stats.Dexterity)
	case ClassMystic:
		return c.Stats.Modifier(c.Stats.Willpower)
	default:
		return 0
	}
}

// CanUseShield проверяет, может ли персонаж использовать щит согласно подклассу.
func (c *Character) CanUseShield() bool {
	if c.SubclassID == nil {
		return c.ClassID == ClassFighter
	}
	sub, ok := SubclassRules[*c.SubclassID]
	return ok && sub.CanUseShield
}

// CanWearArmor проверяет допуск персонажа к указанному типу брони.
func (c *Character) CanWearArmor(armor ArmorType) bool {
	if armor == ArmorNone {
		return true
	}
	if c.SubclassID == nil {
		switch c.ClassID {
		case ClassFighter:
			return armor == ArmorLight || armor == ArmorMedium
		case ClassRanger:
			return armor == ArmorLight
		default:
			return false
		}
	}

	sub, ok := SubclassRules[*c.SubclassID]
	if !ok {
		return false
	}
	for _, allowed := range sub.AllowedArmor {
		if allowed == armor {
			return true
		}
	}
	return false
}

// MaxSpellSlots возвращает количество ячеек заклинаний 1-го круга (для Мистика).
func (c *Character) MaxSpellSlots() int {
	rule, ok := ClassRules[c.ClassID]
	if !ok || !rule.IsSpellcaster || c.Level < 1 {
		return 0
	}
	// Ячейки первого круга по таблице 2014. В v0 доступны 1-й и 2-й уровни.
	switch c.Level {
	case 1:
		return 2
	case 2:
		return 3
	default:
		return 4
	}
}

// --- БРОСКИ КУБИКОВ, ПРОВЕРКИ И УРОН ---

type CheckResult struct {
	Roll        int  `json:"roll"`
	Modifier    int  `json:"modifier"`
	Total       int  `json:"total"`
	DC          int  `json:"dc"`
	Success     bool `json:"success"`
	CritSuccess bool `json:"crit_success"`
	CritFail    bool `json:"crit_fail"`
}

// RollDice бросает count кубиков с sides гранями и возвращает сумму.
func RollDice(count, sides int) (int, error) {
	if count <= 0 || sides <= 1 {
		return 0, errors.New("invalid dice parameters")
	}
	total := 0
	for range count {
		total += rand.IntN(sides) + 1
	}
	return total, nil
}

// MakeCheck выполняет проверку d20 + модификатор характеристики против сложности DC.
func (a Attributes) MakeCheck(stat int16, dc int) CheckResult {
	roll := rand.IntN(20) + 1
	mod := a.Modifier(stat)
	total := roll + mod

	return CheckResult{
		Roll:     roll,
		Modifier: mod,
		Total:    total,
		DC:       dc,
		Success:  total >= dc,
	}
}

// ApplyDamage применяет урон и возвращает новое значение HP и статус при падении до 0.
func ApplyDamage(currentHP, damage int, mode ZeroHPMode) (newHP int, status string) {
	if damage < 0 {
		damage = 0
	}
	newHP = currentHP - damage
	if newHP > 0 {
		return newHP, "alive"
	}

	newHP = 0
	switch mode {
	case ZeroHPDeathSaves:
		return newHP, "dying"
	case ZeroHPDead, ZeroHPHardcore:
		return newHP, "dead"
	case ZeroHPInjury:
		return newHP, "unconscious"
	default:
		return newHP, "unconscious"
	}
}
