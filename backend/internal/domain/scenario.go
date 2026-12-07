package domain

import "encoding/json"

// GlobalEvent — глобальное событие сценария.
type GlobalEvent struct {
	ID         string          `json:"id"`
	Conditions FactConditions  `json:"conditions"`
	Effects    ScenarioEffects `json:"effects"`
}

type FactConditions struct {
	All  []string `json:"all"`
	Any  []string `json:"any"`
	None []string `json:"none"`
}

func (c FactConditions) Match(facts map[string]bool) bool {
	for _, key := range c.All {
		if !facts[key] {
			return false
		}
	}
	for _, key := range c.None {
		if facts[key] {
			return false
		}
	}
	for _, key := range c.Any {
		if facts[key] {
			return true
		}
	}
	return len(c.Any) == 0
}

type ScenarioEffects struct {
	Set    []string `json:"set"`
	Ending string   `json:"ending"`
}

type VersionedEntity struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
}

// Scenario — описание сценария приключения.
type Scenario struct {
	VersionedEntity
	Title       string          `json:"title"`
	Opening     string          `json:"opening"`
	Description string          `json:"description"`
	Definition  json.RawMessage `json:"definition,omitempty"`
}
