package salesforce

// GenerateTokenRequest is the JSON body for the initial token generation call.
type GenerateTokenRequest struct {
	OrgID               string `json:"orgId"`
	ESDeveloperName     string `json:"esDeveloperName"`
	CapabilitiesVersion string `json:"capabilitiesVersion"`
	Platform            string `json:"platform"`
}

// GenerateTokenResponse models the successful response from the token generation endpoint.
type GenerateTokenResponse struct {
	AccessToken string `json:"accessToken"`
	LastEventID string `json:"lastEventId"`
	Context     struct {
		Configuration struct {
			EmbeddedServiceConfig struct {
				EmbeddedServiceMessagingChannel struct {
					ChannelAddressIdentifier string `json:"channelAddressIdentifier"`
				} `json:"embeddedServiceMessagingChannel"`
			} `json:"embeddedServiceConfig"`
		} `json:"configuration"`
	} `json:"context"`
}

// StartSessionRequest is the JSON body for creating a conversation.
type StartSessionRequest struct {
	ConversationID  string `json:"conversationId"`
	ESDeveloperName string `json:"esDeveloperName"`
}

// SendMessageRequest is the top-level object for the POST request to send a message.
type SendMessageRequest struct {
	ESDevName             string  `json:"esDeveloperName"`
	IsNewMessagingSession bool    `json:"isNewMessagingSession"`
	Message               Message `json:"message"`
}

// Message defines the structure of a message to be sent.
type Message struct {
	ID            string        `json:"id"`
	MessageType   string        `json:"messageType"`
	StaticContent StaticContent `json:"staticContent"`
}

// StaticContent represents the content of a simple text message being sent.
type StaticContent struct {
	FormatType string `json:"formatType"`
	Text       string `json:"text"`
}

// --- SSE Data Structures ---

// SSEData models the top-level JSON object of a data payload from the event stream.
type SSEData struct {
	ConversationEntry ConversationEntry `json:"conversationEntry"`
}

// ConversationEntry models the core part of an SSE data payload.
type ConversationEntry struct {
	EntryPayload string `json:"entryPayload"` // This is a string containing JSON
	Sender       Sender `json:"sender"`
}

// Sender identifies who sent the message (Agent, EndUser, etc.).
type Sender struct {
	Role string `json:"role"`
}

// MessagePayload is the root object of the JSON string inside EntryPayload.
type MessagePayload struct {
	AbstractMessage AbstractMessage `json:"abstractMessage"`
}

// AbstractMessage contains the message content.
type AbstractMessage struct {
	StaticContent StaticContentPayload `json:"staticContent"`
}

// StaticContentPayload is the final object containing the actual message text.
type StaticContentPayload struct {
	Text string `json:"text"`
}
