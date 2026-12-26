---
id: cbr-l-5.8
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-5.8]
lang: en
title: "Server profiling: listening ports, accounts, processes, tasks and applications"
summary: "The baseline of what a server normally runs and who normally uses it (listening ports, logged-in and service accounts, running processes, scheduled tasks and installed applications), the commands that collect each element on Windows and Linux, and how deviations reveal backdoors, persistence and misuse."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/123/final
    title: "SP 800-123, Guide to General Server Security (NIST)"
    checked: 2026-11-25
    expect: ["server security"]
  - url: https://man7.org/linux/man-pages/man7/daemon.7.html
    title: "daemon(7), Linux manual page (man7.org)"
    checked: 2026-11-25
    expect: ["daemon"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A university IT department runs about 200 Linux and Windows servers for teaching, research and administration. During a routine review, an administrator notices a process called `kworkerd` using 95% CPU on a research web server. It sounds like a kernel thread, but kernel workers are named `kworker` and do not use that much CPU in user space. Nobody can say whether it is normal because nobody ever recorded what the server normally runs. The SOC lead decides that every critical server needs a profile, starting with this one, so that the next strange process can be judged in minutes rather than hours.
:::

## What you need to know

### What a server profile is

A server profile is a record of the normal state of a server: what it listens on, who logs in, what runs, what is scheduled and what is installed. SP 800-123 recommends documenting server configurations and monitoring them as part of general server security. With a profile, an analyst can compare the current state with the known good state and see the differences. The CyberOps blueprint names five elements.

### Listening ports

Listening ports show which services accept connections. A web server may listen on TCP 80 and 443, plus SSH on 22 for administrators. Anything else needs a reason. Backdoors and remote access tools often open a new listening port, sometimes a high number such as 4444 or 31337, or a common port bound to an unexpected process.

```text
Linux:    ss -tulpn          (TCP and UDP listeners with process names)
Windows:  netstat -ano       (with process IDs), Get-NetTCPConnection -State Listen
```

Always tie the port to the process: port 443 owned by the web server process is normal; port 443 owned by an unknown binary in a temporary folder is not.

### Logged-in users and service accounts

The profile lists which human accounts normally log in, from where and when, and which service accounts run which services. Deviations include a new local administrator, an interactive login by a service account, logins at unusual hours or from new source addresses, and accounts with no password expiry that nobody owns.

```text
Linux:    who, last, /etc/passwd, sudo group members
Windows:  query user, Get-LocalUser, Get-LocalGroupMember Administrators, event IDs 4624 and 4625
```

### Running processes

A list of normal processes, with their path, parent process, user and typical resource use, makes it easy to spot newcomers. Warning signs: a process with a name similar to a system process but in the wrong path (for example `svch0st.exe` or `svchost.exe` outside `C:\Windows\System32`), a shell spawned by a web server process, unusual parent and child relationships, and processes with high CPU and no business reason, which may be cryptominers.

```text
Linux:    ps auxf, top, ls -l /proc/<pid>/exe
Windows:  tasklist /v, Get-Process | Select Name, Id, Path, Get-CimInstance Win32_Process
```

On Linux, background services are often daemons, programs that run without a terminal and are started by the init system such as systemd. The daemon(7) manual page describes how they should behave, which helps when judging whether an unknown background process looks like a legitimate service.

### Scheduled tasks

Attackers use scheduled tasks for persistence because the task restarts their tool after a reboot or after it is killed. The profile lists normal tasks: backups, log rotation, updates, reports.

```text
Linux:    crontab -l for each user, /etc/crontab, /etc/cron.*, systemctl list-timers
Windows:  schtasks /query /fo LIST /v, Get-ScheduledTask, event ID 4698 (task created)
```

New tasks that run scripts from temporary folders, that download from the internet, or that run every few minutes are suspicious.

### Applications

The list of installed applications and their versions shows what should be on the server and helps vulnerability management. New software that nobody installed through change management, remote administration tools, or old versions with known flaws all stand out against the profile.

```text
Linux:    dpkg -l or rpm -qa, snap list, contents of /opt
Windows:  Get-Package, registry Uninstall keys, Programs and Features
```

### Keeping profiles current

A profile is only useful while it is accurate. Store it in a configuration management database or as code, update it through change management, and compare servers against it automatically. Configuration tools, EDR agents and file integrity monitoring can report drift every day.

### Baselines for containers and cloud servers

Many servers now run as containers or short-lived cloud instances that are rebuilt often. For them, the profile lives in the image and the deployment definition rather than on the running host. The SOC compares the running container with its image: any new process, package or listening port that is not in the image is drift, and drift in an immutable workload is a strong sign of compromise.

## How it works in practice

### Investigating kworkerd

The analyst collects the five elements and compares them with a second, clean research web server built from the same image:

```text
Element          Clean server                      Suspect server
Listening        22, 80, 443 (sshd, nginx)         22, 80, 443 + none new
Accounts         admin1, admin2 via jump host      + www-data running a shell
Processes        nginx, php-fpm, sshd              + /tmp/.x/kworkerd (user www-data, 95% CPU)
Scheduled tasks  logrotate, certbot timer           + www-data crontab: */5 * * * * /tmp/.x/upd.sh
Applications     nginx 1.26, php 8.3, app v4.2     same, but app plugin "gallery" 1.0 (old)
```

The process runs from `/tmp/.x/` as the web server user, and a cron entry restarts it every five minutes. Its outbound connections go to a known mining pool on TCP 3333. The likely entry point is the old gallery plugin with a known file upload flaw. The server was used for cryptomining.

### Response

The team isolates the server, collects evidence, removes the cron entry and the binary, updates the plugin, and rebuilds the server from the image. It then profiles all 40 critical servers with a script that collects the five elements weekly and reports differences. New rules alert on any cron entry for the web server user, any process running from `/tmp`, and any outbound connection to mining pool ports.

:::warning Common pitfalls
- **Judging processes by name alone.** Check the path, parent, user and hash.
- **Looking only at ports.** Many backdoors connect outward and never listen.
- **Forgetting per-user schedules.** Attackers add cron entries under service accounts.
- **Profiling once.** Without regular comparison the profile goes stale.
- **No clean reference.** A server built from the same image makes comparison fast.
:::

:::exam-lens Exam focus
- Name the five server profile elements: listening ports, logged-in users and service accounts, running processes, running tasks, applications.
- Recognize suspicious deviations for each element.
- Know basic commands such as `netstat`, `ss`, `ps`, `tasklist`, `crontab` and `schtasks`.
- Link scheduled tasks and new services to persistence.
:::

## Case review: evidence, alternatives, and resolution

The absence of a new listener does not clear a server because a process can make outbound connections or operate through an existing service. The unchanged package list also does not rule out a modified application file or a script delivered through the normal release mechanism. Compare the process path, parent, owner, start time, executable hash, and resource pattern with a clean peer built from the same approved image. Inspect the task owner, creation time, command, working directory, and change ticket. A legitimate deployment can create a temporary job, but the ticket should identify an owner, purpose, scope, and cleanup condition. Check application and authentication logs for the event that preceded the process, plus network flow for destinations. Do not run an unknown script just to observe its behavior. Preserve relevant process, task, and log evidence under policy. If an active unauthorized process is plausible, coordinate scoped containment and protect service availability. Then validate the release record and rebuild from a trusted image if integrity cannot be established. Removing the task alone may allow it to return or destroy useful evidence. Profiling needs repeated collection because a single snapshot cannot distinguish normal maintenance from drift. Store the baseline with version, host role, and approval date, and compare changes against authorized deployments. The strongest conclusion comes from agreement across several elements: identity, process lineage, task history, application state, and change documentation. A clean peer is useful but can differ by role or deployment timing, so explain those limitations rather than treating it as absolute proof.

## Summary

- A server profile records the known good state.
- Tie every listening port to a process and a reason.
- Check accounts, processes and tasks for newcomers and odd paths.
- Application inventories support both detection and patching.
- Compare servers against the profile automatically and often.

:::predict A web server shows a new process running as the application account. No new port is listening, the package inventory is unchanged, and a five minute scheduled job now invokes a script under the application directory. Could this be a release task or persistence? Identify the checks that distinguish the cases and the safe next response.
Correlate process lineage and hash with scheduled task creation and change records. Preserve evidence and contain narrowly if unauthorized activity remains plausible. Revisit the evidence before escalating the conclusion.
:::
