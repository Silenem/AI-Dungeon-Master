package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	data "github.com/Silenem/AI-Dungeon-Master/backend/DataBase"
	"github.com/Silenem/AI-Dungeon-Master/backend/DataBase/postgres"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/adventure"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/game"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/llm"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/storage/elastic"
	sessionredis "github.com/Silenem/AI-Dungeon-Master/backend/internal/storage/redis"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type adventureAPI struct {
	accounts *accountAPI
	db       *postgres.Storage
	cache    *sessionredis.AdventureStore
	memory   elastic.SearchStore
	router   *llm.RouterAI
	paidUser uuid.UUID
}

func (a *adventureAPI) scenarios(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.accounts.requireUser(w, r); !ok {
		return
	}
	story, err := a.loadStory(r.Context(), adventure.ID, adventure.Version)
	if err != nil {
		adventureUnavailable(w, "read scenario", err)
		return
	}
	writeJSON(w, http.StatusOK, []domain.Scenario{story.Metadata})
}

func (a *adventureAPI) loadStory(ctx context.Context, id string, version int) (*adventure.Story, error) {
	row, err := a.db.GetScenario(ctx, id, version)
	if err != nil {
		return nil, err
	}
	return adventure.Load(row)
}

func (a *adventureAPI) start(w http.ResponseWriter, r *http.Request) {
	userID, ok := a.accounts.requireUser(w, r)
	if !ok {
		return
	}
	var input struct {
		SessionID   uuid.UUID `json:"session_id"`
		CharacterID uuid.UUID `json:"character_id"`
		ScenarioID  string    `json:"scenario_id"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	if input.SessionID == uuid.Nil || input.CharacterID == uuid.Nil {
		writeError(w, 400, "Выбери персонажа для нового приключения.")
		return
	}
	if input.ScenarioID != adventure.ID {
		writeError(w, 404, "Сюжет не найден.")
		return
	}
	character, err := a.db.GetCharacterForUser(r.Context(), userID, input.CharacterID)
	if errors.Is(err, postgres.ErrNotFound) {
		writeError(w, 404, "Персонаж не найден.")
		return
	}
	if err != nil {
		adventureUnavailable(w, "read character", err)
		return
	}
	story, err := a.loadStory(r.Context(), input.ScenarioID, adventure.Version)
	if err != nil {
		adventureUnavailable(w, "load new scenario", err)
		return
	}
	state, err := story.Initial(character)
	if err != nil {
		adventureUnavailable(w, "initialize adventure", err)
		return
	}
	saved := data.NewSession(character, &story.Metadata, state)
	saved.ID = input.SessionID
	status := http.StatusCreated
	err = a.db.SaveSessionWithOutbox(r.Context(), saved, nil)
	if errors.Is(err, postgres.ErrStaleRevision) {
		saved, err = a.db.GetSessionForUser(r.Context(), userID, input.SessionID)
		if errors.Is(err, postgres.ErrNotFound) || (err == nil && (saved.CharacterID != character.ID || !playable(saved))) {
			writeError(w, 409, "Этот запрос уже использован для другого прохождения.")
			return
		}
		status = http.StatusOK
	}
	if err != nil {
		adventureUnavailable(w, "store new adventure", err)
		return
	}
	a.writeView(w, r, saved, status)
}

func playable(saved *data.Session) bool {
	return saved.ScenarioID == adventure.ID && saved.ScenarioVersion >= 1 && saved.ScenarioVersion <= adventure.Version && saved.State.Adventure != nil
}

func (a *adventureAPI) authorize(w http.ResponseWriter, r *http.Request) (uuid.UUID, *data.Session) {
	userID, ok := a.accounts.requireUser(w, r)
	if !ok {
		return uuid.Nil, nil
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, 404, "Прохождение не найдено.")
		return uuid.Nil, nil
	}
	saved, err := a.db.GetSessionForUser(r.Context(), userID, id)
	if errors.Is(err, postgres.ErrNotFound) {
		writeError(w, 404, "Прохождение не найдено.")
		return uuid.Nil, nil
	}
	if err != nil {
		adventureUnavailable(w, "read saved adventure", err)
		return uuid.Nil, nil
	}
	if !playable(saved) {
		writeError(w, 409, "Это сохранение доступно для просмотра.")
		return uuid.Nil, nil
	}
	return userID, saved
}

func (a *adventureAPI) active(ctx context.Context, saved *data.Session) (*domain.ActiveSession, error) {
	active, err := a.cache.GetActiveSession(ctx, saved.ID)
	if err == nil && active.Revision >= saved.Revision {
		return active, nil
	}
	if err != nil && !errors.Is(err, redis.Nil) {
		return nil, err
	}
	active = &domain.ActiveSession{
		SessionID: saved.ID, CharacterID: saved.CharacterID, State: saved.State,
		Status: saved.Status, Revision: saved.Revision, LastPlayedAt: saved.LastPlayedAt,
	}
	if err := a.cache.SaveActiveSession(ctx, active); err != nil {
		if errors.Is(err, sessionredis.ErrStaleRevision) {
			return a.cache.GetActiveSession(ctx, saved.ID)
		}
		return nil, err
	}
	return active, nil
}

func (a *adventureAPI) writeView(w http.ResponseWriter, r *http.Request, saved *data.Session, status int) {
	story, err := a.loadStory(r.Context(), saved.ScenarioID, saved.ScenarioVersion)
	if err != nil {
		adventureUnavailable(w, "read scenario", err)
		return
	}
	active, err := a.active(r.Context(), saved)
	if err != nil {
		adventureUnavailable(w, "resume adventure", err)
		return
	}
	writeAdventureView(w, status, story, active)
}

type publicTurn struct {
	Number    int64           `json:"number"`
	Text      string          `json:"text"`
	Narration string          `json:"narration"`
	Result    json.RawMessage `json:"result"`
}

func presentTurn(turn *domain.Turn) publicTurn {
	var input struct {
		Text string `json:"text"`
	}
	_ = json.Unmarshal(turn.PlayerInput, &input)
	result := publicTurn{Number: turn.TurnNo, Text: input.Text, Result: turn.Result}
	if turn.Narration != nil {
		result.Narration = *turn.Narration
	}
	return result
}

func writeAdventureView(w http.ResponseWriter, code int, story *adventure.Story, active *domain.ActiveSession) {
	state, err := game.LoadState(active.CharacterID, active.State)
	if err != nil {
		adventureUnavailable(w, "present adventure", err)
		return
	}
	hero := state.Hero
	heroSheet := data.Character{ClassID: hero.ClassID, SubclassID: hero.SubclassID, Level: hero.Level, Stats: hero.Attributes}
	gear := data.StartingGear{Inventory: hero.Inventory, Equipment: hero.Equipment}
	turns := make([]publicTurn, 0, len(active.State.RecentTurns))
	for _, recent := range active.State.RecentTurns {
		turns = append(turns, presentTurn(recent))
	}
	scene := story.Describe(active.State, state)
	writeJSON(w, code, map[string]any{
		"id": active.SessionID, "character_id": active.CharacterID, "scenario_id": story.Metadata.ID,
		"title": story.Metadata.Title, "opening": story.Metadata.Opening, "status": active.Status,
		"revision": active.Revision, "scene": scene,
		"ending": story.Endings[active.State.Adventure.Ending], "turns": turns,
		"combat": state.Combat, "opponent": scene.Opponent, "hero": map[string]any{
			"hp": hero.HP, "max_hp": heroSheet.MaxHP(), "level": hero.Level, "stats": hero.Attributes,
			"inventory": gear.Display(), "spell_slots": hero.SpellSlots,
		},
	})
}

func (a *adventureAPI) turn(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Vary", "Accept")
	var stream *turnStream
	if wantsTurnStream(r) {
		stream = &turnStream{ResponseWriter: w}
		w = stream
	}
	userID, saved := a.authorize(w, r)
	if saved == nil {
		return
	}
	var input struct {
		Text      string    `json:"text"`
		Command   string    `json:"command,omitempty"`
		RequestID uuid.UUID `json:"request_id"`
		Revision  int64     `json:"revision"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	input.Text = strings.TrimSpace(input.Text)
	if input.RequestID == uuid.Nil || input.Revision < 0 || input.Text == "" || utf8.RuneCountInString(input.Text) > 600 {
		writeError(w, 400, "Опиши действие одним сообщением до 600 символов.")
		return
	}
	// A tab closing while a request is in flight must not discard a confirmed outcome.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 58*time.Second)
	defer cancel()
	story, err := a.loadStory(ctx, saved.ScenarioID, saved.ScenarioVersion)
	if err != nil {
		adventureUnavailable(w, "load scenario for turn", err)
		return
	}
	active, err := a.active(ctx, saved)
	if err != nil {
		adventureUnavailable(w, "load turn state", err)
		return
	}
	if alreadyApplied(active, input.RequestID) {
		writeAdventureView(w, http.StatusOK, story, active)
		return
	}
	if active.Status != "active" {
		writeError(w, 409, "Это приключение уже завершено.")
		return
	}
	active, err = a.cache.AcquireRequest(ctx, saved.ID, input.RequestID, input.Revision)
	switch {
	case errors.Is(err, sessionredis.ErrStaleRevision), errors.Is(err, sessionredis.ErrRequestActive):
		current, readErr := a.cache.GetActiveSession(ctx, saved.ID)
		if readErr == nil && alreadyApplied(current, input.RequestID) {
			writeAdventureView(w, http.StatusOK, story, current)
		} else {
			writeError(w, 409, "Другой ход уже отправлен. Обнови сцену перед следующим действием.")
		}
		return
	case err != nil:
		adventureUnavailable(w, "reserve turn", err)
		return
	}
	defer func() {
		release, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := a.cache.ReleaseRequest(release, saved.ID, input.RequestID); err != nil {
			log.Printf("release adventure turn: %v", err)
		}
	}()

	state, err := game.LoadState(active.CharacterID, active.State)
	if err != nil {
		adventureUnavailable(w, "decode turn state", err)
		return
	}
	turnContext := a.turnContext(ctx, story, active, state, input.Text)
	if input.Command != "" && (state.Mode != "combat" ||
		!slices.ContainsFunc(turnContext.Scene.Options, func(option adventure.Option) bool { return option.ID == input.Command })) {
		writeError(w, 409, "Эта команда боя сейчас недоступна.")
		return
	}
	var master adventure.Master = adventure.ScriptedMaster{}
	if a.router != nil && (a.paidUser == uuid.Nil || userID == a.paidUser) {
		master = a.router
	}
	var decision adventure.Decision
	if input.Command == "" {
		decision, err = master.Judge(ctx, turnContext)
	} else {
		decision.Action = input.Command
		decision.Rationale = "Команда героя доступна в текущем боевом ходу."
	}
	if err != nil {
		if errors.Is(err, llm.ErrRouterLimit) {
			writeError(w, 429, "Лимит автоматизированного прогона исчерпан.")
			return
		}
		log.Printf("adventure judge: %v", err)
		writeError(w, 502, "Мастер временно недоступен. Этот ход можно отправить снова.")
		return
	}
	combatBefore := active.State.Combat != nil
	next, result, err := story.Resolve(active.State, state, decision, input.Text, nil)
	if err != nil {
		adventureUnavailable(w, "resolve turn", err)
		return
	}
	narration := adventure.Narration{Text: result.Confirmed}
	if result.Speech != nil {
		narration = adventure.ComposeSpeech(result, "")
		recent := active.State.RecentTurns
		for i := len(recent) - 1; i >= 0 && len(turnContext.DialogueHistory) < 2; i-- {
			item := recent[i]
			if item.SpeakerID == result.Speech.SpeakerID && item.Narration != nil {
				exchange := clipped(presentTurn(item).Text, 85) + " → " + clipped(*item.Narration, 140)
				turnContext.DialogueHistory = append([]string{exchange}, turnContext.DialogueHistory...)
			}
		}
	}
	var newClue string
	if result.Status == game.StatusResolved {
		previousClues := turnContext.World.Clues
		turnContext.World = story.PromptWorld(next, state)
		for _, clue := range turnContext.World.Clues {
			if !slices.Contains(previousClues, clue) {
				newClue = clipped(clue, 150)
				break
			}
		}
	}
	turnContext.Details = story.AvailableDetails(next, state.World.Facts)
	var generated adventure.Narration
	var narrateErr error
	if router, ok := master.(*llm.RouterAI); stream != nil && ok {
		generated, narrateErr = router.NarrateStream(ctx, turnContext, result, stream.sendDelta)
	} else {
		generated, narrateErr = master.Narrate(ctx, turnContext, result)
	}
	if narrateErr != nil {
		log.Printf("adventure narration uses confirmed Go outcome: %v", narrateErr)
	} else {
		narration = generated
	}
	text := clipped(narration.Text, 1700)
	rawResult, err := json.Marshal(result)
	if err != nil {
		adventureUnavailable(w, "encode turn", err)
		return
	}
	rawInput, _ := json.Marshal(map[string]string{"text": input.Text})
	completed := domain.NewTurn(input.RequestID, active.Revision+1, 1, rawInput)
	completed.Result, completed.Narration, completed.DetailID = rawResult, &text, narration.DetailID
	if result.Speech != nil {
		completed.SpeakerID = result.Speech.SpeakerID
	}
	completed.Checkpoint = &domain.StoryCheckpoint{Rationale: clipped(decision.Rationale, 180)}
	if newClue != "" && newClue != result.Confirmed {
		completed.Checkpoint.Theses = append(completed.Checkpoint.Theses, newClue)
	}
	for _, thesis := range decision.Theses[:min(len(decision.Theses), 2)] {
		thesis = clipped(thesis, 150)
		if thesis != "" && thesis != result.Confirmed && !slices.Contains(completed.Checkpoint.Theses, thesis) {
			completed.Checkpoint.Theses = append(completed.Checkpoint.Theses, thesis)
		}
	}
	completed.Checkpoint.Theses = append(completed.Checkpoint.Theses, result.Confirmed)
	next.RecentTurns = append(next.RecentTurns, completed)
	next.RecentTurns = next.RecentTurns[max(0, len(next.RecentTurns)-80):]
	active.State = next
	active.PendingMemory = append(active.PendingMemory, completed)
	if result.Ending != "" {
		active.Status = "completed"
		if state.Hero.HP <= 0 {
			active.Status = "failed"
		}
	}
	active.ApplyTurn(completed)
	commitContext, commitCancel := context.WithTimeout(context.WithoutCancel(r.Context()), 5*time.Second)
	defer commitCancel()
	if err := a.cache.SaveAdventureTurn(commitContext, active); err != nil {
		adventureUnavailable(w, "commit turn", err)
		return
	}
	if result.Ending != "" || (combatBefore && active.State.Combat == nil) {
		if err := a.persist(commitContext, saved, active); err != nil {
			log.Printf("save completed adventure: %v", err)
		}
	}
	writeAdventureView(w, http.StatusOK, story, active)
}

func alreadyApplied(active *domain.ActiveSession, requestID uuid.UUID) bool {
	return (active.State.LastTurn != nil && active.State.LastTurn.RequestID == requestID) ||
		slices.ContainsFunc(active.State.RecentTurns, func(turn *domain.Turn) bool { return turn.RequestID == requestID })
}

func (a *adventureAPI) turnContext(ctx context.Context, story *adventure.Story, active *domain.ActiveSession, state *game.State, input string) adventure.TurnContext {
	turn := adventure.TurnContext{Input: input, Scene: story.Describe(active.State, state), World: story.PromptWorld(active.State, state)}
	recent := active.State.RecentTurns
	for _, item := range recent[max(0, len(recent)-2):] {
		if item.SpeakerID != "" && slices.ContainsFunc(turn.Scene.Speakers, func(speaker adventure.SceneTarget) bool {
			return speaker.ID == item.SpeakerID
		}) {
			turn.LastSpeakerID = item.SpeakerID
		}
		public := presentTurn(item)
		if item.Checkpoint != nil && len(item.Checkpoint.Theses) > 0 {
			confirmed := item.Checkpoint.Theses[len(item.Checkpoint.Theses)-1]
			turn.Recent = append(turn.Recent, clipped(public.Text, 70)+" → "+clipped(confirmed, 155))
		}
	}
	if len(recent) <= 2 {
		return turn
	}
	search, cancel := context.WithTimeout(ctx, 1100*time.Millisecond)
	defer cancel()
	hit, err := a.memory.SearchMemory(search, active.SessionID, clipped(input, 170), turn.Scene.Title, recent[len(recent)-2].TurnNo)
	if err == nil && hit != nil && len(hit.Fragment.Theses) > 0 {
		turn.Memory = &adventure.RecalledTurn{
			Outcome: clipped(hit.Fragment.Theses[len(hit.Fragment.Theses)-1], 115),
			Thesis:  clipped(hit.Thesis, 80),
		}
	}
	return turn
}

func clipped(text string, limit int) string {
	characters := []rune(strings.TrimSpace(text))
	return string(characters[:min(len(characters), limit)])
}

func (a *adventureAPI) save(w http.ResponseWriter, r *http.Request) {
	_, saved := a.authorize(w, r)
	if saved == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 8*time.Second)
	defer cancel()
	current, err := a.active(ctx, saved)
	if err == nil && current.ActiveRequestID != nil && time.Now().Before(current.RequestUntil) {
		err = a.cache.ScheduleSave(ctx, saved.ID)
	} else if err == nil {
		err = a.persist(ctx, saved, current)
	}
	if err != nil {
		adventureUnavailable(w, "save adventure", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *adventureAPI) persist(ctx context.Context, saved *data.Session, active *domain.ActiveSession) error {
	if active.Revision <= saved.Revision {
		return a.cache.AcknowledgeSave(ctx, saved.ID, saved.Revision, saved.MemoryQueuedThroughTurn)
	}
	next := *saved
	if err := next.SyncFromActive(active); err != nil {
		return err
	}
	var pending []data.MemoryOutboxEntry
	for _, turn := range active.PendingMemory {
		if turn.TurnNo > saved.MemoryQueuedThroughTurn {
			pending = append(pending, *data.NewMemoryOutboxEntry(saved.ID, turn.TurnNo, *turn))
			next.AdvanceMemoryQueue(turn.TurnNo)
		}
	}
	if err := a.db.SaveSessionWithOutbox(ctx, &next, pending); err != nil {
		if errors.Is(err, postgres.ErrStaleRevision) {
			confirmed, readErr := a.db.GetSessionByID(ctx, saved.ID)
			if readErr == nil && confirmed.Revision >= next.Revision {
				return a.cache.AcknowledgeSave(ctx, saved.ID, confirmed.Revision, confirmed.MemoryQueuedThroughTurn)
			}
		}
		return err
	}
	return a.cache.AcknowledgeSave(ctx, saved.ID, next.Revision, next.MemoryQueuedThroughTurn)
}

func (a *adventureAPI) runAutosave(ctx context.Context) {
	ticker := time.NewTicker(4 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			batch, cancel := context.WithTimeout(ctx, 8*time.Second)
			a.saveDue(batch)
			cancel()
		}
	}
}

func (a *adventureAPI) saveDue(ctx context.Context) {
	ids, err := a.cache.Due(ctx)
	if err != nil {
		log.Printf("list adventure saves: %v", err)
		return
	}
	for _, raw := range ids {
		id, err := uuid.Parse(raw)
		if err != nil {
			continue
		}
		active, err := a.cache.GetActiveSession(ctx, id)
		if errors.Is(err, redis.Nil) {
			_ = a.cache.AcknowledgeSave(ctx, id, 0, 0)
			continue
		}
		if err != nil || (active.ActiveRequestID != nil && time.Now().Before(active.RequestUntil)) {
			continue
		}
		saved, err := a.db.GetSessionByID(ctx, id)
		if err == nil {
			err = a.persist(ctx, saved, active)
		}
		if errors.Is(err, postgres.ErrNotFound) {
			_ = a.cache.AcknowledgeSave(ctx, id, active.Revision, active.Revision)
		} else if err != nil {
			log.Printf("autosave adventure: %v", err)
		}
	}
}

func adventureUnavailable(w http.ResponseWriter, operation string, err error) {
	log.Printf("%s: %v", operation, err)
	writeError(w, 503, "Приключение временно недоступно. Повтори попытку.")
}
