package ui

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// openOf returns the todos of l not done whose titles hold q.
func openOf(l []storeTodo, q string) []storeTodo {
	var out []storeTodo
	for _, t := range l {
		if !t.Done && strings.Contains(t.Title, q) {
			out = append(out, t)
		}
	}
	return out
}

// A list a memo derives, from a store and a signal, keeps its rows under
// ForStore as over a store (docs/ui/data.md, "Derived lists"): an item
// that changes under its key wakes its row's Select alone, where For
// makes the row anew; a filter that changes makes rows for the keys that
// come in alone. The rows' stores are read-only: a handler writes the
// model by key.
func TestForStoreOverAMemoKeepsRows(t *testing.T) {
	var l []storeTodo
	for i := range 6 {
		l = append(l, storeTodo{ID: i, Title: fmt.Sprintf("Todo %d", i)})
	}
	st := NewStore(l)
	query := NewSignal("")
	kept, selects, remade := 0, 0, 0
	tt := NewTester(func() {
		shown := NewMemoFunc(func() []storeTodo { return openOf(st.Get(), query.Get()) }, slices.Equal[[]storeTodo])
		Column().Children(func() {
			ForStore(shown, todoID, func(t *Store[storeTodo]) {
				kept++
				Text(t.Select(func(t *storeTodo) string { selects++; return "kept " + t.Title }))
			})
			// The same list as a function, with no memo.
			ForStore(func() []storeTodo { return openOf(st.Get(), query.Get()) }, todoID, func(t *Store[storeTodo]) {
				kept++
				Text(t.Select(func(t *storeTodo) string { selects++; return "func " + t.Title }))
			})
			For(shown, todoID, func(t storeTodo) {
				remade++
				Text("remade " + t.Title)
			})
		})
	}, 400, 800)
	if kept != 12 || remade != 6 {
		t.Fatalf("first frame: %d kept rows, %d remade rows made", kept, remade)
	}
	step := func(fn func()) (k, s, r int) {
		k0, s0, r0 := kept, selects, remade
		fn()
		tt.Frame()
		return kept - k0, selects - s0, remade - r0
	}

	k, s, r := step(func() { st.Update(func(l *[]storeTodo) { (*l)[2].Title = "Two" }) })
	if k != 0 || s != 2 || r != 1 || !tt.HasText("kept Two") || !tt.HasText("func Two") {
		t.Errorf("an item changed under its key: %d kept rows made, %d Selects run, %d remade; want 0, 2, 1", k, s, r)
	}
	k, s, r = step(func() { query.Set("Todo") })
	if k != 0 || s != 0 || r != 0 || tt.HasText("kept Two") {
		t.Errorf("a filter took one out: %d kept rows made, %d Selects run, %d remade; want 0, 0, 0", k, s, r)
	}
	k, _, _ = step(func() { query.Set("") })
	if k != 2 {
		t.Errorf("the filter let one back in: %d kept rows made, want 2 (one per ForStore)", k)
	}
	// Done takes a row out of each; nothing else is made.
	k, s, _ = step(func() { st.Update(func(l *[]storeTodo) { (*l)[4].Done = true }) })
	if k != 0 || s != 0 || tt.HasText("kept Todo 4") {
		t.Errorf("an item done: %d kept rows made, %d Selects run; want 0, 0", k, s)
	}
	if u, w := tt.Untracked(), tt.StoreWrites(); len(u) != 0 || len(w) != 0 {
		t.Errorf("reported %v %v", u, w)
	}
}
