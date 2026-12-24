// Command adk-go-decision-gate is a small terminal demo: an agent proposes
// merging a branch and a decision gate answers allow, confirm or deny.
//
// main.go is the only point of the module that reads an environment
// variable: GEMINI_API_KEY. The key is passed explicitly to both clients
// (internal/agent and internal/decider); neither of them reads the
// environment, and the key is never printed or embedded in an error.
package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"google.golang.org/adk/v2/artifact"
	"google.golang.org/adk/v2/memory"
	"google.golang.org/adk/v2/runner"
	"google.golang.org/adk/v2/session"

	"github.com/bazarum/adk-go-decision-gate/internal/agent"
	"github.com/bazarum/adk-go-decision-gate/internal/decider"
	"github.com/bazarum/adk-go-decision-gate/internal/forge"
	"github.com/bazarum/adk-go-decision-gate/internal/terminal"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	// The only read of GEMINI_API_KEY in the module. The value is used, but
	// never printed: the missing-key message is fixed and contains no value.
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "GEMINI_API_KEY is not set")
		return terminal.ExitNoKey
	}

	ctx := context.Background()

	// Decider client: Gemini API backend pinned, 5 s deadline, no retries.
	clf, err := decider.NewClassifier(ctx, apiKey)
	if err != nil {
		fmt.Fprintln(os.Stderr, "could not build the decision classifier")
		return terminal.ExitFailed
	}
	dec := decider.NewDecider(clf)

	// Agent client: Gemini API backend pinned, key passed explicitly.
	clientConfig, err := agent.NewClientConfig(apiKey)
	if err != nil {
		fmt.Fprintln(os.Stderr, "could not build the agent client")
		return terminal.ExitFailed
	}

	ledger := forge.NewLedger()
	a, err := agent.New(ctx, clientConfig, dec, ledger)
	if err != nil {
		fmt.Fprintln(os.Stderr, "could not build the integrator agent")
		return terminal.ExitFailed
	}

	// The session service is owned here so the terminal loop can read the
	// session back to find pending confirmation requests.
	sessions := session.InMemoryService()
	r, err := runner.New(runner.Config{
		AppName:           terminal.AppName,
		Agent:             a,
		SessionService:    sessions,
		ArtifactService:   artifact.InMemoryService(),
		MemoryService:     memory.InMemoryService(),
		AutoCreateSession: true,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "could not build the runner")
		return terminal.ExitFailed
	}

	// One request argument, as documented: a task to integrate. A single
	// bufio.Reader is shared over stdin for the whole program.
	in := bufio.NewReader(os.Stdin)
	var task string
	if len(args) > 0 {
		task = strings.Join(args, " ")
	} else {
		fmt.Print("Task to integrate: ")
		line, _ := in.ReadString('\n')
		task = strings.TrimSpace(line)
	}
	if task == "" {
		fmt.Fprintln(os.Stderr, "a task is required")
		return terminal.ExitFailed
	}

	return terminal.Loop(ctx, r, sessions, in, os.Stdout, task)
}
