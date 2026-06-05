package calc

import (
	"fmt"
	"math"
	"salarycalc/db"
	"time"
)

type MonthSummary struct {
	Year           int
	Month          int
	WorkingDays    int
	TotalShifts    int
	ShiftEarnings  float64
	ServiceEarnings float64
	PaidServices   float64
	PaychecksTotal float64
	MonthExpected  float64
	MonthReceived  float64
	MonthDebt      float64
	RunningDebt    float64
	AllTimeExpected float64
	AllTimeReceived float64
}

type DaySummary struct {
	Date           string
	Shift          *db.Shift
	Services       []db.Service
	ShiftEarnings  float64
	ServiceEarnings float64
	DayTotal       float64
}

func GetInitialDebt() float64 {
	val, err := db.GetSetting("initial_debt")
	if err != nil || val == "" {
		return 0
	}
	var debt float64
	_, err = fmt.Sscanf(val, "%f", &debt)
	if err != nil {
		return 0
	}
	return debt
}

func GetAllTimeExpected() (float64, error) {
	var shiftTotal float64
	err := db.DB.QueryRow("SELECT COALESCE(SUM(rate), 0) FROM shifts WHERE is_working=1").Scan(&shiftTotal)
	if err != nil {
		return 0, err
	}

	var serviceTotal float64
	err = db.DB.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM services").Scan(&serviceTotal)
	if err != nil {
		return 0, err
	}

	return shiftTotal + serviceTotal, nil
}

func GetAllTimeReceived() (float64, error) {
	var total float64
	err := db.DB.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM paychecks").Scan(&total)
	return total, err
}

func GetTotalDebt() (float64, error) {
	expected, err := GetAllTimeExpected()
	if err != nil {
		return 0, err
	}
	received, err := GetAllTimeReceived()
	if err != nil {
		return 0, err
	}
	initial := GetInitialDebt()
	return initial + expected - received, nil
}

func GetMonthSummary(year, month int) (*MonthSummary, error) {
	shifts, err := db.GetShiftsForMonth(year, month)
	if err != nil {
		return nil, err
	}

	services, err := db.GetServicesForMonth(year, month)
	if err != nil {
		return nil, err
	}

	paychecks, err := db.GetPaychecksForMonth(year, month)
	if err != nil {
		return nil, err
	}

	s := &MonthSummary{
		Year:  year,
		Month: month,
	}

	shiftMap := make(map[string]float64)
	for _, sh := range shifts {
		if sh.IsWorking {
			s.ShiftEarnings += sh.Rate
			s.TotalShifts++
			shiftMap[sh.Date] = sh.Rate
		}
	}

	for _, sv := range services {
		s.ServiceEarnings += sv.Amount
		if sv.IsPaid {
			s.PaidServices += sv.Amount
		}
	}

	for _, p := range paychecks {
		s.PaychecksTotal += p.Amount
	}

	start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
	end := start.AddDate(0, 1, -1)
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		dateStr := d.Format("2006-01-02")
		if _, ok := shiftMap[dateStr]; ok {
			s.WorkingDays++
		}
	}

	s.MonthExpected = s.ShiftEarnings + s.ServiceEarnings
	s.MonthReceived = s.PaychecksTotal
	s.MonthDebt = s.MonthExpected - s.MonthReceived

	allExpected, _ := GetAllTimeExpected()
	allReceived, _ := GetAllTimeReceived()
	s.AllTimeExpected = allExpected
	s.AllTimeReceived = allReceived
	s.RunningDebt = GetInitialDebt() + allExpected - allReceived

	return s, nil
}

func GetDaySummary(date string) (*DaySummary, error) {
	shift, err := db.GetShiftByDate(date)
	if err != nil {
		return nil, err
	}

	services, err := db.GetServicesForDate(date)
	if err != nil {
		return nil, err
	}

	s := &DaySummary{
		Date:     date,
		Shift:    shift,
		Services: services,
	}

	if shift != nil && shift.IsWorking {
		s.ShiftEarnings = shift.Rate
	}

	for _, sv := range services {
		s.ServiceEarnings += sv.Amount
	}

	s.DayTotal = s.ShiftEarnings + s.ServiceEarnings
	return s, nil
}

func GetMonthDays(year, month int) int {
	return time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.Local).Day()
}

func GetFirstWeekday(year, month int) time.Weekday {
	return time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local).Weekday()
}

func FormatMoney(v float64) string {
	abs := math.Abs(v)
	intPart := int(abs)
	thousands := intPart / 1000
	remainder := intPart % 1000

	var s string
	if thousands > 0 {
		s = fmt.Sprintf("%d %03d", thousands, remainder)
	} else {
		s = fmt.Sprintf("%d", remainder)
	}

	if v < 0 {
		return "-" + s + " ₽"
	}
	return s + " ₽"
}
