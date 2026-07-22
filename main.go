package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/lflor120/glox/internal/lox"
)

var (
	hadError = false
)

func main() {
	var filePath string
	flag.StringVar(&filePath, "filePath", "", "File path to glox code")
	flag.Parse()

	if filePath != "" {
		runFile(os.Stdout, os.Stderr, filePath)
		return
	}
	runPrompt(os.Stdin, os.Stdout, os.Stderr)
}

func runFile(w, stderr io.Writer, f string) {
	contents, err := os.ReadFile(f)
	if err != nil {
		log.Fatalf("failed to read file %s: %s", f, err)
	}
	run(w, stderr, string(contents))
}

func runPrompt(r io.Reader, w, stderr io.Writer) {
	scanner := bufio.NewScanner(r)
	for {
		_, _ = fmt.Fprintf(w, "> ")
		if !scanner.Scan() {
			break
		}
		input := scanner.Text()
		if input == "" {
			break
		}
		run(w, stderr, input)
	}
}

func run(w, stderr io.Writer, source string) {
	loxScanner := lox.NewScanner(source, os.Stderr)
	tokens := loxScanner.ScanTokens()
	for _, t := range tokens {
		fmt.Fprintln(w, t.String())
	}
}

func loxError(w io.Writer, line int, msg string) {
	report(w, line, "", msg)
}

func report(w io.Writer, line int, where, msg string) {
	fmt.Fprintf(w, "[line: %d] Error %s: %s", line, where, msg)
	hadError = true
}
