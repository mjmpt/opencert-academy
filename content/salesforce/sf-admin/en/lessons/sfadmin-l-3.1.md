---
id: sfadmin-l-3.1
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-3.1]
lang: en
title: Sales features for accounts, contacts, and opportunities
summary: "Configure accounts, contacts, opportunities, and path based selling so pipelines stay honest and forecastable."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-applications-activities-and-mobile/review-sales-and-marketing-applications
    title: "Review Sales and Marketing Applications (Trailhead)"
    checked: 2026-12-11
    expect: ["Review Sales and Marketing Applications", "sales process"]
  - url: https://trailhead.salesforce.com/credentials/administrator
    title: "Salesforce Certified Platform Administrator (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Certified Platform Administrator", "Certified Platform Administrators are Salesforce pros"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Configuration ticket: aligning Accounts, Contacts, and Opportunities for two sales motions
A growing software company sells both direct enterprise subscriptions and short-cycle partner referrals. Sales reps currently mix both deal motions inside a single Opportunity Stage list, leaving discovery fields optional for enterprise deals and slowing down small referral deals. The VP of Sales asks you to configure separate **Sales Processes** and **Record Types**, enable **Opportunity Contact Roles**, and enforce stage-by-stage **Guidance for Success** with Lightning **Path** so managers get clean pipeline forecasts.
:::

## Core Sales Cloud data model: Account, Contact, Opportunity

Sales Cloud centers on three tightly connected standard objects:

- **Account**: represents a company, household, or organization you sell to or partner with. Supports **Account Hierarchies** (`Parent Account`) so reps can roll up subsidiaries under a global parent.
- **Contact**: represents an individual person affiliated with an Account. (Enable **Contacts to Multiple Accounts** when a consultant, board member, or buyer works with more than one company.)
- **Opportunity**: represents a qualified revenue deal with an **Amount**, **Close Date**, **Stage**, **Probability**, and **Forecast Category**.

Unlike custom objects, `Account`, `Contact`, and `Opportunity` share special native behaviors in Salesforce. For example, Opportunity has built-in **Stage History** tracking, **Forecast Category** rollups, and **implicit sharing** (users who gain access to an Opportunity automatically gain Read access to its parent Account). Always leverage these standard relationships instead of rebuilding deal tracking on custom objects.

## Sales Processes, Record Types, and Opportunity Stages

When a company runs two distinct sales motions (Direct Enterprise versus Partner Referral), pair **Sales Processes** with **Record Types**:

1. Create a **Sales Process** under Setup > Feature Settings > Sales > Sales Processes for each motion. A Sales Process selects which `Stage` picklist values belong to that motion (and each stage maps to a **Type** such as `Open`, `Closed/Won`, or `Closed/Lost`, a default **Probability %**, and a **Forecast Category** such as `Pipeline`, `Best Case`, `Commit`, `Closed`, or `Omitted`).
2. Create an **Opportunity Record Type** linked to each Sales Process, assign a tailored Page Layout or Dynamic Forms visibility rules, and grant Record Type availability via Profiles or Permission Sets.

| Configuration | Controls | Example in our scenario |
|---|---|---|
| **Sales Process** | Subset of Opportunity `Stage` picklist values | Direct uses `Security Review`; Referral skips straight to `Proposal` |
| **Record Type** | Ties a Sales Process + Page Layout + Picklist values together | `Enterprise_Direct` vs `Partner_Referral` |
| **Lightning Path** | Visual horizontal stage bar with **Key Fields** and **Guidance for Success** | Shows discovery checklist at `Qualification` stage |
| **Opportunity Contact Roles** | Links multiple Contacts to an Opportunity with a role & Primary flag | Tracks Economic Buyer, Champion, and Technical Evaluator |

Do **not** skip configuring **Forecast Categories** properly when adding new stages. If an admin creates a custom stage called `Pending Legal` and accidentally leaves its Forecast Category set to `Omitted`, every deal entering legal review vanishes from executive forecast calls until it closes.

## Track stakeholders with Contact Roles and Opportunity Teams

Complex B2B deals rarely involve just one person. **Opportunity Contact Roles** let reps attach multiple Contacts to a single Opportunity, tag each person's role (`Decision Maker`, `Influencer`, `Technical Buyer`), and mark one `Primary` contact. That enables accurate multi-touch attribution, email outreach targeting, and marketing ROI reporting via Campaign Influence.

When multiple internal employees collaborate on a major deal (for example, an Account Executive, a Solutions Engineer, and a Renewal Specialist), enable **Opportunity Teams** (and optionally **Account Teams**). Each team member receives a defined role and tailored Read or Read/Write access to the deal without loosening Organization-Wide Defaults for the entire sales floor.

## Guide execution with Path and Validation Rules

Activate **Lightning Path** on Opportunity (under Setup > User Interface > Path Settings) to give reps a clear visual progress bar across stages. For each stage, pick up to five **Key Fields** (such as `Amount`, `CloseDate`, and `NextStep`) and write short, concrete **Guidance for Success** bullets that remind reps what exit criteria must be met before advancing.

Pair Path guidance with targeted **Validation Rules** for non-negotiable gates (for example, requiring `Loss_Reason__c` whenever `StageName = Closed Lost`), keeping routine early-stage fields optional so reps actually keep the CRM up to date.

:::warning Account Teams and Opportunity Teams must be enabled before use
Neither Account Teams nor Opportunity Teams appear on Page Layouts until enabled in Setup (and default team access rules configured). Remind sales reps that team-based sharing is additive: granting a Solutions Engineer Read/Write via an Opportunity Team works even when Opportunity OWD is `Private`.
:::

:::predict A sales rep creates a new Opportunity and notices only four Stage values appear in the dropdown, whereas a colleague on the Enterprise team sees eight Stage values. Where should the admin look first?
Check the **Record Type** assigned to each Opportunity and the **Sales Process** linked to that Record Type. Sales Processes control which `Stage` picklist values are available on each Opportunity Record Type.
:::

## Verify sales configuration with a real deal walkthrough

Before rolling the new Sales Processes and Path settings to production, walk a test Enterprise Opportunity and a test Partner Referral Opportunity from `Qualification` through `Closed Won` inside a sandbox as a standard sales rep. Confirm that stage probabilities, Forecast Categories, Path Key Fields, Contact Roles, and Validation Rules fire cleanly at every transition, and verify both motions aggregate accurately inside a pipeline summary report.

## Configure Opportunity Field History, Big Deals, and Split Credit

Mature sales teams often ask for two additional safeguards alongside Sales Processes and Path. First, enable **Field History Tracking** on `Amount`, `CloseDate`, `StageName`, and `ForecastCategoryName` so sales managers can review exact slip-and-push timelines inside deal inspection meetings (for example, spotting an Opportunity whose Close Date was pushed out three consecutive quarters).

Second, review **Account Hierarchies** and **Partner Accounts** early when selling into enterprise conglomerates. Linking regional subsidiaries via `Parent Account` enables executive Account Hierarchy views showing combined open pipeline across every division without merging distinct billing entities into one overcrowded Account. If multiple reps co-sell a major contract and need quota credit split 60/40, evaluate **Opportunity Splits** (revenue and overlay splits) rather than creating duplicate shadow Opportunities that inflate total pipeline numbers artificially.

Remember also to review **Lead-to-Opportunity** handoff discipline regularly: requiring `CloseDate`, `Amount`, and a Next Step before moving past `Qualification` prevents cluttered pipelines full of zero-dollar placeholder deals.

## Audit Sales Process alignment during quarterly reviews

Once per quarter, review your active **Opportunity Stages**, default **Probabilities**, and **Forecast Categories** alongside sales leadership and finance. Remove unused stages that linger from discontinued product lines, confirm every open stage carries realistic probability weighting, and verify **Path** `Guidance for Success` bullets still match the team's current qualification checklist. When promoting updates to **Sales Processes** or **Record Types** via Change Sets, remember to include the modified `StageName` picklist values and any new **Lightning Path** configuration so staging and production stay completely aligned.

:::exam-lens Connect Sales Process to Record Type and Forecast Category
Exam questions frequently test the rule that **Opportunity** (along with Lead, Case, and Solution) uses a **Process** object (**Sales Process**) to control its `Stage` picklist values before linking to a **Record Type**. Remember **Opportunity Contact Roles** tie Contacts to deals for attribution, and **Forecast Categories** drive pipeline rollup accuracy.
:::
