package adventure

import (
	"strings"

	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/game"
)

const (
	tavernOrder  = "tavern_order"
	tavernDrink  = "tavern_drink"
	tavernStatus = "tavern_drink_status"
)

type tavernRules struct {
	Ordered       string        `json:"ordered"`
	AlreadyServed string        `json:"already_served"`
	Refused       string        `json:"refused"`
	BarrelClaim   string        `json:"barrel_claim"`
	Sober         string        `json:"sober"`
	Levels        []tavernLevel `json:"levels"`
}

type tavernLevel struct {
	State string `json:"state"`
	Turn  string `json:"turn"`
}

func beerIntent(input string, question bool) string {
	text := strings.ReplaceAll(input, "ё", "е")
	if containsAny(text, "выхожу", "ухожу", "зель", "не пью", "не пить", "не заказыва") {
		return ""
	}
	if containsAny(text, "бочк") && containsAny(text, "выпил", "выпью", "выпива", "пью", "осуш", "выпито", "налей", "заказыва") {
		return tavernStatus
	}
	if question {
		if containsAny(text, "пьян", "в хлам", "в стельку", "опьян", "развезло") &&
			containsAny(text, " я ", "меня", "насколько", "до сих пор") {
			return tavernStatus
		}
		if !containsAny(text, "можно мне", "можно еще", "налей") {
			return ""
		}
	}
	if !containsAny(text, "пиво", "пива", "кружк", "кружечк", "набух", "напива", "напить", "продолжаю пить", "пью еще") {
		return ""
	}
	if containsAny(text, "пью", "пить", "выпива", "выпить", "допива", "осуша", "набух", "напива", "напить") {
		return tavernDrink
	}
	if containsAny(text, "заказыва", "прос", "требу", "налей", "еще круж", "мне круж", "можно мне") {
		return tavernOrder
	}
	return ""
}

func (rules *tavernRules) state(drinks int) string {
	if drinks < 1 {
		return rules.Sober
	}
	return rules.Levels[min(drinks, len(rules.Levels))-1].State
}

func (rules *tavernRules) apply(state *game.State, progress *domain.AdventureProgress, action, input string) (game.Result, string) {
	// The old flags record service but do not establish how much was drunk.
	visit := domain.TavernProgress{MugServed: state.World.Facts["tavern_drink"]}
	if progress.Tavern != nil {
		visit = *progress.Tavern
	}
	result := game.Result{Status: game.StatusResolved, Outcome: "applied"}
	if action == tavernStatus {
		message := rules.state(visit.Drinks)
		if strings.Contains(normalized(input), "бочк") {
			message = rules.BarrelClaim + " " + message
		}
		return result, message
	}
	if npcDefeated(state, "innkeeper") {
		return rejected("tavern_closed", "За стойкой сейчас некому налить пива.")
	}
	if state.World.Facts["tavern_brawl"] {
		return rejected("tavern_refusal", "После потасовки хозяин убирает кружку и отказывается наливать.")
	}
	if visit.Drinks >= len(rules.Levels) {
		return rejected("tavern_cutoff", rules.Refused)
	}
	if action == tavernOrder {
		if visit.MugServed {
			return result, rules.AlreadyServed
		}
		visit.MugServed = true
		progress.Tavern = &visit
		return result, rules.Ordered
	}

	servings := 1
	text := strings.ReplaceAll(normalized(input), "ё", "е")
	if containsAny(text, "кружка за кружкой", "кружку за кружкой", "одну за другой") {
		servings = 2
	}
	var turns []string
	if !visit.MugServed {
		turns = append(turns, rules.Ordered)
	}
	for range min(servings, len(rules.Levels)-visit.Drinks) {
		visit.Drinks++
		turns = append(turns, rules.Levels[visit.Drinks-1].Turn)
	}
	visit.MugServed = false
	progress.Tavern = &visit
	return result, strings.Join(turns, " ")
}
