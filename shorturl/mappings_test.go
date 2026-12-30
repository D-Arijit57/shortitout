package shorturl

import (
	"errors"
	"testing"
)

// Testing  Save and then Get
func TestSaveThenGet(t *testing.T) {
	// arrange
	s := NewStore()

	// act
	if err := s.Save("abc1234", "https://go.dev"); err != nil {
		t.Fatalf("setup Save failed: %v", err)
	}

	got, ok := s.Get("abc1234")
	// assert
	if !ok {
		t.Fatal("Get: code not found after Save")
	}
	if got != "https://go.dev" {
		t.Errorf("Get = %q, want %q", got, "https://go.dev")
	}
}

// testing if it saves duplicate code
func TestSaveDuplicateCode(t *testing.T) {
	// arrange
	s := NewStore()

	// act
	// first save
	if err := s.Save("abc1234", "https://go.dev"); err != nil {
		t.Fatalf("setup Save failed: %v", err)
	}
	// second save
	err := s.Save("abc1234", "https://go.dev2")
	// assert
	if !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("Save duplicate error = %v, want %v", err, ErrAlreadyExists)
	}
	// check if get the first url associated with the code
	got, ok := s.Get("abc1234")
	if !ok {
		t.Fatal("Get : code not found after save")
	}
	if got != "https://go.dev" {
		t.Errorf("Get = %q, want %q", got, "https://go.dev")
	}

}

func TestGetUnknownCode(t *testing.T) {
	// arrange
	s := NewStore()

	// act
	if err := s.Save("abc1234", "https://go.dev"); err != nil {
		t.Fatalf("setup Save failed: %v", err)
	}
	got, ok := s.Get("non-existent-code")

	// assert
	if ok && got != "https://go.dev" {
		t.Errorf("Get(\"nonexistent\") = (%q, true), want (\"\", false)", got)
	}

}
