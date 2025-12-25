package handlers

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ChatHandler handles chat completion requests
// Connects OpenAI-compatible requests to Gemini API using OAuth tokens
// from the auth store.
type ChatHandler struct {
	httpClient     *http.Client
	authStore      string
	region         string
	defaultProject string
}

func NewChatHandler(authStore, region, defaultProject string) *ChatHandler {
	return &ChatHandler{
		httpClient: &http.Client{
			Timeout: 5 * time.Minute, // Long timeout for streaming
		},
		authStore:      authStore,
		region:         region,
		defaultProject: defaultProject,
	}
}

// Completions POST /v1/chat/completions
func (h *ChatHandler) Completions(c *gin.Context) {
	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": gin.H{
				"message": "Invalid request body: " + err.Error(),
				"type":    "invalid_request_error",
			},
		})
		return
	}

	// Validate model
	if !validModels[req.Model] {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": gin.H{
				"message": fmt.Sprintf("Invalid model: %s", req.Model),
				"type":    "invalid_request_error",
			},
		})
		return
	}

	// Validate messages
	if len(req.Messages) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": gin.H{
				"message": "Messages array cannot be empty",
				"type":    "invalid_request_error",
			},
		})
		return
	}

	if req.Stream {
		h.handleStream(c, &req)
	} else {
		h.handleNonStream(c, &req)
	}
}

func (h *ChatHandler) handleStream(c *gin.Context, req *ChatRequest) {
	token, err := readGeminiToken(h.authStore, h.defaultProject)
	if err != nil {
		writeAPIError(c, http.StatusUnauthorized, APIError{
			Code:    "not_authenticated",
			Message: "Not authenticated. Please sign in first.",
			Action:  "relogin",
		})
		return
	}
	if token.Expired {
		writeAPIError(c, http.StatusUnauthorized, APIError{
			Code:    "token_expired",
			Message: "Your session has expired. Please sign in again.",
			Action:  "relogin",
		})
		return
	}

	geminiReq := convertOpenAIToGemini(req.Messages, req.Temperature, req.MaxTokens)
	body, err := json.Marshal(geminiReq)
	if err != nil {
		writeAPIError(c, http.StatusInternalServerError, APIError{
			Code:    "encode_error",
			Message: "Failed to encode request.",
			Action:  "retry",
		})
		return
	}

	url := buildGeminiURL(h.region, token.ProjectID, req.Model, true)
	resp, err := doGeminiRequest(c.Request.Context(), h.httpClient, url, token, body)
	if err != nil {
		writeAPIError(c, http.StatusBadGateway, APIError{
			Code:    "upstream_error",
			Message: err.Error(),
			Action:  "retry",
		})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(resp.Body)
		writeAPIError(c, resp.StatusCode, geminiErrorToAPI(resp.StatusCode, data))
		return
	}

	// Set SSE headers after upstream is OK
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	chatID := "chatcmpl-" + uuid.New().String()[:8]
	created := time.Now().Unix()

	reader := bufio.NewReader(resp.Body)
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			break
		}
		if !bytes.HasPrefix(line, []byte("data: ")) {
			continue
		}

		data := bytes.TrimPrefix(line, []byte("data: "))
		data = bytes.TrimSpace(data)
		if bytes.Equal(data, []byte("[DONE]")) {
			break
		}

		text := parseGeminiText(data)
		if text == "" {
			continue
		}

		chunk := ChatResponse{
			ID:      chatID,
			Object:  "chat.completion.chunk",
			Created: created,
			Model:   req.Model,
			Choices: []Choice{{
				Index: 0,
				Delta: &Message{Content: text},
			}},
		}

		payload, _ := json.Marshal(chunk)
		fmt.Fprintf(c.Writer, "data: %s\n\n", payload)
		if flusher, ok := c.Writer.(http.Flusher); ok {
			flusher.Flush()
		}
	}

	finishChunk := ChatResponse{
		ID:      chatID,
		Object:  "chat.completion.chunk",
		Created: created,
		Model:   req.Model,
		Choices: []Choice{{
			Index:        0,
			Delta:        &Message{},
			FinishReason: "stop",
		}},
	}
	finishData, _ := json.Marshal(finishChunk)
	fmt.Fprintf(c.Writer, "data: %s\n\n", finishData)
	fmt.Fprintf(c.Writer, "data: [DONE]\n\n")
}

func (h *ChatHandler) handleNonStream(c *gin.Context, req *ChatRequest) {
	token, err := readGeminiToken(h.authStore, h.defaultProject)
	if err != nil {
		writeAPIError(c, http.StatusUnauthorized, APIError{
			Code:    "not_authenticated",
			Message: "Not authenticated. Please sign in first.",
			Action:  "relogin",
		})
		return
	}
	if token.Expired {
		writeAPIError(c, http.StatusUnauthorized, APIError{
			Code:    "token_expired",
			Message: "Your session has expired. Please sign in again.",
			Action:  "relogin",
		})
		return
	}

	geminiReq := convertOpenAIToGemini(req.Messages, req.Temperature, req.MaxTokens)
	body, err := json.Marshal(geminiReq)
	if err != nil {
		writeAPIError(c, http.StatusInternalServerError, APIError{
			Code:    "encode_error",
			Message: "Failed to encode request.",
			Action:  "retry",
		})
		return
	}

	url := buildGeminiURL(h.region, token.ProjectID, req.Model, false)
	resp, err := doGeminiRequest(c.Request.Context(), h.httpClient, url, token, body)
	if err != nil {
		writeAPIError(c, http.StatusBadGateway, APIError{
			Code:    "upstream_error",
			Message: err.Error(),
			Action:  "retry",
		})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(resp.Body)
		writeAPIError(c, resp.StatusCode, geminiErrorToAPI(resp.StatusCode, data))
		return
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		writeAPIError(c, http.StatusBadGateway, APIError{
			Code:    "upstream_read_error",
			Message: "Failed to read response.",
			Action:  "retry",
		})
		return
	}

	text := parseGeminiText(data)
	c.JSON(http.StatusOK, ChatResponse{
		ID:      "chatcmpl-" + uuid.New().String()[:8],
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   req.Model,
		Choices: []Choice{{
			Index:        0,
			Message:      &Message{Role: "assistant", Content: text},
			FinishReason: "stop",
		}},
		Usage: &Usage{
			PromptTokens:     len(req.Messages) * 10,
			CompletionTokens: len(text) / 4,
			TotalTokens:      len(req.Messages)*10 + len(text)/4,
		},
	})
}

func writeAPIError(c *gin.Context, status int, apiErr APIError) {
	c.JSON(status, gin.H{"error": apiErr})
}

func geminiErrorToAPI(statusCode int, _ []byte) APIError {
	switch statusCode {
	case http.StatusUnauthorized:
		return APIError{
			Code:    "token_expired",
			Message: "Your session has expired. Please sign in again.",
			Action:  "relogin",
		}
	case http.StatusForbidden:
		return APIError{
			Code:    "permission_denied",
			Message: "Access denied. Check your GCP project permissions.",
			Action:  "none",
		}
	case http.StatusTooManyRequests:
		return APIError{
			Code:    "rate_limited",
			Message: "Too many requests. Please wait a moment.",
			Action:  "retry",
		}
	default:
		return APIError{
			Code:    "server_error",
			Message: "Something went wrong. Please try again.",
			Action:  "retry",
		}
	}
}
