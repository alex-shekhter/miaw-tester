package salesforce

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"strings"
	"time"

	"github.com/alex-shekhter/miaw-tester/internal/config"
	"github.com/google/uuid"
	"github.com/r3labs/sse"
)

type ErrorMsg error

type Client struct {
	httpClient               *http.Client
	baseURL                  string
	devName                  string
	orgID                    string
	capabilitiesVersion      string
	platform                 string
	streamToken              string
	conversationID           string
	lastEventID              string
	channelAddressIdentifier string
	channelPlatformKey       string
	debug                    bool
}

func NewClient(cfg *config.Config, debug bool) *Client {
	capsVersion := cfg.CapabilitiesVersion
	if capsVersion == "" {
		capsVersion = "1"
	}

	platform := cfg.Platform
	if platform == "" {
		platform = "Web"
	}
	return &Client{
		httpClient:          &http.Client{Timeout: 15 * time.Second},
		baseURL:             cfg.URL,
		orgID:               cfg.OrganizationId,
		devName:             cfg.DeveloperName,
		capabilitiesVersion: capsVersion,
		platform:            platform,
		debug:               debug,
	}
}

func (c *Client) logRequest(req *http.Request) {
	if c.debug {
		dump, err := httputil.DumpRequestOut(req, true)
		if err != nil {
			log.Printf("[DEBUG] Error dumping request: %v", err)
			return
		}
		log.Printf("[DEBUG] Request:\n---\n%s\n---", string(dump))
	}
}

func (c *Client) logResponse(resp *http.Response) {
	if c.debug {
		if strings.Contains(resp.Header.Get("Content-Type"), "text/event-stream") {
			dump, err := httputil.DumpResponse(resp, false)
			if err != nil {
				log.Printf("[DEBUG] Error dumping streaming response headers: %v", err)
				return
			}
			log.Printf("[DEBUG] Response (Streaming):\n---\n%s\n---", string(dump))
			log.Println("[DEBUG] SSE Stream body not logged to prevent blocking. Awaiting events...")
		} else {
			dump, err := httputil.DumpResponse(resp, true)
			if err != nil {
				log.Printf("[DEBUG] Error dumping response: %v", err)
				return
			}
			log.Printf("[DEBUG] Response:\n---\n%s\n---", string(dump))
		}
	}
}

func (c *Client) generateAccessToken(ctx context.Context) (*GenerateTokenResponse, error) {
	endpoint := c.baseURL + "/iamessage/api/v2/authorization/unauthenticated/access-token"
	reqBody := GenerateTokenRequest{
		OrgID:               c.orgID,
		ESDeveloperName:     c.devName,
		CapabilitiesVersion: c.capabilitiesVersion,
		Platform:            c.platform,
	}
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal generate token request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create generate token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	c.logRequest(req)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute generate token request: %w", err)
	}
	defer resp.Body.Close()
	c.logResponse(resp)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("generate token returned non-200 status: %d", resp.StatusCode)
	}
	var tokenResp GenerateTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, fmt.Errorf("failed to decode generate token response: %w", err)
	}
	return &tokenResp, nil
}

func (c *Client) createConversation(ctx context.Context, accessToken, convID string) error {
	endpoint := c.baseURL + "/iamessage/api/v2/conversation"
	reqBody := StartSessionRequest{
		ConversationID:  convID,
		ESDeveloperName: c.devName,
	}
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal create conversation request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return fmt.Errorf("failed to create conversation request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+accessToken)
	c.logRequest(req)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute create conversation request: %w", err)
	}
	defer resp.Body.Close()
	c.logResponse(resp)
	if resp.StatusCode != http.StatusCreated {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("create conversation returned non-201 status: %d, body: %s", resp.StatusCode, string(bodyBytes))
	}
	return nil
}

func (c *Client) StartSession(ctx context.Context) error {
	tokenResp, err := c.generateAccessToken(ctx)
	if err != nil {
		return err
	}
	conversationID := uuid.NewString()
	err = c.createConversation(ctx, tokenResp.AccessToken, conversationID)
	if err != nil {
		return err
	}

	c.streamToken = tokenResp.AccessToken
	c.conversationID = conversationID
	c.lastEventID = tokenResp.LastEventID
	c.channelAddressIdentifier = tokenResp.Context.Configuration.EmbeddedServiceConfig.EmbeddedServiceMessagingChannel.ChannelAddressIdentifier
	c.channelPlatformKey = uuid.NewString()

	return nil
}

// ListenForMessages uses the correct event name and parsing logic.
func (c *Client) ListenForMessages(ctx context.Context, eventCh chan<- Event) {
	if c.streamToken == "" {
		eventCh <- NewErrorEvent("SSE listener cannot start, stream token is missing")
		close(eventCh)
		return
	}

	endpoint := fmt.Sprintf("%s/eventrouter/v1/sse?channelPlatformKey=%s&channelType=emedded_messaging&channelAddressIdentifier=%s&conversationId=%s",
		c.baseURL, c.channelPlatformKey, c.channelAddressIdentifier, c.conversationID)

	client := sse.NewClient(endpoint)
	client.Headers = map[string]string{
		"Authorization": "Bearer " + c.streamToken,
		"X-Org-Id":      c.orgID,
		"Last-Event-Id": c.lastEventID,
		"Accept":        "text/event-stream",
	}

	go func() {
		defer close(eventCh)
		err := client.SubscribeWithContext(ctx, "CONVERSATION_MESSAGE", func(msg *sse.Event) {
			if c.debug {
				log.Printf("[DEBUG] RAW SSE Event: Name=%s, ID=%s, Data=%s", msg.Event, msg.ID, string(msg.Data))
			}

			if len(msg.Data) == 0 {
				return
			}
			var sseData SSEData
			if err := json.Unmarshal(msg.Data, &sseData); err == nil {
				if sseData.ConversationEntry.Sender.Role != "EndUser" {
					var payload MessagePayload
					if err := json.Unmarshal([]byte(sseData.ConversationEntry.EntryPayload), &payload); err == nil {
						messageText := payload.AbstractMessage.StaticContent.Text
						if messageText != "" {
							eventCh <- ChatMessage{Text: messageText}
						}
					}
				}
			}
		})
		if err != nil && err != context.Canceled {
			eventCh <- NewErrorEvent("SSE subscription error: %v", err)
		}
	}()
}

func (c *Client) SendMessage(ctx context.Context, text string) error {
	if c.conversationID == "" {
		return fmt.Errorf("cannot send message, conversation ID is missing")
	}
	if c.streamToken == "" {
		return fmt.Errorf("cannot send message, auth token is missing")
	}

	endpoint := fmt.Sprintf("%s/iamessage/api/v2/conversation/%s/message", c.baseURL, c.conversationID)

	reqBody := SendMessageRequest{
		ESDevName:             c.devName,
		IsNewMessagingSession: false,
		Message: Message{
			ID:          uuid.NewString(),
			MessageType: "StaticContentMessage",
			StaticContent: StaticContent{
				FormatType: "Text",
				Text:       text,
			},
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal send message request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return fmt.Errorf("failed to create send message request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.streamToken)

	c.logRequest(req)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute send message request: %w", err)
	}
	defer resp.Body.Close()
	c.logResponse(resp)

	if resp.StatusCode != http.StatusAccepted {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("send message returned non-202 status: %d, body: %s", resp.StatusCode, string(body))
	}

	return nil
}
