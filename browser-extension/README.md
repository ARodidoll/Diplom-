# Deploy Companion Browser Extension

MVP browser extension for your Diplom platform.

## Features

- Quick auth status check against backend session
- Open GitHub login flow in one click
- Side panel with projects list
- Per-project actions:
  - trigger deploy
  - auto-notification when deploy finishes
  - view runtime state
  - view metrics (CPU, memory, restarts)
  - view latest deployment and logs
- Premium side panel UI with status badges and highlighted log severities
- Log tools:
  - severity filter (all/errors/warnings/success/info)
  - text search
  - line counters for errors and warnings
- Backend URL configuration on options page

## Load in Chrome or Edge

1. Open `chrome://extensions` (or `edge://extensions`).
2. Enable `Developer mode`.
3. Click `Load unpacked`.
4. Select this folder: `browser-extension`.

## Configure

1. Open extension `Options`.
2. Set backend URL (default: `http://localhost:8081`).
3. Save.

## Login flow

1. Click extension icon.
2. Click `Login with GitHub`.
3. Complete OAuth in browser tab.
4. Return to popup or side panel and click `Refresh`.

## Notes

- Extension uses backend cookie session (`credentials: include`).
- Backend must allow extension origins via CORS.
- This extension is a companion UI; deploy and SSH logic remains in backend.
