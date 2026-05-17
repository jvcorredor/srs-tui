// Package cardcreate is the UI-free service that all card creation goes
// through. It generates a card via card.NewCard, derives the on-disk filename
// directly from the card's UUID v7 id as <id>.md, and atomically writes the
// file. It has no dependency on Bubble Tea or cobra, so the TUI, the CLI, and
// any future caller cannot drift in how cards are written.
//
// Because the filename is the card's id, two cards can never collide on disk:
// every card.NewCard call produces a fresh UUID v7. There is therefore no
// "already exists" check in the creation path.
package cardcreate

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/jvcorredor/srs-tui/internal/card"
	"github.com/jvcorredor/srs-tui/internal/store"
)

// Content carries the user-authored body of a card. Basic cards use Front and
// Back; cloze cards use Body. Fields belonging to the other card type are
// ignored.
type Content struct {
	Front string
	Back  string
	Body  string
}

// Result reports a successfully created card together with the path it was
// written to. The path is always <deckDir>/<card id>.md.
type Result struct {
	Card *card.Card
	Path string
}

// Create generates a new card of cardType in deckDir, populates it with tags
// and content, and atomically writes it as <id>.md, where id is the card's
// generated UUID v7. The deck directory must already exist; Create never
// creates it, and an unwritable or missing directory surfaces an error.
//
// Create returns the created card — with its FilePath set — together with the
// path it was written to.
func Create(deckDir string, cardType card.Type, tags []string, content Content) (*Result, error) {
	c := card.NewCard(cardType, time.Now())
	if tags != nil {
		c.Tags = tags
	}
	switch cardType {
	case card.Cloze:
		c.Body = content.Body
	default:
		c.Front = content.Front
		c.Back = content.Back
	}

	path := filepath.Join(deckDir, c.ID+".md")
	c.FilePath = path

	if err := store.AtomicWriteFile(path, c.Serialize()); err != nil {
		return nil, fmt.Errorf("cardcreate: %w", err)
	}

	return &Result{Card: c, Path: path}, nil
}
