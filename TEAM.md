# TEAM.md: brief for the agent team

A web app for running an alliance in the game Last War: Survival: members and ranks, train schedules, awards, rankings, recommendations, conduct reports, recruitment, and importing screenshots by OCR. It is a Go backend (gorilla/mux, SQLite, tesseract OCR) with a plain HTML, CSS and JavaScript frontend.

This is the one-page brief for the agents that work on this repo. The owner approves it by merging it. Once merged it is protected: agents never edit it.

## What this repo is

A web application for managing a Last War: Survival alliance: members and ranks, train schedules, awards, rankings, recommendations, conduct reports, recruitment, and screenshot import by OCR. Go backend (`main.go`, `mg_ocr.go`; gorilla/mux, SQLite through modernc.org/sqlite, OCR through gosseract/tesseract), vanilla HTML/CSS/JS frontend in `static/`. `mg_segment/` is a separate Go module. `README.md`, `QUICKSTART.md`, `DEPLOYMENT.md` and `IMAGE_RECOGNITION.md` describe it.

## Category and tier

Category: `public`. **This repository is public.**

- Nothing merges by itself. Every change, upkeep included, opens a PR and waits for the owner. A push to `main` publishes the Docker image to GHCR and drives release-please, so `main` is the owner's alone.
- Every branch, commit, PR title and PR text is public the moment it is pushed. Never write a host name, IP address, file path, user name or anything else about the owner's machines or network into code, comments, commits or PR text. No real player, member or alliance data either: tests use made-up names.

## How to check

From the repo root, with Go 1.26.9 or newer, cgo, a C compiler and the tesseract and leptonica development packages (`libtesseract-dev`, `libleptonica-dev`):

```sh
go mod download
go build ./...
go vet ./...
go test ./... -race -cover -coverprofile=coverage.out -json > gotest.json
```

The unit tests are in `main_test.go`; they do not run OCR and need no server. Coverage is measured from `coverage.out` and must not drop. The Playwright end-to-end tests in `playwright-tests/` need a running server and a browser: they are not run by the team. CI (`.github/workflows/ci.yml`) also runs golangci-lint, gosec and govulncheck on every PR. A missing tool in the runner is reported in the result, never fixed in this repo.

## Never touch

- `.github/**`, `TEAM.md`, `.claude/**`
- Release and deployment: `Dockerfile`, `.dockerignore`, `docker-compose*.yml`, `Caddyfile`, `install.sh`, `update.sh`, `backup.sh`, `lastwar.service`, `scripts/**`, `release-please-config.json`, `.release-please-manifest.json`, `CHANGELOG.md` (release-please writes it).
- Secrets and data: `.env*` (only `.env.example` is in git, with placeholders), any `*.db` file, any session or cookie key.
- The runner and gate images. They are managed outside this repo.

Do not weaken or delete a test to make a gate pass. Do not add a dependency that is not needed for the task. Database schema changes need a migration that keeps existing data, and always wait for the owner.
