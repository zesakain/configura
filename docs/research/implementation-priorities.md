# Implementation Priorities

Phased roadmap for Configura's Universal Configuration Intelligence Engine.

## Phase 1 (Completed): Core Schema & Initial 5 Packs
- `SoftwareKnowledge` YAML schema, `DefaultCatalog`, `ExecRunner` validation, relationship extraction, `:validate`, `:intel`/`:coverage`, `:relations`.
- Packs: `nginx`, `nftables`, `openssh`, `systemd`, `haproxy`.

## Phase 2 (Current): Research Reports + 10 Additional First-Class Packs + Version/Context Intelligence
- Add 10 verified YAML knowledge packs: `wireguard`, `bind9`, `unbound`, `openvpn`, `iptables`, `docker-compose`, `networkmanager`, `postgresql`, `ansible`, `terraform`.
- Add version-range evaluation (`introduced_in`, `removed_in`, `deprecated`), target-version override, and context-filtered `KnowledgeProvider` completion.
- Add `internal/configura/system/` for read-only cross-distro package, PATH, and validator discovery.
- Add `:knowledge` command suite (`status`, `search`, `inspect`, `sources`, `verify`, `coverage`).

## Phase 3 (Next): Mail, Dynamic Routing & Modern Web/Security Packs
- Add first-class packs for `postfix`, `dovecot`, `frr`, `netplan`, `systemd-networkd`, `caddy`, `fail2ban`.
- Deepen `pg_hba.conf` and `iptables-restore` columnar rule diagnostics and safe quick fixes.
