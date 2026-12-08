package store

import (
	"path/filepath"
	"sync"
	"testing"
)

func TestCreateGetList(t *testing.T) {
	s := New()
	a, _ := s.Create("  buy milk ")
	b, _ := s.Create("write code")
	if a.Title != "buy milk" || a.ID != 1 || b.ID != 2 {
		t.Fatalf("unexpected: %+v %+v", a, b)
	}
	got, err := s.Get(2)
	if err != nil || got.Title != "write code" {
		t.Fatalf("get: %+v %v", got, err)
	}
	if len(s.List(nil)) != 2 {
		t.Fatal("expected 2 todos")
	}
}

func TestValidation(t *testing.T) {
	s := New()
	if _, err := s.Create("   "); err != ErrInvalid {
		t.Fatalf("got %v", err)
	}
	long := make([]byte, 201)
	for i := range long {
		long[i] = 'x'
	}
	if _, err := s.Create(string(long)); err != ErrInvalid {
		t.Fatalf("got %v", err)
	}
}

func TestUpdateAndFilter(t *testing.T) {
	s := New()
	s.Create("a")
	s.Create("b")
	yes, title := true, "renamed"
	if _, err := s.Update(1, &title, &yes); err != nil {
		t.Fatal(err)
	}
	if got := s.List(&yes); len(got) != 1 || got[0].Title != "renamed" {
		t.Fatalf("done filter: %+v", got)
	}
	no := false
	if got := s.List(&no); len(got) != 1 || got[0].ID != 2 {
		t.Fatalf("not-done filter: %+v", got)
	}
	empty := ""
	if _, err := s.Update(1, &empty, nil); err != ErrInvalid {
		t.Fatalf("got %v", err)
	}
	if _, err := s.Update(99, nil, &yes); err != ErrNotFound {
		t.Fatalf("got %v", err)
	}
}

func TestDelete(t *testing.T) {
	s := New()
	s.Create("a")
	if err := s.Delete(1); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(1); err != ErrNotFound {
		t.Fatalf("got %v", err)
	}
	c, _ := s.Create("b")
	if c.ID != 2 {
		t.Fatalf("ids must not be reused, got %d", c.ID)
	}
}

func TestSaveLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todos.json")
	s := New()
	s.Create("one")
	s.Create("two")
	yes := true
	s.Update(2, nil, &yes)
	if err := s.Save(path); err != nil {
		t.Fatal(err)
	}
	s2 := New()
	if err := s2.Load(path); err != nil {
		t.Fatal(err)
	}
	if got := s2.List(nil); len(got) != 2 || !got[1].Done {
		t.Fatalf("loaded: %+v", got)
	}
	n, _ := s2.Create("three")
	if n.ID != 3 {
		t.Fatalf("next id after load should be 3, got %d", n.ID)
	}
}

func TestLoadMissingFile(t *testing.T) {
	if err := New().Load(filepath.Join(t.TempDir(), "none.json")); err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentCreate(t *testing.T) {
	s := New()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); s.Create("x") }()
	}
	wg.Wait()
	if len(s.List(nil)) != 50 {
		t.Fatal("lost writes")
	}
}
