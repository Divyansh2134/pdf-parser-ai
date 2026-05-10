package config

// Config holds all the necessary configuration and input for the application
type Config struct {
	APIKey            string
	PDFPath           string
	Prompt            string
	ModelName         string
	OutputFolder      string
	ExtractedDataPath string
	ValidatedDataPath string
	AnalystDataPath   string
}
