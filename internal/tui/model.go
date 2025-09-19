package tui

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/alex-shekhter/miaw-tester/internal/config"
	"github.com/alex-shekhter/miaw-tester/pkg/salesforce"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type model struct {
	ctx      context.Context
	cancel   context.CancelFunc
	client   *salesforce.Client
	eventCh  chan salesforce.Event
	viewport viewport.Model
	textarea textarea.Model
	messages []string
	err      error
}

// NewModel creates the initial state of the application.
func NewModel(cfg *config.Config, debug bool) model {
	ta := textarea.New()
	ta.Placeholder = "Type your message here and press Enter..."
	ta.Focus()
	ta.Prompt = "┃ "
	ta.CharLimit = 1000 // Increased character limit
	ta.SetHeight(1)
	ta.FocusedStyle.CursorLine = lipgloss.NewStyle()
	ta.ShowLineNumbers = false

	vp := viewport.New(50, 10)
	vp.SetContent("Connecting to Salesforce MIAW...")

	ctx, cancel := context.WithCancel(context.Background())

	// A channel for the Salesforce client to send us events on.
	eventChannel := make(chan salesforce.Event)

	return model{
		ctx:      ctx,
		cancel:   cancel,
		textarea: ta,
		viewport: vp,
		client:   salesforce.NewClient(cfg, debug),
		eventCh:  eventChannel,
		messages: []string{},
	}
}

// Init is called once when the application starts.
func (m model) Init() tea.Cmd {
	log.Println("--- NEW SESSION ---")
	return startSessionCmd(m.client)
}

// renderMessages formats and word-wraps all messages for the current viewport width.
func (m *model) renderMessages() {
	// Set the width on the styles based on the viewport width.
	// We subtract the horizontal padding of the style itself.
	senderStyle.Width(m.viewport.Width - senderStyle.GetHorizontalFrameSize())
	botStyle.Width(m.viewport.Width - botStyle.GetHorizontalFrameSize())

	rendered := make([]string, len(m.messages))
	for i, msg := range m.messages {
		// Determine which style to use. This is a bit brittle but works for our case.
		if strings.HasPrefix(msg, "You:") {
			// Align to the right
			rendered[i] = lipgloss.NewStyle().Width(m.viewport.Width).Align(lipgloss.Right).Render(senderStyle.Render(msg))
		} else if strings.HasPrefix(msg, "Agent:") {
			// Align to the left
			rendered[i] = lipgloss.NewStyle().Width(m.viewport.Width).Align(lipgloss.Left).Render(botStyle.Render(msg))
		} else {
			// System messages are centered
			rendered[i] = lipgloss.NewStyle().Width(m.viewport.Width).Align(lipgloss.Center).Render(msg)
		}
	}
	m.viewport.SetContent(strings.Join(rendered, "\n"))
}

// Update is the core logic, handling all events.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		tiCmd tea.Cmd
		vpCmd tea.Cmd
	)

	m.textarea, tiCmd = m.textarea.Update(msg)
	m.viewport, vpCmd = m.viewport.Update(msg)

	// If in a fatal error state, only allow quitting.
	if m.err != nil {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			if msg.Type == tea.KeyEnter || msg.Type == tea.KeyCtrlC || msg.Type == tea.KeyEsc {
				return m, tea.Quit
			}
		}
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.viewport.Width = msg.Width
		m.viewport.Height = msg.Height - 5 // Leave space for textarea and footer
		m.textarea.SetWidth(msg.Width)
		m.renderMessages() // Re-render messages with new width
		return m, nil

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			m.cancel()
			return m, tea.Quit
		case tea.KeyEnter:
			userInput := strings.TrimSpace(m.textarea.Value())
			if userInput == "" {
				return m, nil
			}

			wasAtBottom := m.viewport.AtBottom()
			m.messages = append(m.messages, "You: "+userInput)
			m.renderMessages()
			if wasAtBottom {
				m.viewport.GotoBottom()
			}
			m.textarea.Reset()
			return m, sendMessageCmd(m.client, userInput)
		}

	case SessionStartedMsg:
		m.messages = append(m.messages, "Successfully connected to Salesforce!")
		m.renderMessages()
		// Start the persistent listener as a background goroutine
		go m.client.ListenForMessages(m.ctx, m.eventCh)
		// Wait for the first event
		return m, waitForEventCmd(m.eventCh)

	// This is an event from our salesforce client.
	case salesforce.Event:
		wasAtBottom := m.viewport.AtBottom()
		switch event := msg.(type) {
		case salesforce.ChatMessage:
			m.messages = append(m.messages, "Agent: "+event.Text)
		case salesforce.ErrorMessage:
			m.err = event.Err
			m.textarea.Blur()
			m.messages = append(m.messages, errorStyle.Render("Error: "+m.err.Error()))
			m.messages = append(m.messages, "Press Enter to exit.")
		}
		m.renderMessages()
		if wasAtBottom {
			m.viewport.GotoBottom()
		}
		// If we're not in an error state, wait for the next event.
		if m.err == nil {
			return m, waitForEventCmd(m.eventCh)
		}
		return m, nil
	}

	return m, tea.Batch(tiCmd, vpCmd)
}

// View renders the UI.
func (m model) View() string {
	footer := "Ctrl+C to quit.  ↑/↓ to scroll."
	if m.err != nil {
		return fmt.Sprintf("%s\n", m.viewport.View())
	}
	return fmt.Sprintf("%s\n\n%s\n%s", m.viewport.View(), m.textarea.View(), footer)
}
