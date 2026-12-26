---
id: cba-l-011
exam: cba
exam_version: Current public CBA curriculum, unversioned
objective_ids:
- cba-2.1
lang: en
title: Framework boundaries in a regional developer portal
summary: Trace how Backstage core, an app, plugins, and data services combine to serve developers.
origin: ai-draft
sources:
- url: https://backstage.io/docs/overview/architecture-overview/
  title: Architecture overview (Backstage)
  checked: '2026-12-13'
  expect:
  - Core
  - app extension tree
  - backend plugins
- url: https://backstage.io/docs/frontend-system/architecture/plugins/
  title: Frontend Plugins (Backstage)
  checked: '2026-12-13'
  expect:
  - encapsulate and provide functionality
  - createFrontendPlugin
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
A regional health network is consolidating several internal developer tools into a Backstage portal. Its service catalog and documentation pages load, but a team assumes that installing a frontend plugin also creates its data service. During a pilot, a dashboard renders without the expected ownership information. The platform administrator needs to identify which framework component belongs to each responsibility before changing deployment topology.
:::

## What you need to know

### Core, app, and plugins

Backstage is best understood as a framework assembled into an organizational application. Core contains shared framework functionality. The app is the deployed instance that an organization maintains. Plugins provide features selected for that app, whether they are reusable community packages or organization-specific code. This distinction helps teams discuss ownership: framework maintainers evolve core capabilities, app developers decide how a portal is composed, and plugin maintainers implement a particular feature.

The app is not synonymous with the whole product. It wires capabilities together. A Backstage installation can include a frontend application, one or more backend deployments, plugins, and databases. The app may expose a familiar developer portal, while the actual work of retrieving catalog entities or communicating with an external system happens elsewhere. When a symptom appears, first locate its responsibility. A missing navigation entry may be frontend composition. A failed API call may involve a backend plugin or external service. A missing catalog record may be an ingestion or data issue.

Plugins can be small UI features or substantial integrated systems. In the frontend, a plugin can contribute pages, navigation, APIs, or extensions to another plugin’s page. In the backend, a plugin implements server-side capabilities. The word “plugin” therefore names a packaged feature boundary, not a guarantee that every piece runs in one process or on one side of the network. A feature may have frontend and backend packages that cooperate through APIs.

### Frontend and backend roles

The frontend is the user-facing interface. It presents information and interactions through the app’s extension tree. The app composes extensions supplied by core and installed plugins, then instantiates the result. A plugin page may appear at a route such as the catalog area, but the route alone does not tell you where its data comes from. The browser may call the Backstage backend, a proxy, or another service depending on the feature.

The backend is the server-side part that wires backend plugins and core services together. It is also a deployment unit. A small deployment may run several features together. Larger installations can run more than one backend or container to scale or isolate selected features. Splitting a backend is an operational choice, not a requirement that every plugin have its own host. It introduces service boundaries that require explicit network paths, authentication, deployment coordination, and observability.

Backend plugins are described as independent of each other. They do not communicate by directly importing one another’s implementation. When they need to interact, they communicate over the wire through supported interfaces. That constraint limits hidden coupling and makes separate deployment possible. It also means an administrator should not expect an in-process plugin dependency to appear merely because two plugins are installed in the same repository.

Core services provide common backend utilities such as logging, database access, and configuration. Plugins can use those services instead of implementing every shared concern independently. Services can also be customized or replaced for a backend installation. Extension points provide a different customization mechanism: a plugin or module exposes a defined place where another component can add behavior. A service is a shared utility dependency; an extension point is a plugin-owned capability for extending that plugin.

### Data and external systems

Databases hold Backstage data. The backend and its built-in plugins use logical databases per plugin, which helps plugins evolve their data schemas independently. Database choice is an operations decision and should follow current Backstage guidance for the deployment. Do not infer that a local development database is suitable for production merely because a sample app starts with it.

A plugin can also depend on a service outside the Backstage deployment. For example, a frontend feature may request information from an organizational service or an external SaaS API. Browser security rules can affect direct calls, so a backend proxy may mediate requests. In an incident, identify the actual request path before changing browser settings or exposing a service publicly. A visible widget is only the last step in a chain that can include user interface, frontend plugin, backend endpoint, credentials, external API, and stored results.

### Framework versus product configuration

Framework architecture explains the stable relationships among components. It does not dictate every deployment choice, user interface layout, or plugin selection. The app integrator chooses the composition and may customize extension behavior. A platform team decides how to package and deploy backends. Plugin authors define capabilities and interfaces. Keeping those levels distinct reduces the chance of treating an app-specific decision as a framework requirement.

| Component | Primary responsibility | Typical operational question |
|---|---|---|
| Core | Shared framework capabilities | Is this behavior provided by the framework itself? |
| App | Composition of an organization’s portal | Which extensions and plugins should users see? |
| Frontend plugin | User-facing feature and extensions | Does the page or interaction load and route correctly? |
| Backend plugin | Server-side feature and API behavior | Is the endpoint configured and reachable? |
| Core service | Reusable backend utility | Is configuration, logging, or database access available? |
| Database | Durable plugin data | Is the correct database configured and healthy? |

## How it works in practice

The health network’s portal has a catalog page, an ownership panel, and an external deployment status service. The administrator records the request path rather than assuming a single “portal server” owns everything:

```text
Browser
  -> Backstage frontend app
     -> catalog frontend plugin
        -> Backstage backend API
           -> catalog backend plugin
              -> plugin database
     -> deployment status frontend feature
        -> backend proxy
           -> organizational status API
```

This map is a diagnostic aid, not a promise that every deployment has precisely these processes. The actual configured endpoints should be confirmed from the app and backend configuration. The administrator first checks whether the ownership panel’s frontend extension is present in the app composition. If it is present, browser developer tools show whether the expected API request is sent and what response arrives. Backend logs then show whether the request reaches the relevant plugin. Database and service health checks help distinguish a missing data record from a rendering defect.

Next, the platform lead considers whether to split the backend. The status integration has a different availability profile from catalog operations, and a failure in it should not affect catalog browsing. A separate backend deployment could isolate that feature. Before doing so, the team maps plugin dependencies, core services, database configuration, authentication, network access, and release coordination. It also defines health checks and rollback steps. A split can improve isolation, but it does not automatically repair bad data or missing frontend composition.

The deployment review records three boundaries: what the app assembles, what each backend serves, and which databases or external services each feature needs. That boundary map gives on-call staff a practical starting point. When the dashboard fails, they can test the frontend route, API, backend plugin, external API, and data store independently. They can then make a narrow change rather than restarting every component in the portal.

### Worked case: locate the failing boundary in a catalog page

A developer reports that a component page loads, but its ownership panel is empty. The page itself proves that the frontend route and some app composition are working. It does not prove that the catalog entity contains an owner, that the frontend plugin can read it, or that the backend catalog has the expected entity. The team lists evidence before assigning blame. The entity detail shows a missing owner field. A catalog API response also lacks the owner relation. Other entities render ownership correctly, and the backend process is healthy.

One explanation is a frontend rendering defect. Another is that the source metadata never declared ownership. A third is that a backend plugin or integration failed to ingest the field. The first two observations weigh against a page-only rendering defect because the API response is already missing the data. The team traces the entity from its source descriptor through catalog processing and finds that the descriptor omitted the ownership metadata. They update the source record using the project’s established catalog conventions, then verify the entity data and the page. The resolution belongs at the data boundary, not in a custom frontend workaround. This case illustrates the architecture layers: the app composes the page, the frontend plugin presents catalog data, the backend catalog processes entities, and the source provides metadata. A healthy layer cannot compensate reliably for missing input from another layer.

:::predict An ownership panel is blank and the catalog API response also lacks the owner. Which layer is the strongest first lead?
Trace the entity source and backend catalog processing. The missing field in the API response makes a frontend-only rendering defect less likely.
:::

:::warning Common pitfalls
- **Treating the app as the backend.** The app composes the frontend. Identify the backend deployment and API involved in the symptom.
- **Assuming a frontend plugin creates its server service.** Confirm which packages and backend capabilities the feature requires.
- **Splitting every plugin into a separate deployment.** Start from scale and isolation needs, then account for service boundaries and operational overhead.
- **Blaming the database for every blank panel.** Check the request, API response, plugin logs, and entity data in sequence.
- **Using a browser workaround for a server-side integration.** Trace whether requests should pass through a backend proxy before changing cross-origin policy.
:::

:::exam-lens Exam focus
- Distinguish core, an organization’s app, and plugins.
- Explain what frontend and backend components do.
- Recognize that plugins can depend on services and databases.
- Relate backend separation to scale and feature isolation.
- Trace a user-visible symptom across framework boundaries.
:::

## Summary

- Core supplies shared framework functionality, while an app composes an organization’s portal.
- Plugins provide features and may include frontend and backend responsibilities.
- The backend wires plugins and services and can be deployed as one or more units.
- Databases and external systems are part of the feature path and need their own checks.
- Diagnose the boundary where a request fails before changing deployment topology.
