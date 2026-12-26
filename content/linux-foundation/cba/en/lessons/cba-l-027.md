---
id: cba-l-027
exam: cba
exam_version: Current public CBA curriculum, unversioned
objective_ids:
- cba-4.3
lang: en
title: Make a focused React change in a Backstage app
summary: Trace a UI request to its owning React extension, make a small change, and verify it through the app entry
  point and review workflow.
origin: ai-draft
sources:
- url: https://backstage.io/docs/frontend-system/building-apps/index/
  title: Building Frontend Apps (Backstage)
  checked: '2026-12-13'
  expect:
  - The starting point of a frontend app is the createApp function
  - Previously you would customize the application routes, components, apis, sidebar, etc. through the code in App.tsx
- url: https://backstage.io/docs/conf/user-interface/
  title: Customizing Your App's UI (Backstage)
  checked: '2026-12-13'
  expect:
  - define your own theme by extending the built-in light or dark themes
  - You can also create a theme from scratch
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A platform team receives a request to add a concise ownership note to its internal service page. The current page is assembled from Backstage plugins, and the engineer must find the right React extension without changing catalog ingestion or backend behavior. The change needs to remain small enough for code review and must work with the app's existing routing and theme.
:::

## What you need to know

### Find the React layer responsible for the visible result

Backstage is a React application, but a visible page can be supplied by a plugin, an app level component, or an extension that composes several components. Before editing JSX, trace the route and component that render the screen. A request to change a service detail panel usually belongs near the frontend plugin or extension that owns that panel. A request to change a shared header or navigation may belong at app composition level. The distinction matters because a local change should not accidentally affect unrelated pages.

The current frontend documentation describes `createApp` as the starting point for a frontend app. In the newer frontend system, app configuration and extension customization are increasingly handled through feature and extension configuration. Older apps commonly compose routes, APIs, components, and sidebar elements in `App.tsx`. Read the repository's existing structure before applying an example from a different Backstage generation. A path shown in documentation may illustrate a concept, not guarantee that every app has that exact file.

Treat React changes as ordinary software changes. Keep rendering deterministic from props and APIs, use stable keys for mapped elements, and avoid moving data fetching into a component that is rendered many times. A short ownership label can be a presentational component. A new catalog query or authorization rule is a separate concern that should use the existing Backstage APIs and plugin boundary.

### Work with composition instead of replacing a whole page

A Backstage page is often assembled from reusable pieces. A small component can accept a title and owner, render them in the existing layout, and let a route or extension supply the values. This makes the component easier to reuse and test. It also narrows the review question: reviewers can inspect the new output and the data passed into it without re-evaluating the whole application shell.

Prefer an existing Backstage component or the design system already used by the app. A new raw HTML structure may bypass established spacing, typography, accessibility, and theme behavior. If the component system already supplies a heading or card, use that abstraction. Keep a custom React component for the behavior or composition that the existing components do not express.

### Props, state, and data boundaries

Props represent values supplied by the parent. Use them for stable ownership information that the page already knows. State represents local interaction that changes over time, such as whether a details panel is open. Do not copy props into state without a clear reason. Duplicated values can drift when the parent updates.

Use a loading, success, and error state when a component owns asynchronous work. If an existing plugin API provides the catalog entity or permission decision, use that API rather than embedding a second HTTP call in a display component. Keep secrets and privileged operations out of browser code. React code runs in the user's browser, so anything bundled into the frontend must be treated as visible to that user.

For a purely descriptive addition, the component should not invent data. Render a fallback such as “Ownership not recorded” when the owner is absent, rather than displaying `undefined` or an empty heading. If the information is required, handle the missing case at the route or data boundary and make the failure visible to the operator.

### Change scope and verification

A JSX edit can compile while still breaking navigation, accessibility, responsive layout, or the dark theme. Check the narrowest relevant unit or package command, then run the repository's expected frontend build or test command. Preview the page with both a representative entity that has an owner and one without it. Check keyboard navigation and a narrow viewport when the component changes layout. Record what you verified in the pull request.

The CBA objective asks you to modify React code in a Backstage app. The important decision is locating the right layer and making a controlled change that fits the app's architecture. It does not imply that every customization belongs in `App.tsx`, especially as extension based customization develops.

| Change location | Use it when | Review concern |
|---|---|---|
| Plugin component | The behavior belongs to one plugin page or feature | Does it preserve plugin data and API boundaries? |
| App composition or extension | The change connects or configures app level features | Does it affect other routes or extensions? |
| Shared design component | The same visual pattern is reused | Does it remain accessible and theme aware? |
| Backend plugin | The change changes server side behavior or data access | Is the API and permission boundary correct? |

## How it works in practice

The team finds that the service detail extension already receives a catalog entity. The requested note is derived from the entity's `spec.owner` field. The team adds a small component near the existing service page code and lets the parent supply the value. The sketch below shows the React boundary; the exact file and imports depend on the app's installed component library.

```tsx
import React from 'react';

type OwnershipNoteProps = {
  owner?: string;
};

export function OwnershipNote({ owner }: OwnershipNoteProps) {
  const label = owner ?? 'Ownership not recorded';

  return (
    <section aria-labelledby="ownership-heading">
      <h2 id="ownership-heading">Service ownership</h2>
      <p>{label}</p>
    </section>
  );
}
```

This component does not query the catalog. Its parent already has the entity and passes `entity.spec.owner` after checking the value's type and presence. That keeps the display responsibility separate from catalog loading. The parent might render the component beside the existing service summary, rather than replacing the page or changing route registration.

Before merging, the author checks that the current app actually uses this legacy route composition. If it uses the newer frontend system, the author follows the extension customization points available to that app. The code review includes the exact user request, the component location, and a screenshot or concise description of the result. The reviewer checks that the label is not rendered twice and that no API or catalog processing behavior changed.

The team then runs its package's type check and tests. In a browser preview, it opens a service with an owner and another without one. It verifies the page title hierarchy, tab order, contrast in the supported themes, and behavior at a narrow window width. If the component uses an established Backstage heading and typography component, the author confirms that package is already available instead of adding a second UI dependency casually.

A useful local workflow is to make the smallest edit, start the app with the repository's documented development command, and inspect the actual route. Avoid assuming that a green TypeScript check proves the route loaded or the browser rendered correctly. If a custom component is reused, a focused component test can assert both the owner and fallback cases. Integration checks remain necessary when the change affects app composition.

:::predict The owner label is missing for one service, but other services render correctly. The route already receives the catalog entity and its owner field is absent. Should the display component add a new catalog request?
No. The evidence says the existing entity has no owner value, so a second request in a display component would duplicate data access without fixing the source. Keep a clear fallback and raise the missing metadata with the owning catalog source.
:::


```oca-lab
{
  "id": "cba-027-owner-note-review",
  "type": "branch",
  "title": "Trace and review the owner note",
  "start": "route",
  "nodes": {
    "route": {
      "prompt": "Evidence: the route renders the service page, the parent already has the catalog entity, and the request is a text note. Where should the change begin?",
      "choices": [
        {
          "label": "Replace app routing and add a second catalog fetch",
          "next": "route-rewrite",
          "outcome": "The change expands scope and duplicates data access.",
          "verdict": "avoid",
          "explain": "A local display request does not justify replacing the app shell."
        },
        {
          "label": "Trace the owning page extension and pass the existing owner value to a focused component",
          "next": "missing",
          "outcome": "The change stays near the UI that owns the visible result.",
          "verdict": "best",
          "explain": "Use existing data flow and confirm the app's frontend generation before editing."
        }
      ]
    },
    "missing": {
      "prompt": "Evidence: one test entity has no spec.owner, while another has group:default/payments. How should the component handle both?",
      "choices": [
        {
          "label": "Render the owner when present and a clear fallback when absent",
          "outcome": "Both real data conditions remain understandable without fabricating ownership.",
          "verdict": "best",
          "explain": "Keep the display component deterministic and test present and missing values."
        },
        {
          "label": "Show an empty heading or invent a default team",
          "outcome": "The interface hides missing data or asserts an unverified owner.",
          "verdict": "avoid",
          "explain": "A fallback should disclose absence, not manufacture catalog facts."
        }
      ]
    },
    "route-rewrite": {
      "prompt": "Review finds the existing route already supplies the entity. What correction narrows the change?",
      "choices": [
        {
          "label": "Keep both route changes and requests",
          "outcome": "Duplicate behavior makes the result harder to review and maintain.",
          "verdict": "avoid",
          "explain": "Remove changes unsupported by the original requirement."
        },
        {
          "label": "Return to the owning extension and use its supplied entity",
          "outcome": "The change avoids unrelated routing and network behavior.",
          "verdict": "best",
          "explain": "Follow current app composition and reuse the established boundary."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Editing the first component named in a search result.** Trace the route and determine which extension owns the visible area before changing code.
- **Assuming every app uses the same generation.** Inspect the current app structure and follow its extension or route composition model.
- **Fetching catalog data inside a display-only component.** Pass data from the existing owning layer unless the component truly owns that query.
- **Replacing a page for a small request.** Compose one focused component so unrelated routes and plugin behavior remain stable.
- **Treating a successful compile as browser verification.** Open the affected route and check real data, missing data, keyboard use, and theme behavior.
:::

:::exam-lens Exam focus
- Identify the React layer responsible for a requested app UI change.
- Explain why a local component can be safer than replacing shared app composition.
- Distinguish parent supplied props from local interactive state.
- Recognize that current Backstage apps may use extension based customization.
:::

## Summary

- Trace the route and extension before changing React code.
- Keep a presentational component focused and pass it data from the owning layer.
- Use the customization model already present in the app.
- Verify rendering, missing data, accessibility, and theme behavior in the browser.
