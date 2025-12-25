package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type GeminiToken struct {
	AccessToken string
	ProjectID   string
	Email       string
	Expiry      time.Time
	Expired     bool
}

type geminiTokenFile struct {
	Token     map[string]any `json:"token"`
	ProjectID string         `json:"project_id"`
	Email     string         `json:"email"`
	Type      string         `json:"type"`
}

func convertOpenAIToGemini(messages []Message, temp *float64, maxTokens *int) GeminiRequest {
	contents := make([]GeminiContent, 0, len(messages))
	for _, m := range messages {
		role := m.Role
		switch role {
		case "assistant":
			role = "model"
		case "system":
			role = "user"
		}
		contents = append(contents, GeminiContent{
			Role:  role,
			Parts: []GeminiPart{{Text: m.Content}},
		})
	}

	req := GeminiRequest{Contents: contents}
	if temp != nil || maxTokens != nil {
		req.GenerationConfig = &GeminiGenerationConfig{
			Temperature:     temp,
			MaxOutputTokens: maxTokens,
		}
	}
	return req
}

func buildGeminiURL(region, projectID, model string, stream bool) string {
	base := fmt.Sprintf(
		"https://%s-aiplatform.googleapis.com/v1/projects/%s/locations/%s/publishers/google/models/%s",
		region,
		projectID,
		region,
		model,
	)
	if stream {
		return base + ":streamGenerateContent?alt=sse"
	}
	return base + ":generateContent"
}

func readGeminiToken(authStore, defaultProject string) (*GeminiToken, error) {
	if err := os.MkdirAll(authStore, 0o700); err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(authStore)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		data, err := os.ReadFile(filepath.Join(authStore, entry.Name()))
		if err != nil {
			continue
		}

		var file geminiTokenFile
		if err := json.Unmarshal(data, &file); err != nil {
			continue
		}
		if file.Type != "" && file.Type != "gemini" {
			continue
		}

		accessToken, _ := file.Token["access_token"].(string)
		if accessToken == "" {
			continue
		}

		expiry := time.Time{}
		if expiryStr, ok := file.Token["expiry"].(string); ok && expiryStr != "" {
			if parsed, err := time.Parse(time.RFC3339, expiryStr); err == nil {
				expiry = parsed
			}
		}

		projectID := file.ProjectID
		if projectID == "" {
			projectID = defaultProject
		}
		if projectID == "" {
			continue
		}

		return &GeminiToken{
			AccessToken: accessToken,
			ProjectID:   projectID,
			Email:       file.Email,
			Expiry:      expiry,
			Expired:     !expiry.IsZero() && time.Now().After(expiry),
		}, nil
	}

	return nil, errors.New("no valid gemini auth token found")
}

func doGeminiRequest(ctx context.Context, httpClient *http.Client, url string, token *GeminiToken, body []byte) (*http.Response, error) {
	const maxRetries = 3
	backoff := 500 * time.Millisecond

	for i := 0; i < maxRetries; i++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token.AccessToken)
		req.Header.Set("Content-Type", "application/json")

		resp, err := httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode < 500 {
			return resp, nil
		}

		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(backoff):
			backoff *= 2
		}
	}

	return nil, errors.New("gemini request failed after retries")
}

func parseGeminiText(data []byte) string {
	var resp struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}

	if err := json.Unmarshal(data, &resp); err != nil {
		return ""
	}
	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return ""
	}
	return resp.Candidates[0].Content.Parts[0].Text
}

