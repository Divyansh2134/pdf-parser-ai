package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/Divyansh2134/pdf-parser-ai/agents"
)

func main() {
	cfg := InitConfig()

	ctx := context.Background()

	agent, err := agents.NewAgentClient(ctx, cfg)
	if err != nil {
		log.Fatalf("Failed to initialize AI agent: %v", err)
	}
	defer agent.Close()

	fmt.Println("\nUploading PDF...")
	fileURI, err := agent.UploadPDF(ctx, cfg.PDFPath)
	if err != nil {
		log.Fatalf("Failed to upload PDF: %v", err)
	}

	var jsonData string
	var validationResult string
	var previousValidation string

	status := true

	for {
		fmt.Println("\nExtracting Data...")
		jsonData, err = agent.ExtractData(ctx, fileURI, cfg.Prompt, previousValidation)
		if err != nil {
			log.Fatalf("Failed to extract data: %v", err)
		}

		fmt.Printf("\n--- Extracted JSON ---\n%s\n----------------------\n", jsonData)

		fmt.Println("\nValidating Data...")
		validationResult, err = agent.ValidateData(ctx, fileURI, jsonData)
		if err != nil {
			log.Fatalf("Failed to validate data: %v", err)
		}

		fmt.Printf("\n--- Validation Result ---\n%s\n-------------------------\n", validationResult)

		if strings.Contains(validationResult, "RETRY") {
			fmt.Println("Validation failed. Retrying extraction with validation feedback...")
			previousValidation = validationResult
		} else if strings.Contains(validationResult, "END") {
			fmt.Println("Validation failed. Ending extraction.")
			status = false
			break
		} else {
			fmt.Println("Validation passed!")
			break
		}
	}

	if status {
		fmt.Println("\nAnalyzing Data...")
		analysisResult, err := agent.AnalyzeData(ctx, jsonData)
		if err != nil {
			log.Fatalf("Failed to analyze data: %v", err)
		}

		fmt.Printf("\n--- Analysis Result ---\n%s\n-----------------------\n", analysisResult)
	} else {
		fmt.Println("Validation failed. Please try again.")
	}

}
