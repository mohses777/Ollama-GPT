# Ollama GPT

A private, ChatGPT-style assistant that runs on your own computer. Chat with a
local model without sending your conversations to an external AI provider.
Attach files and ask questions about them, with numbered citations.

**Status: chat, file attachments, settings and the canvas work.**

## Features

- Streaming chat with a local Ollama model, with Stop and a one-answer-at-a-time queue.
- Chat history in the sidebar: search, rename and delete (with a confirmation).
- Model chip in the composer to switch between installed models. Cloud models are refused.
- Reasoning models (such as `qwen3`) show their thinking in a collapsible block above the answer.
  These models always think, so it cannot be turned off.
- Canvas: open any code block in a side panel to copy, download, edit or preview it.
  HTML and SVG previews run in a sandbox with no network access.
- Attach files (the Attach button, or drag them onto the composer): PDF, Word (`.docx`) and text, code, CSV,
  JSON or Markdown files, up to 90 MB each (200 MB for CSV and TSV). Large CSV and TSV files get a summary of every row; SEG-Y seismic files (`.sgy`, up to 2 GB) are summarized from their headers and a spread of traces, without loading the whole file. Long files are split into passages and searched with
  `nomic-embed-text`; the best passages are given to the model and shown as numbered sources under the answer.
  Without `nomic-embed-text`, a simpler keyword search is used. Only the extracted text is stored, not the file.
  Scanned PDFs (no text layer) and images are not supported yet.
- Settings: light, dark or system theme, model choice, data folder and size, and delete all conversations.

## Requirements

- Windows 11
- Go 1.26+ (to build from source)
- [Ollama](https://ollama.com) with a chat model: `ollama pull qwen3:4b`
- Node.js 24+ (for the interface)
- For file questions on long documents: `ollama pull nomic-embed-text`

A C compiler is **not** needed.

## Run everything

```powershell
npm run install:all
npm run dev
```

This starts the backend and the interface together. Open <http://127.0.0.1:3000>. The interface needs Ollama running with the model installed before it can answer. To run them separately, use `npm run dev:server` and `npm run dev:web`.

The backend listens on `http://127.0.0.1:8080` and stores data in
`%LOCALAPPDATA%\OllamaGPT`. Check it at <http://127.0.0.1:8080/api/health>.
After pulling new code, stop `npm run dev` and start it again so the backend reloads.

| Variable | Default |
|---|---|
| `WORKSPACE_ADDR` | `127.0.0.1:8080` |
| `WORKSPACE_DATA_DIR` | `%LOCALAPPDATA%\OllamaGPT` |
| `WORKSPACE_OLLAMA_URL` | `http://127.0.0.1:11434` |
| `WORKSPACE_MODEL` | `qwen3:4b` |

The server refuses to start if the listen address or the Ollama address is not
on your own computer.

## Windows app (one file to share)

```powershell
npm run build:exe
```

`npm run desktop` does the same and then opens the app. This builds the web app, bundles it into the Go program and writes `release\OllamaGPT.exe` (about 27 MB) and a zip
of it. Send someone the zip. They unzip it and double-click `OllamaGPT.exe`: it opens its own window (Edge
WebView2, already part of Windows 11) and stores everything in `%LOCALAPPDATA%\OllamaGPT`. They still need
[Ollama](https://ollama.com) installed with a model (`ollama pull qwen3:4b`). Closing the window stops the app.

- Windows shows an "unrecognized app" warning until the exe is code-signed: choose **More info**, then **Run anyway**.
- If the usual port 8080 is busy, the app picks a free one on its own. Only one copy can run at a time.
- A log is written to the data folder (`%LOCALAPPDATA%\OllamaGPT`) as `app.log`.

## Test

```powershell
cd apps/server
go test ./...
cd ../web
npx tsc -b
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
