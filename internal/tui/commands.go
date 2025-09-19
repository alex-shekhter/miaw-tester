package tui

import (
	"context"

	"github.com/alex-shekhter/miaw-tester/pkg/salesforce"
	tea "github.com/charmbracelet/bubbletea"
)

// Define the message type here so it's accessible within the package.
type SessionStartedMsg struct{}

// startSessionCmd is a command that initiates the connection to Salesforce.
func startSessionCmd(client *salesforce.Client) tea.Cmd {
	return func() tea.Msg {
		err := client.StartSession(context.Background())
		if err != nil {
			return salesforce.NewErrorEvent("start session error: %w", err)
		}
		return SessionStartedMsg{}
	}
}

// sendMessageCmd is a command that sends a user's message.
func sendMessageCmd(client *salesforce.Client, text string) tea.Cmd {
	return func() tea.Msg {
		err := client.SendMessage(context.Background(), text)
		if err != nil {
			return salesforce.NewErrorEvent("send message error: %w", err)
		}
		return nil
	}
}

// waitForEventCmd waits for the next event from the SSE stream.
func waitForEventCmd(eventCh <-chan salesforce.Event) tea.Cmd {
	return func() tea.Msg {
		event, ok := <-eventCh
		if !ok {
			// Channel was closed, maybe the session ended.
			return salesforce.NewErrorEvent("event channel closed")
		}
		return event
	}
}
