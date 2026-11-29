package ports

import (
	"reflect"
	"testing"
)

func TestParseListAndRange(t *testing.T) {
	got, err := Parse("443,80,1-3", 0)
	if err != nil {
		t.Fatal(err)
	}
	want := []int{1, 2, 3, 80, 443}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestParseTop(t *testing.T) {
	got, err := Parse("top", 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0] != Top[0] {
		t.Fatalf("unexpected top: %v", got)
	}
}

func TestParseInvalid(t *testing.T) {
	if _, err := Parse("70000", 0); err == nil {
		t.Fatal("expected error for out-of-range port")
	}
}
