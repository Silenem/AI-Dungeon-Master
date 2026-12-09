package redis

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

func TestConcurrentRequestsForOneSession(t *testing.T) {
	address := os.Getenv("AIDM_TEST_REDIS_ADDR")
	if address == "" {
		t.Skip("set AIDM_TEST_REDIS_ADDR to use a disposable Redis instance")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	store := &redisStore{client: redis.NewClient(&redis.Options{Addr: address})}
	defer store.client.Close()
	initial := &domain.ActiveSession{SessionID: uuid.New(), CharacterID: uuid.New()}
	defer store.client.Del(context.Background(), "session:"+initial.SessionID.String()+":state")
	if err := store.SaveActiveSession(ctx, initial); err != nil {
		t.Fatal(err)
	}
	type result struct {
		session *domain.ActiveSession
		err     error
	}
	results := make(chan result, 2)
	for range 2 {
		go func() {
			value, err := store.AcquireRequest(ctx, initial.SessionID, uuid.New(), initial.Revision)
			results <- result{value, err}
		}()
	}
	var winner *domain.ActiveSession
	for range 2 {
		attempt := <-results
		switch {
		case attempt.err == nil && winner == nil:
			winner = attempt.session
		case errors.Is(attempt.err, ErrRequestActive):
		default:
			t.Fatalf("unexpected acquisition result: %+v", attempt)
		}
	}
	if winner == nil || winner.ActiveRequestID == nil {
		t.Fatal("expected one request to acquire the session")
	}
	id := *winner.ActiveRequestID
	winner.ApplyTurn(domain.NewTurn(id, 1, 1, []byte(`{"text":"go"}`)))
	if err := store.SaveActiveSession(ctx, winner); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveActiveSession(ctx, initial); !errors.Is(err, ErrStaleRevision) {
		t.Fatalf("stale save returned %v", err)
	}
	if _, err := store.AcquireRequest(ctx, initial.SessionID, id, winner.Revision); !errors.Is(err, ErrRequestActive) {
		t.Fatalf("reused request returned %v", err)
	}
}
