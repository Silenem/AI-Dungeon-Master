package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Silenem/AI-Dungeon-Master/backend/DataBase/postgres"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/llm"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/storage/elastic"
	sessionredis "github.com/Silenem/AI-Dungeon-Master/backend/internal/storage/redis"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/worker"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	databaseURL := os.Getenv("POSTGRES_URL")
	redisURL := os.Getenv("REDIS_URL")
	searchURL := strings.TrimRight(os.Getenv("ELASTICSEARCH_URL"), "/")
	if databaseURL == "" || redisURL == "" || searchURL == "" {
		return errors.New("POSTGRES_URL, REDIS_URL and ELASTICSEARCH_URL are required")
	}

	db, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		return errors.New("invalid PostgreSQL configuration")
	}
	defer db.Close()

	redisOptions, err := redis.ParseURL(redisURL)
	if err != nil {
		return errors.New("invalid Redis configuration")
	}
	cache := redis.NewClient(redisOptions)
	defer cache.Close()

	app := &accountAPI{db: db, cache: cache, secureCookie: os.Getenv("COOKIE_SECURE") != "false"}
	store := postgres.FromPool(db)
	memory, err := elastic.NewElasticStore([]string{searchURL})
	if err != nil {
		return errors.New("invalid Elasticsearch configuration")
	}
	adventures := &adventureAPI{accounts: app, db: store, cache: sessionredis.NewAdventureStore(cache), memory: memory}
	switch os.Getenv("AIDM_MASTER_MODE") {
	case "", "scripted":
	case "routerai", "routerai-trial":
		limit := 0
		if os.Getenv("AIDM_MASTER_MODE") == "routerai-trial" {
			limit, err = strconv.Atoi(os.Getenv("AIDM_ROUTERAI_REQUEST_LIMIT"))
			if err != nil || limit < 1 {
				return errors.New("RouterAI trial requires a positive request limit")
			}
			adventures.paidUser, err = uuid.Parse(os.Getenv("AIDM_ROUTERAI_TEST_USER"))
			if err != nil || adventures.paidUser == uuid.Nil {
				return errors.New("RouterAI trial requires a designated test user")
			}
		}
		adventures.router, err = llm.NewRouterAI(os.Getenv("AIDM_ROUTERAI_KEY_PATH"), cache, limit)
		if err != nil {
			return err
		}
	default:
		return errors.New("unsupported AIDM_MASTER_MODE")
	}
	background, stop := context.WithCancel(context.Background())
	defer stop()
	go adventures.runAutosave(background)
	go worker.NewIndexerWorker(store, memory).Run(background)
	gameData := &gameDataAPI{accounts: app, store: store, adventures: adventures}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/auth/register", app.register)
	mux.HandleFunc("POST /api/auth/login", app.login)
	mux.HandleFunc("DELETE /api/auth/session", app.logout)
	mux.HandleFunc("GET /api/me", app.profile)
	mux.HandleFunc("PATCH /api/me", app.updateProfile)
	mux.HandleFunc("GET /api/classes", gameData.classes)
	mux.HandleFunc("GET /api/characters", gameData.characters)
	mux.HandleFunc("POST /api/characters", gameData.createCharacter)
	mux.HandleFunc("GET /api/characters/{id}", gameData.character)
	mux.HandleFunc("GET /api/scenarios", adventures.scenarios)
	mux.HandleFunc("GET /api/sessions", gameData.sessions)
	mux.HandleFunc("POST /api/sessions", adventures.start)
	mux.HandleFunc("GET /api/sessions/{id}", gameData.session)
	mux.HandleFunc("POST /api/sessions/{id}/turns", adventures.turn)
	mux.HandleFunc("POST /api/sessions/{id}/save", adventures.save)
	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, searchURL+"/_cluster/health", nil)
		searchReady := false
		if err == nil {
			res, err := http.DefaultClient.Do(req)
			if err == nil {
				res.Body.Close()
				searchReady = res.StatusCode == http.StatusOK
			}
		}
		var schemaReady bool
		dbErr := db.QueryRow(ctx, `SELECT to_regclass('public.users') IS NOT NULL AND to_regclass('public.scenarios') IS NOT NULL AND EXISTS (
			SELECT 1 FROM information_schema.columns
			WHERE table_schema = 'public' AND table_name = 'characters' AND column_name = 'backstory'
		)`).Scan(&schemaReady)
		storage := map[string]bool{
			"postgres":      dbErr == nil && schemaReady,
			"redis":         cache.Ping(ctx).Err() == nil,
			"elasticsearch": searchReady,
		}
		status := http.StatusOK
		for _, ready := range storage {
			if !ready {
				status = http.StatusServiceUnavailable
			}
		}
		writeJSON(w, status, storage)
	})

	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      72 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("Go API listening on %s", server.Addr)
	return server.ListenAndServe()
}
