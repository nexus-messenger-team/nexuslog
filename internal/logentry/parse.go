package logentry

import (
	"encoding/json"
	"io"
	"strings"
	"time"
)

func ParseLine(line string, source string, receivedAt time.Time) Entry {
	ent := Entry{
		Source:     source,
		ReceivedAt: receivedAt,
		Message:    line,
		Raw:        line,
	}

	dec := json.NewDecoder(strings.NewReader(line))
	dec.UseNumber()

	var fields map[string]any
	if err := dec.Decode(&fields); err != nil || fields == nil {
		return ent
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return ent
	}

	ent.Message = ""

	for k, v := range fields {
		text, ok := v.(string)
		if !ok {
			continue
		}

		switch k {
		case "level":
			ent.Level = v.(string)
		case "msg":
			ent.Message = v.(string)
		case "request_id":
			ent.RequestID = text
		case "time":
			t, err := time.Parse(time.RFC3339Nano, text)
			if err != nil {
				continue
			}
			ent.Time = &t
		default:
			continue
		}

		delete(fields, k)
	}

	ent.Fields = fields
	return ent
}
