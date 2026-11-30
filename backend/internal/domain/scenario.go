package domain

import "errors"

// GlobalEvent — глобальное событие сценария.
type GlobalEvent struct {
	ID         string      `json:"id"`
	Title      string      `json:"title"`
	Conditions interface{} `json:"conditions"`
	Effects    interface{} `json:"effects"`
}

// CheckConditions — проверка условий (заглушка под бизнес-логику).
func (e *GlobalEvent) CheckConditions(session *ActiveSession) (bool, error) {
	if e.Conditions == nil {
		return false, errors.New("no conditions defined")
	}
	return false, errors.New("global event rules are not connected")
}

type VersionedEntity struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
}

// Scenario — описание сценария приключения.
type Scenario struct {
	VersionedEntity
	Title        string          `json:"title"`
	Opening      string          `json:"opening"`
	InitialFacts map[string]bool `json:"initial_facts"`
	GlobalEvents []GlobalEvent   `json:"global_events"`
}
