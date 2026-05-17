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

// openClozeForm opens the type-selection screen and presses 'c' to reach the
// cloze-card form.
func openClozeForm(t *testing.T, deckName string) (tui.CardCreateModel, string) {
	t.Helper()
	cc, deckPath := openTypeSelect(t, deckName)
	updated, _ := cc.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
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

// cardFiles returns the paths of every .md card file in deckDir.
func cardFiles(t *testing.T, deckDir string) []string {
	t.Helper()
	entries, err := os.ReadDir(deckDir)
	if err != nil {
		t.Fatalf("read deck dir %s: %v", deckDir, err)
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
			files = append(files, filepath.Join(deckDir, e.Name()))
		}
	}
	return files
}

// readOneCard parses the single .md card file in deckDir, failing if there is
// not exactly one. Cards are written under an automatic <id>.md filename, so
// tests recover the card by reading the deck rather than guessing its name.
func readOneCard(t *testing.T, deckDir string) (*card.Card, string) {
	t.Helper()
	files := cardFiles(t, deckDir)
	if len(files) != 1 {
		t.Fatalf("expected exactly one card file in %s, found %d", deckDir, len(files))
	}
	c, err := card.ParseFile(files[0])
	if err != nil {
		t.Fatalf("parse written card %s: %v", files[0], err)
	}
	return c, files[0]
}

// fillBasicForm types front and back into a freshly focused basic form, using
// Tab to advance between fields. The form opens on Tags, which is left blank.
func fillBasicForm(t *testing.T, cc tui.CardCreateModel, front, back string) tui.CardCreateModel {
	t.Helper()
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // tags -> front
	cc = typeText(t, cc, front)
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // front -> back
	cc = typeText(t, cc, back)
	return cc
}

// fillClozeForm types a body into a freshly focused cloze form, using Tab to
// advance from the (blank) Tags field to Body.
func fillClozeForm(t *testing.T, cc tui.CardCreateModel, body string) tui.CardCreateModel {
	t.Helper()
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // tags -> body
	cc = typeText(t, cc, body)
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
// with Tags, Front, and Back fields — and no Name field.
func TestTypeSelectBOpensBasicForm(t *testing.T) {
	cc, _ := openBasicForm(t, "french")
	view := cc.View()
	for _, label := range []string{"Tags:", "Front:", "Back:"} {
		if !strings.Contains(view, label) {
			t.Errorf("basic form should show %q field, got:\n%s", label, view)
		}
	}
	if strings.Contains(view, "Name:") {
		t.Errorf("basic form should have no Name field, got:\n%s", view)
	}
}

// TestTypeSelectCOpensClozeForm verifies that 'c' opens the cloze-card form
// with Tags and Body fields — and no Name field.
func TestTypeSelectCOpensClozeForm(t *testing.T) {
	cc, _ := openClozeForm(t, "french")
	view := cc.View()
	for _, label := range []string{"Tags:", "Body:"} {
		if !strings.Contains(view, label) {
			t.Errorf("cloze form should show %q field, got:\n%s", label, view)
		}
	}
	if strings.Contains(view, "Name:") {
		t.Errorf("cloze form should have no Name field, got:\n%s", view)
	}
}

// TestCardFormShowsNoSlugPreview verifies that neither form renders a
// "→ <slug>.md" filename preview, since cards are saved under an automatic
// <id>.md filename rather than a user-chosen name.
func TestCardFormShowsNoSlugPreview(t *testing.T) {
	basic, _ := openBasicForm(t, "french")
	if strings.Contains(basic.View(), ".md") {
		t.Errorf("basic form should show no filename preview, got:\n%s", basic.View())
	}
	cloze, _ := openClozeForm(t, "french")
	if strings.Contains(cloze.View(), ".md") {
		t.Errorf("cloze form should show no filename preview, got:\n%s", cloze.View())
	}
}

// TestTypeSelectEscRequestsPickerRefresh verifies that cancelling card
// creation on the type-selection screen asks the picker to refresh its
// deck list and due-counts.
func TestTypeSelectEscRequestsPickerRefresh(t *testing.T) {
	cc, _ := openTypeSelect(t, "french")
	_, cmd := cc.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if cmd == nil {
		t.Fatal("Esc on type-selection should emit a refresh command")
	}
	if _, ok := cmd().(tui.RefreshMsg); !ok {
		t.Errorf("Esc on type-selection should emit a RefreshMsg, got %T", cmd())
	}
}

// TestCardFormEscRequestsPickerRefresh verifies that leaving the basic form
// asks the picker to refresh, so cards just created are reflected in the
// due-counts.
func TestCardFormEscRequestsPickerRefresh(t *testing.T) {
	cc, _ := openBasicForm(t, "french")
	_, cmd := cc.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if cmd == nil {
		t.Fatal("Esc on the basic form should emit a refresh command")
	}
	if _, ok := cmd().(tui.RefreshMsg); !ok {
		t.Errorf("Esc on the basic form should emit a RefreshMsg, got %T", cmd())
	}
}

// TestCardCreateQuitOnCtrlC verifies that Ctrl+C quits from the card
// type-selection chooser and from the basic-card form regardless of which
// of the three fields (Tags, Front, Back) is focused.
func TestCardCreateQuitOnCtrlC(t *testing.T) {
	ctrlC := tea.KeyMsg{Type: tea.KeyCtrlC}

	t.Run("type-selection chooser", func(t *testing.T) {
		cc, _ := openTypeSelect(t, "french")
		if _, cmd := cc.Update(ctrlC); cmd == nil {
			t.Error("ctrl+c should quit from the type-selection chooser")
		}
	})

	t.Run("basic form, every field", func(t *testing.T) {
		cc, _ := openBasicForm(t, "french")
		for _, want := range []string{"tags", "front", "back"} {
			if got := cc.FocusedField(); got != want {
				t.Fatalf("expected focus on %q, got %q", want, got)
			}
			if _, cmd := cc.Update(ctrlC); cmd == nil {
				t.Errorf("ctrl+c should quit from basic form field %q", want)
			}
			cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab})
		}
	})
}

// TestCardFormTabAdvancesFocus verifies that Tab cycles focus forward through
// the form fields and wraps around.
func TestCardFormTabAdvancesFocus(t *testing.T) {
	cc, _ := openBasicForm(t, "french")
	if cc.FocusedField() != "tags" {
		t.Fatalf("initial focus = %q, want tags", cc.FocusedField())
	}
	want := []string{"front", "back", "tags"}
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
	if cc.FocusedField() != "tags" {
		t.Fatalf("initial focus = %q, want tags", cc.FocusedField())
	}
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyShiftTab})
	if got := cc.FocusedField(); got != "back" {
		t.Errorf("Shift+Tab from tags should wrap to back, got %q", got)
	}
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyShiftTab})
	if got := cc.FocusedField(); got != "front" {
		t.Errorf("Shift+Tab from back should reach front, got %q", got)
	}
}

// TestCardFormEnterAdvancesFromTextinput verifies that Enter on the Tags
// textinput advances focus to the next field.
func TestCardFormEnterAdvancesFromTextinput(t *testing.T) {
	cc, _ := openBasicForm(t, "french")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyEnter})
	if got := cc.FocusedField(); got != "front" {
		t.Errorf("Enter on Tags should advance to front, got %q", got)
	}
}

// TestCardFormCtrlSSubmitsFromAnyField verifies that Ctrl+S submits the form
// even when focus is on the first field.
func TestCardFormCtrlSSubmitsFromAnyField(t *testing.T) {
	cc, deckPath := openBasicForm(t, "french")
	cc = fillBasicForm(t, cc, "hello", "hi")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // back -> tags
	if cc.FocusedField() != "tags" {
		t.Fatalf("focus should be on tags, got %q", cc.FocusedField())
	}
	sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})
	if files := cardFiles(t, deckPath); len(files) != 1 {
		t.Errorf("Ctrl+S should have written one card file, found %d", len(files))
	}
}

// TestCardFormEnterOnTextareaInsertsNewline verifies that Enter while focused
// on a textarea inserts a line break rather than submitting the form, leaving
// the form open and unwritten.
func TestCardFormEnterOnTextareaInsertsNewline(t *testing.T) {
	cc, deckPath := openBasicForm(t, "french")
	cc = fillBasicForm(t, cc, "thanks", "thank you")
	if cc.FocusedField() != "back" {
		t.Fatalf("focus should be on back textarea, got %q", cc.FocusedField())
	}
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyEnter})
	if files := cardFiles(t, deckPath); len(files) != 0 {
		t.Errorf("Enter on the Back textarea should not submit the form, found %d files", len(files))
	}
	if cc.FocusedField() != "back" {
		t.Errorf("Enter on a textarea should keep focus on it, got %q", cc.FocusedField())
	}
	cc = typeText(t, cc, "line two")
	sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})

	c, _ := readOneCard(t, deckPath)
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
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // tags -> front
	cc = typeText(t, cc, "line one")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyEnter}) // Shift+Enter -> newline
	cc = typeText(t, cc, "line two")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // front -> back
	cc = typeText(t, cc, "answer")
	sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})

	c, _ := readOneCard(t, deckPath)
	if !strings.Contains(c.Front, "line one\nline two") {
		t.Errorf("newline key should have produced a two-line front, got %q", c.Front)
	}
}

// TestCardFormAltEnterInsertsNewline verifies that Alt+Enter — the explicit
// newline alias — also inserts a line break in a textarea.
func TestCardFormAltEnterInsertsNewline(t *testing.T) {
	cc, deckPath := openBasicForm(t, "french")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // tags -> front
	cc = typeText(t, cc, "line one")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyEnter, Alt: true}) // newline
	cc = typeText(t, cc, "line two")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // front -> back
	cc = typeText(t, cc, "answer")
	sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})

	c, _ := readOneCard(t, deckPath)
	if !strings.Contains(c.Front, "line one\nline two") {
		t.Errorf("Alt+Enter should have produced a two-line front, got %q", c.Front)
	}
}

// TestCardFormBlankContentShowsError verifies that submitting with empty Front
// and Back shows inline errors below their respective fields and writes
// nothing.
func TestCardFormBlankContentShowsError(t *testing.T) {
	cc, deckPath := openBasicForm(t, "french")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})

	view := cc.View()
	if !strings.Contains(view, "front is required") {
		t.Errorf("blank front should show an inline error, got:\n%s", view)
	}
	if !strings.Contains(view, "back is required") {
		t.Errorf("blank back should show an inline error, got:\n%s", view)
	}
	if files := cardFiles(t, deckPath); len(files) != 0 {
		t.Errorf("no card file should be written on a validation failure, found %d", len(files))
	}
}

// TestCardFormSuccessWritesCardAndResets verifies that a successful submit
// writes a well-formed card file under an automatic <id>.md filename and
// resets the form for the next card.
func TestCardFormSuccessWritesCardAndResets(t *testing.T) {
	cc, deckPath := openBasicForm(t, "french")
	cc = fillBasicForm(t, cc, "What is the capital of France?", "Paris")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})

	c, path := readOneCard(t, deckPath)
	if c.Type != card.Basic {
		t.Errorf("written card type = %q, want basic", c.Type)
	}
	if c.ID == "" {
		t.Error("written card should have an auto-generated id")
	}
	if base := strings.TrimSuffix(filepath.Base(path), ".md"); base != c.ID {
		t.Errorf("card filename %q should match the card id %q", base, c.ID)
	}
	if strings.TrimSpace(c.Front) != "What is the capital of France?" {
		t.Errorf("written front = %q", c.Front)
	}
	if strings.TrimSpace(c.Back) != "Paris" {
		t.Errorf("written back = %q", c.Back)
	}

	view := cc.View()
	if !strings.Contains(view, "Card created") {
		t.Errorf("form should confirm the created card, got:\n%s", view)
	}
	if cc.FocusedField() != "tags" {
		t.Errorf("after submit, focus should reset to tags, got %q", cc.FocusedField())
	}
	if strings.Contains(view, "What is the capital of France?") {
		t.Errorf("form fields should be blank after submit, got:\n%s", view)
	}
}

// TestCardFormParsesTags verifies that the comma-separated Tags field is
// trimmed and split into the card's tag list.
func TestCardFormParsesTags(t *testing.T) {
	cc, deckPath := openBasicForm(t, "french")
	cc = typeText(t, cc, "vocab,  greetings , ")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // tags -> front
	cc = typeText(t, cc, "front")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // front -> back
	cc = typeText(t, cc, "back")
	sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})

	c, _ := readOneCard(t, deckPath)
	want := []string{"vocab", "greetings"}
	if len(c.Tags) != len(want) || c.Tags[0] != want[0] || c.Tags[1] != want[1] {
		t.Errorf("parsed tags = %v, want %v", c.Tags, want)
	}
}

// TestCardFormCreationLoop verifies that the form stays open after a submit so
// the user can create several cards in a row.
func TestCardFormCreationLoop(t *testing.T) {
	cc, deckPath := openBasicForm(t, "french")
	cc = fillBasicForm(t, cc, "f1", "b1")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})
	cc = fillBasicForm(t, cc, "f2", "b2")
	sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})

	if files := cardFiles(t, deckPath); len(files) != 2 {
		t.Errorf("creation loop should have written two cards, found %d", len(files))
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

// TestClozeFormShowsSyntaxHint verifies that the cloze form surfaces the
// {{cN::answer}} deletion syntax so the user knows how to write the body.
func TestClozeFormShowsSyntaxHint(t *testing.T) {
	cc, _ := openClozeForm(t, "french")
	if !strings.Contains(cc.View(), "{{c1::answer}}") {
		t.Errorf("cloze form should hint the {{cN::answer}} syntax, got:\n%s", cc.View())
	}
}

// TestClozeFormTabAdvancesFocus verifies that Tab cycles focus forward through
// the cloze form's two fields and wraps around.
func TestClozeFormTabAdvancesFocus(t *testing.T) {
	cc, _ := openClozeForm(t, "french")
	if cc.FocusedField() != "tags" {
		t.Fatalf("initial focus = %q, want tags", cc.FocusedField())
	}
	want := []string{"body", "tags"}
	for i, w := range want {
		cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab})
		if got := cc.FocusedField(); got != w {
			t.Errorf("after %d Tab(s), focus = %q, want %q", i+1, got, w)
		}
	}
}

// TestClozeFormShiftTabReversesFocus verifies that Shift+Tab cycles focus
// backward through the cloze form's fields.
func TestClozeFormShiftTabReversesFocus(t *testing.T) {
	cc, _ := openClozeForm(t, "french")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyShiftTab})
	if got := cc.FocusedField(); got != "body" {
		t.Errorf("Shift+Tab from tags should wrap to body, got %q", got)
	}
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyShiftTab})
	if got := cc.FocusedField(); got != "tags" {
		t.Errorf("Shift+Tab from body should reach tags, got %q", got)
	}
}

// TestClozeFormEnterAdvancesFromTextinput verifies that Enter on the Tags
// textinput advances focus to the next field.
func TestClozeFormEnterAdvancesFromTextinput(t *testing.T) {
	cc, _ := openClozeForm(t, "french")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyEnter})
	if got := cc.FocusedField(); got != "body" {
		t.Errorf("Enter on Tags should advance to body, got %q", got)
	}
}

// TestClozeFormEnterOnBodySubmits verifies that Enter while focused on the
// Body textarea submits the form.
func TestClozeFormEnterOnBodySubmits(t *testing.T) {
	cc, deckPath := openClozeForm(t, "french")
	cc = fillClozeForm(t, cc, "Say {{c1::merci}} for thanks")
	if cc.FocusedField() != "body" {
		t.Fatalf("focus should be on body textarea, got %q", cc.FocusedField())
	}
	sendKey(t, cc, tea.KeyMsg{Type: tea.KeyEnter})
	if files := cardFiles(t, deckPath); len(files) != 1 {
		t.Errorf("Enter on the Body textarea should have written one card, found %d", len(files))
	}
}

// TestClozeFormCtrlSSubmitsFromAnyField verifies that Ctrl+S submits the cloze
// form even when focus is on the first field.
func TestClozeFormCtrlSSubmitsFromAnyField(t *testing.T) {
	cc, deckPath := openClozeForm(t, "french")
	cc = fillClozeForm(t, cc, "{{c1::Bonjour}} means hello")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // body -> tags
	if cc.FocusedField() != "tags" {
		t.Fatalf("focus should be on tags, got %q", cc.FocusedField())
	}
	sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})
	if files := cardFiles(t, deckPath); len(files) != 1 {
		t.Errorf("Ctrl+S should have written one card file, found %d", len(files))
	}
}

// TestClozeFormShiftEnterInsertsNewline verifies that the Body textarea's
// newline key inserts a line break instead of submitting. As with the basic
// form, Alt+Enter exercises the rebound InsertNewline path.
func TestClozeFormShiftEnterInsertsNewline(t *testing.T) {
	cc, deckPath := openClozeForm(t, "french")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // tags -> body
	cc = typeText(t, cc, "line {{c1::one}}")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyEnter, Alt: true}) // newline
	cc = typeText(t, cc, "line two")
	sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})

	c, _ := readOneCard(t, deckPath)
	if !strings.Contains(c.Body, "line {{c1::one}}\nline two") {
		t.Errorf("newline key should have produced a two-line body, got %q", c.Body)
	}
}

// TestClozeFormBlankBodyShowsError verifies that an empty Body shows an inline
// error below the field and writes nothing.
func TestClozeFormBlankBodyShowsError(t *testing.T) {
	cc, deckPath := openClozeForm(t, "french")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})

	if !strings.Contains(cc.View(), "body is required") {
		t.Errorf("blank body should show an inline error, got:\n%s", cc.View())
	}
	if files := cardFiles(t, deckPath); len(files) != 0 {
		t.Errorf("no card file should be written on a validation failure, found %d", len(files))
	}
}

// TestClozeFormSuccessWritesCardAndResets verifies that a successful submit
// writes a well-formed cloze card file under an automatic <id>.md filename and
// resets the form for the next card.
func TestClozeFormSuccessWritesCardAndResets(t *testing.T) {
	cc, deckPath := openClozeForm(t, "french")
	cc = fillClozeForm(t, cc, "Mitochondria are the {{c1::powerhouse}} of the cell")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})

	c, path := readOneCard(t, deckPath)
	if c.Type != card.Cloze {
		t.Errorf("written card type = %q, want cloze", c.Type)
	}
	if c.ID == "" {
		t.Error("written card should have an auto-generated id")
	}
	if base := strings.TrimSuffix(filepath.Base(path), ".md"); base != c.ID {
		t.Errorf("card filename %q should match the card id %q", base, c.ID)
	}
	if strings.TrimSpace(c.Body) != "Mitochondria are the {{c1::powerhouse}} of the cell" {
		t.Errorf("written body = %q", c.Body)
	}
	if strings.TrimSpace(c.Front) != "" || strings.TrimSpace(c.Back) != "" {
		t.Errorf("cloze card should not have Front/Back sections, got front=%q back=%q", c.Front, c.Back)
	}

	view := cc.View()
	if !strings.Contains(view, "Card created") {
		t.Errorf("form should confirm the created card, got:\n%s", view)
	}
	if cc.FocusedField() != "tags" {
		t.Errorf("after submit, focus should reset to tags, got %q", cc.FocusedField())
	}
	if strings.Contains(view, "powerhouse") {
		t.Errorf("form fields should be blank after submit, got:\n%s", view)
	}
}

// TestClozeFormParsesTags verifies that the comma-separated Tags field is
// trimmed and split into the cloze card's tag list.
func TestClozeFormParsesTags(t *testing.T) {
	cc, deckPath := openClozeForm(t, "french")
	cc = typeText(t, cc, "vocab,  greetings , ")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyTab}) // tags -> body
	cc = typeText(t, cc, "{{c1::Bonjour}}")
	sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})

	c, _ := readOneCard(t, deckPath)
	want := []string{"vocab", "greetings"}
	if len(c.Tags) != len(want) || c.Tags[0] != want[0] || c.Tags[1] != want[1] {
		t.Errorf("parsed tags = %v, want %v", c.Tags, want)
	}
}

// TestClozeFormCreationLoop verifies that the cloze form stays open after a
// submit so the user can create several cards in a row.
func TestClozeFormCreationLoop(t *testing.T) {
	cc, deckPath := openClozeForm(t, "french")
	cc = fillClozeForm(t, cc, "{{c1::f1}}")
	cc = sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})
	cc = fillClozeForm(t, cc, "{{c1::f2}}")
	sendKey(t, cc, tea.KeyMsg{Type: tea.KeyCtrlS})

	if files := cardFiles(t, deckPath); len(files) != 2 {
		t.Errorf("creation loop should have written two cards, found %d", len(files))
	}
}

// TestClozeFormEscReturnsToPicker verifies that Esc on the cloze form returns
// to the deck picker.
func TestClozeFormEscReturnsToPicker(t *testing.T) {
	cc, _ := openClozeForm(t, "french")
	updated, _ := cc.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if _, ok := updated.(tui.PickerModel); !ok {
		t.Errorf("Esc on the cloze form should return PickerModel, got %T", updated)
	}
}

// TestClozeFormEscRequestsPickerRefresh verifies that leaving the cloze form
// asks the picker to refresh, so cards just created are reflected in the
// due-counts.
func TestClozeFormEscRequestsPickerRefresh(t *testing.T) {
	cc, _ := openClozeForm(t, "french")
	_, cmd := cc.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if cmd == nil {
		t.Fatal("Esc on the cloze form should emit a refresh command")
	}
	if _, ok := cmd().(tui.RefreshMsg); !ok {
		t.Errorf("Esc on the cloze form should emit a RefreshMsg, got %T", cmd())
	}
}

// openSizedBasicForm builds a picker, feeds it a WindowSizeMsg, then opens the
// basic-card form — exercising the path where the terminal size is known
// before the card form is entered.
func openSizedBasicForm(t *testing.T, w, h int) tui.CardCreateModel {
	t.Helper()
	root := t.TempDir()
	deckPath := filepath.Join(root, "french")
	if err := os.MkdirAll(deckPath, 0o755); err != nil {
		t.Fatal(err)
	}
	decks := []tui.DeckEntry{{Name: "french", Path: deckPath}}
	p := tui.NewPickerModel(decks, nil, tui.WithDecksRoot(root))
	updated, _ := p.Update(tea.WindowSizeMsg{Width: w, Height: h})
	picker := asPicker(updated)
	updated, _ = picker.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	cc := asCardCreate(t, updated)
	updated, _ = cc.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}})
	return asCardCreate(t, updated)
}

// TestCardFormAdoptsPickerSizeOnEntry verifies that a card form opened from a
// picker that has already seen a WindowSizeMsg is sized from that terminal
// size, rather than the construction-time defaults.
func TestCardFormAdoptsPickerSizeOnEntry(t *testing.T) {
	cc := openSizedBasicForm(t, 120, 50)

	w, h := cc.AreaSize("front")
	if w <= 60 || h <= 6 {
		t.Errorf("front area should adopt the picker's 120x50 size on entry; got %dx%d (still at defaults)", w, h)
	}
	bw, bh := cc.AreaSize("back")
	if bw != w || bh != h {
		t.Errorf("front and back areas should be sized identically; got front %dx%d, back %dx%d", w, h, bw, bh)
	}
}

// TestCardFormResizeGrowsTextAreas verifies that a WindowSizeMsg delivered to
// the form enlarges the Front/Back text areas in step with the terminal.
func TestCardFormResizeGrowsTextAreas(t *testing.T) {
	cc, _ := openBasicForm(t, "french")
	smallW, smallH := cc.AreaSize("front")

	updated, _ := cc.Update(tea.WindowSizeMsg{Width: 140, Height: 60})
	cc = asCardCreate(t, updated)
	bigW, bigH := cc.AreaSize("front")

	if bigW <= smallW {
		t.Errorf("widening the terminal should widen the front area; got %d then %d", smallW, bigW)
	}
	if bigH <= smallH {
		t.Errorf("a taller terminal should grow the front area height; got %d then %d", smallH, bigH)
	}
}

// TestCardFormResizeRespectsMinimums verifies that shrinking the terminal past
// the form's usable floor clamps the text areas: two terminals both well below
// the minimum produce the same, still-usable area size rather than collapsing
// further with the terminal.
func TestCardFormResizeRespectsMinimums(t *testing.T) {
	cc, _ := openBasicForm(t, "french")

	updated, _ := cc.Update(tea.WindowSizeMsg{Width: 20, Height: 8})
	tinyW, tinyH := asCardCreate(t, updated).AreaSize("front")

	updated, _ = cc.Update(tea.WindowSizeMsg{Width: 8, Height: 3})
	tinierW, tinierH := asCardCreate(t, updated).AreaSize("front")

	if tinyW != tinierW || tinyH != tinierH {
		t.Errorf("text area should clamp at a floor; 20x8 gave %dx%d but 8x3 gave %dx%d",
			tinyW, tinyH, tinierW, tinierH)
	}
	if tinyW < 30 || tinyH < 3 {
		t.Errorf("clamped text area should stay usable; got %dx%d", tinyW, tinyH)
	}
}

// TestClozeFormResizesBodyArea verifies that a WindowSizeMsg also resizes the
// cloze form's single Body text area.
func TestClozeFormResizesBodyArea(t *testing.T) {
	cc, _ := openClozeForm(t, "french")
	smallW, smallH := cc.AreaSize("body")

	updated, _ := cc.Update(tea.WindowSizeMsg{Width: 130, Height: 55})
	cc = asCardCreate(t, updated)
	bigW, bigH := cc.AreaSize("body")

	if bigW <= smallW || bigH <= smallH {
		t.Errorf("resizing should grow the body area; got %dx%d then %dx%d", smallW, smallH, bigW, bigH)
	}
}
