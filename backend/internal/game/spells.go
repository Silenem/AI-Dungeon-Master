package game

import (
	"maps"
	"slices"

	items "github.com/Silenem/AI-Dungeon-Master/backend/DataBase"
)

// The v0 spellbook uses single targets so spells can be resolved without a map.
var mysticSpells = map[string]SpellRule{
	"cure_wounds": {
		Kind: "heal", Level: 1, RangeFeet: 5, Dice: items.Dice{Count: 1, Sides: 8},
	},
	"burning_hands": {
		Kind: "save", Level: 1, RangeFeet: 15, Dice: items.Dice{Count: 3, Sides: 6},
		DamageType: "fire", SaveAbility: "dexterity", HalfOnSave: true,
	},
	"ice_shard": {
		Kind: "attack", Level: 1, RangeFeet: 60, Dice: items.Dice{Count: 2, Sides: 6},
		DamageType: "cold",
	},
	"fire_bolt": {
		Kind: "attack", RangeFeet: 120, Dice: items.Dice{Count: 1, Sides: 10},
		DamageType: "fire",
	},
	"ray_of_frost": {
		Kind: "attack", RangeFeet: 60, Dice: items.Dice{Count: 1, Sides: 8},
		DamageType: "cold",
	},
}

// initializeMagic supplies v0 magic to a Mystic snapshot that predates these fields.
// A saved pool, including zero remaining slots, is authoritative.
func (h *Hero) initializeMagic() {
	if h.ClassID != items.ClassMystic || h.Level > items.MaxCharacterLevel || h.KnownSpells != nil {
		return
	}
	h.KnownSpells = slices.Sorted(maps.Keys(mysticSpells))
	if h.SpellSlots == nil {
		character := h.character()
		h.SpellSlots = map[int]int{1: character.MaxSpellSlots()}
	}
}
