package source

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/nexus-messenger-team/nexuslog/internal/logentry"
)

type ComposeConfig struct {
	File     string
	Project  string
	Services []string
}

var containerName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*$`)
var replicaSuffix = regexp.MustCompile(`[-_]\d+$`)

func splitComposeLine(line string, services []string) (string, string, bool) {
	prefix, message, found := strings.Cut(line, " | ")
	name := strings.TrimRight(prefix, " ")
	if !found || !containerName.MatchString(name) {
		return "", line, false
	}

	if name == prefix && !replicaSuffix.MatchString(name) && !slices.Contains(services, name) {
		return "", line, false
	}
	return name, message, true
}

func ReadCompose(ctx context.Context, config ComposeConfig, diagnostics io.Writer, emit func(logentry.Entry) error) error {
	if config.File == "" || config.File == "-" {
		return fmt.Errorf("укажи путь к compose-файлу")
	}
	args := []string{"compose", "--ansi", "never", "-f", config.File}
	if config.Project != "" {
		args = append(args, "-p", config.Project)
	}
	args = append(args, "logs", "--follow", "--no-color", "--tail=100", "--")
	args = append(args, config.Services...)

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	cmd := exec.CommandContext(ctx, "docker", args...)
	configureProcess(cmd)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("docker stdout: %w", err)
	}
	defer stdout.Close()
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("docker stderr: %w", err)
	}
	defer stderr.Close()
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("docker compose logs: %w", err)
	}

	stopClosing := context.AfterFunc(ctx, func() {
		_ = stdout.Close()
		_ = stderr.Close()
	})
	defer stopClosing()

	var mu sync.Mutex
	read := func(reader io.Reader, isStderr bool) {
		err := scanLines(ctx, reader, "docker compose logs", func(line string) error {
			name, message, ok := splitComposeLine(line, config.Services)
			if !ok {
				if isStderr {
					_, err := fmt.Fprintln(diagnostics, line)
					return err
				}
				name = "compose"
			}

			mu.Lock()
			defer mu.Unlock()
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := emit(logentry.ParseLine(message, name, time.Now())); err != nil {
				cancel(fmt.Errorf("emit: %w", err))
				return err
			}
			return nil
		})
		if err != nil {
			cancel(err)
		}
	}

	var readers sync.WaitGroup
	readers.Go(func() { read(stdout, false) })
	readers.Go(func() { read(stderr, true) })
	readers.Wait()
	waitErr := cmd.Wait()
	if err := context.Cause(ctx); err != nil {
		return err
	}
	if waitErr != nil {
		return fmt.Errorf("docker compose logs: %w", waitErr)
	}
	return nil
}
