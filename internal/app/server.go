package app

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"time"
)

type KV struct {
	Key   string
	Value any
}

type PageData struct {
	Title       string
	Tagline     string
	Description string
	Resource    string
	Items       []Item
	Summary     map[string]any
	Actions     []Action
	Started     time.Time
}

type Server struct {
	store *Store
	tmpl  *template.Template
}

func NewServer(store *Store) (*Server, error) {
	funcs := template.FuncMap{
		"sortedKeys": func(m map[string]any) []string {
			keys := make([]string, 0, len(m))
			for k := range m {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			return keys
		},
		"clock": func(t time.Time) string {
			if t.IsZero() {
				return "-"
			}
			return t.Format("15:04:05")
		},
		"pairs": func(m map[string]any) []KV {
			keys := make([]string, 0, len(m))
			for k := range m {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			out := make([]KV, 0, len(keys))
			for _, k := range keys {
				out = append(out, KV{Key: k, Value: m[k]})
			}
			return out
		},
		"statusClass": func(s string) string {
			x := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(s, "_", "-"), " ", "-"))
			ok := []string{"healthy", "operational", "up", "optimal", "allow", "approved", "balanced", "in-sync", "completed", "healed", "resolved", "promote", "promoted", "sync"}
			warn := []string{"risk", "watch", "degraded", "hold", "review", "drift", "rightsize", "running", "investigating", "mitigated", "maintenance"}
			for _, k := range ok {
				if strings.Contains(x, k) {
					return "ok"
				}
			}
			for _, k := range warn {
				if strings.Contains(x, k) {
					return "warn"
				}
			}
			return "bad"
		},
	}
	tmpl, err := template.New("index.html").Funcs(funcs).ParseFS(WebFS, "web/templates/index.html")
	if err != nil {
		return nil, err
	}
	return &Server{store: store, tmpl: tmpl}, nil
}

func (s *Server) pageData() PageData {
	return PageData{
		Title:       ProjectName,
		Tagline:     ProjectTagline,
		Description: ProjectDescription,
		Resource:    ResourceName,
		Items:       s.store.List(),
		Summary:     s.store.Summary(),
		Actions:     Actions,
		Started:     time.Now().UTC(),
	}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", s.index)
	mux.HandleFunc("GET /partials/items", s.itemsPartial)
	static, _ := fs.Sub(WebFS, "web/static")
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(static))))
	mux.HandleFunc("GET /api/health", s.health)
	mux.HandleFunc("GET /api/ready", s.health)
	mux.HandleFunc("GET /api/items", s.listItems)
	mux.HandleFunc("POST /api/items", s.createItem)
	mux.HandleFunc("GET /api/items/{id}", s.getItem)
	mux.HandleFunc("DELETE /api/items/{id}", s.deleteItem)
	mux.HandleFunc("POST /api/items/{id}/action", s.applyAction)
	mux.HandleFunc("GET /api/summary", s.summary)
	mux.HandleFunc("POST /api/simulate", s.simulate)
	mux.HandleFunc("GET /api/events", s.eventStream)
	mux.HandleFunc("GET /metrics", s.metrics)
	return s.withMiddleware(mux)
}

func (s *Server) withMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.store.requests.Add(1)
		start := time.Now()
		w.Header().Set("X-Content-Type-Options", "nosniff")
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("panic recovered", "err", rec, "path", r.URL.Path)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		defer func() {
			slog.Info("request", "method", r.Method, "path", r.URL.Path, "duration_ms", time.Since(start).Milliseconds())
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tmpl.ExecuteTemplate(w, "index.html", s.pageData()); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) itemsPartial(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tmpl.ExecuteTemplate(w, "items", s.pageData()); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok", "service": ProjectSlug, "time": time.Now().UTC(),
	})
}

func (s *Server) listItems(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"items": s.store.List(), "summary": s.store.Summary(), "count": len(s.store.List()),
	})
}

func (s *Server) getItem(w http.ResponseWriter, r *http.Request) {
	it, ok := s.store.Get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, fmt.Errorf("item not found"))
		return
	}
	writeJSON(w, http.StatusOK, it)
}

func (s *Server) createItem(w http.ResponseWriter, r *http.Request) {
	var it Item
	if strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		if err := json.NewDecoder(r.Body).Decode(&it); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
	} else {
		if err := r.ParseForm(); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		it.Name = r.FormValue("name")
		it.Owner = r.FormValue("owner")
		it.Fields = map[string]any{}
		for k, v := range r.PostForm {
			if k == "name" || k == "owner" || len(v) == 0 {
				continue
			}
			it.Fields[k] = v[0]
		}
	}
	created, err := s.store.Create(it)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if isHTMX(r) {
		s.itemsPartial(w, r)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) deleteItem(w http.ResponseWriter, r *http.Request) {
	if !s.store.Delete(r.PathValue("id")) {
		writeError(w, http.StatusNotFound, fmt.Errorf("item not found"))
		return
	}
	if isHTMX(r) {
		s.itemsPartial(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

func (s *Server) applyAction(w http.ResponseWriter, r *http.Request) {
	action := ""
	if strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		var body struct {
			Action string `json:"action"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		action = body.Action
	} else {
		_ = r.ParseForm()
		action = r.FormValue("action")
	}
	it, msg, err := s.store.Apply(r.PathValue("id"), action)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if isHTMX(r) {
		s.itemsPartial(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"item": it, "message": msg})
}

func (s *Server) summary(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"service": ProjectSlug, "summary": s.store.Summary(), "count": len(s.store.List()),
	})
}

func (s *Server) simulate(w http.ResponseWriter, r *http.Request) {
	it, err := s.store.Simulate()
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if isHTMX(r) {
		s.itemsPartial(w, r)
		return
	}
	writeJSON(w, http.StatusOK, it)
}

func (s *Server) metrics(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	_, _ = w.Write([]byte(s.store.Metrics()))
}

func (s *Server) eventStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("streaming unsupported"))
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	last := 0
	for {
		events := s.store.Events()
		for _, ev := range events[last:] {
			fmt.Fprintf(w, "data: %s | %s\n\n", ev.At.Format("15:04:05"), ev.Message)
		}
		last = len(events)
		flusher.Flush()
		select {
		case <-r.Context().Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
}

func isHTMX(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]any{"error": err.Error()})
}
