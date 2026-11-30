// Package llm defines the game actions exposed to the AI Dungeon Master.
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/game"
	"github.com/google/uuid"
)

type ToolDefinition struct {
	Type     string             `json:"type"`
	Function FunctionDefinition `json:"function"`
}

type FunctionDefinition struct {
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Parameters  ObjectSchema `json:"parameters"`
}

type ObjectSchema struct {
	Type                 string               `json:"type"`
	Properties           map[string]Parameter `json:"properties"`
	Required             []string             `json:"required"`
	AdditionalProperties bool                 `json:"additionalProperties"`
}

type Parameter struct {
	Type        any        `json:"type"`
	Description string     `json:"description,omitempty"`
	Format      string     `json:"format,omitempty"`
	Enum        []any      `json:"enum,omitempty"`
	Items       *Parameter `json:"items,omitempty"`
	MinItems    int        `json:"minItems,omitempty"`
	MaxItems    int        `json:"maxItems,omitempty"`
	UniqueItems bool       `json:"uniqueItems,omitempty"`
}

// ToolDefinitions returns a fresh tools array for a chat request.
func ToolDefinitions() []ToolDefinition {
	target := Parameter{Type: "string", Description: "ID цели из текущей сцены."}
	action := Parameter{Type: "string", Description: "ID доступного действия из текущей сцены."}
	item := Parameter{Type: "string", Format: "uuid", Description: "UUID экземпляра предмета в инвентаре героя."}
	return []ToolDefinition{
		define("attack",
			"Выполняет ближнюю, дальнюю или магическую атаку в бою. Сервер проверяет очередь, дистанцию и ресурсы, бросает кубики и применяет урон. Для магии с попаданием используй только этот вызов.",
			[]string{"kind", "target_id", "source_id"}, map[string]Parameter{
				"kind":      {Type: "string", Enum: []any{"melee", "ranged", "magic"}, Description: "Ближнее оружие, выстрел или метание, либо заклинание с броском атаки."},
				"target_id": target,
				"source_id": {Type: "string", Description: "UUID экипированного оружия для melee или ranged. Для magic укажи ID известного герою заклинания."},
				"hands":     {Type: "integer", Enum: []any{1, 2}, Description: "Хват для ближней атаки. Оставь пустым, если игрок его не указал."},
				"preferred_ability": {Type: "string", Enum: []any{"strength", "dexterity"},
					Description: "Необязательный выбор игрока, если оружие поддерживает эту характеристику."},
			}),
		define("ability_check",
			"Проверяет действие с неопределённым исходом. Сервер берёт характеристику, сложность и действующие бонусы из правил сцены и бросает d20.",
			[]string{"ability", "action_id", "approach"}, map[string]Parameter{
				"ability": {Type: "string", Enum: []any{"strength", "dexterity", "willpower", "constitution"},
					Description: "Предполагаемая характеристика: сила, ловкость, воля или телосложение."},
				"action_id":        action,
				"approach":         {Type: "string", Description: "Как именно герой собирается выполнить действие, своими словами."},
				"target_id":        target,
				"item_instance_id": item,
				"bonus_source_ids": {Type: "array", Items: &Parameter{Type: "string"}, MaxItems: 16, UniqueItems: true,
					Description: "Необязательные ID известных источников бонусов. Их применимость и размер определяет сервер."},
			}),
		define("use_item",
			"Применяет поддерживаемый расходник из инвентаря и списывает одну единицу. Для оружия используй attack, а для инструмента при проверке укажи его в ability_check.",
			[]string{"item_instance_id"}, map[string]Parameter{
				"item_instance_id": item,
				"target_id":        {Type: "string", Description: "ID получателя. По умолчанию расходник применяется к герою."},
			}),
		define("set_equipment", "Надевает, заменяет или снимает экипировку. Сервер проверяет слот, занятые руки и ограничения класса.",
			[]string{"slot_id", "item_instance_id"}, map[string]Parameter{
				"slot_id": {Type: "string", Enum: []any{"body", "main_hand", "off_hand"}, Description: "Тело, основная или вторая рука."},
				"item_instance_id": {Type: []string{"string", "null"}, Format: "uuid",
					Description: "UUID экземпляра для экипировки. Передай null, чтобы снять предмет."},
			}),
		define("interact", "Выполняет доступное взаимодействие со сценой без броска. Может применить ключ или подобрать предмет, если это допускают правила сцены.",
			[]string{"action_id", "target_id"}, map[string]Parameter{
				"action_id": action, "target_id": target, "item_instance_id": item,
			}),
		define("cast_spell",
			"Применяет известное герою заклинание без броска атаки. Сервер проверяет цели и дистанцию, применяет лечение или эффект либо считает урон со спасброском. Заклинание с броском атаки вызывай через attack.",
			[]string{"spell_id", "target_ids"}, map[string]Parameter{
				"spell_id":   {Type: "string", Description: "ID известного герою заклинания."},
				"target_ids": {Type: "array", Items: &Parameter{Type: "string"}, MinItems: 1, MaxItems: 8, UniqueItems: true, Description: "ID существ из текущей сцены, в том числе ID героя для заклинания на себя."},
			}),
	}
}

func define(name, description string, required []string, properties map[string]Parameter) ToolDefinition {
	return ToolDefinition{Type: "function", Function: FunctionDefinition{
		Name: name, Description: description,
		Parameters: ObjectSchema{Type: "object", Properties: properties, Required: required},
	}}
}

type ToolCall struct {
	ID       string       `json:"id,omitempty"`
	Type     string       `json:"type,omitempty"`
	Function FunctionCall `json:"function"`
}

type FunctionCall struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

// Request is set by the server after authenticating the player and selecting a session.
type Request struct {
	ID               uuid.UUID
	ExpectedRevision int64
	Text             string
}

type SessionStore interface {
	GetActiveSession(ctx context.Context, sessionID uuid.UUID) (*domain.ActiveSession, error)
	AcquireRequest(ctx context.Context, sessionID, requestID uuid.UUID, revision int64) (*domain.ActiveSession, error)
	ReleaseRequest(ctx context.Context, sessionID, requestID uuid.UUID) error
	SaveActiveSession(ctx context.Context, session *domain.ActiveSession) error
}

type Tools struct {
	Resolver game.Resolver
}

// Run reserves the active session, resolves one action and saves the resulting turn.
func (t Tools) Run(ctx context.Context, store SessionStore, sessionID uuid.UUID, req Request, call ToolCall) (result game.Result, err error) {
	if req.ID == uuid.Nil || sessionID == uuid.Nil || req.ExpectedRevision < 0 {
		return game.Result{}, errors.New("game tool requires valid server request and session IDs and a revision")
	}
	previous, err := store.GetActiveSession(ctx, sessionID)
	if err != nil {
		return game.Result{}, err
	}
	if result, found, err := replay(previous, req.ID); found {
		return result, err
	}
	session, err := store.AcquireRequest(ctx, sessionID, req.ID, req.ExpectedRevision)
	if err != nil {
		if current, readErr := store.GetActiveSession(ctx, sessionID); readErr == nil {
			if result, found, err := replay(current, req.ID); found {
				return result, err
			}
		}
		return game.Result{}, err
	}
	saved := false
	defer func() {
		if !saved {
			releaseCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
			defer cancel()
			err = errors.Join(err, store.ReleaseRequest(releaseCtx, sessionID, req.ID))
		}
	}()
	result, next, err := t.execute(session, req, call)
	if err != nil || next == nil {
		return result, err
	}
	if err := store.SaveActiveSession(ctx, next); err != nil {
		return game.Result{}, err
	}
	saved = true
	return result, nil
}

func replay(session *domain.ActiveSession, id uuid.UUID) (game.Result, bool, error) {
	if session == nil || session.State.LastTurn == nil || session.State.LastTurn.RequestID != id {
		return game.Result{}, false, nil
	}
	var result game.Result
	err := json.Unmarshal(session.State.LastTurn.Result, &result)
	return result, true, err
}

func (t Tools) execute(session *domain.ActiveSession, req Request, call ToolCall) (game.Result, *domain.ActiveSession, error) {
	if session == nil || session.Revision != req.ExpectedRevision || session.ActiveRequestID == nil || *session.ActiveRequestID != req.ID {
		return game.Result{}, nil, errors.New("game tool requires a reserved session at the expected revision")
	}
	if session.Status != "active" {
		return game.Rejected("session_not_active", "Это приключение сейчас не активно."), nil, nil
	}
	definitions := ToolDefinitions()
	index := slices.IndexFunc(definitions, func(tool ToolDefinition) bool { return tool.Function.Name == call.Function.Name })
	if index == -1 || (call.Type != "" && call.Type != "function") {
		return game.Rejected("unknown_tool", "Игровой инструмент с таким именем недоступен."), nil, nil
	}
	args, err := parseArguments(call.Function.Arguments, definitions[index].Function.Parameters)
	if err != nil {
		return game.Rejected("invalid_arguments", err.Error()), nil, nil
	}
	state, err := game.LoadState(session.CharacterID, session.State)
	if err != nil {
		return game.Result{}, nil, err
	}
	var result game.Result
	switch call.Function.Name {
	case "attack":
		result = resolve(args, state, t.Resolver.Attack)
	case "ability_check":
		result = resolve(args, state, t.Resolver.Check)
	case "use_item":
		result = resolve(args, state, t.Resolver.UseItem)
	case "set_equipment":
		result = resolve(args, state, t.Resolver.SetEquipment)
	case "interact":
		result = resolve(args, state, t.Resolver.Interact)
	case "cast_spell":
		result = resolve(args, state, t.Resolver.CastSpell)
	}
	if result.Status != game.StatusResolved {
		return result, nil, nil
	}

	state.SpendAction()
	next := *session
	next.State, err = state.SaveInto(session.State)
	if err != nil {
		return game.Result{}, nil, err
	}
	input, err := json.Marshal(struct {
		Text      string          `json:"text,omitempty"`
		Tool      string          `json:"tool"`
		Arguments json.RawMessage `json:"arguments"`
	}{req.Text, call.Function.Name, args})
	if err != nil {
		return game.Result{}, nil, err
	}
	turnNo := int64(1)
	if next.State.LastTurn != nil {
		turnNo = next.State.LastTurn.TurnNo + 1
	}
	turn := domain.NewTurn(req.ID, turnNo, max(1, state.World.GameDay), input)
	next.ApplyTurn(turn)
	result.TurnNo, result.Revision = turnNo, &next.Revision
	turn.Result, err = json.Marshal(result)
	if err != nil {
		return game.Result{}, nil, err
	}
	return result, &next, nil
}

func resolve[A any](args json.RawMessage, state *game.State, handler func(*game.State, A) game.Result) game.Result {
	var input A
	if err := json.Unmarshal(args, &input); err != nil {
		return game.Rejected("invalid_arguments", "Значения аргументов не соответствуют схеме инструмента.")
	}
	return handler(state, input)
}

func parseArguments(raw json.RawMessage, schema ObjectSchema) (json.RawMessage, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || len(raw) > 16*1024 {
		return nil, errors.New("Аргументы должны содержать JSON-объект размером до 16 КиБ.")
	}
	// Chat Completions sends an encoded string, while Ollama can send an object.
	if raw[0] == '"' {
		var encoded string
		if err := json.Unmarshal(raw, &encoded); err != nil {
			return nil, errors.New("Не удалось прочитать строку с JSON-аргументами.")
		}
		raw = []byte(encoded)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if start, err := decoder.Token(); err != nil || start != json.Delim('{') {
		return nil, errors.New("Аргументы должны быть JSON-объектом.")
	}
	seen := make(map[string]bool, len(schema.Properties))
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, errors.New("Не удалось прочитать имя аргумента.")
		}
		name, _ := token.(string)
		parameter, known := schema.Properties[name]
		if !known || seen[name] {
			return nil, errors.New("Обнаружен неизвестный или повторяющийся аргумент.")
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil || !validParameter(value, parameter) {
			return nil, fmt.Errorf("Неверное значение аргумента %q.", name)
		}
		seen[name] = true
	}
	if end, err := decoder.Token(); err != nil || end != json.Delim('}') {
		return nil, errors.New("Аргументы должны быть завершённым JSON-объектом.")
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, errors.New("После объекта аргументов найдены лишние данные.")
	}
	for _, name := range schema.Required {
		if !seen[name] {
			return nil, fmt.Errorf("Отсутствует обязательный аргумент %q.", name)
		}
	}
	return raw, nil
}

func validParameter(raw json.RawMessage, parameter Parameter) bool {
	if bytes.Equal(raw, []byte("null")) {
		types, ok := parameter.Type.([]string)
		return ok && slices.Contains(types, "null")
	}
	switch parameter.Type {
	case "array":
		var values []json.RawMessage
		if err := json.Unmarshal(raw, &values); err != nil || len(values) < parameter.MinItems || len(values) > parameter.MaxItems {
			return false
		}
		seen := make(map[string]bool, len(values))
		for _, value := range values {
			var decoded string
			if json.Unmarshal(value, &decoded) != nil || !validParameter(value, *parameter.Items) ||
				(parameter.UniqueItems && seen[decoded]) {
				return false
			}
			seen[decoded] = true
		}
		return true
	case "integer":
		var value int
		return json.Unmarshal(raw, &value) == nil && slices.Contains(parameter.Enum, any(value))
	default:
		var value string
		if json.Unmarshal(raw, &value) != nil || value == "" {
			return false
		}
		if parameter.Format == "uuid" {
			id, err := uuid.Parse(value)
			return err == nil && id != uuid.Nil && len(value) == 36
		}
		return len(parameter.Enum) == 0 || slices.Contains(parameter.Enum, any(value))
	}
}
