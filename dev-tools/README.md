# Консольный ИИ-Мастер

CLI запускает пробное приключение с редактируемым персонажем. Нужны Go 1.25+ и доступ к выбранной модели. Фронтенд, Go-бэкенд игры, Docker и базы для этого запуска не требуются.

## Запуск

Из корня репозитория в PowerShell:

```powershell
cd dev-tools
Copy-Item .env.example .env
go run . -mode local
```

На Linux и macOS используйте `cp .env.example .env`. CLI читает `.env` в текущем каталоге. Параметр `-env` позволяет указать другой файл, а переменные окружения имеют приоритет над файлом. Настоящие ключи храните в `.env` или передавайте через окружение.

Готовую Windows-сборку можно запустить командой `.\bin\aidm-cli.exe -mode local` из каталога `dev-tools`. Для запуска собранного файла Go не нужен.

### Своя модель

- **Ollama** — запустите Ollama и загрузите модель командой `ollama pull qwen3:4b`. В примере уже стоят `LLM_LOCAL_PROTOCOL=ollama`, `LLM_LOCAL_URL=http://127.0.0.1:11434/api/chat` и `LLM_LOCAL_MODEL=qwen3:4b`. Если другой модели нужен собственный режим рассуждений, оставьте `LLM_OLLAMA_THINK` пустым. [API Ollama](https://docs.ollama.com/api/chat)
- **vLLM, LM Studio или llama.cpp** — задайте `LLM_LOCAL_PROTOCOL=openai`, полный URL, например `http://127.0.0.1:8000/v1/chat/completions`, и идентификатор модели, который объявляет сервер. Для своего сервера с авторизацией заполните `LLM_LOCAL_API_KEY`. Удалённый сервер с ключом должен использовать HTTPS. [API vLLM](https://docs.vllm.ai/en/latest/serving/online_serving/openai_compatible_server/)

### Платный API

Укажите полный URL Chat Completions, имя модели и ключ в `LLM_API_URL`, `LLM_API_MODEL` и `LLM_API_KEY`. Запустите `go run . -mode api` или задайте `LLM_MODE=api`. Каждый игровой ход отправляет один запрос, включая карточку персонажа и последние ходы. Длину истории и ответа можно ограничить через `LLM_HISTORY_TURNS` и `LLM_MAX_OUTPUT_TOKENS`.

Пример для Yandex AI Studio с API-ключом сервисного аккаунта:

```dotenv
LLM_API_URL=https://ai.api.cloud.yandex.net/v1/chat/completions
LLM_API_MODEL=gpt://<идентификатор_каталога>/aliceai-llm-flash
LLM_API_KEY=
LLM_API_AUTH_SCHEME=Api-Key
LLM_CHAT_TOKEN_FIELD=max_completion_tokens
```

Подставьте идентификатор каталога и ключ. Для провайдера с Bearer-авторизацией используйте `LLM_API_AUTH_SCHEME=Bearer`. [Chat Completions Yandex AI Studio](https://aistudio.yandex.ru/ru/docs/ai-studio/api/Chat-Completions/createChatCompletion) · [Аутентификация](https://aistudio.yandex.ru/ru/docs/ai-studio/api-ref/authentication)

## Игра

Опишите действие обычным текстом, например «Поднимаю фонарь и осторожно заглядываю в сторожку». `/character` показывает карточку. `/set hp 7/10`, `/set dex 14` и `/set inventory кинжал, верёвка` обновляют её для следующего хода. `/help` выводит все команды, `/reset` начинает сцену заново с той же карточкой, `/exit` завершает сессию.

Это стенд для проверки повествования и контекста модели. Характеристики, здоровье и инвентарь меняются командами игрока. Ходы хранятся в памяти до выхода.
