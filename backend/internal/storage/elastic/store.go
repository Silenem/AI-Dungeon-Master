package elastic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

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
	LinkNext(ctx context.Context, id, next string) error
	SearchMemory(ctx context.Context, sessionID uuid.UUID, input, scene string, beforeTurn int64) (*MemoryHit, error)
}

type MemoryHit struct {
	Fragment *domain.MemoryFragment
	Thesis   string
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
			"rationale": {"type": "text"},
			"theses": {"type": "text"},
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
		response := createRes.String()
		if createRes.StatusCode == 400 && strings.Contains(response, `"type":"resource_already_exists_exception"`) {
			return nil
		}
		return fmt.Errorf("failed to create index: %s", response)
	}
	return nil
}

func (s *elasticStore) LinkNext(ctx context.Context, id, next string) error {
	body, _ := json.Marshal(map[string]any{"doc": map[string]string{"next_id": next}})
	req := esapi.UpdateRequest{Index: IndexName, DocumentID: id, Body: bytes.NewReader(body), Refresh: "wait_for"}
	res, err := req.Do(ctx, s.client)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.IsError() && res.StatusCode != 404 {
		return fmt.Errorf("link memory: %s", res.String())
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

func (s *elasticStore) SearchMemory(ctx context.Context, sessionID uuid.UUID, input, scene string, beforeTurn int64) (*MemoryHit, error) {
	if sessionID == uuid.Nil || beforeTurn <= 1 {
		return nil, fmt.Errorf("memory search needs a session UUID and a turn cutoff greater than 1")
	}
	words := strings.FieldsFunc(input, func(character rune) bool { return !unicode.IsLetter(character) && !unicode.IsDigit(character) })
	words = slices.DeleteFunc(words, func(word string) bool { return utf8.RuneCountInString(word) < 4 })
	query := map[string]any{"query": strings.Join(words, " "), "fuzziness": "AUTO", "prefix_length": 2}
	queryBody, err := json.Marshal(map[string]any{
		"size": 1,
		"query": map[string]any{"bool": map[string]any{
			"filter": []any{
				map[string]any{"term": map[string]any{"session_id": sessionID}},
				map[string]any{"range": map[string]any{"turn_no": map[string]any{"lt": beforeTurn}}},
			},
			"should": []any{
				map[string]any{"match": map[string]any{"summary": query}},
				map[string]any{"match": map[string]any{"summary": scene}},
			},
			"minimum_should_match": 1,
		}},
		"highlight": map[string]any{"fields": map[string]any{"theses": map[string]any{
			"number_of_fragments": 0,
			"order":               "score",
			"highlight_query":     map[string]any{"match": map[string]any{"theses": query}},
		}}},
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
				ID        string                 `json:"_id"`
				Source    *domain.MemoryFragment `json:"_source"`
				Highlight struct {
					Theses []string `json:"theses"`
				} `json:"highlight"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	if result.Hits == nil {
		return nil, fmt.Errorf("memory search response did not contain hits")
	}
	if len(result.Hits.Hits) == 0 {
		return nil, nil
	}
	hit := result.Hits.Hits[0]
	if hit.Source == nil || hit.Source.SessionID != sessionID || hit.Source.TurnNo >= beforeTurn {
		return nil, fmt.Errorf("invalid memory fragment in search results")
	}
	hit.Source.ID = hit.ID
	memory := &MemoryHit{Fragment: hit.Source}
	// The last entry is the confirmed outcome. Select a distinct thesis from the same document.
	theses := hit.Source.Theses
	if len(theses) > 1 {
		withoutHighlight := strings.NewReplacer("<em>", "", "</em>", "")
		for _, highlighted := range hit.Highlight.Theses {
			thesis := withoutHighlight.Replace(highlighted)
			if thesis != theses[len(theses)-1] && slices.Contains(theses[:len(theses)-1], thesis) {
				memory.Thesis = thesis
				break
			}
		}
	}
	return memory, nil
}
