package models

import (
	"encoding/json"
	"time"
)

type Post struct {
	ID        uint       `json:"id"`
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	CreatedAt *MicroTime `json:"created_at"`
	UpdatedAt *MicroTime `json:"updated_at"`
	DeletedAt *MicroTime `json:"deleted_at"`

	Embedding []float32 `json:"embedding"`
}

type MicroTime time.Time

func (t *MicroTime) UnmarshalJSON(b []byte) error {
	var v *int64
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	if v == nil {
		return nil
	}
	ts := time.Unix(0, *v*1000) // число → микросекунды
	*t = MicroTime(ts)
	return nil
}

func (t MicroTime) MarshalJSON() ([]byte, error) {
	if time.Time(t).IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(time.Time(t).Format(time.RFC3339Nano))
}

func (t MicroTime) Time() time.Time {
	return time.Time(t)
}
