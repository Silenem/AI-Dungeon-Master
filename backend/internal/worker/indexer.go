package worker

import (
	"context"
	"fmt"
	"log"
	"strings"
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
	if len(tasks) == 0 {
		return
	}
	if err := w.esStore.EnsureIndex(ctx); err != nil {
		log.Printf("Prepare adventure memory index: %v", err)
		return
	}

	for _, task := range tasks {
		turn := task.Payload
		if turn.Checkpoint == nil && turn.Narration == nil {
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
		}
		if turn.Checkpoint != nil {
			fragment.Rationale = turn.Checkpoint.Rationale
			fragment.Theses = turn.Checkpoint.Theses
			fragment.Summary = strings.Join(fragment.Theses, " ")
		} else {
			fragment.Summary = *turn.Narration
		}
		if task.TurnNo > 1 {
			fragment.LinkPrev(fmt.Sprintf("%s:%d", task.SessionID, task.TurnNo-1))
		}

		// 2. Индексируем в Elasticsearch.
		if err := w.esStore.IndexFragment(ctx, fragment); err != nil {
			log.Printf("Failed to index fragment %s: %v", fragment.ID, err)
			continue // Оставляем в outbox для ретрая
		}
		if fragment.PrevID != nil {
			if err := w.esStore.LinkNext(ctx, *fragment.PrevID, fragment.ID); err != nil {
				log.Printf("Failed to link memory %s: %v", fragment.ID, err)
				continue
			}
		}

		if err := w.outbox.MarkOutboxProcessed(ctx, task.SessionID, task.TurnNo); err != nil {
			log.Printf("Failed to mark processed turn %d for session %s: %v", task.TurnNo, task.SessionID, err)
		}
	}
}
