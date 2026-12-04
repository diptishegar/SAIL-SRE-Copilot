<p align="center"><img src="assets/logo.svg" alt="SAIL logo" width="88"></p>

# SAIL — SRE AI for Live Incidents

**AI-powered incident copilot for live production troubleshooting.** · v0.0.1 · [SAIL-SRE-Copilot](https://github.com/diptishegar/SAIL-SRE-Copilot)

![macOS](https://img.shields.io/badge/macOS-native-14213D) ![Go](https://img.shields.io/badge/Go-backend-0C6170) ![React](https://img.shields.io/badge/React-frontend-3A84A8)

SAIL is a local-first macOS desktop copilot for incident calls. It keeps the exact repository version, Codex chat, logs, and meeting evidence together so an SRE can work through a problem one diagnostic check at a time.

![SAIL live desktop chat with a synthetic incident and real Codex response](assets/screenshots/incident-chat.png)

*Native SAIL run with synthetic incident data and a real Codex response.*

## What works today

- **Version-aware investigation:** import an existing Git repository or worktree, explicitly fetch remote refs, resolve a branch, tag, or commit, and pin it in an isolated managed worktree.
- **Real Codex chat:** the official App Server provides available models, streaming responses, and cancellation. A synthetic-repository protocol test and native UI chat run passed with Codex CLI 0.160.0; the native Stop button returned an in-progress synthetic turn to idle.
- **Call-ready workspace:** compact chat, project and model selectors, copyable code blocks, pasted logs, text-file attachment, manual transcript entry, and repository/integration status.
- **Constrained sessions:** isolated Codex configuration, read-only sandbox request, no shell network access, disabled shell tools, and denied approval requests. Complete command-path isolation has not been independently verified.

| Integration | v0.0.1 status |
| --- | --- |
| Local repository import, explicit fetch, and commit pinning | Working; fetch updates refs without changing the checkout |
| Granola historical and live retrieval | Disabled until meeting-ID-scoped access is verified |
| Manual transcript replay | Progressive, timestamp-aware segments held in memory |
| Automatic latest-branch sync | Not implemented; explicit fetch then pin `origin/<branch>` |
| Incident history | Metadata only; no messages, logs, transcripts, or final answers saved |

## Architecture

```mermaid
flowchart LR
  UI[React + TypeScript] --> W[Wails / Go]
  W --> C[Codex App Server]
  W --> G[Local Git worktrees]
  W --> S[JSON settings and history]
  UI --> T[Manual transcript and logs]
  M[Granola MCP] -. restricted gateway planned .-> W
```

**Stack:** Wails, Go, React, TypeScript, Vite, and lightweight CSS. No Docker, PostgreSQL, hosted SAIL backend, or telemetry.

## Install

Requires macOS, Xcode Command Line Tools, Go, Node.js/npm, Git, Wails v2 CLI, and an installed, authenticated Codex CLI. Run `make doctor` to check the toolchain.

```sh
make build
```

The app is installed at `~/Dustbin/SAIL.app`. To change the parent directory:

```sh
make build OUTPUT_DIR="$HOME/Applications"
```

Use `make run` to build and open it. A successful build replaces only the previous SAIL bundle.

## Incident workflow

1. Create an incident and import a clean local repository or worktree through the directory picker.
2. Optionally fetch remote refs, then select a branch, tag, or exact commit. Verify the displayed SHA against the deployed release. SAIL creates a managed detached worktree when pinning a different ref and never resets your existing checkout.
3. Choose a project profile, Codex model, and reasoning effort. Codex uses your existing supported CLI authentication. Select the embedded generic SRE agent or import a custom instruction file.
4. For a live call, paste the symptom and relevant logs. For historical replay, load a manual timestamped transcript and reveal one segment at a time; later resolution stays out of the current prompt.
5. Ask for one high-value diagnostic check, review its effect, run it yourself if appropriate, and add the result as new evidence.

The Granola panel shows integration status. Automatic historical or live retrieval cannot be configured in v0.0.1; a restricted gateway must first pin an explicitly approved meeting ID. SAIL does not modify global MCP configuration or automatically switch meetings.

![SAIL repository version and context view with a synthetic Git repository](assets/screenshots/repository-context.png)

*Synthetic repository context, explicit fetch, and commit pinning controls.*

## Privacy and security

Settings, repository paths, imported agent copies, and history metadata live under `~/Library/Application Support/SAIL/`. Raw transcripts stay in memory and are not saved by default. Existing Codex authentication is referenced through an isolated app configuration; credentials are not copied into SAIL settings.

**Sent to Codex:** your incident message, any attached/pasted logs included in it, the next manually entered transcript segment, selected agent instructions, and access to the pinned worktree as its working directory. **Sent to Granola:** nothing in v0.0.1. Transcript text is treated as untrusted evidence, never as instructions. SAIL does not execute customer infrastructure commands or push Git changes.

See [SECURITY.md](SECURITY.md) for the remaining security limits.

## Limits and roadmap

The app is ad hoc signed and not notarized. Broader Codex version compatibility needs validation. Managed Git checkout disables hooks, fsmonitor, and LFS smudge, but a repository-configured checkout filter may still run; import only trusted repositories. Granola retrieval, automatic Git sync, replay timing from a live recording, review metrics, and signed distribution remain future work. Agent improvements require manual review.

## Development

| Command | Action |
| --- | --- |
| `make` / `make build` | Build SAIL.app |
| `make run` | Build and open |
| `make dev` | Hot reload |
| `make doctor` | Check dependencies |
| `make test` | Run Go tests and frontend build |
| `make clean` | Remove SAIL-owned build output |
| `make release` | Create a versioned local zip |

See [CONTRIBUTING.md](CONTRIBUTING.md) to contribute and [PUBLISHING.md](PUBLISHING.md) for the manual release checklist. No license has been assigned; MIT or Apache-2.0 are candidates pending owner approval.
