# qualtrics-cli

Go/Cobra CLI for the Qualtrics v3 REST API (Survey Platform and XM Directory) and offline Markdown-to-QSF survey compilation.

- Run `mise run gate` before every push (`hk.pkl` enforces this on `pre-push`).
- Keep this single root `AGENTS.md`; never add `CLAUDE.md`, `GEMINI.md`, `.cursorrules`, `.windsurfrules`, or `.clinerules`.
- Standards baseline: `thedavidweng/home` (`docs/standards.md`).
- Local adapters and glossary: [contracts](docs/agents/contracts.md) · [architecture](docs/agents/architecture.md) · [testing](docs/agents/testing.md) · [engineering](docs/agents/engineering.md) · [glossary](GLOSSARY.md).
- Skills (reference only; install project-level via `npx skills add <pkg> -a codex`): `mattpocock/skills` (engineering/review), `emilkowalski/skills` (design/UI/motion), `thedavidweng/skills` (maintenance).
