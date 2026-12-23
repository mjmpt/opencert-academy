---
id: pca-l-6.3
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-6.3]
lang: en
title: "Deployment and release management in production"
summary: "How to manage releases on Google Cloud: release planning, progressive delivery with Cloud Deploy and traffic splitting, feature flags, rollback strategies, change windows and release metrics."
origin: ai-draft
sources:
  - url: https://cloud.google.com/deploy/docs/overview
    title: "Cloud Deploy overview"
    checked: 2026-11-24
    expect: ["cloud deploy"]
  - url: https://cloud.google.com/run/docs/overview/what-is-cloud-run
    title: "What is Cloud Run"
    checked: 2026-11-24
    expect: ["cloud run"]
  - url: https://cloud.google.com/artifact-registry/docs/overview
    title: "Artifact Registry overview"
    checked: 2026-11-24
    expect: ["artifact registry"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Bad release rolls back automatically after canary error spike
A ride-hailing company releases its rider app backend twice a week. Recent releases caused two incidents: one broke payments in one city for 40 minutes before anyone noticed, and one could not be rolled back because a database change had removed a column the old version needed. The head of engineering wants release management that limits the impact of bad releases, makes rollback always possible, and lets the business launch features city by city.
:::

## Manage blue/green, canary, and rolling production deployments

### Release versus deployment

**Deployment** puts new code on infrastructure; **release** exposes a change to users. Separating them (with feature flags and progressive delivery) lets you deploy often and release carefully.

### Progressive delivery

- **Canary**: route a small percentage of traffic to the new version, watch SLOs, then increase.
- **Blue-green**: keep the old version running and switch all traffic at once, with instant switch-back.
- **Rolling**: replace instances gradually.
- **Ring or cohort releases**: release first to internal users, then a city or region, then everyone.

On Google Cloud: **Cloud Deploy** delivery pipelines with canary and verification for GKE and Cloud Run; **Cloud Run revisions** with tagged URLs and percentage traffic splitting; **GKE Gateway** traffic splitting; MIG canary updates for VMs.

### Feature flags

Feature flags turn functionality on or off at run time per user, segment or region without deploying. They allow dark launches, city-by-city rollout, quick kill switches during incidents, and experiments. Keep flags few and short-lived; remove them after the feature is fully released.

### Rollback strategies

- **Roll back code**: route traffic back to the previous revision or release (Cloud Deploy rollback, Cloud Run traffic to the prior revision).
- **Roll forward**: deploy a fix quickly when rollback is harder.
- **Database changes**: use **expand and contract**: first add new columns or tables (compatible with old and new code), deploy code that uses them, migrate data, and only later remove old columns once no version needs them. This keeps rollback possible.
- **Immutable artifacts** in Artifact Registry with tags or digests make it clear what to roll back to.

### Change windows and governance

Some changes need windows (for example major database migrations) and approvals; routine low-risk changes should flow continuously through automated checks. Freeze periods (peak shopping days, exam seasons) reduce risk when the business is most sensitive. Record every release with version, changes, approver and outcome.

### Release metrics

Track **deployment frequency**, **lead time for changes**, **change failure rate** and **time to restore service**. They show whether release practices improve speed and safety together.

### Release readiness questions

Before approving a production release, the release owner should be able to answer yes to five questions. Has the same artifact passed tests in staging? Are database changes backward compatible? Is the rollback target known and tested? Are the SLO checks for the canary defined? Do support and operations know about user-visible changes? A release that fails one of these questions waits or goes out behind a feature flag. These questions take a minute and prevent most release-related incidents.

### Coordinating releases across services

When a feature spans several services, release them in an order that keeps every combination working: providers before consumers, with new API fields optional at first, and consumers switched on through a feature flag once all providers are live. Contract tests in each pipeline confirm that a provider change does not break existing consumers.

```oca-walkthrough
{
  "id": "pca-l-6-3-canary-flow",
  "mode": "flow",
  "platform": "Cloud Build & Cloud Deploy",
  "title": "Progressive canary rollout with automated rollback",
  "caption": "Validate new releases on a small traffic slice before promoting globally.",
  "trademark": "Illustrative architecture schematic aligned to the Google Cloud Professional Cloud Architect exam guide. Google Cloud, BigQuery, GKE, Cloud Run, Pub/Sub, Dataflow, and Cloud Interconnect are trademarks of Google LLC. OpenCert Academy is not affiliated with Google LLC.",
  "nodes": [
    {
      "id": "build",
      "label": "Cloud Build",
      "sub": "Test & sign image"
    },
    {
      "id": "reg",
      "label": "Artifact Registry",
      "sub": "Immutable digest"
    },
    {
      "id": "canary",
      "label": "Canary (5%)",
      "sub": "Monitor SLOs"
    },
    {
      "id": "full",
      "label": "Full Rollout / Rollback",
      "sub": "100% or revert"
    }
  ],
  "steps": [
    {
      "label": "1. Build and verify",
      "note": "Run automated tests, scan vulnerabilities, and sign container images.",
      "activeNodes": [
        "build"
      ]
    },
    {
      "label": "2. Push immutable digest",
      "note": "Store the signed image in Artifact Registry pinned by SHA256 digest.",
      "activeNodes": [
        "reg"
      ]
    },
    {
      "label": "3. Shift 5% canary traffic",
      "note": "Watch latency, 5xx errors, and saturation SLOs during soak window.",
      "activeNodes": [
        "canary"
      ]
    },
    {
      "label": "4. Promote or roll back",
      "note": "Advance to 100% when healthy, or revert traffic instantly on SLO burn.",
      "activeNodes": [
        "full"
      ]
    }
  ]
}
```

## Automate rollback triggers using error-budget and health metrics

The architect's release design:

1. **Pipeline**: Cloud Build builds once; Cloud Deploy promotes the release through dev, staging and prod.
2. **Production strategy**: canary at 5 percent for 20 minutes, 25 percent for 20 minutes, then 100 percent; verification jobs check payment success rate and latency SLOs at each step and roll back automatically on failure.
3. **City launches**: features ship behind flags keyed by city; operations turn a feature on in Lisbon, watch metrics for a day, then enable more cities.
4. **Database rule**: schema changes only by expand and contract, reviewed by a database owner; destructive changes wait at least two releases.
5. **Freeze**: no feature releases during New Year's Eve and major events; fixes allowed with approval.

Cloud Run traffic shifting used during an incident:

```bash
# Send all traffic back to the previous good revision
gcloud run services update-traffic rider-api --region=europe-west1 \
  --to-revisions=rider-api-00187-xuz=100
# Later, test the fixed revision with a tag before shifting traffic
gcloud run services update-traffic rider-api --region=europe-west1 \
  --set-tags=candidate=rider-api-00189-pqd
```

The next bad release affects 5 percent of requests for six minutes before automatic rollback, and the city flag system lets the business launch a new payment method in one market without risk to others.

### Communicating releases

Users and support teams need to know what changed. Publish release notes for each production release, tell support about user-visible changes in advance, and announce maintenance windows. Internally, link each release to its tickets and pull requests, so an incident responder can see in seconds what went out and when.

Adopt expand-and-contract schema migrations so application rollbacks remain safe even when database tables gain new columns.

:::predict How does a canary release limit blast radius compared with an all-at-once deployment?
A canary routes a small percentage of live traffic to the new version first so metrics catch regressions before full rollout.
:::

:::warning Avoid tying irreversible database schema drops to the same deploy as app code
- **Releasing to everyone at once.** A bad change hits all users. Use canaries and cohorts.
- **Canaries without automatic checks.** People miss regressions. Verify SLOs and roll back automatically.
- **Destructive schema changes in the same release.** Rollback becomes impossible. Expand and contract.
- **Too many long-lived feature flags.** Code becomes hard to reason about. Remove flags after rollout.
- **Mutable tags such as latest.** It is unclear what runs. Deploy by digest or immutable version.
- **No release record.** Incidents take longer to diagnose. Record version, changes and approver.

- **Releasing on Friday evening.** Fewer people are around to notice and fix problems. Release in working hours when the team can watch the canary.
- **Skipping staging for "small" changes.** Small configuration changes cause large incidents. Send every change through the same pipeline.
:::

:::exam-lens Design safe progressive delivery and automated rollback strategies
- Separate deployment from release and use feature flags.
- Choose canary, blue-green, rolling and cohort releases, with Cloud Deploy and traffic splitting.
- Design rollback, including expand-and-contract database changes.
- Apply change windows, freezes and release metrics.

Key takeaways:

- Deploy often, release carefully with progressive delivery and flags.
- Automatic verification and rollback limit the damage of bad releases.
- Expand-and-contract keeps database changes reversible.
- Immutable artifacts make rollback targets clear.
- Release metrics show whether delivery is getting faster and safer.
- Answer the five release readiness questions before approving a production release, and coordinate multi-service releases so providers go first and consumers follow behind feature flags.
- Release in working hours, send every change through the pipeline, and watch the canary until it completes.
- Publish release notes for every production release.
:::
