package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

func target(s string) (project, env string) {
	project, env, _ = strings.Cut(s, "/")
	return
}

func needEnv(s string) (string, string, error) {
	p, e := target(s)
	if p == "" {
		return "", "", errors.New("informe PROJETO/AMBIENTE")
	}
	if e == "" {
		e = "default"
	}
	return p, e, nil
}

// valueArg returns args[0] if present, "-" reads stdin, otherwise prompts hidden.
func valueArg(args []string, prompt string) (string, error) {
	if len(args) > 0 {
		if args[0] == "-" {
			b, err := io.ReadAll(os.Stdin)
			return strings.TrimRight(string(b), "\r\n"), err
		}
		return strings.Join(args, " "), nil
	}
	return readPassword(prompt)
}

func writeJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// ---------- commands ----------

func confirm(q string) bool {
	fmt.Fprintf(os.Stderr, "%s [s/N] ", q)
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	line = strings.ToLower(strings.TrimSpace(line))
	return line == "s" || line == "y" || line == "sim" || line == "yes"
}
