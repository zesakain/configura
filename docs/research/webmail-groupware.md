# Webmail & Groupware Research

> Grounded research covering PHP webmail configs, GNUstep plist configs, Rust TOML/API mail servers, and containerized mail suites.

## 1. Webmail Platforms

| Software | Config Paths | Format | Semantic Requirements | Validator | Source |
|---|---|---|---|---|---|
| **Roundcube** | `config/config.inc.php`, `defaults.inc.php` | PHP `$config['...'] = ...;` | Must validate `db_dsnw` DSN, `imap_host` (`ssl://`/`tls://`), `smtp_host` + `%u`/`%p`, **24-char `des_key`**, `plugins` array | `php -l config.inc.php` | `https://github.com/roundcube/roundcubemail/blob/master/config/defaults.inc.php` |
| **SnappyMail** | `data/_data_/_default_/configs/application.ini` | INI | `imap_host`, `smtp_host`, plugin/domain JSONs | — | SnappyMail docs |
| **Nextcloud / Nextcloud Mail** | `config/config.php` | PHP `$CONFIG = [...]` | `trusted_domains`, `dbtype`, `dbname`, `memcache.local`, `mail_*` | `php -l`, `occ status` | `https://docs.nextcloud.com/server/stable/admin_manual/configuration_server/config_sample_php_parameters.html` |
| **RainLoop / Horde** (Legacy) | `application.ini` / `conf.php` | INI / PHP | Legacy/archived; mark accordingly | `php -l` | Legacy upstream |

## 2. Groupware & Integrated Mail Suites

| Software | Config Paths | Format | Key Concepts | Source |
|---|---|---|---|---|
| **SOGo** | `/etc/sogo/sogo.conf` | GNUstep / OpenStep property list (`{ Key = Value; Array = ( ... ); }`, C comments `/* */`, `//`) | `SOGoProfileURL`, `OCSFolderInfoURL`, `SOGoIMAPServer`, `SOGoSMTPServer`, `SOGoUserSources` (SQL/LDAP), CalDAV/CardDAV workers | `https://www.sogo.nu/support/documentation.html` |
| **Stalwart Mail Server** | `/opt/stalwart-mail/etc/config.toml` (bootstrap) + internal store | TOML bootstrap + WebUI / `stalwart-cli` / JMAP API | Unified SMTP/IMAP/JMAP/ManageSieve server; bootstrap TOML points to RocksDB/SQL store | `https://stalw.art/docs/` |
| **Mailcow (dockerized)** | `mailcow.conf`, `docker-compose.override.yml`, `data/conf/{postfix,dovecot,rspamd,sogo}/` | `.env` KV + Compose YAML + component configs | Orchestrates Postfix, Dovecot, Rspamd, SOGo, ClamAV | `https://docs.mailcow.email/` |
| **Mailu** | `mailu.env`, `docker-compose.yml`, `overrides/` | `.env` KV + Compose YAML | `SECRET_KEY`, `DOMAIN`, `HOSTNAMES`, `ANTIVIRUS`, `WEBMAIL` | `https://mailu.io/` |
| **iRedMail** | `/opt/iredapd/settings.py`, `/etc/postfix/`, `/etc/dovecot/` | Python settings + native MTA/MDA configs | Native Linux/BSD installer integrating Postfix, Dovecot, SOGo/Roundcube, iRedAPD | `https://docs.iredmail.org/` |
| **Kopano / Modoboa** | `/etc/kopano/*.cfg` / `settings.py` | KV / Django Python | Groupware / mail admin | Upstream docs |
