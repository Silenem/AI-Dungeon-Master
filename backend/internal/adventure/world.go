package adventure

import (
	"fmt"

	data "github.com/Silenem/AI-Dungeon-Master/backend/DataBase"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/game"
)

// WorldFrame is the player-visible projection of the current snapshot.
type WorldFrame struct {
	Place   string   `json:"place"`
	View    string   `json:"view,omitempty"`
	NPCs    []string `json:"npcs,omitempty"`
	Objects []string `json:"objects,omitempty"`
	Clues   []string `json:"clues,omitempty"`
	Issue   string   `json:"open_issue,omitempty"`
	Hero    string   `json:"hero,omitempty"`
	Combat  string   `json:"combat,omitempty"`
	End     string   `json:"ending,omitempty"`
}

type contextRules struct {
	Places map[string]placeContext `json:"places"`
	Clues  []sceneLine             `json:"clues"`
	Issues []sceneLine             `json:"issues"`
}

type placeContext struct {
	View    string      `json:"view"`
	NPCs    []sceneLine `json:"npcs"`
	Objects []sceneLine `json:"objects"`
}

func currentLines(lines []sceneLine, facts map[string]bool) []string {
	var visible []string
	for _, line := range lines {
		if line.When.Match(facts) {
			visible = append(visible, line.Text)
		}
	}
	return visible
}

func (s *Story) PromptWorld(snapshot domain.Snapshot, state *game.State) WorldFrame {
	if snapshot.Adventure == nil {
		return WorldFrame{}
	}
	progress := snapshot.Adventure
	scene := s.Locations[progress.Location]
	frame := WorldFrame{Place: scene.Title}
	if progress.Ending != "" {
		frame.End = s.Endings[progress.Ending]
		return frame
	}
	facts := state.World.Facts
	place, configured := s.Context.Places[progress.Location]
	if configured {
		frame.View = place.View
		frame.NPCs = currentLines(place.NPCs, facts)
		frame.Objects = currentLines(place.Objects, facts)
		frame.Clues = currentLines(s.Context.Clues, facts)
		frame.Issue = s.objective(facts)
		if progress.Location == "tavern" && facts["tavern_brawl"] {
			frame.NPCs = append(frame.NPCs, "После потасовки трактирщик отказывается наливать герою.")
		}
		if progress.Location == "tavern" && facts["tavern_lingered"] {
			frame.View = joinState(frame.View, "За ставнями усилился дождь.")
		}
		if progress.Location == "well" && facts["well_rope_lowered"] {
			frame.Objects = append(frame.Objects, "Конец верёвки спущен в колодец.")
		}
	} else {
		// Saved v1 adventures retain their authored facts.
		frame.View = scene.describe(facts)
		frame.Clues = s.Known(state)
	}
	if npcs := s.SceneNPCs[progress.Location]; len(npcs) > 0 {
		frame.NPCs = nil
		for _, npc := range npcs {
			if !npc.When.Match(facts) {
				continue
			}
			name := npc.Name
			if npcDefeated(state, npc.ID) {
				name += " больше не может действовать"
			}
			frame.NPCs = append(frame.NPCs, name)
		}
		if progress.Location == "tavern" && facts["tavern_brawl"] && !npcDefeated(state, "innkeeper") {
			frame.NPCs = append(frame.NPCs, "Трактирщик отказывается наливать герою после потасовки.")
		}
	}
	hero := state.Hero
	if hero.ClassID == data.ClassMystic {
		frame.Hero = fmt.Sprintf("ячейки I круга: %d", hero.SpellSlots[1])
	}
	if s.Tavern != nil && progress.Tavern != nil && progress.Tavern.Drinks > 0 {
		frame.Hero = joinState(frame.Hero, s.Tavern.state(progress.Tavern.Drinks))
	}
	if inventoryItem(state, "bell_clapper") != nil {
		frame.Hero = joinState(frame.Hero, "язык колокола у героя")
	}
	if inventoryItem(state, "thieves_tools") != nil {
		frame.Hero = joinState(frame.Hero, "есть воровские инструменты")
	}
	if state.Mode == "combat" && state.Combat != nil {
		opponent := s.combatEncounter(state, progress.Location)
		frame.Hero = joinState(frame.Hero, fmt.Sprintf("хиты: %d/%d", hero.HP, heroMaxHP(hero)))
		key := state.HeroID + ":" + opponent.ID
		zones := map[string]string{"adjacent": "вплотную", "near": "рядом", "far": "далеко"}
		zone := zones[state.Combat.DistanceZones[key]]
		if zone == "" {
			zone = "дистанция неизвестна"
		}
		condition := "невредим"
		if enemy := state.World.Actors[opponent.ID]; enemy != nil && enemy.HP < enemy.MaxHP {
			condition = "ранен"
		}
		frame.Combat = fmt.Sprintf("раунд %d, %s %s, %s", state.Combat.Round, opponent.Name, condition, zone)
		if !state.Combat.ActionAvailable {
			frame.Combat += ", основное действие потрачено"
		}
	}
	return frame
}

func (s *Story) objective(facts map[string]bool) string {
	for _, issue := range s.Context.Issues {
		if issue.When.Match(facts) {
			return issue.Text
		}
	}
	return ""
}

func joinState(first, second string) string {
	if first == "" {
		return second
	}
	return first + ", " + second
}
