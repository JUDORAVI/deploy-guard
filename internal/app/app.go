package app

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Action is a domain transition exposed by the UI and API.
type Action struct {
	Key   string
	Label string
}

// Item is the generic record rendered by the dashboard. Each project's
// domain.go gives it meaning through Evaluate, Act and Summary.
type Item struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Owner     string         `json:"owner"`
	Status    string         `json:"status"`
	Score     float64        `json:"score"`
	Fields    map[string]any `json:"fields"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
}

type Event struct {
	At      time.Time `json:"at"`
	Kind    string    `json:"kind"`
	Message string    `json:"message"`
}

type Store struct {
	mu       sync.RWMutex
	items    map[string]*Item
	order    []string
	events   []Event
	seq      atomic.Int64
	requests atomic.Int64
	actions  atomic.Int64
	created  atomic.Int64
}

func NewStore(seed []Item) *Store {
	s := &Store{items: make(map[string]*Item)}
	now := time.Now().UTC()
	for i := range seed {
		it := seed[i]
		if it.Fields == nil {
			it.Fields = map[string]any{}
		}
		if it.ID == "" {
			it.ID = s.nextID()
		}
		if it.CreatedAt.IsZero() {
			it.CreatedAt = now
		}
		it.UpdatedAt = now
		_ = Evaluate(&it)
		s.items[it.ID] = &it
		s.order = append(s.order, it.ID)
	}
	s.addEvent("boot", fmt.Sprintf("service started with %d %s records", len(seed), ResourceName))
	return s
}

func (s *Store) nextID() string {
	return fmt.Sprintf("%s-%d", ProjectSlug, s.seq.Add(1))
}

func (s *Store) List() []Item {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Item, 0, len(s.order))
	for _, id := range s.order {
		if it, ok := s.items[id]; ok {
			out = append(out, *it)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out
}

func (s *Store) Get(id string) (Item, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	it, ok := s.items[id]
	if !ok {
		return Item{}, false
	}
	return *it, true
}

func (s *Store) Create(it Item) (Item, error) {
	if strings.TrimSpace(it.Name) == "" {
		return Item{}, fmt.Errorf("name is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if it.Fields == nil {
		it.Fields = map[string]any{}
	}
	if it.ID == "" {
		it.ID = s.nextID()
	}
	now := time.Now().UTC()
	it.CreatedAt, it.UpdatedAt = now, now
	Defaults(&it)
	if err := Evaluate(&it); err != nil {
		return Item{}, err
	}
	s.items[it.ID] = &it
	s.order = append(s.order, it.ID)
	s.created.Add(1)
	s.addEventLocked("created", it.Name+" added")
	return it, nil
}

func (s *Store) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return false
	}
	delete(s.items, id)
	for i, v := range s.order {
		if v == id {
			s.order = append(s.order[:i], s.order[i+1:]...)
			break
		}
	}
	s.addEventLocked("deleted", id+" removed")
	return true
}

func (s *Store) Apply(id, action string) (Item, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.items[id]
	if !ok {
		return Item{}, "", fmt.Errorf("item not found")
	}
	if err := Evaluate(it); err != nil {
		return Item{}, "", err
	}
	msg, err := Act(it, action)
	if err != nil {
		return Item{}, "", err
	}
	it.UpdatedAt = time.Now().UTC()
	if err := Evaluate(it); err != nil {
		return Item{}, "", err
	}
	s.actions.Add(1)
	s.addEventLocked("action", fmt.Sprintf("%s: %s (%s)", it.Name, action, msg))
	return *it, msg, nil
}

func (s *Store) Simulate() (Item, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.order) == 0 {
		return Item{}, fmt.Errorf("no items to simulate")
	}
	id := s.order[len(s.order)-1]
	it := s.items[id]
	Simulate(it)
	it.UpdatedAt = time.Now().UTC()
	if err := Evaluate(it); err != nil {
		return Item{}, err
	}
	s.addEventLocked("simulate", it.Name+" simulated -> "+it.Status)
	return *it, nil
}

func (s *Store) Summary() map[string]any {
	return Summary(s.List())
}

func (s *Store) Events() []Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Event, len(s.events))
	copy(out, s.events)
	return out
}

func (s *Store) addEvent(kind, msg string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.addEventLocked(kind, msg)
}

func (s *Store) addEventLocked(kind, msg string) {
	s.events = append(s.events, Event{At: time.Now().UTC(), Kind: kind, Message: msg})
	if len(s.events) > 200 {
		s.events = s.events[len(s.events)-200:]
	}
}

func (s *Store) Metrics() string {
	items := s.List()
	return fmt.Sprintf(`# HELP app_items Number of tracked records.
# TYPE app_items gauge
app_items %d
# HELP app_actions_total Domain actions executed.
# TYPE app_actions_total counter
app_actions_total %d
# HELP app_created_total Records created.
# TYPE app_created_total counter
app_created_total %d
# HELP app_requests_total HTTP requests served.
# TYPE app_requests_total counter
app_requests_total %d
`, len(items), s.actions.Load(), s.created.Load(), s.requests.Load())
}

// ---- typed field helpers -------------------------------------------------

func Num(it *Item, key string) float64 {
	v, ok := it.Fields[key]
	if !ok {
		return 0
	}
	switch n := v.(type) {
	case float64:
		return n
	case float32:
		return float64(n)
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case json.Number:
		f, _ := n.Float64()
		return f
	case string:
		f, _ := strconv.ParseFloat(n, 64)
		return f
	}
	return 0
}

func Str(it *Item, key string) string {
	v, ok := it.Fields[key]
	if !ok {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func SetNum(it *Item, key string, v float64) {
	if it.Fields == nil {
		it.Fields = map[string]any{}
	}
	it.Fields[key] = v
}

func SetStr(it *Item, key, v string) {
	if it.Fields == nil {
		it.Fields = map[string]any{}
	}
	it.Fields[key] = v
}

func Round(v float64, places int) float64 {
	p := math.Pow(10, float64(places))
	return math.Round(v*p) / p
}

func Clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func CloneItem(it Item) Item {
	cp := it
	cp.Fields = make(map[string]any, len(it.Fields))
	for k, v := range it.Fields {
		cp.Fields[k] = v
	}
	return cp
}
