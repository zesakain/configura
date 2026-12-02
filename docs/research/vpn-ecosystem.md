# VPN, Tunneling & Proxy Ecosystem Research

> Grounded research separating software implementations from underlying VPN protocols.

## 1. IPsec & IKE Implementations

| Software | Config Paths | Format | Key Concepts | Validator | Source |
|---|---|---|---|---|---|
| **strongSwan** | `/etc/swanctl/swanctl.conf`, `conf.d/*.conf` (modern); `/etc/ipsec.conf` (deprecated in 6.0+) | Hierarchical `{ ... }` blocks (`connections`, `secrets`, `authorities`, `pools`) | `charon` + `vici` IPC; `version = 2`, `local`/`remote` `auth`, `children { local_ts, remote_ts }` | `swanctl --load-all`, `swanctl --list-conns` | `https://docs.strongswan.org/` |
| **Libreswan** | `/etc/ipsec.conf`, `/etc/ipsec.secrets`, `/etc/ipsec.d/*.conf` | `config setup` + `conn <name>` indented KV blocks | `pluto` daemon, `ikev2=insist`, `authby=secret|rsasig`, `left`/`right`, `dpddelay`, `auto=add|start` | `ipsec addconn --checkconfig`, `ipsec verify` | `https://libreswan.org/man/ipsec.conf.5.html` |
| **Openswan / ipsec-tools / racoon** | `/etc/ipsec.conf`, `/etc/racoon/racoon.conf` | Legacy `conn` / brace blocks | Legacy IKEv1/IPsec stacks | — | Legacy docs |

## 2. SSL/TLS VPN

| Software | Config Paths | Format | Key Concepts | Validator | Source |
|---|---|---|---|---|---|
| **OpenVPN 2.x / 3** | `/etc/openvpn/server/*.conf`, `*.ovpn` | Space-separated directives (`--` omitted) | `dev tun|tap`, `proto`, `port`, `ca`, `cert`, `key`, `data-ciphers` (2.5+), `comp-lzo` (removed in 2.6) | `openvpn --config <file> --verb 0` | `https://openvpn.net/community-resources/reference-manual-for-openvpn-2-6/` |
| **ocserv (OpenConnect Server)** | `/etc/ocserv/ocserv.conf` | `key = value` (multi-line / repeatable keys) | `auth` (`certificate`, `pam`, `plain[passwd=...]`), `listen-host`, `udp-listen-host`, `route`, `no-route`, `[vhost:...]` | `ocserv -t -c <file>` | `https://openconnect.gitlab.io/recipes/` |
| **SoftEther VPN** | `vpn_server.config` + `vpncmd` CLI | Hierarchical text config (managed via `vpncmd` / GUI) | Virtual Hubs, L2TP/IPsec (`IPsecEnable`), Microsoft SSTP clone (TCP 443), OpenVPN clone | `vpncmd /server ...` | `https://www.softether.org/` |
| **OpenConnect (client)** | CLI / `--config` | `key=value` | `--protocol=anyconnect|gp|fortinet|pulse` | `openconnect` | OpenConnect docs |

## 3. L2TP, PPP & Legacy Tunneling

| Software | Config Paths | Format | Security & Protocol Notes | Source |
|---|---|---|---|---|
| **xl2tpd + pppd** | `/etc/xl2tpd/xl2tpd.conf`, `/etc/ppp/options.xl2tpd` | INI (`[global]`, `[lns default]`) + `pppd` flag lines | L2TP control (UDP 1701) + PPP data; **must pair with IPsec**; reject PAP (`refuse-pap`), avoid unencrypted L2TP/PPTP | `https://github.com/xelerance/xl2tpd` |
| **accel-ppp** | `/etc/accel-ppp.conf` | INI (`[modules]`, `[core]`, `[l2tp]`, `[ippool]`) | High-performance kernel-mode L2TP/PPPoE/IPoE daemon | `https://github.com/xebd/accel-ppp` |
| **pptpd** (Legacy) | `/etc/pptpd.conf` | KV | **LEGACY / INSECURE**: PPTP + MS-CHAPv2/MPPE is cryptographically broken | Legacy |

## 4. Mesh & Overlay VPNs (Control-Plane vs Tunnel)

| Software | Config Paths | Format | Control-Plane vs Data-Plane | Source |
|---|---|---|---|---|
| **Tailscale** | `policy.hujson` (ACL), `tailscaled` CLI/state | HuJSON (JSON with comments & trailing commas) | WireGuard data plane + Tailscale control plane (`grants`, `acls`, `ssh`, `tagOwners`, `autoApprovers`, `tests`) | `https://tailscale.com/kb/1395/tailnet-policy-file` |
| **Headscale** | `/etc/headscale/config.yaml`, `acl.hujson` | YAML + HuJSON | Self-hosted Tailscale control server (`server_url`, `listen_addr`, `prefixes`, `derp`) | `https://headscale.net/stable/ref/configuration-options/` |
| **ZeroTier** | `/var/lib/zerotier-one/local.conf` | JSON | `settings` (ports, `allowManagementFrom`), `physical` path blacklists | `https://docs.zerotier.com/client-config/` |
| **Nebula** | `/etc/nebula/config.yml` | YAML | Certificate-based mesh (`pki`, `static_host_map`, `lighthouse`, `listen`, `firewall`) | `https://nebula.defined.net/docs/config/` |
| **NetBird** | `management.json`, `config.json` | JSON / YAML | WireGuard mesh + SSO/MFA + Coturn/Signal control plane | `https://docs.netbird.io/` |
| **Tinc** | `/etc/tinc/<net>/tinc.conf`, `hosts/<node>`, `tinc-up` | `Key = Value` + shell scripts | Peer-to-peer mesh (`Name`, `Interface`, `ConnectTo`, `Subnet`, `Address`) | `https://www.tinc-vpn.org/documentation/` |

## 5. SSH Tunneling & Network Proxies

- **OpenSSH** (`sshd_config`, `ssh_config`), **stunnel** (`/etc/stunnel/stunnel.conf` INI TLS wrapper), **Squid** (`/etc/squid/squid.conf`, `squid -k parse`), **Dante** (`/etc/sockd.conf` SOCKS4/5), **sshuttle** (CLI transparent SSH proxy), **HAProxy**, **NGINX stream**, **Envoy**, **3proxy**, **Privoxy**, **mitmproxy**.
