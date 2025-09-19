package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/alex-shekhter/miaw-tester/internal/config"
	"github.com/alex-shekhter/miaw-tester/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/manifoldco/promptui"
)

func main() {
	configFile := flag.String("config", "default-chat-cfg.json", "Path to the chat configuration JSON file.")
	debugMode := flag.Bool("debug", false, "Enable debug logging to miaw-tester-debug.log")
	flag.Parse()

	if *debugMode {
		logFile, err := os.OpenFile("miaw-tester-debug.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
		if err != nil {
			fmt.Printf("could not open debug log file: %v\n", err)
			os.Exit(1)
		}
		defer logFile.Close()
		log.SetOutput(logFile)
	} else {
		log.SetOutput(io.Discard)
	}

	cfg, err := config.LoadFromFile(*configFile)
	if err != nil {
		if os.IsNotExist(err) && *configFile == "default-chat-cfg.json" {
			cfg, err = promptForConfig()
			if err != nil {
				fmt.Printf("Could not get configuration from user: %v\n", err)
				os.Exit(1)
			}
		} else {
			fmt.Printf("Failed to load configuration file %s: %v\n", *configFile, err)
			os.Exit(1)
		}
	}

	initialModel := tui.NewModel(cfg, *debugMode)
	p := tea.NewProgram(initialModel, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		log.Printf("Error running program: %v", err)
		fmt.Printf("An error occurred: %v\n", err)
		os.Exit(1)
	}
}

func promptForConfig() (*config.Config, error) {
	cfg := &config.Config{}
	var err error

	promptOrg := promptui.Prompt{Label: "Salesforce OrganizationId"}
	cfg.OrganizationId, err = promptOrg.Run()
	if err != nil {
		return nil, err
	}

	promptDev := promptui.Prompt{Label: "MIAW DeveloperName"}
	cfg.DeveloperName, err = promptDev.Run()
	if err != nil {
		return nil, err
	}

	promptURL := promptui.Prompt{Label: "Salesforce URL"}
	cfg.URL, err = promptURL.Run()
	if err != nil {
		return nil, err
	}

	promptCaps := promptui.Prompt{Label: "CapabilitiesVersion", Default: "1"}
	cfg.CapabilitiesVersion, err = promptCaps.Run()
	if err != nil {
		return nil, err
	}

	promptPlatform := promptui.Prompt{Label: "Platform", Default: "Web"}
	cfg.Platform, err = promptPlatform.Run()
	if err != nil {
		return nil, err
	}

	return cfg, nil
}
