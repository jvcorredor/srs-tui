package tui_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jvcorredor/srs-tui/internal/card"
	"github.com/jvcorredor/srs-tui/internal/tui"
)

// asCardCreate asserts that a tea.Model is a tui.CardCreateModel and returns it.
func asCardCreate(t *testing.T, m tea.Model) tui.CardCreateModel {
	t.Helper()
	cc, ok := m.(tui.CardCreateModel)
	if !ok {
		t.Fatalf("expected tui.CardCreateModel, got %T", m)
	}
	return cc
}

// openTypeSelect builds a picker holding one deck, presses 'n', and returns the
// resulting card type-selection model together with the deck's directory path.
func openTypeSelect(t *testing.T, deckName string) (tui.CardCreateModel, string) {
	t.Helper()
	root := t.TempDir()
	deckPath := filepath.Join(root, deckName)
	if err := os.MkdirAll(deckPath, 0o755); err != nil {
		t.Fatal(err)
	}
	decks := []tui.DeckEntry{{Name: deckName, Path: deckPath}}
	p := tui.NewPickerModel(decks, nil, tui.WithDecksRoot(root))
	updated, _ := p.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	return asCardCreate(t, updated), deckPath
}

// openBasicForm opens the type-selection screen and presses 'b' to reach the
// basic-card form.
func openBasicForm(t *testing.T, deckName string) (tui.CardCreateModel, string) {
	t.Helper()
	cc, deckPath := openTypeSelect(t, deckName)
	updated, _ := cc.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}})
	return asCardCreate(t, updated), deckPath
}

// sendKey feeds msg to the model and returns it as a CardCreateModel.
func sendKey(t *testing.T, cc tui.CardCreateModel, msg tea.KeyMsg) tui.CardCreateModel {
	t.Helper()
	updated, _ := cc.Update(msg)
	return asCardCreate(t, updated)
}

// typeText feeds the runes of s into the model as a single key message.
func typeText(t *testing.T, cc tui.CardCreateModel, s string) tui.CardCreateModel {
	t.Helper()
	return sendKey(t, cc, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)})
}

// fillBasicForm types name, front, and back into a freshly focused basic form,
// using Tab to advance between fields.
func fillBasicForm(t *testing.T, cc tui.CardCreateModel, name, front, back string) tui.CardCreateModel {
	t.Helper()
	cc = typeText(t, cc, name)
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // name -> tags
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // tags -> front
	cc = typeText(t, cc, front)
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // front -> back
	cc = typeText(t, cc, back)
	return cc
}

// TestPickerNOpensTypeSelection verifies that pressing 'n' with a deck
// highlighted opens the card type-selection screen for that deck.
func TestPickerNOpensTypeSelection(t *testing.T) {
	cc, _ := openTypeSelect(t, "french")
	view := cc.View()
	if !strings.Contains(view, "Create card in deck: french") {
		t.Errorf("type-selection should name the deck, got:\n%s", view)
	}
	if !strings.Contains(view, "b for basic") || !strings.Contains(view, "c for cloze") {
		t.Errorf("type-selection should offer basic/cloze, got:\n%s", view)
	}
	if !strings.Contains(view, "Esc") {
		t.Errorf("type-selection should offer Esc to cancel, got:\n%s", view)
	}
}

// TestTypeSelectEscReturnsToPicker verifies that Esc on the type-selection
// screen returns to the deck picker.
func TestTypeSelectEscReturnsToPicker(t *testing.T) {
	cc, _ := openTypeSelect(t, "french")
	updated, _ := cc.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if _, ok := updated.(tui.PickerModel); !ok {
		t.Errorf("Esc on type-selection should return PickerModel, got %T", updated)
	}
}

// TestTypeSelectBOpensBasicForm verifies that 'b' opens the basic-card form
// with Name, Tags, Front, and Back fields.
func TestTypeSelectBOpensBasicForm(t *testing.T) {
	cc, _ := openBasicForm(t, "french")
	view := cc.View()
	for _, label := range []string{"Name:", "Tags:", "Front:", "Back:"} {
		if !strings.Contains(view, label) {
			t.Errorf("basic form should show %q field, got:\n%s", label, view)
		}
	}
}

// TestTypeSelectCReturnsToPicker verifies that 'c' (cloze, currently a stub)
// returns to the picker rather than dropping the user on a blank screen.
func TestTypeSelectCReturnsToPicker(t *testing.T) {
	cc, _ := openTypeSelect(t, "french")
	updated, _ := cc.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	if _, ok := updated.(tui.PickerModel); !ok {
		t.Errorf("c should return PickerModel for now, got %T", updated)
	}
}

// TestCardFormSlugPreview verifies that the slug preview line updates below
// the Name field as the user types.
func TestCardFormSlugPreview(t *testing.T) {
	cc, _ := openBasicForm(t, "french")
	cc = typeText(t, cc, "My New Card")
	if !strings.Contains(cc.View(), "→ my-new-card.md") {
		t.Errorf("slug preview should show the slugified filename, got:\n%s", cc.View())
	}
}

// TestCardFormTabAdvancesFocus verifies that Tab cycles focus forward through
// the form fields and wraps around.
func TestCardFormTabAdvancesFocus(t *testing.T) {
	cc, _ := openBasicForm(t, "french")
	want := []string{"tags", "front", "back", "name"}
	for i, w := range want {
		cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab})
		if got := cc.FocusedField(); got != w {
			t.Errorf("after %d Tab(s), focus = %q, want %q", i+1, got, w)
		}
	}
}

// TestCardFormShiftTabReversesFocus verifies that Shift+Tab cycles focus
// backward through the form fields.
func TestCardFormShiftTabReversesFocus(t *testing.T) {
	cc, _ := openBasicForm(t, "french")
	if cc.FocusedField() != "name" {
		t.Fatalf("initial focus = %q, want name", cc.FocusedField())
	}
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyShiftTab})
	if got := cc.FocusedField(); got != "back" {
		t.Errorf("Shift+Tab from name should wrap to back, got %q", got)
	}
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyShiftTab})
	if got := cc.FocusedField(); got != "front" {
		t.Errorf("Shift+Tab from back should reach front, got %q", got)
	}
}

// TestCardFormEnterAdvancesFromTextinput verifies that Enter on a textinput
// advances focus to the next field.
func TestCardFormEnterAdvancesFromTextinput(t *testing.T) {
	cc, _ := openBasicForm(t, "french")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyEnter})
	if got := cc.FocusedField(); got != "tags" {
		t.Errorf("Enter on Name should advance to tags, got %q", got)
	}
}

// TestCardFormCtrlSSubmitsFromAnyField verifies that Ctrl+S submits the form
// even when focus is on the first field.
func TestCardFormCtrlSSubmitsFromAnyField(t *testing.T) {
	cc, deckPath := openBasicForm(t, "french")
	cc = fillBasicForm(t, cc, "Bonjour", "hello", "hi")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // back -> name
	if cc.FocusedField() != "name" {
		t.Fatalf("focus should be on name, got %q", cc.FocusedField())
	}
	sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})
	if _, err := os.Stat(filepath.Join(deckPath, "bonjour.md")); err != nil {
		t.Errorf("Ctrl+S should have written the card file: %v", err)
	}
}

// TestCardFormEnterOnTextareaInsertsNewline verifies that Enter while focused
// on a textarea inserts a line break rather than submitting the form, leaving
// the form open and unwritten.
func TestCardFormEnterOnTextareaInsertsNewline(t *testing.T) {
	cc, deckPath := openBasicForm(t, "french")
	cc = fillBasicForm(t, cc, "Merci", "thanks", "thank you")
	if cc.FocusedField() != "back" {
		t.Fatalf("focus should be on back textarea, got %q", cc.FocusedField())
	}
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyEnter})
	if _, err := os.Stat(filepath.Join(deckPath, "merci.md")); err == nil {
		t.Error("Enter on the Back textarea should not submit the form")
	}
	if cc.FocusedField() != "back" {
		t.Errorf("Enter on a textarea should keep focus on it, got %q", cc.FocusedField())
	}
	cc = typeText(t, cc, "line two")
	sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})

	c, err := card.ParseFile(filepath.Join(deckPath, "merci.md"))
	if err != nil {
		t.Fatalf("parse written card: %v", err)
	}
	if !strings.Contains(c.Back, "thank you\nline two") {
		t.Errorf("Enter should have produced a two-line back, got %q", c.Back)
	}
}

// TestCardFormShiftEnterInsertsNewline verifies that Shift+Enter inserts a line
// break in a textarea. A terminal delivers Shift+Enter as a bare carriage
// return, which Bubble Tea v1 decodes as plain Enter, so tea.KeyEnter exercises
// exactly the Shift+Enter path.
func TestCardFormShiftEnterInsertsNewline(t *testing.T) {
	cc, deckPath := openBasicForm(t, "french")
	cc = typeText(t, cc, "Multi")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // name -> tags
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // tags -> front
	cc = typeText(t, cc, "line one")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyEnter}) // Shift+Enter -> newline
	cc = typeText(t, cc, "line two")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // front -> back
	cc = typeText(t, cc, "answer")
	sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})

	c, err := card.ParseFile(filepath.Join(deckPath, "multi.md"))
	if err != nil {
		t.Fatalf("parse written card: %v", err)
	}
	if !strings.Contains(c.Front, "line one\nline two") {
		t.Errorf("newline key should have produced a two-line front, got %q", c.Front)
	}
}

// TestCardFormAltEnterInsertsNewline verifies that Alt+Enter — the explicit
// newline alias — also inserts a line break in a textarea.
func TestCardFormAltEnterInsertsNewline(t *testing.T) {
	cc, deckPath := openBasicForm(t, "french")
	cc = typeText(t, cc, "Alt")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // name -> tags
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // tags -> front
	cc = typeText(t, cc, "line one")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyEnter, Alt: true}) // newline
	cc = typeText(t, cc, "line two")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // front -> back
	cc = typeText(t, cc, "answer")
	sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})

	c, err := card.ParseFile(filepath.Join(deckPath, "alt.md"))
	if err != nil {
		t.Fatalf("parse written card: %v", err)
	}
	if !strings.Contains(c.Front, "line one\nline two") {
		t.Errorf("Alt+Enter should have produced a two-line front, got %q", c.Front)
	}
}

// TestCardFormBlankNameShowsError verifies that submitting with an empty name
// shows an inline error and writes nothing.
func TestCardFormBlankNameShowsError(t *testing.T) {
	cc, deckPath := openBasicForm(t, "french")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // name -> tags
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // tags -> front
	cc = typeText(t, cc, "front text")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // front -> back
	cc = typeText(t, cc, "back text")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})

	if !strings.Contains(cc.View(), "name is required") {
		t.Errorf("blank name should show an inline error, got:\n%s", cc.View())
	}
	entries, _ := os.ReadDir(deckPath)
	if len(entries) != 0 {
		t.Errorf("no card file should be written on a validation failure, found %d", len(entries))
	}
}

// TestCardFormBlankContentShowsError verifies that empty Front and Back show
// inline errors below their respective fields.
func TestCardFormBlankContentShowsError(t *testing.T) {
	cc, _ := openBasicForm(t, "french")
	cc = typeText(t, cc, "Named")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})

	view := cc.View()
	if !strings.Contains(view, "front is required") {
		t.Errorf("blank front should show an inline error, got:\n%s", view)
	}
	if !strings.Contains(view, "back is required") {
		t.Errorf("blank back should show an inline error, got:\n%s", view)
	}
}

// TestCardFormDuplicateRejected verifies that submitting a name whose
// slugified filename already exists shows an inline error.
func TestCardFormDuplicateRejected(t *testing.T) {
	cc, deckPath := openBasicForm(t, "french")
	existing := filepath.Join(deckPath, "salut.md")
	if err := os.WriteFile(existing, []byte("original\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cc = fillBasicForm(t, cc, "Salut", "hello", "hi")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})

	if !strings.Contains(cc.View(), "already exists") {
		t.Errorf("duplicate filename should show an inline error, got:\n%s", cc.View())
	}
	data, _ := os.ReadFile(existing)
	if string(data) != "original\n" {
		t.Errorf("duplicate submit must not overwrite the existing card, got %q", data)
	}
}

// TestCardFormSuccessWritesCardAndResets verifies that a successful submit
// writes a well-formed card file and resets the form for the next card.
func TestCardFormSuccessWritesCardAndResets(t *testing.T) {
	cc, deckPath := openBasicForm(t, "french")
	cc = fillBasicForm(t, cc, "Capital of France", "What is the capital of France?", "Paris")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})

	c, err := card.ParseFile(filepath.Join(deckPath, "capital-of-france.md"))
	if err != nil {
		t.Fatalf("parse written card: %v", err)
	}
	if c.Type != card.Basic {
		t.Errorf("written card type = %q, want basic", c.Type)
	}
	if c.ID == "" {
		t.Error("written card should have an auto-generated id")
	}
	if strings.TrimSpace(c.Front) != "What is the capital of France?" {
		t.Errorf("written front = %q", c.Front)
	}
	if strings.TrimSpace(c.Back) != "Paris" {
		t.Errorf("written back = %q", c.Back)
	}

	view := cc.View()
	if !strings.Contains(view, "Created capital-of-france.md") {
		t.Errorf("form should confirm the created card, got:\n%s", view)
	}
	if cc.FocusedField() != "name" {
		t.Errorf("after submit, focus should reset to name, got %q", cc.FocusedField())
	}
	if strings.Contains(view, "→ capital-of-france.md") {
		t.Errorf("form fields should be blank after submit, got:\n%s", view)
	}
}

// TestCardFormParsesTags verifies that the comma-separated Tags field is
// trimmed and split into the card's tag list.
func TestCardFormParsesTags(t *testing.T) {
	cc, deckPath := openBasicForm(t, "french")
	cc = typeText(t, cc, "Tagged")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // name -> tags
	cc = typeText(t, cc, "vocab,  greetings , ")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // tags -> front
	cc = typeText(t, cc, "front")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // front -> back
	cc = typeText(t, cc, "back")
	sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})

	c, err := card.ParseFile(filepath.Join(deckPath, "tagged.md"))
	if err != nil {
		t.Fatalf("parse written card: %v", err)
	}
	want := []string{"vocab", "greetings"}
	if len(c.Tags) != len(want) || c.Tags[0] != want[0] || c.Tags[1] != want[1] {
		t.Errorf("parsed tags = %v, want %v", c.Tags, want)
	}
}

// TestCardFormCreationLoop verifies that the form stays open after a submit so
// the user can create several cards in a row.
func TestCardFormCreationLoop(t *testing.T) {
	cc, deckPath := openBasicForm(t, "french")
	cc = fillBasicForm(t, cc, "First", "f1", "b1")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})
	cc = fillBasicForm(t, cc, "Second", "f2", "b2")
	sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})

	for _, name := range []string{"first.md", "second.md"} {
		if _, err := os.Stat(filepath.Join(deckPath, name)); err != nil {
			t.Errorf("creation loop should have written %s: %v", name, err)
		}
	}
}

// TestCardFormEscReturnsToPicker verifies that Esc on the basic form returns
// to the deck picker.
func TestCardFormEscReturnsToPicker(t *testing.T) {
	cc, _ := openBasicForm(t, "french")
	updated, _ := cc.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if _, ok := updated.(tui.PickerModel); !ok {
		t.Errorf("Esc on the basic form should return PickerModel, got %T", updated)
	}
}
