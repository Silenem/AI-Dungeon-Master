package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type modelClient struct {
	config
	httpClient *http.Client
}

func newModelClient(cfg config) modelClient {
	return modelClient{
		config: cfg,
		httpClient: &http.Client{
			Timeout: cfg.timeout,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (c modelClient) chat(ctx context.Context, messages []message) (string, error) {
	requestBody := map[string]any{
		"model": c.model, "messages": messages, "stream": false,
	}
	if c.protocol == "ollama" {
		if c.think != nil {
			requestBody["think"] = *c.think
		}
		if c.maxTokens > 0 {
			requestBody["options"] = map[string]int{"num_predict": c.maxTokens}
		}
	} else if c.maxTokens > 0 {
		requestBody[c.tokenField] = c.maxTokens
	}
	data, err := json.Marshal(requestBody)
	if err != nil {
		return "", err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(data))
	if err != nil {
		return "", errors.New("не удалось сформировать запрос к модели")
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	if c.key != "" {
		request.Header.Set("Authorization", c.authScheme+" "+c.key)
	}
	if c.project != "" {
		request.Header.Set("OpenAI-Project", c.project)
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return "", fmt.Errorf("модель не ответила за %s. При необходимости увеличьте LLM_TIMEOUT_SECONDS", c.timeout)
		}
		return "", errors.New("не удалось подключиться к модели. Проверьте адрес и доступность сервера")
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", responseError(response.StatusCode)
	}

	const maxResponseBytes = 2 << 20
	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if errors.Is(err, context.DeadlineExceeded) {
		return "", fmt.Errorf("ответ модели не был получен целиком за %s", c.timeout)
	}
	if err != nil {
		return "", errors.New("не удалось прочитать ответ модели")
	}
	if len(body) > maxResponseBytes {
		return "", errors.New("ответ модели превышает 2 МиБ")
	}
	var completion struct {
		Message message `json:"message"`
		Choices []struct {
			Message message `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(body, &completion); err != nil {
		return "", errors.New("сервер вернул неожиданный формат. Проверьте протокол и URL")
	}
	reply := completion.Message.Content
	if c.protocol != "ollama" {
		reply = ""
		if len(completion.Choices) > 0 {
			reply = completion.Choices[0].Message.Content
		}
	}
	reply = strings.TrimSpace(terminalText(reply))
	if reply == "" {
		return "", errors.New("модель вернула пустой текст. Проверьте модель и лимит токенов")
	}
	return reply, nil
}

func responseError(status int) error {
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden:
		return fmt.Errorf("сервер вернул HTTP %d. Проверьте ключ и права доступа", status)
	case http.StatusNotFound:
		return errors.New("сервер вернул HTTP 404. Проверьте URL и имя модели")
	case http.StatusTooManyRequests:
		return errors.New("сервер вернул HTTP 429. Проверьте квоту или повторите позже")
	default:
		return fmt.Errorf("сервер модели вернул HTTP %d", status)
	}
}
