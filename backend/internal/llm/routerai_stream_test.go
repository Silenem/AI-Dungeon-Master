package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Silenem/AI-Dungeon-Master/backend/internal/adventure"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/game"
)

type streamTestTransport func(*http.Request) (*http.Response, error)

func (transport streamTestTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

func TestRouterAINarrationReachesTheReaderBeforeProviderFinishes(t *testing.T) {
	canFinish := make(chan struct{})
	released := false
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Stream   bool            `json:"stream"`
			Messages []routerMessage `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || !payload.Stream ||
			len(payload.Messages) != 2 || !strings.Contains(payload.Messages[0].Content, narrationStreamFormat) ||
			r.Header.Get("Accept") != "text/event-stream" {
			http.Error(w, "expected streamed plain-text narration", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"id\":\"gen-test\",\"choices\":[{\"delta\":{\"content\":\" \"}}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"За окном\",\"reasoning_content\":\"private\"}}]}\n\n")
		w.(http.Flusher).Flush()
		<-canFinish
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\" дождь.\"},\"finish_reason\":\"stop\"}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[],\"usage\":{\"prompt_tokens\":22,\"completion_tokens\":6}}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer provider.Close()
	defer func() {
		if !released {
			close(canFinish)
		}
	}()
	providerURL, err := url.Parse(provider.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := provider.Client()
	upstream := client.Transport
	client.Transport = streamTestTransport(func(req *http.Request) (*http.Response, error) {
		req = req.Clone(req.Context())
		req.URL.Scheme, req.URL.Host = providerURL.Scheme, providerURL.Host
		req.Host = providerURL.Host
		return upstream.RoundTrip(req)
	})
	router := RouterAI{client: client}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	type completion struct {
		narration adventure.Narration
		err       error
	}
	events := make(chan string, 2)
	done := make(chan completion, 1)
	go func() {
		outcome := adventure.Outcome{Result: game.Result{Status: game.StatusResolved}, Confirmed: "Решётка открыта."}
		narration, err := router.NarrateStream(ctx, adventure.TurnContext{}, outcome, func(text string) { events <- text })
		done <- completion{narration, err}
	}()
	select {
	case first := <-events:
		if want := "Решётка открыта.\n\nЗа окном"; first != want {
			t.Fatalf("first delta = %q, want %q", first, want)
		}
	case result := <-done:
		t.Fatalf("completion came before any delta: %+v", result)
	case <-ctx.Done():
		t.Fatal("provider did not stream the first delta")
	}
	close(canFinish)
	released = true
	select {
	case result := <-done:
		if want := "Решётка открыта.\n\nЗа окном дождь."; result.err != nil || result.narration.Text != want {
			t.Fatalf("completion = %+v, want %q", result, want)
		}
		if delta := <-events; delta != " дождь." {
			t.Fatalf("second delta = %q", delta)
		}
	case <-ctx.Done():
		t.Fatal("provider stream did not finish")
	}
}

func TestReadRouterNarrationRejectsAnInterruptedStream(t *testing.T) {
	text, id, _, err := readRouterNarration(strings.NewReader(
		"data: {\"id\":\"gen-incomplete\",\"choices\":[{\"delta\":{\"content\":\"У двери\"}}]}\n\n",
	), func(string) {})
	if err == nil || text != "" || id != "gen-incomplete" {
		t.Fatalf("unexpected result on disconnect: %q, %q, %v", text, id, err)
	}
}
