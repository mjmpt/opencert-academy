---
id: jn-l-5.2
exam: jncia-junos
exam_version: "Junos OS 21.2"
objective_ids: [jn-5.2]
lang: en
title: "Lab: running a maintenance window on a Junos router"
summary: "A worked maintenance procedure for an upgrade window: pre-checks saved to files, backups, the upgrade, post-checks compared with the baseline, a back-out plan, tracing for a problem protocol, and closing the change record."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/junos-install-upgrade/topics/concept/overview-junos-os-upgrade.html
    title: "Junos OS upgrade overview (Juniper documentation)"
    checked: 2026-11-24
    expect: ["upgrade"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/cli/topics/topic-map/junos-rescue-configuration.html
    title: "Rescue configuration (Juniper documentation)"
    checked: 2026-11-24
    expect: ["rescue"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/junos-overview/topics/concept/junos-software-tracing-logging-operations-overview.html
    title: "Tracing and logging operations overview (Juniper documentation)"
    checked: 2026-11-24
    expect: ["traceoptions"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/cli-reference/topics/ref/command/show-route.html
    title: "show route (Juniper CLI reference)"
    checked: 2026-11-24
    expect: ["show route"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
You have a two-hour window on Saturday at 06:00 to upgrade `edge-02`, the router that carries a branch office's internet access and site-to-site VPN. Change ticket CHG-5520 requires a recorded before and after health check, a tested way back, and a note of anything that changed. The branch manager has been told that the office will be offline for at most 20 minutes. This lab is the procedure the engineer follows, with the reasons behind each step. The same pattern works for any risky change, not only upgrades.
:::

## What you need to know

### Why a fixed procedure

Maintenance windows go wrong in the same few ways: no baseline to compare with, no backup when it is needed, a reboot that takes longer than planned, or a protocol that behaves differently after the change. A written procedure with checks at each stage turns a stressful window into a checklist. It also gives the change board evidence that the work was done as approved.

### Pre-checks and the baseline

The baseline is a set of outputs you capture before the change and capture again after it. The goal is not to read everything, but to compare. Choose outputs that summarize the device: release, alarms, interface states, route counts per protocol, protocol neighbors and recent log lines. Saving them to files on the device, then copying them off, makes the comparison easy.

### Backups

Two backups protect two kinds of failure. The **rescue configuration** sits on the device and can be loaded in seconds with `rollback rescue`. An **off-box copy** of the configuration protects against a failed disk or a device replacement. Both take a minute and are skipped far too often.

### Back-out plan

Write down, before the window, what you will do if the change fails and at what time you will decide. For a configuration problem: `rollback 1` or `rollback rescue`, then commit. For a software problem: the platform's method to boot the previous image, such as software rollback or the alternate partition. Set a decision time, for example 07:20, after which you back out no matter what, so the office is not left without service.

### Logging and tracing during the window

System logs record the upgrade, reboot and protocol state changes. If one protocol misbehaves after the upgrade, **traceoptions** give the detail needed to understand why. They are powerful but heavy: they write a lot to disk and use RE CPU. Enable them for the one protocol you are troubleshooting, with a size limit, read the file, then delete the traceoptions statement.

| Stage | Goal | Main commands |
|---|---|---|
| Pre-check | Baseline to compare | `show version`, `show system alarms`, `show interfaces terse`, `show route summary`, `show ospf neighbor` |
| Backup | Two ways back | `request system configuration rescue save`, `file copy` |
| Change | Install and reboot | `request system software add ... reboot` |
| Post-check | Same outputs, compare | Same commands, `file compare files` or off-box diff |
| Back out | Restore service | `rollback 1` or `rollback rescue`, platform image rollback |
| Close | Evidence | `show system commit`, saved outputs |

### Communicating during the window

A maintenance window has people waiting on the other side. Tell the branch contact when the router goes down and when it is back, and post the same times in the change ticket. If the back-out decision time arrives, announce the back-out before you start it. Clear updates stop users from opening duplicate incident tickets and help the service desk answer calls while the office is offline.

## How it works in practice

### 1. Capture the baseline

```text
user@edge-02> show version | save /var/tmp/pre-version.txt
user@edge-02> show system alarms | save /var/tmp/pre-alarms.txt
user@edge-02> show interfaces terse | save /var/tmp/pre-int.txt
user@edge-02> show route summary | save /var/tmp/pre-route.txt
user@edge-02> show ospf neighbor | save /var/tmp/pre-ospf.txt
user@edge-02> show log messages | last 100 | save /var/tmp/pre-log.txt
```

### 2. Back up

```text
user@edge-02> request system configuration rescue save
user@edge-02> file copy /config/juniper.conf.gz scp://backup@10.0.0.30/edge-02/
user@edge-02> show system storage
```

### 3. Upgrade

```text
user@edge-02> file copy scp://images@10.0.0.30/junos/<package-name> /var/tmp/
user@edge-02> request system software add /var/tmp/<package-name> reboot
```

Watch the console. Note the time the router goes down and the time it answers ping again.

### 4. Post-check and compare

```text
user@edge-02> show interfaces terse | save /var/tmp/post-int.txt
user@edge-02> show route summary | save /var/tmp/post-route.txt
user@edge-02> show ospf neighbor | save /var/tmp/post-ospf.txt
user@edge-02> file compare files /var/tmp/pre-int.txt /var/tmp/post-int.txt
user@edge-02> ping 8.8.8.8 source 10.60.0.1 count 5
user@edge-02> traceroute 10.0.0.30 source 10.60.0.1
```

Expected: new release in `show version`, no new alarms, the same interfaces up, similar route counts and OSPF neighbors back in state Full. Testing from the branch LAN address as `source` proves the path users take, not just the router's own path.

### 5. A problem protocol

Suppose OSPF to the hub stays in state ExStart. The engineer enables tracing briefly:

```text
[edit]
user@edge-02# set protocols ospf traceoptions file ospf-debug size 1m files 2
user@edge-02# set protocols ospf traceoptions flag error
user@edge-02# commit
user@edge-02# run show log ospf-debug | last 40
user@edge-02# delete protocols ospf traceoptions
user@edge-02# commit comment "CHG-5520 remove OSPF trace"
```

An MTU mismatch reported in the trace explains ExStart. Once it is fixed, the trace statement is removed and the trace file can be deleted with `file delete /var/log/ospf-debug`.

### 6. Close the ticket

Attach the pre and post files, the outage time measured in step 3, and the output of `show system commit`, which lists every commit in the window with its comment.

### Worked diagnostic: a healthy router can still miss the back-out threshold

During CHG-5520, `show version` confirms the new release and ping from the branch LAN succeeds, but `show ospf neighbor` has only three Full neighbors compared with four in the saved baseline. The branch manager's 07:20 decision time is approaching. The version string and one successful ping are not enough to call the upgrade healthy: a lost OSPF neighbor may remove routes used by another service. Compare the same pre-check and post-check outputs, inspect the affected neighbor and route summary, and determine whether the loss is understood and within the approved acceptance criteria. If not, follow the written back-out plan before the decision time. Preserve the observed outage duration and commit evidence. Use traceoptions only if a specific protocol question remains, limit the capture, and remove the configuration after diagnosis. Keep configuration and software recovery evidence distinct: the rescue configuration is for restoring configuration state, while an image rollback addresses a software problem. An off-box configuration copy protects against losing the device, but it does not prove that the prior software image is available. The ticket should name the selected recovery path and the person who will make the back-out decision.

:::predict CHG-5520 shows the new version and a successful source-address ping, but OSPF Full neighbors fell from four to three and the 07:20 back-out decision time is near. What evidence should determine whether to continue?
Compare the saved baselines, inspect the missing adjacency and route impact, and apply the approved acceptance criteria. A version match and one ping do not establish full service health. If the neighbor loss is not understood or the criteria fail, announce and execute the planned back-out before the decision time; record the result.
:::

:::warning Common pitfalls
- **Capturing a baseline but not saving it.** Screen scrollback is lost when the session drops during the reboot.
- **Comparing different commands before and after.** Use exactly the same commands so the comparison is fair.
- **No decision time for back-out.** Windows overrun while people keep trying one more fix.
- **Leaving traceoptions in the configuration.** They keep writing to disk and loading the RE.
- **Testing only from the router itself.** Use the LAN `source` address to test the path users take.
:::

:::exam-lens Exam focus
- Put the steps of a maintenance procedure in the right order.
- Choose commands to capture and compare the state before and after a change.
- Choose the right way back for a configuration or software problem.
- Explain when to use traceoptions and why to remove them afterwards.
- Use `show system commit` as evidence of changes.
:::

## Summary

- Baseline first: same commands before and after, saved to files.
- Two backups: rescue configuration on the device, a configuration copy off the device.
- Write the back-out plan and decision time before the window starts.
- Verify with protocol neighbors, route counts and pings from user source addresses.
- Use traceoptions briefly for one protocol, then remove them.
- Close with saved outputs and `show system commit` as evidence.
