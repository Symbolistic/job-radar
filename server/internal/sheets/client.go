package sheets

import (
	"context"
	"fmt"
	"job-radar/internal/models"
	"os"

	"golang.org/x/oauth2/google"
	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

type Client struct {
	svc *sheets.Service
	spreadsheetID string
	knownSheets map[string]bool
}

func NewClient(ctx context.Context, credentialsPath, spreadsheetID string) (*Client, error) {
	data, err := os.ReadFile(credentialsPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read credentials file: %w", err)
	}

	creds, err := google.CredentialsFromJSONWithType(ctx, data, google.ServiceAccount, sheets.SpreadsheetsScope)
	if err != nil {
		return nil, fmt.Errorf("failed to parse credentials: %w", err)
	}

	svc, err := sheets.NewService(ctx, option.WithCredentials(creds))
	if err != nil {
		return nil, fmt.Errorf("failed to create sheets service: %w", err)
	}

	return &Client{
		svc: svc,
		spreadsheetID: spreadsheetID,
		knownSheets: make(map[string]bool),
	}, nil
}

func (c *Client) EnsureSheetExists(ctx context.Context, sheetName string) error {
	// If the sheet already exists and is in our cache, return early
	if c.knownSheets[sheetName] {
		return nil
	}

	// Get the spreadsheet and check if the sheet exists
	spreadsheet, err := c.svc.Spreadsheets.Get(c.spreadsheetID).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("failed to get spreadsheet: %w", err)
	}

	// Check if the sheet exists in the spreadsheet
	for _, sheet := range spreadsheet.Sheets {
		if sheet.Properties.Title == sheetName {
			c.knownSheets[sheetName] = true
			return nil
		}
	}

	// If the sheet doesn't exist, create it
	_, err = c.svc.Spreadsheets.BatchUpdate(c.spreadsheetID, &sheets.BatchUpdateSpreadsheetRequest{
		Requests: []*sheets.Request{
			{
				AddSheet: &sheets.AddSheetRequest{
					Properties: &sheets.SheetProperties{
						Title: sheetName,
					},
				},
			},
		},
	}).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("failed to create sheet: %w", err)
	}

	// Add the sheet to our cache
	c.knownSheets[sheetName] = true
	return nil
}

func (c *Client) GetExistingIDs(ctx context.Context, sheetName string) (map[string]bool, error) {
	// The format means "get the first column of the sheet"
	// it's called a "range" and it gets all the values in the first column
	resp, err := c.svc.Spreadsheets.Values.Get(c.spreadsheetID, fmt.Sprintf("'%s'!A:A", sheetName)).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get existing IDs: %w", err)
	}

	ids := make(map[string]bool)
	for _, row := range resp.Values {
		// If the row is not empty, get the first value and add it to our map
		if len(row) > 0 {
			id, ok := row[0].(string)
			if !ok {
				continue
			}
			ids[id] = true
		}
	}
	return ids, nil
}

func (c *Client) AppendJobs(ctx context.Context, sheetName string, jobs []models.Job) error {
	rows := make([][]interface{}, len(jobs))
	for i, j := range jobs {
		rows[i] = []interface{}{j.ID, j.Title, j.Company, j.URL, j.Timestamp}
	}

	_, err := c.svc.Spreadsheets.Values.Append(c.spreadsheetID, fmt.Sprintf("'%s'", sheetName), &sheets.ValueRange{
		Values: rows,
	}).ValueInputOption("USER_ENTERED").Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("failed to append jobs: %w", err)
	}

	return nil
}