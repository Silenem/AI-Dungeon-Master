package adventure

import (
	"strings"

	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/game"
)

func (s *Story) arrive(progress *domain.AdventureProgress, state *game.State, destination string) string {
	progress.Location = destination
	text, variant := s.Locations[destination].description(state.World.Facts)
	if progress.Visits == nil {
		return text
	}
	previous, visited := progress.Visits[destination]
	progress.Visits[destination] = variant
	if visited && previous == variant {
		for _, line := range s.Revisits[destination] {
			if line.When.Match(state.World.Facts) {
				return line.Text
			}
		}
	}
	return text
}

func (s *Story) followMill(state *game.State, progress *domain.AdventureProgress, resolver game.Resolver, input string) (game.Result, string) {
	result := game.Result{Status: game.StatusResolved, Outcome: "applied"}
	switch progress.Location {
	case "tavern":
		return result, s.arrive(progress, state, "square") + " К мельнице иди через колодец и дальше вдоль канала."
	case "square":
		return result, s.arrive(progress, state, "well") + " Дальше к мельнице ведут следы вдоль канала."
	case "well":
		var details []string
		if !state.World.Facts["rope_clue"] {
			_, detail := s.apply(state, progress, resolver, "inspect_well", input)
			details = append(details, detail)
		}
		if !state.World.Facts["mill_trail"] {
			_, detail := s.apply(state, progress, resolver, "trace_sluice", input)
			details = append(details, detail)
		}
		details = append(details, s.arrive(progress, state, "mill"))
		return result, strings.Join(details, "\n\n")
	default:
		return rejected("route_unavailable", "К мельнице можно спуститься по каналу от колодца.")
	}
}
