// Package cli implements the attest command line.
package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Balanov/attest/internal/pact"
)

var usageLines = []string{
	"attest - offline verifier for PACT agent payment trails.",
	"",
	"Usage:",
	"  attest verify  trail.json [--policy policy.json] [--json]",
	"  attest vectors [--dir vectors]",
	"",
	"Exit codes: 0 verified, 1 rejected, 2 usage error.",
}

func usage() string {
	return strings.Join(usageLines, "\n") + "\n"
}

// Run executes the command line and returns the process exit code.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stdout, usage())
		return 2
	}
	switch args[0] {
	case "verify":
		return runVerify(args[1:], stdout, stderr)
	case "vectors":
		return runVectors(args[1:], stdout, stderr)
	case "help", "--help", "-h":
		fmt.Fprint(stdout, usage())
		return 0
	default:
		fmt.Fprintf(stderr, "attest: unknown command %q\n\n%s", args[0], usage())
		return 2
	}
}

func flagValue(args []string, name string) string {
	for i, arg := range args {
		if arg == "--"+name && i+1 < len(args) {
			return args[i+1]
		}
		if strings.HasPrefix(arg, "--"+name+"=") {
			return strings.TrimPrefix(arg, "--"+name+"=")
		}
	}
	return ""
}

func hasFlag(args []string, name string) bool {
	for _, arg := range args {
		if arg == "--"+name {
			return true
		}
	}
	return false
}

func runVerify(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || strings.HasPrefix(args[0], "--") {
		fmt.Fprint(stderr, "attest: verify needs a trail file\n")
		return 2
	}
	raw, err := os.ReadFile(args[0])
	if err != nil {
		fmt.Fprintf(stderr, "attest: %v\n", err)
		return 2
	}
	trail, err := pact.ParseTrail(raw)
	if err != nil {
		fmt.Fprintf(stderr, "attest: %v\n", err)
		return 2
	}
	policy := pact.Policy{}
	if policyPath := flagValue(args, "policy"); policyPath != "" {
		policyRaw, err := os.ReadFile(policyPath)
		if err != nil {
			fmt.Fprintf(stderr, "attest: %v\n", err)
			return 2
		}
		if err := json.Unmarshal(policyRaw, &policy); err != nil {
			fmt.Fprintf(stderr, "attest: policy: %v\n", err)
			return 2
		}
	}
	verdict := pact.Verify(trail, policy, time.Now())
	if hasFlag(args, "json") {
		encoded, _ := json.MarshalIndent(verdict, "", "  ")
		fmt.Fprintln(stdout, string(encoded))
	} else {
		state := "REJECTED"
		if verdict.OK {
			state = "VERIFIED"
		}
		fmt.Fprintf(stdout, "%s (%d steps)\n", state, verdict.Steps)
		for _, problem := range verdict.Problems {
			if problem.Detail != "" {
				fmt.Fprintf(stdout, "  - %s: %s\n", problem.Code, problem.Detail)
			} else {
				fmt.Fprintf(stdout, "  - %s\n", problem.Code)
			}
		}
	}
	if verdict.OK {
		return 0
	}
	return 1
}

func runVectors(args []string, stdout, stderr io.Writer) int {
	dir := flagValue(args, "dir")
	if dir == "" {
		dir = "vectors"
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Fprintf(stderr, "attest: %v\n", err)
		return 2
	}
	failed := 0
	total := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			fmt.Fprintf(stderr, "attest: %v\n", err)
			failed++
			continue
		}
		var vector struct {
			Name   string      `json:"name"`
			Expect string      `json:"expect"`
			Policy pact.Policy `json:"policy"`
			Trail  *pact.Trail `json:"trail"`
		}
		if err := json.Unmarshal(raw, &vector); err != nil {
			fmt.Fprintf(stderr, "attest: %s: %v\n", entry.Name(), err)
			failed++
			continue
		}
		total++
		verdict := pact.Verify(vector.Trail, vector.Policy, time.Now())
		wantValid := vector.Expect == "valid"
		if verdict.OK != wantValid {
			failed++
			fmt.Fprintf(stdout, "FAIL %s expected %s got %s\n", vector.Name, vector.Expect, state(verdict.OK))
			continue
		}
		fmt.Fprintf(stdout, "ok   %s\n", vector.Name)
	}
	fmt.Fprintf(stdout, "%d vectors, %d failed\n", total, failed)
	if failed != 0 {
		return 1
	}
	return 0
}

func state(ok bool) string {
	if ok {
		return "valid"
	}
	return "invalid"
}
