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

Crucially, disciplined discovery **grades evidence quality** and states what remains unknown. Design commits firmly where evidence is solid (statutory clocks verified by legal counsel) and keeps options flexible where uncertainty remains (how quickly residents will shift from telephone calls to online forms). Assigning confidence grades, such as High for verified legal duties, Medium for historical channel mix, and Low for future adoption forecasts, prevents unverified guesses from hardening into fixed vendor scope.

Notice why skipping discovery turns into expensive rework later in the municipal portal project:
- A vendor quoting within 48 hours prices the happy-path form screens while ignoring six separate statutory approval timers across building, event, and parking permits.
- Without shadowing frontline clerks during post-election spikes, designers miss the manual exception checks clerks run on incomplete heritage filings.
- Without testing assistive screen-reader navigation early, accessibility defects surface only at final acceptance testing when layout changes cost ten times more.

## Design: shaping the full offering, not just screen mockups

**Design** translates validated discovery findings into an actionable blueprint covering all four dimensions. Interface screens are only a fraction of design; a complete design decision record defines:

| Design area | What it settles before procurement | Late failure prevented |
|---|---|---|
| **Outcomes & Scope Exclusions** | Exact permit families included, explicit exclusions, and target resident outcomes | Unbounded scope creep midway through software build |
| **Legal & Accessibility Constraints** | Mandatory statutory timers, audit logs, and assistive-technology conformance | Launching a sleek portal that misses legal deadlines or fails accessibility audits |
| **Operating Model & Roles** | Frontline clerk handoffs, escalation owners, peak-week staffing, supplier boundaries | Building software nobody is staffed or trained to operate |
| **Prototypes of Hard Paths** | Lightweight prototypes tested with real residents and clerks on the two trickiest permit workflows | Discovering unworkable edge cases only after spending full build budget |

### Prototyping the hardest paths first

Teams frequently waste early design weeks polishing login screens and standard profile pages while leaving complex legal exceptions until last. Strong design reverses that order: build rough clickable prototypes of the two hardest permit workflows, specifically multi-party event permits with overlapping noise rules and post-election commercial sign renewals, and watch real residents and frontline clerks walk through them with assistive screen readers active. Watching five users stall on an ambiguous statutory question reveals more design truth in two afternoons than a 60-page requirements specification reviewed in isolation.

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

### Passing the pre-procurement gate to Acquire and Build

Before the council issues a formal tender or signs any build contract, the service owner verifies four concrete readiness items against the decision record above:
1. **Verified scope boundary**: Building, event, and parking permits sit inside scope with statutory clocks documented, while heritage appeals sit explicitly in the phase-two exclusion list.
2. **Evidence-graded assumptions**: Every uncertain volume assumption (such as the expected percentage of telephone callers switching online) carries a Medium confidence rating and a flexible licensing or support-tier buffer.
3. **Signed operating model**: Frontline clerk supervisors, legal compliance leads, and support teams have confirmed peak-week staffing coverage and exception handoffs.
4. **Dissent and risk log**: Remaining objections from clerks or accessibility testers are recorded with named owners rather than smoothed over to hit Friday's vendor discount deadline.

### Connecting Discover and Design choices to measurable operational outcomes

Before passing the gate into Acquire and Build, the municipal portal team translates design choices into concrete baseline metrics so downstream build and transition teams know what success looks like:
- **Statutory deadline compliance**: Zero missed legal approval clocks across building, event, and parking permit categories during post-election demand spikes.
- **First-time application completeness**: Reduction in incomplete resident submissions (currently driving clerk rework) through plain-language validation prompts tested in prototypes.
- **Assistive access verification**: Confirmed screen-reader and keyboard-only task completion across the two trickiest permit flows before writing production procurement specifications.

### Differentiating similar exam options on itil-3.2

Questions on Discover and Design test sequence discipline and scope clarity. Use three filters when comparing choices:
- Place **Discover** (demand evidence, workarounds, legal constraints, evidence grading) strictly ahead of fixed vendor quoting or solution commitment.
- Reject answers treating **Design** as user-interface screens alone; look for operating roles, legal/accessibility rules, measures, and **explicit scope exclusions**.
- Prefer answers that involve affected residents, frontline staff, and specialists **before** contract commitment and keep discovery feedback open into live operations.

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
