---
id: ccna-l-4.2
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-4.2]
lang: en
title: "Moving configurations and software securely with SCP and SFTP"
summary: "Backing up configurations and copying IOS XE images with encrypted file transfer instead of TFTP or FTP, setting up the device as SCP server or client, and verifying what you copied."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.rfc-editor.org/rfc/rfc4251
    title: "RFC 4251, The Secure Shell (SSH) Protocol Architecture (IETF)"
    checked: 2026-11-25
    expect: ["SSH"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9200/software/release/17-13/configuration_guide/sec/b_1713_sec_9200_cg/configuring_sftp.html
    title: "Security Configuration Guide, Cisco IOS XE 17.13.x (Catalyst 9200 Switches), Configuring SSH File Transfer Protocol [Cisco Catalyst 9200 Series Switches]"
    checked: 2026-12-25
    expect: ["SSH File Transfer Protocol", "SFTP client"]
  - url: https://man.openbsd.org/scp.1
    title: "scp(1), OpenBSD manual pages"
    checked: 2026-12-25
    expect: ["legacy SCP protocol", "Since OpenSSH 9.0"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9200/software/release/17-15/configuration_guide/sys_mgmt/b_1715_sys_mgmt_9200_cg/secure_copy.html
    title: "System Management Configuration Guide, Cisco IOS XE 17.15.x (Catalyst 9200 Switches), Secure Copy [Cisco Catalyst 9200 Series Switches]"
    checked: 2026-12-25
    expect: ["privilege level of 15"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Audit Finding: Nightly Router Backups Sent Over Cleartext TFTP Across the WAN
An internal security audit discovers that nightly router configuration backups (containing SNMP strings, password hashes, and TACACS+ keys) traverse the WAN over unauthenticated, unencrypted **TFTP**, while 30 branch routers also need a new IOS XE image staged before a weekend upgrade. Moving every backup and software transfer to **SCP/SFTP over SSH (TCP 22)** plus cryptographic hash verification closes the audit finding and protects upgrade integrity.
:::

## Comparing legacy vs encrypted IOS XE file-transfer protocols

| Protocol | Transport & Port | Authentication | Encryption | Security verdict |
|---|---|---|---|---|
| **TFTP** | **UDP 69** | **None** | **None (cleartext)** | Unacceptable for configs or images |
| **FTP** | **TCP 21** (control) / 20 | Username/password in **cleartext** | **None (cleartext)** | Unacceptable across untrusted links |
| **SCP** | **TCP 22 (SSH)** | SSH user / key | **Full session & payload encrypted** | Approved for direct encrypted copies |
| **SFTP** | **TCP 22 (SSH)** | SSH user / key | **Full session & payload encrypted** | Approved; adds directory listing & resume |

### IOS XE configuration & storage locations

- **`running-config`**: live configuration in volatile **RAM** (lost on reload unless saved).
- **`startup-config`**: saved boot configuration in non-volatile **NVRAM** (`copy running-config startup-config` or `write memory`).
- **`flash:` / `bootflash:`**: persistent storage holding IOS XE `.bin` images, package files, and archived `.cfg` backups (always check free space first via **`dir flash:`** before copying a large image, and remove obsolete `.bin` files via `delete` or `install remove inactive` when space is tight).
- **`show boot` / `show version`**: verifies the active boot variable (`BOOT variable = flash:packages.conf`) and distinguishes **Install mode** (modern Catalyst 9000 modular package boot via `install add file flash:... activate commit`) from legacy **Bundle mode** (monolithic single `.bin` boot). Always verify sufficient free flash before staging an upgrade, because running out of space mid-transfer leaves a truncated file.

## Configuring Cisco IOS XE as SCP/SFTP Client vs SCP Server

For IOS XE outbound transfers, enable **SSHv2** (`hostname`, `ip domain name`, RSA keys, `ip ssh version 2`) and use an account authorized for the requested file operation. On Catalyst 9200 running IOS XE 17.13, the documented SFTP feature is a **client** feature: configure **`ip ssh source-interface Loopback0`** to set the source interface for the SFTP connection. This does not enable an SFTP server on the switch. Treat the inbound SCP server separately: it requires **AAA authentication and exec authorization**, and the account must have **privilege level 15**. For host identity, compare the SSH host key presented on first connection with a value recorded in a trusted inventory through an independent, approved process. If the key changes unexpectedly, stop the transfer and investigate before accepting the new key.

Also note why legacy FTP fails in restricted enterprise topologies even beyond its cleartext credentials: FTP separates its control channel (`TCP 21`) from a second data channel (`TCP 20` active or dynamic high ports in passive mode), which frequently triggers stateful firewall blocks across WAN tunnels. Both **SCP** and **SFTP** multiplex authentication, control, and payload inside a single **`TCP 22`** SSH stream, making firewall rule maintenance trivial. Choose **SFTP** when automated tools or operators need interactive directory browsing (`ls`, `mkdir`, `rm`) or resumable partial transfers; choose **SCP** for fast single-file pushes and pulls from scripts or CLI.

### 1. Device as SCP / SFTP Client (router pulls/pushes files)

Never embed cleartext passwords inside the URL or config; supply only the username and let IOS XE prompt interactively (or use SSH keys in automation):

```text
! Pull an IOS XE image into flash over SCP
core-sw1# copy scp://netops@10.0.0.30/images/cat9k_iosxe.17.12.bin flash:

! Push running-config backup to an SFTP repository
core-sw1# copy running-config sftp://netops@10.0.0.30/backups/core-sw1.cfg
```

### 2. Device as SCP Server (admin laptop or Ansible pushes files to the switch)

On IOS XE, enabling the built-in SCP server **strictly requires AAA authentication AND exec authorization** (even for local accounts):

```text
aaa new-model
aaa authentication login default local
aaa authorization exec default local
ip scp server enable
```

From an admin workstation, connect to a server that supports only the legacy SCP protocol with `-O`. Since OpenSSH 9.0, `scp` uses SFTP by default; `-O` selects the legacy SCP protocol for an SCP-only server. Before transfer, verify the server's SSH host key against the trusted inventory. Stop if it does not match:

```bash
scp -O cat9k_iosxe.17.12.bin netops@10.0.0.11:flash:cat9k_iosxe.17.12.bin
```

### 3. Automated backups on every save with IOS `archive`

```text
archive
 path sftp://netops@10.0.0.30/backups/$h-
 write-memory
```

Whenever an engineer saves the configuration, IOS XE automatically uploads a timestamped backup over encrypted SFTP (`$h` expands to the device hostname).

## Verifying image integrity and safe configuration restoration

### Hash verification before upgrading

Always compute the cryptographic hash of a staged image on the switch and match it character-for-character against Cisco's published checksum before rebooting:

```text
core-sw1# dir flash:
core-sw1# verify /md5 flash:cat9k_iosxe.17.12.bin
```

(Check `verify ?` on modern IOS XE releases for SHA-512 support as well.)

### Critical restore distinction: `copy` merges vs `configure replace` replaces

| Restore command | Exact behavior on `running-config` |
|---|---|
| **`copy sftp://.../backup.cfg running-config`** | **MERGES** lines from the backup into the live config; **extra/unwanted lines already in RAM remain!** |
| **`configure replace flash:backup.cfg`** | **REPLACES** `running-config` completely so it matches the backup file identically, removing stray commands |

After verifying the restored running configuration, persist it to NVRAM with `copy running-config startup-config`. Before committing risky routing or ACL edits during a change window, stage a timed rollback safeguard: copy the known-good baseline to `flash:baseline.cfg`, verify differences with **`show archive config differences flash:baseline.cfg system:running-config`**, and apply **`configure replace flash:baseline.cfg`** (or enable **`configure terminal revert timer 5`** when making live edits so IOS XE automatically reverts `running-config` if you lock yourself out before running `configure confirm`).

### Exam-option differentiation: protocols, directions, and restore commands

- **Need encrypted single-file transfer without interactive directory listing**: choose **SCP** (`TCP 22`); choose **SFTP** (`TCP 22`) when interactive directory listing or resume is required.
- **TFTP (`UDP 69`) or FTP (`TCP 21/20`) selected for WAN config backup**: reject immediately because both transmit sensitive credentials or configuration payloads in **cleartext** (TFTP lacks both authentication and encryption).
- **Incoming `scp` push to IOS XE fails immediately despite valid local username**: check that `aaa new-model`, `aaa authentication login`, **`aaa authorization exec`**, and `ip scp server enable` are all configured together.
- **Need exact rollback removing stray commands added in RAM**: choose **`configure replace`**, never `copy ... running-config` (which only merges lines).

:::predict Predict before executing: what happens if you accidentally configured a bad ACL line in RAM and then run `copy sftp://10.0.0.30/good.cfg running-config`?
The bad ACL line **stays in `running-config`**. Copying a file into `running-config` **merges** commands rather than removing lines absent from the backup file. To roll back cleanly and remove unwanted commands, use **`configure replace`** (or overwrite `startup-config` and reload inside a maintenance window).
:::

:::warning Common SCP/SFTP and configuration management pitfalls
- **Running `ip scp server enable` without `aaa new-model` and `aaa authorization exec`**: incoming `scp` transfers fail authentication/authorization even with a valid `privilege 15` local user.
- **Using TFTP for IOS images thinking "only configs contain secrets"**: unauthenticated TFTP allows silent image tampering/corruption across the wire.
- **Skipping `dir flash:` and `verify /md5` before an upgrade window**: running out of flash space aborts transfers, and booting a corrupted `.bin` drops the router into ROMMON.
- **Embedding credentials inside `copy scp://user:pass@host/...` or `archive path`**: leaks passwords in command history, AAA accounting logs, and `show running-config`.
- **Confusing `copy ... running-config` (merge) with `configure replace` (exact rollback)**: leaves stale or broken config lines behind during incident recovery.
:::

:::exam-lens CCNA 200-301 v2.0 objective 4.2 secure file transfer checklist
- Compare TFTP (UDP 69, no auth/enc), FTP (TCP 21, cleartext creds/data), and SCP/SFTP (TCP 22 over SSH, encrypted auth + data).
- Configure IOS XE both as SCP/SFTP client (`copy scp://... flash:`, `archive` SFTP backup) and as SCP server (`aaa new-model`, `aaa authorization exec`, `ip scp server enable`).
- Verify flash capacity (`dir flash:`), verify image hashes (`verify /md5`), check SSH host fingerprints, and contrast `running-config` merge (`copy`) vs exact replacement (`configure replace`).
:::
