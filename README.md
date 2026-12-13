<p align="center"><img src="assets/logo.svg" alt="SAIL geometric sail logo" width="80"></p>

<h1 align="center">SAIL — SRE AI Copilot for Live Incidents Calls</h1>

<p align="center"><sub>AI-powered incident copilot for live production troubleshooting. · macOS · v0.0.1</sub></p>

## Built for the call

I built SAIL for the moment a customer asks, “What is failing?” It keeps the deployed source version, logs, and conversation in one place, so I can test one hypothesis at a time and stay present in the call.

## In v0.0.1

- **Pin the source.** Import a local repository or worktree, fetch refs, pull and rebase a clean imported branch, restore its checkout, or pin a branch, tag, or SHA in a separate managed worktree.
- **Work with Codex.** Use your authenticated CLI through the official App Server. Models are discovered live; chat streams and can be cancelled. Import your own agent instructions or use Generic SRE.
- **Keep incident pages.** Chats are saved as read-only local pages. Find them by title and time, or delete a page from History. Choose the page folder in Settings; deleting its file removes it from the list.
- **Replay the evidence.** Paste an approved timestamped transcript and reveal it segment by segment. Failed prompts can be retried from chat.

**Granola retrieval is disabled** until access can be limited to one approved meeting ID. Manual transcript input works now.

## Run locally

Requires macOS, Xcode Command Line Tools, Go, Node.js/npm, Git, Wails v2, and an authenticated Codex CLI.

```sh
make doctor
make test
make build
open ~/Dustbin/SAIL.app
```

In the app: import a repository in **Repositories**, verify the pinned commit, choose a model in **New Incident**, and add your evidence. Use **Agents** for custom Markdown instructions and **History** for manual replay. Other commands: `make run`, `make dev`, `make clean`, `make release`.

## Architecture

```mermaid
flowchart LR
  UI[React / TypeScript] --> B[Wails / Go]
  B --> C[Codex App Server]
  B --> G[Local Git worktrees]
  B --> S[Local JSON]
  M[Granola MCP] -. restricted gateway pending .-> B
```

## Boundaries

Private profiles, paths, agent copies, and history metadata stay under `~/Library/Application Support/SAIL/`. Incident pages containing prompts, responses, and any attached logs default to `~/Dustbin/SAIL Incidents/`; select another folder in Settings. Deleting a page removes its saved chat and metadata, while managed worktrees and Codex authentication remain separate. Codex receives your message, added logs or files, the current transcript segment, agent instructions, and access to the pinned worktree. Granola receives nothing in v0.0.1. SAIL never runs customer infrastructure commands or pushes Git changes. No telemetry.

SAIL configures read-only Codex sessions in the backend; full command-path isolation is still unverified. The app is ad hoc signed and not notarized. See [SECURITY.md](SECURITY.md). Next: meeting-scoped Granola access, live replay, and signed releases. [Contribute](CONTRIBUTING.md) · [Publishing guide](PUBLISHING.md). No license has been assigned.

## Screenshots

Native macOS app, empty local profile. No incident or meeting data.

| New incident | History and replay |
| :---: | :---: |
| [![New Incident tab](assets/screenshots/new-incident.png)](assets/screenshots/new-incident.png) | [![History tab](assets/screenshots/history.png)](assets/screenshots/history.png) |
| **Repositories** | **Agents** |
| [![Repositories tab](assets/screenshots/repositories.png)](assets/screenshots/repositories.png) | [![Agents tab](assets/screenshots/agents.png)](assets/screenshots/agents.png) |
| **Integrations** | **Settings** |
| [![Integrations tab](assets/screenshots/integrations.png)](assets/screenshots/integrations.png) | [![Settings tab](assets/screenshots/settings.png)](assets/screenshots/settings.png) |
