---
id: aplus-l-2-1.11
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.11]
lang: en
title: "Linux client essentials: shell commands, permissions, packages and services"
summary: "How to work on a Linux desktop or server from the command line: navigation and files, permissions and ownership, sudo, package managers, processes, services, networking commands, disk and file system tools."
origin: ai-draft
sources:
  - url: https://www.man7.org/linux/man-pages/man1/chmod.1.html
    title: "chmod(1) Linux manual page"
    checked: 2026-11-24
    expect: ["chmod"]
  - url: https://www.man7.org/linux/man-pages/man8/sudo.8.html
    title: "sudo(8) Linux manual page"
    checked: 2026-11-24
    expect: ["sudo"]
  - url: https://documentation.ubuntu.com/server/how-to/software/package-management/
    title: "Package management (Ubuntu Server documentation)"
    checked: 2026-11-24
    expect: ["apt"]
  - url: https://www.man7.org/linux/man-pages/man1/grep.1.html
    title: "grep(1) Linux manual page"
    checked: 2026-11-24
    expect: ["grep"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A web agency's developer laptop runs Ubuntu. The developer is on holiday, and the help desk must fix three things on it for a colleague: a shared script will not run ("Permission denied"), the disk is almost full, and a local web server service needs restarting after a configuration change. The help desk has never used Linux. A small set of commands covers all of this.

## What you need to know

### The shell

Linux tools are usually run in a **terminal** with a shell such as **bash** or zsh. Commands follow `command -options arguments`. Help: `man command` (manual page) or `command --help`.

### Navigation and files

| Command | Purpose |
|---|---|
| `pwd` | Print the current directory |
| `ls -l` | List files with details; `-a` includes hidden files |
| `cd /var/log` | Change directory; `cd ~` goes home |
| `cp`, `mv`, `rm` | Copy, move or rename, remove (`rm -r` for folders; no recycle bin) |
| `mkdir` | Make a directory |
| `cat`, `less` | Show a file; page through a file |
| `nano`, `vi` | Edit text files |
| `find /home -name "*.log"` | Find files by name |
| `grep "error" app.log` | Search text in files |

### Permissions and ownership

Each file has an **owner**, a **group** and permissions for **user**, **group** and **others**: read (r=4), write (w=2) and execute (x=1). `ls -l` shows them:

```text
-rwxr-x--- 1 dev webteam 2048 Nov 20 deploy.sh
```

- `chmod` changes permissions: `chmod 750 deploy.sh` or `chmod u+x deploy.sh`.
- `chown` changes owner and group: `sudo chown dev:webteam deploy.sh`.

Scripts need the **execute** bit to run directly.

### Administrative rights

Linux uses the **root** account for full control. Day-to-day users run single commands as root with `sudo`, which asks for the user's own password and logs the command. `su` switches to another user (often root) entirely; avoid working as root. Users allowed to use sudo are listed in the sudoers configuration (often through a group such as `sudo` or `wheel`).

### Package management

Software installs from repositories with a package manager:

- Debian and Ubuntu: `apt` (`sudo apt update`, `sudo apt install package`, `sudo apt upgrade`, `sudo apt remove package`).
- Red Hat, Fedora and similar: `dnf` (or older `yum`).
- Universal formats such as Snap and Flatpak also exist.

### Processes and services

- `ps aux` lists processes; `top` or `htop` shows live use.
- `kill PID` ends a process (`kill -9` forces it).
- **systemd** manages services: `systemctl status nginx`, `sudo systemctl restart nginx`, `sudo systemctl enable nginx` (start at boot). Logs: `journalctl -u nginx`.

### Disks and networking

- `df -h` shows free space per file system; `du -sh *` shows folder sizes.
- `lsblk` lists disks and partitions; `mount` attaches file systems; `fsck` checks them (unmounted).
- `ip addr` shows addresses; `ip route` shows routes; `ping`, `traceroute`, `dig` or `nslookup`, and `ss -tulpn` show listening ports.
- `curl` fetches a URL for testing web services.

### Other useful commands

`man`, `history`, `tar` and `gzip` for archives, `ssh` for remote access, `scp` for copying over SSH, `crontab -e` for scheduled tasks, `shutdown -r now` and `uname -a` for kernel and system info.

### Users, groups and remote access

Local accounts are created with `sudo adduser name` on Ubuntu (or `useradd` on other distributions) and passwords set with `passwd`. Group membership is changed with `sudo usermod -aG groupname user`; the user must sign out and back in for it to take effect. `id user` shows a user's groups. For remote administration, **SSH** is the standard: `ssh dev@10.0.5.20` opens a secure shell, and key-based authentication is safer than passwords. Disable direct root login over SSH and keep the SSH service updated. Scheduled jobs run through **cron**; `crontab -l` lists the current user's jobs, which is the first place to look when something runs at the same time every night.

### Desktop environments

Linux desktops use environments such as GNOME or KDE Plasma, each with its own settings app, file manager and software center. Users can install apps graphically from the software center, which uses the same package system underneath.

## How it works in practice

**"Permission denied" on the script.**

```text
$ ls -l /srv/scripts/build.sh
-rw-r--r-- 1 dev webteam 3120 Nov 20 build.sh
$ sudo chmod 750 /srv/scripts/build.sh
$ ls -l /srv/scripts/build.sh
-rwxr-x--- 1 dev webteam 3120 Nov 20 build.sh
```

The colleague is in the `webteam` group, so group read and execute let her run it.

**Disk almost full.**

```text
$ df -h /
Filesystem      Size  Used Avail Use% Mounted on
/dev/nvme0n1p2  468G  455G   13G  98% /
$ sudo du -sh /var/log/* | sort -h | tail -3
 22G /var/log/journal
$ sudo journalctl --vacuum-size=2G
```

Old logs were the cause. Also clean package caches with `sudo apt clean` and remove unused packages with `sudo apt autoremove`.

**Restart the web server after a config change.**

```text
$ sudo nginx -t
nginx: configuration file /etc/nginx/nginx.conf test is successful
$ sudo systemctl restart nginx
$ systemctl status nginx
     Active: active (running)
```

Testing the configuration first avoids taking the service down with a typo.

### File system layout

Linux has one tree starting at `/`. Key folders: `/home` (user files), `/etc` (configuration), `/var` (logs, data), `/tmp` (temporary), `/usr` (programs), `/boot` (kernel and boot loader), `/dev` (devices) and `/mnt` or `/media` (mounted drives). Configuration is plain text, so back up a file before editing it: `sudo cp /etc/nginx/nginx.conf /etc/nginx/nginx.conf.bak`.

Note each change in the ticket, with the exact commands used.

## Common pitfalls

- **Using `rm -rf` carelessly.** There is no recycle bin; check the path first.
- **`chmod 777` to fix permission problems.** It gives everyone full access; set only the needed bits.
- **Working as root all the time.** Use sudo for individual commands.
- **Editing config files without testing.** Use the service's test option where available.
- **Forgetting `apt update`** before installing, so the package list is stale.

## Exam focus

- Use common commands: ls, pwd, cd, cp, mv, rm, mkdir, cat, grep, find, nano, man, ps, top, kill, df, du, ip, ping, curl, dig, ssh.
- Manage permissions and ownership with chmod and chown; use sudo and su appropriately.
- Install and update software with apt and dnf.
- Manage services with systemctl and read logs with journalctl.

## Summary

- The shell and man pages are your main tools.
- Permissions are read, write and execute for user, group and others.
- Use sudo for admin tasks; avoid working as root.
- apt and dnf install software from repositories.
- systemctl manages services; df and du find disk use.
