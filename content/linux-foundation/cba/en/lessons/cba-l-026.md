---
id: cba-l-026
exam: cba
objective_ids:
- cba-4.2
lang: en
title: Customize plugins through supported extension points
summary: Choose between frontend extensions, overrides, backend modules, services, and configuration for maintainable
  Backstage changes.
origin: ai-draft
sources:
- url: https://backstage.io/docs/overview/architecture-overview/
  title: Architecture overview (Backstage)
  checked: '2026-12-13'
  expect:
  - The frontend includes the core Backstage UI
  - The backend includes the backend plugins
- url: https://backstage.io/docs/frontend-system/architecture/plugins/
  title: Frontend Plugins (Backstage)
  checked: '2026-12-13'
  expect:
  - Frontend plugins are a foundational building block
  - Each plugin is typically shipped in a separate NPM package
- url: https://backstage.io/docs/backend-system/architecture/index/
  title: Backend System Architecture (Backstage)
  checked: '2026-12-13'
  expect:
  - Plugins provide the actual features
  - There can be no direct communication between plugins through code
- url: https://backstage.io/docs/plugins/
  title: Introduction to Plugins, legacy (Backstage)
  checked: '2026-12-13'
  expect:
  - This section covers plugin development using the old frontend system
  - For new development, please refer to the new frontend system
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current public CBA curriculum, unversioned
---

:::brief Scenario
A public-sector platform team has a catalog plugin that shows service metadata, but its entity pages lack deployment ownership and a support action. The team wants a reusable card for all services, a configurable route to the support system, and a backend enrichment that adds an operational field. The changes must survive upgrades and avoid forking the upstream plugin.
:::

## What you need to know

### Customization choices

Backstage customization can happen at several layers. An app can install plugins and compose their contributions. A frontend plugin can provide pages and extensions. An extension override can replace an existing frontend extension with a higher-priority implementation. A backend module can extend a backend plugin through extension points that plugin deliberately exposes. A service implementation can be customized in the backend system where the service is wired. These mechanisms solve different problems; choosing the narrowest supported mechanism usually reduces upgrade effort.

First identify what is being changed. A new standalone page is a frontend contribution. A card placed in an existing entity page may be provided by a plugin extension or by an extension point exposed for that purpose. Replacing an existing frontend extension’s rendering is a candidate for an extension override. Adding a catalog entity provider or a Scaffolder action is a backend extension scenario when the relevant plugin offers the corresponding extension point. Replacing a shared backend service affects the backend installation’s wiring and can change behavior for several plugins.

An extension point is an explicit customization surface. In the backend system, plugins or modules register extension points, and other modules can use them to add features. A module extends a particular plugin through its extension points and must be deployed with that plugin in the same backend instance. This is different from editing the plugin’s implementation directly. If a desired behavior is not exposed as a supported extension point, inspect the current documentation and version before assuming a module can alter it.

### Frontend extensions and overrides

The frontend system builds an app as a tree of extensions. Plugins contribute extensions, and the app composes them into the rendered experience. Extension overrides let an app replace an existing extension or add a new one with higher priority. This can be useful when the upstream extension is mostly correct but the organization needs a different presentation or behavior. It also creates a maintenance responsibility: the override must continue to match the extension’s expected inputs and behavior after upgrades.

Prefer an additive extension when the requirement is to add information or a new action without changing existing behavior. Prefer an override only when the intended result is to replace a particular extension. Do not fork an entire plugin to change one card if the app can provide a focused extension or override. Conversely, do not force a complex replacement into a tiny configuration value when the system has no appropriate extension surface.

### Backend modules and services

A backend module adds functionality to another plugin by using that plugin’s extension points. It is installed with the plugin it extends in the same backend instance. Modules can use backend services, but they share the services of the plugin they extend. This matters when deciding whether a customization belongs in a module, a new plugin, or a service implementation.

Services provide reusable utilities, including logging, database access, and configuration. An installation can provide its own service implementation or make smaller customizations to an existing service. Because a service may be shared, changing it can affect more than one plugin. Review the consumers and compatibility expectations before changing a shared service. A module is more targeted when the behavior is specifically an addition to one plugin through a supported extension point.

| Requirement | Customization mechanism | Scope to check |
|---|---|---|
| Add a new browser page | Frontend plugin extension | App composition and route binding |
| Add a card where a plugin exposes a slot or extension | Frontend extension contribution | Supported extension inputs and placement |
| Replace one existing frontend extension | Extension override | Override priority and upgrade compatibility |
| Add an entity provider to the catalog backend | Backend module using an extension point | Same backend instance as the catalog plugin |
| Change a shared logging or database implementation | Backend service customization | All plugins that consume the service |
| Change behavior with no supported extension surface | Evaluate app-level or upstream options | Avoid relying on private implementation details |

### Configuration versus code

Use configuration for values intended to vary by installation, such as a support URL or a feature toggle, when the plugin explicitly supports those settings. Use code when the behavior itself must change. Configuration does not magically create a capability that the plugin does not expose. For example, a URL setting can redirect an existing support action, but it cannot add a new catalog card if no extension or component provides one.


## How it works in practice

The public-sector team splits the request into three changes. First, it adds an entity card through the catalog plugin’s supported frontend extension mechanism. Second, it configures the support action’s destination using the plugin’s documented configuration, if available. Third, it adds operational data through the catalog backend’s supported extension point, rather than patching the upstream plugin source.

The team inventories the existing app before editing. It records the Backstage version, the frontend system in use, the catalog plugin package, the extension point names supported by that version, and how routes are composed. It checks whether the existing entity page already accepts a card contribution. If so, an additive extension is simpler than replacing the entire entity page. If the page’s existing extension must be replaced, the team records the reason and creates a focused override.

For the support destination, the team checks the plugin’s documented configuration schema and the app’s configuration file. A representative setting might have this shape only if the installed plugin defines it:

```yaml
support:
  baseUrl: https://support.example.org/requests
```

This fragment is illustrative, not a universal Backstage key. Configuration keys are owned by plugins and must match their documentation. The team validates configuration at startup, uses an approved HTTPS destination, and avoids putting authentication secrets in a public frontend setting. If a secure authenticated handoff is needed, the backend should create or proxy the request under an explicit authorization policy.

For catalog enrichment, a backend module is appropriate only if the catalog plugin exposes the extension point needed by the design. The module must be added to the same backend instance as the plugin it extends. The team checks package names and registration patterns against the current backend system docs, then tests the result in a nonproduction app. If no extension point supports the required enrichment, the team can reconsider the data source or contribute a supported extension upstream. It should not silently patch private internals.


Before rollout, the team tests the card against entities with complete, missing, and malformed operational metadata. It tests the support action’s destination and access behavior. It verifies the module is loaded with the intended backend plugin and that the backend service connections work. The deployment plan includes a rollback to the previous app composition. A plugin customization is production code, so it needs normal review, access controls, and an owner.

:::predict A request asks for one extra field on a catalog entity and a new support URL. The plugin documents a frontend extension point but no setting for that URL. Which part can use the extension point, and what must be verified before treating the URL as configuration?
Use the documented extension point for the field presentation if its inputs fit. Treat the URL separately: inspect the installed plugin configuration schema for an actual supported key. A frontend extension does not create backend behavior or undocumented configuration.
:::


```oca-lab
{
  "id": "cba-026-extension-selection",
  "type": "branch",
  "title": "Choose a supported customization path",
  "start": "card",
  "nodes": {
    "card": {
      "prompt": "Evidence: the installed catalog page exposes a documented additive frontend extension for entity cards. The request adds an owner contact card. What is the best first decision?",
      "choices": [
        {
          "label": "Use the documented additive extension and verify its supported inputs",
          "next": "support-url",
          "outcome": "The requested UI addition fits an exposed frontend surface.",
          "verdict": "best",
          "explain": "Additive behavior should remain additive when the installed version supports it."
        },
        {
          "label": "Fork the full catalog plugin",
          "next": "fork",
          "outcome": "A broad fork creates upgrade work for a small UI addition.",
          "verdict": "avoid",
          "explain": "Check narrow documented extension surfaces before replacing plugin implementation."
        }
      ]
    },
    "support-url": {
      "prompt": "Evidence: the support plugin has no documented base URL setting in the installed schema. What should happen to the requested URL?",
      "choices": [
        {
          "label": "Add support.baseUrl and assume the plugin will read it",
          "outcome": "The value may be silently ignored and the action remains unchanged.",
          "verdict": "avoid",
          "explain": "An illustrative shape is not proof of a real configuration contract."
        },
        {
          "label": "Do not invent a key; confirm a supported extension or raise the capability gap",
          "outcome": "The team avoids shipping configuration that the plugin does not own.",
          "verdict": "best",
          "explain": "Configuration is valid only when the installed plugin defines and consumes it."
        }
      ]
    },
    "fork": {
      "prompt": "The need is one card and an undocumented URL. What evidence should guide the next step?",
      "choices": [
        {
          "label": "Check extension inputs and the installed configuration schema",
          "outcome": "The team can separate supported UI customization from a missing URL capability.",
          "verdict": "best",
          "explain": "Inspect the actual version contract before implementing either change."
        },
        {
          "label": "Patch private plugin internals immediately",
          "outcome": "The change depends on unsupported implementation details.",
          "verdict": "avoid",
          "explain": "Private patches increase compatibility risk and obscure ownership."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Forking a plugin for one small change.** Check whether an extension contribution or override provides a narrower path.
- **Using an override to add rather than replace.** Additive functionality should remain additive when the architecture supports it.
- **Assuming every backend behavior has an extension point.** Confirm the plugin exposes the required point in the installed version.
- **Deploying a module without its target plugin.** A backend module must be deployed together with the plugin it extends.
- **Inventing configuration keys.** Use only keys defined by the installed plugin’s schema and documentation.
- **Changing a shared service without tracing consumers.** Assess all plugins that use the service implementation.
:::

:::exam-lens Exam focus
- Match a customization request to a frontend extension, extension override, backend module, service, or configuration setting.
- Explain the role and deployment relationship of backend modules and extension points.
- Distinguish adding a feature from replacing an existing extension.
- Identify compatibility and ownership risks when customizing plugin behavior.
:::

## Summary

- Backstage offers distinct customization mechanisms for distinct architectural layers.
- Frontend extensions add UI features; extension overrides replace existing extensions.
- Backend modules extend a plugin through its exposed extension points.
- A backend module and the plugin it extends run in the same backend instance.
- Services are reusable and may affect multiple plugins when customized.
- Verify documented configuration and extension surfaces for the installed version.
- Keep app-specific changes owned, testable, and reversible.
