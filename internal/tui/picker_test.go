package tui_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jvcorredor/srs-tui/internal/card"
	"github.com/jvcorredor/srs-tui/internal/deck"
	"github.com/jvcorredor/srs-tui/internal/fsrs"
	"github.com/jvcorredor/srs-tui/internal/store"
	"github.com/jvcorredor/srs-tui/internal/tui"
)

// basicItem builds a single basic ReviewItem for tests.
func pickerBasicItem(id, front, back string) deck.ReviewItem {
	return deck.ReviewItem{
		Card: &card.Card{Meta: card.Meta{ID: id, Type: card.Basic}, Front: front, Back: back},
	}
}

// pickerFakeRateFunc is a stub RateFunc for picker tests.
func pickerFakeRateFunc(item *deck.ReviewItem, rating int, now time.Time) (fsrs.CardState, []fsrs.IntervalPreview, store.LogEntry, error) {
	next := fsrs.CardState{State: fsrs.StateLearning, Stability: 1.5}
	previews := []fsrs.IntervalPreview{
		{Rating: 1, State: fsrs.StateLearning, Interval: 1 * time.Minute},
		{Rating: 2, State: fsrs.StateLearning, Interval: 5 * time.Minute},
		{Rating: 3, State: fsrs.StateLearning, Interval: 10 * time.Minute},
		{Rating: 4, State: fsrs.StateReview, Interval: 24 * time.Hour},
	}
	entry := store.LogEntry{Schema: 1, TS: now, CardID: item.Card.ID, Rating: rating, Prev: fsrs.CardState{State: fsrs.StateNew}, Next: next}
	return next, previews, entry, nil
}

// asPicker asserts that a tea.Model is a tui.PickerModel and returns it.
func asPicker(m tea.Model) tui.PickerModel {
	return m.(tui.PickerModel)
}

// TestPickerEmptyStateShowsFriendlyMessage verifies that the picker displays
// a helpful message when there are no decks, pointing the user at the N
// keybinding and srs init.
func TestPickerEmptyStateShowsFriendlyMessage(t *testing.T) {
	m := tui.NewPickerModel(nil, nil)
	view := m.View()
	if !strings.Contains(view, "srs init") {
		t.Errorf("empty picker should mention 'srs init', got:\n%s", view)
	}
	if !strings.Contains(view, "`N`") {
		t.Errorf("empty picker should mention the N keybinding, got:\n%s", view)
	}
}

// TestPickerQuitOnQ verifies that pressing 'q' on the picker returns a
// tea.Quit command.
func TestPickerQuitOnQ(t *testing.T) {
	m := tui.NewPickerModel(nil, nil)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Error("q should trigger quit on picker")
	}
}

// TestPickerQuitOnCtrlC verifies that Ctrl+C quits the picker from every
// state — the empty picker, a populated picker, and the open deck-name
// creation overlay.
func TestPickerQuitOnCtrlC(t *testing.T) {
	ctrlC := tea.KeyMsg{Type: tea.KeyCtrlC}

	t.Run("empty picker", func(t *testing.T) {
		m := tui.NewPickerModel(nil, nil)
		if _, cmd := m.Update(ctrlC); cmd == nil {
			t.Error("ctrl+c should quit the empty picker")
		}
	})

	t.Run("populated picker", func(t *testing.T) {
		decks := []tui.DeckEntry{{Name: "french", Path: "/tmp/french", DueCount: 5}}
		m := tui.NewPickerModel(decks, nil)
		if _, cmd := m.Update(ctrlC); cmd == nil {
			t.Error("ctrl+c should quit the populated picker")
		}
	})

	t.Run("deck-name overlay", func(t *testing.T) {
		decks := []tui.DeckEntry{{Name: "french", Path: "/tmp/french"}}
		m := tui.NewPickerModel(decks, nil, tui.WithDecksRoot(t.TempDir()))
		m = pressN(m)
		if _, cmd := m.Update(ctrlC); cmd == nil {
			t.Error("ctrl+c should quit while the deck-name overlay is open")
		}
	})
}

// TestPickerShowsDeckNameAndDueCount verifies that the picker view includes
// each deck's name and its due-card count when decks are present.
func TestPickerShowsDeckNameAndDueCount(t *testing.T) {
	decks := []tui.DeckEntry{
		{Name: "french", Path: "/tmp/french", DueCount: 5},
		{Name: "golang", Path: "/tmp/golang", DueCount: 0},
	}
	m := tui.NewPickerModel(decks, nil)
	view := m.View()
	if !strings.Contains(view, "french") {
		t.Errorf("picker should show deck name 'french', got:\n%s", view)
	}
	if !strings.Contains(view, "golang") {
		t.Errorf("picker should show deck name 'golang', got:\n%s", view)
	}
	if !strings.Contains(view, "5") {
		t.Errorf("picker should show due count for french, got:\n%s", view)
	}
}

// TestPickerNavigateDownWithJ verifies that pressing 'j' moves the cursor
// down to the next deck in the list.
func TestPickerNavigateDownWithJ(t *testing.T) {
	decks := []tui.DeckEntry{
		{Name: "french", Path: "/tmp/french", DueCount: 5},
		{Name: "golang", Path: "/tmp/golang", DueCount: 3},
	}
	m := tui.NewPickerModel(decks, nil)
	if m.SelectedIndex() != 0 {
		t.Errorf("initial selection = %d, want 0", m.SelectedIndex())
	}
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = asPicker(updated)
	if m.SelectedIndex() != 1 {
		t.Errorf("after j, selection = %d, want 1", m.SelectedIndex())
	}
}

// TestPickerNavigateUpWithK verifies that pressing 'k' moves the cursor
// up to the previous deck in the list.
func TestPickerNavigateUpWithK(t *testing.T) {
	decks := []tui.DeckEntry{
		{Name: "french", Path: "/tmp/french", DueCount: 5},
		{Name: "golang", Path: "/tmp/golang", DueCount: 3},
	}
	m := tui.NewPickerModel(decks, nil)
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = asPicker(updated)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
	m = asPicker(updated)
	if m.SelectedIndex() != 0 {
		t.Errorf("after j then k, selection = %d, want 0", m.SelectedIndex())
	}
}

// TestPickerSelectCallsOnSelect verifies that pressing Enter calls the
// OnSelect callback with the currently selected deck entry.
func TestPickerSelectCallsOnSelect(t *testing.T) {
	decks := []tui.DeckEntry{
		{Name: "french", Path: "/tmp/french", DueCount: 5},
		{Name: "golang", Path: "/tmp/golang", DueCount: 3},
	}
	var selected tui.DeckEntry
	m := tui.NewPickerModel(decks, func(e tui.DeckEntry, _ tea.Model) (tea.Model, tea.Cmd) {
		selected = e
		return nil, nil
	})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if selected.Name != "french" {
		t.Errorf("onSelect called with %q, want %q", selected.Name, "french")
	}
}

// TestPickerQuitOnQWithDecks verifies that pressing 'q' on a non-empty
// picker returns a tea.Quit command.
func TestPickerQuitOnQWithDecks(t *testing.T) {
	decks := []tui.DeckEntry{
		{Name: "french", Path: "/tmp/french", DueCount: 5},
	}
	m := tui.NewPickerModel(decks, nil)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Error("q should trigger quit on non-empty picker")
	}
}

// TestPickerSelectTransitionsToReviewModel verifies that selecting a deck
// via Enter returns a ReviewModel through the OnSelectFunc callback.
func TestPickerSelectTransitionsToReviewModel(t *testing.T) {
	decks := []tui.DeckEntry{
		{Name: "french", Path: "/tmp/french", DueCount: 1},
	}
	var modelReturned tea.Model
	m := tui.NewPickerModel(decks, func(e tui.DeckEntry, _ tea.Model) (tea.Model, tea.Cmd) {
		items := []deck.ReviewItem{pickerBasicItem("1", "Q", "A")}
		review := tui.NewReviewModel(items, pickerFakeRateFunc, tui.WithRenderStyle("dark"))
		modelReturned = review
		return review, nil
	})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if modelReturned == nil {
		t.Fatal("onSelect should have been called")
	}
	if _, ok := modelReturned.(tui.ReviewModel); !ok {
		t.Errorf("expected tui.ReviewModel, got %T", modelReturned)
	}
}

// typePicker feeds each rune of s to the model as a key message, mimicking a
// user typing into the deck-name textinput.
func typePicker(m tui.PickerModel, s string) tui.PickerModel {
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)})
	return asPicker(updated)
}

// pressN sends a Shift+N key message to the model.
func pressN(m tui.PickerModel) tui.PickerModel {
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'N'}})
	return asPicker(updated)
}

// TestPickerNActivatesTextinput verifies that pressing N opens the inline
// deck-name textinput overlay.
func TestPickerNActivatesTextinput(t *testing.T) {
	decks := []tui.DeckEntry{{Name: "french", Path: "/tmp/french"}}
	m := tui.NewPickerModel(decks, nil, tui.WithDecksRoot(t.TempDir()))
	m = pressN(m)
	if !strings.Contains(m.View(), "New deck") {
		t.Errorf("after N, view should show the deck-name input, got:\n%s", m.View())
	}
}

// TestPickerCreateDeckAddsToListAndJumpsCursor verifies that submitting a
// deck name creates the directory and opens the card type-selection screen
// for the new deck (US 19). Pressing Esc there returns to the picker with the
// new deck added to the list and the cursor moved onto it.
func TestPickerCreateDeckAddsToListAndJumpsCursor(t *testing.T) {
	root := t.TempDir()
	decks := []tui.DeckEntry{
		{Name: "french", Path: filepath.Join(root, "french")},
		{Name: "golang", Path: filepath.Join(root, "golang")},
	}
	m := tui.NewPickerModel(decks, nil, tui.WithDecksRoot(root))
	m = pressN(m)
	m = typePicker(m, "Spanish Vocab")
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	deckDir := filepath.Join(root, "spanish-vocab")
	if info, err := os.Stat(deckDir); err != nil || !info.IsDir() {
		t.Fatalf("deck directory %s should exist, err=%v", deckDir, err)
	}
	cc, ok := updated.(tui.CardCreateModel)
	if !ok {
		t.Fatalf("deck creation should open the card type-selection screen, got %T", updated)
	}
	if !strings.Contains(cc.View(), "spanish-vocab") {
		t.Errorf("type-selection screen should name the new deck, got:\n%s", cc.View())
	}

	back, _ := cc.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = asPicker(back)
	if !strings.Contains(m.View(), "spanish-vocab") {
		t.Errorf("new deck should appear in picker list, got:\n%s", m.View())
	}
	if m.SelectedIndex() != 2 {
		t.Errorf("cursor should be on the new deck (index 2), got %d", m.SelectedIndex())
	}
}

// TestPickerCreateFirstDeckFromEmpty verifies that N works on the empty
// picker, creates the very first deck, and opens the card type-selection
// screen so the user can immediately add a card to it.
func TestPickerCreateFirstDeckFromEmpty(t *testing.T) {
	root := t.TempDir()
	m := tui.NewPickerModel(nil, nil, tui.WithDecksRoot(root))
	m = pressN(m)
	m = typePicker(m, "my first deck")
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	if info, err := os.Stat(filepath.Join(root, "my-first-deck")); err != nil || !info.IsDir() {
		t.Fatalf("first deck directory should exist, err=%v", err)
	}
	cc, ok := updated.(tui.CardCreateModel)
	if !ok {
		t.Fatalf("deck creation should open the card type-selection screen, got %T", updated)
	}
	if !strings.Contains(cc.View(), "my-first-deck") {
		t.Errorf("type-selection screen should name the new deck, got:\n%s", cc.View())
	}

	back, _ := cc.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if !strings.Contains(asPicker(back).View(), "my-first-deck") {
		t.Errorf("first deck should appear in picker list, got:\n%s", asPicker(back).View())
	}
}

// TestPickerEscDismissesTextinput verifies that Esc cancels the deck-name
// overlay and returns to the normal picker without creating anything.
func TestPickerEscDismissesTextinput(t *testing.T) {
	root := t.TempDir()
	decks := []tui.DeckEntry{{Name: "french", Path: filepath.Join(root, "french")}}
	m := tui.NewPickerModel(decks, nil, tui.WithDecksRoot(root))
	m = pressN(m)
	m = typePicker(m, "discarded")
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = asPicker(updated)

	if strings.Contains(m.View(), "New deck") {
		t.Errorf("Esc should dismiss the deck-name input, got:\n%s", m.View())
	}
	if _, err := os.Stat(filepath.Join(root, "discarded")); !os.IsNotExist(err) {
		t.Errorf("Esc should not create a deck directory")
	}
}

// TestPickerLowercaseNDoesNothingOnEmpty verifies that the lowercase n key
// does nothing on the empty picker.
func TestPickerLowercaseNDoesNothingOnEmpty(t *testing.T) {
	m := tui.NewPickerModel(nil, nil, tui.WithDecksRoot(t.TempDir()))
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	m = asPicker(updated)
	if strings.Contains(m.View(), "New deck") {
		t.Errorf("lowercase n should not open the deck-name input, got:\n%s", m.View())
	}
}

// TestPickerRefreshUpdatesDueCounts verifies that a RefreshMsg rebuilds the
// deck list with the due-counts returned by the refresh function.
func TestPickerRefreshUpdatesDueCounts(t *testing.T) {
	decks := []tui.DeckEntry{{Name: "french", Path: "/tmp/french", DueCount: 2}}
	refreshed := []tui.DeckEntry{{Name: "french", Path: "/tmp/french", DueCount: 9}}
	m := tui.NewPickerModel(decks, nil, tui.WithRefresh(func() []tui.DeckEntry {
		return refreshed
	}))
	if !strings.Contains(m.View(), "2 cards due") {
		t.Fatalf("picker should start with the original due count, got:\n%s", m.View())
	}

	updated, _ := m.Update(tui.RefreshMsg{})
	m = asPicker(updated)
	if !strings.Contains(m.View(), "9 cards due") {
		t.Errorf("RefreshMsg should rebuild the list with current due counts, got:\n%s", m.View())
	}
}

// TestPickerRefreshRebuildsDeckList verifies that a RefreshMsg picks up decks
// that were created since the picker was built.
func TestPickerRefreshRebuildsDeckList(t *testing.T) {
	decks := []tui.DeckEntry{{Name: "french", Path: "/tmp/french", DueCount: 1}}
	refreshed := []tui.DeckEntry{
		{Name: "french", Path: "/tmp/french", DueCount: 1},
		{Name: "spanish", Path: "/tmp/spanish", DueCount: 4},
	}
	m := tui.NewPickerModel(decks, nil, tui.WithRefresh(func() []tui.DeckEntry {
		return refreshed
	}))

	updated, _ := m.Update(tui.RefreshMsg{})
	m = asPicker(updated)
	if !strings.Contains(m.View(), "spanish") {
		t.Errorf("refresh should add newly discovered decks, got:\n%s", m.View())
	}
}

// TestPickerRefreshKeepsCursorOnSameDeck verifies that a refresh leaves the
// cursor on the deck it was on, rather than jumping back to the top.
func TestPickerRefreshKeepsCursorOnSameDeck(t *testing.T) {
	decks := []tui.DeckEntry{
		{Name: "french", Path: "/tmp/french", DueCount: 1},
		{Name: "golang", Path: "/tmp/golang", DueCount: 1},
	}
	refreshed := []tui.DeckEntry{
		{Name: "french", Path: "/tmp/french", DueCount: 1},
		{Name: "golang", Path: "/tmp/golang", DueCount: 0},
	}
	m := tui.NewPickerModel(decks, nil, tui.WithRefresh(func() []tui.DeckEntry {
		return refreshed
	}))

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = asPicker(updated)
	if m.SelectedIndex() != 1 {
		t.Fatalf("cursor should be on golang before refresh, got %d", m.SelectedIndex())
	}

	updated, _ = m.Update(tui.RefreshMsg{})
	m = asPicker(updated)
	if m.SelectedIndex() != 1 {
		t.Errorf("refresh should keep the cursor on golang, got index %d", m.SelectedIndex())
	}
}

// TestPickerRefreshToZeroDecksShowsEmptyState verifies that refreshing when
// every deck has been removed falls back to the empty-state message.
func TestPickerRefreshToZeroDecksShowsEmptyState(t *testing.T) {
	decks := []tui.DeckEntry{{Name: "french", Path: "/tmp/french", DueCount: 1}}
	m := tui.NewPickerModel(decks, nil, tui.WithRefresh(func() []tui.DeckEntry {
		return nil
	}))

	updated, _ := m.Update(tui.RefreshMsg{})
	m = asPicker(updated)
	if !strings.Contains(m.View(), "No decks found") {
		t.Errorf("refresh to zero decks should show the empty state, got:\n%s", m.View())
	}
}

// TestPickerRefreshFromEmptyPopulatesList verifies that a RefreshMsg on an
// empty picker discovers decks created since startup.
func TestPickerRefreshFromEmptyPopulatesList(t *testing.T) {
	refreshed := []tui.DeckEntry{{Name: "french", Path: "/tmp/french", DueCount: 3}}
	m := tui.NewPickerModel(nil, nil, tui.WithRefresh(func() []tui.DeckEntry {
		return refreshed
	}))

	updated, _ := m.Update(tui.RefreshMsg{})
	m = asPicker(updated)
	if !strings.Contains(m.View(), "french") {
		t.Errorf("refresh should populate a previously empty picker, got:\n%s", m.View())
	}
}

// TestPickerRefreshWithoutFuncIsNoop verifies that a RefreshMsg is harmless
// when no refresh function was configured.
func TestPickerRefreshWithoutFuncIsNoop(t *testing.T) {
	decks := []tui.DeckEntry{{Name: "french", Path: "/tmp/french", DueCount: 2}}
	m := tui.NewPickerModel(decks, nil)

	updated, cmd := m.Update(tui.RefreshMsg{})
	m = asPicker(updated)
	if cmd != nil {
		t.Errorf("RefreshMsg without a refresh func should produce no command")
	}
	if !strings.Contains(m.View(), "2 cards due") {
		t.Errorf("RefreshMsg without a refresh func should leave the list unchanged, got:\n%s", m.View())
	}
}

// TestPickerShortHelpListsNewCardAndDeckKeys verifies that the picker's short
// help registers the n (new card) and N (new deck) keybindings.
func TestPickerShortHelpListsNewCardAndDeckKeys(t *testing.T) {
	decks := []tui.DeckEntry{{Name: "french", Path: "/tmp/french", DueCount: 2}}
	m := tui.NewPickerModel(decks, nil)
	// Widen the picker so the short help is not truncated.
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m = asPicker(updated)

	view := m.View()
	if !strings.Contains(view, "new card") {
		t.Errorf("picker help should list the 'n' new-card binding, got:\n%s", view)
	}
	if !strings.Contains(view, "new deck") {
		t.Errorf("picker help should list the 'N' new-deck binding, got:\n%s", view)
	}
}

// TestPickerHelpTogglesOnQuestionMark verifies that pressing '?' expands and
// then collapses the picker's help view.
func TestPickerHelpTogglesOnQuestionMark(t *testing.T) {
	decks := []tui.DeckEntry{{Name: "french", Path: "/tmp/french", DueCount: 2}}
	m := tui.NewPickerModel(decks, nil)
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m = asPicker(updated)
	collapsed := m.View()

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	m = asPicker(updated)
	expanded := m.View()
	if expanded == collapsed {
		t.Fatalf("pressing ? should toggle the help view, but View() was unchanged")
	}
	if !strings.Contains(expanded, "review deck") {
		t.Errorf("expanded help should list every keybinding, got:\n%s", expanded)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	m = asPicker(updated)
	if m.View() != collapsed {
		t.Errorf("pressing ? again should restore the collapsed help view")
	}
}
