package tui

import "github.com/charmbracelet/bubbles/key"

type keyMap struct {
	Up          key.Binding
	Down        key.Binding
	Left        key.Binding
	Right       key.Binding
	Enter       key.Binding
	Back        key.Binding
	Quit        key.Binding
	Tab         key.Binding
	ShiftTab    key.Binding
	Delete      key.Binding
	DeleteShift key.Binding
	Summary     key.Binding
	NewShift    key.Binding
	NewService  key.Binding
	NewPaycheck   key.Binding
	ManageRates   key.Binding
	PaycheckLog   key.Binding
}

var keys = keyMap{
	Up: key.NewBinding(
		key.WithKeys("up"),
		key.WithHelp("↑", "вверх"),
	),
	Down: key.NewBinding(
		key.WithKeys("down"),
		key.WithHelp("↓", "вниз"),
	),
	Left: key.NewBinding(
		key.WithKeys("left"),
		key.WithHelp("←", "назад месяц"),
	),
	Right: key.NewBinding(
		key.WithKeys("right"),
		key.WithHelp("→", "вперёд месяц"),
	),
	Enter: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("Enter", "открыть день"),
	),
	Back: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("Esc", "назад"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "выход"),
	),
	Tab: key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("Tab", "след. поле"),
	),
	ShiftTab: key.NewBinding(
		key.WithKeys("shift+tab"),
		key.WithHelp("⇧Tab", "пред. поле"),
	),
	Delete: key.NewBinding(
		key.WithKeys("d"),
		key.WithHelp("d", "удалить"),
	),
	DeleteShift: key.NewBinding(
		key.WithKeys("D"),
		key.WithHelp("D", "удалить смену"),
	),
	Summary: key.NewBinding(
		key.WithKeys("s"),
		key.WithHelp("s", "сводка"),
	),
	NewShift: key.NewBinding(
		key.WithKeys("n"),
		key.WithHelp("n", "новая смена"),
	),
	NewService: key.NewBinding(
		key.WithKeys("u"),
		key.WithHelp("u", "новая услуга"),
	),
	NewPaycheck: key.NewBinding(
		key.WithKeys("p"),
		key.WithHelp("p", "новая выплата"),
	),
	ManageRates: key.NewBinding(
		key.WithKeys("r"),
		key.WithHelp("r", "ставка"),
	),
	PaycheckLog: key.NewBinding(
		key.WithKeys("l"),
		key.WithHelp("l", "журнал выплат"),
	),
}
