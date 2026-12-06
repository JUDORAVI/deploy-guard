package app

import "testing"

func TestSeedEvaluates(t *testing.T) {
	items := Seed()
	if len(items) == 0 {
		t.Fatal("seed must not be empty")
	}
	for i := range items {
		if err := Evaluate(&items[i]); err != nil {
			t.Fatalf("evaluate %s: %v", items[i].Name, err)
		}
		if items[i].Status == "" {
			t.Fatalf("%s has empty status", items[i].Name)
		}
	}
}

func TestEveryAction(t *testing.T) {
	base := Seed()[0]
	for _, a := range Actions {
		it := CloneItem(base)
		if err := Evaluate(&it); err != nil {
			t.Fatalf("seed evaluate: %v", err)
		}
		if _, err := Act(&it, a.Key); err != nil {
			t.Fatalf("action %s: %v", a.Key, err)
		}
		if err := Evaluate(&it); err != nil {
			t.Fatalf("re-evaluate after %s: %v", a.Key, err)
		}
	}
}
