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
| `iptables` | Firewall | `first-class` | `iptables-restore -t` | `data/iptables.yaml` |
| `openssh` | Security / SSH | `first-class` | `sshd -t -f` | `data/openssh.yaml` |
| `systemd` | Init / Services | `first-class` | `systemd-analyze verify` | `data/systemd.yaml` |
| `wireguard` | VPN | `first-class` | `wg-quick strip` | `data/wireguard.yaml` |
| `openvpn` | VPN | `first-class` | `openvpn --config` | `data/openvpn.yaml` |
| `strongswan` | VPN (IPsec) | `first-class` | `swanctl --load-all` | `data/strongswan.yaml` |
| `libreswan` | VPN (IPsec) | `first-class` | `ipsec addconn --checkconfig` | `data/libreswan.yaml` |
| `ocserv` | VPN (SSL/TLS) | `first-class` | `ocserv -t -c` | `data/ocserv.yaml` |
| `softether` | VPN (Multi-protocol) | `first-class` | `vpncmd` | `data/softether.yaml` |
| `xl2tpd` | VPN (L2TP/PPP) | `first-class` | `xl2tpd -D` | `data/xl2tpd.yaml` |
| `headscale` | VPN (Mesh) | `first-class` | `headscale configtest` | `data/headscale.yaml` |
| `zerotier` | VPN (Mesh) | `first-class` | `zerotier-cli info` | `data/zerotier.yaml` |
| `nebula` | VPN (Mesh) | `first-class` | `nebula -test -config` | `data/nebula.yaml` |
| `netbird` | VPN (Mesh) | `first-class` | `netbird status` | `data/netbird.yaml` |
| `tinc` | VPN (Mesh) | `first-class` | `tincd --debug` | `data/tinc.yaml` |
| `networkmanager` | Networking | `first-class` | `nmcli` | `data/networkmanager.yaml` |
| `bind9` | DNS | `first-class` | `named-checkconf -z` | `data/bind9.yaml` |
| `unbound` | DNS | `first-class` | `unbound-checkconf` | `data/unbound.yaml` |
| `openldap` | Directory Services | `first-class` | `slaptest -F` | `data/openldap.yaml` |
| `ldif` | Directory Interchange | `first-class` | `ldapadd -n` | `data/ldif.yaml` |
| `postfix` | Mail (MTA) | `first-class` | `postfix check` | `data/postfix.yaml` |
| `dovecot` | Mail (IMAP/LMTP) | `first-class` | `doveconf -n` | `data/dovecot.yaml` |
| `sieve` | Mail Filtering | `first-class` | `sievec` | `data/sieve.yaml` |
| `roundcube` | Webmail | `first-class` | `php -l` | `data/roundcube.yaml` |
| `rspamd` | Antispam (UCL) | `first-class` | `rspamadm configtest` | `data/rspamd.yaml` |
| `opendkim` | Email Auth | `first-class` | `opendkim -n -x` | `data/opendkim.yaml` |
| `opendmarc` | Email Auth | `first-class` | `opendmarc -n -c` | `data/opendmarc.yaml` |
| `sogo` | Groupware | `first-class` | `sogo-tool` | `data/sogo.yaml` |
| `stalwart` | Unified Mail | `first-class` | `stalwart-cli` | `data/stalwart.yaml` |
| `docker-compose` | Containers | `first-class` | `docker compose config` | `data/docker-compose.yaml` |
| `ansible` | Automation / IaC | `first-class` | `ansible-lint` | `data/ansible.yaml` |
| `terraform` | IaC | `first-class` | `terraform validate` | `data/terraform.yaml` |
| `postgresql` | Database | `first-class` | `psql` | `data/postgresql.yaml` |
| `ifupdown` | Networking | `profile-only` | `ifup --no-act` | — |
| `sysctl` | Kernel | `profile-only` | `sysctl -p` | — |
| `openssl` | PKI / TLS | `profile-only` | `openssl` | — |
| `exim` / `opensmtpd` / `samba` | Mail / Directory | `planned` | `exim -bV` / `smtpd -n` / `testparm` | — |
