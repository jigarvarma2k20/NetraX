# NetraX

![License](https://img.shields.io/badge/license-GPLv3-blue.svg)
![Build](https://img.shields.io/badge/build-Go-00ADD8.svg)
![Language](https://img.shields.io/badge/language-Go-00ADD8.svg)
![Frontend](https://img.shields.io/badge/frontend-Fyne-00ADD8.svg)
![Architecture](https://img.shields.io/badge/architecture-AI_Powered-8A2BE2.svg)
![Status](https://img.shields.io/badge/status-active-success.svg)


## About

**NetraX** is a professional-grade HTTP traffic interception and security analysis toolkit.  
Built with **Fyne** and powered by a highly concurrent **Go** backend, it delivers a deeply interactive native desktop experience for developers and security researchers. 

NetraX distinguishes itself by deeply integrating Model Context Protocol (MCP) and an embedded **Cybersecurity AI Agent**, enabling unparalleled traffic analysis, payload debugging, and automated threat hunting.


## Key Features

### NetraX AI Assistant
Your dedicated cybersecurity copilot integrated directly into the proxy layout:
- **Intelligent Debugging**: Ask the AI to identify anomalies or explain payloads dynamically based on live proxy traffic.
- **Provider Agnostic**: Connects seamlessly with standard **OpenAI (ChatGPT)**, **Google (Gemini)**, **Ollama (Local/Cloud)**, or raw Custom Endpoints inside the native UI dropdown.
- **AutoPilot Mode**: Activate an autonomous agent loop that monitors, evaluates, and intercepts your live traffic invisibly in the background.
- **Export Engine**: Generate comprehensive, highly formatted PDF reports directly from the AI chat.

### Core Proxy Modules
- **History**: Capture, query, and inspect headers, cookies, and bodies with rich syntax highlighting.
- **Interceptor**: Halt traffic on the wire! Pause, modify, and drop requests or responses dynamically.
- **Repeater**: Craft custom requests or replay captured ones to test vulnerabilities incredibly fast.
- **Comparer**: Visually differentiate responses. Great for bypass testing!
- **Decoder**: Natively translate Base64, URL Encodings, Hex, and binary schemas.

### Deep System Integration
- **Model Context Protocol (MCP)**: Native backend tooling allowing the LLM to run system-level shell commands, query proxy states, read raw bytes, or write reports directly.
- **Lightweight Architecture**: A low-overhead native Fyne (Go) frontend glued instantly to Go routines with zero heavy Electron/WebView bloat.


## Architecture

- **Backend:** Go (High Performance, Extensible Interfaces)
- **Frontend:** Fyne (Native Go Desktop UI)
- **Database:** SQLite (Ephemeral & Persistent tracking)

### Project Structure

- `main.go` — application bootstrap; wires the service layer to the UI
- `internal/app` — application service layer, AI bindings, event bus
- `internal/ui` — Fyne UI package: pages, shared widgets, theme, dialogs
- `internal/adapters` — proxy and SQLite adapters
- `internal/core` — domain models and port interfaces
- `internal/mcp` — Model Context Protocol server


## Screenshots

| Screenshot 1 | Screenshot 2 |
| ------------ | ------------ |
| ![Screenshot 1](preview/0.png) | ![Screenshot 2](preview/1.png) |

| Screenshot 3 | Screenshot 4 |
| ------------ | ------------ |
| ![Screenshot 3](preview/2.png) | ![Screenshot 4](preview/3.png) |

| Screenshot 5 | Screenshot 6 |
| ------------ | ------------ |
| ![Screenshot 5](preview/4.png) | ![Screenshot 6](preview/5.png) |


## Setup & Running

Prebuilt binaries are available on the [Releases](https://github.com/jigarvarma2k20/NetraX/releases) page.

Steps:
1. Go to the releases page  
2. Download the binary for your platform (Windows / Linux / macOS)  
3. Extract (if needed)  
4. Run the executable  

No additional setup is required.

## Build from Source

### Prerequisites

- [Go](https://golang.org/doc/install) (1.25+)  
- A C compiler and the native graphics toolchain required by Fyne  
  - macOS: Xcode Command Line Tools  
  - Linux: `gcc`, `libgl1-mesa-dev`, `xorg-dev`  
  - Windows: TDM-GCC or MSYS2  

### Development
Run the native Fyne application directly:
```bash
go run .
```
*Note: NetraX acts as a MITM proxy. When you run it for the first time, you may need to export and trust its generated CA Certificate in your browser/OS to intercept HTTPS traffic successfully.*

### Production Build
Compile a highly optimized, statically linked, standalone native OS binary.
```bash
go build -o netrax .
```
Cross-compilation requires the target platform's CGO toolchain:
```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=1 go build -o netrax.exe .
GOOS=linux GOARCH=amd64 CGO_ENABLED=1 go build -o netrax .
```
The final binary will be generated in the current directory (or `build/bin/` if you move it there).

## License

This project is licensed under the GNU General Public License v3.  
See the `LICENSE` file for the full license text.


## Third Party Licenses

This project includes third-party components.  
See the `THIRD_PARTY_LICENSES` file for details.


## Acknowledgements

- [goproxy](https://github.com/elazarl/goproxy) by Elazar Leibovich  
- The open-source community and contributors whose work made this project possible  


## Disclaimer

This project is intended for educational use and authorized security testing only.

By using NetraX, you agree that:
- You will only use it on systems you own or have explicit permission to test  
- You are responsible for complying with all applicable laws and regulations  
- The authors and contributors are not responsible for any misuse, damage, or legal consequences resulting from its use  

Use responsibly.