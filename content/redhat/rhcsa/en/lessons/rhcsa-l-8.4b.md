---
id: rhcsa-l-8.4b
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-8.4]
lang: en
title: "Persistent SELinux customisation: fcontext, ports, and Booleans"
summary: "Make SELinux customisations persist with semanage fcontext, port labels, and Boolean settings."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/restorecon.8.html
    title: "restorecon manual page (man7.org)"
    checked: 2026-12-11
    expect: ["restore file(s) default SELinux security contexts", "correct inconsistent labels"]
  - url: https://man7.org/linux/man-pages/man8/semanage.8.html
    title: "semanage manual page (man7.org)"
    checked: 2026-12-11
    expect: ["SELinux Policy Management", "semanage"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Custom App Deployment Ticket: Non-Standard DocumentRoot, Custom Port & Outbound API
A web application on RHEL 10 must serve static files from a non-standard directory `/opt/appdata`, bind Apache (`httpd`) to custom TCP port **`8081`**, and open outbound HTTP calls to a backend API microservice. Even with `firewalld` allowing `8081/tcp` and `0755` permissions on `/opt/appdata`, `httpd` refuses to bind port `8081`, returns 403 on `/opt/appdata`, and cannot reach the backend API under SELinux Enforcing. You must configure all three persistent SELinux customizations: **`semanage fcontext` + `restorecon`**, **`semanage port`**, and **`setsebool -P`**.
:::

## Three pillars of persistent SELinux policy customization

Install `policycoreutils-python-utils` (`dnf provides '*/semanage'`) if `semanage` is not already present. Unlike temporary `chcon` or runtime-only `setsebool`, all three mechanisms below survive relabels and reboots cleanly:

| Customization pillar | Persistent command | Apply / verify commands |
|---|---|---|
| **1. Custom file context (`fcontext`)** | `semanage fcontext -a -t httpd_sys_content_t '/opt/appdata(/.*)?'` | `restorecon -Rv /opt/appdata`, `ls -Z`, `semanage fcontext -l -C` |
| **2. Custom port label (`port`)** | `semanage port -a -t http_port_t -p tcp 8081` | `semanage port -l -C`, `semanage port -l \| grep http_port_t` |
| **3. Policy Boolean (`sebool`)** | `setsebool -P httpd_can_network_connect on` | `getsebool httpd_can_network_connect`, `semanage boolean -l -C` |

Notice the handy **`-C` (`--locallist`)** flag on `semanage`: `semanage fcontext -l -C`, `semanage port -l -C`, and `semanage boolean -l -C` print **only your local persistent customizations**, making verification and auditing instantaneous.

### Mastering the `fcontext` regex pattern

Always quote the path regex so Bash never expands `(` or `*` before `semanage` sees it:
- **`'/opt/appdata(/.*)?'`** matches **both** the `/opt/appdata` directory itself **and** every nested file and subdirectory beneath it.
- Writing only `'/opt/appdata/.*'` misses the `/opt/appdata` directory itself; writing only `'/opt/appdata'` misses everything inside it.
- Remember the **two-step rule**: `semanage fcontext -a` updates `/etc/selinux/targeted/contexts/files/file_contexts.local` in policy **only**; existing files on disk do **not** change until you run **`restorecon -Rv /opt/appdata`**.

### Two independent gates on custom ports

When moving a service such as `httpd` or `sshd` to a non-standard port (`8081`, `2222`), **two separate security gates** must permit that port:

1. **SELinux port label (`semanage port`)**: permits the daemon process (`httpd_t`) to call `bind()` on `8081/tcp` (`http_port_t`). If the port is already assigned to another SELinux type, use **`-m`** (modify) instead of `-a` (add).
2. **`firewalld` (`firewall-cmd --permanent --add-port=8081/tcp && --reload`)**: permits remote network packets through kernel `nftables` to reach port `8081/tcp`.

## Hands-on RHEL 10 SSH lab: persistent SELinux `fcontext`, `port`, and Boolean

Configure all three persistent SELinux customizations directly in the RHEL 10 console below so `httpd` serves `/opt/appdata` on TCP port `8081` with outbound network access under SELinux Enforcing:

```oca-lab
{
  "id": "rhcsa-l-8-4b-selinux-term",
  "type": "terminal",
  "title": "RHEL 10 Console: Persistent semanage fcontext, port & setsebool -P",
  "prompt": "Apply all four persistent SELinux commands at the RHEL 10 prompt (try 'getenforce' or 'ls -Zd /opt/appdata' first).",
  "trademark": "Browser-based RHEL 10 bash practice console. Red Hat and Red Hat Enterprise Linux are proprietary products and trademarks of Red Hat, Inc. OpenCert Academy is not affiliated with Red Hat, Inc.",
  "hostTitle": "admin@rhel10: ~ - bash (SSH)",
  "envBadge": "RHEL 10 bash",
  "promptText": "[admin@rhel10 ~]$",
  "cwd": "/home/admin",
  "files": {
    "/opt/appdata/index.html": "<h1>Custom RHEL 10 App on Port 8081</h1>\n"
  },
  "commands": {
    "getenforce": "Enforcing",
    "ls -Zd": "unconfined_u:object_r:usr_t:s0 /opt/appdata",
    "semanage fcontext": "Recorded persistent fcontext rule: /opt/appdata(/.*)? -> httpd_sys_content_t",
    "restorecon": "Relabeled /opt/appdata from unconfined_u:object_r:usr_t:s0 to unconfined_u:object_r:httpd_sys_content_t:s0\nRelabeled /opt/appdata/index.html from unconfined_u:object_r:usr_t:s0 to unconfined_u:object_r:httpd_sys_content_t:s0",
    "semanage port": "Added TCP port 8081 to SELinux port type http_port_t.",
    "setsebool": "Updated SELinux Boolean httpd_can_network_connect --> on (persisted across reboots).",
    "getsebool": "httpd_can_network_connect --> on"
  },
  "tasks": [
    {
      "id": "t1",
      "prompt": "Add a persistent SELinux fcontext rule labeling '/opt/appdata(/.*)?' as httpd_sys_content_t.",
      "hint": "Try: sudo semanage fcontext -a -t httpd_sys_content_t '/opt/appdata(/.*)?'",
      "accept": [
        "^(sudo\\s+)?semanage\\s+fcontext\\s+-a\\s+-t\\s+httpd_sys_content_t\\s+['\"]?/opt/appdata\\(/\\.\\*\\)\\?['\"]?$",
        "^(sudo\\s+)?semanage\\s+fcontext\\s+-t\\s+httpd_sys_content_t\\s+-a\\s+['\"]?/opt/appdata\\(/\\.\\*\\)\\?['\"]?$"
      ],
      "success": "Added persistent fcontext mapping for /opt/appdata(/.*)? to file_contexts.local.",
      "diagnostics": [
        { "match": "chcon", "why": "chcon changes labels temporarily and fails after restorecon or relabel. Use semanage fcontext -a -t httpd_sys_content_t '/opt/appdata(/.*)?'." }
      ]
    },
    {
      "id": "t2",
      "prompt": "Apply the newly recorded SELinux file contexts recursively to /opt/appdata with restorecon.",
      "hint": "Try: sudo restorecon -Rv /opt/appdata",
      "accept": [
        "^(sudo\\s+)?restorecon\\s+-[RFv]*R[RFv]*\\s+/opt/appdata/?$"
      ],
      "success": "Relabeled /opt/appdata and all files beneath it to httpd_sys_content_t.",
      "diagnostics": [
        { "match": "^(sudo\\s+)?restorecon\\s+/opt/appdata", "why": "Add -R (or -Rv) so files inside /opt/appdata are relabeled recursively too." }
      ]
    },
    {
      "id": "t3",
      "prompt": "Label TCP port 8081 with SELinux type http_port_t so httpd can bind it.",
      "hint": "Try: sudo semanage port -a -t http_port_t -p tcp 8081",
      "accept": [
        "^(sudo\\s+)?semanage\\s+port\\s+-a\\s+-t\\s+http_port_t\\s+-p\\s+tcp\\s+8081$",
        "^(sudo\\s+)?semanage\\s+port\\s+-a\\s+-p\\s+tcp\\s+-t\\s+http_port_t\\s+8081$"
      ],
      "success": "Assigned TCP port 8081 to http_port_t in persistent SELinux policy.",
      "diagnostics": [
        { "match": "firewall-cmd", "why": "firewall-cmd opens the firewall gate; here open the SELinux port label gate with: sudo semanage port -a -t http_port_t -p tcp 8081" }
      ]
    },
    {
      "id": "t4",
      "prompt": "Persistently enable the SELinux Boolean httpd_can_network_connect using setsebool -P.",
      "hint": "Try: sudo setsebool -P httpd_can_network_connect on",
      "accept": [
        "^(sudo\\s+)?setsebool\\s+-P\\s+httpd_can_network_connect\\s+(on|1|true)$"
      ],
      "success": "Persisted httpd_can_network_connect --> on across reboots under SELinux Enforcing.",
      "diagnostics": [
        { "match": "^(sudo\\s+)?setsebool\\s+httpd_can_network_connect", "why": "Without -P, setsebool changes runtime only and resets on reboot! Use: sudo setsebool -P httpd_can_network_connect on" }
      ]
    }
  ]
}
```

## Auditing local overrides and removing customizations cleanly

```bash
# Inspect ALL local persistent SELinux policy customizations
sudo semanage fcontext -l -C
sudo semanage port -l -C
sudo semanage boolean -l -C

# Verify disk labels, enforcing mode, and zero new AVC denials
ls -Z /opt/appdata
getenforce
sudo ausearch -m avc -ts recent

# Clean removal when retiring the app later:
# sudo semanage fcontext -d '/opt/appdata(/.*)?' && sudo restorecon -Rv /opt/appdata
# sudo semanage port -d -t http_port_t -p tcp 8081
# sudo setsebool -P httpd_can_network_connect off
```

:::predict Predict before checking: you run `sudo semanage fcontext -a -t httpd_sys_content_t '/opt/appdata(/.*)?'`, verify it appears in `semanage fcontext -l -C`, and immediately restart `httpd`. Why does `curl http://localhost:8081/` still return `403 Forbidden`?
`semanage fcontext -a` only records the rule in policy (`file_contexts.local`); it **never relabels existing files on disk**. You must follow it with **`sudo restorecon -Rv /opt/appdata`** so the files actually receive `httpd_sys_content_t`.
:::

:::warning Common persistent SELinux customization pitfalls
- **Using `chcon -R -t httpd_sys_content_t /opt/appdata` instead of `semanage fcontext` + `restorecon`**: `chcon` fails persistence checks as soon as `restorecon` or an autorelabel runs.
- **Forgetting quotes around `'/opt/appdata(/.*)?'`**: unquoted parentheses trigger a Bash syntax error.
- **Using `-a` on a port already claimed by another SELinux type**: `semanage port -a` prints `Port tcp/8081 already defined`; inspect with `semanage port -l | grep 8081` and modify with `-m` if appropriate.
- **Omitting `-P` on `setsebool`**: runtime Boolean toggles revert to default immediately upon reboot.
- **Opening only `semanage port` or only `firewall-cmd`**: custom service ports need **both** SELinux port labeling and a permanent `firewalld` rule.
:::

:::exam-lens EX200 objective rhc-8.4 persistent SELinux checklist
- Add, apply, inspect, and delete custom file contexts (`semanage fcontext -a -t <type> '/dir(/.*)?'` + `restorecon -Rv /dir` + `semanage fcontext -l -C`).
- Label custom TCP/UDP ports (`semanage port -a/-m -t <type> -p tcp <port>`) alongside matching permanent `firewalld` rules.
- Toggle and verify persistent Booleans (`setsebool -P <bool> on`, `getsebool`, `semanage boolean -l -C`) while keeping SELinux **Enforcing**.
:::
