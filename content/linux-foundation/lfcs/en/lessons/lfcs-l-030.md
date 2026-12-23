---
id: lfcs-l-030
exam: lfcs
objective_ids:
- lfcs-users-and-groups-1
lang: en
title: Create and change local accounts with controlled group access
summary: Apply local account changes while preserving primary-group, supplementary-group, and file-ownership expectations.
origin: ai-draft
sources:
- url: https://www.man7.org/linux/man-pages/man8/useradd.8.html
  title: useradd(8), Linux manual page
  checked: '2026-12-13'
  expect:
  - useradd command creates a new user account
  - The group name must exist
- url: https://www.man7.org/linux/man-pages/man8/usermod.8.html
  title: usermod(8), Linux manual page
  checked: '2026-12-13'
  expect:
  - Add the user to the supplementary group(s)
  - Any file from the user's home directory
- url: https://man7.org/linux/man-pages/man5/passwd.5%40%40shadow-utils.html
  title: passwd(5), Linux manual page
  checked: '2026-12-13'
  expect:
  - /etc/passwd contains one line for each user account
  - numerical user ID
- url: https://man7.org/linux/man-pages/man1/id.1.html
  title: "GNU coreutils id manual"
  checked: '2026-12-23'
  expect:
  - "for the current process"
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

:::brief One account with two approved roles
A small research lab is onboarding an analyst who needs a personal login and read access to a shared instrument log. The analyst should own a home directory, use the standard interactive shell, and join the existing `lab-readers` group without changing the primary group used by the home directory. You will create the account, grant the supplementary membership, and verify the resulting identity before the analyst signs in.
:::

## UIDs, primary and supplementary groups

### Local account records and numeric identity

Linux processes use numeric user IDs (UIDs) and group IDs (GIDs) for access checks. Names make those identities readable to administrators, but the kernel ultimately evaluates numeric ownership and group membership. The `/etc/passwd` file has one record per local account with fields for login name, password marker, UID, primary GID, comment, home directory, and login shell. On systems using shadow passwords, the password field commonly contains `x`; password hashes are stored separately in `/etc/shadow` with tighter access controls.

Do not edit these files directly for routine administration. Account tools update related records and apply system defaults. Manual edits can create duplicate IDs, malformed fields, inconsistent group membership, or mismatches between password and shadow records. For environments using LDAP, NIS, or another identity service, local commands may not be the authoritative place to create the account. Confirm the account source before changing it.

### Primary and supplementary groups

Every process has a primary GID and can have supplementary group IDs. A user's primary group is recorded in the passwd database. Supplementary membership is commonly listed in `/etc/group` and supplied to a new login session. File permissions may grant access to either group, so changing one role can change access to shared directories and files.

The `useradd -g` option selects an existing primary group. The `-G` option specifies supplementary groups during creation. `usermod -aG` appends a group membership. The append flag matters: `usermod -G` without `-a` replaces the user's current supplementary group list with the groups provided. Before using it, inspect current memberships and confirm the intended resulting set. Changes to group membership generally affect new login sessions; an already running process retains the credentials it received when it started.

Group creation and user creation have configurable defaults. On many systems, `useradd` creates a same-name user group by default, but `/etc/login.defs` and command options can alter that behavior. If a primary group is specified with `-g`, that group must already exist. Do not rely on a distribution default when a ticket requires a specific primary group. State it explicitly and verify the result.

### Home directories and ownership

The home-directory path recorded for an account does not always mean that the directory was created. `useradd -m` requests creation and copies initial files from a skeleton directory. The system-wide `CREATE_HOME` setting may affect defaults, and system accounts have different home creation behavior. For predictable human-account onboarding, make the intended choice explicit and inspect the resulting directory, owner, group, and permissions.

Changing a user's primary group later can update group ownership for files in the home directory under documented conditions. It does not automatically repair group ownership of files elsewhere. Supplementary membership also does not rewrite file ownership. A user added to `lab-readers` can access a file only if its directory traversal permissions, file mode or ACL, and any other access controls allow it. Account membership is one part of access, not a substitute for checking the resource permissions.

Numeric IDs matter across shared storage and backups. If two systems map the same UID to different people, a network filesystem may display misleading names or grant access according to the numeric owner. Avoid choosing a UID by hand unless the organization manages a coordinated range. The default allocator uses system configuration such as UID_MIN and existing accounts, which is safer for ordinary local onboarding.

| Account property | Typical administration | Operational consequence |
|---|---|---|
| UID | Allocated by `useradd`, optionally explicit with `-u` | Numeric owner used in file access checks |
| Primary group | `-g` at creation or `usermod -g` later | Default group identity for new processes and files |
| Supplementary groups | `-G` at creation, `usermod -aG` to append | Additional group-based access in new sessions |
| Home directory | `-m` creates it during `useradd` | Path, starter files, owner, and permissions need verification |
| Login shell | `-s` selects the program started for interactive login | Determines the user's normal command environment |

## Provision and check the new account

The ticket confirms `lab-readers` is a local group and asks for account `rchen`. First check whether the login or group already exists. `getent` queries the configured name-service view, which is useful when local files are not the only source. Review any existing account before attempting creation.

```sh
getent passwd rchen
getent group lab-readers
```

If the group is absent and the service owner authorizes a local group, create it using the site's normal GID allocation policy. Do not assign a copied numeric GID from an unrelated host without checking the central identity plan.

```sh
sudo groupadd lab-readers
```

Create the human account with a home directory, an explicit primary group, an explicit supplementary group, and the site's interactive shell. The command below assumes `/bin/bash` is the approved shell on this host.

```sh
sudo useradd -m -g users -G lab-readers -s /bin/bash rchen
```

The default account is created without a usable password when no password is supplied through the account tool. Set initial credentials through the organization's approved process, such as a secure interactive password workflow or identity provider. Avoid placing plaintext or encrypted password values on a command line, where process listings or shell history may expose them.

Verify the database record and the resolved group memberships. `id` shows the numeric UID, primary GID, and supplementary group identities known for the user. `getent` gives the system's name-service view. Check the home directory separately because a passwd entry alone does not establish that it exists or has appropriate ownership.

```sh
getent passwd rchen
id rchen
getent group lab-readers
stat -c '%U %G %a %n' /home/rchen
```

Suppose a follow-up ticket requests adding `lab-audit` while retaining `lab-readers`. Confirm both groups exist, then use append semantics:

```sh
sudo usermod -aG lab-audit rchen
id rchen
```

The user must start a new login session for the updated supplementary list to be assigned to new processes. Do not validate this change only from an already-open shell. If a service runs under the account, schedule a controlled restart or use the service's supported credential refresh procedure. Review files and directories that are intended to be shared, including execute permission on each parent directory. A group can appear in `id` while access still fails because the target path lacks the needed group permissions.

For offboarding, determine whether files must be retained, transferred, or archived before removing an account. Deleting a user does not find and clean up every file on every mounted filesystem. Search and document ownership according to retention policy. Do not force deletion merely because the account has running processes; identify the workloads and stop them through their normal controls.

GNU coreutils documents a useful distinction in `id`. Given a username, it looks up the named account. With no username, it reports credentials for the process running the command. After extending group membership, use the named-account query to verify the identity record and run `id` in a fresh session to verify its process groups. An old shell can still carry the previous credentials.

```oca-lab
{
  "id": "lfcs-030-account-check",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Verify both supplementary groups",
  "prompt": "Read-only terminal simulation after appending the second group to the account.",
  "promptText": "[learner@account-check ~]$",
  "hostTitle": "learner@account-check:~",
  "envBadge": "Simulation",
  "welcome": "Read-only terminal simulation after appending the second group to the account.",
  "tasks": [
    {
      "id": "lookup-groups",
      "prompt": "Show the account UID, primary group and supplementary groups for rchen.",
      "hint": "Run id with the username.",
      "accept": [
        "^id\\s+rchen$"
      ]
    }
  ],
  "commands": {
    "id rchen": "uid=1204(rchen) gid=100(users) groups=100(users),1301(lab-readers),1302(lab-audit)"
  }
}
```

## Group replacement and stale sessions

- **Replacing supplementary groups accidentally.** `usermod -G` sets the full list. Use `-aG` when the request is to add one group and preserve existing membership.
- **Assuming the home path exists.** The account record may name a home that was not created. Use `-m` when creation is required and inspect the directory afterward.
- **Confusing primary and supplementary groups.** A user's primary GID affects the account record and default process identity. Shared access often uses supplementary groups.
- **Expecting a live shell to gain new membership.** Existing processes keep their current credentials. Start a fresh session and verify with `id`.
- **Assuming group membership grants access by itself.** Check directory traversal and file modes or ACLs along the full path.
- **Deleting the account before reviewing its files.** Files outside the home may remain owned by its UID. Apply retention and ownership-transfer procedures first.

:::exam-lens Identity record versus running credentials
- Read the passwd account fields and distinguish UID, primary GID, home, and shell.
- Select options for home creation, primary group, and supplementary memberships.
- Preserve existing supplementary groups when adding a new membership.
- Verify an account through name-service lookup and numeric identity tools.
- Explain why a group change may require a new login session and why it does not change file ownership.
:::

## Verify actual account access

- Linux access checks use numeric UIDs and GIDs, while account databases associate those IDs with names.
- A primary group and supplementary groups serve different purposes and are changed with different intent.
- Use account tools instead of hand-editing passwd and group records.
- Verify account fields, membership, home ownership, and actual target permissions after a change.
- Review file retention and running processes before removing a local account.
