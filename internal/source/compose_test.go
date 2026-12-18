package source

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/nexus-messenger-team/nexuslog/internal/logentry"
)

func fakeDocker(t *testing.T, script string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fixture requires a POSIX shell")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "docker"), []byte("#!/bin/sh\nset -eu\n"+script), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestReadCompose(t *testing.T) {
	fakeDocker(t, `
printf '%s\n' "$@" > "$ARGS_FILE"
printf '%s' 'api-1  | {"level":"INFO",'
printf '%s\n' '"msg":"started | listening"}'
printf '%s\n' 'db-1   |     STATEMENT: SELECT 1 | 2' >&2
printf '%s\n' 'warning: configuration changed' >&2
printf '%s\n' 'ordinary text | keep this'
printf '%s' 'api-1 | final line'
`)
	argsFile := filepath.Join(t.TempDir(), "arguments")
	t.Setenv("ARGS_FILE", argsFile)
	config := ComposeConfig{
		File:     "path with spaces/compose.yaml",
		Project:  "stage",
		Services: []string{"api", "db"},
	}
	var diagnostics bytes.Buffer
	entries := make(map[string][]logentry.Entry)
	err := ReadCompose(t.Context(), config, &diagnostics, func(entry logentry.Entry) error {
		entries[entry.Source] = append(entries[entry.Source], entry)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	args, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatal(err)
	}
	wantArgs := []string{"compose", "--ansi", "never", "-f", config.File, "-p", "stage",
		"logs", "--follow", "--no-color", "--tail=100", "--", "api", "db"}
	if string(args) != strings.Join(wantArgs, "\n")+"\n" {
		t.Errorf("unexpected docker arguments: %q", args)
	}
	if diagnostics.String() != "warning: configuration changed\n" {
		t.Errorf("diagnostics = %q", diagnostics.String())
	}
	if len(entries) != 3 || len(entries["api-1"]) != 2 || len(entries["db-1"]) != 1 || len(entries["compose"]) != 1 {
		t.Fatalf("unexpected entries: %+v", entries)
	}
	api := entries["api-1"][0]
	if api.Level != "INFO" || api.Message != "started | listening" || api.ReceivedAt.IsZero() ||
		api.Raw != `{"level":"INFO","msg":"started | listening"}` {
		t.Errorf("api entry = %+v", api)
	}
	if entries["db-1"][0].Message != "    STATEMENT: SELECT 1 | 2" ||
		entries["compose"][0].Raw != "ordinary text | keep this" ||
		entries["api-1"][1].Raw != "final line" {
		t.Errorf("unexpected log text: %+v", entries)
	}
}

func TestReadComposeFailure(t *testing.T) {
	fakeDocker(t, `
echo 'daemon unavailable' >&2
exit 17
`)
	var diagnostics bytes.Buffer
	config := ComposeConfig{File: "test.yaml"}
	emit := func(entry logentry.Entry) error {
		return errors.New("diagnostics reached emit")
	}
	err := ReadCompose(t.Context(), config, &diagnostics, emit)
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 17 || diagnostics.String() != "daemon unavailable\n" {
		t.Fatalf("error %v, diagnostics %q", err, diagnostics.String())
	}

	t.Setenv("PATH", t.TempDir())
	err = ReadCompose(t.Context(), config, io.Discard, emit)
	if !errors.Is(err, exec.ErrNotFound) {
		t.Fatalf("missing docker: %v", err)
	}
}

func TestReadComposeStopsProcess(t *testing.T) {
	consumerErr := errors.New("consumer stopped")
	for _, tc := range []struct {
		name string
		want error
	}{
		{"cancel", context.Canceled},
		{"consumer error", consumerErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fakeDocker(t, `
sleep 10 &
echo 'api-1 | ready'
wait
`)
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			start := time.Now()
			err := ReadCompose(ctx, ComposeConfig{File: "test.yaml"}, io.Discard, func(logentry.Entry) error {
				if tc.want == context.Canceled {
					cancel()
					return nil
				}
				return consumerErr
			})
			if !errors.Is(err, tc.want) || time.Since(start) >= 5*time.Second {
				t.Fatalf("process returned %v after %v, want prompt %v", err, time.Since(start), tc.want)
			}
		})
	}
}
