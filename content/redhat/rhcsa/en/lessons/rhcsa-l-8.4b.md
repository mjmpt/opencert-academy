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

## Scenario

A custom application listens on port 8081 and serves content from /opt/appdata. restorecon alone cannot help because policy has no mapping for either the port or the path. The administrator adds a persistent file context mapping and a port label, applies them, and sets a Boolean the application requires. Customisation that survives relabels and reboots is the graded outcome, not one-session fixes.

## What you need to know

### semanage fcontext makes mappings survive relabels

semanage fcontext -a -t type path-pattern records a local file context definition in file_contexts.local. restorecon then applies it, and future relabels honour it because the definition persists in policy sources. Temporary chcon changes vanish at the next restorecon or relabel, which is why chcon alone fails persistence tasks. Regex patterns such as /opt/appdata(/.*)? cover trees. Listing with semanage fcontext -l verifies the recorded mapping. The sequence add mapping, restorecon, verify with ls -Z and matchpathcon is the durable pattern exam tasks grade.

Record the mapping, then apply it. Order matters for persistence.

### Port labels bind network policy to services

SELinux portcon entries in policy assign types to TCP and UDP ports. An application on an unlabelled port cannot bind under policy even when firewalld allows the traffic. semanage port -a -t http_port_t -p tcp 8081 labels the port for web service types. Listing with semanage port -l shows mappings. Removing with -d reverses mistakes deliberately. Firewall permission and SELinux port permission are independent gates: both must open for a service on a custom port. The scenario fails on the SELinux gate with firewall already correct, a separation worth naming in diagnosis.

Two gates guard custom ports: firewalld and SELinux labels. Open both explicitly.

### Booleans toggle policy switches persistently

Booleans are named policy switches such as httpd_can_network_connect, listed with getsebool and set with setsebool. The -P flag writes the persistent value surviving reboots, while plain setsebool changes runtime only. Applications needing outbound connections or home directory access often depend on specific Booleans. Enabling broad Booleans to silence denials weakens policy more than targeted labelling, so the administrator enables only the switches the AVC evidence requires. Verification rereads getsebool output and retests the application under enforcing mode.

Persistent Booleans need -P. Runtime-only toggles evaporate at reboot.

### Customisation stays inside policy discipline

Persistent local modifications accumulate in file_contexts.local, port mappings, and Boolean overrides, all inspectable and removable. Documenting each customisation with its application justification keeps audits sane. Removing a customisation uses semanage -d counterparts, then restorecon returns paths to defaults. The exam end state checks mappings, port labels, Boolean values, and application function together. Customisation done as policy edits rather than mode disabling is SELinux administration proper, and denials should fall to zero for the repaired application.

Every customisation needs a removal path. Document mappings as you create them.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the custom application port and path labelling and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Label a custom application path and port persistently and enable its Boolean.

1. Record the fcontext mapping for the application data path.
2. Apply labels with restorecon and verify with matchpathcon and ls -Z.
3. Label the custom TCP port for the service type and verify the listing.
4. Set the required Boolean persistently with setsebool -P.
5. Retest the application under enforcing mode and confirm denials are gone.

```bash
semanage fcontext -a -t httpd_sys_content_t '/opt/appdata(/.*)?'
restorecon -Rv /opt/appdata
matchpathcon /opt/appdata/config.xml
semanage port -a -t http_port_t -p tcp 8081
semanage port -l | grep 8081
getsebool httpd_can_network_connect
setsebool -P httpd_can_network_connect on
getenforce
```

The mapping is recorded before application so relabels honour it, restorecon applies it, and matchpathcon proves policy agreement independently. Port labelling opens the SELinux gate separately from firewall rules. The Boolean uses -P for persistence, and enforcing mode throughout proves the fix is policy, not permissiveness.

| Customisation | Persistent record | Verify with |
|---|---|---|
| File context | semanage fcontext -a | matchpathcon, ls -Z |
| Port label | semanage port -a | semanage port -l |
| Boolean | setsebool -P | getsebool name |
| Removal | semanage ... -d | Listing shows absence |

## Common pitfalls

- **chcon as the fix.** Temporary labels vanish at relabel. Record mappings with semanage.
- **Firewall open, SELinux port closed.** Two gates, both required. Label the port too.
- **Runtime-only Boolean.** Reboot resets it. Use -P for persistence tasks.
- **Broad Boolean enabling.** Denial silence bought with weakened policy. Enable only evidenced switches.
- **Undocumented mappings.** Audits fail on mystery policy. Record justification per customisation.

## Exam focus

- Add persistent file context mappings with semanage fcontext.
- Label custom ports for service types persistently.
- Set SELinux Booleans persistently and verify them.
- Keep enforcement on while proving custom applications work.

## Summary

- The custom application port and path labelling comes first: read the current state before changing anything.
- **semanage fcontext makes mappings survive relabels**: semanage fcontext -a -t type path-pattern records a local file context definition in file_contexts.
- **Port labels bind network policy to services**: SELinux portcon entries in policy assign types to TCP and UDP ports.
- **Booleans toggle policy switches persistently**: Booleans are named policy switches such as httpd_can_network_connect, listed with getsebool and set with setsebool.
- **Customisation stays inside policy discipline**: Persistent local modifications accumulate in file_contexts.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
