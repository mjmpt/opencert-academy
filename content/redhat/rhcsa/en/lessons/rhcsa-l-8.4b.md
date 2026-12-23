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
  - url: https://docs.redhat.com/en/documentation/red_hat_enterprise_linux/10/html/using_selinux/troubleshooting-problems-related-to-selinux
    title: "RHEL 10 SELinux ports and access"
    checked: 2026-12-23
    expect:
      - "http_port_t"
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

1. **SELinux port label (`semanage port`)**: permits the daemon process (`httpd_t`) to call `bind()` on `8081/tcp` (`http_port_t`). If the port belongs to another type, identify its policy owner before choosing a different port or approving a modification.
2. **`firewalld` (`firewall-cmd --permanent --add-port=8081/tcp` followed by an approved reload)**: permits remote network packets through kernel `nftables` to reach port `8081/tcp`.

## Hands-on RHEL 10 SSH lab: persistent SELinux `fcontext`, `port`, and Boolean

Practice the three persistent SELinux changes in the simulated RHEL 10 console so `httpd` serves `/opt/appdata` on TCP port `8081` with outbound network access under SELinux Enforcing:

```oca-lab
{
  "id": "rhcsa-l-8-4b-selinux-term",
  "type": "terminal",
  "title": "RHEL 10 Console: Persistent semanage fcontext, port & setsebool -P",
  "prompt": "Apply all four persistent SELinux commands at the RHEL 10 prompt (try 'getenforce' or 'ls -Zd /opt/appdata' first).",
  "trademark": "Simulated Red Hat Enterprise Linux terminal. Red Hat and Red Hat Enterprise Linux are trademarks of Red Hat, Inc. OpenCert Academy is independent.",
  "hostTitle": "admin@rhel10: ~ - bash (SSH)",
  "envBadge": "RHEL 10 simulation",
  "promptText": "[admin@rhel10 ~]$",
  "cwd": "/home/admin",
  "welcome": "RHEL 10 simulation. Apply all four persistent SELinux commands at the RHEL 10 prompt (try 'getenforce' or 'ls -Zd /opt/appdata' first).",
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
    "getsebool": "httpd_can_network_connect --> on",
    "semanage fcontext -a -t httpd_sys_content_t /opt/appdata(/.*)?": "Recorded persistent fcontext rule: /opt/appdata(/.*)? -> httpd_sys_content_t",
    "semanage fcontext -t httpd_sys_content_t -a /opt/appdata(/.*)?": "Recorded persistent fcontext rule: /opt/appdata(/.*)? -> httpd_sys_content_t",
    "restorecon -Rv /opt/appdata": "Relabeled /opt/appdata from unconfined_u:object_r:usr_t:s0 to unconfined_u:object_r:httpd_sys_content_t:s0\nRelabeled /opt/appdata/index.html from unconfined_u:object_r:usr_t:s0 to unconfined_u:object_r:httpd_sys_content_t:s0",
    "restorecon -R /opt/appdata": "Relabeled /opt/appdata from unconfined_u:object_r:usr_t:s0 to unconfined_u:object_r:httpd_sys_content_t:s0\nRelabeled /opt/appdata/index.html from unconfined_u:object_r:usr_t:s0 to unconfined_u:object_r:httpd_sys_content_t:s0",
    "restorecon -vR /opt/appdata": "Relabeled /opt/appdata from unconfined_u:object_r:usr_t:s0 to unconfined_u:object_r:httpd_sys_content_t:s0\nRelabeled /opt/appdata/index.html from unconfined_u:object_r:usr_t:s0 to unconfined_u:object_r:httpd_sys_content_t:s0",
    "restorecon -R -v /opt/appdata": "Relabeled /opt/appdata from unconfined_u:object_r:usr_t:s0 to unconfined_u:object_r:httpd_sys_content_t:s0\nRelabeled /opt/appdata/index.html from unconfined_u:object_r:usr_t:s0 to unconfined_u:object_r:httpd_sys_content_t:s0",
    "semanage port -a -t http_port_t -p tcp 8081": "Added TCP port 8081 to SELinux port type http_port_t.",
    "semanage port -a -p tcp -t http_port_t 8081": "Added TCP port 8081 to SELinux port type http_port_t.",
    "setsebool -P httpd_can_network_connect on": "Updated SELinux Boolean httpd_can_network_connect --> on (persisted across reboots).",
    "setsebool -P httpd_can_network_connect 1": "Updated SELinux Boolean httpd_can_network_connect --> on (persisted across reboots).",
    "setsebool -P httpd_can_network_connect true": "Updated SELinux Boolean httpd_can_network_connect --> on (persisted across reboots).",
    "sudo getenforce": "Enforcing",
    "sudo ls -Zd": "unconfined_u:object_r:usr_t:s0 /opt/appdata",
    "sudo semanage fcontext": "Recorded persistent fcontext rule: /opt/appdata(/.*)? -> httpd_sys_content_t",
    "sudo restorecon": "Relabeled /opt/appdata from unconfined_u:object_r:usr_t:s0 to unconfined_u:object_r:httpd_sys_content_t:s0\nRelabeled /opt/appdata/index.html from unconfined_u:object_r:usr_t:s0 to unconfined_u:object_r:httpd_sys_content_t:s0",
    "sudo semanage port": "Added TCP port 8081 to SELinux port type http_port_t.",
    "sudo setsebool": "Updated SELinux Boolean httpd_can_network_connect --> on (persisted across reboots).",
    "sudo getsebool": "httpd_can_network_connect --> on",
    "sudo semanage fcontext -a -t httpd_sys_content_t /opt/appdata(/.*)?": "Recorded persistent fcontext rule: /opt/appdata(/.*)? -> httpd_sys_content_t",
    "sudo semanage fcontext -t httpd_sys_content_t -a /opt/appdata(/.*)?": "Recorded persistent fcontext rule: /opt/appdata(/.*)? -> httpd_sys_content_t",
    "sudo restorecon -Rv /opt/appdata": "Relabeled /opt/appdata from unconfined_u:object_r:usr_t:s0 to unconfined_u:object_r:httpd_sys_content_t:s0\nRelabeled /opt/appdata/index.html from unconfined_u:object_r:usr_t:s0 to unconfined_u:object_r:httpd_sys_content_t:s0",
    "sudo restorecon -R /opt/appdata": "Relabeled /opt/appdata from unconfined_u:object_r:usr_t:s0 to unconfined_u:object_r:httpd_sys_content_t:s0\nRelabeled /opt/appdata/index.html from unconfined_u:object_r:usr_t:s0 to unconfined_u:object_r:httpd_sys_content_t:s0",
    "sudo restorecon -vR /opt/appdata": "Relabeled /opt/appdata from unconfined_u:object_r:usr_t:s0 to unconfined_u:object_r:httpd_sys_content_t:s0\nRelabeled /opt/appdata/index.html from unconfined_u:object_r:usr_t:s0 to unconfined_u:object_r:httpd_sys_content_t:s0",
    "sudo restorecon -R -v /opt/appdata": "Relabeled /opt/appdata from unconfined_u:object_r:usr_t:s0 to unconfined_u:object_r:httpd_sys_content_t:s0\nRelabeled /opt/appdata/index.html from unconfined_u:object_r:usr_t:s0 to unconfined_u:object_r:httpd_sys_content_t:s0",
    "sudo semanage port -a -t http_port_t -p tcp 8081": "Added TCP port 8081 to SELinux port type http_port_t.",
    "sudo semanage port -a -p tcp -t http_port_t 8081": "Added TCP port 8081 to SELinux port type http_port_t.",
    "sudo setsebool -P httpd_can_network_connect on": "Updated SELinux Boolean httpd_can_network_connect --> on (persisted across reboots).",
    "sudo setsebool -P httpd_can_network_connect 1": "Updated SELinux Boolean httpd_can_network_connect --> on (persisted across reboots).",
    "sudo setsebool -P httpd_can_network_connect true": "Updated SELinux Boolean httpd_can_network_connect --> on (persisted across reboots)."
  },
  "tasks": [
    {
      "id": "t1",
      "prompt": "Add a persistent SELinux fcontext rule labeling '/opt/appdata(/.*)?' as httpd_sys_content_t.",
      "hint": "Try: sudo semanage fcontext -a -t httpd_sys_content_t '/opt/appdata(/.*)?'",
      "accept": [
        "^(?:sudo\\s+)?semanage\\s+fcontext\\s+\\-a\\s+\\-t\\s+httpd_sys_content_t\\s+'/opt/appdata\\(/\\.\\*\\)\\?'$",
        "^(?:sudo\\s+)?semanage\\s+fcontext\\s+\\-t\\s+httpd_sys_content_t\\s+\\-a\\s+'/opt/appdata\\(/\\.\\*\\)\\?'$"
      ],
      "success": "Added persistent fcontext mapping for /opt/appdata(/.*)? to file_contexts.local.",
      "diagnostics": [
        {
          "match": "chcon",
          "why": "chcon changes labels temporarily and fails after restorecon or relabel. Use semanage fcontext -a -t httpd_sys_content_t '/opt/appdata(/.*)?'."
        }
      ]
    },
    {
      "id": "t2",
      "prompt": "Apply the newly recorded SELinux file contexts recursively to /opt/appdata with restorecon.",
      "hint": "Try: sudo restorecon -Rv /opt/appdata",
      "accept": [
        "^(?:sudo\\s+)?restorecon\\s+\\-Rv\\s+/opt/appdata$",
        "^(?:sudo\\s+)?restorecon\\s+\\-R\\s+/opt/appdata$",
        "^(?:sudo\\s+)?restorecon\\s+\\-vR\\s+/opt/appdata$",
        "^(?:sudo\\s+)?restorecon\\s+\\-R\\s+\\-v\\s+/opt/appdata$"
      ],
      "success": "Relabeled /opt/appdata and all files beneath it to httpd_sys_content_t.",
      "diagnostics": [
        {
          "match": "^(sudo\\s+)?restorecon\\s+/opt/appdata",
          "why": "Add -R (or -Rv) so files inside /opt/appdata are relabeled recursively too."
        }
      ]
    },
    {
      "id": "t3",
      "prompt": "Label TCP port 8081 with SELinux type http_port_t so httpd can bind it.",
      "hint": "Try: sudo semanage port -a -t http_port_t -p tcp 8081",
      "accept": [
        "^(?:sudo\\s+)?semanage\\s+port\\s+\\-a\\s+\\-t\\s+http_port_t\\s+\\-p\\s+tcp\\s+8081$",
        "^(?:sudo\\s+)?semanage\\s+port\\s+\\-a\\s+\\-p\\s+tcp\\s+\\-t\\s+http_port_t\\s+8081$"
      ],
      "success": "Assigned TCP port 8081 to http_port_t in persistent SELinux policy.",
      "diagnostics": [
        {
          "match": "firewall-cmd",
          "why": "firewall-cmd opens the firewall gate; here open the SELinux port label gate with: sudo semanage port -a -t http_port_t -p tcp 8081"
        }
      ]
    },
    {
      "id": "t4",
      "prompt": "Persistently enable the SELinux Boolean httpd_can_network_connect using setsebool -P.",
      "hint": "Try: sudo setsebool -P httpd_can_network_connect on",
      "accept": [
        "^(?:sudo\\s+)?setsebool\\s+\\-P\\s+httpd_can_network_connect\\s+on$",
        "^(?:sudo\\s+)?setsebool\\s+\\-P\\s+httpd_can_network_connect\\s+1$",
        "^(?:sudo\\s+)?setsebool\\s+\\-P\\s+httpd_can_network_connect\\s+true$"
      ],
      "success": "Persisted httpd_can_network_connect --> on across reboots under SELinux Enforcing.",
      "diagnostics": [
        {
          "match": "^(sudo\\s+)?setsebool\\s+httpd_can_network_connect",
          "why": "Without -P, setsebool changes runtime only and resets on reboot! Use: sudo setsebool -P httpd_can_network_connect on"
        }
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

## Check the active policy and capture the minimal local change

The RHEL 10 SELinux troubleshooting guide explains that a permitted web listener is governed by both the daemon configuration and the SELinux port type. Check the existing policy type for the candidate port before attempting to add a mapping. The default `http_port_t` list can differ by installed policy and local changes, so verify it on the target rather than assuming a reserved number is available. If another type owns the port, first identify its consumers and review an alternative port with the service owner. Changing an existing port label can disrupt another confined service.

```console
$ sudo semanage fcontext -l -C
$ sudo semanage port -l -C
$ sudo semanage boolean -l -C
$ matchpathcon -V /opt/appdata/index.html
```

The first three lines inspect local policy customizations. For the port decision, review the full port listing as well, since the base policy can reserve ranges that are not displayed in the local-only report. For the path rule, compare the affected directory and a representative child path before creating a local regex. A local rule for an entire shared tree may override more specific packaged defaults. Keep the rule narrow and make the operation that applies the new label explicit. Before a recursive relabel, review a passive preview and confirm that the content and any writable directories match the approved design.

Treat the Boolean as a separate permission decision. The sample Boolean enables general network connections for the web server domain. It is broader than permission for one application endpoint, so use it only if the outbound need is explicitly approved. Choose a narrower supported policy setting for a specific service role if the RHEL guide documents one that matches, and apply an authorized network policy for the intended destination. Check the Boolean's current and default values before persisting the change. Avoid changing the status of an unrelated Boolean simply because it has a similar name.

After any approved configuration, perform an application check in enforcing mode. Confirm that the listening port actually belongs to the intended service, and verify a local or allowed client's request independently from the firewall outcome. For outbound behavior, test the approved dependency from inside the service via its normal application operation. A shell command run as root does not run in the daemon's SELinux domain and cannot prove that the daemon's access works.

Retain the exact previous mapping, Boolean value and any configuration that opens the listening port. If rolling back a custom path rule, remove only the local expression belonging to this service and use the applicable restore operation so files take the correct policy default. Recheck the complete state after restarting the service and after an approved reboot when persistence is required.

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
