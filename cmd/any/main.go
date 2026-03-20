package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/anycast-net/any/internal/agent"
	"github.com/anycast-net/any/internal/config"
	"github.com/anycast-net/any/internal/discover"
	"github.com/anycast-net/any/internal/state"
)

var version = "dev"

func main() {
	log.SetFlags(log.Ltime)

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "up":
		cmdUp(os.Args[2:])
	case "status":
		cmdStatus()
	case "down":
		cmdDown()
	case "version":
		fmt.Printf("any %s\n", version)
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`Usage: any <command> [options]

Commands:
  up       Connect a local service to the Anycast mesh
  status   Show current agent status
  down     Disconnect and stop
  version  Print version

Examples:
  any up --token agt_xxx --expose localhost:5432 --name "my-postgres"
  any up --token agt_xxx --expose localhost:8080

Environment variables:
  ANY_TOKEN           Agent registration token
  ANY_EXPOSE          Local address to expose (e.g., localhost:5432)
  ANY_NAME            Agent name
  ANY_RENDEZVOUS_URL  Override rendezvous server URL (skips discovery)
  ANY_DISCOVER_URL    Override discovery endpoint URL

Config file: ~/.any/config.yaml`)
}

func cmdUp(args []string) {
	fs := flag.NewFlagSet("up", flag.ExitOnError)
	flagToken := fs.String("token", "", "Agent registration token")
	flagExpose := fs.String("expose", "", "Local address to expose (e.g., localhost:5432)")
	flagName := fs.String("name", "", "Agent name")
	flagRendezvous := fs.String("rendezvous", "", "Override rendezvous URL (skip discovery)")
	flagDiscover := fs.String("discover-url", "", "Override discovery endpoint URL")
	fs.Parse(args)

	// Load config: file → env → flags
	cfg := config.Load()
	cfg.ApplyFlags(*flagToken, *flagExpose, *flagName, *flagRendezvous, *flagDiscover)

	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Resolve rendezvous URL
	rendezvousURL := cfg.RendezvousURL
	if rendezvousURL == "" {
		log.Printf("[any] discovering rendezvous server from %s", cfg.DiscoverURL)
		var err error
		rendezvousURL, err = discover.FetchRendezvousURL(cfg.DiscoverURL)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Discovery failed: %v\n", err)
			os.Exit(1)
		}
		log.Printf("[any] rendezvous: %s", rendezvousURL)
	}

	// Load persistent state
	st := state.Load()
	log.Printf("[any] machine ID: %s", st.MachineID[:16])
	if st.AgentID != "" {
		log.Printf("[any] previous agent ID: %s", st.AgentID)
	}

	// Create agent
	a := agent.New(agent.Options{
		RendezvousURL: rendezvousURL,
		Token:         cfg.Token,
		Name:          cfg.Name,
		Expose:        cfg.Expose,
		State:         st,
		Version:       version,
	})

	// Handle shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		log.Println("[any] shutting down...")
		a.Stop()
	}()

	fmt.Printf("Anycast Connect %s\n", version)
	fmt.Printf("  Exposing:  %s\n", cfg.Expose)
	if cfg.Name != "" {
		fmt.Printf("  Name:      %s\n", cfg.Name)
	}
	fmt.Printf("  Rendezvous: %s\n", rendezvousURL)
	fmt.Println()

	if err := a.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func cmdStatus() {
	st := state.Load()
	info := map[string]string{
		"machineId": st.MachineID,
		"agentId":   st.AgentID,
		"config":    config.ConfigPath(),
	}
	data, _ := json.MarshalIndent(info, "", "  ")
	fmt.Println(string(data))
}

func cmdDown() {
	// In V1, "down" just tells the user to Ctrl+C the running process.
	// Future: use a PID file or Unix socket for IPC.
	fmt.Println("Stop the running 'any up' process with Ctrl+C.")
	fmt.Println("Future versions will support background mode with 'any down'.")
}
