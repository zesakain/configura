# Grammar & Parser Inventory

Inventory of existing syntax grammars, Tree-sitter repositories, and Augeas lenses relevant to Linux configuration formats.

## 1. Tree-sitter Grammars (Reference Ecosystem)

| Format | Repository | Notes |
|---|---|---|
| `nginx` | `opa-oz/tree-sitter-nginx` | Parses contexts, directives, blocks, and `$variables` |
| `hcl` / `terraform` | `tree-sitter-grammars/tree-sitter-hcl` | Covers `.tf`, `.tfvars`, `.tofu`, and raw HCL |
| `yaml` | `tree-sitter-grammars/tree-sitter-yaml` | YAML 1.2 compliant |
| `toml` | `tree-sitter-grammars/tree-sitter-toml` | TOML 1.0.0 compliant |
| `ini` / `systemd` | `justinmk/tree-sitter-ini` | Used with systemd-specific highlight queries in modern editors |
| `dockerfile` | `camdencheek/tree-sitter-dockerfile` | Parses instructions, arguments, and line continuations |

## 2. Augeas Stock Lenses (Structural Reference)

Augeas (`augeas.net`, `/usr/share/augeas/lenses/dist/`) provides bidirectional tree-mapping lenses for classic Linux config files:
- `/etc/hosts`, `/etc/fstab`, `/etc/passwd`, `/etc/group`, `/etc/sudoers`
- `/etc/ssh/sshd_config`, `/etc/ssh/ssh_config`
- `/etc/postfix/main.cf`, `/etc/dovecot/dovecot.conf`
- `/etc/sysctl.conf`, `/etc/logrotate.conf`, `/etc/rsyslog.conf`

## 3. Configura Native Highlighting & Parser Architecture

Configura reuses Micro's regex-state highlighter (`pkg/highlight/`) paired with profile resolution (`internal/configura/profile/`), docs code-block parsing (`internal/configura/docs/parser.go`), and declarative intelligence packs (`internal/configura/intelligence/`). No separate CGo/Tree-sitter runtime is required for terminal portability.
