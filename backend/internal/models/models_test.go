package models

import "testing"

func TestGet(t *testing.T) {
	model, ok := Get("petal-1-150m")
	if !ok {
		t.Fatal("petal-1-150m not found")
	}
	if model.Name != "Petal 1 150M" || model.Parameters != "150M" || model.ContextTokens != 512 {
		t.Fatalf("model = %+v", model)
	}
	if _, ok := Get("petal-1000m"); ok {
		t.Fatal("unknown model resolved")
	}
}

func TestMaxContextChars(t *testing.T) {
	if got, want := (Model{ContextTokens: 1024}).MaxContextChars(), 4096; got != want {
		t.Fatalf("MaxContextChars = %d, want %d", got, want)
	}
}
