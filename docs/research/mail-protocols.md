# Mail & Directory Protocol Catalog

> Distinguishes protocol standards (RFCs) from product-specific configuration directives.

| Protocol | Standard / RFC | Default Ports | Purpose | Security Notes |
|---|---|---|---|---|
| **SMTP / ESMTP** | RFC 5321 | TCP 25 | Server-to-server mail relay | Opportunistic STARTTLS (RFC 3207), DANE (RFC 7672), MTA-STS (RFC 8461) |
| **Submission** | RFC 6409 / RFC 8314 | TCP 587 (STARTTLS), TCP 465 (SMTPS) | Authenticated client mail submission | Require SASL auth + TLS |
| **LMTP** | RFC 2033 | Unix socket / TCP 24 | Local Mail Transfer Protocol (MTA -> MDA) | Used between Postfix and Dovecot (`dovecot-lmtp`) |
| **IMAP / IMAPS** | RFC 9051 (IMAP4rev2) / RFC 3501 | TCP 143 (STARTTLS), TCP 993 (TLS) | Mailbox access & sync | Disable plaintext auth over unencrypted connections |
| **POP3 / POP3S** | RFC 1939 | TCP 110, TCP 995 (TLS) | Simple mailbox retrieval | Prefer IMAPS/TLS |
| **Sieve** | RFC 5228 (+ RFC 5429 `reject`, RFC 5490 `mailbox`) | — | Server-side mail filtering language | Executed on delivery (Dovecot Pigeonhole) |
| **ManageSieve** | RFC 5804 | TCP 4190 | Remote Sieve script management | Used by Roundcube `managesieve` plugin -> Dovecot |
| **LDAP / LDAPS** | RFC 4511 | TCP 389 (STARTTLS), TCP 636 (LDAPS) | Directory queries & bind auth | LDIF interchange defined in RFC 2849 |
| **SASL** | RFC 4422 | — | Authentication framework (PLAIN, LOGIN, SCRAM, GSSAPI) | Provided by Dovecot SASL or Cyrus SASL |
| **SPF / DKIM / DMARC / ARC** | RFC 7208 / RFC 6376 / RFC 7489 / RFC 8617 | DNS TXT + Milter | Sender authentication & policy enforcement | Evaluated in order: SPF/DKIM -> DMARC |
| **DNSSEC / DANE** | RFC 4033–4035 / RFC 6698 | UDP/TCP 53 | Cryptographic DNS & TLSA cert pinning | Requires validating resolver (BIND9 / Unbound) |
