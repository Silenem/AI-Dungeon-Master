package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTurnStreamSendsDeltasAndFinalSession(t *testing.T) {
	response := httptest.NewRecorder()
	stream := &turnStream{ResponseWriter: response}
	stream.sendDelta("Хозяин\nкивает.")
	if !response.Flushed || response.Header().Get("X-Accel-Buffering") != "no" {
		t.Fatal("delta must be flushed before the turn finishes")
	}
	writeJSON(stream, http.StatusOK, map[string]int{"revision": 3})
	want := "event: delta\ndata: {\"text\":\"Хозяин\\nкивает.\"}\n\nevent: final\ndata: {\"revision\":3}\n\n"
	if got := response.Body.String(); got != want {
		t.Fatalf("stream = %q, want %q", got, want)
	}
}

func TestTurnStreamKeepsHTTPFailureBeforeFirstDelta(t *testing.T) {
	response := httptest.NewRecorder()
	stream := &turnStream{ResponseWriter: response}
	writeError(stream, http.StatusConflict, "Обнови сцену.")
	if response.Code != http.StatusConflict || !strings.HasPrefix(response.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("unexpected response: %d %q", response.Code, response.Header().Get("Content-Type"))
	}
}

func TestTurnStreamSendsAnErrorAfterFirstDelta(t *testing.T) {
	response := httptest.NewRecorder()
	stream := &turnStream{ResponseWriter: response}
	stream.sendDelta("Хозяин")
	writeError(stream, http.StatusServiceUnavailable, "Сохрани ход позже.")
	if want := "event: error\ndata: {\"status\":503,\"message\":\"Сохрани ход позже.\"}\n\n"; !strings.HasSuffix(response.Body.String(), want) {
		t.Fatalf("stream error = %q, want suffix %q", response.Body.String(), want)
	}
}
