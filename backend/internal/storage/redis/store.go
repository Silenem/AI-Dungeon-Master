package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
	"github.com/google/uuid"

	"github.com/redis/go-redis/v9"
)

type Store interface {
	SaveActiveSession(ctx context.Context, session *domain.ActiveSession) error
	GetActiveSession(ctx context.Context, sessionID uuid.UUID) (*domain.ActiveSession, error)
	AcquireRequest(ctx context.Context, sessionID, requestID uuid.UUID, revision int64) (*domain.ActiveSession, error)
	ReleaseRequest(ctx context.Context, sessionID, requestID uuid.UUID) error
	PushRecentTurn(ctx context.Context, sessionID uuid.UUID, turn *domain.Turn) error
	GetRecentTurns(ctx context.Context, sessionID uuid.UUID, count int) ([]*domain.Turn, error)
	PushPendingMemory(ctx context.Context, sessionID uuid.UUID, turn *domain.Turn) error
	ClearPendingMemory(ctx context.Context, sessionID uuid.UUID) error
}

const stateTTL = 24 * time.Hour
const dueAdventures = "adventures:pending-saves"

var (
	ErrStaleRevision = errors.New("active session revision did not advance")
	ErrRequestActive = errors.New("another request is active or this request already completed")
)

type redisStore struct {
	client *redis.Client
}

func NewRedisStore(addr, password string, db int) Store {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
	return &redisStore{client: rdb}
}

// AdventureStore uses the same Redis connection as the HTTP server.
type AdventureStore struct{ *redisStore }

func NewAdventureStore(client *redis.Client) *AdventureStore {
	return &AdventureStore{&redisStore{client: client}}
}

func (s *redisStore) SaveActiveSession(ctx context.Context, session *domain.ActiveSession) error {
	return s.saveActiveSession(ctx, session, false)
}

func (s *AdventureStore) SaveAdventureTurn(ctx context.Context, session *domain.ActiveSession) error {
	return s.saveActiveSession(ctx, session, true)
}

func (s *redisStore) saveActiveSession(ctx context.Context, session *domain.ActiveSession, queueSave bool) error {
	if session == nil || session.SessionID == uuid.Nil || session.CharacterID == uuid.Nil {
		return errors.New("active session requires a session and character UUID")
	}
	key := fmt.Sprintf("session:%s:state", session.SessionID)
	data, err := json.Marshal(session)
	if err != nil {
		return err
	}
	return s.watchState(ctx, key, func(tx *redis.Tx) error {
		previous, err := decodeState(tx.Get(ctx, key), session.SessionID)
		switch {
		case err == nil:
			if previous.CharacterID != session.CharacterID || previous.Revision >= session.Revision {
				return ErrStaleRevision
			}
			if previous.ActiveRequestID != nil {
				same := session.ActiveRequestID != nil && *session.ActiveRequestID == *previous.ActiveRequestID
				applied := session.ActiveRequestID == nil && session.State.LastTurn != nil &&
					session.State.LastTurn.RequestID == *previous.ActiveRequestID
				if !same && !applied {
					return ErrRequestActive
				}
			}
		case !errors.Is(err, redis.Nil):
			return err
		}
		_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
			pipe.Set(ctx, key, data, stateTTL)
			if queueSave {
				pipe.ZAddNX(ctx, dueAdventures, redis.Z{
					Score: float64(time.Now().Add(20 * time.Second).Unix()), Member: session.SessionID.String(),
				})
			}
			return nil
		})
		return err
	})
}

func (s *AdventureStore) Due(ctx context.Context) ([]string, error) {
	return s.client.ZRangeByScore(ctx, dueAdventures, &redis.ZRangeBy{
		Min: "-inf", Max: fmt.Sprint(time.Now().Unix()), Count: 25,
	}).Result()
}

func (s *AdventureStore) ScheduleSave(ctx context.Context, id uuid.UUID) error {
	return s.client.ZAdd(ctx, dueAdventures, redis.Z{Score: float64(time.Now().Unix()), Member: id.String()}).Err()
}

// AcknowledgeSave keeps any turns committed after the PostgreSQL snapshot.
func (s *AdventureStore) AcknowledgeSave(ctx context.Context, id uuid.UUID, revision, throughTurn int64) error {
	key := fmt.Sprintf("session:%s:state", id)
	return s.watchState(ctx, key, func(tx *redis.Tx) error {
		session, err := decodeState(tx.Get(ctx, key), id)
		if err != nil && !errors.Is(err, redis.Nil) {
			return err
		}
		var data []byte
		if session != nil {
			pending := session.PendingMemory[:0]
			for _, turn := range session.PendingMemory {
				if turn.TurnNo > throughTurn {
					pending = append(pending, turn)
				}
			}
			session.PendingMemory = pending
			data, err = json.Marshal(session)
			if err != nil {
				return err
			}
		}
		_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
			if session != nil {
				pipe.Set(ctx, key, data, stateTTL)
			}
			if session == nil || session.Revision <= revision {
				pipe.ZRem(ctx, dueAdventures, id.String())
			}
			return nil
		})
		return err
	})
}

func (s *redisStore) GetActiveSession(ctx context.Context, sessionID uuid.UUID) (*domain.ActiveSession, error) {
	key := fmt.Sprintf("session:%s:state", sessionID)
	return decodeState(s.client.Get(ctx, key), sessionID)
}

func decodeState(value *redis.StringCmd, sessionID uuid.UUID) (*domain.ActiveSession, error) {
	data, err := value.Bytes()
	if err != nil {
		return nil, err
	}

	var session domain.ActiveSession
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, err
	}
	session.SessionID = sessionID
	return &session, nil
}

func (s *redisStore) AcquireRequest(ctx context.Context, sessionID, requestID uuid.UUID, revision int64) (*domain.ActiveSession, error) {
	key := fmt.Sprintf("session:%s:state", sessionID)
	var acquired *domain.ActiveSession
	err := s.watchState(ctx, key, func(tx *redis.Tx) error {
		session, err := decodeState(tx.Get(ctx, key), sessionID)
		if err != nil {
			return err
		}
		if session.Revision != revision {
			return ErrStaleRevision
		}
		if !session.TryAcquireRequest(requestID) {
			return ErrRequestActive
		}
		data, err := json.Marshal(session)
		if err != nil {
			return err
		}
		if err := setState(ctx, tx, key, data); err != nil {
			return err
		}
		acquired = session
		return nil
	})
	return acquired, err
}

func (s *redisStore) ReleaseRequest(ctx context.Context, sessionID, requestID uuid.UUID) error {
	key := fmt.Sprintf("session:%s:state", sessionID)
	return s.watchState(ctx, key, func(tx *redis.Tx) error {
		session, err := decodeState(tx.Get(ctx, key), sessionID)
		if errors.Is(err, redis.Nil) {
			return nil
		}
		if err != nil {
			return err
		}
		if session.ActiveRequestID == nil || *session.ActiveRequestID != requestID {
			return nil
		}
		session.ActiveRequestID = nil
		session.RequestUntil = time.Time{}
		data, err := json.Marshal(session)
		if err != nil {
			return err
		}
		return setState(ctx, tx, key, data)
	})
}

func (s *redisStore) watchState(ctx context.Context, key string, apply func(*redis.Tx) error) error {
	for range 4 {
		err := s.client.Watch(ctx, apply, key)
		if !errors.Is(err, redis.TxFailedErr) {
			return err
		}
	}
	return redis.TxFailedErr
}

func setState(ctx context.Context, tx *redis.Tx, key string, data []byte) error {
	_, err := tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		pipe.Set(ctx, key, data, stateTTL)
		return nil
	})
	return err
}

func (s *redisStore) PushRecentTurn(ctx context.Context, sessionID uuid.UUID, turn *domain.Turn) error {
	key := fmt.Sprintf("session:%s:recent-turns", sessionID)
	data, err := json.Marshal(turn)
	if err != nil {
		return err
	}

	pipe := s.client.TxPipeline()
	pipe.LPush(ctx, key, data)
	pipe.LTrim(ctx, key, 0, 19) // Оставляем только 20 последних
	pipe.Expire(ctx, key, stateTTL)
	_, err = pipe.Exec(ctx)
	return err
}

func (s *redisStore) GetRecentTurns(ctx context.Context, sessionID uuid.UUID, count int) ([]*domain.Turn, error) {
	if count <= 0 {
		return []*domain.Turn{}, nil
	}
	key := fmt.Sprintf("session:%s:recent-turns", sessionID)
	results, err := s.client.LRange(ctx, key, 0, int64(count-1)).Result()
	if err != nil {
		return nil, err
	}

	turns := make([]*domain.Turn, 0, len(results))
	for _, res := range results {
		var turn domain.Turn
		if err := json.Unmarshal([]byte(res), &turn); err != nil {
			return nil, fmt.Errorf("decode recent turn: %w", err)
		}
		turns = append(turns, &turn)
	}
	return turns, nil
}

func (s *redisStore) PushPendingMemory(ctx context.Context, sessionID uuid.UUID, turn *domain.Turn) error {
	key := fmt.Sprintf("session:%s:pending-memory", sessionID)
	data, err := json.Marshal(turn)
	if err != nil {
		return err
	}
	return s.client.LPush(ctx, key, data).Err()
}

func (s *redisStore) ClearPendingMemory(ctx context.Context, sessionID uuid.UUID) error {
	key := fmt.Sprintf("session:%s:pending-memory", sessionID)
	return s.client.Del(ctx, key).Err()
}
