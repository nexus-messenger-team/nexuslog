package source

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/nexus-messenger-team/nexuslog/internal/logentry"
)

func TestReadStdin(t *testing.T) {
	const input = "{\"level\":\"INFO\",\"msg\":\"запуск\"}\r\n\n  \t\n  SELECT 1 | 2"
	for _, tt := range []struct {
		name   string
		reader io.Reader
	}{
		{"one read", strings.NewReader(input)},
		{"partial reads", iotest.OneByteReader(strings.NewReader(input))},
		{"EOF with data", iotest.DataErrReader(strings.NewReader(input))},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var entries []logentry.Entry
			err := ReadStdin(t.Context(), tt.reader, func(entry logentry.Entry) error {
				entries = append(entries, entry)
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 4 {
				t.Fatalf("got %d entries, want 4", len(entries))
			}
			if entries[0].Level != "INFO" || entries[0].Message != "запуск" {
				t.Errorf("JSON entry = %+v", entries[0])
			}
			for i, line := range []string{`{"level":"INFO","msg":"запуск"}`, "", "  \t", "  SELECT 1 | 2"} {
				entry := entries[i]
				if entry.Raw != line || entry.Source != "stdin" || entry.ReceivedAt.IsZero() {
					t.Errorf("entry %d = %+v, want raw %q and stdin metadata", i, entry, line)
				}
			}
		})
	}
}

func TestReadStdinLimits(t *testing.T) {
	for _, tt := range []struct {
		name      string
		input     string
		wantCount int
		tooLong   bool
	}{
		{"empty stream", "", 0, false},
		{"limit with CRLF", strings.Repeat("x", maxLineBytes) + "\r\n", 1, false},
		{"limit at EOF", strings.Repeat("x", maxLineBytes), 1, false},
		{"one byte over", strings.Repeat("x", maxLineBytes+1), 0, true},
		{"oversized after valid line", "ok\n" + strings.Repeat("x", maxLineBytes+2) + "\nignored", 1, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			count := 0
			err := ReadStdin(t.Context(), strings.NewReader(tt.input), func(logentry.Entry) error {
				count++
				return nil
			})
			if count != tt.wantCount || (err != nil) != tt.tooLong {
				t.Fatalf("got %d entries, error %v", count, err)
			}
			if tt.tooLong && !strings.Contains(err.Error(), "1048576") {
				t.Errorf("missing byte limit in %v", err)
			}
		})
	}
}

func TestReadStdinErrors(t *testing.T) {
	failure := errors.New("failed")
	calls := 0
	emit := func(logentry.Entry) error {
		calls++
		return failure
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := ReadStdin(ctx, strings.NewReader("skip"), emit); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled before read: %v", err)
	}
	if err := ReadStdin(t.Context(), iotest.ErrReader(failure), emit); !errors.Is(err, failure) {
		t.Fatalf("read: %v", err)
	}
	if err := ReadStdin(t.Context(), strings.NewReader("first\nsecond\n"), emit); !errors.Is(err, failure) {
		t.Fatalf("emit: %v", err)
	}
	if calls != 1 {
		t.Fatalf("emit called %d times, want 1", calls)
	}
}

func TestReadStdinCancelWhileReading(t *testing.T) {
	reader, writer := io.Pipe()
	defer writer.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- ReadStdin(ctx, reader, func(logentry.Entry) error {
			return errors.New("incomplete line emitted")
		})
	}()

	if _, err := io.WriteString(writer, "partial"); err != nil {
		t.Fatal(err)
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v, want context.Canceled", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("cancellation did not unblock the reader")
	}
}
