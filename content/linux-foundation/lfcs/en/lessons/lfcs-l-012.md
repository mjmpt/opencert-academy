---
id: lfcs-l-012
exam: lfcs
objective_ids:
- lfcs-networking-4
lang: en
title: Configure OpenSSH access with tested client and server policy
summary: Apply scoped SSH client and daemon settings, validate their effective behavior, and protect access during
  a server change.
origin: ai-draft
sources:
- url: https://man.openbsd.org/ssh_config
  title: ssh_config(5), OpenBSD manual pages
  checked: '2026-12-13'
  expect:
  - "ssh(1) obtains configuration data from the following sources in the following order"
  - "the first specified value will be used"
- url: https://man.openbsd.org/sshd_config
  title: sshd_config(5), OpenBSD manual pages
  checked: '2026-12-13'
  expect:
  - "reads configuration data from /etc/ssh/sshd_config"
  - "the first obtained value will be used"
- url: https://www.openssh.org/manual.html
  title: OpenSSH manual pages index
  checked: '2026-12-13'
  expect:
  - "The daemon that permits you to log in"
- url: https://man.openbsd.org/sshd.8#T
  title: "OpenSSH daemon extended test mode"
  checked: '2026-12-23'
  expect:
  - "Extended test mode"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: No version identifier published on the current official pages checked
---

:::brief An SSH policy change needs a verified fallback
A healthcare software team is moving administrator access to named accounts and public keys. A change request also asks that a service account connect through a bastion using a non-default port. The Linux administrator must configure both ends of the connection, verify the effective settings, and avoid locking out the only active maintenance session.
:::

## Client and server policy, identities and rule scope

### Client policy and server policy are separate

The OpenSSH client program `ssh` reads client configuration. The client file is commonly `~/.ssh/config` for one user or `/etc/ssh/ssh_config` for system-wide defaults. The daemon `sshd` reads server configuration, commonly `/etc/ssh/sshd_config`. Client directives control how a connection is initiated. Server directives control which connections and authentication methods the daemon accepts.

Client configuration is read from command-line options, the user's file, and then the system-wide file. For most directives, the first obtained value is used. Place host-specific sections before broad defaults so a general value does not take effect first. The `Host` pattern selects destinations by the name supplied to `ssh`; it does not change DNS or server identity. A dedicated alias helps keep a port, user, and identity selection together:

```sshconfig
Host inventory-bastion
    HostName bastion.example.net
    User ops
    Port 2222
    IdentityFile ~/.ssh/ops_ed25519
    IdentitiesOnly yes
```

`IdentitiesOnly yes` tells the client to use configured identity files rather than offering every key from an agent. This can prevent confusing authentication attempts when a user has many loaded keys. It does not install a public key on the server and does not guarantee that the matching private key is usable.

### Keys establish user authentication, host keys establish server identity

An SSH client key pair has a private key kept by the user and a public key installed for an authorized account on the server. Protect the private key with suitable local permissions and a passphrase when operationally appropriate. The server's host key serves a different purpose: it lets clients detect whether the server identity has changed. A host-key warning must be investigated through a trusted channel, such as a documented rebuild or rotation record. Blindly deleting the known-host entry removes the signal without establishing that the new key belongs to the intended server.

On Unix systems, `ssh-keygen -t ed25519 -C "ops workstation"` creates a key pair using a current OpenSSH key type. The public key can be installed by an approved process, then tested with `ssh -o BatchMode=yes inventory-bastion true`. A successful key authentication does not bypass server account restrictions, firewall rules, or PAM policy. Test the actual named account and intended source network.

### Server directives have ordering and scope

The daemon configuration consists of keyword and argument pairs. For many directives, the first obtained value applies. `Include` can load additional files. `Match` sections can apply supported settings based on criteria such as user, group, address, or local port. An administrator should inspect the package's include layout before editing because distributions commonly use drop-in directories, and a later setting may not override an earlier value as expected.

Server controls should reflect the access design. `AllowGroups ssh-admins` can limit logins to an approved group. `PasswordAuthentication no` disables password authentication for SSH when key-based access is ready and tested. `PermitRootLogin no` prevents direct root login. These settings are examples, not universal defaults for every distribution or recovery design. Confirm an alternate administrative path and policy owner before disabling a method.

| Need | Client-side control | Server-side control | Validation |
|---|---|---|---|
| Select the destination port | `Port` in a `Host` block or `-p` | `Port` and listener/firewall configuration | `ssh -v` and `ss -ltn` on the server |
| Select an account key | `User`, `IdentityFile`, `IdentitiesOnly` | `PubkeyAuthentication`, authorized key location | Test as the named user with verbose client output |
| Restrict who can log in | Client cannot enforce server authorization | `AllowUsers` or `AllowGroups` | Test allowed and denied accounts through approved access |
| Apply settings to a subset | `Host` pattern | `Match` criteria | Inspect effective configuration for matching inputs |

### Validate syntax and effective configuration

Use the installed host's own OpenSSH version and service manager. `sshd -t` checks server configuration syntax and key sanity without starting a second daemon. On implementations that support it, `sshd -T` prints effective settings; options such as `-C user=...,addr=...,host=...` can evaluate conditional configuration for a connection context. Check the local manual page because options and defaults can vary by version. For the client, `ssh -G inventory-bastion` prints evaluated configuration, while `ssh -v` shows connection and authentication negotiation details.

Syntax validation is necessary but does not prove a firewall permits the port, the service is listening on the intended address, or the user's key is authorized. Confirm the daemon's actual unit name and reload behavior for the distribution. Keep an existing session open while testing a second session from the real administrative network. If the test fails, restore the previous file or use the documented console recovery path.

## Validate the effective server policy before reloading

The team has approved port 2222 on a bastion and key-only access for group `ssh-admins`. First verify group membership and current access through the console or a second administrator. Back up the daemon file according to the host's change procedure. Inspect existing `Include` directives and drop-ins before adding policy. On a host whose configuration is managed in `/etc/ssh/sshd_config`, a scoped baseline might look like this:

```text
Port 2222
PermitRootLogin no
PubkeyAuthentication yes
PasswordAuthentication no
AllowGroups ssh-admins
```

Do not paste this blindly over a distribution-managed file. Confirm there is no earlier conflicting directive and that the `ssh-admins` group contains the intended operators. Validate before applying:

```sh
sudo sshd -t
sudo sshd -T | grep -E '^(port|permitrootlogin|pubkeyauthentication|passwordauthentication|allowgroups) '
sudo ss -ltnp
```

The output should show the intended effective values, and the listener should be bound where the network design expects. If the service currently listens only on another port, ensure the firewall and upstream security controls have a coordinated rule before reloading. A syntax-valid daemon that cannot be reached is still an outage.

Open a second terminal from the approved administrator workstation and test the alias. Keep the existing session until the new session authenticates and reaches the expected account:

```sh
ssh -vv inventory-bastion
```

The verbose output helps distinguish name resolution, TCP connection, host key verification, key offering, and account authorization. It may include usernames and host details, so redact it before attaching it to a broadly visible ticket. If host-key verification reports a changed key, stop and compare the fingerprint with the approved rebuild record. Do not disable host-key checking to make the test pass.

If the client appears to offer an unexpected key, print its evaluated options and narrow the host block:

```sh
ssh -G inventory-bastion | grep -E '^(hostname|user|port|identityfile|identitiesonly) '
ssh -o IdentitiesOnly=yes -i ~/.ssh/ops_ed25519 -p 2222 ops@bastion.example.net
```

Once the new path works, reload the correct service using the distribution's service manager and verify its status and logs. A reload is generally preferred for a configuration change when supported, but confirm the unit's behavior locally. Keep a rollback copy and record the tested source network, account, port, and time. Then run one fresh login after the reload. A connection that was already open before a policy change does not prove new logins work.

For automation, use a separate account and key. Never copy a human administrator's private key to a service. Test any forced command or forwarding restriction before deployment, and remove the account through the normal access inventory when retired.

The OpenSSH daemon manual separates `-t` from `-T`. Syntax and host key checks run with `-t`. Extended test mode `-T` also prints the effective configuration. With `-C`, use the intended login identity and source address so a matching rule is applied in the test. Compare the account approved for the change against the actual console session parameters. Review all authentication methods relevant to the policy because keyboard-interactive and password are separate options. A validated effective config still needs a second login test during the change window.

## SSH policy and session risks

- **Editing only the client when the server rejects the request.** Client preferences do not grant server-side authorization.
- **Editing only the server when the client uses the wrong identity or port.** Inspect the evaluated client configuration with `ssh -G`.
- **Assuming the last directive always wins.** OpenSSH commonly uses the first obtained value; inspect includes and ordering.
- **Disabling password access before proving key access.** Test a second session through the intended route before closing recovery access.
- **Ignoring a host-key warning.** Verify the replacement fingerprint through an independent trusted record.
- **Relying on syntax validation alone.** Confirm the listener, firewall path, account authorization, and a new login.

:::exam-lens OpenSSH configuration selection
- Distinguish client configuration from server daemon configuration.
- Configure destination, port, user, and identity selection in a client host block.
- Apply server authentication and account restrictions with awareness of directive order and `Match` scope.
- Validate syntax and effective settings before reloading, then test a new connection.
:::

## Verify the authorized login

- `ssh` client settings and `sshd` server settings solve different parts of an access problem.
- Client configuration order and server directive ordering can affect the effective value.
- Public keys authenticate users, while host keys help clients verify server identity.
- `ssh -G`, `ssh -v`, `sshd -t`, and effective daemon configuration output answer different validation questions.
- Preserve a working recovery path and verify a fresh login before ending a change window.
