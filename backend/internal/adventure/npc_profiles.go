package adventure

import (
	"fmt"

	data "github.com/Silenem/AI-Dungeon-Master/backend/DataBase"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/game"
)

const (
	commonerProfile = "commoner"
	guardProfile    = "guard"
)

type npcCombatProfile struct {
	Attributes        data.Attributes
	MaxHP             int
	Movement          int
	WeaponProficiency int
}

// Fixed SRD 5.1 profiles mapped onto the four attributes in our ruleset.
var npcCombatProfiles = map[string]npcCombatProfile{
	commonerProfile: {
		Attributes: data.Attributes{Strength: 10, Dexterity: 10, Willpower: 10, Constitution: 10},
		MaxHP:      4, Movement: 30, WeaponProficiency: 2,
	},
	guardProfile: {
		Attributes: data.Attributes{Strength: 13, Dexterity: 12, Willpower: 11, Constitution: 12},
		MaxHP:      11, Movement: 30, WeaponProficiency: 2,
	},
}

func (npc sceneNPC) profileID() string {
	if npc.CombatProfile != "" {
		return npc.CombatProfile
	}
	if npc.Role == guardProfile || npc.CombatTraining {
		return guardProfile
	}
	return commonerProfile
}

func (npc sceneNPC) equipmentIDs() []string {
	if npc.Equipment != nil {
		return npc.Equipment
	}
	if npc.Role == guardProfile || npc.CombatProfile == guardProfile {
		return []string{"chain_shirt", "shield", "spear"}
	}
	return nil
}

func (npc sceneNPC) validateProfile() error {
	if _, ok := npcCombatProfiles[npc.profileID()]; !ok {
		return fmt.Errorf("unknown combat profile %q", npc.CombatProfile)
	}
	slots := make(map[string]bool)
	for _, id := range npc.equipmentIDs() {
		item, ok := data.LookupItem(id)
		if !ok || item.Equipment == nil || slots[item.Equipment.Slot] {
			return fmt.Errorf("invalid or conflicting equipped item %q", id)
		}
		slots[item.Equipment.Slot] = true
	}
	return nil
}

func (npc sceneNPC) newCombatActor() game.Actor {
	profileID := npc.profileID()
	profile := npcCombatProfiles[profileID]
	equipment := npc.equipmentIDs()
	var armor *data.ArmorSpec
	shield := 0
	for _, id := range equipment {
		item, ok := data.LookupItem(id)
		if !ok || item.Equipment == nil {
			continue
		}
		if item.Equipment.Armor != nil {
			armor = item.Equipment.Armor
		}
		if item.Equipment.Slot == "off_hand" {
			shield = item.Equipment.ACBonus
		}
	}
	hp, ac := npc.HP, npc.ArmorClass
	if hp == 0 {
		hp = profile.MaxHP
	}
	if ac == 0 {
		ac = game.EquippedArmorClass(profile.Attributes.Modifier(profile.Attributes.Dexterity), armor, shield)
	}
	return game.Actor{
		Attributes: profile.Attributes, HP: hp, MaxHP: hp, ArmorClass: ac,
		CombatProfile: profileID, EquipmentIDs: equipment,
	}
}
