# Software Inventory

Catalog of networking, DNS, mail, sysadmin, container/IaC, database, and security software targets for Configura.

| ID | Software | Category | Primary Config Files | Format Family | Official Validator / Tool |
|---|---|---|---|---|---|
| `nginx` | NGINX | Web / Reverse Proxy | `/etc/nginx/nginx.conf`, `conf.d/*.conf` | Brace DSL | `nginx -t` |
| `haproxy` | HAProxy | Load Balancer | `/etc/haproxy/haproxy.cfg` | Sectioned KV | `haproxy -c -f` |
| `caddy` | Caddy | Web / Reverse Proxy | `/etc/caddy/Caddyfile` | Block DSL | `caddy validate --config` |
| `nftables` | nftables | Firewall / Packet Filter | `/etc/nftables.conf` | Brace DSL | `nft -c -f` |
| `iptables` | iptables / ip6tables | Firewall | `/etc/iptables/rules.v4` | Restore Stream | `iptables-restore -t` |
| `wireguard` | WireGuard (`wg-quick`) | VPN | `/etc/wireguard/wg0.conf` | INI | `wg-quick strip` / `wg` |
| `openvpn` | OpenVPN | VPN | `/etc/openvpn/server.conf` | Directive Stream | `openvpn --config ... --verb 3` (parse) |
| `networkmanager` | NetworkManager | Networking | `/etc/NetworkManager/NetworkManager.conf`, `system-connections/*.nmconnection` | INI Keyfile | `nmcli connection reload` (read: `nmcli`) |
| `systemd-networkd` | systemd-networkd | Networking | `/etc/systemd/network/*.network` | INI Unit | `networkctl status` |
| `netplan` | Netplan | Networking | `/etc/netplan/*.yaml` | YAML | `netplan generate` |
| `frr` | FRRouting | Dynamic Routing (BGP/OSPF) | `/etc/frr/frr.conf` | Cisco-like CLI | `vtysh -m -f`, `bgpd -C` |
| `bind9` | BIND 9 | Authoritative / Recursive DNS | `/etc/bind/named.conf` | Brace DSL | `named-checkconf -z` |
| `unbound` | Unbound | Recursive DNS Resolver | `/etc/unbound/unbound.conf` | Colon-Indented | `unbound-checkconf` |
| `postfix` | Postfix | Mail Transfer Agent | `/etc/postfix/main.cf`, `master.cf` | KV (`$var`) | `postfix check`, `postconf -n` |
| `dovecot` | Dovecot | IMAP/POP3 Server | `/etc/dovecot/dovecot.conf`, `conf.d/*.conf` | Brace DSL | `doveconf -n` |
| `openssh` | OpenSSH | Secure Shell | `/etc/ssh/sshd_config`, `ssh_config` | Directive Stream | `sshd -t -f` |
| `systemd` | systemd | Init / Service Manager | `/etc/systemd/system/*.service`, `*.timer` | INI Unit | `systemd-analyze verify` |
| `fail2ban` | Fail2ban | Intrusion Prevention | `/etc/fail2ban/jail.local` | INI | `fail2ban-client -t` |
| `docker-compose` | Docker Compose | Container Orchestration | `compose.yaml`, `docker-compose.yml` | YAML | `docker compose config` |
| `ansible` | Ansible | Configuration Management | `playbook.yml`, `ansible.cfg` | YAML / INI | `ansible-playbook --syntax-check`, `ansible-lint` |
| `terraform` | Terraform / OpenTofu | Infrastructure as Code | `main.tf`, `variables.tf`, `*.tfvars` | HCL | `terraform validate` |
| `postgresql` | PostgreSQL | Relational Database | `postgresql.conf`, `pg_hba.conf` | KV / Columnar | `postgres -C` / SQL reload |
