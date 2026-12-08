package main

import (
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"strconv"
	"strings"
)

type turnStream struct {
	http.ResponseWriter
	started      bool
	disconnected bool
}

func wantsTurnStream(r *http.Request) bool {
	for _, accept := range strings.Split(r.Header.Get("Accept"), ",") {
		kind, parameters, err := mime.ParseMediaType(accept)
		if err != nil || kind != "text/event-stream" {
			continue
		}
		q, hasQuality := parameters["q"]
		quality, err := strconv.ParseFloat(q, 64)
		if !hasQuality || (err == nil && quality > 0) {
			return true
		}
	}
	return false
}

func (s *turnStream) sendDelta(text string) {
	s.send("delta", map[string]string{"text": text})
}

func (s *turnStream) finish(status int, value any) {
	if status >= 400 {
		if !s.started {
			writeJSON(s.ResponseWriter, status, value)
			return
		}
		message := http.StatusText(status)
		if failure, ok := value.(map[string]string); ok && failure["error"] != "" {
			message = failure["error"]
		}
		s.send("error", struct {
			Status  int    `json:"status"`
			Message string `json:"message"`
		}{status, message})
		return
	}
	s.send("final", value)
}

func (s *turnStream) send(event string, value any) {
	if s.disconnected {
		return
	}
	data, err := json.Marshal(value)
	if err != nil {
		s.finish(http.StatusInternalServerError, map[string]string{"error": "Ответ не удалось подготовить."})
		return
	}
	if !s.started {
		s.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		s.Header().Set("Cache-Control", "no-store")
		s.Header().Set("X-Accel-Buffering", "no")
		s.started = true
	}
	if _, err := fmt.Fprintf(s.ResponseWriter, "event: %s\ndata: %s\n\n", event, data); err != nil {
		s.disconnected = true
		return
	}
	s.disconnected = http.NewResponseController(s.ResponseWriter).Flush() != nil
}
