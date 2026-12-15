package logentry_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/nexus-messenger-team/nexuslog/internal/logentry"
)

func TestParseLine(t *testing.T) {
	const source = "mock-source"
	receivedAt := time.Date(2026, 12, 13, 21, 35, 25, 0, time.UTC)
	eventTime := time.Date(2026, 12, 13, 21, 35, 24, 333513419, time.UTC)
	const postgres = `2026-12-13 21:35:24 UTC [42] DETAIL: Key (username)=(demo_user) already exists.`
	const sql = `    STATEMENT: INSERT INTO users (username) VALUES ('demo_user')`
	const malformed = `{"level":"INFO","msg":`
	const trailing = `{"msg":"ok"} {"msg":"second event"}`
	const whitespace = "  \t"

	tests := []struct {
		name string
		line string
		want logentry.Entry
	}{
		{
			name: "Nexus JSON",
			line: `{"time":"2026-12-13T21:35:24.333513419Z","level":"INFO","msg":"http request",` +
				`"request_id":"test-001","service":"nexus","env":"test","version":"dev",` +
				`"method":"POST","route":"/api/v1/register","path":"/api/v1/register",` +
				`"status":409,"duration_ms":81.19,"bytes":81,"error_code":"username_taken","error":"duplicate username"}`,
			want: logentry.Entry{
				Time:      &eventTime,
				Level:     "INFO",
				Message:   "http request",
				RequestID: "test-001",
				Fields: map[string]any{
					"service":     "nexus",
					"env":         "test",
					"version":     "dev",
					"method":      "POST",
					"route":       "/api/v1/register",
					"path":        "/api/v1/register",
					"status":      json.Number("409"),
					"duration_ms": json.Number("81.19"),
					"bytes":       json.Number("81"),
					"error_code":  "username_taken",
					"error":       "duplicate username",
				},
			},
		},
		{
			name: "Unicode and nested fields with exact numbers",
			line: `{"msg":"Профиль найден","user_id":9007199254740993,"context":{"owner_id":9007199254740995}}`,
			want: logentry.Entry{
				Message: "Профиль найден",
				Fields: map[string]any{
					"user_id": json.Number("9007199254740993"),
					"context": map[string]any{"owner_id": json.Number("9007199254740995")},
				},
			},
		},
		{
			name: "unusable time and level preserve their original values",
			line: `{"time":"yesterday","level":42,"msg":"still readable"}`,
			want: logentry.Entry{
				Message: "still readable",
				Fields: map[string]any{
					"time":  "yesterday",
					"level": json.Number("42"),
				},
			},
		},
		{
			name: "Postgres DETAIL",
			line: postgres,
			want: logentry.Entry{Message: postgres},
		},
		{
			name: "Postgres STATEMENT retains indentation",
			line: sql,
			want: logentry.Entry{Message: sql},
		},
		{
			name: "plain Redis text",
			line: "42:M 13 Dec 2026 21:35:24.333 * Ready to accept connections",
			want: logentry.Entry{Message: "42:M 13 Dec 2026 21:35:24.333 * Ready to accept connections"},
		},
		{
			name: "JSON object without a message",
			line: `{"level":"INFO"}`,
			want: logentry.Entry{Level: "INFO"},
		},
		{
			name: "JSON null is kept as text",
			line: "null",
			want: logentry.Entry{Message: "null"},
		},
		{
			name: "malformed JSON",
			line: malformed,
			want: logentry.Entry{Message: malformed},
		},
		{
			name: "multiple JSON values on one line",
			line: trailing,
			want: logentry.Entry{Message: trailing},
		},
		{
			name: "empty line keeps source metadata",
		},
		{
			name: "whitespace-only line",
			line: whitespace,
			want: logentry.Entry{Message: whitespace},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := logentry.ParseLine(tt.line, source, receivedAt)
			if got.Source != source || !got.ReceivedAt.Equal(receivedAt) {
				t.Errorf("source metadata = (%q, %v), want (%q, %v)",
					got.Source, got.ReceivedAt, source, receivedAt)
			}
			if got.Raw != tt.line {
				t.Errorf("Raw = %q, want %q", got.Raw, tt.line)
			}
			if !reflect.DeepEqual(got.Time, tt.want.Time) {
				t.Errorf("Time = %v, want %v", got.Time, tt.want.Time)
			}
			if got.Level != tt.want.Level {
				t.Errorf("Level = %q, want %q", got.Level, tt.want.Level)
			}
			if got.Message != tt.want.Message {
				t.Errorf("Message = %q, want %q", got.Message, tt.want.Message)
			}
			if got.RequestID != tt.want.RequestID {
				t.Errorf("RequestID = %q, want %q", got.RequestID, tt.want.RequestID)
			}
			if (len(got.Fields) > 0 || len(tt.want.Fields) > 0) && !reflect.DeepEqual(got.Fields, tt.want.Fields) {
				t.Errorf("Fields = %#v, want %#v", got.Fields, tt.want.Fields)
			}
		})
	}
}
