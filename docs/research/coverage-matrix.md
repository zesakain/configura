# Intelligence Coverage Matrix

Honest tracking of Configura's configuration intelligence maturity across software targets.

## Maturity Definitions

- **First-Class (`first-class`)**: Dedicated `profile.Profile`, embedded `SoftwareKnowledge` YAML pack with contexts, types, defaults, version/deprecation metadata, validator spec, and fixture tests.
- **Profile-Only (`profile-only`)**: Profile detection, syntax highlighting, and basic completion keywords; full intelligence pack planned.
- **Planned (`planned`)**: Researched in inventory; awaiting knowledge pack authoring.

## Current Matrix

| Software | Category | Maturity | Validator | Pack File |
|---|---|---|---|---|
| `nginx` | Web / Proxy | `first-class` | `nginx -t` | `data/nginx.yaml` |
| `haproxy` | Load Balancer | `first-class` | `haproxy -c -f` | `data/haproxy.yaml` |
| `nftables` | Firewall | `first-class` | `nft -c -f` | `data/nftables.yaml` |
| `openssh` | Security / SSH | `first-class` | `sshd -t -f` | `data/openssh.yaml` |
| `systemd` | Init / Services | `first-class` | `systemd-analyze verify` | `data/systemd.yaml` |
| `wireguard` | VPN | `first-class` | `wg-quick strip` | `data/wireguard.yaml` |
| `bind9` | DNS | `first-class` | `named-checkconf -z` | `data/bind9.yaml` |
| `unbound` | DNS | `first-class` | `unbound-checkconf` | `data/unbound.yaml` |
| `openvpn` | VPN | `first-class` | `openvpn --test-crypto` / parse | `data/openvpn.yaml` |
| `iptables` | Firewall | `first-class` | `iptables-restore -t` | `data/iptables.yaml` |
| `docker-compose` | Containers | `first-class` | `docker compose config` | `data/docker-compose.yaml` |
| `networkmanager` | Networking | `first-class` | `nmcli` | `data/networkmanager.yaml` |
| `postgresql` | Database | `first-class` | `postgres` / `pg_isready` | `data/postgresql.yaml` |
| `ansible` | Automation / IaC | `first-class` | `ansible-lint` | `data/ansible.yaml` |
| `terraform` | IaC | `first-class` | `terraform validate` | `data/terraform.yaml` |
| `ifupdown` | Networking | `profile-only` | `ifup --no-act` | — |
| `sysctl` | Kernel | `profile-only` | `sysctl -p` | — |
| `openssl` | PKI / TLS | `profile-only` | `openssl` | — |
| `roundcube` | Webmail | `profile-only` | `php -l` | — |
| `postfix` | Mail | `planned` | `postfix check` | — |
| `dovecot` | Mail | `planned` | `doveconf -n` | — |
| `caddy` | Web / Proxy | `planned` | `caddy validate` | — |
| `frr` | Routing | `planned` | `vtysh -m -f` | — |
| `fail2ban` | Security | `planned` | `fail2ban-client -t` | — |
