# Mail Ecosystem Research

> Grounded research covering SMTP MTAs, IMAP/POP3 servers, antispam/email security, and mail filtering/delivery.

## 1. SMTP & Mail Transport Agents (MTAs)

| Software | Config Paths | Format | Key Concepts | Validator | Source |
|---|---|---|---|---|---|
| **Postfix** | `/etc/postfix/main.cf`, `master.cf`, lookup maps | `param = value` (`$var` expansion) + tabular `master.cf` | `myhostname`, `mydomain`, `mynetworks`, `smtpd_recipient_restrictions`, `smtpd_sasl_*`, `smtpd_milters`, `virtual_transport` | `postfix check`, `postconf -n` | `https://www.postfix.org/postconf.5.html` |
| **Exim / Exim4** | `/etc/exim4/exim4.conf`, `conf.d/` | Sectioned (`end`-delimited: main, routers, transports, ACLs, authenticators) | Routers, transports, ACLs, Debian split-conf (`conf.d/`) | `exim -C <file> -bV` | `https://www.exim.org/docs.html` |
| **OpenSMTPD** | `/etc/smtpd/smtpd.conf`, `/etc/mail/smtpd.conf` | Rule DSL (`listen on`, `action`, `match`) | `table`, `pki`, `listen on`, `action`, `match from ... for ...` | `smtpd -n -f <file>` | `https://man.openbsd.org/smtpd.conf.5` |
| **Sendmail** | `/etc/mail/sendmail.mc` -> `sendmail.cf` | m4 macro source -> legacy CF ruleset | Macro compilation via `m4`, milter hooks | `sendmail -bi` / `m4` | Upstream Sendmail docs |
| **Haraka** | `config/*.ini`, `config/*.json`, `plugins` | INI/JSON + Node.js plugins | Modular SMTP plugin hooks | `haraka -t` | Haraka docs |
| **qmail** | `/var/qmail/control/*` | Per-file single-purpose control files | `me`, `rcpthosts`, `locals`, `smtproutes` | `qmail-showctl` | qmail docs |

## 2. IMAP, POP3 & Local Delivery

| Software | Config Paths | Format | Key Concepts | Validator | Source |
|---|---|---|---|---|---|
| **Dovecot** | `/etc/dovecot/dovecot.conf`, `conf.d/*.conf` | Brace-block + `!include` fragments | `protocols`, `passdb`, `userdb`, `mail_location`, `namespace`, `service lmtp`, `service auth`, `ssl_*`, `plugin { sieve = ... }` | `doveconf -n` | `https://doc.dovecot.org/latest/` |
| **Cyrus IMAP** | `/etc/imapd.conf`, `/etc/cyrus.conf` | KV (`imapd.conf`) + brace blocks (`cyrus.conf`) | `SERVICES`, `EVENTS`, SASL integration | `cyr_info conf-lint` | Cyrus IMAP docs |
| **Courier** | `/etc/courier/imapd`, `authdaemonrc` | Shell-style `KEY=VALUE` | `AUTHMODULES`, Maildir++ | `courierlogger` | Courier docs |

## 3. Antispam & Email Security

| Software | Config Paths | Format | Key Concepts | Validator | Source |
|---|---|---|---|---|---|
| **Rspamd** | `/etc/rspamd/rspamd.conf`, `local.d/*.conf`, `override.d/*.conf`, `modules.d/*.conf` | UCL (Universal Configuration Language, `.include`) | `local.d/` merges without top-level wrapper; `override.d/` replaces; C + Lua modules (`dkim`, `spf`, `dmarc`, `rbl`, `multimap`, `redis`) | `rspamadm configtest`, `rspamadm configdump` | `https://rspamd.com/doc/configuration/` |
| **OpenDKIM** | `/etc/opendkim.conf`, `KeyTable`, `SigningTable` | `Directive Value` | `Mode`, `Canonicalization`, `Socket`, `Selector`, `KeyTable`, `SigningTable`, `InternalHosts` | `opendkim -n -x <file>` | `http://www.opendkim.org/opendkim.conf.5.html` |
| **OpenDMARC** | `/etc/opendmarc.conf` | `Directive Value` | `AuthservID`, `Socket`, `RejectFailures`, `IgnoreAuthenticatedClients`, `HistoryFile`, `FailureReports` | `opendmarc -n -c <file>` | `opendmarc.conf(5)` |
| **SpamAssassin** | `/etc/spamassassin/local.cf` | Space-separated directives | `required_score`, `rewrite_header`, `score`, `bayes_*` | `spamassassin --lint` | Apache SpamAssassin docs |
| **ClamAV** | `/etc/clamav/clamd.conf`, `freshclam.conf` | `Option Value` | `LocalSocket`, `TCPSocket`, `DatabaseMirror` | `clamd --config-file=...` | ClamAV docs |
| **Amavis / OpenARC / postsrsd / PMG** | `/etc/amavis/conf.d/*`, `/etc/openarc.conf`, `/etc/default/postsrsd` | Perl (`amavis`), KV (`openarc`), env (`postsrsd`) | Content filter / milter chain | `amavisd-new debug` | Upstream docs |

## 4. Mail Filtering, Delivery & Mailing Lists

- **Sieve (RFC 5228) & Pigeonhole (RFC 5804 ManageSieve)**:
  - Dedicated language (`*.sieve`), NOT generic INI/shell.
  - Core structure: `require ["fileinto", "reject", ...];`, tests (`if header :contains ...`, `address`, `size :over`), actions (`keep;`, `fileinto "Folder";`, `redirect "addr";`, `discard;`, `reject "reason";`, `stop;`).
  - Implicit keep semantics: if no explicit `fileinto`/`redirect`/`discard` executes, `keep` runs automatically; `redirect` does not cancel implicit keep without `stop` or `discard`.
  - Validation tool: `sievec` (Pigeonhole compiler).
- **procmail** (`~/.procmailrc`), **maildrop** (`~/.mailfilter`), **Mailman 3** (`mailman.cfg` INI), **Sympa** (`sympa.conf`), **mlmmj**, **imapsync**.
