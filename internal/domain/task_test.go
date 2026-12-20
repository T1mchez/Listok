package domain

import "testing"

func TestValidate(t *testing.T) {
	a := Task{ID: "a", Title: "A", Start: 1}
	b := Task{ID: "b", Title: "B", Parent: "a"}
	if Validate([]Task{b, a}) != nil {
		t.Fatal("valid board")
	}
	for _, bad := range [][]Task{{a, a}, {b}, {a, {ID: "c", Title: "C", Start: 2}}, {{ID: "a", Title: "A", Done: 1}, b}, {a, b, {ID: "c", Title: "C", Parent: "b"}}, {{ID: "a", Title: " "}}} {
		if Validate(bad) == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
}
