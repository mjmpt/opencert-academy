---
id: cba-l-028
exam: cba
exam_version: Current public CBA curriculum, unversioned
objective_ids:
- cba-4.4
lang: en
title: Use Material UI components within Backstage
summary: Choose Material UI layout and typography components that preserve Backstage theme behavior, while checking
  which UI system a component uses.
origin: ai-draft
sources:
- url: https://backstage.io/docs/dls/component-design-guidelines/
  title: Component Design Guidelines (Backstage)
  checked: '2026-12-13'
  expect:
  - Whenever possible, we want to use Backstage's components
  - it's better to use Material UI layout components to make your layout theme aware
- url: https://backstage.io/docs/conf/user-interface/
  title: Customizing Your App's UI (Backstage)
  checked: '2026-12-13'
  expect:
  - Backstage currently supports two parallel UI systems
  - define your own theme by extending the built-in light or dark themes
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
A developer portal team is adding a compact “recent deployments” panel to a service page. The first prototype uses fixed pixel margins, hard-coded colors, and plain text elements. It looks acceptable in one theme but clashes with the portal's dark palette and leaves the content cramped on smaller screens. The engineer needs to use the Material UI components already present in the Backstage app and preserve theme behavior.
:::

## What you need to know

### Material UI in the Backstage UI landscape

Backstage documentation describes two UI systems that currently coexist: the original Material UI based components and the newer Backstage UI system. Existing plugins still use Material UI in many places, while newer work may use Backstage UI. A project can contain both. Before choosing an import or writing a style override, inspect the component being edited and the libraries already installed by that app. Do not infer the right styling system only from the product name “Backstage.”

Material UI components are React components with established layout, color, and typography behavior. Backstage design guidance recommends using Backstage components where they fit, then Material UI components when needed. This keeps spacing and color responsive to the application's theme. For layout, `Container`, `Box`, `Grid`, `Paper`, and `Card` are common building blocks. Use a page level container to constrain content, a grid to arrange related items, and a card or paper surface when content needs grouping.

A theme provides shared values such as palette colors, typography, and spacing. Components that consume those theme values adapt when the application changes theme. Hard-coded colors and arbitrary spacing bypass that shared contract. A local override is appropriate when a component needs an explicit style, but start by checking whether the theme already provides the required token or component variant.

### Build readable and accessible component structure

Material UI `Typography` applies typography settings from the theme, including font family, size, weight, and color. Choose the semantic element that matches the information hierarchy. A page's primary title should be the main heading; a card title should not be promoted to a page heading just because it looks larger. Semantic structure helps assistive technology and gives the interface consistent visual rhythm.

Color must retain adequate contrast in both light and dark themes. Prefer palette roles such as primary, text, background, and status values over copied hex values. Use color with text or another clear indicator when communicating deployment status. A green dot alone is not sufficient for a user who cannot distinguish that color or cannot see it.

Layout components help keep content responsive. A grid or flex layout should allow labels and values to wrap without overlap. Test realistic long service names, long environment labels, and missing values. Fixed widths may appear correct with short sample content and fail with production data. Spacing values should follow the theme scale when the component API exposes it.

### Decide whether to use a component, theme, or direct style

Use an existing Backstage component when it provides the expected interaction and appearance. Use Material UI when an appropriate Backstage component is unavailable and the app already supports that MUI version. Use a theme override when a shared component needs a consistent application wide change. Use a local style for a one-off layout detail that the theme does not express, and keep it limited to that component.

The current Backstage UI guide distinguishes its newer CSS-first system from the legacy JavaScript based MUI theming system. A theme written for one system does not automatically control components from the other. When a component belongs to Backstage UI, follow its CSS variable and class guidance. When it belongs to MUI, use the Backstage theme integration and the MUI APIs installed by the project. Avoid introducing a version migration as an incidental part of a small visual task.

| Need | Preferred approach | Reason |
|---|---|---|
| Standard portal page layout | Backstage layout component, then MUI layout component | Keeps spacing and composition consistent |
| Shared color or typography change | Theme configuration or component override | Applies predictably across affected components |
| One local alignment adjustment | Component scoped style using theme values | Limits side effects while respecting theme |
| Component from Backstage UI | Backstage UI styles and CSS variables | Uses the system that owns the component |
| New behavior or data access | React component plus existing Backstage API | Separates display from service logic |

## How it works in practice

The engineer confirms that the deployment panel is built with Material UI components in this app. They use a card surface, a grid for the rows, and typography components for labels. This example shows the component composition only; imports and styling APIs should match the MUI version configured in the Backstage app.

```tsx
import React from 'react';
import { Card, CardContent, Grid, Typography } from '@material-ui/core';

type Deployment = {
  environment: string;
  revision: string;
};

export function RecentDeployment({ deployment }: { deployment: Deployment }) {
  return (
    <Card>
      <CardContent>
        <Typography variant="h6" component="h2">
          Recent deployment
        </Typography>
        <Grid container spacing={2}>
          <Grid item xs={12} sm={6}>
            <Typography variant="body2" color="textSecondary">
              Environment
            </Typography>
            <Typography component="p">{deployment.environment}</Typography>
          </Grid>
          <Grid item xs={12} sm={6}>
            <Typography variant="body2" color="textSecondary">
              Revision
            </Typography>
            <Typography component="p">{deployment.revision}</Typography>
          </Grid>
        </Grid>
      </CardContent>
    </Card>
  );
}
```

The content is grouped on a card surface. The grid can place fields side by side where space permits and stack them at a narrow width. Typography variants use the app's typographic scale rather than individually assigned font sizes. The component uses theme-aware defaults for the card and text. If the local codebase is on a different MUI version or uses Backstage UI for this page, the author adapts the imports and styling rather than mixing incompatible APIs.

The engineer runs the app and checks the panel with both light and dark themes. They inspect a long revision identifier and a long environment name, since those reveal overflow that short sample values hide. They use the browser accessibility tree or keyboard navigation to ensure the heading is in the expected hierarchy and the content can be read in sequence. They compare colors against existing cards rather than choosing a bright status color that is unreadable in one palette.

If the team later decides all cards should have a different border, it should evaluate a shared theme or component override. A one-off CSS selector on this panel would not be a reliable way to establish global behavior. Conversely, changing the global theme to fix one panel could affect many routes. The scope of the design decision should determine the layer that owns it.

:::predict A deployment card is readable in light mode but its hard-coded gray labels disappear in dark mode. The panel uses Material UI components. What should be checked before adding a global color override?
Check the active theme palette roles and the component APIs already used by the panel. A theme-aware text color may solve the local contrast issue. A global override has wider scope and should be considered only if the same design defect is shared across components.
:::

:::warning Common pitfalls
- **Hard-coding color and spacing values.** Use palette and spacing values where possible so the component follows the active theme.
- **Assuming all Backstage components use MUI.** Check whether the specific component belongs to Material UI or Backstage UI before styling it.
- **Using plain text for every visual role.** Use theme aware typography and semantic heading levels for titles and labels.
- **Adding global overrides for one panel.** Keep a local requirement local unless the design decision is intentionally application wide.
- **Testing only short data in one theme.** Check long values, narrow layouts, light and dark themes, and the reading order.
:::

:::exam-lens Exam focus
- Select Material UI layout components for page structure and grouping.
- Explain how theme values affect spacing, palette, and typography.
- Distinguish a local component style from a shared theme override.
- Recognize that Backstage UI and Material UI can coexist and require their own styling approaches.
:::

## Summary

- Use Backstage components first where they fit, then Material UI components supported by the app.
- Theme aware layout and typography respond to the application's shared design settings.
- Check the owning UI system before styling a Backstage component.
- Verify semantic structure, long content, responsive layout, and both themes.
