package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Amritheshmt22/todo-api-go/store"
)

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCRUDFlow(t *testing.T) {
	h := New(store.New())

	rec := do(t, h, "POST", "/todos", `{"title":"learn go"}`)
	if rec.Code != 201 || rec.Header().Get("Location") != "/todos/1" {
		t.Fatalf("create: %d %v", rec.Code, rec.Header())
	}
	rec = do(t, h, "GET", "/todos/1", "")
	var todo store.Todo
	json.Unmarshal(rec.Body.Bytes(), &todo)
	if rec.Code != 200 || todo.Title != "learn go" || todo.Done {
		t.Fatalf("get: %d %s", rec.Code, rec.Body)
	}
	rec = do(t, h, "PATCH", "/todos/1", `{"done":true}`)
	json.Unmarshal(rec.Body.Bytes(), &todo)
	if rec.Code != 200 || !todo.Done || todo.Title != "learn go" {
		t.Fatalf("patch: %d %s", rec.Code, rec.Body)
	}
	if rec = do(t, h, "GET", "/todos?done=true", ""); !strings.Contains(rec.Body.String(), "learn go") {
		t.Fatalf("filter: %s", rec.Body)
	}
	if rec = do(t, h, "GET", "/todos?done=false", ""); strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Fatalf("filter false: %s", rec.Body)
	}
	if rec = do(t, h, "DELETE", "/todos/1", ""); rec.Code != 204 {
		t.Fatalf("delete: %d", rec.Code)
	}
	if rec = do(t, h, "GET", "/todos/1", ""); rec.Code != 404 {
		t.Fatalf("after delete: %d", rec.Code)
	}
}

func TestBadRequests(t *testing.T) {
	h := New(store.New())
	cases := []struct {
		method, path, body string
		want               int
	}{
		{"POST", "/todos", `{"title":""}`, 400},
		{"POST", "/todos", `not json`, 400},
		{"POST", "/todos", `{"title":"a","extra":1}`, 400},
		{"GET", "/todos?done=maybe", "", 400},
		{"GET", "/todos/abc", "", 404},
		{"GET", "/todos/42", "", 404},
		{"PATCH", "/todos/42", `{"done":true}`, 404},
		{"PUT", "/todos", "", 405},
		{"POST", "/todos/1", "", 405},
	}
	for _, c := range cases {
		if rec := do(t, h, c.method, c.path, c.body); rec.Code != c.want {
			t.Errorf("%s %s %q: got %d want %d", c.method, c.path, c.body, rec.Code, c.want)
		}
	}
}
