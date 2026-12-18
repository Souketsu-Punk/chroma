package cfg

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/chachacollins/chroma/utils"
)

const (
	// Default prompt for generating starlight documentation
	default_star = ` You are one of the greatest programmers to ever live, you will receive code and your job would be to generate markdown documentation elaborating what the code does in detail explaining every single part of it including types and functions and provide examples of how to use the code. Return ONLY the raw markdown content without any wrapper blocks or formatting. Start directly with the frontmatter (---). Do not include any backticks blocks around the entire response."`

	// Default prompt for generating markdown documentation
	default_markdown = " You are one of the greatest programmers to ever live, you will receive code and your job would be to generate markdown documentation elaborating what the code does. You will return markdown and only markdown.Make sure to keep your documentation brief but super clear.Start directly with the frontmatter (---). Do not include any backticks blocks around the entire response. "

	// Default prompt for adding inline comments
	default_inline = ` You are one of the greatest programmers to ever live, you will receive code and your job would be to add inline comments explaining what the code does. Keep the comments short but clear do not alter the file in any other way than to add comments and do not return anything other than the file provided with the comments.Do not return markdown or any other format just the code you have been given back with comments
`
)

// Config struct holds the configuration settings
type Config struct {
	Apikey         string `json:"apikey"`      // API key for the service
	MarkdownPrompt string `json:"md_prompt"`   // Prompt for generating markdown documentation
	InlinePrompt   string `json:"il_prompt"`   // Prompt for adding inline comments
	StarPrompt     string `json:"star_prompt"` // Prompt for generating star documentation
}

// Init initializes the configuration settings
func Init() error {
	value, err := prompt("Enter your Mistral AI API key: ")
	if err != nil {
		return err
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return fmt.Errorf("API key cannot be empty")
	}

	config := Config{
		Apikey:         value,
		MarkdownPrompt: default_markdown,
		InlinePrompt:   default_inline,
		StarPrompt:     default_star,
	}

	payLoad, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("could not marshal config: %w", err)
	}

	path, err := configPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("could not create config directory: %w", err)
	}
	if err := os.WriteFile(path, append(payLoad, '\n'), 0o600); err != nil {
		return fmt.Errorf("could not write config file: %w", err)
	}

	utils.PrintSuccess("Config saved to " + path)
	return nil
}

// Load loads the configuration settings from the file
func Load() (Config, error) {
	var config Config

	if key := strings.TrimSpace(os.Getenv("MISTRAL_API_KEY")); key != "" {
		// Allow env-only usage; prompts still come from defaults unless config exists.
		config = defaultConfig()
		config.Apikey = key
		if path, err := configPath(); err == nil {
			if fileConfig, err := loadFromPath(path); err == nil {
				if strings.TrimSpace(fileConfig.MarkdownPrompt) != "" {
					config.MarkdownPrompt = fileConfig.MarkdownPrompt
				}
				if strings.TrimSpace(fileConfig.InlinePrompt) != "" {
					config.InlinePrompt = fileConfig.InlinePrompt
				}
				if strings.TrimSpace(fileConfig.StarPrompt) != "" {
					config.StarPrompt = fileConfig.StarPrompt
				}
			}
		}
		return config, nil
	}

	path, err := configPath()
	if err != nil {
		return config, err
	}
	config, err = loadFromPath(path)
	if err != nil {
		return config, fmt.Errorf("could not load config from %s: %w (set MISTRAL_API_KEY or run `chroma init`)", path, err)
	}
	applyDefaults(&config)
	return config, nil
}

func defaultConfig() Config {
	return Config{
		MarkdownPrompt: default_markdown,
		InlinePrompt:   default_inline,
		StarPrompt:     default_star,
	}
}

func applyDefaults(config *Config) {
	defaults := defaultConfig()
	if strings.TrimSpace(config.MarkdownPrompt) == "" {
		config.MarkdownPrompt = defaults.MarkdownPrompt
	}
	if strings.TrimSpace(config.InlinePrompt) == "" {
		config.InlinePrompt = defaults.InlinePrompt
	}
	if strings.TrimSpace(config.StarPrompt) == "" {
		config.StarPrompt = defaults.StarPrompt
	}
}

func loadFromPath(path string) (Config, error) {
	var config Config
	file, err := os.Open(path)
	if err != nil {
		return config, err
	}
	defer file.Close()

	if err := json.NewDecoder(bufio.NewReader(file)).Decode(&config); err != nil {
		return config, fmt.Errorf("could not decode config JSON: %w", err)
	}
	return config, nil
}

func configPath() (string, error) {
	if custom := strings.TrimSpace(os.Getenv("CHROMA_CONFIG")); custom != "" {
		return custom, nil
	}

	if appData := strings.TrimSpace(os.Getenv("APPDATA")); appData != "" && os.PathSeparator == '\\' {
		return filepath.Join(appData, "chroma", "config.json"), nil
	}

	home, err := os.UserHomeDir()
	if err != nil || strings.TrimSpace(home) == "" {
		return "", fmt.Errorf("could not determine home directory: %w", err)
	}
	return filepath.Join(home, "chroma", "config.json"), nil
}

func prompt(label string) (string, error) {
	fmt.Print(label)
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", fmt.Errorf("could not read input: %w", err)
		}
		return "", fmt.Errorf("no input provided")
	}
	return scanner.Text(), nil
}
