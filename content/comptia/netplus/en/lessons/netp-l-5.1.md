---
id: netp-l-5.1
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-5.1]
lang: en
title: "The troubleshooting methodology"
summary: "The seven-step network troubleshooting method: identify the problem, establish and test a theory, plan and implement the fix, verify full functionality, and document findings, with practical techniques for each step."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/baseline
    title: "Baseline (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["baseline"]
  - url: https://csrc.nist.gov/glossary/term/configuration_management
    title: "Configuration management (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["configuration management"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
    title: "ipconfig (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["ipconfig"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Engineer reboots core switch before checking a loose patch cable
On Monday at 08:30, the help desk receives 15 tickets in ten minutes: "Internet not working". A junior technician starts rebooting the core switch, which drops every phone call in the building and does not fix the problem. The senior engineer stops him and walks through a method: who exactly is affected, what changed, what the evidence says, and what the least disruptive test is. The problem turns out to be a DNS server that ran out of disk space overnight. This lesson covers the structured method that avoids guesswork.
:::

## Follow the seven-step CompTIA troubleshooting methodology

### The seven steps

CompTIA's troubleshooting methodology for networks follows these steps, in order:

1. **Identify the problem**
   - Gather information: error messages, logs, monitoring alerts.
   - **Question users**: what exactly fails, since when, for whom, from where.
   - **Identify symptoms** and **determine whether anything has changed** (changes, updates, new devices, weather, power events).
   - **Duplicate the problem** if possible.
   - **Approach multiple problems individually**: one ticket may hide two issues.
2. **Establish a theory of probable cause**
   - **Question the obvious** (is it plugged in, is the service running).
   - Choose an approach: **top-to-bottom** or **bottom-to-top** through the OSI layers, or **divide and conquer** (start in the middle, such as with a ping, and move up or down based on the result).
   - Consider several possible causes.
3. **Test the theory to determine the cause**
   - If the theory is confirmed, determine the next steps to fix it.
   - If not, establish a new theory or **escalate**.
4. **Establish a plan of action** to resolve the problem and identify potential effects (downtime, other users, change approval).
5. **Implement the solution or escalate** as needed.
6. **Verify full system functionality** and, if applicable, **implement preventive measures**.
7. **Document findings, actions, outcomes and lessons learned.**

### Approaches compared

| Approach | How | Good when |
|---|---|---|
| Bottom-to-top (OSI 1 to 7) | Check cables and lights, then addressing, then services | Physical problems are likely, such as a new install |
| Top-to-bottom (OSI 7 to 1) | Start with the application, move down | One application fails, others work |
| Divide and conquer | Start at layer 3 or 4 with ping or a port test | Quick narrowing in large networks |
| Follow the path | Trace hop by hop from client to server | Routing and WAN problems |
| Compare with a working system | Find the difference | One user or site fails, others work |

### Scope questions that narrow fast

- **One user, a group or everyone?** One user points to the device or its port; a whole VLAN points to the switch or gateway; everyone points to a shared service or the internet link.
- **One application or all?** All applications failing suggests network; one suggests the service.
- **Since when?** Match the time to changes, logs and monitoring.
- **By name or by IP?** If `ping 10.0.5.30` works and `ping fileserver` does not, look at DNS.

### Tools in the first minutes

`ipconfig /all` or `ip addr`, `ping`, `tracert` or `traceroute`, `nslookup` or `dig`, the monitoring dashboard, recent change tickets and device logs. More tools are covered in the troubleshooting tools lesson.

### Questions that find what changed

"Has anything changed?" often gets the answer "no". Better questions get better answers: Did you install or update anything? Did you move your desk or plug in a new device? Did the problem start after a reboot, a power cut or a storm? Does it happen at a certain time of day? Does it happen at home too? Combine the answers with the change log, update history and monitoring graphs for the same time window.

```oca-lab
{
  "id": "netp-l-5-1-troubleshooting-steps",
  "type": "branch",
  "title": "Apply the CompTIA troubleshooting methodology",
  "prompt": "A finance workstation loses connectivity to the billing portal right after a morning patch cycle.",
  "trademark": "Simulated browser lab aligned to the CompTIA Network+ (N10-009) exam domain topics. CompTIA and Network+ are registered trademarks of CompTIA, Inc. OpenCert Academy is not affiliated with CompTIA.",
  "start": "identify",
  "nodes": {
    "identify": {
      "prompt": "What should you do before editing any switch or firewall settings?",
      "choices": [
        {
          "label": "Identify the problem scope, question users, and check recent changes",
          "next": "verify",
          "verdict": "best",
          "outcome": "You discover only one subnet lost DNS after the morning change",
          "explain": "Step 1 gathers facts and scope before forming theories."
        },
        {
          "label": "Reboot the core router immediately without gathering facts",
          "verdict": "avoid",
          "outcome": "Wider outage occurs and volatile logs are wiped",
          "explain": "Skipping identification risks unnecessary disruption."
        }
      ]
    },
    "verify": {
      "prompt": "You applied a targeted fix and the billing portal loads again. What finishes the ticket properly?",
      "choices": [
        {
          "label": "Verify full system functionality, implement preventive measures, and document findings",
          "verdict": "best",
          "outcome": "Regression is ruled out and the team records the root cause",
          "explain": "Final steps confirm recovery and preserve institutional knowledge."
        },
        {
          "label": "Close the ticket without testing other affected workstations",
          "verdict": "avoid",
          "outcome": "Partial fixes leave other hosts silently broken",
          "explain": "Always verify full functionality and document the outcome."
        }
      ]
    }
  }
}
```

## Establish theories, isolate variables, and document fixes

The senior engineer's walk-through of Monday's outage:

1. **Identify**: tickets come from users in all VLANs. Users say web pages do not load but Teams calls work. Monitoring shows the internet link at normal utilization. The change log shows nothing for the weekend, but the DNS server's disk alert fired at 03:12.
2. **Theory**: since calls (which use IP addresses learned earlier) work and web browsing fails, name resolution is a likely cause. Divide and conquer at layer 3 and 7:

```
C:\> ping 8.8.8.8
Reply from 8.8.8.8: bytes=32 time=12ms TTL=117
C:\> ping www.example.com
Ping request could not find host www.example.com.
C:\> nslookup www.example.com 10.0.5.10
*** dns1.corp.example can't find www.example.com: Server failed
```

3. **Test**: IP connectivity works; DNS queries to the internal server fail. The theory is confirmed. On the DNS server, the log volume is full and the DNS service has stopped.
4. **Plan**: free disk space by moving old logs, restart the DNS service; impact is minimal because DNS is already down. No change approval needed for the emergency fix; record it as an emergency change.
5. **Implement**: logs archived, service restarted.
6. **Verify**: users browse again; monitoring shows DNS response times normal. **Preventive measures**: log rotation configured, disk alert routed to the on-call phone instead of an unread mailbox, second DNS server added to the DHCP options.
7. **Document**: the ticket records the symptoms, the tests, the cause, the fix and the follow-ups.

Rebooting the core switch would have caused a new outage without touching the real cause.

Record the exact baseline symptom and test one hypothesis per change. Changing a VLAN, DNS server, and MTU together hides the true root cause even if the ticket temporarily clears.

:::predict After verifying full system functionality, what is the final step in the CompTIA troubleshooting methodology?
Document findings, actions taken, and outcomes so the team retains institutional knowledge and speeds future triage.
:::

:::warning Avoid changing multiple configuration items at the same time
- **Skipping straight to a fix.** Rebooting or reconfiguring without a theory can create new problems.
- **Not asking what changed.** Most outages follow a change, an update or an event.
- **Testing several changes at once.** You will not know which one helped. Change one thing at a time.
- **Not verifying with users.** The fix may solve the symptom for you but not for them.
- **No documentation.** The same problem returns and the next technician starts from zero.
- **Escalating too late or with no information.** Escalate with the evidence you collected.
- **Fixing the symptom and closing the ticket.** Restarting a service may restore it today while the cause, such as a full disk or a memory leak, returns next week. Record preventive actions and open a problem record when the cause is not fully removed.
:::

:::exam-lens Sequence troubleshooting steps and prevent premature resets
- Put the seven troubleshooting steps in order and identify which step a described action belongs to.
- Choose top-to-bottom, bottom-to-top or divide and conquer for a scenario.
- Identify good questions to scope a problem and to find what changed.
- Explain verification, preventive measures and documentation.

Key takeaways:

- Identify the problem, theorize, test, plan, implement or escalate, verify, document.
- Scope the problem: who, what, since when, what changed.
- Use OSI-based approaches or divide and conquer to narrow the cause.
- Change one thing at a time and verify with the users.
- Document so the fix and the lessons survive.
:::
