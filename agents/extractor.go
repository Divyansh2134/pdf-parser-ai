package agents

import (
	"context"
	"fmt"
	"os"

	"github.com/google/generative-ai-go/genai"
)

// ExtractData uses Agent 1 to read the PDF and extract data as JSON based on the prompt
func (a *AgentClient) ExtractData(ctx context.Context, fileURI string, userPrompt string, previousValidation string) (string, error) {
	model := a.client.GenerativeModel(a.cfg.ModelName)
	// Enforce JSON output
	model.ResponseMIMEType = "application/json"

	systemPrompt := GetPrompt("EXTRACTOR")
	if systemPrompt == "" {
		return "", fmt.Errorf("extractor prompt not found")
	}

	fullPrompt := fmt.Sprintf("%s\n\nUser Prompt: %s", systemPrompt, userPrompt)
	if previousValidation != "" {
		fullPrompt += fmt.Sprintf("\n\nPrevious Validation Feedback (Fix extraction based on this):\n%s", previousValidation)
	}

	fileData := genai.FileData{
		URI: fileURI,
	}

	resp, err := model.GenerateContent(ctx, fileData, genai.Text(fullPrompt))
	if err != nil {
		return "", err
	}

	extractedJSON, err := extractTextFromResponse(resp)
	if err != nil {
		return "", err
	}

	// Explicitly remove the file before writing the new response
	_ = os.Remove(a.cfg.ExtractedDataPath)

	// Save to extracted-data.json
	err = os.WriteFile(a.cfg.ExtractedDataPath, []byte(extractedJSON), 0644)
	if err != nil {
		return "", fmt.Errorf("failed to write %s: %w", a.cfg.ExtractedDataPath, err)
	}

	return extractedJSON, nil
}
