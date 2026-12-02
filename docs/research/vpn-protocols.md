# VPN & Secure Networking Protocol Catalog

> Distinguishes underlying IETF/cryptographic protocol standards from software-specific configuration languages.

| Protocol | Standard / RFC | Default Ports | Transport | Security & Modern Status |
|---|---|---|---|---|
| **WireGuard** | Noise_IKpsk2 + ChaCha20-Poly1305 | UDP 51820 (conventional) | UDP | Modern, stateless cryptokey routing; implemented by kernel WireGuard, Tailscale, NetBird |
| **IKEv2 / IPsec** | RFC 7296, RFC 4301 (ESP/AH) | UDP 500, UDP 4500 (NAT-T), IP proto 50/51 | UDP / IP | Modern enterprise VPN; MOBIKE (RFC 4555); implemented by strongSwan, Libreswan |
| **IKEv1** | RFC 2409 | UDP 500, UDP 4500 | UDP | **Legacy**: superseded by IKEv2 |
| **OpenVPN Protocol** | OpenVPN TLS Control + Data Channel | UDP/TCP 1194 | UDP or TCP | Modern with `data-ciphers` AEAD (AES-GCM / ChaCha20-Poly1305); avoid `comp-lzo` (VORACLE) |
| **SSTP** | MS-SSTP (PPP over HTTPS/TLS) | TCP 443 | TCP/TLS | Firewall-traversal VPN; implemented by SoftEther SSTP clone |
| **L2TP / PPP** | RFC 2661 (L2TP), RFC 1661 (PPP) | UDP 1701 | UDP | **Insecure standalone** (no encryption); MUST be encapsulated in IPsec (L2TP/IPsec) |
| **PPTP** | RFC 2637 | TCP 1723 + GRE (47) | TCP/GRE | **DEPRECATED / INSECURE**: MS-CHAPv2 & MPPE are broken |
| **SOCKS4 / SOCKS5** | RFC 1928 (SOCKS5) | TCP 1080 | TCP/UDP | Application-layer proxy (Dante, SSH `-D`, 3proxy) |
| **HTTP CONNECT** | RFC 9110 | TCP 3128 / 8080 | TCP | HTTP tunneling proxy (Squid, Envoy, Privoxy) |
| **SSH Tunneling** | RFC 4254 (`direct-tcpip`) | TCP 22 | TCP | Port forwarding (`-L`, `-R`, `-D`), `sshuttle` |
