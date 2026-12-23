---
id: lfcs-l-033
exam: lfcs
exam_version: No version identifier published on the current official pages checked
objective_ids:
- lfcs-users-and-groups-4
lang: en
title: Grant precise file access with POSIX ACLs
summary: Use access and default ACLs to grant named users and groups specific file access, then verify the effective
  permissions and inheritance.
origin: ai-draft
sources:
- url: https://man7.org/linux/man-pages/man5/acl.5.html
  title: acl(5), Linux manual page
  checked: '2026-12-13'
  expect:
  - Every object can be thought of as having associated with it an ACL
  - a directory may have an associated ACL
- url: https://man7.org/linux/man-pages/man1/setfacl.1.html
  title: setfacl(1), Linux manual page
  checked: '2026-12-13'
  expect:
  - All operations apply to the Default ACL
  - default behavior of setfacl changes as follows
- url: https://man7.org/linux/man-pages/man1/getfacl.1.html
  title: "getfacl effective rights display"
  checked: '2026-12-23'
  expect:
  - "Print all effective rights comments"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Read access to an intake directory
A small medical records provider keeps scanned intake forms in `/srv/intake`. The directory owner is the service account, while two rotating auditors need read access and the intake team needs to keep creating files. The audit found that administrators had been changing the group mode bits to accommodate one person, accidentally granting access to every member of a broad group. The change ticket asks for individual and group access without changing ownership or widening access to other users.
:::

## Access ACL, default ACL and effective mask

### Access ACLs add named principals

Traditional Unix mode bits describe permissions for the owner, owning group, and everyone else. A POSIX access control list can add entries for named users and named groups. Each entry grants read, write, and execute permissions on one file or directory. It does not replace the ordinary ownership model. It adds more precise decisions to that model.

An ACL is checked using the process credentials, including its effective user ID, effective group ID, and supplementary groups. A named user entry can match the effective user. A group entry can match any applicable group. If no specific entry grants access, the owning group or other entry may apply. A matching entry that lacks a requested permission does not mean the kernel should fall through to a broader entry and grant it. Administrators should reason about the matching entry and its effective permissions, then test as the intended account.

The ACL mask is easy to misread. It limits the effective permissions of named users, named groups, and the owning-group entry. It does not limit the file owner entry or the other entry. For example, `user:auditor:rwx` combined with `mask::r--` gives the auditor effective read permission, not write or execute. `getfacl` displays an `effective:` comment when the stored entry is reduced by the mask. The entry may look generous while its effective rights are narrower.

### Access and default are different

An access ACL governs the current object. A directory can also have a default ACL. That default is a template used when objects are created beneath the directory. It does not retroactively alter existing files. When a child is created, the inherited ACL is constrained by the mode requested by the program that creates it. A default ACL therefore does not guarantee that every future file is executable or writable if the creating program requests more restrictive mode bits.

A file may have only an access ACL. A directory can have both. The `getfacl` output labels default entries with `default:`. To change only the future inheritance policy, use `setfacl -d`. To recursively update current objects, use a deliberate recursive command after reviewing the tree. Do not confuse these operations: a default rule for tomorrow does not fix a permission problem on yesterday's files.

### The mask and mode display

When an ACL contains named user or group entries, the mask is required. `setfacl` normally recalculates it as the union of permissions in the affected entries. That behavior can restore permissions that an administrator had intentionally constrained, so inspect the result after editing. The group permission shown by a basic `ls -l` listing corresponds to the ACL mask when an extended ACL is present. It may not equal the owning group's effective permission. The `+` after the mode is a sign that an extended ACL exists, not proof that a particular user can access the file.

| Requirement | ACL operation | What it changes |
|---|---|---|
| Give one existing user read access to a file | Access entry, such as `u:auditor:r` | The current file's access ACL |
| Give a team read and execute access to a directory | Named group access entry | The current directory's ACL |
| Set policy for newly created children | Default entry, such as `d:g:reviewers:rx` | The directory's inheritance template |
| Remove a named user entry | `setfacl -x u:auditor` | Only that entry on the selected object |
| Remove extended entries | `setfacl -b` | All extended access entries, retaining base entries |

### Directory traversal matters

Read permission on a directory allows listing its names. Execute permission allows searching or traversing it when the caller knows a name. A user who can read a file but cannot traverse one of its parent directories still cannot reach that file by pathname. Conversely, execute on a directory is not permission to read the contents of every file. For a shared tree, inspect each parent directory and the target objects. ACLs do not bypass mount options, mandatory access controls, or application-level checks.

## Inspect the permissions granted on a single file

The provider has a dedicated `intake-reviewers` group. Auditors need to inspect existing intake documents, and new documents under this directory should inherit group read access. The service account remains owner. First inspect the current policy and verify the group exists:

```sh
getent group intake-reviewers
namei -l /srv/intake
getfacl -p /srv/intake
```

If the group is absent, stop and resolve directory membership through the identity owner. Do not create a local group with the same spelling as a directory group without checking name-service resolution. Then add group read and traversal permission to the current directory and set the default group entry for future descendants:

```sh
setfacl -m g:intake-reviewers:rx /srv/intake
setfacl -m d:g:intake-reviewers:rx /srv/intake
getfacl -p /srv/intake
```

The first command lets group members list and traverse the directory. It does not grant access to existing files inside it. The second command sets the default ACL template. Its inherited file permissions will still be limited by each file creator's requested mode. If existing documents require access, enumerate the actual tree, review symlinks and mount boundaries, and apply a targeted recursive ACL to the intended files and directories. A blanket recursive write grant would exceed the ticket.

For one named auditor who needs read access to a single file, add a separate user entry and verify effective rights:

```sh
setfacl -m u:lee:r-- /srv/intake/2026-12-13/form-0042.pdf
getfacl -p /srv/intake/2026-12-13/form-0042.pdf
sudo -u lee test -r /srv/intake/2026-12-13/form-0042.pdf
```

The `test` command checks the kernel's access decision for that path under the target account. It is not a substitute for application testing, but it catches common parent traversal and ACL mistakes. Keep the change record with the exact path and account tested. If the ACL output shows `user:lee:r--` but an effective permission comment shows no read access, inspect the mask and update it only after confirming the other named entries should receive the resulting permissions.

To remove Lee's grant later, remove only that entry. Avoid `-b` when the directory has other intentional named entries:

```sh
setfacl -x u:lee /srv/intake/2026-12-13/form-0042.pdf
getfacl -p /srv/intake/2026-12-13/form-0042.pdf
```

For a default policy, remove the one default group entry with `setfacl -x d:g:intake-reviewers /srv/intake`. Use `setfacl -k` only when the intent is to remove the directory's entire default ACL. Make the smallest change that matches the approved request.

The ACL utilities manual documents `getfacl -e`, which prints an effective rights comment even when it matches the ACL entry. In the simulated audit sample, Lee's named user entry and its effective rights both show `r--`. The restrictive mask also limits the owning group entry. The final access check still needs the file's parent directories to permit traversal under Lee's identity.

```oca-lab
{
  "id": "lfcs-033-intake",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Read effective rights on the intake form",
  "prompt": "Read-only terminal simulation of a file ACL.",
  "promptText": "[learner@intake ~]$",
  "hostTitle": "learner@intake:~",
  "envBadge": "Simulation",
  "welcome": "Read-only terminal simulation of a file ACL.",
  "tasks": [
    {
      "id": "effective-rights",
      "prompt": "Report every effective ACL right and preserve the absolute pathname.",
      "hint": "Use getfacl with -p and -e in that order.",
      "accept": [
        "^getfacl\\s+\\-p\\s+\\-e\\s+/srv/intake/2026\\-12\\-13/form\\-0042\\.pdf$"
      ]
    }
  ],
  "commands": {
    "getfacl -p -e /srv/intake/2026-12-13/form-0042.pdf": "# file: /srv/intake/2026-12-13/form-0042.pdf\n# owner: root\n# group: records\nuser::rw-\nuser:lee:r--\t#effective:r--\ngroup::rw-\t#effective:r--\nmask::r--\nother::---"
  }
}
```

## Masks, parent traversal and default inheritance

- **Treating `ls -l` as the full policy.** Use `getfacl` to see named entries, masks, and default entries.
- **Assuming the mask is descriptive only.** Check the `effective:` permissions because the mask caps several ACL entry types.
- **Setting only a default ACL.** Existing files keep their current ACLs; handle current objects separately.
- **Granting read without directory search.** Verify execute permission on every parent path component.
- **Using `setfacl -b` for one departing user.** Remove only the named entry so unrelated grants remain.
- **Assuming inheritance ignores creator modes.** Confirm the resulting ACL on files created by the actual service process.

:::exam-lens Read effective permissions
- Distinguish an access ACL from a directory default ACL.
- Explain how the ACL mask changes effective permissions for named users and groups.
- Select `getfacl`, `setfacl -m`, `setfacl -x`, and default ACL operations for a precise change.
- Diagnose why a user can read a file ACL entry but still cannot reach the file through its parent directories.
:::

## Confirm allowed access for the intended user

- Access ACLs add named user and group permissions to the owner, group, and other model.
- The ACL mask can reduce effective rights even when an entry stores broader permissions.
- Default ACLs affect child creation, while existing objects need their own access ACL changes.
- Directory traversal, identity resolution, and other access controls still affect the final result.
- Inspect before and after each ACL change, then test with the intended account.
