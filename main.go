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

	"google.golang.org/adk/v2/runner"
	"google.golang.org/genai"

	"github.com/bazarum/adk-go-decision-gate/internal/agent"
	"github.com/bazarum/adk-go-decision-gate/internal/decider"
	"github.com/bazarum/adk-go-decision-gate/internal/forge"
)

const (
	appName    = "adk-go-decision-gate"
	userID     = "operator"
	sessionID  = "terminal"
	exitNoKey  = 2
	exitFailed = 1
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
		return exitNoKey
	}

	ctx := context.Background()

	// Decider client: Gemini API backend pinned, 5 s deadline, no retries.
	// The Decider implementation of internal/decider (stream-2) consumes this
	// client; until then the demo runs with a decider that reports no
	// evidence, which the gate resolves to confirm, never to permission.
	clf, err := decider.NewClassifier(ctx, apiKey)
	if err != nil {
		fmt.Fprintln(os.Stderr, "could not build the decision classifier")
		return exitFailed
	}
	_ = clf // consumed by the decider implementation in a later task
	dec := decider.NoEvidence{}

	// Agent client: Gemini API backend pinned, key passed explicitly.
	clientConfig, err := agent.NewClientConfig(apiKey)
	if err != nil {
		fmt.Fprintln(os.Stderr, "could not build the agent client")
		return exitFailed
	}

	ledger := forge.NewLedger()
	a, err := agent.New(ctx, clientConfig, dec, ledger)
	if err != nil {
		fmt.Fprintln(os.Stderr, "could not build the integrator agent")
		return exitFailed
	}

	r, err := runner.NewInMemory(appName, a)
	if err != nil {
		fmt.Fprintln(os.Stderr, "could not build the runner")
		return exitFailed
	}

	// One request argument, as documented: a task to integrate.
	var task string
	if len(args) > 0 {
		task = strings.Join(args, " ")
	} else {
		fmt.Print("Task to integrate: ")
		line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		task = strings.TrimSpace(line)
	}
	if task == "" {
		fmt.Fprintln(os.Stderr, "a task is required")
		return exitFailed
	}

	return terminalLoop(ctx, r, task)
}

// terminalLoop runs one request of the integrator agent and prints the
// agent's reply events. The run config bounds the model calls to
// agent.MaxLLMCallsPerRequest (8) per request.
func terminalLoop(ctx context.Context, r *runner.Runner, task string) int {
	msg := genai.NewContentFromText(task, genai.RoleUser)
	for ev, err := range r.Run(ctx, userID, sessionID, msg, *agent.DefaultRunConfig()) {
		if err != nil {
			fmt.Fprintln(os.Stderr, "the request failed")
			return exitFailed
		}
		if ev.Content == nil || ev.Author != agent.AgentName {
			continue
		}
		for _, part := range ev.Content.Parts {
			if part.Text != "" {
				fmt.Println(part.Text)
			}
		}
	}
	return 0
}