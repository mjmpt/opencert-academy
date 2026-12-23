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
- **`flash:` / `bootflash:`**: persistent storage holding IOS XE `.bin` images and archived `.cfg` files (always check free space first via **`dir flash:`** before copying a large image).

## Configuring Cisco IOS XE as SCP/SFTP Client vs SCP Server

Both directions require working **SSHv2** (`hostname`, `ip domain name`, RSA keys, `ip ssh version 2`) and a **privilege 15** user account.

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

From an admin workstation (always verify the device's SSH host key fingerprint via `show ip ssh` on first connect; a sudden unexpected host-key change signals potential MITM interception):

```bash
scp cat9k_iosxe.17.12.bin netops@10.0.0.11:flash:cat9k_iosxe.17.12.bin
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

After verifying the restored running configuration, persist it to NVRAM with `copy running-config startup-config`.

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
