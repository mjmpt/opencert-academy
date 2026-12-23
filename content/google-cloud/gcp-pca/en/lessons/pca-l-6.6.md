---
id: pca-l-6.6
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-6.6]
lang: en
title: "Ensuring reliability in production: chaos engineering, load testing and penetration testing"
summary: "How to prove and improve reliability on Google Cloud: load and stress testing, chaos engineering and failure injection, game days, disaster recovery tests, penetration testing rules, and acting on the results."
origin: ai-draft
sources:
  - url: https://cloud.google.com/architecture/infra-reliability-guide
    title: "Google Cloud infrastructure reliability guide"
    checked: 2026-11-24
    expect: ["reliability"]
  - url: https://cloud.google.com/architecture/framework/reliability
    title: "Well-Architected Framework: reliability pillar"
    checked: 2026-11-24
    expect: ["reliability"]
  - url: https://cloud.google.com/compute/docs/regions-zones
    title: "Regions and zones"
    checked: 2026-11-24
    expect: ["zone"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Game day validates failover under simulated zone outage and load
An e-commerce company's platform has a 99.95 percent SLO, multi-zone deployments and a disaster recovery plan, all on paper. Nobody has ever failed a zone on purpose, the last load test was two years ago at half today's traffic, and a customer's security questionnaire asks for a recent penetration test report. Before the holiday season, the CTO asks the architect to prove the platform is as reliable and secure as the design says.
:::

## Prove production reliability with chaos, load, and penetration testing

### Why test reliability

Designs contain assumptions: autoscaling reacts fast enough, failover works, timeouts and retries behave, the database handles peak load. Only testing confirms them. Google Cloud's reliability guidance stresses designing for failure and testing recovery, because systems change and untested recovery paths fail when needed.

### Load and stress testing

- **Load testing** checks behavior at expected peak traffic: latency, error rate and resource use stay within SLOs.
- **Stress testing** pushes beyond peak to find breaking points and how the system fails (gracefully or not).
- **Soak testing** runs high load for hours to find leaks and slow degradation.

Run tests against a production-like environment with realistic data volumes and traffic patterns (for example with open-source tools running on GKE or Compute Engine), watch quotas (load tests can hit them), and check that autoscaling, caches and databases behave as designed.

### Chaos engineering

**Chaos engineering** deliberately injects failures to see whether the system tolerates them:

- Terminate instances or pods; drain a node pool; fail a zone by shifting traffic away or removing backends.
- Add latency or errors to a dependency (for example with a service mesh fault injection).
- Block access to a downstream service; fill a disk; exhaust a connection pool in staging.

Start in staging, define a hypothesis ("if zone b fails, availability stays above 99.9 percent and no manual action is needed"), limit the blast radius, have a stop button, and observe with dashboards. Move careful experiments to production only when confidence and safeguards are in place.

### Game days and DR tests

A **game day** is a planned exercise where teams respond to a simulated failure as if it were real: an incident commander, communication, runbooks. **DR tests** include restoring backups, promoting replicas, and failing over to another region, with measured RTO and RPO compared to targets.

### Penetration testing

Penetration testing finds vulnerabilities an attacker could exploit. On Google Cloud, customers may test their own resources without asking Google for permission, but must follow the **Acceptable Use Policy and Terms of Service** and only test their own projects and applications. Use qualified testers, agree scope and rules of engagement, test from outside and inside, and track findings to closure. Combine with continuous vulnerability scanning and Security Command Center.

### Acting on results

Every test produces findings: a timeout too long, an alert that did not fire, a runbook step that was wrong, a quota too low. Track them like postmortem actions with owners and dates, and re-test after fixes.

### Testing safely in production

Some failure behaviors only appear in production, with real traffic and real dependencies. If you test there, do it gradually: start with experiments that affect a small share of traffic or a single instance, run them in working hours with the team watching, keep an automatic stop when SLOs degrade, and announce them to support teams. Over time, teams that test regularly find that real incidents become smaller and shorter.

## Run controlled experiments with clear abort conditions

The architect's pre-holiday program:

1. **Load test** in a staging environment sized like production: ramp to 3 times last year's peak over 30 minutes, hold for 2 hours. Findings: the cart service's database connections saturate at 2.4 times peak; the fix is a connection pooler and a larger instance tier. Re-test passes at 3 times peak with p95 latency 280 ms.
2. **Zone failure game day** in staging: remove all backends in one zone from the load balancer and cordon the GKE node pool there. Hypothesis holds for web and API tiers, but a batch job pinned to that zone stops; it is moved to a regional configuration.

```bash
# Simulate loss of zone europe-west1-b for a GKE node pool in staging
kubectl cordon -l topology.kubernetes.io/zone=europe-west1-b
kubectl drain -l topology.kubernetes.io/zone=europe-west1-b --ignore-daemonsets --delete-emptydir-data
```

3. **Dependency failure**: fault injection adds 2 seconds of latency to the recommendation service; the product page should degrade gracefully. It does not: the page waits. A timeout of 300 ms with a fallback is added.
4. **DR test**: promote the cross-region database replica and redirect traffic in the staging DR environment; measured RTO 52 minutes against a 60-minute target.
5. **Penetration test** by an external firm against the production web app and APIs under written rules of engagement; three medium findings fixed within two weeks; the report summary goes to the customer.

The holiday season peak reaches 2.6 times last year's traffic with no SLO breach.

### Making testing continuous

One-off tests go stale as the system changes. Schedule load tests before every major event and after large architecture changes, run small chaos experiments every month in staging, rotate game day scenarios each quarter, and keep the results in a shared reliability log. Over time, the tests themselves become part of the platform: automated load tests in the pipeline for critical services, and failure injection as a regular step in staging.

Schedule quarterly game days combining synthetic traffic spikes with single-zone failures so on-call engineers build muscle memory in calm conditions.

:::predict What must always be defined before launching a production chaos engineering experiment?
A clear steady-state hypothesis, strict blast-radius limits, monitoring visibility, and an immediate abort/rollback trigger.
:::

:::warning Avoid running load or penetration tests without written scope and approval
- **Testing only at expected peak.** Real peaks exceed forecasts. Test well beyond expected load.
- **Chaos experiments without a hypothesis or stop button.** They become uncontrolled outages. Plan, limit and observe.
- **Tests that hit quotas.** Results are misleading and can affect other projects. Check and raise quotas for the test.
- **DR plans never executed.** Recovery times are unknown. Test and measure.
- **Penetration testing outside your own resources or rules.** It can violate terms or harm others. Test only your own projects under agreed scope.
- **Findings without follow-up.** The same weaknesses remain. Track actions and re-test.
:::

:::exam-lens Validate resilience assumptions continuously before real incidents strike
- Plan load, stress and soak tests with realistic conditions.
- Apply chaos engineering safely: hypothesis, blast radius, observation, stop conditions.
- Run game days and DR tests, and compare results with SLOs, RTO and RPO.
- Know the rules for penetration testing on Google Cloud and track findings.

Key takeaways:

- Reliability claims need tests, not only designs.
- Load and stress tests find capacity limits and failure modes.
- Chaos engineering and game days prove that failures are handled.
- DR tests measure real recovery against targets.
- Penetration tests and their follow-up keep the platform secure.
:::
