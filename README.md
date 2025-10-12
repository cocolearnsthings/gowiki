# GoWiki

GoWiki is a simple wiki application written in Go. It demonstrates basic file handling, HTTP server setup, and template rendering in Go.

## Prerequisites
- [Go](https://golang.org/dl/) (version 1.16 or higher recommended)

## Project Structure
- `main.go`: Entry point for the application.
- `wiki/page.go`: Wiki page logic and data structures.
- `helloworld/hello.go`: Example Hello World code for learning purposes
- `TestPage.txt`: Sample wiki page data.
- `gowiki.exe`: Compiled executable (Windows).

## How to Compile

1. Open a terminal and navigate to the project directory:
   ```powershell
   cd C:\Users\Shazza\work\gowiki
   ```
2. Build the executable:
   ```powershell
   go build -o gowiki.exe
   ```
   This will create `gowiki.exe` in the project directory. (-o specifies the name for the compiled executable)

## How to Run

1. Run the compiled executable:
   ```powershell
   .\gowiki.exe
   ```
   Or, run directly with Go:
   ```powershell
   go run main.go
   go run hello/hello.go
   ```