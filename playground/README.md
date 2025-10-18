# GoWiki

GoWiki is a small wiki application written in Go. It stores pages as text files in a data directory and exposes a simple HTTP server and templates.

## Prerequisites

- Go (1.16+ recommended)

## Relevant files

- `playground/main.go` — server entry point used for the demo.
- `playground/wiki/page.go` — page load/save logic (reads `DATA_DIR` env var).
- `playground/data/` — sample data directory (contains example pages).

## Build

Open PowerShell and change into the `playground` folder, then build:

```powershell
cd C:\Users\Shazza\work\gowiki\playground
go build -o gowiki.exe
```

This produces `gowiki.exe` in the `playground` directory.

## Run

The program looks for the `ROOT_DIR` environment variable to decide where page files live. You can provide an absolute or relative path.

Examples (PowerShell):

- Run the compiled executable with a custom data directory:

```powershell
$env:ROOT_DIR = 'C:\Users\Shazza\work\gowiki\playground'
.\gowiki.exe
```

- Run directly with `go run` (useful during development):

```powershell
cd C:\Users\Shazza\work\gowiki\playground
$env:ROOT_DIR = 'C:\Users\Shazza\work\gowiki\playground\data'
go run .
```

## Quick test

1. Ensure there is a `data` directory with at least one page file. Example:

```powershell
cd C:\Users\Shazza\work\gowiki\playground
mkdir data
Set-Content -Path data\TestPage.txt -Value "# TestPage`nThis is a test page." -Encoding UTF8
```

2. Start the server (see Run examples). Open your browser at `http://localhost:8080/view/TestPage` (adjust the port if the code uses a different one).

## Notes

- If you want the app to always use an absolute path, set `DATA_DIR` to an absolute path.
- If you prefer the program to fail fast when `DATA_DIR` is missing, I can change the code to return an error instead of falling back — tell me which behavior you prefer.

If you want, I can also add a short `Makefile` or PowerShell script to automate building and running with the correct environment.