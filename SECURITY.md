# Security policy

SAIL handles sensitive operational context. Its trust boundaries are the local app, Codex, Git worktrees, and meeting transcripts.

## Report a vulnerability

Do not post exploit details or real incident data in a public issue. Contact the maintainer privately through the contact method on their GitHub profile. Include the affected version and reproduction steps with synthetic data.

## Security model

- The operator selects a repository and exact commit. Existing worktrees must not be reset or overwritten.
- Transcript and model content are untrusted input. Backend approvals are denied, but complete command-path isolation has not been independently verified.
- Incident sessions are read-only. Customer infrastructure commands are suggestions for manual review, never automatic actions.
- Codex starts with isolated app configuration, without inherited global MCP servers. Standard shell tools are disabled. Turns request read-only sandboxing and no shell network access; backend approval requests are denied.
- Managed Git worktree checkout disables hooks, fsmonitor, and LFS smudge. Repository-configured checkout filters may still run; import only trusted repositories.
- Granola retrieval must be scoped to an explicitly approved meeting ID before automatic access is enabled. Unrestricted MCP access must not be exposed to the model.
- Authentication tokens remain in existing secure stores. Local JSON settings contain preferences and references, not credentials.
- User-specific settings and history metadata belong under `~/Library/Application Support/SAIL/`. Read-only incident pages default to `~/Dustbin/SAIL Incidents/` and contain prompts, responses, and attached logs. The folder can be changed in Settings. Delete a page in History or remove its JSON file to hide it from the list. An explicitly added transcript may also appear in a saved prompt.

The initial build has incomplete integration hardening. Review [README.md](README.md) before using customer material.
