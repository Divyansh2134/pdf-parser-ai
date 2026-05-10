package agents

import (
	"context"
	"fmt"

	"github.com/google/generative-ai-go/genai"
)

// AnalyzeData uses the Analyst agent to provide analytical results based on the data
func (a *AgentClient) AnalyzeData(ctx context.Context, jsonData string) (string, error) {
	model := a.client.GenerativeModel(a.cfg.ModelName)

	systemPrompt := GetPrompt("ANALYST")
	if systemPrompt == "" {
		return "", fmt.Errorf("analyst prompt not found")
	}

	fullPrompt := fmt.Sprintf("%s\n\nJSON Data:\n%s", systemPrompt, jsonData)

	resp, err := model.GenerateContent(ctx, genai.Text(fullPrompt))
	if err != nil {
		return "", err
	}

	return extractTextFromResponse(resp)
}
