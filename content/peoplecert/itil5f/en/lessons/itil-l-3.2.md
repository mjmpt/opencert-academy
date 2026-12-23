---
id: itil-l-3.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.2]
lang: en
title: "Discover and design activities"
summary: "Explain discovering demand and designing products and services that fit outcomes."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["A shared understanding of how value is defined and delivered", "Measurable performance and informed decision-making"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Municipal Permits Portal Pre-Procurement Brief
A city council wants to unify six aging permit websites, four shared email inboxes, and a busy telephone queue into a single resident permits portal. A software vendor quotes an attractive build price within 48 hours, yet legal counsel warns that statutory approval clocks vary sharply by permit type and frontline clerks report severe demand spikes after local elections. Before signing a procurement contract, **Discover** and **Design** activities must prove real demand, grade evidence quality, and lock down constraints and scope exclusions.
:::

## Discover: proving the problem, demand, and evidence strength

**Discover** answers "what real consumer problem is worth solving, for whom, and under what constraints?" before anyone quotes software or chooses a vendor. Strong discovery collects hard operational evidence rather than relying on one vivid executive anecdote:

- **Demand and failure volume**: 12 months of application counts, seasonal spikes, phone-queue abandonments, and rework rates by permit category.
- **Observed frontline workarounds**: shadowing clerks during peak weeks to uncover hidden legal exceptions and informal spreadsheets.
- **Hard constraints**: statutory deadlines, accessibility regulations, data-retention rules, and realistic staffing limits.

Crucially, disciplined discovery **grades evidence quality** and states what remains unknown. Design commits firmly where evidence is solid (statutory clocks) and keeps options flexible where uncertainty remains (new permit volume forecasts).

## Design: shaping the full offering, not just screen mockups

**Design** translates validated discovery findings into an actionable blueprint covering all four dimensions. Interface screens are only a fraction of design; a complete design decision record defines:

| Design area | What it settles before procurement | Late failure prevented |
|---|---|---|
| **Outcomes & Scope Exclusions** | Exact permit families included, explicit exclusions, and target resident outcomes | Unbounded scope creep midway through software build |
| **Legal & Accessibility Constraints** | Mandatory statutory timers, audit logs, and assistive-technology conformance | Launching a sleek portal that misses legal deadlines or fails accessibility audits |
| **Operating Model & Roles** | Frontline clerk handoffs, escalation owners, peak-week staffing, supplier boundaries | Building software nobody is staffed or trained to operate |
| **Prototypes of Hard Paths** | Lightweight prototypes tested with real residents and clerks on the two trickiest permit workflows | Discovering unworkable edge cases only after spending full build budget |

## Keeping Discovery open after Design sign-off

Discovery does not slam shut the moment a design document is approved. Early prototypes, supplier technical constraints, and early live support tickets inevitably uncover demand details missed during initial interviews. Treating discovery as an **ongoing feedback channel** lets teams adjust cheaply while changes are small, instead of defending flawed first assumptions until launch fails.

Similarly, involve residents, frontline staff, legal advisors, and accessibility specialists **early** and preserve dissenting evidence in the decision record. Consulting affected groups *after* procurement is signed turns design participation into a one-way announcement.

```text
Pre-procurement Discover & Design decision record:
- Discovery evidence:  12-month permit volumes, failure causes, post-election peak profile
- Evidence confidence: High on statutory deadlines (legal verified); Medium on online shift rate
- Design boundaries:   Building, event, and parking permits IN; heritage appeals OUT (phase 2)
- Prototype proof:     2 hardest permit flows tested with residents, clerks, and screen readers
- Gate to Acquire:     Named owner, operating model, accessibility pass, and unresolved risks logged
```

:::predict Predict before checking: a vendor offers a 20% discount if the council signs a fixed-scope portal contract this Friday before shadowing frontline clerks or checking permit-specific statutory deadlines. Why should the sponsor pause procurement?
**Quoting and signing a build before Discovery and Design locks the council into pricing an unverified problem.** Hidden statutory clocks, accessibility mandates, and peak-week clerk constraints will surface mid-build as costly change orders or a portal that fails live compliance on day one.
:::

:::warning Common Discover and Design traps
- **Jumping straight to vendor quotes**: an accurate price for the wrong scope is still wasted money.
- **Equating design with UI polish**: screens alone cannot substitute for legal compliance, roles, operating capacity, and exclusions.
- **Treating one vivid anecdote as validated demand**: grade evidence quality and explicitly record unknowns.
- **Omitting explicit scope exclusions**: without written boundaries, every stakeholder assumes their edge case is included.
- **Consulting frontline staff after contract signature**: late consultation announces decisions instead of catching flaws cheaply.
:::

:::exam-lens ITIL Foundation (Version 5) objective itil-3.2 checkpoints
- Place **demand, volume, workaround, and constraint evidence (Discover)** strictly ahead of solution pricing or vendor selection.
- Judge **Design** completeness across outcomes, operating roles, legal/accessibility constraints, measures, and **explicit exclusions**, not just user interface screens.
- Involve consumers, frontline staff, and specialists early, prototype the hardest workflows first, and keep discovery feedback loops open into build and operation.
:::
