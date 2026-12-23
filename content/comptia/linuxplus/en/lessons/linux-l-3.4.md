---
id: linux-l-3.4
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-3.4]
lang: en
title: "Account hardening and password best practices"
summary: "Harden local and remote accounts with strong authentication, aging policies, lockout awareness, and SSH key management."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man5/shadow.5.html
    title: "shadow manual page (man7.org)"
    checked: 2026-12-09
    expect: ["shadow", "password"]
  - url: https://man7.org/linux/man-pages/man1/ssh.1.html
    title: "ssh manual page (man7.org)"
    checked: 2026-12-09
    expect: ["Secure Shell", "remote"]
  - url: https://man7.org/linux/man-pages/man8/sudo.8.html
    title: "sudo manual page (man7.org)"
    checked: 2026-12-09
    expect: ["sudo", "user"]
  - url: https://man7.org/linux/man-pages/man8/pam_faillock.8.html
    title: "Linux-PAM account failure module reference"
    checked: 2026-12-23
    expect:
      - "different from the pam_tally2 module setup"
  - url: https://man7.org/linux/man-pages/man8/faillock.8.html
    title: "Linux-PAM failure records utility"
    checked: 2026-12-23
    expect:
      - "faillock"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Replace shared access with managed individual accounts
An audit finds shared administrator passwords, a service account with a password that never expires, and SSH private keys copied between laptops without passphrases. The account hardening ticket must set password aging for human accounts, lock unused accounts, require new passwords at next login for shared credentials after rotation, and document SSH key handling for administrators. The team also needs guidance on sudo password prompts and on removing a departed administrators access completely, including keys, sudo rules, and group memberships, without breaking service accounts that share names in scripts.
:::

## Password lifecycle, login controls and key custody

### Password aging and multifactor authentication

**Password strength and storage**: Strong passwords are long unique passphrases hashed in /etc/shadow with modern one way functions, never stored in scripts or tickets. chage -l shows aging fields per account, and passwd -e forces a change at next login after a suspected compromise. Rotate shared passwords and force change with passwd -e.

**Aging policy**: chage sets maximum days between changes, minimum days, warning periods, and account expiry dates in the shadow entry. Aging applies human accountability, while service accounts often use locked passwords plus key or token authentication instead. Separate human aging from service account handling.

**Locking and disabling**: passwd -l prefixes the hash to lock password login, chage -E 0 expires the account, and usermod -L does the same locking through account tools. Key based SSH access must also be removed or disabled when departure is permanent, because locking the password does not remove authorized_keys entries. Remove keys and sudo rights on departure.

| Control | Command | Effect |
|---|---|---|
| Force password change | passwd -e user | Change at next login |
| Set aging | chage -M 90 user | Expires in 90 days |
| Lock account | passwd -l user | Password login refused |
| Key permissions | chmod 700 and 600 | SSH accepts keys |

### Service accounts and SSH identities

**SSH key management**: Private keys stay on the administrator device protected by a passphrase managed by an agent, public keys are installed in ~/.ssh/authorized_keys with mode 600 and directory mode 700. Copying a private key between machines destroys accountability because actions cannot be attributed to one person. Share public keys, never private keys.

**Sudo accountability**: Sudo prompts for the invoking users password by default and logs commands through the journal and audit subsystem. NOPASSWD entries remove that checkpoint and should be reserved for tightly scoped automation commands with absolute paths. Avoid broad NOPASSWD grants.

**Session and login controls**: PAM modules can enforce password quality, history, and limits such as concurrent sessions, configured in /etc/pam.d and /etc/security/limits.conf. Fail2ban style tools may throttle repeated SSH failures, complementing rather than replacing strong authentication. Pair PAM policy with network throttling where needed.

## Review and enforce the approved restrictions

Inspect aging, force a password change at next login, set a 90 day maximum with a seven day warning, and prepare a restrictive .ssh directory for key based access.

```bash
sudo chage -l contractor1
sudo passwd -e contractor1
sudo chage -M 90 -W 7 contractor1
sudo install -d -m 0700 -o contractor1 -g "$(id -gn contractor1)" /home/contractor1/.ssh
# On the approved client device, as the individual operator:
ssh-keygen -t ed25519 -f "$HOME/.ssh/id_ed25519_company"
```

chage -l prints the password and account aging fields so policy decisions rest on current values rather than guesses. passwd -e marks the shared credential for forced change, and chage -M 90 with -W 7 then bounds future passwords to ninety days with a week of warnings, which matches the audit finding. Creating the .ssh directory with mode 700 owned by the account prevents the permission failures that make SSH reject keys, and generating the Ed25519 key pair as the individual on the approved client lets that device retain private key custody. Only the public key is installed on the server, an accountability point the ticket must state explicitly. Departure handling reverses the hardening in order: remove sudo rules, remove authorized keys, lock the password, expire the account, and rotate any shared secrets the person knew. Exam scenarios test the difference between locking a password and removing keys, between aging a human password and locking a service account, and between passphrase protected keys and copied private keys with no protection. They also test sudo prompt behaviour, where NOPASSWD is acceptable only for narrow automation and never as a convenience default for administrators.

### Inspect the configured account control

Modern Linux-PAM documents `pam_faillock` and a separate configuration file, `/etc/security/faillock.conf`. The placement of its modules in the PAM stack differs from older `pam_tally2` guidance. Before changing the threshold, identify how your distribution generates or manages its PAM profiles and check that the login path uses the intended stack. Review the conditions for resetting the counter and recovery under the site's access policy.

```console
$ sudo faillock --user contractor1
```

The account name is illustrative. The query reads the failure tally and is appropriate during a review of a supported pam_faillock deployment. Existing entries reflect configuration, service use and retention. An empty tally may mean there have been no recorded events in that interval, or the login application used a different path. Check which PAM service was tested and correlate the result with authorized authentication logs. Do not generate repeated failures against a production administrator account to prove the policy works. Use a disposable test identity under the change plan.

For credential replacement, let the individual generate and protect the private key on the approved client device, and deliver only the public key for enrollment under the correct identity. Confirm that obsolete public keys were removed from every intended service and test the new key before withdrawing a recovery path. Check destination ownership and permissions against the installed SSH policy. A password lock alone cannot prove a public key or other authenticated service has been revoked.

Expiration settings belong to an approved policy and can vary by account type. A service that never supports interactive login may need a locked password and a documented noninteractive identity. A departing human user needs access removed across local, remote and managed authentication sources. Record the distinction when reviewing compliance so changing a date does not get mistaken for revoking credentials that live somewhere else.

## Password locks and other login methods

- **Sharing private SSH keys.** Accountability requires one private key per person and device.
- **Locking the password but leaving keys.** Authorized keys still permit key login until removed.
- **Storing passwords in scripts.** Use locked service accounts and protected credential stores.
- **Setting aging on service accounts blindly.** Locked passwords plus keys suit services better.
- **Forgetting sudo removal on departure.** Group membership and sudoers entries persist after passwd -l.

:::exam-lens Distinguish local aging from service account policy
Distinguish password aging and account expiration from public key revocation. Verify PAM counters in the stack actually used by the target login service.
:::

## Record authorized access and offboarding

- Password strength and storage: Rotate shared passwords and force change with passwd -e.
- Aging policy: Separate human aging from service account handling.
- Locking and disabling: Remove keys and sudo rights on departure.
- SSH key management: Share public keys, never private keys.
- Sudo accountability: Avoid broad NOPASSWD grants.
