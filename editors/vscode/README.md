# Karkain Language Support (VS Code)

Language support for the Karkain programming language: syntax highlighting,
format-on-save, and command wiring for the `karkain` toolchain.

This extension is a **tooling foundation**. Everything it advertises is real
and wired to the actual compiler CLI — nothing is faked:

- Syntax highlighting via a scoped TextMate grammar (`source.karkain`).
- Comment/bracket/folding configuration matching the Karkain lexer.
- `kark check` (structured diagnostics via `--format=json`).
- `kark fmt` (document formatting, optional format-on-save).
- `kark compile` and `kark run` in an integrated terminal.

Language intelligence (completion, hover, goto-definition, semantic tokens) is
provided by the Karkain LSP (`kark lsp` over stdio), started automatically
on activation through `vscode-languageclient`.

## Requirements

- The `karkain` executable (or configure `karkain.compilerPath`).
- `npm install` in this directory (fetches `vscode-languageclient` for the
  language client; without it the shell-out commands still work and
  activation logs one warning).

## Install from source

```
cd editors/vscode
npm install -g @vscode/vsce
vsce package
code --install-extension karkain-0.1.0.vsix
```

## Commands

| Command | Action |
|---------|--------|
| `Karkain: Check File` | Runs `kark check --format=json` and reports diagnostics |
| `Karkain: Compile File` | Runs `kark build` in a terminal |
| `Karkain: Run File`   | Runs `kark run` in a terminal |
| `Karkain: Format Document` | Runs `kark fmt` on the active file |

## Settings

| Setting | Default | Description |
|---------|---------|-------------|
| `karkain.compilerPath` | `karkain` | Path to the compiler executable |
| `karkain.formatOnSave` | `false` | Format `.kark` files on save |

## Limitations

- Diagnostics are reported via the notification channel, not the Problems
  panel, until the LSP integration lands.
- Compiler must be installed on the same machine as VS Code.