package main

import (
	"strings"
	"testing"
)

func TestKilnLine(t *testing.T) {
	pages, err := LoadDir("data")
	if err != nil {
		t.Fatal(err)
	}
	got := Ask("what cone does the kiln top out at", pages)
	if got.Refused || !strings.Contains(got.Reply, "cone 6") {
		t.Fatalf("expected cone 6, got %#v", got)
	}
}

func TestLeagueRefuses(t *testing.T) {
	pages, err := LoadDir("data")
	if err != nil {
		t.Fatal(err)
	}
	if !Ask("who won the league", pages).Refused {
		t.Fatal("expected a refusal")
	}
}
