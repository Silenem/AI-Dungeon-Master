package domain

import "encoding/json"

// Combat — состояние боя.
type Combat struct {
	Round                int               `json:"round"`
	InitiativeOrder      []string          `json:"initiative_order"`
	ActiveActorID        string            `json:"active_actor_id"`
	DistanceZones        map[string]string `json:"distance_zones"`
	MovementLeft         int               `json:"movement_left"`
	ActionAvailable      bool              `json:"action_available"`
	BonusActionAvailable bool              `json:"bonus_action_available"`
}

func (c *Combat) UnmarshalJSON(data []byte) error {
	type wireCombat Combat
	value := struct {
		*wireCombat
		LegacyTurn string `json:"current_turn_id"`
	}{wireCombat: (*wireCombat)(c)}
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	if c.ActiveActorID == "" {
		c.ActiveActorID = value.LegacyTurn
	}
	if c.InitiativeOrder == nil {
		c.InitiativeOrder = []string{}
	}
	if c.DistanceZones == nil {
		c.DistanceZones = map[string]string{}
	}
	return nil
}

// Snapshot — состояние героя и мира.
type Snapshot struct {
	SchemaVersion int                `json:"schema_version"`
	Hero          json.RawMessage    `json:"hero"`
	World         json.RawMessage    `json:"world"`
	Mode          string             `json:"mode"`
	ZeroHPMode    string             `json:"zero_hp_mode"`
	Combat        *Combat            `json:"combat"` // nil, если не в бою (nullable)
	LastTurn      *Turn              `json:"last_turn"`
	Adventure     *AdventureProgress `json:"adventure,omitempty"`
	RecentTurns   []*Turn            `json:"recent_turns,omitempty"`
}

type AdventureProgress struct {
	Location string          `json:"location"`
	Ending   string          `json:"ending,omitempty"`
	Visits   map[string]int  `json:"visits,omitempty"`
	Tavern   *TavernProgress `json:"tavern,omitempty"`
}

type TavernProgress struct {
	Drinks    int  `json:"drinks"`
	MugServed bool `json:"mug_served,omitempty"`
}

func (s *Snapshot) UnmarshalJSON(data []byte) error {
	type wireSnapshot Snapshot
	var value wireSnapshot
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = Snapshot(value)
	s.normalizeModes()
	return nil
}

func (s Snapshot) MarshalJSON() ([]byte, error) {
	type wireSnapshot Snapshot
	s.normalizeModes()
	return json.Marshal(wireSnapshot(s))
}

func (s *Snapshot) normalizeModes() {
	if s.Mode == "" || s.Mode == "normal" {
		s.Mode = "story"
	}
	switch s.ZeroHPMode {
	case "", "dead":
		s.ZeroHPMode = "hardcore"
	case "unconscious", "death_saves":
		s.ZeroHPMode = "severe_injury"
	}
}

// EnterCombat — переход в боевой режим.
func (s *Snapshot) EnterCombat() {
	s.Mode = "combat"
	s.Combat = &Combat{Round: 1, InitiativeOrder: []string{}, DistanceZones: map[string]string{}}
}

// ExitCombat — выход из боя.
func (s *Snapshot) ExitCombat() {
	s.Mode = "story"
	s.Combat = nil
}
