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
)

// Basic-form field indices, in Tab order.
const (
	fieldName = iota
	fieldTags
	fieldFront
	fieldBack
	fieldCount
)

// CardCreateModel is a Bubble Tea model that drives card creation for a single
// deck. It opens on a type-selection screen; choosing "basic" reveals a
// field-based form (Name, Tags, Front, Back) that writes one card file per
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
	focusIndex int

	nameErr  string
	frontErr string
	backErr  string
	status   string

	now func() time.Time
}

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

	return CardCreateModel{
		deck:      deck,
		picker:    picker,
		phase:     phaseTypeSelect,
		nameInput: name,
		tagsInput: tags,
		frontArea: front,
		backArea:  back,
		now:       time.Now,
	}
}

// newCardTextarea builds a textarea sized for the card form. Enter is reserved
// for submitting the form, so newline insertion is rebound off Enter: Shift+Enter
// is the intended key, with Alt+Enter as an equivalent that every terminal can
// deliver (Bubble Tea v1 cannot decode a bare Shift+Enter).
func newCardTextarea(placeholder string) textarea.Model {
	ta := textarea.New()
	ta.Placeholder = placeholder
	ta.ShowLineNumbers = false
	ta.SetWidth(48)
	ta.SetHeight(3)
	ta.KeyMap.InsertNewline = key.NewBinding(
		key.WithKeys("shift+enter", "alt+enter"),
		key.WithHelp("shift+enter", "newline"),
	)
	ta.Blur()
	return ta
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
	switch m.phase {
	case phaseTypeSelect:
		return m.updateTypeSelect(msg)
	case phaseBasicForm:
		return m.updateBasicForm(msg)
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
		return m.picker, nil
	case "b":
		m.phase = phaseBasicForm
		m.focusIndex = fieldName
		cmd := m.focusCurrent()
		return m, cmd
	case "c":
		// The cloze form is not implemented yet; returning to the picker
		// keeps the chooser honest rather than dropping the user on a blank
		// screen. Tracked as a follow-up.
		return m.picker, nil
	}
	return m, nil
}

// updateBasicForm handles input while the basic-card form is showing.
func (m CardCreateModel) updateBasicForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok {
		switch k.String() {
		case "esc":
			return m.picker, nil
		case "ctrl+s":
			return m.submit()
		case "tab":
			m.focusIndex = (m.focusIndex + 1) % fieldCount
			return m, m.focusCurrent()
		case "shift+tab":
			m.focusIndex = (m.focusIndex - 1 + fieldCount) % fieldCount
			return m, m.focusCurrent()
		case "enter":
			// Enter on a textinput advances to the next field (or submits if
			// it is the last field); Enter on a textarea submits the form.
			switch m.focusIndex {
			case fieldName, fieldTags:
				if m.focusIndex == fieldCount-1 {
					return m.submit()
				}
				m.focusIndex++
				return m, m.focusCurrent()
			case fieldFront, fieldBack:
				return m.submit()
			}
		}
	}

	// Anything not handled above is delegated to the focused field. Newline
	// keys (shift+enter / alt+enter) fall through here so the textarea's
	// rebound InsertNewline binding can insert a line break.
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

// focusCurrent blurs every field and focuses the one at focusIndex, returning
// the focus command (cursor blink) for that field.
func (m *CardCreateModel) focusCurrent() tea.Cmd {
	m.nameInput.Blur()
	m.tagsInput.Blur()
	m.frontArea.Blur()
	m.backArea.Blur()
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

// FocusedField returns the name of the currently focused basic-form field
// ("name", "tags", "front", "back"). It is exported for tests.
func (m CardCreateModel) FocusedField() string {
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

// View implements tea.Model.
func (m CardCreateModel) View() string {
	if m.phase == phaseTypeSelect {
		return fmt.Sprintf(
			"Create card in deck: %s\n\nPress b for basic, c for cloze, Esc to cancel.\n",
			m.deck.Name,
		)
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
	b.WriteString("\nTab/Shift+Tab move · Enter submit · Ctrl+S save · Esc cancel")
	return b.String()
}
