package ui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/IovAnto/gotodo/internal/storage"
	"github.com/IovAnto/gotodo/internal/todo"
)

type viewState int

const (
	viewList viewState = iota
	viewAdd
	viewDelete
	viewDeleted
)

type popupState int

const (
	popupNone popupState = iota
	popupHelp
	popupSort
)

type sortMode int

const (
	sortByCreated sortMode = iota
	sortByPriority
	sortByDone
)

func (s sortMode) String() string {
	switch s {
	case sortByPriority:
		return "priority"
	case sortByDone:
		return "done"
	default:
		return "created"
	}
}

// Model is the root Bubble Tea model.
type Model struct {
	todos           []todo.Todo
	deleted         []todo.DeletedTodo
	cursor          int
	deletedCursor   int
	state           viewState
	popup           popupState
	pendingSort     bool
	input           textinput.Model
	store           *storage.Storage
	width           int
	height          int
	newPriority     todo.Priority
	sortMode        sortMode
	sortReversed    bool
	statusMessage   string
	statusExpiresAt time.Time
}

func New(todos []todo.Todo, deleted []todo.DeletedTodo, store *storage.Storage) Model {
	ti := textinput.New()
	ti.Placeholder = "Write a new todo..."
	ti.CharLimit = 120
	ti.Width = 46

	m := Model{
		todos:        todos,
		deleted:      deleted,
		cursor:       0,
		state:        viewList,
		popup:        popupNone,
		input:        ti,
		store:        store,
		newPriority:  todo.PriorityMedium,
		sortMode:     sortByCreated,
		sortReversed: false,
	}

	m.applySorting()
	return m
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if !m.statusExpiresAt.IsZero() && time.Now().After(m.statusExpiresAt) {
		m.statusMessage = ""
		m.statusExpiresAt = time.Time{}
	}

	if msg, ok := msg.(tea.WindowSizeMsg); ok {
		m.width = msg.Width
		m.height = msg.Height
		m.syncInputWidth()
		return m, nil
	}

	key, ok := msg.(tea.KeyMsg)
	if !ok {
		if m.state == viewAdd {
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, cmd
		}
		return m, nil
	}

	if m.pendingSort {
		return m.updateSortCombo(key)
	}

	if m.popup != popupNone && m.state == viewList {
		switch key.String() {
		case "esc":
			m.popup = popupNone
			return m, nil
		case "h", "?":
			if m.popup == popupHelp {
				m.popup = popupNone
			} else {
				m.popup = popupHelp
			}
			return m, nil
		}
	}

	switch m.state {
	case viewList:
		return m.updateList(key)
	case viewAdd:
		return m.updateAdd(key)
	case viewDelete:
		return m.updateDelete(key)
	case viewDeleted:
		return m.updateDeleted(key)
	}

	return m, nil
}

func (m Model) View() string {
	switch m.state {
	case viewAdd:
		return m.renderAdd()
	case viewDelete:
		return m.renderDelete()
	case viewDeleted:
		return m.renderDeleted()
	default:
		return m.renderList()
	}
}

func (m Model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit

	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}

	case "down", "j":
		if m.cursor < len(m.todos)-1 {
			m.cursor++
		}

	case " ", "enter":
		if len(m.todos) > 0 {
			m.todos[m.cursor].Done = !m.todos[m.cursor].Done
			m.applySorting()
			m.persistActive()
		}

	case "a":
		m.state = viewAdd
		m.newPriority = todo.PriorityMedium
		m.input.Reset()
		m.syncInputWidth()
		m.popup = popupNone
		return m, m.input.Focus()

	case "d", "x":
		if len(m.todos) > 0 {
			m.state = viewDelete
		}

	case "p":
		if len(m.todos) > 0 {
			m.todos[m.cursor].Priority = (m.todos[m.cursor].Priority + 1) % 3
			m.applySorting()
			m.persistActive()
		}

	case "P":
		if len(m.todos) > 0 {
			m.todos[m.cursor].Priority = (m.todos[m.cursor].Priority + 2) % 3
			m.applySorting()
			m.persistActive()
		}

	case "t":
		m.state = viewDeleted
		if m.deletedCursor >= len(m.deleted) {
			m.deletedCursor = max(0, len(m.deleted)-1)
		}

	case "s":
		m.pendingSort = true
		m.popup = popupSort

	case "h", "?":
		if m.popup == popupHelp {
			m.popup = popupNone
		} else {
			m.popup = popupHelp
		}
	}

	return m, nil
}

func (m Model) updateSortCombo(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case "esc":
		m.pendingSort = false
		m.popup = popupNone
		return m, nil
	case "s":
		m.sortMode = sortByCreated
		m.sortReversed = false
		m.applySorting()
		m.persistActive()
		m.flashStatus("Sort: default")
	case "c":
		m.sortMode = sortByCreated
		m.sortReversed = false
		m.applySorting()
		m.persistActive()
		m.flashStatus("Sort: created")
	case "C":
		m.sortMode = sortByCreated
		m.sortReversed = true
		m.applySorting()
		m.persistActive()
		m.flashStatus("Sort: created reverse")
	case "p":
		m.sortMode = sortByPriority
		m.sortReversed = false
		m.applySorting()
		m.persistActive()
		m.flashStatus("Sort: priority")
	case "P":
		m.sortMode = sortByPriority
		m.sortReversed = true
		m.applySorting()
		m.persistActive()
		m.flashStatus("Sort: priority reverse")
	case "d":
		m.sortMode = sortByDone
		m.sortReversed = false
		m.applySorting()
		m.persistActive()
		m.flashStatus("Sort: done")
	case "D":
		m.sortMode = sortByDone
		m.sortReversed = true
		m.applySorting()
		m.persistActive()
		m.flashStatus("Sort: done reverse")
	default:
		m.flashStatus("Unknown sort combo")
	}

	m.pendingSort = false
	m.popup = popupNone
	return m, nil
}

func (m Model) updateAdd(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		title := strings.TrimSpace(m.input.Value())
		if title != "" {
			t := todo.New(title, m.newPriority)
			m.todos = append(m.todos, t)
			m.applySorting()
			m.cursor = m.findTodoIndex(t.ID)
			m.persistActive()
			m.flashStatus("Todo added")
		}
		m.state = viewList
		return m, nil

	case "esc":
		m.state = viewList
		return m, nil

	case "tab":
		m.newPriority = (m.newPriority + 1) % 3
		return m, nil
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m Model) updateDelete(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "enter":
		removed := m.todos[m.cursor]
		m.deleted = append([]todo.DeletedTodo{todo.NewDeleted(removed)}, m.deleted...)
		m.todos = append(m.todos[:m.cursor], m.todos[m.cursor+1:]...)
		if m.cursor > 0 && m.cursor >= len(m.todos) {
			m.cursor--
		}
		m.persistAll()
		m.flashStatus("Moved to deleted")
		m.state = viewList

	case "n", "esc":
		m.state = viewList
	}

	return m, nil
}

func (m Model) updateDeleted(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "t":
		m.state = viewList

	case "up", "k":
		if m.deletedCursor > 0 {
			m.deletedCursor--
		}

	case "down", "j":
		if m.deletedCursor < len(m.deleted)-1 {
			m.deletedCursor++
		}

	case "r", "u":
		if len(m.deleted) > 0 {
			restored := m.deleted[m.deletedCursor].Todo
			m.todos = append(m.todos, restored)
			m.deleted = append(m.deleted[:m.deletedCursor], m.deleted[m.deletedCursor+1:]...)
			if m.deletedCursor > 0 && m.deletedCursor >= len(m.deleted) {
				m.deletedCursor--
			}
			m.applySorting()
			m.cursor = m.findTodoIndex(restored.ID)
			m.persistAll()
			m.flashStatus("Restored")
		}

	case "d", "x", "backspace":
		if len(m.deleted) > 0 {
			m.deleted = append(m.deleted[:m.deletedCursor], m.deleted[m.deletedCursor+1:]...)
			if m.deletedCursor > 0 && m.deletedCursor >= len(m.deleted) {
				m.deletedCursor--
			}
			m.persistDeleted()
			m.flashStatus("Deleted forever")
		}
	}

	return m, nil
}

func (m Model) renderList() string {
	contentWidth := m.contentWidth()
	popup := m.renderBottomPopup(contentWidth)
	status := ""
	if m.statusMessage != "" {
		status = statusStyle.Render(m.statusMessage)
	}

	header := m.renderHeader(contentWidth, "todos")
	bodyRows := m.availableBodyRows(lipgloss.Height(header), lipgloss.Height(status), lipgloss.Height(popup))
	body := m.renderTodoBody(contentWidth, bodyRows, emptyStyle.Render("No todos yet - press a to add one."))
	return appContainerStyle(m.horizontalPadding()).Render(m.composeLayout(header, body, status, popup))
}

func (m Model) renderDeleted() string {
	contentWidth := m.contentWidth()
	header := m.renderHeader(contentWidth, "deleted")
	status := secondaryStyle.Render("r/u restore  x/d/backspace delete forever  esc back")
	bodyRows := m.availableBodyRows(lipgloss.Height(header), lipgloss.Height(status), 0)
	body := m.renderDeletedBody(contentWidth, bodyRows)
	return appContainerStyle(m.horizontalPadding()).Render(m.composeLayout(header, body, status, ""))
}

func (m Model) renderAdd() string {
	contentWidth := m.contentWidth()
	header := m.renderHeader(contentWidth, "new")
	popup := m.renderAddBottomPopup(contentWidth)
	bodyRows := m.availableBodyRows(lipgloss.Height(header), 0, lipgloss.Height(popup))
	body := m.renderTodoBody(contentWidth, bodyRows, emptyStyle.Render("Create your first todo."))
	return appContainerStyle(m.horizontalPadding()).Render(m.composeLayout(header, body, "", popup))
}

func (m Model) renderDelete() string {
	if len(m.todos) == 0 {
		return ""
	}

	var b strings.Builder
	contentWidth := m.contentWidth()
	b.WriteString(m.renderHeader(contentWidth, "delete"))
	b.WriteString("\n\n")

	content := deleteTitleStyle.Render("Move to deleted list?") + "\n" +
		itemSelectedStyle.Render(m.todos[m.cursor].Title) + "\n\n" +
		secondaryStyle.Render("enter: confirm  esc: cancel")

	overlay := deleteOverlayStyleForWidth(m.overlayWidth()).Render(content)
	b.WriteString(lipgloss.PlaceHorizontal(contentWidth, lipgloss.Center, overlay))

	return appContainerStyle(m.horizontalPadding()).Render(b.String())
}

func (m Model) renderAddBottomPopup(contentWidth int) string {
	content := bottomPopupTitleStyle.Render("add") + "  " + m.input.View() +
		"  " + secondaryStyle.Render("prio:") + " " + priorityStyle(int(m.newPriority)).Render(m.newPriority.String()) +
		"  " + secondaryStyle.Render("enter save  tab next  esc cancel")
	popupWidth := m.bottomPopupWidth(contentWidth)
	popup := bottomPopupStyle.Width(popupWidth).Render(content)
	return lipgloss.PlaceHorizontal(contentWidth, lipgloss.Center, popup)
}

func (m Model) renderTodoBody(contentWidth, bodyRows int, emptyMsg string) string {
	if bodyRows < 1 {
		bodyRows = 1
	}

	var lines []string
	if len(m.todos) == 0 {
		lines = append(lines, rowStyle.Width(contentWidth).Render(emptyMsg))
	} else {
		for _, index := range m.visibleRows(bodyRows) {
			t := m.todos[index]
			sel := index == m.cursor
			lines = append(lines, m.renderTodoRow(t, sel, contentWidth))
		}
	}

	for len(lines) < bodyRows {
		lines = append(lines, rowStyle.Width(contentWidth).Render(""))
	}

	return strings.Join(lines, "\n")
}

func (m Model) renderDeletedBody(contentWidth, bodyRows int) string {
	if bodyRows < 1 {
		bodyRows = 1
	}

	var lines []string
	if len(m.deleted) == 0 {
		lines = append(lines, rowStyle.Width(contentWidth).Render(emptyStyle.Render("Deleted list is empty.")))
	} else {
		for _, d := range m.deletedVisibleRows(bodyRows) {
			sel := d == m.deletedCursor
			item := m.deleted[d]
			label := fmt.Sprintf("%s  %s", item.Todo.Title, secondaryStyle.Render(formatRelative(item.DeletedAt)))
			if sel {
				lines = append(lines, rowSelectedStyle.Width(contentWidth).Render(label))
			} else {
				lines = append(lines, rowStyle.Width(contentWidth).Render(label))
			}
		}
	}

	for len(lines) < bodyRows {
		lines = append(lines, rowStyle.Width(contentWidth).Render(""))
	}

	return strings.Join(lines, "\n")
}

func (m Model) composeLayout(header, body, status, popup string) string {
	parts := []string{header, "", body}
	if status != "" {
		parts = append(parts, "")
		parts = append(parts, status)
	}
	if popup != "" {
		parts = append(parts, "")
		parts = append(parts, popup)
	}
	return strings.Join(parts, "\n")
}

func (m Model) availableBodyRows(headerLines, statusLines, popupLines int) int {
	separators := 1
	separators++
	if statusLines > 0 {
		separators++
	}
	if popupLines > 0 {
		separators++
	}

	rows := m.innerHeight() - headerLines - statusLines - popupLines - separators
	if rows < 1 {
		return 1
	}
	return rows
}

func (m Model) innerHeight() int {
	if m.height == 0 {
		return 20
	}
	h := m.height - 2
	if h < 8 {
		return 8
	}
	return h
}

func (m Model) renderBottomPopup(contentWidth int) string {
	switch {
	case m.pendingSort:
		lines := []string{
			bottomPopupTitleStyle.Render("Sorth method"),
			secondaryStyle.Render("s -> c created  s -> C created rev"),
			secondaryStyle.Render("s -> p priority  s -> P priority rev"),
			secondaryStyle.Render("esc cancel"),
		}
		popupWidth := m.bottomPopupWidth(contentWidth)
		popup := bottomPopupStyle.Width(popupWidth).Render(strings.Join(lines, "\n"))
		return lipgloss.PlaceHorizontal(contentWidth, lipgloss.Center, popup)
	case m.popup == popupHelp:
		lines := []string{
			bottomPopupTitleStyle.Render("help"),
			secondaryStyle.Render("j/k or arrows move  enter/space toggle  a add  d delete"),
			secondaryStyle.Render("p/P priority +/-  s sort combo  t deleted  h/? toggle help"),
			secondaryStyle.Render("q quit"),
		}
		popupWidth := m.bottomPopupWidth(contentWidth)
		popup := bottomPopupStyle.Width(popupWidth).Render(strings.Join(lines, "\n"))
		return lipgloss.PlaceHorizontal(contentWidth, lipgloss.Center, popup)
	default:
		return ""
	}
}

func (m Model) renderHeader(contentWidth int, section string) string {
	done := 0
	for _, t := range m.todos {
		if t.Done {
			done++
		}
	}

	left := titleStyle.Render("gotodo") + " " + secondaryStyle.Render(section)
	right := statsStyle.Render(fmt.Sprintf("%d/%d done", done, len(m.todos)))
	gap := contentWidth - lipgloss.Width(left) - lipgloss.Width(right)
	if gap > 1 {
		return left + strings.Repeat(" ", gap) + right
	}
	return left + "\n" + right
}

func (m Model) renderTodoRow(t todo.Todo, selected bool, width int) string {
	meta := secondaryStyle.Render(formatRelative(t.CreatedAt))

	title := itemStyle.Render(t.Title)
	if t.Done {
		if selected {
			title = itemDoneSelectedStyle.Render(t.Title)
		} else {
			title = itemDoneStyle.Render(t.Title)
		}
	} else if selected {
		title = itemSelectedStyle.Render(t.Title)
	}

	row := fmt.Sprintf("%s %s  %s", priorityDot(int(t.Priority), t.Done), title, meta)
	if selected {
		return rowSelectedStyle.Width(width).Render(row)
	}
	return rowStyle.Width(width).Render(row)
}

func (m *Model) flashStatus(msg string) {
	m.statusMessage = msg
	m.statusExpiresAt = time.Now().Add(2 * time.Second)
}

func (m *Model) syncInputWidth() {
	width := m.contentWidth() - 44
	if width < 20 {
		width = 20
	}
	m.input.Width = width
}

func (m Model) horizontalPadding() int {
	if m.width <= 70 {
		return 1
	}
	if m.width <= 110 {
		return 2
	}
	return 3
}

func (m Model) contentWidth() int {
	if m.width == 0 {
		return 80
	}
	w := m.width - (m.horizontalPadding() * 2)
	if w < 42 {
		return 42
	}
	if w > 110 {
		return 110
	}
	return w
}

func (m Model) bottomPopupWidth(contentWidth int) int {
	w := contentWidth - 6
	if w > 86 {
		w = 86
	}
	if w < 36 {
		w = 36
	}
	return w
}

func (m Model) overlayWidth() int {
	w := m.contentWidth() - 6
	if w > 72 {
		w = 72
	}
	if w < 32 {
		w = 32
	}
	return w
}

func (m Model) visibleRows(maxRows int) []int {
	if len(m.todos) == 0 {
		return nil
	}
	if maxRows < 1 {
		maxRows = 1
	}
	if len(m.todos) <= maxRows {
		rows := make([]int, len(m.todos))
		for i := range m.todos {
			rows[i] = i
		}
		return rows
	}

	start := m.cursor - maxRows/2
	if start < 0 {
		start = 0
	}
	end := start + maxRows
	if end > len(m.todos) {
		end = len(m.todos)
		start = end - maxRows
	}

	rows := make([]int, 0, end-start)
	for i := start; i < end; i++ {
		rows = append(rows, i)
	}
	return rows
}

func (m Model) deletedVisibleRows(maxRows int) []int {
	if len(m.deleted) == 0 {
		return nil
	}
	if maxRows < 1 {
		maxRows = 1
	}
	if len(m.deleted) <= maxRows {
		rows := make([]int, len(m.deleted))
		for i := range m.deleted {
			rows[i] = i
		}
		return rows
	}

	start := m.deletedCursor - maxRows/2
	if start < 0 {
		start = 0
	}
	end := start + maxRows
	if end > len(m.deleted) {
		end = len(m.deleted)
		start = end - maxRows
	}

	rows := make([]int, 0, end-start)
	for i := start; i < end; i++ {
		rows = append(rows, i)
	}
	return rows
}

func (m *Model) applySorting() {
	if len(m.todos) == 0 {
		m.cursor = 0
		return
	}

	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= len(m.todos) {
		m.cursor = len(m.todos) - 1
	}
	currentID := m.todos[m.cursor].ID

	sort.SliceStable(m.todos, func(i, j int) bool {
		a := m.todos[i]
		b := m.todos[j]

		var less bool
		switch m.sortMode {
		case sortByPriority:
			if a.Priority != b.Priority {
				less = a.Priority > b.Priority
			} else {
				less = a.CreatedAt.Before(b.CreatedAt)
			}
		case sortByDone:
			if a.Done != b.Done {
				less = !a.Done && b.Done
			} else {
				less = a.CreatedAt.Before(b.CreatedAt)
			}
		default:
			less = a.CreatedAt.Before(b.CreatedAt)
		}

		if m.sortReversed {
			return !less
		}
		return less
	})

	m.cursor = m.findTodoIndex(currentID)
	if m.cursor < 0 {
		m.cursor = 0
	}
}

func (m Model) findTodoIndex(id string) int {
	for i, t := range m.todos {
		if t.ID == id {
			return i
		}
	}
	return -1
}

func (m *Model) persistActive() {
	_ = m.store.Save(m.todos)
}

func (m *Model) persistDeleted() {
	_ = m.store.SaveDeleted(m.deleted)
}

func (m *Model) persistAll() {
	m.persistActive()
	m.persistDeleted()
}

func formatRelative(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	d := time.Since(t)
	if d < time.Minute {
		return "now"
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	if d < 7*24*time.Hour {
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
	return t.Format("2006-01-02")
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
