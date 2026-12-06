package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv, err := NewServer(NewStore(Seed()))
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	ts := httptest.NewServer(srv.Routes())
	t.Cleanup(ts.Close)
	return ts
}

func TestHealthAndSummary(t *testing.T) {
	ts := newTestServer(t)
	for _, path := range []string{"/api/health", "/api/summary", "/api/items", "/metrics"} {
		resp, err := http.Get(ts.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s: status %d", path, resp.StatusCode)
		}
	}
}

func TestCreateAndAct(t *testing.T) {
	ts := newTestServer(t)
	resp, err := http.Post(ts.URL+"/api/items", "application/json",
		bytes.NewBufferString(`{"name":"test-record","owner":"qa"}`))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create status %d", resp.StatusCode)
	}
	var it Item
	if err := json.NewDecoder(resp.Body).Decode(&it); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if it.ID == "" {
		t.Fatal("created item has no id")
	}
	body := bytes.NewBufferString(`{"action":"` + Actions[0].Key + `"}`)
	actResp, err := http.Post(ts.URL+"/api/items/"+it.ID+"/action", "application/json", body)
	if err != nil {
		t.Fatalf("action: %v", err)
	}
	defer actResp.Body.Close()
	if actResp.StatusCode != http.StatusOK {
		t.Fatalf("action status %d", actResp.StatusCode)
	}
}
