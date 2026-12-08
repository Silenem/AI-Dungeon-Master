package llm

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

func (m *RouterAI) streamNarration(ctx context.Context, phase, prompt string, data any, maxTokens int, temperature float64, emit func(string)) (string, error) {
	res, entry, err := m.startCompletion(ctx, phase, prompt, data, maxTokens, temperature, true)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	text, id, usage, err := readRouterNarration(res.Body, emit)
	if id != "" {
		entry.generation(id, usage)
	}
	return text, err
}

func readRouterNarration(body io.Reader, emit func(string)) (string, string, routerUsage, error) {
	scanner := bufio.NewScanner(io.LimitReader(body, 256*1024))
	var text strings.Builder
	var id string
	var usage routerUsage
	var finished bool
	var characters int
	for scanner.Scan() {
		payload, ok := strings.CutPrefix(scanner.Text(), "data:")
		if !ok {
			continue
		}
		payload = strings.TrimSpace(payload)
		if payload == "[DONE]" {
			return text.String(), id, usage, nil
		}
		var part struct {
			ID      string          `json:"id"`
			Usage   *routerUsage    `json:"usage"`
			Error   json.RawMessage `json:"error"`
			Choices []struct {
				FinishReason string `json:"finish_reason"`
				Delta        struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
		}
		if err := json.Unmarshal([]byte(payload), &part); err != nil {
			return "", id, usage, errors.New("RouterAI returned an invalid event")
		}
		if part.ID != "" {
			id = part.ID
		}
		if part.Usage != nil {
			usage = *part.Usage
		}
		if part.Error != nil && string(part.Error) != "null" {
			return "", id, usage, errors.New("RouterAI returned a streaming error")
		}
		if len(part.Choices) == 0 {
			continue
		}
		choice := part.Choices[0]
		if choice.FinishReason == "length" {
			return "", id, usage, errors.New("RouterAI truncated narration")
		}
		finished = finished || choice.FinishReason != ""
		chunk := choice.Delta.Content
		if text.Len() == 0 {
			chunk = strings.TrimLeftFunc(chunk, unicode.IsSpace)
		}
		characters += utf8.RuneCountInString(chunk)
		if characters > 900 || strings.ContainsFunc(chunk, func(r rune) bool { return r != '\n' && unicode.IsControl(r) }) {
			return "", id, usage, errors.New("RouterAI returned invalid narration")
		}
		if chunk != "" {
			text.WriteString(chunk)
			emit(chunk)
		}
	}
	if err := scanner.Err(); err != nil {
		return "", id, usage, err
	}
	if !finished {
		return "", id, usage, errors.New("RouterAI narration ended without a final event")
	}
	return text.String(), id, usage, nil
}
