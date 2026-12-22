# Contributing to Compose Gen

Thank you for contributing to **Compose Gen**! Before opening an issue or pull request, please follow the guidelines below.

---

## Branching & Pull Request Policy

> **All pull requests must target the `development` branch — do not open PRs directly against `master`.**

1. **Fork** the repository (or create a branch if you have write access).
2. **Branch off `development`**, not `master`:
   ```bash
   git checkout development
   git pull origin development
   git checkout -b feature/<short-description>
   ```
   Suggested prefixes:
   - `feature/` — new service templates or CLI/TUI features
   - `bug/` or `fix/` — bug fixes
   - `enhancement/` — improvements to existing templates or UX
   - `docs/` — documentation updates only
3. **Commit** your changes with clear, descriptive commit messages (e.g., `feat: add foo service template`, `fix: handle missing config file`).
4. **Open your Pull Request targeting `development`** as the base branch.
5. In your PR description, include:
   - What changed and why (link the related issue, e.g., `Fixes #27`).
   - How you tested it (and clearly note if Docker wasn't available in your environment).

---

## Local Development Setup

### Prerequisites
- Go `1.24+`
- Docker & Docker Compose (recommended for testing container startup)

### Common Commands
```bash
# Run tests
go test -v ./...

# Static checks
go vet ./...

# Build binary
go build -o compose-gen.exe main.go   # Windows
go build -o compose-gen main.go       # macOS / Linux
```

---

## Adding or Updating a Service Template

1. Add your service YAML file under `templates/<service-key>.yml` following the existing schema (`name`, `services`, optional `volumes`).
2. If the service needs starter config or app files:
   - Place them under `templates/configs/` (automatically embedded via `//go:embed templates/*.yml templates/configs/*` in `main.go`).
   - **Never overwrite existing user files** when scaffolding — check with `os.Stat` or prompt first.
   - Add scaffolding in both `tui/generator.go` and `main.go` (`--plain` mode).
   - Add any preview paths to `extraFiles` in `tui/generator.go`'s `LoadServices`.
3. Add or update tests (see `frontend_test.go` as an example) covering template loading, inspector metadata, and generated `docker-compose.yml` output.
4. Update `README.md` and `CHANGELOG.md` (under `## Unreleased`) when appropriate.

---

## Pull Request Checklist

- [ ] Branch is created from `development`.
- [ ] PR base branch is set to **`development`** (not `master`).
- [ ] `go test ./...` passes.
- [ ] `go vet ./...` passes.
- [ ] `go build` succeeds.
- [ ] Existing user files are never overwritten by scaffolding.
- [ ] `README.md` / `CHANGELOG.md` updated if needed.
- [ ] Testing steps (including whether Docker was tested) are noted in the PR description.
