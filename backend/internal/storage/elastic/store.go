package elastic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
	"github.com/google/uuid"
)

const IndexName = "adventure-memory"

type SearchStore interface {
	EnsureIndex(ctx context.Context) error
	IndexFragment(ctx context.Context, fragment *domain.MemoryFragment) error
	UpdateLinks(ctx context.Context, fragment *domain.MemoryFragment) error
	SearchMemory(ctx context.Context, sessionID uuid.UUID, query string, limit int) ([]*domain.MemoryFragment, error)
}

type elasticStore struct {
	client *elasticsearch.Client
}

func NewElasticStore(addresses []string) (SearchStore, error) {
	cfg := elasticsearch.Config{Addresses: addresses}
	es, err := elasticsearch.NewClient(cfg)
	if err != nil {
		return nil, err
	}
	return &elasticStore{client: es}, nil
}

func (s *elasticStore) EnsureIndex(ctx context.Context) error {
	res, err := s.client.Indices.Exists([]string{IndexName}, s.client.Indices.Exists.WithContext(ctx))
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode == 200 {
		return nil // Индекс уже есть
	}
	if res.StatusCode != 404 {
		return fmt.Errorf("failed to check memory index: HTTP %d", res.StatusCode)
	}

	mapping := `{
		"mappings": {
			"properties": {
				"id": {"type": "keyword"},
				"session_id": {"type": "keyword"},
				"scenario_id": {"type": "keyword"},
				"scenario_version": {"type": "integer"},
				"turn_no": {"type": "long"},
				"game_day": {"type": "integer"},
				"summary": {"type": "text"},
				"entity_ids": {"type": "keyword"},
				"event_ids": {"type": "keyword"},
				"prev_id": {"type": "keyword"},
				"next_id": {"type": "keyword"},
				"related_ids": {"type": "keyword"}
			}
		}
	}`

	req := esapi.IndicesCreateRequest{
		Index: IndexName,
		Body:  strings.NewReader(mapping),
	}

	createRes, err := req.Do(ctx, s.client)
	if err != nil {
		return err
	}
	defer createRes.Body.Close()

	if createRes.IsError() {
		return fmt.Errorf("failed to create index: %s", createRes.String())
	}
	return nil
}

func (s *elasticStore) IndexFragment(ctx context.Context, fragment *domain.MemoryFragment) error {
	data, err := json.Marshal(fragment)
	if err != nil {
		return err
	}

	req := esapi.IndexRequest{
		Index:      IndexName,
		DocumentID: fragment.ID,
		Body:       bytes.NewReader(data),
		Refresh:    "wait_for",
	}

	res, err := req.Do(ctx, s.client)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("error indexing document: %s", res.String())
	}
	return nil
}

func (s *elasticStore) UpdateLinks(ctx context.Context, fragment *domain.MemoryFragment) error {
	updateBody := map[string]interface{}{
		"doc": map[string]interface{}{
			"prev_id":     fragment.PrevID,
			"next_id":     fragment.NextID,
			"related_ids": fragment.RelatedIDs,
		},
	}
	data, err := json.Marshal(updateBody)
	if err != nil {
		return err
	}

	req := esapi.UpdateRequest{
		Index:      IndexName,
		DocumentID: fragment.ID,
		Body:       bytes.NewReader(data),
		Refresh:    "wait_for",
	}
	res, err := req.Do(ctx, s.client)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.IsError() {
		return fmt.Errorf("error updating fragment links: HTTP %d", res.StatusCode)
	}
	return nil
}

func (s *elasticStore) SearchMemory(ctx context.Context, sessionID uuid.UUID, query string, limit int) ([]*domain.MemoryFragment, error) {
	if sessionID == uuid.Nil || limit < 1 || limit > 100 {
		return nil, fmt.Errorf("memory search needs a session UUID and a limit between 1 and 100")
	}
	queryBody, err := json.Marshal(map[string]any{
		"size": limit,
		"query": map[string]any{"bool": map[string]any{
			"filter": map[string]any{"term": map[string]any{"session_id": sessionID}},
			"must":   map[string]any{"match": map[string]any{"summary": query}},
		}},
	})
	if err != nil {
		return nil, err
	}

	res, err := s.client.Search(
		s.client.Search.WithContext(ctx),
		s.client.Search.WithIndex(IndexName),
		s.client.Search.WithBody(bytes.NewReader(queryBody)),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("search error: %s", res.String())
	}

	var result struct {
		Hits *struct {
			Hits []struct {
				ID     string                 `json:"_id"`
				Source *domain.MemoryFragment `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	if result.Hits == nil {
		return nil, fmt.Errorf("memory search response did not contain hits")
	}
	fragments := make([]*domain.MemoryFragment, 0, len(result.Hits.Hits))
	for _, hit := range result.Hits.Hits {
		if hit.Source == nil || hit.Source.SessionID != sessionID {
			return nil, fmt.Errorf("invalid memory fragment in search results")
		}
		hit.Source.ID = hit.ID
		fragments = append(fragments, hit.Source)
	}

	return fragments, nil
}
