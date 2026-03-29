# Job Radar

A Chrome extension paired with a local Go server that scrapes job postings while you browse and saves them to Google Sheets automatically.

Browse LinkedIn with the extension active, and jobs get quietly collected in the background. Every 10 seconds the server flushes the batch to your sheet, skipping duplicates and filtering out anything on your blocklist.

---

## How It Works

```
LinkedIn tabs (1-5)
      |
      | POST /new-job/linkedin
      v
Go Server (localhost:5000)
      |
      | adds to in-memory buffer
      v
Buffer [job1, job2, job3 ...]
      |
      | every 10 seconds
      v
Flusher
  1. filter bad companies / titles
  2. fetch existing IDs from sheet (dedupe)
  3. append new rows to Google Sheets
  4. desktop notification
```

---

## Project Structure

```
job-radar/
├── chrome-extension/
│   ├── linkedin.js       scrapes job cards, POSTs to server
│   └── content.js        autofills Greenhouse/Lever applications
│
└── server/
    ├── main.go           entry point, wires everything together
    ├── credentials.json  Google service account key (never commit)
    ├── .env              environment variables (never commit)
    └── internal/
        ├── config/       loads env vars into a typed Config struct
        ├── models/       shared Job struct
        ├── job/          buffer, filter, and flush logic
        ├── sheets/       Google Sheets API client
        ├── handler/      HTTP route handlers
        └── notify/       desktop notification wrapper
```

---

## Setup

### 1. Google Sheets credentials

1. Go to [Google Cloud Console](https://console.cloud.google.com)
2. Create a project and enable the **Google Sheets API**
3. Create a **Service Account** and download the JSON key
4. Save it as `server/credentials.json`
5. Open your Google Sheet and share it with the service account email (Editor access)

### 2. Environment variables

Copy `.env.example` to `.env` inside the `server/` folder:

```bash
cp server/.env.example server/.env
```

Fill in your values:

```env
SPREADSHEET_ID=your_spreadsheet_id_here
CREDENTIALS_PATH=./credentials.json
PORT=5000
```

Your spreadsheet ID is in the URL: `https://docs.google.com/spreadsheets/d/THIS_PART/edit`

### 3. Run the server

```bash
cd server
go run main.go
```

### 4. Load the extension

1. Open Chrome and go to `chrome://extensions`
2. Enable **Developer Mode** (top right)
3. Click **Load unpacked** and select the `chrome-extension/` folder

---

## Filtering

Jobs are skipped if the company or title matches the blocklists in `server/internal/job/filter.go`.

Blocked by default:

- Staffing agencies and job aggregators (Dice, Jobot, Robert Half, etc.)
- Title keywords you want to exclude (staff, lead, principal, vp, etc.)

Edit those lists to match your preferences.
