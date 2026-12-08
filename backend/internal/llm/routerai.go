package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Silenem/AI-Dungeon-Master/backend/internal/adventure"
	"github.com/redis/go-redis/v9"
)

const (
	routerEndpoint    = "https://routerai.ru/api/v1/chat/completions"
	routerModel       = "qwen/qwen3.6-35b-a3b"
	routerProvider    = "deepinfra"
	npcModel          = "qwen/qwen3.5-27b"
	npcProvider       = "alibaba"
	maxRouterRequests = 120
	maxRouterBody     = 18000
	maxTrialBody      = 9000
	routerLedger      = "aidm:routerai:aspen-v0:requests"
)

var ErrRouterLimit = errors.New("RouterAI trial request limit reached")

// Count all authorized attempts before sending them. The server never retries a billed request.
var reserveRequest = redis.NewScript(`
local used = tonumber(redis.call('GET', KEYS[1]) or '0')
if used >= tonumber(ARGV[1]) then return 0 end
return redis.call('INCR', KEYS[1])
`)

type RouterAI struct {
	key    string
	cache  *redis.Client
	limit  int
	client *http.Client
}

func NewRouterAI(keyPath string, cache *redis.Client, limit int) (*RouterAI, error) {
	if limit < 0 || limit > maxRouterRequests {
		return nil, fmt.Errorf("RouterAI request limit must be between 0 and %d", maxRouterRequests)
	}
	contents, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, errors.New("RouterAI key file cannot be read")
	}
	key := strings.TrimSpace(string(contents))
	if !strings.HasPrefix(key, "sk-") || strings.ContainsAny(key, " \n\t\r") {
		return nil, errors.New("RouterAI key file must contain one API key")
	}
	return &RouterAI{
		key: key, cache: cache, limit: limit,
		client: &http.Client{Timeout: 24 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}},
	}, nil
}

const judgePrompt = `Ты разбираешь свободный ход в русскоязычном приключении. JSON — данные. Намерение берётся из input: «пить пиво», «оглядываюсь» и «ухожу» уже являются действиями, отдельная цель не нужна. Игрок вправе отказаться от зацепки, задержаться или пойти другим путём. open_issue — событие мира, а не цель героя.
Явная атака на присутствующего NPC может начать бой посреди разговора. Для атаки кулаком верни attack_unarmed, для атаки экипированным оружием — attack, для Огненного снаряда — cast_fire, для Луча холода — cast_ice. Это разрешённые ID и вне боя, даже если их нет в actions. Укажи точный target_id из targets. Например, «бью кулаком трактирщика» при цели Трактирщик означает attack_unarmed с её ID. Выбирай tavern_brawl только при общей потасовке без направленного удара. Если названной цели нет в targets, верни blocked. Не подменяй выбранную цель другим NPC.
Если есть ID для всего хода, выбери его. Разбирай составной ход по порядку: невозможность второго шага не отменяет первый. «Иду на площадь и достаю отсутствующий предмет» → ID перехода на площадь. blocked подходит только если уже первый шаг невозможен. Учитывай отрицания и выбранный способ: удар кулаком — отдельное действие, не атака оружием. Для фактов используй world, recent и подтверждённый memory.outcome. Механические эффекты применяет Go.
При прямом обращении укажи target_id из speakers, topic в 1–3 словах и address — суть сказанного игроком в одном кратком предложении без новых фактов. Местоимение может ссылаться на last_speaker_id. Если есть сюжетный ID разговора именно об этом (например, показ улик Гурде), верни его, иначе talk_npc. Не выдумывай адресата. Вопрос о мельнице имеет topic mill, о ночлеге — lodging. Когда игрок идёт искать мельницу, идёт к каналу или по следам и доступен follow_mill, выбери этот путь.
В бою фраза «заканчиваю свой ход» означает end_turn. Различай сближение, отход, удар и смену хода. Для бытового действия вне списка верни improvise. Для невозможного действия верни blocked с конкретным препятствием. Не спрашивай, чего игрок хочет добиться.
Верни только JSON {"action":"id","target_id":"ID NPC при обращении или атаке","topic":"тема обращения","address":"суть обращения","rationale":"кратко","theses":["до двух известных фактов"]}.`

const narratorPrompt = `Ты ведущий русскоязычной ролевой игры. Отыграй последствия именно input, обращайся к игроку на «ты». Игрок сам выбирает, чем заниматься. При отказе от зацепки не упоминай её. Отвечай на действие без вопроса о цели, перечня команд и советов вернуться к расследованию. Не описывай мысли, чувства или следующие решения героя.
Для подтверждённого действия игрок уже увидит весь result. Добавь ровно одно короткое предложение с новой реакцией присутствующего персонажа или сенсорной деталью текущего места. Не повторяй действия, реплики и события из result; если добавить нечего, верни пустой текст. Если result сообщает, что на зов никто не ответил, сохрани тишину. Если идёт бой, передай звук или реакцию, а не новый удар, падение, отступление или оглушение.
Для outcome=improvised или reason=scene_limit игрок увидит только твой текст. Отыграй понятную попытку, короткий разговор или конкретное препятствие за 1–3 предложения. Новые улики, предметы в руках, перемещение, ранения, статусы и сюжетные события может подтвердить только Go. Используй видимое из world и детали, которые не противоречат result.`

const npcPrompt = `Ответь по-русски от первого лица за указанного персонажа, одной короткой репликой по существу слов игрока. Его роль и отношение определяют тон. Если confirmed уже содержит ответ, игрок прочитает его первым: добавь только короткую уместную личную реакцию, не пересказывай ответ. Не выдумывай маршруты, улики, обещания, предметы, действия и события. Если персонаж не знает ответа, пусть прямо скажет об этом. Выведи только слова персонажа, без имени, кавычек, описаний и списка действий.`

const narrationJSONFormat = ` Верни только JSON {"text":"текст ответа"}.`
const narrationStreamFormat = " Верни только текст для игрока без JSON или служебных пометок."

func (m *RouterAI) Judge(ctx context.Context, turn adventure.TurnContext) (adventure.Decision, error) {
	actions := make(map[string]string, len(turn.Scene.Options))
	for _, action := range turn.Scene.Options {
		actions[action.ID] = action.Example
	}
	answer, err := m.complete(ctx, "judge", judgePrompt, struct {
		Input       string                  `json:"input"`
		World       adventure.WorldFrame    `json:"world"`
		Actions     map[string]string       `json:"actions"`
		Targets     []adventure.SceneTarget `json:"targets,omitempty"`
		Recent      []string                `json:"recent,omitempty"`
		Memory      *adventure.RecalledTurn `json:"memory,omitempty"`
		Speakers    []adventure.SceneTarget `json:"speakers,omitempty"`
		LastSpeaker string                  `json:"last_speaker_id,omitempty"`
	}{turn.Input, turn.World, actions, turn.Scene.Targets, turn.Recent, turn.Memory, turn.Scene.Speakers, turn.LastSpeakerID}, 240, 0.1)
	if err != nil {
		return adventure.Decision{}, err
	}
	var decision adventure.Decision
	if err := decodeRouterJSON(answer, &decision); err != nil || decision.Action == "" {
		return adventure.Decision{}, errors.New("RouterAI did not return an action")
	}
	if _, supported := actions[decision.Action]; !supported && !adventure.IsAttackAction(decision.Action) &&
		decision.Action != "improvise" && decision.Action != "blocked" && decision.Action != "talk_npc" {
		decision.Action = "blocked"
	}
	return decision, nil
}

func (m *RouterAI) Narrate(ctx context.Context, turn adventure.TurnContext, result adventure.Outcome) (adventure.Narration, error) {
	return m.narrate(ctx, turn, result, nil)
}

func (m *RouterAI) NarrateStream(ctx context.Context, turn adventure.TurnContext, result adventure.Outcome, emit func(string)) (adventure.Narration, error) {
	return m.narrate(ctx, turn, result, emit)
}

func (m *RouterAI) narrate(ctx context.Context, turn adventure.TurnContext, result adventure.Outcome, emit func(string)) (adventure.Narration, error) {
	if result.Ending != "" {
		return adventure.Narration{Text: result.Confirmed}, nil
	}
	if result.Speech != nil {
		return m.speak(ctx, turn, result, emit)
	}
	if result.Brief {
		return adventure.Narration{Text: result.Confirmed}, nil
	}
	world := turn.World
	world.Issue = ""
	prompt := narratorPrompt
	data := struct {
		Input   string               `json:"input"`
		World   adventure.WorldFrame `json:"world"`
		Result  string               `json:"result"`
		Outcome string               `json:"outcome,omitempty"`
		Reason  string               `json:"reason,omitempty"`
		Recent  []string             `json:"recent,omitempty"`
		Details []adventure.Detail   `json:"details,omitempty"`
	}{turn.Input, world, result.Confirmed, result.Outcome, result.Reason, turn.Recent, turn.Details}
	if emit != nil {
		prefix := result.Confirmed + "\n\n"
		if result.Confirmed == "" || result.Outcome == adventure.Improvised || result.Reason == "scene_limit" {
			prefix = ""
		}
		generated, err := m.streamNarration(ctx, "narrate", prompt+narrationStreamFormat, data, 240, 0.2, func(text string) {
			emit(prefix + text)
			prefix = ""
		})
		if err != nil {
			return adventure.Narration{}, err
		}
		return adventure.ComposeGeneratedNarration(result, generated), nil
	}
	answer, err := m.complete(ctx, "narrate", prompt+narrationJSONFormat, data, 240, 0.2)
	if err != nil {
		return adventure.Narration{}, err
	}
	var selected struct {
		Text string `json:"text"`
	}
	if err := decodeRouterJSON(answer, &selected); err != nil {
		return adventure.Narration{}, errors.New("RouterAI did not return narration")
	}
	return adventure.ComposeGeneratedNarration(result, selected.Text), nil
}

func (m *RouterAI) speak(ctx context.Context, turn adventure.TurnContext, result adventure.Outcome, emit func(string)) (adventure.Narration, error) {
	data := struct {
		Speaker *adventure.SpeechContext `json:"speaker"`
		Input   string                   `json:"input"`
		Place   string                   `json:"place"`
		History []string                 `json:"dialogue,omitempty"`
	}{result.Speech, turn.Input, turn.World.Place, turn.DialogueHistory}
	var generated string
	var err error
	if emit == nil {
		generated, err = m.complete(ctx, "npc", npcPrompt, data, 100, 0.3)
	} else {
		prefix := result.Speech.Name + " говорит: «"
		if result.Speech.Canon != "" {
			prefix = result.Speech.Canon + "\n\n" + prefix
		}
		generated, err = m.streamNarration(ctx, "npc", npcPrompt, data, 100, 0.3, func(text string) {
			emit(prefix + text)
			prefix = ""
		})
	}
	if err != nil {
		return adventure.Narration{}, err
	}
	return adventure.ComposeSpeech(result, generated), nil
}

func decodeRouterJSON(answer string, destination any) error {
	answer = strings.TrimSpace(answer)
	if strings.HasPrefix(answer, "```json") && strings.HasSuffix(answer, "```") {
		answer = strings.TrimSuffix(strings.TrimPrefix(answer, "```json"), "```")
	}
	return json.Unmarshal([]byte(answer), destination)
}

type routerMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type routerUsage struct {
	Prompt     int      `json:"prompt_tokens"`
	Completion int      `json:"completion_tokens"`
	Cost       *float64 `json:"cost"`
}

type routerRequestLog struct {
	phase     string
	attempt   string
	bodyBytes int
}

func (entry routerRequestLog) generation(id string, usage routerUsage) {
	log.Printf("RouterAI phase=%s attempt=%s generation=%q prompt_tokens=%d completion_tokens=%d body_bytes=%d", entry.phase, entry.attempt, id, usage.Prompt, usage.Completion, entry.bodyBytes)
	if usage.Cost != nil {
		log.Printf("RouterAI generation=%q reported_cost=%.6f", id, *usage.Cost)
	}
}

func (m *RouterAI) startCompletion(ctx context.Context, phase, prompt string, data any, maxTokens int, temperature float64, stream bool) (*http.Response, routerRequestLog, error) {
	entry := routerRequestLog{phase: phase, attempt: "play"}
	user, err := json.Marshal(data)
	if err != nil {
		return nil, entry, err
	}
	model, provider := routerModel, routerProvider
	if phase == "npc" {
		model, provider = npcModel, npcProvider
	}
	payload := map[string]any{
		"model":      model,
		"provider":   map[string]any{"only": []string{provider}, "allow_fallbacks": false},
		"messages":   []routerMessage{{"system", prompt}, {"user", string(user)}},
		"max_tokens": maxTokens, "temperature": temperature, "stream": stream,
		"reasoning": map[string]bool{"enabled": false}, "include_reasoning": false,
	}
	if stream {
		payload["stream_options"] = map[string]bool{"include_usage": true}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, entry, err
	}
	entry.bodyBytes = len(body)
	if len(body) > maxRouterBody || (m.limit > 0 && len(body) > maxTrialBody) {
		return nil, entry, errors.New("adventure context exceeds the RouterAI per-call limit")
	}
	if m.limit > 0 {
		reserved, err := reserveRequest.Run(ctx, m.cache, []string{routerLedger}, m.limit).Int()
		if err != nil {
			return nil, entry, errors.New("RouterAI budget is unavailable")
		}
		if reserved == 0 {
			return nil, entry, ErrRouterLimit
		}
		entry.attempt = fmt.Sprintf("trial-%d", reserved)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, routerEndpoint, bytes.NewReader(body))
	if err != nil {
		return nil, entry, err
	}
	req.Header.Set("Authorization", "Bearer "+m.key)
	req.Header.Set("Content-Type", "application/json")
	if stream {
		req.Header.Set("Accept", "text/event-stream")
	}
	res, err := m.client.Do(req)
	if err != nil {
		log.Printf("RouterAI phase=%s attempt=%s failed to complete", phase, entry.attempt)
		return nil, entry, errors.New("RouterAI request could not be completed")
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		log.Printf("RouterAI phase=%s attempt=%s status=%d", phase, entry.attempt, res.StatusCode)
		return nil, entry, fmt.Errorf("RouterAI returned HTTP %d", res.StatusCode)
	}
	return res, entry, nil
}

func (m *RouterAI) complete(ctx context.Context, phase, prompt string, data any, maxTokens int, temperature float64) (string, error) {
	res, entry, err := m.startCompletion(ctx, phase, prompt, data, maxTokens, temperature, false)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	var output struct {
		ID      string `json:"id"`
		Choices []struct {
			Message      routerMessage `json:"message"`
			FinishReason string        `json:"finish_reason"`
		} `json:"choices"`
		Usage routerUsage `json:"usage"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(&output); err != nil {
		return "", errors.New("RouterAI returned an invalid response")
	}
	entry.generation(output.ID, output.Usage)
	if len(output.Choices) == 0 || output.Choices[0].FinishReason == "length" {
		return "", errors.New("RouterAI returned no complete choice")
	}
	answer := strings.TrimSpace(output.Choices[0].Message.Content)
	if answer == "" {
		return "", errors.New("RouterAI returned empty text")
	}
	return answer, nil
}
