package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var wordRe = regexp.MustCompile(`[a-z0-9']+`)

var stop = map[string]bool{
	"the": true, "a": true, "an": true, "who": true, "is": true,
	"on": true, "this": true, "what": true, "when": true, "does": true,
}

func tokens(text string) []string {
	raw := wordRe.FindAllString(strings.ToLower(text), -1)
	out := make([]string, 0, len(raw))
	for _, word := range raw {
		if !stop[word] {
			out = append(out, word)
		}
	}
	return out
}

type Page struct {
	Name string
	Body string
}

func LoadDir(dir string) ([]Page, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var pages []Page
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".txt") {
			continue
		}
		body, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		pages = append(pages, Page{Name: entry.Name(), Body: strings.TrimSpace(string(body))})
	}
	return pages, nil
}

type Answer struct {
	Reply   string `json:"reply"`
	Source  string `json:"source,omitempty"`
	Refused bool   `json:"refused"`
}

func Ask(question string, pages []Page) Answer {
	wanted := tokens(question)
	bestScore := 0.0
	var best Page
	for _, page := range pages {
		have := map[string]bool{}
		for _, word := range tokens(page.Body) {
			have[word] = true
		}
		overlap := 0
		for _, word := range wanted {
			if have[word] {
				overlap++
			}
		}
		score := 0.0
		if len(wanted) > 0 {
			score = float64(overlap) / float64(len(wanted))
		}
		if score > bestScore {
			bestScore = score
			best = page
		}
	}
	if best.Body == "" || bestScore < 0.34 {
		return Answer{Reply: "I won't guess. That isn't in the hearth notes.", Refused: true}
	}
	line := strings.Split(best.Body, "\n")[0]
	return Answer{Reply: line, Source: best.Name, Refused: false}
}
