package db

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

type Shift struct {
	ID        int64
	Date      string
	IsWorking bool
	Rate      float64
	Hours     float64
	Status    string
	Note      string
}

type Service struct {
	ID          int64
	Date        string
	Description string
	Amount      float64
	IsPaid      bool
}

type Paycheck struct {
	ID          int64
	Date        string
	Amount      float64
	Description string
}

type ShiftRate struct {
	ID        int64
	StartDate string
	Rate      float64
}

type DayInfo struct {
	Date      string
	IsWorking bool
	Rate      float64
	Hours     float64
	Status    string
	Note      string
	HasShift  bool
	Services  []Service
	DayTotal  float64
}

func Init(path string) error {
	var err error
	DB, err = sql.Open("sqlite", path)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}

	DB.Exec("PRAGMA journal_mode=WAL")
	DB.Exec("PRAGMA foreign_keys=ON")

	if err := migrate(); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	return nil
}

func migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS settings (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS shift_rates (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		start_date TEXT NOT NULL,
		rate REAL NOT NULL
	);

	CREATE TABLE IF NOT EXISTS shifts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		date TEXT NOT NULL UNIQUE,
		is_working INTEGER NOT NULL DEFAULT 0,
		rate REAL NOT NULL DEFAULT 0,
		hours REAL NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'work',
		note TEXT NOT NULL DEFAULT ''
	);

	CREATE TABLE IF NOT EXISTS services (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		date TEXT NOT NULL,
		description TEXT NOT NULL,
		amount REAL NOT NULL,
		is_paid INTEGER NOT NULL DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS paychecks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		date TEXT NOT NULL,
		amount REAL NOT NULL,
		description TEXT NOT NULL DEFAULT ''
	);
	`
	_, err := DB.Exec(schema)
	if err != nil {
		return err
	}

	return initDefaults()
}

func initDefaults() error {
	var count int
	err := DB.QueryRow("SELECT COUNT(*) FROM settings WHERE key='initial_debt'").Scan(&count)
	if err != nil {
		return err
	}
	if count == 0 {
		_, err = DB.Exec("INSERT INTO settings (key, value) VALUES ('initial_debt', '500000')")
		if err != nil {
			return err
		}
	}
	return nil
}

func GetSetting(key string) (string, error) {
	var val string
	err := DB.QueryRow("SELECT value FROM settings WHERE key=?", key).Scan(&val)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return val, err
}

func SetSetting(key, value string) error {
	_, err := DB.Exec("INSERT OR REPLACE INTO settings (key, value) VALUES (?, ?)", key, value)
	return err
}

func GetShiftRateForDate(date string) float64 {
	var rate float64
	err := DB.QueryRow("SELECT rate FROM shift_rates WHERE start_date <= ? ORDER BY start_date DESC LIMIT 1", date).Scan(&rate)
	if err != nil {
		return 0
	}
	return rate
}

func GetActiveRate() (float64, error) {
	today := time.Now().Format("2006-01-02")
	var rate float64
	err := DB.QueryRow("SELECT rate FROM shift_rates WHERE start_date <= ? ORDER BY start_date DESC LIMIT 1", today).Scan(&rate)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return rate, err
}

func SaveShiftRate(startDate string, rate float64) error {
	_, err := DB.Exec("INSERT INTO shift_rates (start_date, rate) VALUES (?, ?)", startDate, rate)
	return err
}

func GetAllShiftRates() ([]ShiftRate, error) {
	rows, err := DB.Query("SELECT id, start_date, rate FROM shift_rates ORDER BY start_date DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rates []ShiftRate
	for rows.Next() {
		var r ShiftRate
		if err := rows.Scan(&r.ID, &r.StartDate, &r.Rate); err != nil {
			return nil, err
		}
		rates = append(rates, r)
	}
	return rates, nil
}

func UpsertShift(s Shift) (int64, error) {
	if s.ID > 0 {
		_, err := DB.Exec(`
			UPDATE shifts SET date=?, is_working=?, rate=?, hours=?, status=?, note=?
			WHERE id=?`, s.Date, boolToInt(s.IsWorking), s.Rate, s.Hours, s.Status, s.Note, s.ID)
		return s.ID, err
	}

	s.IsWorking = true
	result, err := DB.Exec(`
		INSERT INTO shifts (date, is_working, rate, hours, status, note)
		VALUES (?, ?, ?, ?, ?, ?)`,
		s.Date, boolToInt(s.IsWorking), s.Rate, s.Hours, s.Status, s.Note)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func GetShiftByDate(date string) (*Shift, error) {
	var s Shift
	var isWork int
	err := DB.QueryRow(
		"SELECT id, date, is_working, rate, hours, status, note FROM shifts WHERE date=?",
		date,
	).Scan(&s.ID, &s.Date, &isWork, &s.Rate, &s.Hours, &s.Status, &s.Note)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	s.IsWorking = isWork != 0
	return &s, nil
}

func GetShiftsForMonth(year, month int) ([]Shift, error) {
	start := fmt.Sprintf("%04d-%02d-01", year, month)
	end := fmt.Sprintf("%04d-%02d-31", year, month)

	rows, err := DB.Query(
		"SELECT id, date, is_working, rate, hours, status, note FROM shifts WHERE date >= ? AND date <= ? ORDER BY date",
		start, end,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var shifts []Shift
	for rows.Next() {
		var s Shift
		var isWork int
		if err := rows.Scan(&s.ID, &s.Date, &isWork, &s.Rate, &s.Hours, &s.Status, &s.Note); err != nil {
			return nil, err
		}
		s.IsWorking = isWork != 0
		shifts = append(shifts, s)
	}
	return shifts, nil
}

func DeleteShift(id int64) error {
	_, err := DB.Exec("DELETE FROM shifts WHERE id=?", id)
	return err
}

func AddService(s Service) (int64, error) {
	result, err := DB.Exec(
		"INSERT INTO services (date, description, amount, is_paid) VALUES (?, ?, ?, ?)",
		s.Date, s.Description, s.Amount, boolToInt(s.IsPaid))
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func UpdateService(s Service) error {
	_, err := DB.Exec(
		"UPDATE services SET description=?, amount=?, is_paid=? WHERE id=?",
		s.Description, s.Amount, boolToInt(s.IsPaid), s.ID)
	return err
}

func DeleteService(id int64) error {
	_, err := DB.Exec("DELETE FROM services WHERE id=?", id)
	return err
}

func GetServicesForDate(date string) ([]Service, error) {
	rows, err := DB.Query(
		"SELECT id, date, description, amount, is_paid FROM services WHERE date=? ORDER BY id",
		date,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var services []Service
	for rows.Next() {
		var s Service
		var paid int
		if err := rows.Scan(&s.ID, &s.Date, &s.Description, &s.Amount, &paid); err != nil {
			return nil, err
		}
		s.IsPaid = paid != 0
		services = append(services, s)
	}
	return services, nil
}

func GetServicesForMonth(year, month int) ([]Service, error) {
	start := fmt.Sprintf("%04d-%02d-01", year, month)
	end := fmt.Sprintf("%04d-%02d-31", year, month)

	rows, err := DB.Query(
		"SELECT id, date, description, amount, is_paid FROM services WHERE date >= ? AND date <= ? ORDER BY date",
		start, end,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var services []Service
	for rows.Next() {
		var s Service
		var paid int
		if err := rows.Scan(&s.ID, &s.Date, &s.Description, &s.Amount, &paid); err != nil {
			return nil, err
		}
		s.IsPaid = paid != 0
		services = append(services, s)
	}
	return services, nil
}

func GetServiceByID(id int64) (*Service, error) {
	var s Service
	var paid int
	err := DB.QueryRow(
		"SELECT id, date, description, amount, is_paid FROM services WHERE id=?",
		id,
	).Scan(&s.ID, &s.Date, &s.Description, &s.Amount, &paid)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	s.IsPaid = paid != 0
	return &s, nil
}

func AddPaycheck(p Paycheck) (int64, error) {
	result, err := DB.Exec(
		"INSERT INTO paychecks (date, amount, description) VALUES (?, ?, ?)",
		p.Date, p.Amount, p.Description)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func DeletePaycheck(id int64) error {
	_, err := DB.Exec("DELETE FROM paychecks WHERE id=?", id)
	return err
}

func GetPaychecksForMonth(year, month int) ([]Paycheck, error) {
	start := fmt.Sprintf("%04d-%02d-01", year, month)
	end := fmt.Sprintf("%04d-%02d-31", year, month)

	rows, err := DB.Query(
		"SELECT id, date, amount, description FROM paychecks WHERE date >= ? AND date <= ? ORDER BY date",
		start, end,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var paychecks []Paycheck
	for rows.Next() {
		var p Paycheck
		if err := rows.Scan(&p.ID, &p.Date, &p.Amount, &p.Description); err != nil {
			return nil, err
		}
		paychecks = append(paychecks, p)
	}
	return paychecks, nil
}

func GetAllPaychecks() ([]Paycheck, error) {
	rows, err := DB.Query("SELECT id, date, amount, description FROM paychecks ORDER BY date")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var paychecks []Paycheck
	for rows.Next() {
		var p Paycheck
		if err := rows.Scan(&p.ID, &p.Date, &p.Amount, &p.Description); err != nil {
			return nil, err
		}
		paychecks = append(paychecks, p)
	}
	return paychecks, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
