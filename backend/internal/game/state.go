// Package game resolves actions against a private copy of an adventure snapshot.
package game

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	rules "github.com/Silenem/AI-Dungeon-Master/backend/DataBase"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
	"github.com/google/uuid"
)

const (
	StatusResolved = "resolved"
	StatusRejected = "rejected"
	StatusClarify  = "needs_clarification"
)

type Result struct {
	Status   string   `json:"status"`
	Outcome  string   `json:"outcome,omitempty"`
	Reason   string   `json:"reason,omitempty"`
	Message  string   `json:"message,omitempty"`
	Rolls    []Roll   `json:"rolls,omitempty"`
	Changes  []Change `json:"changes,omitempty"`
	TurnNo   int64    `json:"turn_no,omitempty"`
	Revision *int64   `json:"revision,omitempty"`
}

type Roll struct {
	Kind       string     `json:"kind"`
	DamageType string     `json:"damage_type,omitempty"`
	TargetID   string     `json:"target_id,omitempty"`
	Ability    string     `json:"ability,omitempty"`
	Sides      int        `json:"sides"`
	Dice       []int      `json:"dice"`
	Natural    int        `json:"natural,omitempty"`
	Bonuses    []Modifier `json:"bonuses,omitempty"`
	Total      int        `json:"total"`
	Threshold  int        `json:"threshold,omitempty"`
	Success    *bool      `json:"success,omitempty"`
}

type Modifier struct {
	SourceID string `json:"source_id"`
	Value    int    `json:"value"`
}

type Change struct {
	Kind     string `json:"kind"`
	TargetID string `json:"target_id,omitempty"`
	ItemID   string `json:"item_instance_id,omitempty"`
	SlotID   string `json:"slot_id,omitempty"`
	FactID   string `json:"fact_id,omitempty"`
	EffectID string `json:"effect_id,omitempty"`
	Level    int    `json:"slot_level,omitempty"`
	Amount   int    `json:"amount,omitempty"`
	Status   string `json:"target_status,omitempty"`
}

func Rejected(reason, message string) Result {
	return Result{Status: StatusRejected, Reason: reason, Message: message}
}

func Clarify(reason, message string) Result {
	return Result{Status: StatusClarify, Reason: reason, Message: message}
}

type Hero struct {
	rules.Attributes
	ClassID     string               `json:"class_id"`
	SubclassID  *string              `json:"subclass_id"`
	Level       int16                `json:"level"`
	HP          int                  `json:"hp"`
	Status      string               `json:"status,omitempty"`
	Inventory   []rules.ItemInstance `json:"inventory"`
	Equipment   map[string]uuid.UUID `json:"equipment"`
	SpellSlots  map[int]int          `json:"spell_slots"`
	KnownSpells []string             `json:"known_spells"`
	Effects     []json.RawMessage    `json:"effects"`
}

func (h Hero) character() rules.Character {
	return rules.Character{ClassID: h.ClassID, SubclassID: h.SubclassID, Level: h.Level, Stats: h.Attributes}
}

type Actor struct {
	rules.Attributes
	HP            int               `json:"hp"`
	MaxHP         int               `json:"max_hp"`
	ArmorClass    int               `json:"armor_class"`
	Status        string            `json:"status,omitempty"`
	Effects       []json.RawMessage `json:"effects"`
	CombatProfile string            `json:"combat_profile,omitempty"`
	EquipmentIDs  []string          `json:"equipment_ids,omitempty"`
}

type SceneObject struct {
	Item *rules.ItemInstance `json:"item"`
}

type World struct {
	GameDay      int                    `json:"game_day"`
	Actors       map[string]*Actor      `json:"actors"`
	Objects      map[string]SceneObject `json:"objects"`
	Facts        map[string]bool        `json:"facts"`
	DistanceFeet map[string]int         `json:"distance_feet"`
}

type State struct {
	HeroID     string
	Hero       Hero
	World      World
	Mode       string
	ZeroHPMode rules.ZeroHPMode
	Combat     *domain.Combat
}

// LoadState copies the game data so rejected or failed actions cannot change the source snapshot.
func LoadState(heroID uuid.UUID, snapshot domain.Snapshot) (*State, error) {
	if heroID == uuid.Nil || len(snapshot.Hero) == 0 || len(snapshot.World) == 0 ||
		bytes.Equal(bytes.TrimSpace(snapshot.Hero), []byte("null")) ||
		bytes.Equal(bytes.TrimSpace(snapshot.World), []byte("null")) {
		return nil, errors.New("snapshot does not contain an active hero and world")
	}
	state := &State{
		HeroID: heroID.String(), Mode: snapshot.Mode, ZeroHPMode: rules.ZeroHPMode(snapshot.ZeroHPMode),
		Hero:  Hero{Equipment: make(map[string]uuid.UUID)},
		World: World{Facts: make(map[string]bool)},
	}
	if state.ZeroHPMode == "" {
		state.ZeroHPMode = rules.ZeroHPHardcore
	}
	if err := json.Unmarshal(snapshot.Hero, &state.Hero); err != nil {
		return nil, fmt.Errorf("read hero: %w", err)
	}
	if err := json.Unmarshal(snapshot.World, &state.World); err != nil {
		return nil, fmt.Errorf("read world: %w", err)
	}
	if _, ok := rules.ClassRules[state.Hero.ClassID]; !ok || state.Hero.Level < 1 {
		return nil, errors.New("snapshot hero does not have a supported class and level")
	}
	state.Hero.initializeMagic()
	if state.Hero.Equipment == nil {
		state.Hero.Equipment = make(map[string]uuid.UUID)
	}
	if state.World.Facts == nil {
		state.World.Facts = make(map[string]bool)
	}
	if snapshot.Combat != nil {
		combat := *snapshot.Combat
		state.Combat = &combat
	}
	return state, nil
}

// SaveInto keeps other snapshot fields, including scenario metadata understood by other modules.
func (s *State) SaveInto(snapshot domain.Snapshot) (domain.Snapshot, error) {
	var err error
	snapshot.Hero, err = overlay(snapshot.Hero, s.Hero)
	if err != nil {
		return domain.Snapshot{}, err
	}
	var previous struct {
		Actors  map[string]json.RawMessage `json:"actors"`
		Objects map[string]json.RawMessage `json:"objects"`
	}
	if err := json.Unmarshal(snapshot.World, &previous); err != nil {
		return domain.Snapshot{}, err
	}
	actors := make(map[string]json.RawMessage, len(s.World.Actors))
	for id, actor := range s.World.Actors {
		actors[id], err = overlay(previous.Actors[id], actor)
		if err != nil {
			return domain.Snapshot{}, err
		}
	}
	objects := make(map[string]json.RawMessage, len(s.World.Objects))
	for id, object := range s.World.Objects {
		objects[id], err = overlay(previous.Objects[id], object)
		if err != nil {
			return domain.Snapshot{}, err
		}
	}
	snapshot.World, err = overlay(snapshot.World, map[string]any{
		"actors": actors, "objects": objects, "facts": s.World.Facts, "distance_feet": s.World.DistanceFeet,
	})
	if err != nil {
		return domain.Snapshot{}, err
	}
	snapshot.Combat = s.Combat
	snapshot.Mode = s.Mode
	return snapshot, nil
}

func overlay(previous json.RawMessage, value any) (json.RawMessage, error) {
	updated, err := json.Marshal(value)
	if err != nil || len(previous) == 0 || bytes.Equal(updated, []byte("null")) {
		return updated, err
	}
	fields := make(map[string]json.RawMessage)
	if err := json.Unmarshal(previous, &fields); err != nil {
		return nil, err
	}
	if fields == nil {
		return updated, nil
	}
	if err := json.Unmarshal(updated, &fields); err != nil {
		return nil, err
	}
	return json.Marshal(fields)
}

func (s *State) canAct() *Result {
	if s.Hero.HP <= 0 {
		result := Rejected("cannot_act", "Герой сейчас не может действовать.")
		return &result
	}
	if s.Mode != "combat" {
		return nil
	}
	if s.Combat == nil || s.Combat.ActiveActorID != s.HeroID {
		result := Rejected("wrong_turn", "Сейчас ход другого участника.")
		return &result
	}
	if !s.Combat.ActionAvailable {
		result := Rejected("action_spent", "Основное действие в этом ходу уже использовано.")
		return &result
	}
	return nil
}

func (s *State) SpendAction() {
	if s.Mode == "combat" && s.Combat != nil {
		s.Combat.ActionAvailable = false
	}
}

func (s *State) item(id uuid.UUID) (int, rules.ItemDef, bool) {
	for i, item := range s.Hero.Inventory {
		if item.InstanceID == id && item.Quantity > 0 {
			def, ok := rules.LookupItem(item.ItemDefID)
			return i, def, ok
		}
	}
	return 0, rules.ItemDef{}, false
}

func (s *State) takeOne(index int) Change {
	item := &s.Hero.Inventory[index]
	id := item.InstanceID
	item.Quantity--
	if item.Quantity == 0 {
		for slot, equipped := range s.Hero.Equipment {
			if equipped == id {
				delete(s.Hero.Equipment, slot)
			}
		}
		s.Hero.Inventory = append(s.Hero.Inventory[:index], s.Hero.Inventory[index+1:]...)
	}
	return Change{Kind: "inventory", TargetID: s.HeroID, ItemID: id.String(), Amount: -1}
}

func (s *State) distance(targetID string) (int, bool) {
	if targetID == s.HeroID {
		return 0, true
	}
	// Distances are supplied by the scene. An adjacent zone is sufficient for the first melee fight.
	keys := []string{s.HeroID + ":" + targetID, targetID + ":" + s.HeroID}
	for _, key := range keys {
		if feet, ok := s.World.DistanceFeet[key]; ok && feet >= 0 {
			return feet, true
		}
	}
	if s.Combat != nil {
		for _, key := range keys {
			if s.Combat.DistanceZones[key] == "adjacent" {
				return 5, true
			}
		}
	}
	return 0, false
}

func abilityScore(attributes rules.Attributes, name string) (int16, bool) {
	switch name {
	case "strength":
		return attributes.Strength, true
	case "dexterity":
		return attributes.Dexterity, true
	case "willpower":
		return attributes.Willpower, true
	case "constitution":
		return attributes.Constitution, true
	default:
		return 0, false
	}
}

func ValidID(id string) bool {
	return id != "" && len(id) <= 128 && strings.TrimSpace(id) == id
}
