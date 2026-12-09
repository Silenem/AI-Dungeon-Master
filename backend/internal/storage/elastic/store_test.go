package elastic

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
	"github.com/google/uuid"
)

func TestSearchRecallsRelevantThesisFromAnOlderTurn(t *testing.T) {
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
	for _, fragment := range []*domain.MemoryFragment{
		{ID: session.String() + ":1", SessionID: session, TurnNo: 1,
			Summary: "Мост закрыт. Король убит игроком. Стража покинула престол.",
			Theses:  []string{"Мост закрыт.", "Король убит игроком.", "Стража покинула престол."}},
		{ID: session.String() + ":2", SessionID: session, TurnNo: 2,
			Summary: "Короля видели позже."},
		{ID: other.String() + ":1", SessionID: other, TurnNo: 1,
			Summary: "Короля видели во дворце."},
	} {
		err := store.IndexFragment(ctx, fragment)
		if err != nil {
			t.Fatal(err)
		}
	}
	hit, err := store.SearchMemory(ctx, session, `Что стало с "королём"?`, "Тронный зал", 2)
	if err != nil {
		t.Fatal(err)
	}
	if hit == nil || hit.Fragment.ID != session.String()+":1" || hit.Thesis != "Король убит игроком." {
		t.Fatalf("unexpected memory: %+v", hit)
	}
	hit, err = store.SearchMemory(ctx, session, "Осматриваю дворец", "Стража", 2)
	if err != nil {
		t.Fatal(err)
	}
	if hit == nil || hit.Fragment.ID != session.String()+":1" || hit.Thesis != "" {
		t.Fatalf("a match for the scene must not add an unrelated thesis: %+v", hit)
	}
}
