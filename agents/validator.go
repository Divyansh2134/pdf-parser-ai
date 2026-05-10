package agents

import (
	"context"
	"fmt"
	"os"

	"github.com/google/generative-ai-go/genai"
)

// ValidateData uses Agent 2 to validate the extracted JSON
func (a *AgentClient) ValidateData(ctx context.Context, fileURI string, jsonData string) (string, error) {
	model := a.client.GenerativeModel(a.cfg.ModelName)
	// Enforce JSON output as requested by prompt
	model.ResponseMIMEType = "application/json"

	systemPrompt := GetPrompt("VALIDATOR")
	if systemPrompt == "" {
		return "", fmt.Errorf("validator prompt not found")
	}

	fullPrompt := fmt.Sprintf("%s\n\nJSON Data:\n%s", systemPrompt, jsonData)

	fileData := genai.FileData{
		URI: fileURI,
	}

	resp, err := model.GenerateContent(ctx, fileData, genai.Text(fullPrompt))
	if err != nil {
		return "", err
	}

	validatedJSON, err := extractTextFromResponse(resp)
	if err != nil {
		return "", err
	}

	_ = os.Remove(a.cfg.ValidatedDataPath)

	// Save to validated-data.json (overwrites if it already exists)
	err = os.WriteFile(a.cfg.ValidatedDataPath, []byte(validatedJSON), 0644)
	if err != nil {
		return "", fmt.Errorf("failed to write %s: %w", a.cfg.ValidatedDataPath, err)
	}

	return validatedJSON, nil
}
