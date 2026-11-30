package worker

import (
	"context"
	"fmt"
	"log"
	"time"

	stored "github.com/Silenem/AI-Dungeon-Master/backend/DataBase"
	"github.com/Silenem/AI-Dungeon-Master/backend/DataBase/postgres"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/storage/elastic"
	"github.com/google/uuid"
)

type OutboxRepository interface {
	FetchPendingOutbox(ctx context.Context, limit int) ([]stored.MemoryOutboxEntry, error)
	GetSessionByID(ctx context.Context, id uuid.UUID) (*stored.Session, error)
	MarkOutboxProcessed(ctx context.Context, sessionID uuid.UUID, turnNo int64) error
}

var _ OutboxRepository = (*postgres.Storage)(nil)

// IndexerWorker — фоновый воркер индексации памяти.
type IndexerWorker struct {
	outbox  OutboxRepository
	esStore elastic.SearchStore
}

func NewIndexerWorker(outbox OutboxRepository, esStore elastic.SearchStore) *IndexerWorker {
	return &IndexerWorker{
		outbox:  outbox,
		esStore: esStore,
	}
}

// Run — запуск воркера в горутине.
func (w *IndexerWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("Indexer worker stopped")
			return
		case <-ticker.C:
			w.processBatch(ctx)
		}
	}
}

func (w *IndexerWorker) processBatch(ctx context.Context) {
	tasks, err := w.outbox.FetchPendingOutbox(ctx, 10)
	if err != nil {
		log.Printf("Failed to fetch outbox: %v", err)
		return
	}

	for _, task := range tasks {
		turn := task.Payload
		if turn.Narration == nil {
			continue
		}

		session, err := w.outbox.GetSessionByID(ctx, task.SessionID)
		if err != nil {
			log.Printf("Failed to load session %s for memory: %v", task.SessionID, err)
			continue
		}

		fragment := &domain.MemoryFragment{
			ID:              fmt.Sprintf("%s:%d", task.SessionID, task.TurnNo),
			SessionID:       task.SessionID,
			ScenarioID:      session.ScenarioID,
			ScenarioVersion: session.ScenarioVersion,
			TurnNo:          task.TurnNo,
			GameDay:         turn.GameDay,
			Summary:         *turn.Narration,
		}

		// 2. Индексируем в Elasticsearch.
		if err := w.esStore.IndexFragment(ctx, fragment); err != nil {
			log.Printf("Failed to index fragment %s: %v", fragment.ID, err)
			continue // Оставляем в outbox для ретрая
		}

		if err := w.outbox.MarkOutboxProcessed(ctx, task.SessionID, task.TurnNo); err != nil {
			log.Printf("Failed to mark processed turn %d for session %s: %v", task.TurnNo, task.SessionID, err)
		}
	}
}
