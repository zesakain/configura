# Directory Services & Identity Research

> Grounded research covering OpenLDAP (`slapd.conf`, `cn=config`), LDIF (RFC 2849), 389 Directory Server, FreeIPA, and Samba AD DC.

## 1. OpenLDAP (`slapd.conf` & `cn=config`)

- **Legacy (`slapd.conf`)**: Flat directive file with `include`, `modulepath`, `moduleload`, `database`, `suffix`, `rootdn`, `access to ... by ...`, `syncrepl`. Deprecated in modern OpenLDAP in favor of `cn=config`.
- **Dynamic (`cn=config` / `slapd.d`)**: Stored as an LDIF tree under `/etc/openldap/slapd.d/` (or `/etc/ldap/slapd.d/`). Directives map to `olc*` attributes (`olcDatabase={1}mdb`, `olcAccess`, `olcSyncRepl`, `olcTLSCertificateFile`, `olcModuleLoad`, `olcOverlay`).
- **Validation & Conversion**:
  - `slaptest -F /etc/openldap/slapd.d` (validates `cn=config` directory).
  - `slaptest -f /etc/openldap/slapd.conf` (validates legacy config).
  - `slaptest -f slapd.conf -F slapd.d` (converts legacy to `cn=config`).
- **Rule**: OpenLDAP MUST NOT be treated as generic INI. It has dedicated `slapd` directive/ACL semantics and LDIF `cn=config` semantics.
- **Source**: `https://www.openldap.org/doc/admin26/`

## 2. LDIF (RFC 2849) — Dedicated Language & Profile

- **Format**: Blank-line-delimited directory entries (`dn: ...`), optional `changetype: add|modify|delete|modrdn`, attribute-value pairs (`attr: value`, base64 `attr:: base64`, URL `attr:< file://`), `#` comments, and single-space line folding.
- **Change Operations**: `changetype: modify` uses `add:`, `replace:`, `delete:` blocks separated by `-` lines.
- **Key Semantics**: Distinguished Names (`dn:`), Relative Distinguished Names (`cn=`, `ou=`, `dc=`), `objectClass:` inheritance, `olcAccess:` ACL ordering `{0}`, `{1}`.

## 3. Enterprise Directory & Active Directory Suites

| Software | Config Paths | Format | Key Tools / Validators | Source |
|---|---|---|---|---|
| **389 Directory Server** | `/etc/dirsrv/slapd-<inst>/dse.ldif` | LDIF (`cn=config`) | `dsctl`, `dsconf`, `dsidm` | `https://www.port389.org/docs/389ds/contents.html` |
| **FreeIPA** | `/etc/ipa/default.conf`, `/etc/krb5.conf`, `/etc/sssd/sssd.conf`, 389ds `dse.ldif` | INI + LDIF + Kerberos | `ipa`, `ipa-healthcheck`, `ipactl` | `https://www.freeipa.org/page/Documentation` |
| **Samba AD DC** | `/etc/samba/smb.conf` | Samba INI (`[global]`, `[netlogon]`, `[sysvol]`) | `testparm -s`, `samba-tool domain`, `samba-tool drs showrepl` | `https://wiki.samba.org/` |
| **ApacheDS / OpenDJ** | LDIF + XML/properties (`config.ldif`) | LDIF / XML | `ldapmodify`, `dsconfig` | Upstream docs |
