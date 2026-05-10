package agents

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Divyansh2134/pdf-parser-ai/config"
	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

type AgentClient struct {
	client *genai.Client
	cfg    *config.Config
}

func NewAgentClient(ctx context.Context, cfg *config.Config) (*AgentClient, error) {
	client, err := genai.NewClient(ctx, option.WithAPIKey(cfg.APIKey))
	if err != nil {
		return nil, err
	}
	return &AgentClient{client: client, cfg: cfg}, nil
}

func (a *AgentClient) Close() {
	a.client.Close()
}

// UploadPDF uploads the PDF file using the Gemini File API and returns the file URI
func (a *AgentClient) UploadPDF(ctx context.Context, filePath string) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer f.Close()

	opts := &genai.UploadFileOptions{
		DisplayName: filepath.Base(filePath),
		MIMEType:    "application/pdf",
	}

	res, err := a.client.UploadFile(ctx, "", f, opts)
	if err != nil {
		return "", fmt.Errorf("failed to upload file to Gemini API: %w", err)
	}

	return res.URI, nil
}

func extractTextFromResponse(resp *genai.GenerateContentResponse) (string, error) {
	if len(resp.Candidates) == 0 {
		return "", fmt.Errorf("no candidates returned from model")
	}

	var result string
	for _, part := range resp.Candidates[0].Content.Parts {
		if text, ok := part.(genai.Text); ok {
			result += string(text)
		}
	}

	if result == "" {
		return "", fmt.Errorf("model returned empty response")
	}

	return result, nil
}
