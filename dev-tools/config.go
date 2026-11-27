package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type config struct {
	mode, protocol, model, key, authScheme, project string
	endpoint                                        string
	think                                           *bool
	tokenField                                      string
	maxTokens, historyTurns                         int
	timeout                                         time.Duration
}

func loadConfig(envPath, mode string) (config, error) {
	isDefaultFile := envPath == ""
	if isDefaultFile {
		envPath = ".env"
	}
	values, err := readEnv(envPath)
	if err != nil && !(isDefaultFile && errors.Is(err, os.ErrNotExist)) {
		return config{}, err
	}
	value := func(key string) string {
		if found, ok := os.LookupEnv(key); ok {
			return strings.TrimSpace(found)
		}
		return values[key]
	}
	if mode == "" {
		mode = fallback(value("LLM_MODE"), "local")
	}
	cfg := config{mode: mode, authScheme: "Bearer", protocol: "openai"}
	switch mode {
	case "api":
		cfg.endpoint = value("LLM_API_URL")
		cfg.model = value("LLM_API_MODEL")
		cfg.key = value("LLM_API_KEY")
		cfg.authScheme = fallback(value("LLM_API_AUTH_SCHEME"), "Bearer")
		cfg.project = value("LLM_API_PROJECT")
		if cfg.endpoint == "" || cfg.model == "" || cfg.key == "" {
			return config{}, errors.New("для режима api задайте LLM_API_URL, LLM_API_MODEL и LLM_API_KEY")
		}
		switch cfg.authScheme {
		case "Bearer", "Api-Key":
		default:
			return config{}, errors.New("LLM_API_AUTH_SCHEME должен быть Bearer или Api-Key")
		}
	case "local":
		cfg.protocol = fallback(value("LLM_LOCAL_PROTOCOL"), "ollama")
		cfg.endpoint = value("LLM_LOCAL_URL")
		cfg.model = value("LLM_LOCAL_MODEL")
		cfg.key = value("LLM_LOCAL_API_KEY")
		switch cfg.protocol {
		case "ollama":
			cfg.endpoint = fallback(cfg.endpoint, "http://127.0.0.1:11434/api/chat")
			cfg.model = fallback(cfg.model, "qwen3:4b")
			if setting := value("LLM_OLLAMA_THINK"); setting != "" {
				think, err := strconv.ParseBool(setting)
				if err != nil {
					return config{}, errors.New("LLM_OLLAMA_THINK должен быть true, false или пустым")
				}
				cfg.think = &think
			}
		case "openai":
			if cfg.endpoint == "" || cfg.model == "" {
				return config{}, errors.New("для совместимого локального сервера задайте LLM_LOCAL_URL и LLM_LOCAL_MODEL")
			}
		default:
			return config{}, errors.New("LLM_LOCAL_PROTOCOL должен быть ollama или openai")
		}
	default:
		return config{}, errors.New("режим должен быть local или api")
	}
	if err := validateEndpoint(cfg); err != nil {
		return config{}, err
	}
	cfg.tokenField = fallback(value("LLM_CHAT_TOKEN_FIELD"), "max_tokens")
	if cfg.protocol == "openai" && cfg.tokenField != "max_tokens" && cfg.tokenField != "max_completion_tokens" {
		return config{}, errors.New("LLM_CHAT_TOKEN_FIELD должен быть max_tokens или max_completion_tokens")
	}
	cfg.maxTokens, err = number(value, "LLM_MAX_OUTPUT_TOKENS", 512, 0, 1_000_000)
	if err != nil {
		return config{}, err
	}
	cfg.historyTurns, err = number(value, "LLM_HISTORY_TURNS", 10, 0, 100)
	if err != nil {
		return config{}, err
	}
	seconds, err := number(value, "LLM_TIMEOUT_SECONDS", 120, 1, 3600)
	if err != nil {
		return config{}, err
	}
	cfg.timeout = time.Duration(seconds) * time.Second
	return cfg, nil
}

func validateEndpoint(cfg config) error {
	endpoint, err := url.Parse(cfg.endpoint)
	if err != nil || (endpoint.Scheme != "https" && endpoint.Scheme != "http") ||
		endpoint.Hostname() == "" || endpoint.User != nil || endpoint.Fragment != "" ||
		endpoint.Path == "" || endpoint.Path == "/" {
		return errors.New("укажите полный URL эндпоинта HTTP(S) без логина, пароля и фрагмента")
	}
	host := endpoint.Hostname()
	loopback := strings.EqualFold(host, "localhost") || net.ParseIP(host).IsLoopback()
	if endpoint.Scheme == "http" && (cfg.mode == "api" || cfg.key != "") && !loopback {
		return errors.New("для облачного API и удалённого сервера с ключом требуется HTTPS")
	}
	return nil
}

func readEnv(path string) (map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	values := make(map[string]string)
	lines := bufio.NewScanner(file)
	for lineNumber := 1; lines.Scan(); lineNumber++ {
		line := strings.TrimSpace(strings.TrimPrefix(lines.Text(), "\ufeff"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if !ok || key == "" || strings.ContainsAny(key, " \t") {
			return nil, fmt.Errorf("%s, строка %d: ожидается ИМЯ=значение", path, lineNumber)
		}
		if len(value) > 0 && (value[0] == '"' || value[0] == '\'') {
			if len(value) < 2 || value[len(value)-1] != value[0] {
				return nil, fmt.Errorf("%s, строка %d: незакрытая кавычка", path, lineNumber)
			}
			value = value[1 : len(value)-1]
		}
		values[key] = value
	}
	return values, lines.Err()
}

func fallback(value, defaultValue string) string {
	if value == "" {
		return defaultValue
	}
	return value
}

func number(value func(string) string, key string, defaultValue, minValue, maxValue int) (int, error) {
	raw := value(key)
	if raw == "" {
		return defaultValue, nil
	}
	result, err := strconv.Atoi(raw)
	if err != nil || result < minValue || result > maxValue {
		return 0, fmt.Errorf("%s: укажите целое число от %d до %d", key, minValue, maxValue)
	}
	return result, nil
}
