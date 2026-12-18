package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/chachacollins/chroma/cfg"
	"github.com/chachacollins/chroma/utils"
)

const API_URL = "https://api.mistral.ai/v1/chat/completions"

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature,omitempty"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func readFile(fileName string) ([]byte, error) {
	file, err := os.ReadFile(fileName)
	if err != nil {
		return nil, fmt.Errorf("could not read file %q: %w", fileName, err)
	}
	if len(file) == 0 {
		return nil, fmt.Errorf("input file %q is empty", fileName)
	}
	return file, nil
}

func getAPIKey() (string, error) {
	if key := strings.TrimSpace(os.Getenv("MISTRAL_API_KEY")); key != "" {
		return key, nil
	}
	config, err := cfg.Load()
	if err != nil {
		return "", err
	}
	key := strings.TrimSpace(config.Apikey)
	if key == "" || key == "YOUR_MISTRAL_API_KEY" {
		return "", fmt.Errorf("missing Mistral API key: set MISTRAL_API_KEY or run `chroma init`")
	}
	return key, nil
}

func callMistral(systemPrompt, userContent string, maxTokens int) (string, error) {
	apiKey, err := getAPIKey()
	if err != nil {
		return "", err
	}

	payload := ChatRequest{
		Model: "codestral-latest",
		Messages: []Message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userContent},
		},
		Temperature: 0.5,
		MaxTokens:   maxTokens,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshaling request: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "POST", API_URL, bytes.NewBuffer(payloadBytes))
	if err != nil {
		return "", fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("making request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		msg := strings.TrimSpace(string(body))
		if len(msg) > 500 {
			msg = msg[:500] + "..."
		}
		return "", fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, msg)
	}

	var response chatResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return "", fmt.Errorf("decoding response: %w", err)
	}
	if response.Error != nil && response.Error.Message != "" {
		return "", fmt.Errorf("API error: %s", response.Error.Message)
	}
	if len(response.Choices) == 0 || strings.TrimSpace(response.Choices[0].Message.Content) == "" {
		return "", fmt.Errorf("API returned no content")
	}

	return response.Choices[0].Message.Content, nil
}

func generateMd(writeFilePath string, file []byte) error {
	utils.PrintLog("Generating markdown...")
	config, err := cfg.Load()
	if err != nil {
		return err
	}

	content, err := callMistral(config.MarkdownPrompt, string(file), 8192)
	if err != nil {
		return err
	}

	if err := utils.WriteFile(writeFilePath, content); err != nil {
		return err
	}
	utils.PrintSuccess("Generated markdown")
	return nil
}

func inlineComm(writeFilePath string, file []byte) error {
	utils.PrintLog("Generating inline documentation...")
	config, err := cfg.Load()
	if err != nil {
		return err
	}

	content, err := callMistral(config.InlinePrompt, string(file), 8192)
	if err != nil {
		return err
	}

	blocks := utils.ExtractCodeBlocks(content)
	output := content
	if len(blocks) > 0 && strings.TrimSpace(blocks[0]) != "" {
		output = blocks[0]
	}
	output = strings.TrimSpace(output) + "\n"

	if err := utils.WriteFile(writeFilePath, output); err != nil {
		return err
	}
	utils.PrintSuccess("Generated inline documentation")
	return nil
}

func starLight(writeFilePath string, file []byte) error {
	utils.PrintLog("Generating starlight documentation...")
	config, err := cfg.Load()
	if err != nil {
		return err
	}

	content, err := callMistral(config.StarPrompt, string(file), 8192)
	if err != nil {
		return err
	}

	fileNew := filepath.Base(writeFilePath)
	filePath := filepath.Join("docs", "src", "content", "docs", "reference", fileNew+".md")

	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		return fmt.Errorf("creating docs directory: %w", err)
	}
	if err := utils.WriteFile(filePath, content); err != nil {
		return err
	}
	utils.PrintSuccess("Generated starlight docs")
	return nil
}

func getDocs() error {
	utils.PrintLog("Fetching docs...")
	_, err := os.Stat(filepath.Join("docs", "package.json"))
	if err == nil {
		return nil
	}
	if !os.IsNotExist(err) {
		return fmt.Errorf("checking docs directory: %w", err)
	}

	if _, err := exec.LookPath("git"); err != nil {
		return fmt.Errorf("git is required to fetch docs template: %w", err)
	}

	cmd := exec.Command("git", "clone", "--depth=1", "https://github.com/chachacollins/chromatemplate.git", "docs")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("cloning docs template: %w", err)
	}

	if err := os.RemoveAll(filepath.Join("docs", ".git")); err != nil {
		return fmt.Errorf("removing docs template .git directory: %w", err)
	}

	utils.PrintSuccess("Finished getting docs")
	return installDocs()
}

func installDocs() error {
	utils.PrintLog("Installing docs dependencies...")
	if _, err := exec.LookPath("npm"); err != nil {
		return fmt.Errorf("npm is required to install docs dependencies: %w", err)
	}
	cmd := exec.Command("npm", "i")
	cmd.Dir = "docs"
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("installing docs dependencies: %w", err)
	}
	utils.PrintSuccess("Installed docs successfully")
	return nil
}

func serveDocs() error {
	if _, err := os.Stat("docs"); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("docs directory not found; run `chroma star <source-file>` first")
		}
		return fmt.Errorf("checking docs directory: %w", err)
	}
	if err := buildDocs(); err != nil {
		return err
	}
	return runPreviewDocs()
}

func buildDocs() error {
	utils.PrintLog("Building the docs...")
	if _, err := exec.LookPath("npm"); err != nil {
		return fmt.Errorf("npm is required to build docs: %w", err)
	}
	cmd := exec.Command("npm", "run", "build")
	cmd.Dir = "docs"
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("building docs: %w", err)
	}
	utils.PrintSuccess("Finished building docs")
	return nil
}

func runPreviewDocs() error {
	if _, err := exec.LookPath("npm"); err != nil {
		return fmt.Errorf("npm is required to serve docs: %w", err)
	}
	cmd := exec.Command("npm", "run", "preview")
	cmd.Dir = "docs"
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	utils.PrintLog("Running the docs server at http://localhost:4321")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("running docs preview: %w", err)
	}
	return nil
}
