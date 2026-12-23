---
id: rhcsa-l-7.2
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-7.2]
lang: en
title: "Local groups and memberships"
summary: "Create, delete, and modify local groups and group memberships, distinguishing primary from supplementary groups."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/groupadd.8.html
    title: "groupadd manual page (man7.org)"
    checked: 2026-12-11
    expect: ["Groupnames may only be up to 32 characters long", "groupadd"]
  - url: https://man7.org/linux/man-pages/man8/useradd.8.html
    title: "useradd manual page (man7.org)"
    checked: 2026-12-11
    expect: ["user account", "shell"]
  - url: https://man7.org/linux/man-pages/man1/id.1.html
    title: "GNU coreutils id current process and account lookup"
    checked: 2026-12-23
    expect:
      - "for the current process"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Collaboration Ticket: Shared Project Group & Setgid Directory Setup
Engineering needs a shared workspace at `/srv/project` owned by a new group `projectdev` (GID `3100`). Three developers (`alice`, `bob`, `carol`) must collaborate inside `/srv/project` so every new file automatically belongs to `projectdev`, nobody can delete another teammate's files inside `/srv/project`, and existing `operations` memberships stay untouched. Earlier this month, a hasty `usermod -G` command wiped a developer's `operations` group silently.
:::

## Primary groups vs supplementary groups

On RHEL, every user account belongs to **exactly one primary group** (recorded by numeric GID in field 4 of `/etc/passwd`) and **zero or more supplementary groups** (listed by username in `/etc/group`):

| Group membership type | Where stored | Default effect on new files | Command to change |
|---|---|---|---|
| **Primary group** | `/etc/passwd` (GID col 4) | Assigned as group owner of every new file created by that user (unless parent dir has `setgid`) | `usermod -g <group> <user>` |
| **Supplementary group** | `/etc/group` | Grants access to resources owned by that group without altering default file group | **`usermod -aG <group> <user>`** (append) or `gpasswd -a <user> <group>` |

### Managing group objects cleanly

- **Create**: `sudo groupadd -g 3100 projectdev` (`-g` sets an explicit GID; `-r` creates a system group).
- **Modify**: `sudo groupmod -n newname oldname` (rename) or `sudo groupmod -g 3200 projectdev` (change GID; remember to update existing file GIDs outside `/home` with `find / -gid 3100 -exec chgrp projectdev {} +`).
- **Remove a single user from one supplementary group cleanly**: `sudo gpasswd -d alice projectdev` (much safer than retyping the entire list for `usermod -G`!).
- **Delete a group**: `sudo groupdel oldgroup` (Linux refuses to delete a group while it remains any user's **primary group**; reassign primary groups with `usermod -g` first).
- **Inspect authoritative membership**: `getent group projectdev` and `id alice`.

## Building self-maintaining shared directories with special bits

Standard `0770` permissions alone break team collaboration because files created by `alice` default to `alice:alice`, blocking `bob` from editing them, while group write on a directory lets `bob` accidentally delete `alice`'s files. Combine **group ownership** with RHEL's three **special permission bits** (the leading octal digit before `rwx`):

| Special bit | Octal | Symbolic | Effect on directories (and files) |
|---|---|---|---|
| **SetUID (`s` in `u`)** | `4000` | `u+s` | Executable runs with file owner's EUID (e.g., `/usr/bin/passwd`); no standard effect on Linux dirs |
| **SetGID (`s` in `g`)** | **`2000`** | **`g+s`** | **New files and subdirectories created inside inherit the directory's group (`projectdev`)** (and new subdirs inherit setgid too) |
| **Sticky bit (`t` in `o`)** | **`1000`** | **`o+t`** | **Inside a shared writable directory, users can delete or rename only files they personally own** (or directory owner / `root`), just like `/tmp` (`1777`) |

Combining **SetGID (`2`) + Sticky (`1`) = `3`** gives **`chmod 3770 /srv/project`** (`drwxrws--T` or `drwxrwsr-t` for `3775`). Note the capitalization cue in `ls -l`: lowercase **`s`/`t`** means the underlying `x` bit is set (normal); uppercase **`S`/`T`** warns that `x` is missing.

## Executing and testing the shared `/srv/project` workflow

```bash
# 1. Create the group with explicit GID and verify
sudo groupadd -g 3100 projectdev
getent group projectdev

# 2. Append engineers as supplementary members WITHOUT wiping existing groups
for u in alice bob carol; do
  sudo usermod -aG projectdev "$u"
  id "$u"
done

# 3. Create /srv/project with group ownership, setgid, and sticky bit
sudo mkdir -p /srv/project
sudo chgrp projectdev /srv/project
sudo chmod 3770 /srv/project
ls -ld /srv/project
# Expected: drwxrws--T. 2 root projectdev ... /srv/project
# (Wait: 3770 has no o+x, so T is uppercase only for others; for group, s is lowercase because g+x is set!)

# 4. Prove group inheritance & sticky deletion protection in fresh user sessions
sudo -u alice touch /srv/project/spec.txt
ls -l /srv/project/spec.txt
# Expected group owner: projectdev (inherited from setgid, NOT alice!)

sudo -u bob rm /srv/project/spec.txt && echo "UNEXPECTED" || echo "Sticky bit blocked bob from deleting alice's file"
```

Remember that adding a user to a new group via `usermod -aG` takes effect on **fresh logins** (or via `newgrp projectdev` in an active shell); an already-open SSH session still carries the old credential token until the user logs out and back in.

## Quick reference: group & special-bit verification

| Requirement | Command | Expected proof |
|---|---|---|
| Group exists with GID 3100 | `getent group projectdev` | `projectdev:x:3100:alice,bob,carol` |
| User kept prior groups | `id alice` | Lists both prior groups and `projectdev` |
| Group inheritance active | `ls -ld /srv/project` | `g+s` (`rws` in group triplet) |
| Deletion restricted to owners | `ls -ld /srv/project` | Sticky `t`/`T` in last position |

## Observe identity, group inheritance and file access independently

The GNU id manual distinguishes a named account lookup from the credentials of the process that runs the command. If a team member has just been added to the shared project group, compare `id alice` with `id` inside Alice's fresh login session. An older process can retain the original supplementary group list even while a named lookup sees the updated membership.

```console
$ getent group projectdev
$ id alice
$ stat -c '%A %a %U %G %n' /srv/project
```

The group entry's explicit member list need not include users whose primary GID is the group. Confirm the account's primary group separately. On a shared setgid directory, new files normally inherit the directory group. That choice alone does not make the file group-writable. The application's requested creation mode and umask or inherited ACL still affect the final access. Test a new file under the intended user and inspect both group ownership and mode.

The sticky bit controls deletion or renaming of entries in a writable directory. It does not prevent an authorized writer from modifying file contents in place. If project collaborators are supposed to edit the same file, a shared group and appropriate creation policy may be expected. If the policy instead forbids editing, configure the file permission model as well. Test which of these behaviors is actually required instead of inferring it from a leading mode digit alone. Remove or change the shared test data only through the approved lab workflow.

When retiring the project group, verify which files retain its numeric GID and who should receive ownership. Deleting a group entry changes name resolution, while existing file GID values remain until changed or the files are retired.

:::predict Predict before checking: `alice` is already logged in over SSH when you run `sudo usermod -aG projectdev alice`. Immediately afterward, `alice` runs `id` in her existing SSH window and does **not** see `projectdev` yet. Did `usermod` fail?
No. Linux loads a user's supplementary group list into the process credential table at **login time**. Running `id alice` (with username argument) queries `/etc/group` and shows `projectdev`, whereas bare `id` inspects her existing shell's cached token. Once `alice` opens a fresh login session (or runs `newgrp projectdev`), her processes pick up `projectdev`.
:::

:::warning Common local group and shared-directory pitfalls
- **Forgetting `-a` in `usermod -aG`**: overwrites the user's entire supplementary group list, breaking `wheel` or `operations` access silently.
- **Using `chmod 770` without `2` (setgid) on a collaborative folder**: new files inherit each creator's private primary group, locking teammates out of edits.
- **Forgetting sticky bit (`+t` / `1000`) when users must not delete teammates' files**: group write on a directory permits deleting any file inside unless sticky bit is set.
- **Attempting `groupdel` on a user's primary group**: fails until every affected user's primary group is reassigned via `usermod -g`.
:::

:::exam-lens EX200 objective rhc-7.2 groups & collaborative dirs checklist
- Create, modify, and remove local groups (`groupadd -g`, `groupmod`, `groupdel`, `gpasswd -d`) and verify with `getent group` and `id`.
- Distinguish primary (`usermod -g`) from supplementary (`usermod -aG`) group memberships and remember login-session refresh behavior.
- Configure collaborative directories with `chgrp`, **SetGID (`2770`/`g+s`)**, and **Sticky bit (`3770`/`o+t`)**, and prove file group inheritance with real user tests.
:::
