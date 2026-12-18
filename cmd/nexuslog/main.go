package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"unicode"

	"github.com/nexus-messenger-team/nexuslog/internal/logentry"
	"github.com/nexus-messenger-team/nexuslog/internal/source"
)

var version = "dev"

const usage = `Использование:
  nexuslog --stdin
  nexuslog --compose FILE [--project NAME] [SERVICE...]

  --stdin          читать строки из стандартного ввода
  --compose FILE   следить за логами Docker Compose (по 100 последних строк на контейнер)
  --project NAME   указать имя проекта Compose
  --help, -h       показать справку
  --version        показать версию`

func run(args []string) int {
	flags := flag.NewFlagSet("nexuslog", flag.ContinueOnError)
	flags.Usage = func() { fmt.Fprintln(os.Stderr, usage) }
	stdin := flags.Bool("stdin", false, "")
	compose := flags.String("compose", "", "")
	project := flags.String("project", "", "")
	showVersion := flags.Bool("version", false, "")
	var help bool
	flags.BoolVar(&help, "help", false, "")
	flags.BoolVar(&help, "h", false, "")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if help || *showVersion {
		if flags.NFlag() != 1 || flags.NArg() != 0 {
			flags.Usage()
			return 2
		}
		if help {
			fmt.Println(usage)
		} else {
			fmt.Println(version)
		}
		return 0
	}

	if *stdin && (*compose != "" || *project != "" || flags.NArg() != 0) {
		flags.Usage()
		return 2
	}
	if !*stdin && *compose == "" {
		flags.Usage()
		return 2
	}
	for _, service := range flags.Args() {
		if service == "" || strings.HasPrefix(service, "-") {
			fmt.Fprintf(os.Stderr, "nexuslog: неверное имя сервиса %q, укажи флаги перед сервисами\n", service)
			return 2
		}
	}

	emit := func(entry logentry.Entry) error {
		return printEntry(os.Stdout, entry)
	}
	var err error
	if *stdin {
		err = source.ReadStdin(context.Background(), os.Stdin, emit)
	} else {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		config := source.ComposeConfig{File: *compose, Project: *project, Services: flags.Args()}
		err = source.ReadCompose(ctx, config, os.Stderr, emit)
	}
	if err == nil || errors.Is(err, context.Canceled) {
		return 0
	}
	fmt.Fprintln(os.Stderr, "nexuslog:", err)
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() > 0 {
		return exitErr.ExitCode()
	}
	return 1
}

func printEntry(out io.Writer, entry logentry.Entry) error {
	message := entry.Message
	if message == "" {
		message = entry.Raw
	}
	if entry.Level != "" {
		message = entry.Level + " " + message
	}
	message = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\t' {
			return '�'
		}
		return r
	}, message)
	_, err := fmt.Fprintf(out, "[%s] %s\n", entry.Source, message)
	return err
}

func main() {
	os.Exit(run(os.Args[1:]))
}
