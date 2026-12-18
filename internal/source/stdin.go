package source

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/nexus-messenger-team/nexuslog/internal/logentry"
)

const maxLineBytes = 1 << 20

func ReadStdin(ctx context.Context, reader io.Reader, emit func(logentry.Entry) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if closer, ok := reader.(io.Closer); ok {
		closed := make(chan struct{})
		stop := context.AfterFunc(ctx, func() {
			_ = closer.Close()
			close(closed)
		})
		defer func() {
			if !stop() {
				<-closed
			}
		}()
	}

	return scanLines(ctx, reader, "stdin", func(line string) error {
		return emit(logentry.ParseLine(line, "stdin", time.Now()))
	})
}

func scanLines(ctx context.Context, reader io.Reader, stream string, handle func(string) error) error {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 64*1024), maxLineBytes+2)
	for ctx.Err() == nil && scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return err
		}
		if len(scanner.Bytes()) > maxLineBytes {
			return fmt.Errorf("%s: строка длиннее %d байт", stream, maxLineBytes)
		}
		if err := handle(scanner.Text()); err != nil {
			return fmt.Errorf("%s: %w", stream, err)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if errors.Is(scanner.Err(), bufio.ErrTooLong) {
		return fmt.Errorf("%s: строка длиннее %d байт", stream, maxLineBytes)
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read %s: %w", stream, err)
	}
	return nil
}
