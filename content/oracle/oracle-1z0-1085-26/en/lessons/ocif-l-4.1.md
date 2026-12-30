---
id: ocif-l-4.1
exam: oracle-1z0-1085-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [ocif-4.1]
lang: en
title: "OCI pricing models: Free Tier, Pay As You Go, Universal Credits, and BYOL"
summary: "Compare OCI Free Tier (Always Free and Free Trial), Pay As You Go, Oracle Universal Credits (Annual Flex), and Bring Your Own License (BYOL) models."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/FreeTier/freetier.htm
    title: "Oracle Cloud Infrastructure Free Tier (Oracle)"
    checked: 2026-12-30
    expect: ["Oracle Cloud Infrastructure Free Tier", "Always Free"]
  - url: https://www.oracle.com/cloud/pricing/
    title: "Oracle Cloud Pricing (Oracle)"
    checked: 2026-12-30
    expect: ["Universal Credits"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cloud procurement kickoff
A mid-sized software company is planning its move into OCI with three distinct budget profiles: a developer sandbox team testing Autonomous Database for two weeks, a startup analytics app with unpredictable traffic spikes, and an enterprise ERP migration bringing existing on-premises Oracle Database Enterprise Edition licenses into the cloud. Choosing the wrong OCI purchasing model either wastes unused commitments or misses major license discounts.
:::

## OCI Free Tier: Always Free and Free Trial

Anyone evaluating OCI can start without an upfront purchase through the **OCI Free Tier**, which combines two distinct entitlements inside a new commercial tenancy:

1. **Free Trial**: A time-limited promotional credit allowance valid for **30 days** across most OCI services (compute, storage, networking, databases, and AI/analytics services). Once the 30-day window ends or trial credits run out, trial-only paid resources are paused and reclaimed unless you explicitly upgrade to a paid account.
2. **Always Free**: A permanent set of core cloud resources that **never expire** and carry zero recurring charges as long as the tenancy stays within Always Free quotas. Always Free resources include limited Ampere Arm or AMD Micro Compute instances, Block Volume capacity, Object Storage and Archive Storage capacity, Autonomous Database instances, Load Balancer bandwidth, and outbound data transfer quotas inside your **home region**.

Keep two operational limits in mind for the exam:

- Always Free resources are provisioned inside your **home region** (and are unavailable in US Government Cloud regions).
- Always Free resources have strict capacity caps; upgrading to a paid account lets you keep your Always Free resources at zero cost while paying only for additional usage beyond those free allowances.

## Pay As You Go (PAYG)

**Pay As You Go (PAYG)** is OCI's flexible consumption model with **zero upfront commitment** and **zero minimum spend**. You provision Compute, Storage, Networking, and PaaS services on demand and receive an invoice at the end of each billing cycle solely for actual metered usage (per-second compute billing, per-GB-month storage, or hourly database usage).

Choose Pay As You Go when:

- Workloads are new, seasonal, experimental, or highly variable.
- A team wants to move out of Free Trial without committing to an annual spend contract.
- A project needs immediate access to higher service limits than Free Tier allows while keeping the freedom to scale down to zero without penalty.

## Oracle Universal Credits (Annual Flex)

For predictable or growing enterprise cloud footprints, **Oracle Universal Credits** provide discounted pricing in exchange for a pre-purchased **annual monetary commitment** (commonly called **Annual Flex**):

- **Pre-paid pool usable across OCI services**: Rather than locking credits to a single VM shape, region, or specific PaaS service, you draw down one unified credit balance across almost any eligible OCI IaaS or PaaS service in any commercial region at discounted rates.
- **Flexibility as architectures evolve**: If a team retires older Compute VMs mid-year and shifts spend toward OCI Kubernetes Engine or Autonomous Database, the same Universal Credits balance covers the new services automatically without renegotiating contracts.
- **Overage handling**: If consumption exceeds your committed annual pool before the term ends, additional usage continues smoothly at your contracted rate rather than shutting down production workloads. (Usage beyond the committed pool is billed at the agreed overage or Pay As You Go rate without interrupting running resources.)

| Pricing model | Upfront commitment | Contract term | Eligible services and flexibility | Best-fit scenario |
|---|---|---|---|---|
| **Always Free** | None | Ongoing (no expiration) | Selected core services in home region | Learning OCI, prototypes, tiny personal tools |
| **Free Trial** | None | 30-day promotional window | Broad OCI service catalog up to credit cap | Proof of concept, short evaluations |
| **Pay As You Go (PAYG)** | None | Monthly metered billing | Full OCI catalog; pay only for actual consumption | Unpredictable workloads, startups, variable dev/test |
| **Universal Credits (Annual Flex)** | Pre-committed annual spend | Annual / multi-year term | Full OCI catalog at discounted rates; switch services freely | Production enterprise workloads with steady spend |

:::exam-lens Universal Credits versus Pay As You Go
Exam scenarios on `ocif-4.1` contrast **Pay As You Go** with **Universal Credits (Annual Flex)**:
- Needs **no upfront commitment** and bills strictly after consumption -> **Pay As You Go**.
- Wants **discounted rates in exchange for an annual spend commitment** while staying free to shift spend between Compute, Storage, and Database services -> **Universal Credits (Annual Flex)**.
:::

## Bring Your Own License (BYOL)

Organizations running Oracle Database, WebLogic, or other eligible Oracle software on-premises often hold active **Oracle Technology licenses with active Software Update License and Support**. Under **Bring Your Own License (BYOL)**, you apply those existing on-premises processor licenses toward equivalent OCI PaaS services (such as Autonomous Database, Base Database Service, Exadata Database Service, or Oracle Analytics Cloud) or Marketplace VMs.

Key BYOL behaviors to know:

- **Lower cloud metering rate**: When creating a PaaS database in OCI, toggling the license type from **License Included** to **Bring Your Own License (BYOL)** charges you only for the underlying cloud infrastructure and management automation, avoiding paying a second time for the Oracle software license itself.
- **License Included**: Best when you do not own existing Oracle software licenses and want one unified cloud rate covering both hardware and software licensing.
- **Dedicated VM Host alignment**: For third-party or Oracle core-licensed software requiring physical host boundaries, pairing BYOL with **Dedicated Virtual Machine Hosts (DVMH)** or **Bare Metal** shapes keeps core counting clean and auditable.

## OCI Support Rewards and uniform global pricing

Two additional pricing differentiators show up frequently in OCI Foundations (`ocif-4.1`):

1. **Uniform global pricing**: Unlike providers that charge different unit rates depending on whether you deploy in North America, Europe, South America, or Asia-Pacific, **OCI charges the exact same price for services across all commercial public regions worldwide**. Teams do not pay a regional premium when deploying closer to customers in Tokyo, Frankfurt, or Sao Paulo.
2. **Oracle Support Rewards**: Customers using Universal Credits who also pay for eligible on-premises Oracle technology support agreements earn **Support Rewards** credits automatically for every dollar of OCI usage, reducing their on-premises Oracle support bill (up to 100 percent for Unlimited License Agreement customers in qualifying programs).

:::predict A company holds active on-premises Oracle Database Enterprise Edition processor licenses and plans to migrate two databases to OCI Autonomous Database while shifting compute capacity between VMs and OKE over the next 24 months. Which combination minimizes total cost?
Combine **Oracle Universal Credits (Annual Flex)** for the committed multi-service cloud spend discount with **Bring Your Own License (BYOL)** on Autonomous Database so the team pays only the cloud infrastructure rate rather than License Included rates.
:::

:::warning Watch Free Tier and BYOL traps
- **Do not rely on Free Trial credits for permanent production workloads**: When the 30-day trial period expires, paid-only services stop unless you upgrade to a paid account.
- **Always check BYOL license eligibility before toggling BYOL**: Choosing BYOL in the OCI Console reduces your OCI hourly bill, yet legally requires holding valid, properly sized on-premises licenses with active Oracle support.
- **Check current service rates on Oracle's pricing page**: Specific unit rates and Always Free quotas evolve; always verify current figures on [Oracle Cloud Pricing](https://www.oracle.com/cloud/pricing/) rather than relying on memorized numbers.
:::

Matching Free Tier for evaluation, Pay As You Go for variable workloads, Universal Credits for committed enterprise spend, and BYOL for existing software licenses aligns cloud procurement directly with business needs.
