package adventure

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	data "github.com/Silenem/AI-Dungeon-Master/backend/DataBase"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/game"
)

type Story struct {
	Metadata     domain.Scenario         `json:"-"`
	Start        string                  `json:"start"`
	InitialFacts map[string]bool         `json:"initial_facts"`
	Locations    map[string]location     `json:"locations"`
	Objects      map[string]sceneObject  `json:"objects"`
	Dialogue     map[string][]sceneLine  `json:"dialogue"`
	Checks       map[string]sceneCheck   `json:"checks"`
	Encounter    encounter               `json:"encounter"`
	Encounters   map[string]encounter    `json:"encounters"`
	SceneNPCs    map[string][]sceneNPC   `json:"scene_npcs"`
	Events       []domain.GlobalEvent    `json:"global_events"`
	Endings      map[string]string       `json:"endings"`
	KnownFacts   map[string]string       `json:"known_facts"`
	Messages     map[string]string       `json:"messages"`
	Context      contextRules            `json:"world_context"`
	Details      map[string][]detailRule `json:"narration_details"`
	Revisits     map[string][]sceneLine  `json:"revisits"`
	NPCAnswers   map[string]npcAnswer    `json:"npc_answers"`
	Tavern       *tavernRules            `json:"tavern_drinking"`
	rules        game.Rules
}

type location struct {
	Title       string        `json:"title"`
	Description string        `json:"description"`
	Variants    []sceneLine   `json:"variants"`
	Options     []sceneOption `json:"options"`
}

func (l location) describe(facts map[string]bool) string {
	text, _ := l.description(facts)
	return text
}

func (l location) description(facts map[string]bool) (string, int) {
	for index, line := range l.Variants {
		if line.When.Match(facts) {
			return line.Text, index + 1
		}
	}
	return l.Description, 0
}

type sceneLine struct {
	When domain.FactConditions `json:"when"`
	Text string                `json:"text"`
	Set  []string              `json:"set"`
}

type sceneOption struct {
	Option
	When   domain.FactConditions `json:"when"`
	Object string                `json:"object"`
	Class  string                `json:"class"`
}

type sceneObject struct {
	Item       string `json:"item"`
	PickupFact string `json:"pickup_fact"`
	PickupText string `json:"pickup_text"`
}

type sceneCheck struct {
	Target      string         `json:"target"`
	Ability     string         `json:"ability"`
	DC          int            `json:"dc"`
	Tool        string         `json:"tool"`
	Spell       string         `json:"spell"`
	SuccessFact string         `json:"success_fact"`
	Cost        *game.CostRule `json:"cost"`
}

type encounter struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Actor       game.Actor `json:"actor"`
	Reach       int        `json:"reach"`
	Movement    int        `json:"movement"`
	DamageSides int        `json:"damage_sides"`
	DamageBonus int        `json:"damage_bonus"`
	StartText   string     `json:"start_text"`
	VictoryText string     `json:"victory_text"`
	DefeatFact  string     `json:"defeat_fact"`
	distance    int
	sceneFight  bool
	Preparation *struct {
		When       domain.FactConditions `json:"when"`
		Movement   int                   `json:"movement"`
		ArmorClass int                   `json:"armor_class"`
	} `json:"preparation"`
}

func (e encounter) opponent(facts map[string]bool) game.Opponent {
	if e.Preparation != nil && e.Preparation.When.Match(facts) {
		e.Actor.ArmorClass = e.Preparation.ArmorClass
		e.Movement = e.Preparation.Movement
	}
	opponent := game.Opponent{
		ID: e.ID, Name: e.Name, Actor: e.Actor, Reach: e.Reach, Movement: e.Movement,
		Damage: data.Dice{Count: 1, Sides: e.DamageSides}, DamageBonus: e.DamageBonus,
		StartingDistance: e.distance,
	}
	if profile, ok := npcCombatProfiles[e.Actor.CombatProfile]; ok {
		opponent.Movement = profile.Movement
		opponent.WeaponProficiency = profile.WeaponProficiency
		opponent.Unarmed = true
		for _, id := range e.Actor.EquipmentIDs {
			if item, ok := data.LookupItem(id); ok && item.Weapon != nil && item.Weapon.Melee {
				opponent.WeaponID, opponent.Unarmed = id, false
				break
			}
		}
	}
	return opponent
}

func (s *Story) combatEncounter(state *game.State, location string) encounter {
	if state.Combat != nil {
		for _, enemy := range s.Encounters {
			if slices.Contains(state.Combat.InitiativeOrder, enemy.ID) {
				return enemy
			}
		}
		for _, npc := range s.SceneNPCs[location] {
			if slices.Contains(state.Combat.InitiativeOrder, npc.ID) && npc.When.Match(state.World.Facts) {
				return s.encounterForNPC(npc, state)
			}
		}
	}
	return s.Encounter
}

func (e encounter) valid() bool {
	return e.Actor.HP > 0 && e.DamageSides >= 2 && game.ValidID(e.ID)
}

func Load(row *domain.Scenario) (*Story, error) {
	var story Story
	if err := json.Unmarshal(row.Definition, &story); err != nil {
		return nil, fmt.Errorf("decode scenario definition: %w", err)
	}
	if story.Start == "" || story.Locations[story.Start].Title == "" || len(story.Events) == 0 {
		return nil, errors.New("scenario requires an opening location and global events")
	}
	if story.Tavern != nil && len(story.Tavern.Levels) == 0 {
		return nil, errors.New("tavern drinking requires a progression")
	}
	if story.Encounter.ID != "" && !story.Encounter.valid() {
		return nil, errors.New("invalid legacy encounter")
	}
	enemyIDs := make(map[string]bool)
	for action, enemy := range story.Encounters {
		if !enemy.valid() || enemyIDs[enemy.ID] || enemy.DefeatFact == "" || enemy.StartText == "" {
			return nil, fmt.Errorf("invalid encounter for %s", action)
		}
		enemyIDs[enemy.ID] = true
	}
	for location, npcs := range story.SceneNPCs {
		if story.Locations[location].Title == "" {
			return nil, fmt.Errorf("scene NPCs reference unknown location %s", location)
		}
		for _, npc := range npcs {
			if !game.ValidID(npc.ID) || strings.TrimSpace(npc.Name) == "" || npc.Distance < 0 ||
				npc.HP < 0 || npc.ArmorClass < 0 {
				return nil, fmt.Errorf("invalid scene NPC %s in %s", npc.ID, location)
			}
			if err := npc.validateProfile(); err != nil {
				return nil, fmt.Errorf("scene NPC %s in %s: %w", npc.ID, location, err)
			}
		}
	}
	if story.Endings == nil {
		story.Endings = make(map[string]string)
	}
	if story.Endings[sceneDefeatEnding] == "" {
		story.Endings[sceneDefeatEnding] = "Герой погибает в этой схватке. Его приключение заканчивается."
	}
	story.Metadata = *row
	story.Metadata.Definition = nil
	story.rules.Checks = make(map[game.ActionKey]game.CheckRule)
	for id, check := range story.Checks {
		story.rules.Checks[game.ActionKey{ActionID: id, TargetID: check.Target}] = game.CheckRule{
			Ability: check.Ability, DC: check.DC, RequiresTool: check.Tool != "",
			SuccessFact: check.SuccessFact, SuccessWithCost: check.Cost,
		}
	}
	return &story, nil
}

func (s *Story) Known(state *game.State) []string {
	facts := []string{}
	for _, id := range slices.Sorted(maps.Keys(s.KnownFacts)) {
		if state.World.Facts[id] {
			facts = append(facts, s.KnownFacts[id])
		}
	}
	for _, id := range slices.Sorted(maps.Keys(s.Locations)) {
		for _, line := range s.Locations[id].Variants {
			// A matched variant describes a change the hero has brought about.
			if line.When.Match(state.World.Facts) {
				facts = append(facts, line.Text)
				break
			}
		}
	}
	return facts
}

func (s *Story) applyEvents(state *game.State, progress *domain.AdventureProgress, result *game.Result) {
	if state.World.Facts["scene_fight_hero_fallen"] {
		progress.Ending = sceneDefeatEnding
		return
	}
	for _, event := range s.Events {
		facts := state.World.Facts
		key := "event:" + event.ID
		if facts[key] || !event.Conditions.Match(facts) {
			continue
		}
		facts[key] = true
		for _, fact := range event.Effects.Set {
			facts[fact] = true
		}
		result.Changes = append(result.Changes, game.Change{Kind: "global_event", FactID: event.ID})
		if event.Effects.Ending != "" {
			progress.Ending = event.Effects.Ending
			return
		}
	}
}
