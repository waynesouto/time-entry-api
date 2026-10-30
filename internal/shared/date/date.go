package date

import (
	"database/sql/driver"
	"fmt"
	"time"
)

const layout = "2006-01-02"

type Date time.Time

func Parse(s string) (Date, error) {
	t, err := time.Parse(layout, s)
	return Date(t), err
}

func (d Date) Time() time.Time { return time.Time(d) }
func (d Date) String() string  { return time.Time(d).Format(layout) }

func (d Date) MarshalJSON() ([]byte, error) {
	return []byte(`"` + d.String() + `"`), nil
}

func (d *Date) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	if len(b) < 2 {
		return fmt.Errorf("invalid date")
	}
	p, err := Parse(string(b[1 : len(b)-1]))
	if err != nil {
		return fmt.Errorf("date must be YYYY-MM-DD")
	}
	*d = p
	return nil
}

func (d *Date) UnmarshalParam(s string) error {
	if s == "" {
		return nil
	}
	p, err := Parse(s)
	if err != nil {
		return fmt.Errorf("date must be YYYY-MM-DD")
	}
	*d = p
	return nil
}

func (d Date) Value() (driver.Value, error) {
	return time.Time(d).Format(layout), nil
}

func (d *Date) Scan(value any) error {
	switch v := value.(type) {
	case time.Time:
		*d = Date(time.Date(v.Year(), v.Month(), v.Day(), 0, 0, 0, 0, time.UTC))
		return nil
	case string:
		p, err := Parse(v)
		*d = p
		return err
	case nil:
		return nil
	}
	return fmt.Errorf("cannot scan %T into Date", value)
}

func Today(loc *time.Location) Date {
	n := time.Now().In(loc)
	return Date(time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC))
}

func (Date) GormDataType() string { return "date" }
