---
id: psmi-l-003
exam: psm-i
exam_version: Current PSM I assessment, based on the most recent English Scrum Guide
objective_ids:
- psmi-framework-2
lang: en
title: Use Scrum values when pressure rises
summary: Apply commitment, focus, openness, respect, and courage to difficult team choices.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The 2020 Scrum Guide
  checked: '2026-12-13'
  expect:
  - Commitment, Focus, Openness, Respect, and Courage
  - decisions that are made, the steps taken, and the way Scrum is used
- url: https://www.scrum.org/professional-scrum-competencies
  title: The Professional Scrum Competencies (Scrum.org)
  checked: '2026-12-13'
  expect:
  - Scrum is based on empiricism, self-management, and continual improvement
  - apply to the Scrum Team
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Release pressure tests commitment, courage, and openness
A municipal records team is preparing a new permit workflow for a public demonstration. A senior manager asks the Developers to hide an unresolved data-retention defect from the Sprint Review because the launch date has already been announced. The team is concerned that escalation will damage relationships, but releasing without clarity could expose residents' records. The Scrum Master helps the team discuss the issue openly and decide how to protect the Sprint Goal and product users.
:::

## Apply the five Scrum values to real trade-offs

### Values guide behavior, not slogans

The five Scrum values are Commitment, Focus, Openness, Respect, and Courage. Successful use of Scrum depends on people becoming more proficient in living them. They give direction to work, actions, and behavior. They do not operate as a checklist where one value excuses ignoring another. A team can show courage by raising an uncomfortable risk, and respect by discussing it without attacking the person who discovered it.

Commitment is a commitment to achieving goals and supporting one another. It is not a promise that every selected Product Backlog item will be completed regardless of what is learned. The Sprint Goal provides a coherent objective, while the exact work can be negotiated with the Product Owner when circumstances change. Commitment therefore means taking the goal seriously and being candid about what is possible, not concealing evidence to protect a forecast.

Focus means keeping attention on the work of the Sprint to make progress toward its goals. A team under pressure can lose focus by accepting every urgent request, splitting attention among unrelated initiatives, or turning the Daily Scrum into a report for outsiders. Focus is supported by a clear Sprint Goal and by Developers managing their plan. It does not mean ignoring defects or refusing to discuss a legitimate risk. A quality problem that threatens the goal is relevant work.

### Openness and respect make disagreement workable

Openness means the Scrum Team and stakeholders are open about work and challenges. In practice, that includes sharing uncertainty, surfacing dependencies, and correcting an earlier assumption. It does not require unrestricted disclosure of personal data or confidential records. The team can make risk transparent while protecting sensitive information through appropriate controls.

Respect recognizes team members as capable, independent people. Developers bring different skills and must be able to challenge a technical assumption without being treated as disloyal. Respect also applies to stakeholders who raise concerns or constraints. A Scrum Master can help improve the conversation, but should not declare a preferred technical answer and impose it. The team should explore the evidence and decide how to proceed within its accountabilities.

Courage includes doing the right thing and working on tough problems. It can mean surfacing a serious defect, asking for a decision, or admitting that a release assumption is unsupported. Courage is not recklessness. A courageous team makes risk visible and considers safe options. It does not expose customer information to prove a point or ship a known unsafe change to meet a date.

The values reinforce empiricism. Openness helps create transparency. Focus helps people inspect progress against a meaningful goal. Commitment and courage support adaptation when reality differs from expectation. Respect helps the team learn from each other rather than hide mistakes. If organizational behavior punishes honest reporting, the team may technically hold events while undermining the conditions that make inspection useful.

### Choose actions that preserve value and trust

Scrum values do not assign every decision to the Scrum Master. The Product Owner is accountable for maximizing product value and Product Backlog management. Developers create the Sprint plan, adhere to the Definition of Done, adapt their plan, and hold each other accountable. The Scrum Master is accountable for establishing Scrum and the team's effectiveness. A values-based response respects these accountabilities and helps people collaborate rather than route every disagreement through a manager.

When a stakeholder asks for concealment, the team can explain the observed defect and its consequence, then make the product state visible at the appropriate forum. The team should avoid blame and avoid disclosing sensitive data. It can offer choices: investigate further, change scope while protecting the Sprint Goal, or revise a forecast. If the Sprint Goal is no longer valuable, the Product Owner alone can cancel the Sprint. The announced date does not change this authority or make unfinished work Done.

| Value | Practical signal | Counterproductive behavior |
|---|---|---|
| Commitment | Team supports the Sprint Goal and each other | Promising every item despite new evidence |
| Focus | Work and discussion relate to the goal | Splitting effort across unrelated urgent requests |
| Openness | Risks and uncertainty are discussed accurately | Hiding defects or overstating confidence |
| Respect | People can challenge ideas without personal attack | Silencing a role because of seniority |
| Courage | The team raises a difficult risk and works on it | Taking unsafe action to appear decisive |

```oca-lab
{
  "id": "psmi-l-003-values-pressure",
  "type": "branch",
  "title": "Coach the team through deadline pressure",
  "prompt": "A senior manager asks the team to mark an untested payment fix as Done before a Friday review. Choose how the Scrum Master responds.",
  "trademark": "Browser simulation based on The 2020 Scrum Guide (CC BY-SA 4.0). Scrum.org and Professional Scrum Master are trademarks of Scrum.org. OpenCert Academy is not affiliated with Scrum.org.",
  "start": "pressure",
  "nodes": {
    "pressure": {
      "prompt": "The manager says the team is not showing commitment if it refuses to mark the fix Done. What should the Scrum Master facilitate first?",
      "choices": [
        {
          "label": "Make the Definition of Done and defect risk transparent to everyone",
          "next": "followup",
          "verdict": "best",
          "outcome": "The manager and team inspect the real release risk together",
          "explain": "Openness and courage protect trust and ensure decisions rest on real quality evidence."
        },
        {
          "label": "Agree to mark it Done privately and fix tests next Sprint",
          "verdict": "avoid",
          "outcome": "Hidden risk enters the Increment and damages stakeholder trust",
          "explain": "Undone work is not part of the Increment and breaks empirical transparency."
        }
      ]
    },
    "followup": {
      "prompt": "Now everyone sees the untested risk. How should the team move forward respectfully?",
      "choices": [
        {
          "label": "Discuss options with the Product Owner while keeping the Sprint Goal in focus",
          "verdict": "best",
          "outcome": "The team commits to honest progress and a safe adaptation plan",
          "explain": "Respect, focus, and commitment guide realistic trade-offs without concealing quality gaps."
        },
        {
          "label": "Escalate the manager directly without involving the Scrum Team",
          "verdict": "avoid",
          "outcome": "Conflict deepens and team self-management weakens",
          "explain": "Facilitating a transparent conversation supports mutual respect and shared learning."
        }
      ]
    }
  }
}
```

## Model openness and respect under deadline pressure

The records team reproduces the retention defect in a non-production environment. It documents the affected workflow, the conditions, and the missing deletion behavior without including resident identifiers. Developers assess whether the defect prevents the workflow from meeting the Definition of Done. They explain to the Product Owner that the feature is not a usable Increment until the quality issue is resolved or the relevant scope is changed safely.

In a conversation with the manager, a Developer states: “We found a repeatable case where a test record remains after the retention step. We have not verified the required deletion behavior. We can demonstrate the issue without exposing resident data, and we need to agree on the next safe action.” This statement is open about the evidence, respectful toward the requester, and courageous about the risk. It does not accuse anyone of bad intent or claim more than the test established.

The Scrum Team reviews options. If resolving the defect still supports the Sprint Goal, the Developers may adapt their Sprint Backlog plan and collaborate with the Product Owner on scope. If it cannot be resolved within the Sprint, the item is not presented as Done. Stakeholders inspect the actual state at the Sprint Review and help determine useful next adaptations. If the goal itself has become obsolete, the Product Owner decides whether to cancel the Sprint. The team does not conceal the defect to preserve a public date.

The Scrum Master can coach the organization on why transparent information matters and help remove barriers to a safe test environment. The Scrum Master should not act as the team's spokesperson for every difficult conversation, because that can prevent Developers and stakeholders from building direct collaboration. The Scrum Master may facilitate if requested or needed, while leaving decisions with the accountabilities defined by Scrum.

:::predict A stakeholder asks Developers to hide a known defect until after an executive demo. Which Scrum values are directly challenged?
Openness and courage are challenged because hiding defects erodes transparency and undermines trust with stakeholders.
:::

:::warning Avoid turning values into compliance slogans
- **Calling a deadline promise commitment.** Commitment is to goals and mutual support, with honest adaptation as conditions change.
- **Treating openness as permission to expose sensitive records.** Share the risk and evidence while protecting personal data.
- **Using respect to avoid disagreement.** Respectful challenge improves decisions; silence can hide important information.
- **Equating courage with unilateral action.** Raise the issue, inspect evidence, and collaborate on a safe response.
- **Assigning all conflict to the Scrum Master.** The Scrum Master supports effectiveness, while the team and Product Owner retain their accountabilities.
:::

:::exam-lens Recognize value-driven behavior in team conflicts
- Identify the Scrum value reflected in an honest response to an uncomfortable problem.
- Distinguish commitment to a goal from a guarantee of fixed scope.
- Select behavior that makes disagreement safe and useful.
- Apply values without changing Scrum accountabilities.

Key takeaways:

- Scrum values guide decisions, actions, and behavior.
- Commitment supports goals and one another, not concealment of uncertainty.
- Focus keeps effort oriented toward meaningful Sprint progress.
- Openness and respect allow people to surface risks and challenge ideas.
- Courage means addressing difficult problems responsibly and transparently.
:::
