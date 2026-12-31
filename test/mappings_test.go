package test

import (
	"errors"
	"shortitout/shorturl"
	"sync"
	"testing"
)

// Testing  Save and then Get
func TestSaveThenGet(t *testing.T) {
	// arrange
	s := shorturl.NewStore()

	// act
	if err := s.Save("abc1234", "https://go.dev"); err != nil {
		t.Fatalf("setup Save failed: %v", err)
	}

	got, ok := s.Get("abc1234")
	// assert
	if !ok {
		t.Fatal("Get: code not found after Save")
	}
	if got.LongURL != "https://go.dev" {
		t.Errorf("Get = %q, want %q", got, "https://go.dev")
	}
}

// testing if it saves duplicate code
func TestSaveDuplicateCode(t *testing.T) {
	// arrange
	s := shorturl.NewStore()

	// act
	// first save
	if err := s.Save("abc1234", "https://go.dev"); err != nil {
		t.Fatalf("setup Save failed: %v", err)
	}
	// second save
	err := s.Save("abc1234", "https://go.dev2")
	// assert
	if !errors.Is(err, shorturl.ErrAlreadyExists) {
		t.Errorf("Save duplicate error = %v, want %v", err, shorturl.ErrAlreadyExists)
	}
	// check if get the first url associated with the code
	got, ok := s.Get("abc1234")
	if !ok {
		t.Fatal("Get : code not found after save")
	}
	if got.LongURL != "https://go.dev" {
		t.Errorf("Get = %q, want %q", got, "https://go.dev")
	}

}

func TestGetUnknownCode(t *testing.T) {
	// arrange
	s := shorturl.NewStore()

	// act
	if err := s.Save("abc1234", "https://go.dev"); err != nil {
		t.Fatalf("setup Save failed: %v", err)
	}
	got, ok := s.Get("non-existent-code")

	// assert
	if ok || got.LongURL != "" {
		t.Errorf("Get(unknown) = (%q, %t), want (\"\", false)", got, ok)
	}

}

func TestSaveConcurrent(t *testing.T) {
	s := shorturl.NewStore()
	const goroutines = 100

	var wg sync.WaitGroup
	errs := make(chan error, goroutines)
	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- s.Save("abc1234", "https://go.dev")
		}()
	}
	wg.Wait()
	close(errs)

	saved := 0
	for err := range errs {
		switch {
		case err == nil:
			saved++
		case !errors.Is(err, shorturl.ErrAlreadyExists):
			t.Errorf("Save: unexpected error: %v", err)
		}
	}
	if saved != 1 {
		t.Errorf("successful saves = %d, want 1", saved)
	}
}
