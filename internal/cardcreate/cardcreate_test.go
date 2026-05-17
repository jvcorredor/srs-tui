// Package cardcreate_test exercises the card-creation service through its
// public Create function, verifying that cards are written as <id>.md, that
// the filename matches the card's frontmatter id, that quick successive
// creations never collide, and that an unwritable deck directory errors.
package cardcreate_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/jvcorredor/srs-tui/internal/card"
	"github.com/jvcorredor/srs-tui/internal/cardcreate"
)

// TestCreateWritesCardByID covers the happy path for both card types: the file
// lands at <id>.md, parses back, and its frontmatter id is a UUID v7 that
// matches the filename and the returned card.
func TestCreateWritesCardByID(t *testing.T) {
	tests := []struct {
		name     string
		cardType card.Type
		tags     []string
		content  cardcreate.Content
	}{
		{
			name:     "basic card",
			cardType: card.Basic,
			tags:     []string{"go", "testing"},
			content:  cardcreate.Content{Front: "What is t.Run?\n", Back: "A subtest.\n"},
		},
		{
			name:     "cloze card",
			cardType: card.Cloze,
			tags:     []string{"spanish"},
			content:  cardcreate.Content{Body: "{{c1::ser}} is for permanent traits.\n"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deckDir := t.TempDir()

			res, err := cardcreate.Create(deckDir, tt.cardType, tt.tags, tt.content)
			if err != nil {
				t.Fatalf("Create returned error: %v", err)
			}

			// The returned path is <deckDir>/<id>.md.
			wantPath := filepath.Join(deckDir, res.Card.ID+".md")
			if res.Path != wantPath {
				t.Errorf("Path = %q, want %q", res.Path, wantPath)
			}

			// The on-disk filename matches the card's frontmatter id.
			base := strings.TrimSuffix(filepath.Base(res.Path), ".md")
			if base != res.Card.ID {
				t.Errorf("filename %q does not match card id %q", base, res.Card.ID)
			}

			// The id is a UUID v7.
			id, err := uuid.Parse(res.Card.ID)
			if err != nil {
				t.Fatalf("card id %q is not a valid UUID: %v", res.Card.ID, err)
			}
			if v := id.Version(); v != 7 {
				t.Errorf("card id version = %d, want 7", v)
			}

			// The file parses back and round-trips its identity and content.
			got, err := card.ParseFile(res.Path)
			if err != nil {
				t.Fatalf("ParseFile(%q): %v", res.Path, err)
			}
			if got == nil {
				t.Fatalf("ParseFile(%q) returned nil card", res.Path)
			}
			if got.ID != res.Card.ID {
				t.Errorf("parsed id = %q, want %q", got.ID, res.Card.ID)
			}
			if got.Type != tt.cardType {
				t.Errorf("parsed type = %q, want %q", got.Type, tt.cardType)
			}
			if !equalStrings(got.Tags, tt.tags) {
				t.Errorf("parsed tags = %v, want %v", got.Tags, tt.tags)
			}
			switch tt.cardType {
			case card.Cloze:
				if got.Body != tt.content.Body {
					t.Errorf("parsed body = %q, want %q", got.Body, tt.content.Body)
				}
			default:
				if got.Front != tt.content.Front {
					t.Errorf("parsed front = %q, want %q", got.Front, tt.content.Front)
				}
				if got.Back != tt.content.Back {
					t.Errorf("parsed back = %q, want %q", got.Back, tt.content.Back)
				}
			}
		})
	}
}

// TestCreateNoCollision verifies that two creations in quick succession produce
// two distinct files — the property that makes the old slug "already exists"
// check unnecessary.
func TestCreateNoCollision(t *testing.T) {
	deckDir := t.TempDir()

	const n = 50
	seen := make(map[string]bool, n)
	for i := 0; i < n; i++ {
		res, err := cardcreate.Create(deckDir, card.Basic, nil, cardcreate.Content{Front: "q\n", Back: "a\n"})
		if err != nil {
			t.Fatalf("Create #%d returned error: %v", i, err)
		}
		if seen[res.Path] {
			t.Fatalf("Create #%d reused path %q", i, res.Path)
		}
		seen[res.Path] = true
	}
	if len(seen) != n {
		t.Errorf("created %d distinct files, want %d", len(seen), n)
	}
}

// TestCreateUnwritableDeckDir verifies that a missing deck directory surfaces
// an error rather than silently succeeding. Create never creates the deck.
func TestCreateUnwritableDeckDir(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "no-such-deck")

	if _, err := cardcreate.Create(missing, card.Basic, nil, cardcreate.Content{Front: "q\n", Back: "a\n"}); err == nil {
		t.Fatal("Create into a missing deck directory should error, got nil")
	}
}

// TestOldSlugFilenamesStillParse is a non-regression check: cards written under
// the old slug-based naming scheme (rather than <id>.md) must still load and
// parse. Only the creation filename changes; ParseFile is path-agnostic.
func TestOldSlugFilenamesStillParse(t *testing.T) {
	deckDir := t.TempDir()
	legacyPath := filepath.Join(deckDir, "ser-vs-estar.md")

	legacy := []byte("---\n" +
		"schema: 1\n" +
		"id: 01923f44-5a06-7d2e-8c9f-1b2d3e4f5a6b\n" +
		"type: basic\n" +
		"created: 2026-01-01T00:00:00Z\n" +
		"tags: []\n" +
		"---\n\n" +
		"## Front\n\nWhen do you use ser?\n\n## Back\n\nPermanent traits.\n")
	if err := os.WriteFile(legacyPath, legacy, 0o644); err != nil {
		t.Fatalf("writing legacy card: %v", err)
	}

	got, err := card.ParseFile(legacyPath)
	if err != nil {
		t.Fatalf("ParseFile(%q): %v", legacyPath, err)
	}
	if got == nil {
		t.Fatalf("ParseFile(%q) returned nil for a valid legacy card", legacyPath)
	}
	if got.ID != "01923f44-5a06-7d2e-8c9f-1b2d3e4f5a6b" {
		t.Errorf("parsed id = %q, want the legacy id", got.ID)
	}
	if got.Front != "When do you use ser?\n" {
		t.Errorf("parsed front = %q", got.Front)
	}
}

// equalStrings reports whether a and b contain the same elements in order,
// treating nil and empty slices as equal.
func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
