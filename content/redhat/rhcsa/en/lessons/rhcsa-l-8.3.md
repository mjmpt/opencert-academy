---
id: rhcsa-l-8.3
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-8.3]
lang: en
title: "Key-based SSH authentication"
summary: "Configure key-based SSH authentication with correct client keys, server authorised_keys, permissions, and daemon settings."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/ssh.1.html
    title: "ssh manual page (man7.org)"
    checked: 2026-12-11
    expect: ["Secure Shell", "remote"]
  - url: https://man7.org/linux/man-pages/man8/sudo.8.html
    title: "sudo manual page (man7.org)"
    checked: 2026-12-11
    expect: ["sudo", "user"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Password authentication works but policy demands keys only, and the first key rollout locks out two administrators whose private keys sit in the wrong place with wrong permissions. The administrator generates key pairs, installs public keys with correct ownership and modes, restricts server settings coherently, and proves passwordless login from a fresh shell while keeping a break-glass session open until verification completes. Key fluency prevents the classic self-lockout.

## What you need to know

### Key pairs split trust between client and server

ssh-keygen creates a key pair: the private key stays on the client, protected by file permissions and optionally a passphrase, while the public key is installed on the server. Authentication proves possession of the private key during the handshake without sending it. Modern types such as ed25519 offer strong security with short keys. Keys are per user and per client location; a key generated on one workstation does nothing for another. The rollout installs each administrator public key into the correct account authorised_keys file. Verification attempts passwordless login with BatchMode to prove keys alone suffice.

Private keys never leave the client. Public keys are data, private keys are identity.

### Permissions on SSH files are security requirements

The server enforces strict modes: ~/.ssh directory 700, authorized_keys 600, owned by the user. Loose permissions cause authentication refusal with verbose debug client logs showing the reason. Client private keys need 600 as well. Ownership must match the account. These checks are not ceremony; they are how the daemon trusts the environment holding the keys. Exam tasks plant one loose permission among correct files, graded by the login succeeding after correction. ssh -v output narrates offered keys and refusals when read carefully.

Mode 700 directory, 600 files, correct owner. Verbose client logs name the refusal.

### Server configuration decides what auth methods remain

sshd_config governs PubkeyAuthentication, PasswordAuthentication, PermitRootLogin, and AuthenticationMethods combinations. Reloading sshd after changes applies them without dropping existing sessions. Disabling password authentication before keys are proven locks everyone out, so the order is install keys, prove key login in a new session, then disable passwords and reload. PermitRootLogin settings decide whether root keys or passwords are accepted directly, with forced commands and jump hosts as refinements. Exam tasks check both the config lines and a successful key login, because either alone is half the requirement.

Prove key login first, then disable passwords. Order prevents self-lockout.

### Agent and passphrase handling complete daily use

ssh-agent holds decrypted private keys in memory after one passphrase entry, enabling many connections without repeated prompts. ssh-add lists loaded identities. Passphrases protect stolen laptop keys. Key files for automation use passphrase-less keys restricted by command forced options or source restrictions in authorised_keys. The rollout documents which administrators use agent-held passphrase keys and which automation identities use restricted keys. Verification from a clean environment simulates the next administrator onboarding path and exposes missing agent or key location problems before they become lockouts.

Agents make passphrase keys usable. Restricted automation keys limit blast radius by design.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the key-only SSH rollout and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Roll out key-only SSH access without locking anyone out.

1. Generate key pairs for administrators on their workstations.
2. Install public keys with correct ownership and 600 modes on servers.
3. Prove passwordless key login per administrator in fresh sessions.
4. Set server authentication policy and reload sshd.
5. Verify password authentication is refused and key login still succeeds, keeping a break-glass session until proven.

```bash
ssh-keygen -t ed25519 -f ~/.ssh/id_ed25519
ssh-copy-id -i ~/.ssh/id_ed25519.pub admin@server1
ssh -o BatchMode=yes -i ~/.ssh/id_ed25519 admin@server1 'whoami'
chmod 700 ~/.ssh; chmod 600 ~/.ssh/authorized_keys
sshd -T | grep -iE "pubkey|passwordauth|permitroot"
systemctl reload sshd
```

Key generation precedes installation, ssh-copy-id places the public key, and BatchMode login proves keys alone suffice before password policy changes. Permission modes are set explicitly because installers vary. sshd -T prints effective configuration after all includes, the authoritative verification view, and reload applies policy without killing the proving session.

| File | Mode | Why |
|---|---|---|
| ~/.ssh directory | 700 | Daemon strictness requirement |
| authorized_keys | 600 | Tamper resistance for trust roots |
| Private key client side | 600 | Identity theft prevention |
| sshd_config policy | Pubkey yes, password no | Enforced after proof |

## Common pitfalls

- **Disabling passwords before proving keys.** Self-lockout is the predictable outcome. Prove first, then restrict.
- **Loose SSH file permissions.** Daemon refuses silently from user perspective. Check modes and debug verbosely.
- **Private keys copied to servers.** Identity belongs on clients. Only public keys are installed.
- **Testing in the same session.** Existing connections mask broken new logins. Open fresh BatchMode sessions.
- **Ignoring effective config includes.** sshd -T shows the truth after drop-ins. Read effective values.

## Exam focus

- Generate and install SSH key pairs correctly per account.
- Set strict permissions on SSH client and server files.
- Configure sshd authentication policy in safe order.
- Prove passwordless login and refused passwords in fresh sessions.

## Summary

- The key-only ssh rollout comes first: read the current state before changing anything.
- **Key pairs split trust between client and server**: ssh-keygen creates a key pair: the private key stays on the client, protected by file permissions and optionally a passphrase, while the public key is installed on the server.
- **Permissions on SSH files are security requirements**: The server enforces strict modes: ~/.
- **Server configuration decides what auth methods remain**: sshd_config governs PubkeyAuthentication, PasswordAuthentication, PermitRootLogin, and AuthenticationMethods combinations.
- **Agent and passphrase handling complete daily use**: ssh-agent holds decrypted private keys in memory after one passphrase entry, enabling many connections without repeated prompts.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
