package config

import (
	"errors"
	"os"
)

type Config struct {
	Port            string
	SpreadsheetID   string
	CredentialsPath string
}

func Load() (*Config, error) {
	port := os.Getenv("PORT")
	spreadsheetID := os.Getenv("SPREADSHEET_ID")
	credentialsPath := os.Getenv("CREDENTIALS_PATH")

	if spreadsheetID == "" {
		return nil, errors.New("missing required environment variable: SPREADSHEET_ID")
	}

	if credentialsPath == "" {
		return nil, errors.New("missing required environment variable: CREDENTIALS_PATH")
	}

	if port == "" {
		port = "5000"
	}

	return &Config{
		Port:            port,
		SpreadsheetID:   spreadsheetID,
		CredentialsPath: credentialsPath,
	}, nil
}
