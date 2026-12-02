# Linux Configuration Ecosystem Architecture

> Grounded research summary for Configura's Universal Configuration Intelligence Engine.

## 1. Configuration Format Families

Linux networking, infrastructure, security, and system-administration software primarily use seven structural configuration families:

1. **Block/Brace DSLs (C-like / Nginx-style)**
   - Examples: `nginx`, `bind9` (`named.conf`), `nftables`, `caddy` (`Caddyfile`), `dovecot`.
   - Characteristics: Nested `{ ... }` blocks, semicolon or newline terminators, context-sensitive directive scoping (`http` -> `server` -> `location`, `options` / `zone`, `table` -> `chain`).
2. **INI / Keyfile / Unit Formats**
   - Examples: `systemd` (`.service`, `.timer`, `.socket`, `.network`), `wireguard` (`wg-quick`), `NetworkManager` (`NetworkManager.conf`, `.nmconnection`), `php.ini`, `fail2ban`.
   - Characteristics: `[Section]` headers followed by `Key=Value` or `Key = Value` pairs; strict permission requirements in security-sensitive daemons (e.g., NetworkManager `0600` root-owned keyfiles).
3. **YAML (Schema-driven)**
   - Examples: `docker-compose` (`compose.yaml`), `ansible` playbooks, `netplan` (`/etc/netplan/*.yaml`), `kubernetes` manifests, `traefik`.
   - Characteristics: Indentation-sensitive (spaces only, tabs forbidden), often backed by JSON Schema Store or Compose/Ansible specifications.
4. **Colon-Indented / Hierarchical Attribute Formats**
   - Examples: `unbound` (`unbound.conf`), `chrony`, `rsyslog` (legacy/RainerScript).
   - Characteristics: `section:` headers (`server:`, `forward-zone:`, `stub-zone:`) with `attribute: value` entries.
5. **Key-Value / Space-Separated Directive Streams**
   - Examples: `openssh` (`sshd_config`, `ssh_config` with `Match` blocks), `openvpn` (`server.conf`/`client.conf`), `postfix` (`main.cf` with `$var` expansion), `postgresql.conf`, `haproxy` (sectioned `global`, `defaults`, `frontend`, `backend`, `listen`).
   - Characteristics: Order-dependent or section-scoped directives, often paired with dedicated validation/dumping tools (`sshd -t`, `postconf -n`, `haproxy -c -f`).
6. **Table/Columnar & CLI-Restore Formats**
   - Examples: `pg_hba.conf` (first-match-wins columnar rules), `iptables-restore` (`*table`, `:CHAIN POLICY`, `-A ...`, `COMMIT`), `/etc/fstab`, `/etc/hosts`, `sudoers`.
   - Characteristics: Line-by-line positional fields or atomic commit blocks.
7. **HCL (HashiCorp Configuration Language)**
   - Examples: `terraform` (`.tf`, `.tfvars`), OpenTofu (`.tofu`), Vault, Consul, Nomad.
   - Characteristics: `block_type "label" { argument = expression }` with typed variables, providers, and offline `terraform validate`.

## 2. Offline-First Intelligence Principles

- **Zero Runtime Network Dependency**: Editing, completion, static diagnostics, and quick fixes operate purely from embedded YAML knowledge packs (`internal/configura/intelligence/data/*.yaml`) and local system documentation (`/usr/share/doc`, `/usr/share/man`).
- **Safe Read-Only Local Validation**: External validators (`nginx -t`, `named-checkconf -z`, `unbound-checkconf`, `sshd -t`, `haproxy -c`, `iptables-restore -t`, `terraform validate`, `ansible-lint`, `caddy validate`, `fail2ban-client -t`) are invoked strictly on explicit user request (`:validate`), never automatically on keystroke, without `sudo` or shell interpolation.
- **Honest Maturity Levels**: Packs declare explicit maturity (`first-class`, `profile-only`, `planned`) and provenance URLs rather than claiming universal coverage.
