---
id: cba-l-012
exam: cba
exam_version: Current public CBA curriculum, unversioned
objective_ids:
- cba-2.1
lang: en
title: Plugin composition and extension boundaries
summary: Use the framework model to reason about how features enter a Backstage app and cooperate.
origin: ai-draft
sources:
- url: https://backstage.io/docs/overview/architecture-overview/
  title: Architecture overview (Backstage)
  checked: '2026-12-13'
  expect:
  - extensions provided by plugins
  - app extension tree
  - communicate with each other by composing their extensions
- url: https://backstage.io/docs/frontend-system/architecture/plugins/
  title: Frontend Plugins (Backstage)
  checked: '2026-12-13'
  expect:
  - createFrontendPlugin
  - pluginId
  - extensions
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
A software company’s engineering portal has separate teams for the catalog, search, and release tooling. The search team wants its results to link to catalog entities, while the release team wants a card on each component page. A rushed proposal has both teams importing private implementation files from another plugin. The platform owner needs a safer way to explain composition, extension, and plugin boundaries before accepting the change.
:::

## What you need to know

### A plugin is a feature boundary

A Backstage plugin packages functionality that an app can use. Frontend plugins can provide pages, navigation, APIs, and extensions that other plugins may use. A plugin is commonly distributed as an NPM package, though an organization can also keep it in its local workspace. The package boundary gives teams an explicit artifact to install, upgrade, test, and own.

The plugin identifier distinguishes one plugin instance within an app. In the current frontend system, a plugin is created with `createFrontendPlugin` and describes its identity and the extensions it contributes. The app installs plugins and composes their extensions into a tree that can be instantiated and rendered. This composition model allows the app to decide which features appear and how they fit together without copying a plugin’s internal implementation.

An extension is a building block of the frontend structure. It can contribute visible UI, such as a page or card, or non-visual behavior. Extensions attach to parents and can have children. The app assembles them into the app extension tree. Plugins can also provide extension overrides that replace or customize selected extension behavior. These mechanisms support customization while keeping a recognizable boundary between the app integrator and plugin implementation.

### Routes and shared APIs

Plugins can declare routes they provide and routes they expect other plugins to bind. The routing system allows one feature to link to another without hard-coding every destination path. The app resolves the route references into concrete URLs and can define bindings. This matters when an app changes a page path or removes an optional feature: a consumer should not silently assume that a particular URL always exists.

Plugins can also share functionality through utility APIs and libraries. A library is an intentional public interface. It gives another plugin a supported way to use types or behavior without importing private source files. A direct import from a private implementation couples the consumer to details that may change without notice. A future upgrade can then break the consumer even when the public plugin interface remains compatible.

For backend plugins, the separation is stronger. Backend plugins operate independently and communicate over the wire rather than by directly sharing code. A backend extension point can allow an app to add behavior to a plugin, such as a catalog entity provider or scaffolder action. The module that uses an extension point must be deployed with the plugin that owns that point. This is a deployment constraint as well as a code-organization rule.

### Composition and customization choices

When a team requests a new page or card, first determine the intended owner. If it is a new feature, a plugin may provide it. If it adapts an existing feature, an extension or override may be appropriate. If it links to another plugin, use a declared route or supported library. If it needs server-side behavior, identify the backend plugin, service, or extension point. This sequence keeps each change at the right level.

The frontend app is responsible for wiring extensions into a tree. Installing a package alone does not ensure every contribution is visible. The app may need to include the plugin, satisfy dependencies, and configure route bindings or feature conditions. Conversely, an extension can be installed but gated behind a feature flag or condition. When a page is absent, inspect plugin registration and app composition before rewriting the component.

| Need | Framework mechanism | Boundary to preserve |
|---|---|---|
| Add a complete UI feature | Frontend plugin | Plugin identity and package interface |
| Add a card or extension to a page | Extension contribution | Parent and extension contract |
| Change an existing extension | Extension override | Override only intended behavior |
| Link to another plugin | Declared route binding | Avoid fixed assumptions about target paths |
| Share reusable code | Public library or utility API | Do not depend on private implementation files |
| Add backend plugin behavior | Extension point or supported service | Keep module with the owning backend plugin |

### Versioning and operational ownership

A plugin package is independently developed, but it still participates in an app’s dependency graph. A release may change its extension identifiers, routes, API contracts, or dependencies. The app team should review release notes and test the composed application, not only the isolated plugin. A healthy ownership model names a maintainer for the plugin, an app integrator who controls installation, and an operational team responsible for runtime configuration.

Plugin composition also affects troubleshooting. A visible page can be supplied by one plugin while its data originates in another plugin or external API. A card can render correctly but receive no entity context because it was attached to the wrong extension point. Track the feature from the app’s extension tree to route, API, backend behavior, and data source. That model separates composition errors from runtime failures.

## How it works in practice

The company wants a release status card attached to a component entity page. The release team first confirms that the catalog plugin exposes the supported extension point for the desired card. It then builds a frontend plugin contribution that consumes the component context and requests release status through the approved API. The team avoids importing the catalog page’s private source component.

A simplified plugin declaration shows the identity and contribution shape described by the frontend plugin system:

```ts
export default createFrontendPlugin({
  pluginId: 'release-status',
  title: 'Release Status',
  extensions: [releaseStatusCard],
});
```

The exact extension factory and catalog integration depend on the Backstage version and the target extension blueprint. The code above illustrates the boundary, not a complete implementation. The app integrator adds the plugin package to the application, wires the contribution at the supported location, and binds any external route the plugin needs. The release team owns card behavior; the app team owns composition and rollout.

Before merging, reviewers verify that the plugin identifier is unique in the app, the package exports the expected plugin instance, and the extension is installed in the correct parent. They check that route references use declared route contracts. They inspect the dependency list to ensure the plugin uses published APIs or libraries rather than another package’s private files. For the data request, they confirm whether the browser calls an internal backend endpoint or a configured proxy, then test the request with a non-production entity.

A staged rollout uses a feature flag to expose the card to a pilot group. The team validates navigation, empty-state behavior, an API failure, and a record with no release data. They monitor backend errors and browser request failures separately. If the card is missing entirely, they check app composition and its condition. If the card appears but stays empty, they trace the data path. If navigation points to a wrong destination, they check route binding.

The search team applies the same public-interface rule. It declares an outgoing route and lets the app bind that route to the catalog feature. If the catalog is not installed, the app can omit the binding or provide a deliberate alternative. This is safer than making search construct a catalog URL from an assumed path. The result is a portal whose plugins can evolve independently while the app remains responsible for bringing them together.

### Worked case: a plugin route collision after an upgrade

A team adds a plugin page to an app that already has a route at the same path. After the change, users reach the older page and cannot find the new feature. The initial report says the plugin is broken. Evidence shows the plugin package is installed, its extension appears in the app composition, and its route component loads when opened through a temporary unique path. That makes a missing package or backend outage less likely. The competing explanation is that the app’s route composition points the public path at the other extension.

The team reviews the route definitions and the extension composition rather than editing plugin internals. It confirms that two app-level route choices claim the same user-facing path. The app owner selects a distinct route, updates navigation references, and tests both destinations. The plugin remains responsible for its feature, while the app remains responsible for composing the user experience. This avoids forking a plugin to solve an app composition problem. If the route had rendered but its data call failed, the investigation would move to the plugin API and backend dependency. If the extension were absent from the composition, the team would inspect the app’s registration and package version. The diagnosis follows the observed boundary and keeps customization in the layer that owns the decision.

:::predict A plugin works at a temporary path but not at the expected path. What should the app owner inspect?
Inspect app route and extension composition for a collision. The plugin loading at another path is evidence against a missing package.
:::

:::warning Common pitfalls
- **Importing another plugin’s private files.** Use its documented library, utility API, route, or extension point.
- **Assuming installation guarantees visibility.** Check that the app composes the plugin’s extensions and meets their conditions.
- **Hard-coding another plugin’s URL.** Declare a route relationship and let the app bind it.
- **Using a frontend feature flag as access control.** Protect sensitive backend actions with appropriate authorization.
- **Treating a blank card as a composition defect.** Follow the route and API request before changing the extension tree.
:::

:::exam-lens Exam focus
- Explain how plugins contribute extensions to an app.
- Distinguish a plugin from an extension and an override.
- Recognize route bindings and public APIs as collaboration boundaries.
- Explain why backend modules use the owning plugin’s extension points.
- Diagnose whether a missing feature is a composition or runtime problem.
:::

## Summary

- Plugins package features; extensions are the building blocks composed into the frontend app.
- The app wires plugin contributions into an extension tree and resolves route relationships.
- Public APIs, libraries, and extension points preserve boundaries between teams.
- Backend plugins communicate through supported interfaces rather than private code imports.
- Review composition, conditions, routes, and runtime requests when a feature fails.
