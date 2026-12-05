package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// engine talks to the local VOICEVOX engine (started by the VOICEVOX app).
type engine struct {
	base   string // e.g. http://127.0.0.1:50021
	client *http.Client
}

func newEngine(base string) *engine {
	return &engine{base: base, client: &http.Client{Timeout: 2 * time.Minute}}
}

func (e *engine) version(ctx context.Context) (string, error) {
	var v string
	if err := e.getJSON(ctx, "/version", &v); err != nil {
		return "", fmt.Errorf("VOICEVOX engine not reachable at %s (is VOICEVOX running?): %w", e.base, err)
	}
	return v, nil
}

func (e *engine) speakers(ctx context.Context) ([]engineSpeaker, error) {
	var s []engineSpeaker
	if err := e.getJSON(ctx, "/speakers", &s); err != nil {
		return nil, fmt.Errorf("list speakers: %w", err)
	}
	return s, nil
}

// synthesize returns a WAV file of text spoken by style id.
func (e *engine) synthesize(ctx context.Context, text string, id int, speed float64) ([]byte, error) {
	q := url.Values{"text": {text}, "speaker": {strconv.Itoa(id)}}
	query, err := e.post(ctx, "/audio_query?"+q.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("audio query for %q: %w", text, err)
	}
	// Keep the engine's query as is and change only the speed.
	var m map[string]any
	if err := json.Unmarshal(query, &m); err != nil {
		return nil, fmt.Errorf("audio query for %q: %w", text, err)
	}
	m["speedScale"] = speed
	body, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	wav, err := e.post(ctx, "/synthesis?speaker="+strconv.Itoa(id), body)
	if err != nil {
		return nil, fmt.Errorf("synthesis of %q: %w", text, err)
	}
	return wav, nil
}

func (e *engine) getJSON(ctx context.Context, path string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, e.base+path, nil)
	if err != nil {
		return err
	}
	b, err := e.do(req)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func (e *engine) post(ctx context.Context, path string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.base+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return e.do(req)
}

func (e *engine) do(req *http.Request) ([]byte, error) {
	resp, err := e.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s %s: %s: %.200s", req.Method, req.URL.Path, resp.Status, b)
	}
	return b, nil
}
