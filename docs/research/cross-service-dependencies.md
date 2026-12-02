# Cross-Service Dependencies & Relationship Map

Structured dependency metadata used by Configura (`internal/configura/intelligence/relationships.go` and `:relations`) to connect related configuration files without assuming every deployment uses every component.

## 1. Mail & Groupware Stack

```text
Roundcube (config.inc.php) / SOGo (sogo.conf)
  |-- IMAP/IMAPS (993) ---------> Dovecot (dovecot.conf, conf.d/*.conf)
  |-- SMTP/Submission (587/465) -> Postfix (main.cf, master.cf)
  |-- ManageSieve (4190) --------> Dovecot Pigeonhole (90-sieve.conf -> *.sieve)
  |-- Identity / Addressbook ----> OpenLDAP (slapd.d / cn=config) / 389ds
  '-- Database ------------------> PostgreSQL / MariaDB

Postfix (main.cf, master.cf)
  |-- SASL Auth -----------------> Dovecot (service auth unix_listener) / Cyrus SASL
  |-- Local Delivery (LMTP) -----> Dovecot (dovecot-lmtp)
  |-- Antispam Milter -----------> Rspamd (local.d/worker-proxy.inc)
  |-- DKIM Signing (Milter) -----> OpenDKIM (opendkim.conf)
  |-- DMARC Verify (Milter) -----> OpenDMARC (opendmarc.conf) [runs AFTER OpenDKIM]
  '-- DNS / DNSSEC / DANE -------> BIND 9 / Unbound

Dovecot (dovecot.conf)
  |-- passdb / userdb -----------> OpenLDAP / PostgreSQL / passwd-file
  |-- Filtering -----------------> Sieve (*.sieve)
  '-- Delivery ------------------> LMTP
```

## 2. VPN & Secure Networking Stack

```text
VPN Gateway / Mesh Node
  |-- Data Plane ----------------> WireGuard / OpenVPN / strongSwan (IPsec) / Libreswan / ocserv / SoftEther
  |-- Control Plane (Mesh) ------> Headscale / Tailscale ACL / NetBird / Nebula Lighthouse
  |-- Legacy Tunnel (Avoid) -----> xl2tpd + pppd (requires IPsec; never standalone)
  |-- Firewall / NAT ------------> nftables / iptables
  |-- DNS Resolution ------------> Unbound / BIND 9 / NetworkManager
  '-- Service / Socket ----------> systemd (.service)
```
