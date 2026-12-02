# Software Inventory

Catalog of networking, VPN, mail, directory, groupware, sysadmin, container/IaC, database, and security software targets for Configura.

| ID | Software | Category | Primary Config Files | Format Family | Official Validator / Tool |
|---|---|---|---|---|---|
| `nginx` | NGINX | Web / Reverse Proxy | `/etc/nginx/nginx.conf`, `conf.d/*.conf` | Brace DSL | `nginx -t` |
| `haproxy` | HAProxy | Load Balancer | `/etc/haproxy/haproxy.cfg` | Sectioned KV | `haproxy -c -f` |
| `caddy` | Caddy | Web / Reverse Proxy | `/etc/caddy/Caddyfile` | Block DSL | `caddy validate --config` |
| `nftables` | nftables | Firewall / Packet Filter | `/etc/nftables.conf` | Brace DSL | `nft -c -f` |
| `iptables` | iptables / ip6tables | Firewall | `/etc/iptables/rules.v4` | Restore Stream | `iptables-restore -t` |
| `wireguard` | WireGuard (`wg-quick`) | VPN | `/etc/wireguard/wg0.conf` | INI | `wg-quick strip` |
| `openvpn` | OpenVPN | VPN | `/etc/openvpn/server.conf`, `*.ovpn` | Directive Stream | `openvpn --config ... --verb 0` |
| `strongswan` | strongSwan | IPsec / IKEv2 VPN | `/etc/swanctl/swanctl.conf` | Hierarchical `{}` | `swanctl --load-all` |
| `libreswan` | Libreswan | IPsec / IKEv2 VPN | `/etc/ipsec.conf`, `ipsec.d/*.conf` | `conn` KV Blocks | `ipsec addconn --checkconfig` |
| `ocserv` | ocserv (OpenConnect) | SSL/TLS VPN | `/etc/ocserv/ocserv.conf` | `key = value` | `ocserv -t -c` |
| `softether` | SoftEther VPN | Multi-protocol VPN | `vpn_server.config` | Hierarchical Text | `vpncmd` |
| `xl2tpd` | xl2tpd + pppd | L2TP / PPP VPN | `/etc/xl2tpd/xl2tpd.conf`, `options.xl2tpd` | INI + Flag Stream | `xl2tpd -D` |
| `headscale` | Headscale / Tailscale | Mesh VPN Control Plane | `/etc/headscale/config.yaml`, `policy.hujson` | YAML / HuJSON | `headscale configtest` |
| `zerotier` | ZeroTier | Mesh VPN | `/var/lib/zerotier-one/local.conf` | JSON | `zerotier-cli info` |
| `nebula` | Nebula | Overlay Mesh VPN | `/etc/nebula/config.yml` | YAML | `nebula -test -config` |
| `netbird` | NetBird | Zero-Trust Mesh VPN | `management.json`, `config.json` | JSON / YAML | `netbird status` |
| `tinc` | Tinc | Peer-to-Peer Mesh VPN | `/etc/tinc/<net>/tinc.conf`, `hosts/*` | `Key = Value` | `tincd -n <net> --debug` |
| `networkmanager` | NetworkManager | Networking | `/etc/NetworkManager/NetworkManager.conf`, `*.nmconnection` | INI Keyfile | `nmcli` |
| `bind9` | BIND 9 | DNS | `/etc/bind/named.conf` | Brace DSL | `named-checkconf -z` |
| `unbound` | Unbound | DNS Resolver | `/etc/unbound/unbound.conf` | Colon-Indented | `unbound-checkconf` |
| `postfix` | Postfix | Mail (MTA) | `/etc/postfix/main.cf`, `master.cf` | KV (`$var`) | `postfix check`, `postconf -n` |
| `dovecot` | Dovecot | Mail (IMAP/POP3/LMTP) | `/etc/dovecot/dovecot.conf`, `conf.d/*.conf` | Brace + `!include` | `doveconf -n` |
| `sieve` | Sieve (Pigeonhole) | Mail Filtering | `*.sieve`, `.dovecot.sieve` | Sieve RFC 5228 | `sievec` |
| `rspamd` | Rspamd | Antispam / Security | `/etc/rspamd/local.d/*.conf`, `override.d/*.conf` | UCL | `rspamadm configtest` |
| `opendkim` | OpenDKIM | Email Auth (DKIM) | `/etc/opendkim.conf` | Directive Value | `opendkim -n -x` |
| `opendmarc` | OpenDMARC | Email Auth (DMARC) | `/etc/opendmarc.conf` | Directive Value | `opendmarc -n -c` |
| `roundcube` | Roundcube | Webmail | `config/config.inc.php` | PHP `$config` | `php -l` |
| `sogo` | SOGo | Groupware | `/etc/sogo/sogo.conf` | GNUstep plist | `sogo-tool` |
| `stalwart` | Stalwart Mail Server | Unified Mail / JMAP | `config.toml` | TOML + JMAP/CLI | `stalwart-cli` |
| `openldap` | OpenLDAP (`slapd`) | Directory Services | `/etc/openldap/slapd.d/`, `slapd.conf` | LDIF `cn=config` / `slapd` | `slaptest -F` |
| `ldif` | LDIF (RFC 2849) | Directory Interchange | `*.ldif` | LDIF Entries | `ldapadd -n` |
| `openssh` | OpenSSH | Secure Shell | `/etc/ssh/sshd_config`, `ssh_config` | Directive Stream | `sshd -t -f` |
| `systemd` | systemd | Init / Services | `/etc/systemd/system/*.service` | INI Unit | `systemd-analyze verify` |
| `docker-compose` | Docker Compose | Containers | `compose.yaml`, `docker-compose.yml` | YAML | `docker compose config` |
| `ansible` | Ansible | Automation / IaC | `playbook.yml` | YAML | `ansible-lint` |
| `terraform` | Terraform / OpenTofu | IaC | `main.tf`, `*.tfvars` | HCL | `terraform validate` |
| `postgresql` | PostgreSQL | Database | `postgresql.conf`, `pg_hba.conf` | KV / Columnar | `psql` |
