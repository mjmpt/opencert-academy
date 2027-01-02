---
id: cplus-l-4.6
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-4.6]
lang: en
title: "Reading events and baselines to spot cryptojacking and zombie instances"
summary: "Builds a monitoring baseline from real event sources, then matches deviations such as pinned CPU, new outbound connections and odd console logins to attack types from cryptojacking to ransomware and DDoS."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty (AWS)"
    checked: 2027-01-02
    expect:
      - "amazon guardduty is a threat detection service that continuously monitors, analyzes, and processes aws data sources and logs in your aws environment."
      - "unauthorized cryptomining activity in your amazon elastic compute cloud (amazon ec2) instances and container workloads."
      - "data exfiltration and destruction that can lead to a ransomware event."
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What is AWS CloudTrail (AWS)"
    checked: 2027-01-02
    expect:
      - "aws cloudtrail lake is a managed data lake for capturing, storing, accessing, and analyzing user and api activity on aws for audit and security purposes."
      - "the cloudtrail console provides a user interface for performing many cloudtrail tasks such as: viewing recent events and event history for your aws account."
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/security_iam_id-based-policy-examples.html
    title: "Identity-based policy examples for AWS CloudTrail (AWS)"
    checked: 2027-01-02
    expect:
      - "this policy grants permissions to view the cloudtrail console"
      - "cloudtrail:lookupevents"
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-lake-service-availability-change.html
    title: "CloudTrail Lake availability change (AWS)"
    checked: 2027-01-02
    expect:
      - "existing customers can continue to use the service as normal"
      - "cloudtrail lake will only receive critical bug fixes and security updates"
  - url: https://www.cisa.gov/topics/cyber-threats-and-advisories
    title: "Cyber Threats and Advisories (CISA)"
    checked: 2027-01-02
    expect:
      - "by staying current on threats and risk factors, cisa helps ensure our nation is protected against serious cyber dangers."
  - url: https://www.cisa.gov/known-exploited-vulnerabilities-catalog/reducing-significant-risk-known-exploited-vulnerabilities
    title: "Reducing the Significant Risk of Known Exploited Vulnerabilities (CISA)"
    checked: 2027-01-02
    expect:
      - "prioritize remediation of the listed vulnerabilities to reduce the likelihood of compromise by known threat actors"
      - "the vulnerability has been actively exploited in the wild"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Kellerman College lab cluster and the weekend bill

Kellerman College runs a shared compute cluster for its materials science labs: sixty virtual machines, mostly idle between grading periods, billed to a central budget. On the first Monday of the quarter the finance office sends a ticket. The weekend compute cost came in at three times the usual rate, and no lab claims to have run a job. The cluster engineer opens the monitoring dashboards and finds five machines at full CPU since Friday night, each running a process none of the labs recognizes. The questions for the incident review are simple to state: what was normal for this cluster, when did it stop being normal, and which log says who or what started it.

:::

## A baseline is a measured habit, not a vendor default

Deviation from the baseline only means something if the baseline is real. For a shared cluster like Kellerman's, the baseline is the recorded pattern of CPU, memory, network egress, API call rates and console sign-ins across a normal week, plus the ports each machine should have open. Everything in the incident is a comparison: this Saturday against every other Saturday, this machine against the others in its group.

The weekend numbers make the deviation concrete:

```text
weekday cpu baseline   = (62 + 58 + 61 + 57 + 60) / 5 = 59.6 percent
weekend cpu baseline   = 12 percent
observed saturday cpu  = 96 percent sustained on 5 of 60 machines
deviation              = 96 minus 12 = 84 points above the weekend profile
```

Two properties make a baseline usable. It must come from the same sources the alerts will, so the comparison is like for like. And it must be re-measured after every planned change, because a cluster that doubles in size changes its own normal.

## The bill spike that found the miner

Unauthorized cryptomining is the classic way a quiet workload turns expensive. The pattern in this incident matches it closely: machines with no scheduled work run at sustained full CPU, the process restarts when killed, and the cost lands on a metered bill. A threat detection service such as Amazon GuardDuty lists exactly this in the scenarios it detects: unauthorized cryptomining activity on EC2 instances and container workloads, found by processing logs and traffic sources with threat intelligence and machine learning.

The hunt for the entry point runs through the audit trail. CloudTrail records actions taken by a user, role or service, including console, command line and API activity, so the log answers who or what took which action, on what resource, and when. Kellerman's engineer filters the days before Friday for API calls that create instances, modify security groups or attach new keys, and finds the foothold: a neglected test virtual machine, still reachable, running an outdated web application.

## Zombie instances and the ports they leave open

The five mining machines are best described as compromised instances working for someone else. The same pattern at larger scale is a botnet: many machines, owned by different people, responding to one attacker. A machine that has joined one shows a recognizable signature. It contacts addresses with no business reason, often on odd ports, often in a regular rhythm, and often at hours when nobody in the lab is working.

Unnecessary open ports are both a symptom and a cause. A port that no service needs is a door with nothing behind it except the operating system's response, and scanners find it. Kellerman's remediation list therefore pairs every detection with a port review: close what has no owner, restrict the rest to the ranges that need them, and record the expected state so the next deviation is measurable. Flow level logs give the evidence; the threat intelligence feeds behind detection services flag the destinations.

## Reading the audit trail when the alert lands

CloudTrail offers three event paths, and their limits matter when an incident outlasts the week. Event history provides a viewable, searchable, downloadable and immutable record of the past 90 days of management events in one AWS Region. Its use is still governed by the account's permissions. Do not treat it as visible to every account user or as a complete record of data events. A trail can deliver an ongoing record to storage the team controls. CloudTrail Lake is a managed query service for event data stores, but since May 31, 2026 it is closed to new customers. Existing customers can continue to use it, although AWS says it will receive only critical bug fixes and security updates. Check customer eligibility before designing around Lake. For a durable audit record, configure a trail or event data store with suitable event selection, retention, access controls and protection against deletion, then verify delivery and retrieval.

| Retention path | How long | Who reaches it | Fits |
|---|---|---|---|
| Event history | Past 90 days of management events per Region | Principals with the required event lookup permissions | First look at a recent incident |
| Trail to protected storage | According to storage and lifecycle settings | Principals granted access to the destination and logs | Ongoing record beyond the event-history window |
| CloudTrail Lake event data store | Existing customers only, retention depends on configuration | Authorized users with query permissions | Queries across event fields for existing customers |

For Kellerman College, Event history can help trace a recent mining foothold when the responder has permission to look up events. It does not by itself provide a long-term archive. The college should configure a trail to protected storage, define retention and access separately, and test that the required events can be retrieved after the change. Existing CloudTrail Lake customers may continue using their event data stores, but a new customer cannot select Lake as a new architecture after the published cutoff.

## Matching symptoms to attack types

The incident review turns one finding into a taxonomy the lab can act on. Each symptom has a most likely cause and a first check that confirms or kills it.

| Symptom in the logs | Likely attack type | First check |
|---|---|---|
| Sustained full CPU on idle machines, restart-heavy unknown processes | Cryptojacking | Detection finding for unauthorized cryptomining, process list |
| Files renamed or encrypted, a note demanding payment | Ransomware | Malware findings, isolate, follow ransomware response guidance |
| One endpoint swamped by traffic from many sources | DDoS | Mitigation logs, threshold exceedance at the edge |
| Console sign-in from a new place, then a burst of API calls | Compromised credentials | Audit trail of the session's actions |
| Regular outbound connections to known bad addresses | Zombie instance in a botnet | Destination reputation, isolate the machine |
| Users entering credentials on a lookalike page | Phishing, social engineering | Mail logs, reset the affected accounts |

Two of these deserve a second look. Exfiltration and destruction of data can lead to a ransomware event, so a ransomware case is also a data handling case, not only a malware cleanup. And phishing is a human attack: the technical logs show the aftermath, but the entry was a person convinced to act.

## Turning the finding into a change

CISA publishes alerts and advisories and maintains the Known Exploited Vulnerabilities catalog as an input to vulnerability prioritization. In this fictional case, the team checks the exact product, version and CVE before treating it as a catalog match. CISA recommends prioritizing listed vulnerabilities to reduce compromise risk. The listing informs the urgency decision; it does not replace checking exposure, available remediation and the organization's response process.

:::warning The patch that waits for the semester

The lab defers the fix because exams are running and the window feels risky. The mining operation does not pause for exams. It expands to the other machines with the same outdated application, and the next bill doubles. Schedule the patch for the earliest possible window, close the exposed port until then, and treat the deferral itself as a risk decision with a named owner and a date. A detection without a remediation path is a subscription to the same incident.

:::

:::exam-lens Naming the attack from its evidence

Objective 4.6 asks you to name the attack from events and pick the response. Read the evidence for its shape. Sustained compute on idle machines with metered cost points to cryptojacking. Mass traffic aimed at one endpoint points to DDoS. Encrypted files and a payment demand point to ransomware. Valid credentials used from the wrong place point to leaked or phished credentials. Machines calling out to attacker infrastructure point to zombie instances. The common wrong turn is treating every spike as an outage and restarting the workload, which destroys the evidence in the audit trail and leaves the foothold in place. Find who did what and when before you clean up.

:::
