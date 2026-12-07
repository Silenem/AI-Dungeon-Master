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
	routerModel       = "qwen/qwen3.5-27b"
	routerProvider    = "alibaba"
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
Для осмысленного бытового действия или разговора вне списка верни improvise. Для невозможного действия верни blocked и назови конкретное препятствие в rationale. Если деталей мало, выбери самое естественное обратимое прочтение. Не спрашивай, чего игрок хочет добиться, и не возвращай его к заданию.
Верни только JSON {"action":"id или improvise или blocked","target_id":"ID NPC для атаки, иначе пустая строка","rationale":"кратко","theses":["до двух уже известных фактов либо пустой список"]}.`

const narratorPrompt = `Ты ведущий русскоязычной ролевой игры. Отыграй последствия именно input, обращайся к игроку на «ты». Игрок сам выбирает, чем заниматься. При отказе от зацепки не упоминай её. Отвечай на действие без вопроса о цели, перечня команд и советов вернуться к расследованию. Не описывай мысли, чувства или следующие решения героя.
Для подтверждённого действия игрок уже увидит весь result. Добавь ровно одно короткое предложение с новой реакцией присутствующего персонажа или сенсорной деталью текущего места. Не повторяй действия, реплики и события из result; если добавить нечего, верни пустой текст. Если result сообщает, что на зов никто не ответил, сохрани тишину. Если идёт бой, передай звук или реакцию, а не новый удар, падение, отступление или оглушение.
Для outcome=improvised или reason=scene_limit игрок увидит только твой текст. Отыграй понятную попытку, короткий разговор или конкретное препятствие за 1–3 предложения. Новые улики, предметы в руках, перемещение, ранения, статусы и сюжетные события может подтвердить только Go. Используй видимое из world и детали, которые не противоречат result. Верни только JSON {"text":"текст ответа"}.`

const atmospherePrompt = `Ты добавляешь одну короткую атмосферную фразу к русскоязычному приключению. result уже показан: не повторяй его. Опиши только звук, свет, погоду или другое ощущение, уместное в текущем месте. Все действия людей и противников, итоги удара, реплики, улики и перемещения уже решены движком. Если фраза ничего не добавляет, верни пустой текст. Верни только JSON {"text":"фраза"}.`

func (m *RouterAI) Judge(ctx context.Context, turn adventure.TurnContext) (adventure.Decision, error) {
	actions := make(map[string]string, len(turn.Scene.Options))
	for _, action := range turn.Scene.Options {
		actions[action.ID] = action.Example
	}
	answer, err := m.complete(ctx, "judge", judgePrompt, struct {
		Input   string                  `json:"input"`
		World   adventure.WorldFrame    `json:"world"`
		Actions map[string]string       `json:"actions"`
		Targets []adventure.SceneTarget `json:"targets,omitempty"`
		Recent  []string                `json:"recent,omitempty"`
		Memory  *adventure.RecalledTurn `json:"memory,omitempty"`
	}{turn.Input, turn.World, actions, turn.Scene.Targets, turn.Recent, turn.Memory}, 240, 0.1)
	if err != nil {
		return adventure.Decision{}, err
	}
	var decision adventure.Decision
	if err := decodeRouterJSON(answer, &decision); err != nil || decision.Action == "" {
		return adventure.Decision{}, errors.New("RouterAI did not return an action")
	}
	if _, supported := actions[decision.Action]; !supported && !adventure.IsAttackAction(decision.Action) &&
		decision.Action != "improvise" && decision.Action != "blocked" {
		decision.Action = "blocked"
	}
	return decision, nil
}

func (m *RouterAI) Narrate(ctx context.Context, turn adventure.TurnContext, result adventure.Outcome) (adventure.Narration, error) {
	if result.Ending != "" {
		return adventure.Narration{Text: result.Confirmed}, nil
	}
	world := turn.World
	world.Issue = ""
	prompt := narratorPrompt
	if result.Status == "resolved" && result.Outcome != adventure.Improvised &&
		(result.Outcome == "combat_started" || turn.Scene.Opponent != "" || turn.Scene.Title != world.Place) {
		prompt = atmospherePrompt
		world = adventure.WorldFrame{Place: world.Place, View: world.View}
	}
	answer, err := m.complete(ctx, "narrate", prompt, struct {
		Input   string               `json:"input"`
		World   adventure.WorldFrame `json:"world"`
		Result  string               `json:"result"`
		Outcome string               `json:"outcome,omitempty"`
		Reason  string               `json:"reason,omitempty"`
		Recent  []string             `json:"recent,omitempty"`
		Details []adventure.Detail   `json:"details,omitempty"`
	}{turn.Input, world, result.Confirmed, result.Outcome, result.Reason, turn.Recent, turn.Details}, 240, 0.2)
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

func decodeRouterJSON(answer string, destination any) error {
	answer = strings.TrimSpace(answer)
	if strings.HasPrefix(answer, "```json") && strings.HasSuffix(answer, "```") {
		answer = strings.TrimSuffix(strings.TrimPrefix(answer, "```json"), "```")
	}
	return json.Unmarshal([]byte(answer), destination)
}

func (m *RouterAI) complete(ctx context.Context, phase, prompt string, data any, maxTokens int, temperature float64) (string, error) {
	user, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	type message struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	body, err := json.Marshal(map[string]any{
		"model":      routerModel,
		"provider":   map[string]any{"only": []string{routerProvider}, "allow_fallbacks": false},
		"messages":   []message{{"system", prompt}, {"user", string(user)}},
		"max_tokens": maxTokens, "temperature": temperature, "stream": false,
		"reasoning": map[string]bool{"enabled": false}, "include_reasoning": false,
	})
	if err != nil {
		return "", err
	}
	if len(body) > maxRouterBody || (m.limit > 0 && len(body) > maxTrialBody) {
		return "", errors.New("adventure context exceeds the RouterAI per-call limit")
	}
	attempt := "play"
	if m.limit > 0 {
		reserved, err := reserveRequest.Run(ctx, m.cache, []string{routerLedger}, m.limit).Int()
		if err != nil {
			return "", errors.New("RouterAI budget is unavailable")
		}
		if reserved == 0 {
			return "", ErrRouterLimit
		}
		attempt = fmt.Sprintf("trial-%d", reserved)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, routerEndpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+m.key)
	req.Header.Set("Content-Type", "application/json")
	res, err := m.client.Do(req)
	if err != nil {
		log.Printf("RouterAI phase=%s attempt=%s failed to complete", phase, attempt)
		return "", errors.New("RouterAI request could not be completed")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		log.Printf("RouterAI phase=%s attempt=%s status=%d", phase, attempt, res.StatusCode)
		return "", fmt.Errorf("RouterAI returned HTTP %d", res.StatusCode)
	}
	var output struct {
		ID      string `json:"id"`
		Choices []struct {
			Message      message `json:"message"`
			FinishReason string  `json:"finish_reason"`
		} `json:"choices"`
		Usage struct {
			Prompt     int      `json:"prompt_tokens"`
			Completion int      `json:"completion_tokens"`
			Cost       *float64 `json:"cost"`
		} `json:"usage"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(&output); err != nil {
		return "", errors.New("RouterAI returned an invalid response")
	}
	log.Printf("RouterAI phase=%s attempt=%s generation=%q prompt_tokens=%d completion_tokens=%d body_bytes=%d", phase, attempt, output.ID, output.Usage.Prompt, output.Usage.Completion, len(body))
	if output.Usage.Cost != nil {
		log.Printf("RouterAI generation=%q reported_cost=%.6f", output.ID, *output.Usage.Cost)
	}
	if len(output.Choices) == 0 || output.Choices[0].FinishReason == "length" {
		return "", errors.New("RouterAI returned no complete choice")
	}
	answer := strings.TrimSpace(output.Choices[0].Message.Content)
	if answer == "" {
		return "", errors.New("RouterAI returned empty text")
	}
	return answer, nil
}
