package models

import (
	"fmt"
	"strings"
	"time"
	"database/sql/driver"
)

type Birthday time.Time

func (b *Birthday) UnmarshalJSON(data []byte) error {
	str := strings.Trim(string(data), `"`)
	t, err := time.Parse("2006-01-02", str)
	if err != nil {
		return fmt.Errorf("invalid date format, must be YYYY-MM-DD")
	}
	*b = Birthday(t)
	return nil
}

func (b Birthday) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, time.Time(b).Format("2006-01-02"))), nil
}

func (b Birthday) Time() time.Time {
	return time.Time(b)
}


// Scanner для чтения из базы
func (b *Birthday) Scan(src any) error {
    if src == nil {
        *b = Birthday(time.Time{})
        return nil
    }
    t, ok := src.(time.Time)
    if !ok {
        return fmt.Errorf("cannot scan %T into Birthday", src)
    }
    *b = Birthday(t)
    return nil
}

// Valuer для записи в базу
func (b Birthday) Value() (driver.Value, error) {
    return time.Time(b), nil
}