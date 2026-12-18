package utils

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func MakeDir(dirName string) error {
	if err := os.MkdirAll(dirName, os.ModePerm); err != nil {
		return fmt.Errorf("could not create dir %q: %w", dirName, err)
	}
	return nil
}

func WriteFile(filename string, data string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("could not create file %q: %w", filename, err)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	if _, err := writer.WriteString(data); err != nil {
		return fmt.Errorf("could not write to file %q: %w", filename, err)
	}
	if err := writer.Flush(); err != nil {
		return fmt.Errorf("could not flush file %q: %w", filename, err)
	}
	return nil
}

func PrintSuccess(msg string) {
	style := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#00FF00")).
		Bold(true)
	fmt.Println(style.Render(msg))
}

func PrintError(msg string) {
	style := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FF0000")).
		Bold(true)

	fmt.Println(style.Render(msg))
}

func PrintLog(msg string) {
	style := lipgloss.NewStyle().
		Foreground(lipgloss.Color("205")).
		Bold(true)

	fmt.Println(style.Render(msg))
}

func ExtractCodeBlocks(md string) []string {
	re := regexp.MustCompile("```(?s)(.*?)```")
	matches := re.FindAllStringSubmatch(md, -1)
	var results []string
	for _, match := range matches {
		if len(match) > 1 {
			content := strings.TrimSpace(match[1])
			if idx := strings.Index(content, "\n"); idx != -1 {
				// Drop an optional language tag on the opening fence line.
				firstLine := strings.TrimSpace(content[:idx])
				if firstLine != "" && !strings.ContainsAny(firstLine, " \t{}();") {
					content = strings.TrimSpace(content[idx:])
				}
			}
			results = append(results, content)
		}
	}
	return results

}
