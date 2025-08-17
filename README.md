# GoGitLocalStats

A simple Go CLI tool to **track your local Git activity across repositories**.
It scans folders for Git repositories, stores their paths in a config file, and generates a **GitHub-like contributions heatmap** for a given email.

---

## ✨ Features

* 🔍 Recursively scans folders for Git repositories.
* 📝 Maintains a list of repositories in `~/.gogitlocalstat`.
* 🔄 Replace or update repo paths if they move.
* 📊 Generate a 6-month commit heatmap by email (like GitHub contributions).
* ⚡ Lightweight and runs entirely locally.

---

## 🚀 Installation

Clone the repo and build:

```bash
git clone https://github.com/254binaryninja/git-visualizer.git
cd git-visualizer
go build -o git-visualizer
```

## ⚙️ Usage

### Add a folder of repositories

Scans a folder recursively for Git repositories and saves them to `~/.gogitlocalstats`.

```bash
git-visualizer -add "C:\Users\HomePC\Projects"
```

---

### Replace a repo path

If you’ve moved a repository, replace the old path with a new one.
On Windows, use `;` as the separator:

```bash
git-visualizer -replace "C:\old\repo;C:\new\repo"
```

---

### Show commit stats for an email

```bash
git-visualizer -email "your@email.com"
```

This will print a 6-month contribution heatmap grouped by day, similar to GitHub’s graph.

---

## 🗂️ Config file

All repository paths are stored in:

* **Linux/macOS**: `~/.gogitlocalstat`
* **Windows**: `%HOMEPATH%\.gogitlocalstat`

You can manually edit this file if needed.

---

## 📦 Dependencies

* [go-git](https://pkg.go.dev/gopkg.in/src-d/go-git.v4) — pure Go Git implementation.

---

## 🛠 Development

Run directly with Go:

```bash
go run . -add "./my-folder"
go run . -email "me@example.com"
```

Clean build:

```bash
go fmt ./...
go build
```

---

## ✅ TODO / Improvements

* Add validation to `replaceFilePath` so old paths must exist before replacing.
* Support custom config file location via flag.
* Add unit tests.
* Improve color output for Windows terminals.

---

## 📄 License

MIT — feel free to use, modify, and share.

---

Would you like me to also add **examples of the actual heatmap output** (with the colored cells) into the README, or keep it clean and text-only?
