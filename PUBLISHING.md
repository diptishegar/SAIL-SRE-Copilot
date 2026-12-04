# Publishing SAIL v0.0.1

This is a **manual** checklist for a local checkout and the intended personal remote `https://github.com/diptishegar/SAIL-SRE-Copilot.git`. No Git commit, repository creation, or push is performed by the app. Do not add a license until the owner approves one.

## 1. Check and scan the source

Run each command on one line:

```sh
cd ~/SAIL-SRE-Copilot
```

```sh
make test
```

```sh
make build
```

```sh
gitleaks dir .
```

Review `assets/screenshots/` with synthetic data only. Confirm that the tree has no credentials, private paths, imported agents, customer details, logs, or real transcripts.

## 2. Initialize and inspect Git

Run `git init -b main` only if this is a new, uninitialized checkout. The prepared local checkout is already initialized.

```sh
git init -b main
```

```sh
git add .
```

```sh
git status --short
```

```sh
git diff --cached --check
```

```sh
git diff --cached --name-only
```

```sh
git diff --cached
```

Review every staged file. Fix any private content and repeat the scan before committing.

## 3. Commit and scan all history

```sh
git commit -m "SAIL v0.0.1"
```

```sh
git log --oneline --all --decorate
```

```sh
gitleaks git .
```

If a secret appears in history, stop and remove it from history before publishing; deleting it in a later commit is insufficient.

## 4. Set the personal remote and push

Use the target GitHub repository without initializing a separate README. Keep the reviewed local README, then add the exact remote and verify it:

```sh
git remote add origin https://github.com/diptishegar/SAIL-SRE-Copilot.git
```

```sh
git remote -v
```

Push only after the local tree, commit history, license decision, and remote have been reviewed:

```sh
git push -u origin main
```

Finally, review the public repository, Actions result, README rendering, and release artifact before sharing.
