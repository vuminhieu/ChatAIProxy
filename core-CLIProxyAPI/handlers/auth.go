package handlers

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthHandler handles authentication endpoints for Gemini OAuth2.
// It calls the CLIProxyAPI binary to perform the actual OAuth flow.
type AuthHandler struct {
	authStore      string
	cliProxyBinary string
}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler(authStore, cliProxyBinary string) *AuthHandler {
	return &AuthHandler{
		authStore:      authStore,
		cliProxyBinary: cliProxyBinary,
	}
}

// Login initiates the Gemini OAuth2 login flow by calling CLIProxyAPI binary.
// GET /auth/login
// Query params:
//   - project_id: Optional GCP project ID
//   - no_browser: If "true", don't open browser automatically
func (h *AuthHandler) Login(c *gin.Context) {
	projectID := strings.TrimSpace(c.Query("project_id"))
	noBrowser := c.Query("no_browser") == "true"

	// Ensure auth store directory exists
	if err := os.MkdirAll(h.authStore, 0o700); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create auth store directory: " + err.Error(),
		})
		return
	}

	// Build command arguments
	args := []string{"-login"}
	if projectID != "" {
		args = append(args, "-project_id", projectID)
	}
	if noBrowser {
		args = append(args, "-no-browser")
	}

	// Get absolute path to binary
	binaryPath := h.cliProxyBinary
	if !filepath.IsAbs(binaryPath) {
		wd, err := os.Getwd()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Failed to resolve working directory",
				"message": err.Error(),
			})
			return
		}
		binaryPath = filepath.Join(wd, binaryPath)
	}

	// Check if binary exists
	if _, err := os.Stat(binaryPath); os.IsNotExist(err) {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "CLIProxyAPI binary not found",
			"path":    binaryPath,
			"message": "Please build CLIProxyAPI first: cd ../CLIProxyAPI && go build -o CLIProxyAPI .",
		})
		return
	}

	// Prefer explicit config path from libs
	configPath := filepath.Join(filepath.Dir(binaryPath), "config.yaml")
	if info, err := os.Lstat(configPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "CLIProxyAPI config not found",
			"path":    configPath,
			"message": "Create config.yaml in libs or pass -config explicitly.",
		})
		return
	} else if !info.Mode().IsRegular() {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "CLIProxyAPI config invalid",
			"path":    configPath,
			"message": "config.yaml must be a regular file.",
		})
		return
	}
	args = append(args, "-config", configPath)

	// Create command with auth directory
	cmd := exec.CommandContext(c.Request.Context(), binaryPath, args...)
	cmd.Dir = filepath.Dir(binaryPath)
	cmd.Env = append(os.Environ(), "AUTH_DIR="+h.authStore)

	// Run the login command
	output, err := cmd.CombinedOutput()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Login failed",
			"message": err.Error(),
		})
		return
	}

	_ = output
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Login completed",
	})
}

// Status checks if any valid authentication exists by reading auth files.
// GET /auth/status
func (h *AuthHandler) Status(c *gin.Context) {
	accounts, err := h.listAuthFiles()
	if err != nil || len(accounts) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"authenticated": false,
			"accounts":      0,
		})
		return
	}

	// Count Gemini accounts
	geminiCount := 0
	for _, a := range accounts {
		if strings.Contains(strings.ToLower(a.Provider), "gemini") {
			geminiCount++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"authenticated": geminiCount > 0,
		"accounts":      geminiCount,
		"total":         len(accounts),
	})
}

// ListAccounts lists all authenticated accounts from auth files.
// GET /auth/accounts
func (h *AuthHandler) ListAccounts(c *gin.Context) {
	accounts, err := h.listAuthFiles()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to list accounts: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"accounts": accounts,
	})
}

// DeleteAccount removes an authenticated account file.
// DELETE /auth/accounts/:id
func (h *AuthHandler) DeleteAccount(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Account ID is required",
		})
		return
	}

	// URL decode the ID
	decodedID, err := url.PathUnescape(id)
	if err != nil {
		decodedID = id
	}

	// Construct file path
	if strings.Contains(decodedID, string(filepath.Separator)) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid account ID",
		})
		return
	}
	filePath := filepath.Join(h.authStore, decodedID)
	if !strings.HasSuffix(filePath, ".json") {
		filePath += ".json"
	}

	// Security check: ensure path is within auth store
	absPath, _ := filepath.Abs(filePath)
	absStore, _ := filepath.Abs(h.authStore)
	if rel, err := filepath.Rel(absStore, absPath); err != nil || strings.HasPrefix(rel, "..") {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid account ID",
		})
		return
	}

	if err := os.Remove(filePath); err != nil {
		if os.IsNotExist(err) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Account not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete account: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Account deleted successfully",
	})
}

// AuthAccount represents an authenticated account.
type AuthAccount struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	ProjectID string `json:"project_id,omitempty"`
	Provider  string `json:"provider"`
}

// listAuthFiles reads all JSON files in the auth store directory.
func (h *AuthHandler) listAuthFiles() ([]AuthAccount, error) {
	if err := os.MkdirAll(h.authStore, 0o700); err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(h.authStore)
	if err != nil {
		return nil, err
	}

	accounts := make([]AuthAccount, 0)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		filePath := filepath.Join(h.authStore, entry.Name())
		data, err := os.ReadFile(filePath)
		if err != nil {
			continue
		}

		var authData map[string]any
		if err := json.Unmarshal(data, &authData); err != nil {
			continue
		}

		account := AuthAccount{
			ID:       strings.TrimSuffix(entry.Name(), ".json"),
			Provider: "gemini",
		}

		// Extract email from various possible locations
		if email, ok := authData["email"].(string); ok {
			account.Email = email
		}
		if projectID, ok := authData["project_id"].(string); ok {
			account.ProjectID = projectID
		}
		if provider, ok := authData["provider"].(string); ok {
			account.Provider = provider
		}

		accounts = append(accounts, account)
	}

	return accounts, nil
}
