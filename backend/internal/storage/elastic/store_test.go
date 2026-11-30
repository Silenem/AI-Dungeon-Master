package elastic

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
	"github.com/google/uuid"
)

func TestSearchKeepsQuotedTextWithinSession(t *testing.T) {
	address := os.Getenv("AIDM_TEST_ELASTIC_URL")
	if address == "" {
		t.Skip("set AIDM_TEST_ELASTIC_URL to use a disposable Elasticsearch instance")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	store, err := NewElasticStore([]string{address})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.EnsureIndex(ctx); err != nil {
		t.Fatal(err)
	}
	session, other := uuid.New(), uuid.New()
	for _, id := range []uuid.UUID{session, other} {
		err := store.IndexFragment(ctx, &domain.MemoryFragment{
			ID: id.String() + ":1", SessionID: id, TurnNo: 1, Summary: `Найден ключ "дозорного"`,
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	hits, err := store.SearchMemory(ctx, session, `"дозорного"`, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].ID != session.String()+":1" {
		t.Fatalf("unexpected hits: %+v", hits)
	}
}
