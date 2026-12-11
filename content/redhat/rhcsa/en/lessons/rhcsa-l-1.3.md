---
id: rhcsa-l-1.3
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-1.3]
lang: en
title: "Archives, file operations, and links"
summary: "Create, delete, copy, and move files and directories, handle archives with tar and compression tools, and create hard and soft links correctly."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/tar.1.html
    title: "tar manual page (man7.org)"
    checked: 2026-12-11
    expect: ["archive"]
  - url: https://man7.org/linux/man-pages/man1/bash.1.html
    title: "bash manual page (man7.org)"
    checked: 2026-12-11
    expect: ["Bash", "shell"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A vendor delivers a hotfix as a compressed archive. The administrator must unpack it in a staging directory, inspect contents before overwriting anything, apply a configuration subset, and archive the evidence bundle for the ticket. Weeks later two services need the same configuration file at different paths. Links solve the duplication, but choosing hard links over soft links carelessly breaks when filesystems differ. Archive and link fluency is daily exam vocabulary.

## What you need to know

### tar archives directory trees with one command

tar combines files and directories into a single archive, preserving structure. Creation uses -c with -f naming the archive file and -v for listing members as they are added. Extraction uses -x into the current directory or an explicit -C destination. Listing with -t inspects an archive before extraction, which is the safe first move with vendor media. Relative paths in archives matter: absolute path entries are stripped or warned about, and extracting over a tree can overwrite live files. Compression flags pair tar with gzip or bzip2, producing .tar.gz or .tar.bz2 bundles handled transparently by the same -x logic when the right flag is supplied.

List before extracting. The member list tells you paths, ownership assumptions, and overwrite risk.

### Compression trades size for CPU and clarity

gzip compresses single files quickly. bzip2 compresses smaller at greater CPU cost. tar already handles containers, so compression is usually a tar flag rather than a separate thinking step. Uncompression tools such as gunzip and bunzip2 restore single files, while tar extraction with the matching flag handles whole trees. Exam tasks specify the format by extension, and choosing the wrong decompressor wastes the attempt. Checking file type by content, not extension alone, prevents acting on misnamed bundles from vendor portals.

Match the tool to the actual format. Extensions are labels, contents are facts.

### Copy, move, and delete need path discipline

cp copies files and with -r whole trees, preserving or not preserving attributes depending on options such as -a for archive mode. mv moves within and across filesystems, becoming copy plus delete across devices. rm deletes irreversibly, and rm -r on the wrong directory is the classic administrator disaster. Tab completion, absolute paths, and listing targets before recursive deletion are professional habits, not hesitation. Exam graders check final trees, so a correct copy to the wrong directory or a recursive delete one level too high fails completely.

List the exact target set before recursive operations. rm has no undo and no recycle bin.

### Hard links and soft links solve different sharing problems

A hard link is another name for the same inode, sharing content and link count. Editing through one name edits the other. Hard links cannot span filesystems and cannot point to directories in normal use. A symbolic link is a small file containing a path, which can cross filesystems and point anywhere, but breaks if the target moves. Configuration shared across services often uses soft links for flexibility or hard links for atomic replacement strategies. Choosing by sharing semantics rather than habit avoids subtle breakage when targets move or filesystems change.

Decide by filesystem and relocation needs. Hard for same-filesystem identity, soft for path indirection.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the vendor hotfix staging and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Unpack a vendor hotfix safely, apply part of it, and share configuration with links.

1. List the hotfix archive members and confirm compression format by inspecting file type.
2. Extract into an empty staging directory rather than over the live tree.
3. Diff staged configuration against live files and apply only the approved subset.
4. Create the shared configuration link for the second service with the correct link type.
5. Verify links resolve, targets exist, and permissions permit both services to read.

```bash
file hotfix.tar.gz
tar -tzf hotfix.tar.gz | head -30
mkdir -p /var/tmp/stage && tar -xzf hotfix.tar.gz -C /var/tmp/stage
diff -r /etc/myapp /var/tmp/stage/etc/myapp | head -40
ln -s /etc/myapp/shared.conf /etc/myapp2/shared.conf
ls -l /etc/myapp2/shared.conf && cat /etc/myapp2/shared.conf | head -5
```

Listing before extracting turns vendor media into reviewed input. Staging extraction prevents accidental overwrite of live configuration, and diff shows exactly what applying the subset changes. The soft link choice tolerates the second service living on a path the first service does not control.

| Link type | Spans filesystems | Survives target move | Typical use |
|---|---|---|---|
| Hard link | No | Yes, same inode | Atomic config replacement, same tree |
| Soft link | Yes | No, path breaks | Versioned tool paths, shared config |

## Common pitfalls

- **Extracting vendor archives over live trees.** Staging first costs minutes and saves outages.
- **Deleting recursively by habit.** rm -r with a vague path is irreversible. List targets first.
- **Hard linking across filesystems.** It fails at creation or silently misleads. Check devices with df.
- **Relative soft links that break.** A link resolves relative to its own directory. Verify with readlink and ls -l.
- **Assuming extension equals format.** Misnamed bundles need the matching decompressor by content, not label.

## Exam focus

- Create, list, and extract tar archives with correct flags and destinations.
- Copy, move, and delete files and directories with path discipline.
- Choose hard versus soft links by filesystem and relocation semantics.
- Verify archive contents and link targets before and after operations.

## Summary

- The vendor hotfix staging comes first: read the current state before changing anything.
- **tar archives directory trees with one command**: tar combines files and directories into a single archive, preserving structure.
- **Compression trades size for CPU and clarity**: gzip compresses single files quickly.
- **Copy, move, and delete need path discipline**: cp copies files and with -r whole trees, preserving or not preserving attributes depending on options such as -a for archive mode.
- **Hard links and soft links solve different sharing problems**: A hard link is another name for the same inode, sharing content and link count.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
