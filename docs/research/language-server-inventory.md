# Language Server & Schema Ecosystem Inventory

Reference inventory of external Language Server Protocol (LSP) implementations and schema registries for configuration languages.

| Target | Tool / Server | Maintainer / Ecosystem | Key Capabilities |
|---|---|---|---|
| YAML | `yaml-language-server` | Red Hat | Validation, completion, hover, JSON Schema Store binding |
| TOML | `taplo` / `taplo-lsp` | Rust / Taplo | Formatting, linting, Schema Store validation |
| TOML | `tombi` | Tombi (Rust) | Fast formatting, linting, Schema Store mapping |
| HCL | `hcl-language-server` | HashiCorp | Raw HCL syntax completion and diagnostics |
| Terraform | `terraform-ls` | HashiCorp | `.tf`/`.tfvars` module inspection, completion, `validate` |
| Ansible | `ansible-language-server` | Red Hat | Playbook/role completion, `ansible-lint` & `yamllint` sync |
| NGINX | `nginx-language-server` | `pappasam` (Python) | Directive completion and hover docs |
| systemd | `systemd-language-server` / `systemd-lsp` | Community (Python / Rust) | Man-page hover docs, unit directive completion |
| Schema Catalog | `schemastore.org` | Open Source | Canonical JSON Schemas for Compose, Netplan, CI/CD, etc. |

## Configura Integration Strategy

Configura does **not** require external Node/Python/Rust LSP daemons to be installed for core editing. Instead:
1. Embedded declarative YAML knowledge packs provide instant offline completion, hover/inspector metadata, relationship extraction, and version/deprecation diagnostics.
2. External CLI validators (`named-checkconf`, `unbound-checkconf`, `sshd -t`, `nginx -t`, `terraform validate`, etc.) are integrated via `ExecRunner` when installed locally.
