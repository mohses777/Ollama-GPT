# Ollama GPT

A private, ChatGPT-style assistant that runs on your own computer. Chat with a
local model without sending your conversations to an external AI provider.
Document questions with page citations are planned next; see [PRD.md](PRD.md)
for the requirements, design and delivery plan.

**Status: the chat interface and backend work. Document questions are not built yet.**

## Requirements

- Windows 11
- Go 1.26+ (to build from source)
- [Ollama](https://ollama.com) with a chat model: `ollama pull qwen3:4b`
- Node.js 24+ (from Stage 2, for the interface)

A C compiler is **not** needed.

## Run everything

```powershell
npm run install:all
npm run dev
```

This starts the backend and the interface together. Open <http://127.0.0.1:3000>. The interface needs Ollama running with the model installed before it can answer. To run them separately, use `npm run dev:server` and `npm run dev:web`.

The backend listens on `http://127.0.0.1:8080` and stores data in
`%LOCALAPPDATA%\OllamaGPT`. Check it at <http://127.0.0.1:8080/api/health>.

| Variable | Default |
|---|---|
| `WORKSPACE_ADDR` | `127.0.0.1:8080` |
| `WORKSPACE_DATA_DIR` | `%LOCALAPPDATA%\OllamaGPT` |
| `WORKSPACE_OLLAMA_URL` | `http://127.0.0.1:11434` |
| `WORKSPACE_MODEL` | `qwen3:4b` |

The server refuses to start if the listen address or the Ollama address is not
on your own computer.

## Test

```powershell
cd apps/server
go test ./...
```

## Privacy

- Nothing is sent anywhere except to Ollama on this computer.
- Cloud-hosted Ollama models are refused.
- Other websites cannot use the API through your browser.
- Conversations are **not encrypted** by the app. Use Windows disk encryption
  (BitLocker) if the laptop could be lost.
- Do not keep the data folder inside OneDrive. The server warns if you do.

## Licence

[MIT](LICENSE)
