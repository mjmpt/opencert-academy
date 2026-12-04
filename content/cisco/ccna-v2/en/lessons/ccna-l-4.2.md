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

## Scenario

An internal audit finds that switch configurations are backed up nightly with TFTP across the WAN. The backups include password hashes, SNMP settings and the TACACS+ key, all sent in clear text, and the TFTP server accepts writes from anyone. In the same quarter, a new IOS XE image must be copied to 30 branch routers before an upgrade window. The network lead opens a ticket: "Move every backup and image copy to encrypted transfer, prove the image files are intact, and give me a restore procedure."

## What you need to know

### Why TFTP and FTP are not acceptable

| Protocol | Port | Authentication | Encryption |
|---|---|---|---|
| **TFTP** | UDP 69 | None | None |
| **FTP** | TCP 21 (control) | Username and password in clear text | None |
| **SCP** | TCP 22 (SSH) | SSH user | Yes, everything |
| **SFTP** | TCP 22 (SSH) | SSH user | Yes, everything |

SCP and SFTP both run over SSH, so the login and the file contents are encrypted. SCP is a simple copy. SFTP is a full file transfer protocol with directory listing and resume. For the exam, both are the secure choices.

### Prerequisites on the device

Both directions need working SSH on the device: hostname, domain name, RSA keys, SSH version 2, and a user with privilege 15, local or through AAA.

### Where configurations live

- **running-config** is in RAM and is what the device uses now.
- **startup-config** is in NVRAM and is loaded at boot.
- `copy running-config startup-config`, or `write memory`, saves the running configuration.
- Images and other files live in flash, shown as `flash:` or `bootflash:` depending on the platform.

### Device as SCP client

The device itself copies files to or from a server. The username goes in the URL, and the device prompts for the password. Do not put passwords in URLs or in the configuration.

```text
copy scp://netops@10.0.0.30/images/cat9k_iosxe.17.12.bin flash:
copy running-config sftp://netops@10.0.0.30/backups/core-sw1.cfg
```

### Device as SCP server

A management station pushes or pulls files to the device. The IOS SCP server uses AAA for login and for exec authorization, even when the users are local:

```text
aaa new-model
aaa authentication login default local
aaa authorization exec default local
ip scp server enable
```

From a Linux or macOS workstation:

```text
scp cat9k_iosxe.17.12.bin netops@10.0.0.11:flash:cat9k_iosxe.17.12.bin
```

### Comparing the two directions

| Need | Use |
|---|---|
| A central server collects backups from many devices on a schedule | Device as client (or the server pulls with device as SCP server) |
| An engineer pushes one image from a laptop | Device as SCP server |
| Automation tools copy images to many devices | Device as SCP server, driven by the tool |

### Checking integrity

A file can be corrupted in transit or tampered with. Before installing an image, compute its hash on the device and compare it with the value the vendor publishes:

```text
verify /md5 flash:cat9k_iosxe.17.12.bin
```

Many IOS XE releases also offer SHA-based options in `verify`; use `verify ?` to see what your release supports. Check free space with `dir flash:` before copying, because a copy that fills flash fails.

### SSH host keys and trust

The first time a workstation connects to a device over SSH, it shows the device's host key fingerprint and asks whether to trust it. Check the fingerprint against the device, for example with `show ip ssh` and the key display on the device, instead of accepting it blindly. If the key changes later without a known reason, such as a key regeneration during a planned change, stop and investigate, because a changed key can mean someone is intercepting the session. Automation tools should keep a known hosts list for the same reason.

### Space and file names in flash

Image files are large, and many devices keep the old image until the upgrade is confirmed. Before a copy, compare the file size with the free bytes in `dir flash:`. Use the exact file name the vendor publishes, so the hash check and later install commands refer to the same file.

## How it works in practice

### Nightly backups with the archive feature

The `archive` feature writes a copy of the configuration to a remote path whenever the configuration is saved:

```text
archive
 path sftp://netops@10.0.0.30/backups/$h-
 write-memory
```

`$h` inserts the hostname, so each device's backup has its own name. The team also schedules a pull from the backup server so devices that are rarely saved still get a nightly copy. The TFTP server is switched off at the end of the change.

### Copying the image to 30 routers

```text
Step 1  On a test router: dir flash:   (check free space)
Step 2  copy scp://netops@10.0.0.30/images/c8000v-17.12.bin flash:
Step 3  verify /md5 flash:c8000v-17.12.bin   (compare with vendor value)
Step 4  Record the hash in the change ticket
Step 5  Repeat for the remaining routers with the automation tool
Step 6  Upgrade inside the maintenance window, per the platform guide
```

The upgrade itself follows the platform's documented process, for example install mode on many IOS XE devices. The CCNA objective is the secure transfer and the check, not the full upgrade.

### Restoring a configuration

```text
copy sftp://netops@10.0.0.30/backups/core-sw1.cfg running-config
```

Copying into running-config **merges** the file with the current configuration; it does not remove lines that are not in the file. For a full replacement, IOS offers `configure replace` with a file path, which makes the running configuration match the file and removes extra lines. After a restore, save with `copy running-config startup-config`.

### Evidence for the audit

The team attaches a sample of the SFTP server log, the archive configuration from five devices, and the hash records for the new image. The finding is closed when the TFTP service is confirmed stopped.

## Common pitfalls

- **Keeping TFTP "just for images".** It still has no authentication or encryption.
- **Enabling the SCP server without AAA authorization.** The IOS SCP server needs exec authorization configured.
- **Typing a password into the URL.** Let the device prompt, or use keys in automation.
- **Skipping the hash check.** A corrupted image can fail at boot during the upgrade window.
- **Assuming copy to running-config replaces it.** It merges; use configure replace for a full replacement.

## Exam focus

- Explain why SCP and SFTP are preferred over TFTP and FTP.
- Know that SCP and SFTP use SSH on TCP 22.
- Configure a device as SCP server and use it as SCP or SFTP client.
- Back up and restore configurations, and know the difference between running and startup configuration.
- Verify image integrity with a hash before installing.

## Summary

- TFTP and FTP send data, and FTP credentials, in clear text; SCP and SFTP encrypt everything over SSH.
- The device can be an SCP client with `copy scp://` or an SCP server with `ip scp server enable`.
- The archive feature can send backups to an SFTP path when the configuration is saved.
- `verify /md5` checks an image against the vendor's published hash.
- Copying a file into running-config merges; configure replace replaces.
