# Wine Rack

![badge0](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white)
![badge1](https://img.shields.io/badge/Echo-4-007D9C)

## Overview
A personal wine cellar management system to track your collection, locations, and tasting notes.

## Features
- Manage wine inventory (Create, Read, Update, Delete).
- Track region, year, varietal, and rack location.
- Analytics summary for total collection value.

## Tech Stack
- Go 1.22
- Echo v4

## Getting Started
1. Ensure Go 1.22+ is installed.
2. Navigate to `backend/`.
3. Run `go run main.go`.

## Project Structure
- `main.go`: Entry point
- `internal/handlers/`: HTTP controllers
- `internal/services/`: Business logic
- `internal/store/`: In-memory data layer
- `internal/models/`: Data structures

## Available Scripts
- `go run main.go`: Starts the development server.

## License
MIT

## Author
Built by [@Edx0n](https://github.com/Edx0n)