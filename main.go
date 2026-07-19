package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func main() {
	var filePath string
	flag.StringVar(&filePath, "filePath", "", "File path to glox code")
	flag.Parse()

	if filePath != "" {
		runFile(os.Stdout, (filePath))
		return
	}
	runPrompt(os.Stdin, os.Stdout)
}

func runFile(w io.Writer, f string) {
	contents, err := os.ReadFile(f)
	if err != nil {
		log.Fatalf("failed to read file %s: %s", f, err)
	}
	run(w, string(contents))
}

func runPrompt(r io.Reader, w io.Writer) {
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
		run(w, input)
	}
}

func run(w io.Writer, source string) {
	for token := range strings.SplitSeq(source, " ") {
		_, _ = fmt.Fprintln(w, token)
	}
}
