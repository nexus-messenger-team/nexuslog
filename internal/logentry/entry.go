package logentry

import "time"

type Entry struct {
	Source     string
	ReceivedAt time.Time
	Time       *time.Time // время события из лога
	Level      string
	Message    string
	RequestID  string
	Fields     map[string]any // храним остальные JSON поля
	Raw        string
}
