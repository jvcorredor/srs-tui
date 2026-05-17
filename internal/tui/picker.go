package tui

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/jvcorredor/srs-tui/internal/slug"
)

// DeckEntry describes a single deck shown in the picker.
type DeckEntry struct {
	Name     string
	Path     string
	DueCount int
}

// deckItem adapts a DeckEntry for the bubbles/list component.
type deckItem struct{ entry DeckEntry }

func (d deckItem) Title() string { return d.entry.Name }
func (d deckItem) Description() string {
	if d.entry.DueCount == 0 {
		return "no cards due"
	}
	if d.entry.DueCount == 1 {
		return "1 card due"
	}
	return fmt.Sprintf("%d cards due", d.entry.DueCount)
}
func (d deckItem) FilterValue() string { return d.entry.Name }

// OnSelectFunc is called when the user selects a deck in the picker. It
// receives the chosen deck and the picker itself as back, so the produced
// model can hand control back to the picker when it finishes. It returns the
// new tea.Model and tea.Cmd to replace the picker with.
type OnSelectFunc func(entry DeckEntry, back tea.Model) (tea.Model, tea.Cmd)

// RefreshMsg asks the picker to re-discover decks and recount due cards. It is
// emitted when control returns to the picker from a review session or the
// card-creation flow, keeping the displayed due-counts current.
type RefreshMsg struct{}

// requestRefresh is a tea.Cmd that emits a RefreshMsg.
func requestRefresh() tea.Msg { return RefreshMsg{} }

// PickerOption configures a PickerModel at construction time.
type PickerOption func(*PickerModel)

// WithDecksRoot sets the directory under which the picker creates new deck
// directories when the user presses N. Without it, deck creation is disabled.
func WithDecksRoot(root string) PickerOption {
	return func(m *PickerModel) { m.decksRoot = root }
}

// WithRefresh sets the function the picker calls to re-discover decks and
// recount due cards when it handles a RefreshMsg. Without it, RefreshMsg is a
// no-op.
func WithRefresh(fn func() []DeckEntry) PickerOption {
	return func(m *PickerModel) { m.refresh = fn }
}

// PickerModel is a Bubble Tea model that shows a list of decks with their
// due-card counts and lets the user pick one to review.
type PickerModel struct {
	list      list.Model
	onSelect  OnSelectFunc
	empty     bool
	items     []DeckEntry
	decksRoot string
	creating  bool
	nameInput textinput.Model
	refresh   func() []DeckEntry

	// width and height hold the last terminal size seen via WindowSizeMsg.
	// They are handed to the card-creation flow so it opens at the right
	// size rather than waiting for the next resize.
	width  int
	height int
}

// SelectedIndex returns the index of the currently highlighted deck.
func (m PickerModel) SelectedIndex() int {
	if m.empty || len(m.items) == 0 {
		return 0
	}
	return m.list.Index()
}

// NewPickerModel creates a PickerModel. If decks is empty or nil, the picker
// shows an empty-state message. onSelect is called when the user selects a deck.
func NewPickerModel(decks []DeckEntry, onSelect OnSelectFunc, opts ...PickerOption) PickerModel {
	var items []list.Item
	for _, d := range decks {
		items = append(items, deckItem{entry: d})
	}

	delegate := list.NewDefaultDelegate()
	l := list.New(items, delegate, 40, 20)
	l.Title = "Decks"
	l.KeyMap.PrevPage = key.NewBinding(key.WithKeys("esc"))
	l.AdditionalShortHelpKeys = func() []key.Binding {
		return []key.Binding{
			key.NewBinding(key.WithKeys("j"), key.WithHelp("j", "down")),
			key.NewBinding(key.WithKeys("k"), key.WithHelp("k", "up")),
			key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "new card")),
			key.NewBinding(key.WithKeys("N"), key.WithHelp("N", "new deck")),
		}
	}
	// AdditionalFullHelpKeys repeats the short-help bindings and adds the ones
	// that only warrant a mention in the expanded help shown by `?`.
	l.AdditionalFullHelpKeys = func() []key.Binding {
		return []key.Binding{
			key.NewBinding(key.WithKeys("j"), key.WithHelp("j", "down")),
			key.NewBinding(key.WithKeys("k"), key.WithHelp("k", "up")),
			key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "review deck")),
			key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "new card")),
			key.NewBinding(key.WithKeys("N"), key.WithHelp("N", "new deck")),
			key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "quit")),
		}
	}

	ti := textinput.New()
	ti.Prompt = "New deck: "
	ti.Placeholder = "deck name"

	m := PickerModel{
		list:      l,
		onSelect:  onSelect,
		empty:     len(decks) == 0,
		items:     decks,
		nameInput: ti,
	}
	for _, opt := range opts {
		opt(&m)
	}
	return m
}

// Init implements tea.Model.
func (m PickerModel) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m PickerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Ctrl+C quits from every picker state, including the deck-name overlay.
	if k, ok := msg.(tea.KeyMsg); ok && k.Type == tea.KeyCtrlC {
		return m, tea.Quit
	}
	// Remember the terminal size so it can be propagated into the
	// card-creation flow. The message still falls through to the list below,
	// which resizes itself on it.
	if ws, ok := msg.(tea.WindowSizeMsg); ok {
		m.width, m.height = ws.Width, ws.Height
	}
	if m.creating {
		return m.updateCreating(msg)
	}

	if _, ok := msg.(RefreshMsg); ok {
		return m.applyRefresh()
	}

	keyMsg, isKey := msg.(tea.KeyMsg)

	if m.empty {
		if isKey {
			switch keyMsg.String() {
			case "q":
				return m, tea.Quit
			case "N":
				return m.startCreating()
			}
		}
		return m, nil
	}

	if isKey {
		switch keyMsg.String() {
		case "q":
			return m, tea.Quit
		case "N":
			return m.startCreating()
		case "n":
			return m.openCardCreate()
		case "j":
			m.list.CursorDown()
			return m, nil
		case "k":
			m.list.CursorUp()
			return m, nil
		case "enter":
			if m.onSelect != nil {
				i := m.list.SelectedItem()
				if i == nil {
					return m, nil
				}
				entry := i.(deckItem).entry
				return m.onSelect(entry, m)
			}
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

// applyRefresh re-discovers decks via the refresh function and rebuilds the
// deck list. The cursor stays on the same deck when it still exists, so a
// refresh after review or card creation does not jump the user elsewhere.
// Without a refresh function it is a no-op.
func (m PickerModel) applyRefresh() (tea.Model, tea.Cmd) {
	if m.refresh == nil {
		return m, nil
	}

	selectedName := ""
	if sel, ok := m.list.SelectedItem().(deckItem); ok {
		selectedName = sel.entry.Name
	}

	entries := m.refresh()
	m.items = entries
	m.empty = len(entries) == 0

	items := make([]list.Item, len(entries))
	for i, e := range entries {
		items[i] = deckItem{entry: e}
	}
	cmd := m.list.SetItems(items)

	for i, e := range entries {
		if e.Name == selectedName {
			m.list.Select(i)
			break
		}
	}
	return m, cmd
}

// openCardCreate transitions to the card-creation flow for the currently
// highlighted deck. With no deck highlighted it is a no-op.
func (m PickerModel) openCardCreate() (tea.Model, tea.Cmd) {
	i := m.list.SelectedItem()
	if i == nil {
		return m, nil
	}
	entry := i.(deckItem).entry
	return NewCardCreateModel(entry, m), nil
}

// startCreating opens the inline deck-name textinput overlay.
func (m PickerModel) startCreating() (tea.Model, tea.Cmd) {
	m.creating = true
	m.nameInput.SetValue("")
	cmd := m.nameInput.Focus()
	return m, cmd
}

// updateCreating handles input while the deck-name textinput overlay is active.
func (m PickerModel) updateCreating(msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch keyMsg.String() {
		case "esc":
			m.creating = false
			m.nameInput.Blur()
			m.nameInput.SetValue("")
			return m, nil
		case "enter":
			name := slug.Slugify(m.nameInput.Value())
			if name == "" {
				// Nothing slug-worthy was typed; keep the overlay open.
				return m, nil
			}
			m.creating = false
			m.nameInput.Blur()
			m.nameInput.SetValue("")
			return m.createDeck(name)
		}
	}

	var cmd tea.Cmd
	m.nameInput, cmd = m.nameInput.Update(msg)
	return m, cmd
}

// createDeck creates the deck directory for the slugified name and adds it to
// the picker list with the cursor on it. If a deck with that name already
// exists, the cursor simply jumps to it. On success it transitions straight
// into the card-creation flow so the user can populate the new deck (US 19).
func (m PickerModel) createDeck(name string) (tea.Model, tea.Cmd) {
	path := filepath.Join(m.decksRoot, name)
	if err := os.MkdirAll(path, 0o755); err != nil {
		// Surfacing errors would require a status line the picker does not
		// yet have; for now leave the list unchanged on failure.
		return m, nil
	}

	for i, e := range m.items {
		if e.Name == name {
			m.list.Select(i)
			return NewCardCreateModel(e, m), nil
		}
	}

	entry := DeckEntry{Name: name, Path: path}
	m.items = append(m.items, entry)
	idx := len(m.items) - 1
	cmd := m.list.InsertItem(idx, deckItem{entry: entry})
	m.list.Select(idx)
	m.empty = false
	return NewCardCreateModel(entry, m), cmd
}

// View implements tea.Model.
func (m PickerModel) View() string {
	if m.creating {
		if m.empty {
			return m.nameInput.View() + "\nPress Esc to cancel."
		}
		return m.list.View() + "\n" + m.nameInput.View()
	}
	if m.empty {
		return "No decks found. Press `N` to create one, or run `srs init` to get started. Press `q` to quit."
	}
	return m.list.View()
}
