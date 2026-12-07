package main

import (
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	domain "github.com/Silenem/AI-Dungeon-Master/backend/DataBase"
	"github.com/Silenem/AI-Dungeon-Master/backend/DataBase/postgres"
	"github.com/google/uuid"
)

type gameDataAPI struct {
	accounts   *accountAPI
	store      *postgres.Storage
	adventures *adventureAPI
}

type characterResponse struct {
	ID             uuid.UUID            `json:"id"`
	Name           string               `json:"name"`
	Backstory      string               `json:"backstory"`
	ClassID        string               `json:"class_id"`
	ClassName      string               `json:"class_name"`
	SubclassID     *string              `json:"subclass_id"`
	Level          int16                `json:"level"`
	Stats          domain.Attributes    `json:"stats"`
	MaxHP          int                  `json:"max_hp"`
	ArmorClass     int                  `json:"armor_class"`
	StartingGear   []domain.ItemDisplay `json:"starting_gear"`
	RulesetVersion int                  `json:"ruleset_version"`
}

func presentCharacter(c *domain.Character) characterResponse {
	return characterResponse{
		ID: c.ID, Name: c.Name, Backstory: c.Backstory, ClassID: c.ClassID, ClassName: domain.ClassName(c.ClassID),
		SubclassID: c.SubclassID, Level: c.Level, Stats: c.Stats, MaxHP: c.MaxHP(), ArmorClass: c.BaseAC(false),
		StartingGear: c.StartingGear.Display(), RulesetVersion: c.RulesetVersion,
	}
}

func (a *gameDataAPI) classes(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.accounts.requireUser(w, r); ok {
		writeJSON(w, http.StatusOK, domain.ClassCatalog())
	}
}

func (a *gameDataAPI) createCharacter(w http.ResponseWriter, r *http.Request) {
	userID, ok := a.accounts.requireUser(w, r)
	if !ok {
		return
	}
	var input struct {
		Name      string `json:"name"`
		ClassID   string `json:"class_id"`
		Backstory string `json:"backstory"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	name, backstory := strings.TrimSpace(input.Name), strings.TrimSpace(input.Backstory)
	if name == "" || utf8.RuneCountInString(name) > 60 || strings.ContainsRune(name, 0) {
		writeError(w, http.StatusBadRequest, "Имя героя должно содержать от 1 до 60 символов.")
		return
	}
	if utf8.RuneCountInString(backstory) > 2000 || strings.ContainsRune(backstory, 0) {
		writeError(w, http.StatusBadRequest, "Предыстория должна содержать не более 2000 символов.")
		return
	}
	character, err := domain.NewCharacter(userID, name, input.ClassID, 1)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Выберите класс из справочника.")
		return
	}
	character.Backstory = backstory
	if err := a.store.CreateCharacter(r.Context(), character); err != nil {
		writeError(w, http.StatusServiceUnavailable, "Не удалось сохранить персонажа.")
		return
	}
	w.Header().Set("Location", "/api/characters/"+character.ID.String())
	writeJSON(w, http.StatusCreated, presentCharacter(character))
}

func (a *gameDataAPI) characters(w http.ResponseWriter, r *http.Request) {
	userID, ok := a.accounts.requireUser(w, r)
	if !ok {
		return
	}
	characters, err := a.store.ListCharactersForUser(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "Не удалось загрузить персонажей.")
		return
	}
	result := make([]characterResponse, 0, len(characters))
	for _, character := range characters {
		result = append(result, presentCharacter(character))
	}
	writeJSON(w, http.StatusOK, result)
}

func (a *gameDataAPI) character(w http.ResponseWriter, r *http.Request) {
	userID, ok := a.accounts.requireUser(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "Персонаж не найден.")
		return
	}
	character, err := a.store.GetCharacterForUser(r.Context(), userID, id)
	switch {
	case errors.Is(err, postgres.ErrNotFound):
		writeError(w, http.StatusNotFound, "Персонаж не найден.")
	case err != nil:
		writeError(w, http.StatusServiceUnavailable, "Не удалось загрузить персонажа.")
	default:
		writeJSON(w, http.StatusOK, presentCharacter(character))
	}
}

func (a *gameDataAPI) sessions(w http.ResponseWriter, r *http.Request) {
	userID, ok := a.accounts.requireUser(w, r)
	if !ok {
		return
	}
	sessions, err := a.store.ListSessionsForUser(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "Не удалось загрузить прохождения.")
		return
	}
	writeJSON(w, http.StatusOK, sessions)
}

func (a *gameDataAPI) session(w http.ResponseWriter, r *http.Request) {
	userID, ok := a.accounts.requireUser(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "Прохождение не найдено.")
		return
	}
	session, err := a.store.GetSessionForUser(r.Context(), userID, id)
	switch {
	case errors.Is(err, postgres.ErrNotFound):
		writeError(w, http.StatusNotFound, "Прохождение не найдено.")
	case err != nil:
		writeError(w, http.StatusServiceUnavailable, "Не удалось загрузить прохождение.")
	default:
		if playable(session) {
			a.adventures.writeView(w, r, session, http.StatusOK)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"id": session.ID, "character_id": session.CharacterID,
			"scenario_id": session.ScenarioID, "scenario_version": session.ScenarioVersion,
			"status": session.Status, "last_played_at": session.LastPlayedAt,
			"revision": session.Revision, "state": session.State,
		})
	}
}
