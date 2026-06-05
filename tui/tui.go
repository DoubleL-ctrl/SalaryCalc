package tui

import (
	"fmt"
	"strings"
	"time"

	"salarycalc/calc"
	"salarycalc/db"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type view int

const (
	viewCalendar view = iota
	viewDayDetail
	viewSummary
	viewShiftForm
	viewServiceForm
	viewPaycheckForm
	viewRateForm
	viewPaycheckList
)

type model struct {
	currentView view

	year  int
	month int

	cursorDay int

	daySummary *calc.DaySummary

	selectedService int

	shifts []db.Shift

	paycheckList  []db.Paycheck
	paycheckIdx   int

	inputs     []textinput.Model
	inputFocus int

	help help.Model

	width  int
	height int

	message string

	err error
}

func NewModel() model {
	m := model{
		currentView: viewCalendar,
		year:        time.Now().Year(),
		month:       int(time.Now().Month()),
		cursorDay:   time.Now().Day(),
		help:        help.New(),
	}

	today := time.Now()
	if today.Year() < 2026 || (today.Year() == 2026 && today.Month() < 6) {
		m.year = 2026
		m.month = 6
		m.cursorDay = 1
	}

	makeInputs := func(labels []string) []textinput.Model {
		inputs := make([]textinput.Model, len(labels))
		for i, l := range labels {
			inp := textinput.New()
			inp.Placeholder = l
			inp.CharLimit = 50
			if i == 0 {
				inp.Focus()
			}
			inputs[i] = inp
		}
		return inputs
	}

	m.inputs = makeInputs([]string{"Date (2006-01-02)"})

	m.loadShifts()

	return m
}

func (m *model) loadShifts() {
	shifts, err := db.GetShiftsForMonth(m.year, m.month)
	if err == nil {
		m.shifts = shifts
	}
}

func (m *model) showMessage(msg string) {
	m.message = msg
}

func (m *model) currentDate() string {
	return fmt.Sprintf("%04d-%02d-%02d", m.year, m.month, m.cursorDay)
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch m.currentView {
		case viewCalendar:
			return m.updateCalendar(msg)
		case viewDayDetail:
			return m.updateDayDetail(msg)
		case viewSummary:
			return m.updateSummary(msg)
		case viewShiftForm, viewServiceForm, viewPaycheckForm, viewRateForm:
			return m.updateForm(msg)
		case viewPaycheckList:
			return m.updatePaycheckList(msg)
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.help.Width = msg.Width

	}

	return m, nil
}

func (m *model) updateCalendar(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Quit):
		return m, tea.Quit

	case key.Matches(msg, keys.Left):
		m.cursorDay--
		if m.cursorDay < 1 {
			m.month--
			if m.month < 1 {
				m.month = 12
				m.year--
			}
			m.cursorDay = calc.GetMonthDays(m.year, m.month)
			m.loadShifts()
		}

	case key.Matches(msg, keys.Right):
		m.cursorDay++
		daysInMonth := calc.GetMonthDays(m.year, m.month)
		if m.cursorDay > daysInMonth {
			m.month++
			if m.month > 12 {
				m.month = 1
				m.year++
			}
			m.cursorDay = 1
			m.loadShifts()
		}

	case key.Matches(msg, keys.Up):
		m.cursorDay -= 7
		if m.cursorDay < 1 {
			m.cursorDay = 1
		}

	case key.Matches(msg, keys.Down):
		m.cursorDay += 7
		daysInMonth := calc.GetMonthDays(m.year, m.month)
		if m.cursorDay > daysInMonth {
			m.cursorDay = daysInMonth
		}

	case key.Matches(msg, keys.Enter):
		m.loadDayDetail()
		m.currentView = viewDayDetail

	case key.Matches(msg, keys.Summary):
		m.currentView = viewSummary

	case key.Matches(msg, keys.NewShift):
		m.loadShiftForm()
		m.currentView = viewShiftForm

	case key.Matches(msg, keys.NewService):
		m.loadServiceForm()
		m.currentView = viewServiceForm

	case key.Matches(msg, keys.NewPaycheck):
		m.loadPaycheckForm()
		m.currentView = viewPaycheckForm

	case key.Matches(msg, keys.ManageRates):
		m.loadRateForm()
		m.currentView = viewRateForm

	case key.Matches(msg, keys.PaycheckLog):
		m.loadPaycheckList()
		m.currentView = viewPaycheckList
	}

	return m, nil
}

func (m *model) updateDayDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Back):
		m.currentView = viewCalendar

	case key.Matches(msg, keys.NewShift):
		m.loadShiftForm()
		m.currentView = viewShiftForm

	case key.Matches(msg, keys.NewService):
		m.loadServiceForm()
		m.currentView = viewServiceForm

	case key.Matches(msg, keys.Up):
		if m.selectedService > 0 {
			m.selectedService--
		}

	case key.Matches(msg, keys.Down):
		if m.daySummary != nil && m.selectedService < len(m.daySummary.Services)-1 {
			m.selectedService++
		}

	case key.Matches(msg, keys.Delete):
		if m.daySummary != nil && len(m.daySummary.Services) > 0 && m.selectedService < len(m.daySummary.Services) {
			sv := m.daySummary.Services[m.selectedService]
			db.DeleteService(sv.ID)
			m.loadDayDetail()
			m.showMessage("Услуга удалена")
		}

	case key.Matches(msg, keys.DeleteShift):
		if m.daySummary != nil && m.daySummary.Shift != nil {
			db.DeleteShift(m.daySummary.Shift.ID)
			m.loadDayDetail()
			m.showMessage("Смена удалена")
		}
	}

	return m, nil
}

func (m *model) updateSummary(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Back), key.Matches(msg, keys.Quit):
		m.currentView = viewCalendar
	}
	return m, nil
}

func (m *model) updateForm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Back):
		switch m.currentView {
		case viewShiftForm:
			m.currentView = viewCalendar
		case viewServiceForm:
			if m.daySummary != nil {
				m.currentView = viewDayDetail
			} else {
				m.currentView = viewCalendar
			}
		case viewPaycheckForm:
			m.loadPaycheckList()
			m.currentView = viewPaycheckList
		case viewRateForm:
			m.currentView = viewCalendar
		}

	case key.Matches(msg, keys.Tab):
		m.inputFocus = (m.inputFocus + 1) % len(m.inputs)

	case key.Matches(msg, keys.ShiftTab):
		m.inputFocus = (m.inputFocus - 1 + len(m.inputs)) % len(m.inputs)

	case key.Matches(msg, keys.Enter):
		m.saveForm()
	}

	for i := range m.inputs {
		m.inputs[i].Blur()
	}
	m.inputs[m.inputFocus].Focus()
	var cmd tea.Cmd
	m.inputs[m.inputFocus], cmd = m.inputs[m.inputFocus].Update(msg)
	return m, cmd
}

func (m *model) loadDayDetail() {
	date := m.currentDate()
	summary, err := calc.GetDaySummary(date)
	if err != nil {
		m.err = err
		return
	}
	m.daySummary = summary
	m.selectedService = 0
}

func (m *model) loadShiftForm() {
	date := m.currentDate()
	shift, _ := db.GetShiftByDate(date)

	rate := 0.0
	if shift != nil {
		rate = shift.Rate
	} else {
		r := db.GetShiftRateForDate(date)
		if r > 0 {
			rate = r
		}
	}

	m.inputs = []textinput.Model{textinput.New(), textinput.New(), textinput.New(), textinput.New()}
	m.inputs[0].Placeholder = fmt.Sprintf("Date [%s]", date)
	m.inputs[0].SetValue(date)
	m.inputs[1].Placeholder = "Rate (₽)"
	if rate > 0 {
		m.inputs[1].SetValue(fmt.Sprintf("%.0f", rate))
	}
	m.inputs[2].Placeholder = "Hours"
	m.inputs[3].Placeholder = "Note (optional)"
	m.inputFocus = 0
	m.inputs[0].Focus()
}

func (m *model) loadServiceForm() {
	date := m.currentDate()
	m.inputs = []textinput.Model{textinput.New(), textinput.New(), textinput.New()}
	m.inputs[0].Placeholder = fmt.Sprintf("Date [%s]", date)
	m.inputs[0].SetValue(date)
	m.inputs[1].Placeholder = "Description"
	m.inputs[2].Placeholder = "Amount (₽)"
	m.inputFocus = 0
	m.inputs[0].Focus()
}

func (m *model) loadPaycheckForm() {
	date := m.currentDate()
	m.inputs = []textinput.Model{textinput.New(), textinput.New(), textinput.New()}
	m.inputs[0].Placeholder = fmt.Sprintf("Date [%s]", date)
	m.inputs[0].SetValue(date)
	m.inputs[1].Placeholder = "Amount (₽)"
	m.inputs[2].Placeholder = "Description (optional)"
	m.inputFocus = 0
	m.inputs[0].Focus()
}

func (m *model) loadRateForm() {
	m.inputs = []textinput.Model{textinput.New(), textinput.New()}
	m.inputs[0].Placeholder = "Start date (2006-01-02)"
	m.inputs[0].SetValue(m.currentDate())
	m.inputs[1].Placeholder = "New rate (₽)"
	r, _ := db.GetActiveRate()
	if r > 0 {
		m.inputs[1].SetValue(fmt.Sprintf("%.0f", r))
	}
	m.inputFocus = 0
	m.inputs[0].Focus()
}

func (m *model) loadPaycheckList() {
	paychecks, err := db.GetAllPaychecks()
	if err != nil {
		m.err = err
		return
	}
	m.paycheckList = paychecks
	m.paycheckIdx = 0
}

func (m *model) updatePaycheckList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Back), key.Matches(msg, keys.Quit):
		m.currentView = viewCalendar

	case key.Matches(msg, keys.Up):
		if m.paycheckIdx > 0 {
			m.paycheckIdx--
		}

	case key.Matches(msg, keys.Down):
		if m.paycheckIdx < len(m.paycheckList)-1 {
			m.paycheckIdx++
		}

	case key.Matches(msg, keys.NewPaycheck):
		m.loadPaycheckForm()
		m.currentView = viewPaycheckForm

	case key.Matches(msg, keys.Delete):
		if len(m.paycheckList) > 0 && m.paycheckIdx < len(m.paycheckList) {
			p := m.paycheckList[m.paycheckIdx]
			db.DeletePaycheck(p.ID)
			m.loadPaycheckList()
			m.showMessage("Выплата удалена")
		}
	}

	return m, nil
}

func (m model) renderPaycheckList() string {
	var b strings.Builder

	total := 0.0
	for _, p := range m.paycheckList {
		total += p.Amount
	}

	b.WriteString(HeaderBarStyle.Render(fmt.Sprintf("Журнал выплат — всего: %s", calc.FormatMoney(total))))
	b.WriteString("\n")
	b.WriteString(DividerStyle.Render(strings.Repeat("─", 55)))
	b.WriteString("\n\n")

	if len(m.paycheckList) == 0 {
		b.WriteString(SubduedStyle.Render("  Выплат пока нет"))
		b.WriteString("\n")
	} else {
		header := fmt.Sprintf("  %-12s %10s  %s", "Дата", "Сумма", "Описание")
		b.WriteString(SubduedStyle.Render(header))
		b.WriteString("\n")
		b.WriteString(DividerStyle.Render(strings.Repeat("─", 55)))
		b.WriteString("\n")

		for i, p := range m.paycheckList {
			marker := " "
			if i == m.paycheckIdx {
				marker = "▸"
			}

			line := fmt.Sprintf("  %s %-12s %10s  %s",
				marker, p.Date, calc.FormatMoney(p.Amount), p.Description)

			if i == m.paycheckIdx {
				b.WriteString(CellSelected.Copy().Width(len(line) + 2).Render(line))
			} else {
				b.WriteString(line)
			}
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")
	b.WriteString(DividerStyle.Render(strings.Repeat("─", 55)))
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("  Всего выплачено: %s\n", WarnStyle.Render(calc.FormatMoney(total))))

	b.WriteString("\n")
	b.WriteString(HelpStyle.Render("↑↓  p:новая выплата  d:удалить  Esc:назад"))

	if m.message != "" {
		b.WriteString("\n" + InfoStyle.Render("✓ "+m.message))
	}

	return AppStyle.Render(b.String())
}

func (m *model) saveForm() {
	switch m.currentView {
	case viewShiftForm:
		date := m.inputs[0].Value()
		if date == "" {
			date = m.currentDate()
		}
		var rate float64
		fmt.Sscanf(m.inputs[1].Value(), "%f", &rate)
		var hours float64
		fmt.Sscanf(m.inputs[2].Value(), "%f", &hours)
		note := m.inputs[3].Value()

		shift := db.Shift{
			Date:      date,
			IsWorking: rate > 0,
			Rate:      rate,
			Hours:     hours,
			Status:    "work",
			Note:      note,
		}

		existing, _ := db.GetShiftByDate(date)
		if existing != nil {
			shift.ID = existing.ID
		}

		_, err := db.UpsertShift(shift)
		if err != nil {
			m.err = err
			return
		}
		m.showMessage("Смена сохранена")

	case viewServiceForm:
		date := m.inputs[0].Value()
		if date == "" {
			date = m.currentDate()
		}
		desc := m.inputs[1].Value()
		var amount float64
		fmt.Sscanf(m.inputs[2].Value(), "%f", &amount)

		if desc == "" || amount <= 0 {
			m.showMessage("Заполните описание и сумму")
			return
		}

		sv := db.Service{
			Date:        date,
			Description: desc,
			Amount:      amount,
			IsPaid:      false,
		}

		_, err := db.AddService(sv)
		if err != nil {
			m.err = err
			return
		}
		m.showMessage("Услуга добавлена")

	case viewPaycheckForm:
		date := m.inputs[0].Value()
		if date == "" {
			date = m.currentDate()
		}
		var amount float64
		fmt.Sscanf(m.inputs[1].Value(), "%f", &amount)
		desc := m.inputs[2].Value()

		if amount <= 0 {
			m.showMessage("Укажите сумму выплаты")
			return
		}

		p := db.Paycheck{
			Date:        date,
			Amount:      amount,
			Description: desc,
		}

		_, err := db.AddPaycheck(p)
		if err != nil {
			m.err = err
			return
		}
		m.showMessage("Выплата добавлена")

	case viewRateForm:
		date := m.inputs[0].Value()
		var rate float64
		fmt.Sscanf(m.inputs[1].Value(), "%f", &rate)

		if date == "" || rate <= 0 {
			m.showMessage("Укажите дату и ставку")
			return
		}

		err := db.SaveShiftRate(date, rate)
		if err != nil {
			m.err = err
			return
		}
		m.showMessage("Ставка сохранена")
	}

	m.loadShifts()

	switch m.currentView {
	case viewShiftForm:
		m.currentView = viewCalendar
	case viewServiceForm:
		if m.daySummary != nil {
			m.loadDayDetail()
			m.currentView = viewDayDetail
		} else {
			m.currentView = viewCalendar
		}
	case viewPaycheckForm:
		m.loadPaycheckList()
		m.currentView = viewPaycheckList
	case viewRateForm:
		m.currentView = viewCalendar
	}
}

func (m model) View() string {
	switch m.currentView {
	case viewCalendar:
		return m.renderCalendar()
	case viewDayDetail:
		return m.renderDayDetail()
	case viewSummary:
		return m.renderSummary()
	case viewShiftForm, viewServiceForm, viewPaycheckForm, viewRateForm:
		return m.renderForm()
	case viewPaycheckList:
		return m.renderPaycheckList()
	}
	return "unknown view"
}

func (m model) renderCalendar() string {
	var b strings.Builder

	title := fmt.Sprintf("  %s %d  ", time.Month(m.month).String(), m.year)
	b.WriteString(HeaderBarStyle.Render(title))
	b.WriteString("\n\n")

	weekdays := []string{" Пн", " Вт", " Ср", " Чт", " Пт", " Сб", " Вс"}
	for _, d := range weekdays {
		b.WriteString(WeekdayStyle.Render(d))
	}
	b.WriteString("\n")

	b.WriteString(DividerStyle.Render(strings.Repeat("─", 52)))
	b.WriteString("\n")

	firstWeekday := calc.GetFirstWeekday(m.year, m.month)
	daysInMonth := calc.GetMonthDays(m.year, m.month)

	shiftMap := make(map[string]*db.Shift)
	for i := range m.shifts {
		shiftMap[m.shifts[i].Date] = &m.shifts[i]
	}

	serviceDays := make(map[string]bool)
	services, _ := db.GetServicesForMonth(m.year, m.month)
	for _, sv := range services {
		serviceDays[sv.Date] = true
	}

	for i := 0; i < int(firstWeekday); i++ {
		b.WriteString(CellDefault.Render(""))
	}

	today := time.Now()
	col := int(firstWeekday)

	cellWidth := 7
	for day := 1; day <= daysInMonth; day++ {
		dateStr := fmt.Sprintf("%04d-%02d-%02d", m.year, m.month, day)
		dayStr := fmt.Sprintf("%d", day)

		isToday := today.Format("2006-01-02") == dateStr
		isSelected := day == m.cursorDay
		shift := shiftMap[dateStr]
		hasServices := serviceDays[dateStr]

		var cell lipgloss.Style
		switch {
		case isSelected && isToday && hasServices:
			cell = CellSelectedServices.Copy().Width(cellWidth)
		case isSelected && isToday && shift != nil && shift.IsWorking:
			cell = CellSelectedWork.Copy().Width(cellWidth)
		case isSelected && isToday:
			cell = CellSelected.Copy().Width(cellWidth)
		case isSelected && hasServices:
			cell = CellSelectedServices.Copy().Width(cellWidth)
		case isSelected && shift != nil && shift.IsWorking:
			cell = CellSelectedWork.Copy().Width(cellWidth)
		case isSelected:
			cell = CellSelected.Copy().Width(cellWidth)
		case isToday && shift != nil && shift.IsWorking:
			cell = CellTodayWork.Copy().Width(cellWidth)
		case isToday:
			cell = CellToday.Copy().Width(cellWidth)
		case shift != nil && shift.IsWorking && hasServices:
			cell = CellWorkServices.Copy().Width(cellWidth)
		case shift != nil && shift.IsWorking:
			cell = CellWork.Copy().Width(cellWidth)
		case shift != nil && !shift.IsWorking:
			cell = CellNonWork.Copy().Width(cellWidth)
		case hasServices:
			cell = CellServices.Copy().Width(cellWidth)
		default:
			cell = CellDefault.Copy().Width(cellWidth)
		}

		b.WriteString(cell.Render(dayStr))

		col++
		if col > 6 {
			b.WriteString("\n")
			col = 0
		}
	}

	if col > 0 {
		b.WriteString("\n")
	}

	b.WriteString(DividerStyle.Render(strings.Repeat("─", 52)))
	b.WriteString("\n")

	debt, err := calc.GetTotalDebt()
	if err == nil {
		b.WriteString(WarnStyle.Render("⚠ ДОЛГ: "))
		if debt > 0 {
			b.WriteString(WarnStyle.Render(calc.FormatMoney(debt)))
		} else {
			b.WriteString(InfoStyle.Render(calc.FormatMoney(-debt) + " (переплата)"))
		}
		b.WriteString("\n")
	}

	b.WriteString(SubduedStyle.Render("██ раб  ● услуги  ░ не раб  ▓ сегодня"))
	b.WriteString("\n")

	b.WriteString(HelpStyle.Render(
		"←→↑↓  Enter  s:сводка  n:смена  u:услуга  p:выплата  l:журнал  r:ставка  q:выход",
	))

	if m.message != "" {
		b.WriteString("\n" + InfoStyle.Render("✓ "+m.message))
	}
	if m.err != nil {
		b.WriteString("\n" + WarnStyle.Render("✗ "+m.err.Error()))
	}

	return AppStyle.Render(b.String())
}

func (m model) renderDayDetail() string {
	if m.daySummary == nil {
		return "No data"
	}

	var b strings.Builder
	date := m.daySummary.Date
	t, _ := time.Parse("2006-01-02", date)

	weekday := t.Weekday()
	weekdayNames := []string{"Воскресенье", "Понедельник", "Вторник", "Среда", "Четверг", "Пятница", "Суббота"}

	b.WriteString(HeaderBarStyle.Render(fmt.Sprintf("%s — %s", date, weekdayNames[weekday])))
	b.WriteString("\n")
	b.WriteString(DividerStyle.Render(strings.Repeat("─", 40)))
	b.WriteString("\n\n")

	if m.daySummary.Shift != nil {
		sh := m.daySummary.Shift
		statusName := map[string]string{
			"work":     "Рабочий",
			"sick":     "Больничный",
			"vacation": "Отпуск",
			"idle":     "Простой",
		}
		sn := statusName[sh.Status]
		if sn == "" {
			sn = sh.Status
		}

		statusColor := WarnStyle
		if sh.Status == "work" {
			statusColor = CellWork
		}

		b.WriteString(FormLabelStyle.Render("Смена"))
		b.WriteString("\n")
		b.WriteString(fmt.Sprintf("  Статус: %s\n", statusColor.Render(sn)))
		b.WriteString(fmt.Sprintf("  Ставка: %.0f ₽\n", sh.Rate))
		if sh.Hours > 0 {
			b.WriteString(fmt.Sprintf("  Часы: %.1f\n", sh.Hours))
		}
		if sh.Note != "" {
			b.WriteString(fmt.Sprintf("  Заметка: %s\n", sh.Note))
		}
		b.WriteString(fmt.Sprintf("  Начислено: %s\n", CellWork.Render(calc.FormatMoney(sh.Rate))))
	} else {
		b.WriteString(SubduedStyle.Render("Нет смены в этот день"))
	}

	b.WriteString("\n\n")
	b.WriteString(FormLabelStyle.Render("Услуги"))
	b.WriteString("\n")

	if len(m.daySummary.Services) == 0 {
		b.WriteString(SubduedStyle.Render("  Нет услуг\n"))
	} else {
		for i, sv := range m.daySummary.Services {
			marker := " "
			if i == m.selectedService {
				marker = "▸"
			}

			paidStr := "✗"
			paidStyle := WarnStyle
			if sv.IsPaid {
				paidStr = "✓"
				paidStyle = CellWork
			}

			line := fmt.Sprintf("  %s %-20s %8s %s", marker, sv.Description, calc.FormatMoney(sv.Amount), paidStyle.Render(paidStr))
			b.WriteString(line)
			b.WriteString("\n")
		}
	}

	total := m.daySummary.DayTotal
	b.WriteString("\n")
	b.WriteString(DividerStyle.Render(strings.Repeat("─", 40)))
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("  Итого за день:  %s\n", CellServices.Render(calc.FormatMoney(total))))

	b.WriteString("\n")
	b.WriteString(HelpStyle.Render(
		"n:смена  u:услуга  d:удалить  D:удалить смену  Esc:назад",
	))

	if m.message != "" {
		b.WriteString("\n" + InfoStyle.Render("✓ "+m.message))
	}

	return AppStyle.Render(b.String())
}

func (m model) renderSummary() string {
	summary, err := calc.GetMonthSummary(m.year, m.month)
	if err != nil {
		return WarnStyle.Render("Ошибка: " + err.Error())
	}

	var b strings.Builder

	b.WriteString(HeaderBarStyle.Render(fmt.Sprintf("Сводка — %s %d", time.Month(m.month).String(), m.year)))
	b.WriteString("\n")
	b.WriteString(DividerStyle.Render(strings.Repeat("─", 45)))
	b.WriteString("\n\n")

	initDebt := calc.GetInitialDebt()

	b.WriteString(FormLabelStyle.Render("Общая информация"))
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("  Стартовый долг:  %s\n", WarnStyle.Render(calc.FormatMoney(initDebt))))
	b.WriteString(fmt.Sprintf("  Рабочих дней:    %d\n", summary.WorkingDays))
	b.WriteString(fmt.Sprintf("  Всего смен:      %d\n", summary.TotalShifts))
	b.WriteString("\n")

	b.WriteString(FormLabelStyle.Render("За месяц"))
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("  Начислено (смены): %s\n", CellWork.Render(calc.FormatMoney(summary.ShiftEarnings))))
	b.WriteString(fmt.Sprintf("  Услуги:            %s\n", CellServices.Render(calc.FormatMoney(summary.ServiceEarnings))))
	b.WriteString(fmt.Sprintf("  Всего начислено:   %s\n", FormLabelStyle.Render(calc.FormatMoney(summary.MonthExpected))))
	b.WriteString(fmt.Sprintf("  Выплачено:         %s\n", calc.FormatMoney(summary.MonthReceived)))
	b.WriteString("\n")

	monthDebt := summary.MonthDebt
	if monthDebt > 0 {
		b.WriteString(fmt.Sprintf("  Долг за месяц:     %s\n", WarnStyle.Render(calc.FormatMoney(monthDebt))))
	} else {
		b.WriteString(fmt.Sprintf("  Переплата:         %s\n", CellWork.Render(calc.FormatMoney(-monthDebt))))
	}
	b.WriteString("\n")

	b.WriteString(FormLabelStyle.Render("Общий долг (с учётом стартового)"))
	b.WriteString("\n")

	runningDebt := summary.RunningDebt
	if runningDebt > 0 {
		b.WriteString(fmt.Sprintf("  %s\n", WarnStyle.Render(calc.FormatMoney(runningDebt))))
	} else {
		b.WriteString(fmt.Sprintf("  %s\n", CellWork.Render(calc.FormatMoney(-runningDebt)+" (переплата)")))
	}

	b.WriteString("\n")
	b.WriteString(DividerStyle.Render(strings.Repeat("─", 45)))
	b.WriteString("\n")
	b.WriteString(SubduedStyle.Render(fmt.Sprintf("  Начислено всего: %s  |  Выплачено всего: %s",
		calc.FormatMoney(summary.AllTimeExpected), calc.FormatMoney(summary.AllTimeReceived))))

	b.WriteString("\n\n")
	b.WriteString(HelpStyle.Render("Esc: назад  q: выход"))

	return AppStyle.Render(b.String())
}

func (m model) renderForm() string {
	var title string
	switch m.currentView {
	case viewShiftForm:
		title = "Добавить/редактировать смену"
	case viewServiceForm:
		title = "Добавить услугу"
	case viewPaycheckForm:
		title = "Добавить выплату"
	case viewRateForm:
		title = "Изменить ставку за смену"
	}

	var b strings.Builder
	b.WriteString(HeaderBarStyle.Render(title))
	b.WriteString("\n")
	b.WriteString(DividerStyle.Render(strings.Repeat("─", 40)))
	b.WriteString("\n\n")

	for i, inp := range m.inputs {
		if i == m.inputFocus {
			b.WriteString("▸ ")
		} else {
			b.WriteString("  ")
		}

		var label string
		switch m.currentView {
		case viewShiftForm:
			switch i {
			case 0:
				label = "Дата:"
			case 1:
				label = "Ставка (₽):"
			case 2:
				label = "Часы:"
			case 3:
				label = "Заметка:"
			}
		case viewServiceForm:
			switch i {
			case 0:
				label = "Дата:"
			case 1:
				label = "Описание:"
			case 2:
				label = "Сумма (₽):"
			}
		case viewPaycheckForm:
			switch i {
			case 0:
				label = "Дата:"
			case 1:
				label = "Сумма (₽):"
			case 2:
				label = "Описание:"
			}
		case viewRateForm:
			switch i {
			case 0:
				label = "Дата начала:"
			case 1:
				label = "Новая ставка (₽):"
			}
		}

		b.WriteString(FormLabelStyle.Render(label))
		b.WriteString(" ")
		b.WriteString(inp.View())
		if i < len(m.inputs)-1 {
			b.WriteString("\n\n")
		}
	}

	b.WriteString("\n\n")
	b.WriteString(HelpStyle.Render("Tab: след. поле  Enter: сохранить  Esc: отмена"))

	if m.message != "" {
		b.WriteString("\n" + InfoStyle.Render("✓ "+m.message))
	}
	if m.err != nil {
		b.WriteString("\n" + WarnStyle.Render("✗ "+m.err.Error()))
	}

	return AppStyle.Render(b.String())
}
