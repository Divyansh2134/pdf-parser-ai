package main

import (
	"log"
	"os"

	"github.com/Divyansh2134/pdf-parser-ai/config"
	"github.com/joho/godotenv"
)

// InitConfig handles gathering all the required inputs (API keys, interactive text inputs)
func InitConfig() *config.Config {
	// Load environment variables from .env file if it exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found or error loading it. Continuing with system environment variables...")
	}

	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatal("GEMINI_API_KEY environment variable is not set")
	}

	pdfPath := os.Getenv("PDF_PATH")
	if pdfPath == "" {
		pdfPath = "./pdf/extract-call.pdf"
	}

	prompt := TakeCommandInput("\nPlease enter your prompt for the AI (e.g., 'Extract data from section 5.6'):")
	if prompt == "" {
		log.Fatal("Prompt cannot be empty.")
	}

	modelName := os.Getenv("GEMINI_MODEL_NAME")
	if modelName == "" {
		modelName = "gemini-2.5-flash"
	}

	outputFolder := "output"
	err := os.MkdirAll(outputFolder, 0755)
	if err != nil {
		log.Fatalf("Failed to create output directory: %v", err)
	}

	return &config.Config{
		APIKey:            apiKey,
		PDFPath:           pdfPath,
		Prompt:            prompt,
		ModelName:         modelName,
		OutputFolder:      outputFolder,
		ExtractedDataPath: outputFolder + "/extracted-data.json",
		ValidatedDataPath: outputFolder + "/validated-data.json",
		AnalystDataPath:   outputFolder + "/analyst-data.txt",
	}
}
