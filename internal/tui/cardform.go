package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/jvcorredor/srs-tui/internal/card"
	"github.com/jvcorredor/srs-tui/internal/slug"
	"github.com/jvcorredor/srs-tui/internal/store"
)

// cardPhase tracks which screen of the card-creation flow is showing.
type cardPhase int

const (
	// phaseTypeSelect shows the "basic / cloze / cancel" type chooser.
	phaseTypeSelect cardPhase = iota
	// phaseBasicForm shows the field-based basic-card form.
	phaseBasicForm
	// phaseClozeForm shows the field-based cloze-card form.
	phaseClozeForm
)

// Basic-form field indices, in Tab order.
const (
	fieldName = iota
	fieldTags
	fieldFront
	fieldBack
	fieldCount
)

// Cloze-form field indices, in Tab order. Name and Tags mirror the basic
// fieldName and fieldTags slots; Body replaces the Front/Back pair.
const (
	clozeFieldName = iota
	clozeFieldTags
	clozeFieldBody
	clozeFieldCount
)

// CardCreateModel is a Bubble Tea model that drives card creation for a single
// deck. It opens on a type-selection screen; choosing "basic" reveals a
// field-based form (Name, Tags, Front, Back) and choosing "cloze" reveals a
// field-based form (Name, Tags, Body). Either form writes one card file per
// submission and resets, keeping the user in a creation loop until they press
// Esc to return to the picker.
type CardCreateModel struct {
	deck   DeckEntry
	picker PickerModel
	phase  cardPhase

	nameInput  textinput.Model
	tagsInput  textinput.Model
	frontArea  textarea.Model
	backArea   textarea.Model
	bodyArea   textarea.Model
	focusIndex int

	nameErr  string
	frontErr string
	backErr  string
	bodyErr  string
	status   string

	// width and height hold the last terminal size seen via WindowSizeMsg.
	// They are zero until the first such message arrives.
	width  int
	height int

	now func() time.Time
}

// Text-area sizing bounds. The Front/Back/Body areas grow with the terminal
// but never shrink below taMinWidth×taMinHeight (where the form stops being
// usable) nor grow past taMaxHeight (so one field never fills the screen and
// pushes the rest of the form out of view).
const (
	taMinWidth  = 40
	taMinHeight = 3
	taMaxHeight = 14

	// formHMargin is the horizontal space left beside the text areas.
	formHMargin = 4
	// formVChrome approximates the non-textarea lines the form renders
	// (title, field labels, single-line inputs, status, help) so the height
	// left over can be handed to the text areas.
	formVChrome = 18

	// promptWidth is the column width of the Name/Tags input prompts; it is
	// reserved out of the input width so the prompt and field together fit.
	promptWidth = 8
	// minInputWidth keeps the single-line inputs usable on a narrow terminal.
	minInputWidth = 20
)

// NewCardCreateModel builds a card-creation flow for deck. picker is the model
// to return to when the user presses Esc; it is captured by value so the
// picker's list state (cursor, entries) is preserved across the round trip.
func NewCardCreateModel(deck DeckEntry, picker PickerModel) CardCreateModel {
	name := textinput.New()
	name.Prompt = "Name:   "
	name.Placeholder = "card name"

	tags := textinput.New()
	tags.Prompt = "Tags:   "
	tags.Placeholder = "comma, separated (optional)"

	front := newCardTextarea("Front side")
	back := newCardTextarea("Back side")
	body := newCardTextarea("e.g. The capital of France is {{c1::Paris}}")

	m := CardCreateModel{
		deck:      deck,
		picker:    picker,
		phase:     phaseTypeSelect,
		nameInput: name,
		tagsInput: tags,
		frontArea: front,
		backArea:  back,
		bodyArea:  body,
		now:       time.Now,
	}
	// Adopt the terminal size the picker has already seen so the form opens
	// at the right size, not just after the next resize. The picker captures
	// it from the WindowSizeMsg Bubble Tea sends at startup; it is zero only
	// when no such message has arrived yet, in which case applySize is a
	// no-op and the construction-time defaults stand.
	m.applySize(picker.width, picker.height)
	return m
}

// newCardTextarea builds a textarea sized for the card form. Enter inserts a
// line break — the natural textarea behaviour — and the form is submitted with
// Ctrl+S instead. This also makes Shift+Enter work: a terminal delivers it as a
// bare carriage return, which Bubble Tea v1 sees as plain Enter. Alt+Enter is
// kept as an explicit newline alias.
//
// The width/height set here are generous defaults for the rare case where the
// form is rendered before any WindowSizeMsg arrives; applySize replaces them
// with terminal-derived dimensions as soon as a size is known.
func newCardTextarea(placeholder string) textarea.Model {
	ta := textarea.New()
	ta.Placeholder = placeholder
	ta.ShowLineNumbers = false
	ta.SetWidth(60)
	ta.SetHeight(6)
	ta.KeyMap.InsertNewline = key.NewBinding(
		key.WithKeys("enter", "alt+enter"),
		key.WithHelp("enter", "newline"),
	)
	ta.Blur()
	return ta
}

// clampInt returns v constrained to the inclusive range [lo, hi]. When the
// range is degenerate (lo > hi) the lower bound wins, so a minimum is never
// undercut even on a terminal too small to honour it.
func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// applySize records the terminal dimensions and resizes the form's fields to
// fit. With a zero width or height — the form was entered before any
// WindowSizeMsg arrived — it leaves the construction-time defaults in place.
//
// The Front/Back/Body text areas take the terminal width (less a margin) and
// share the vertical space left after the form's chrome: the basic form
// splits it between two areas, the cloze form gives it all to the single Body
// area. Every dimension is clamped so the form stays usable when the terminal
// is small and no field grows large enough to push the rest off-screen.
func (m *CardCreateModel) applySize(width, height int) {
	m.width, m.height = width, height
	if width <= 0 || height <= 0 {
		return
	}

	taWidth := clampInt(width-formHMargin, taMinWidth, width)

	avail := height - formVChrome
	basicH := clampInt(avail/2, taMinHeight, taMaxHeight)
	clozeH := clampInt(avail, taMinHeight, taMaxHeight)

	m.frontArea.SetWidth(taWidth)
	m.backArea.SetWidth(taWidth)
	m.bodyArea.SetWidth(taWidth)
	m.frontArea.SetHeight(basicH)
	m.backArea.SetHeight(basicH)
	m.bodyArea.SetHeight(clozeH)

	inputWidth := clampInt(taWidth-promptWidth, minInputWidth, taWidth)
	m.nameInput.Width = inputWidth
	m.tagsInput.Width = inputWidth
}

// Init implements tea.Model. The card-creation flow is only ever entered as
// the result of an Update, so Init returns no command.
func (m CardCreateModel) Init() tea.Cmd { return nil }

// Update implements tea.Model.
func (m CardCreateModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Ctrl+C quits from both the type-selection and basic-form phases.
	if k, ok := msg.(tea.KeyMsg); ok && k.Type == tea.KeyCtrlC {
		return m, tea.Quit
	}
	// A terminal resize re-sizes the form's fields; it applies in every phase.
	if ws, ok := msg.(tea.WindowSizeMsg); ok {
		m.applySize(ws.Width, ws.Height)
		return m, nil
	}
	switch m.phase {
	case phaseTypeSelect:
		return m.updateTypeSelect(msg)
	case phaseBasicForm:
		return m.updateBasicForm(msg)
	case phaseClozeForm:
		return m.updateClozeForm(msg)
	}
	return m, nil
}

// updateTypeSelect handles the basic/cloze/cancel chooser.
func (m CardCreateModel) updateTypeSelect(msg tea.Msg) (tea.Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch k.String() {
	case "esc":
		return m.picker, requestRefresh
	case "b":
		m.phase = phaseBasicForm
		m.focusIndex = fieldName
		cmd := m.focusCurrent()
		return m, cmd
	case "c":
		m.phase = phaseClozeForm
		m.focusIndex = clozeFieldName
		cmd := m.focusCurrent()
		return m, cmd
	}
	return m, nil
}

// updateBasicForm handles input while the basic-card form is showing.
func (m CardCreateModel) updateBasicForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok {
		switch k.String() {
		case "esc":
			return m.picker, requestRefresh
		case "ctrl+s":
			return m.submit()
		case "tab":
			m.focusIndex = (m.focusIndex + 1) % fieldCount
			return m, m.focusCurrent()
		case "shift+tab":
			m.focusIndex = (m.focusIndex - 1 + fieldCount) % fieldCount
			return m, m.focusCurrent()
		case "enter":
			// Enter on a textinput advances to the next field. On a textarea
			// it is intentionally left unhandled so it falls through to the
			// textarea's InsertNewline binding and inserts a line break; the
			// form is submitted with Ctrl+S. (A terminal delivers Shift+Enter
			// as a bare carriage return, so this is the Shift+Enter path too.)
			switch m.focusIndex {
			case fieldName, fieldTags:
				m.focusIndex++
				return m, m.focusCurrent()
			}
		}
	}

	// Anything not handled above is delegated to the focused field. Enter on a
	// textarea falls through here so the textarea's InsertNewline binding can
	// insert a line break.
	var cmd tea.Cmd
	switch m.focusIndex {
	case fieldName:
		m.nameInput, cmd = m.nameInput.Update(msg)
	case fieldTags:
		m.tagsInput, cmd = m.tagsInput.Update(msg)
	case fieldFront:
		m.frontArea, cmd = m.frontArea.Update(msg)
	case fieldBack:
		m.backArea, cmd = m.backArea.Update(msg)
	}
	return m, cmd
}

// updateClozeForm handles input while the cloze-card form is showing. It
// mirrors updateBasicForm but drives three fields (Name, Tags, Body) instead
// of four.
func (m CardCreateModel) updateClozeForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok {
		switch k.String() {
		case "esc":
			return m.picker, requestRefresh
		case "ctrl+s":
			return m.submitCloze()
		case "tab":
			m.focusIndex = (m.focusIndex + 1) % clozeFieldCount
			return m, m.focusCurrent()
		case "shift+tab":
			m.focusIndex = (m.focusIndex - 1 + clozeFieldCount) % clozeFieldCount
			return m, m.focusCurrent()
		case "enter":
			// Enter on a textinput advances to the next field; Enter on the
			// Body textarea submits the form.
			switch m.focusIndex {
			case clozeFieldName, clozeFieldTags:
				m.focusIndex++
				return m, m.focusCurrent()
			case clozeFieldBody:
				return m.submitCloze()
			}
		}
	}

	// Anything not handled above is delegated to the focused field. Newline
	// keys (shift+enter / alt+enter) fall through here so the textarea's
	// rebound InsertNewline binding can insert a line break.
	var cmd tea.Cmd
	switch m.focusIndex {
	case clozeFieldName:
		m.nameInput, cmd = m.nameInput.Update(msg)
	case clozeFieldTags:
		m.tagsInput, cmd = m.tagsInput.Update(msg)
	case clozeFieldBody:
		m.bodyArea, cmd = m.bodyArea.Update(msg)
	}
	return m, cmd
}

// focusCurrent blurs every field and focuses the one at focusIndex, returning
// the focus command (cursor blink) for that field. The field set depends on
// the active form phase.
func (m *CardCreateModel) focusCurrent() tea.Cmd {
	m.nameInput.Blur()
	m.tagsInput.Blur()
	m.frontArea.Blur()
	m.backArea.Blur()
	m.bodyArea.Blur()
	if m.phase == phaseClozeForm {
		switch m.focusIndex {
		case clozeFieldName:
			return m.nameInput.Focus()
		case clozeFieldTags:
			return m.tagsInput.Focus()
		case clozeFieldBody:
			return m.bodyArea.Focus()
		}
		return nil
	}
	switch m.focusIndex {
	case fieldName:
		return m.nameInput.Focus()
	case fieldTags:
		return m.tagsInput.Focus()
	case fieldFront:
		return m.frontArea.Focus()
	case fieldBack:
		return m.backArea.Focus()
	}
	return nil
}

// submit validates the form, writes the card file, and resets the form for the
// next card. Validation failures are recorded as inline field errors and the
// form is left untouched so the user can correct it.
func (m CardCreateModel) submit() (tea.Model, tea.Cmd) {
	m.nameErr, m.frontErr, m.backErr, m.status = "", "", "", ""

	slugName := slug.Slugify(m.nameInput.Value())
	front := strings.TrimSpace(m.frontArea.Value())
	back := strings.TrimSpace(m.backArea.Value())

	if slugName == "" {
		m.nameErr = "name is required"
	}
	if front == "" {
		m.frontErr = "front is required"
	}
	if back == "" {
		m.backErr = "back is required"
	}
	if m.nameErr != "" || m.frontErr != "" || m.backErr != "" {
		return m, nil
	}

	cardPath := filepath.Join(m.deck.Path, slugName+".md")
	if _, err := os.Stat(cardPath); err == nil {
		m.nameErr = fmt.Sprintf("%s.md already exists in this deck", slugName)
		return m, nil
	}

	// card.NewCard auto-generates the frontmatter (schema, UUID v7 id, type,
	// created). The form's Front/Back content is then serialized in full —
	// SerializeNew would discard it, so the populated Serialize is used.
	c := card.NewCard(card.Basic, m.now())
	c.Tags = parseTags(m.tagsInput.Value())
	c.Front = front + "\n"
	c.Back = back + "\n"
	if err := store.AtomicWriteFile(cardPath, c.Serialize()); err != nil {
		m.nameErr = fmt.Sprintf("could not write card: %v", err)
		return m, nil
	}

	// Reset for the creation loop: blank fields, focus back on Name.
	m.nameInput.SetValue("")
	m.tagsInput.SetValue("")
	m.frontArea.SetValue("")
	m.backArea.SetValue("")
	m.focusIndex = fieldName
	m.status = fmt.Sprintf("Created %s.md — add another, or press Esc to finish.", slugName)
	return m, m.focusCurrent()
}

// submitCloze validates the cloze form, writes the card file, and resets the
// form for the next card. Like submit, validation failures are recorded as
// inline field errors and the form is left untouched for correction.
func (m CardCreateModel) submitCloze() (tea.Model, tea.Cmd) {
	m.nameErr, m.bodyErr, m.status = "", "", ""

	slugName := slug.Slugify(m.nameInput.Value())
	body := strings.TrimSpace(m.bodyArea.Value())

	if slugName == "" {
		m.nameErr = "name is required"
	}
	if body == "" {
		m.bodyErr = "body is required"
	}
	if m.nameErr != "" || m.bodyErr != "" {
		return m, nil
	}

	cardPath := filepath.Join(m.deck.Path, slugName+".md")
	if _, err := os.Stat(cardPath); err == nil {
		m.nameErr = fmt.Sprintf("%s.md already exists in this deck", slugName)
		return m, nil
	}

	// card.NewCard auto-generates the frontmatter (schema, UUID v7 id, type,
	// created). The form's Body holds the user's raw {{cN::answer}} text, so
	// the populated Serialize is used — SerializeNew would replace it with the
	// {{c1::answer}} placeholder and discard what the user typed.
	c := card.NewCard(card.Cloze, m.now())
	c.Tags = parseTags(m.tagsInput.Value())
	c.Body = body + "\n"
	if err := store.AtomicWriteFile(cardPath, c.Serialize()); err != nil {
		m.nameErr = fmt.Sprintf("could not write card: %v", err)
		return m, nil
	}

	// Reset for the creation loop: blank fields, focus back on Name.
	m.nameInput.SetValue("")
	m.tagsInput.SetValue("")
	m.bodyArea.SetValue("")
	m.focusIndex = clozeFieldName
	m.status = fmt.Sprintf("Created %s.md — add another, or press Esc to finish.", slugName)
	return m, m.focusCurrent()
}

// parseTags splits a comma-separated tag string into trimmed, non-empty tags.
func parseTags(raw string) []string {
	tags := []string{}
	for _, p := range strings.Split(raw, ",") {
		if t := strings.TrimSpace(p); t != "" {
			tags = append(tags, t)
		}
	}
	return tags
}

// FocusedField returns the name of the currently focused form field. For the
// basic form that is "name", "tags", "front", or "back"; for the cloze form it
// is "name", "tags", or "body". It is exported for tests.
func (m CardCreateModel) FocusedField() string {
	if m.phase == phaseClozeForm {
		switch m.focusIndex {
		case clozeFieldName:
			return "name"
		case clozeFieldTags:
			return "tags"
		case clozeFieldBody:
			return "body"
		}
		return ""
	}
	switch m.focusIndex {
	case fieldName:
		return "name"
	case fieldTags:
		return "tags"
	case fieldFront:
		return "front"
	case fieldBack:
		return "back"
	}
	return ""
}

// AreaSize returns the width and height of the named text area ("front",
// "back", or "body"), or (0, 0) for an unknown name. It is exported for tests.
func (m CardCreateModel) AreaSize(field string) (int, int) {
	switch field {
	case "front":
		return m.frontArea.Width(), m.frontArea.Height()
	case "back":
		return m.backArea.Width(), m.backArea.Height()
	case "body":
		return m.bodyArea.Width(), m.bodyArea.Height()
	}
	return 0, 0
}

// View implements tea.Model.
func (m CardCreateModel) View() string {
	if m.phase == phaseTypeSelect {
		return fmt.Sprintf(
			"Create card in deck: %s\n\nPress b for basic, c for cloze, Esc to cancel.\n",
			m.deck.Name,
		)
	}
	if m.phase == phaseClozeForm {
		return m.viewClozeForm()
	}

	var b strings.Builder
	fmt.Fprintf(&b, "New basic card · deck: %s\n\n", m.deck.Name)

	b.WriteString(m.nameInput.View())
	b.WriteByte('\n')
	if s := slug.Slugify(m.nameInput.Value()); s != "" {
		fmt.Fprintf(&b, "        → %s.md\n", s)
	} else {
		b.WriteString("        → (filename appears here)\n")
	}
	if m.nameErr != "" {
		fmt.Fprintf(&b, "        ✗ %s\n", m.nameErr)
	}
	b.WriteByte('\n')

	b.WriteString(m.tagsInput.View())
	b.WriteString("\n\n")

	b.WriteString("Front:\n")
	b.WriteString(m.frontArea.View())
	b.WriteByte('\n')
	if m.frontErr != "" {
		fmt.Fprintf(&b, "        ✗ %s\n", m.frontErr)
	}
	b.WriteByte('\n')

	b.WriteString("Back:\n")
	b.WriteString(m.backArea.View())
	b.WriteByte('\n')
	if m.backErr != "" {
		fmt.Fprintf(&b, "        ✗ %s\n", m.backErr)
	}
	b.WriteByte('\n')

	if m.status != "" {
		fmt.Fprintf(&b, "%s\n", m.status)
	}
	b.WriteString("\nTab/Shift+Tab move · Enter next field / newline · Ctrl+S save · Esc cancel")
	return b.String()
}

// viewClozeForm renders the cloze-card form (Name, Tags, Body).
func (m CardCreateModel) viewClozeForm() string {
	var b strings.Builder
	fmt.Fprintf(&b, "New cloze card · deck: %s\n\n", m.deck.Name)

	b.WriteString(m.nameInput.View())
	b.WriteByte('\n')
	if s := slug.Slugify(m.nameInput.Value()); s != "" {
		fmt.Fprintf(&b, "        → %s.md\n", s)
	} else {
		b.WriteString("        → (filename appears here)\n")
	}
	if m.nameErr != "" {
		fmt.Fprintf(&b, "        ✗ %s\n", m.nameErr)
	}
	b.WriteByte('\n')

	b.WriteString(m.tagsInput.View())
	b.WriteString("\n\n")

	b.WriteString("Body:\n")
	b.WriteString("Use {{c1::answer}} to mark deletions (add c2, c3, … for more).\n")
	b.WriteString(m.bodyArea.View())
	b.WriteByte('\n')
	if m.bodyErr != "" {
		fmt.Fprintf(&b, "        ✗ %s\n", m.bodyErr)
	}
	b.WriteByte('\n')

	if m.status != "" {
		fmt.Fprintf(&b, "%s\n", m.status)
	}
	b.WriteString("\nTab/Shift+Tab move · Enter submit · Ctrl+S save · Esc cancel")
	return b.String()
}
