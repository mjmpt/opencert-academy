---
id: cba-l-018
exam: cba
exam_version: Current public CBA curriculum, unversioned
objective_ids:
- cba-2.4
lang: en
title: Trace requests across Backstage backend plugins
summary: Explain how a backend instance wires plugins and services, how plugins communicate, and when separate backend
  deployments improve isolation.
origin: ai-draft
sources:
- url: https://backstage.io/docs/overview/architecture-overview/
  title: Architecture overview (Backstage)
  checked: '2026-12-13'
  expect:
  - The backend includes the backend plugins
  - You can deploy more than one backend
- url: https://backstage.io/docs/backend-system/architecture/index/
  title: Backend System Architecture (Backstage)
  checked: '2026-12-13'
  expect:
  - the unit of deployment
  - Plugins provide the actual features
  - Services provide utilities
- url: https://backstage.io/docs/frontend-system/architecture/plugins/
  title: Frontend Plugins (Backstage)
  checked: '2026-12-13'
  expect:
  - frontend plugins are a foundational building block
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
A software company runs its catalog, scaffolder, and search features in one Backstage backend deployment. During a scheduled repository integration, the scaffolder queue grows and catalog requests slow down. The platform team is deciding whether to increase capacity, isolate one feature, or rewrite plugin code, and needs to understand which boundaries the backend architecture actually provides.
:::

## What you need to know

### Backend instance and plugins

The backend instance is the deployment unit that wires backend plugins and shared services together. It is not necessarily one indivisible feature. A deployment can contain several backend plugins, and an organization can choose to run one backend or multiple backend instances. The architecture documentation identifies scaling and feature isolation as reasons to split deployments.

Backend plugins provide features. In the current backend system, plugins operate independently and communicate over the wire rather than by directly calling each other's code. This changes how you reason about coupling. A plugin boundary is not simply a folder boundary inside one program. It is also a communication boundary that can support separate deployment decisions, provided the required network and service configuration is available.

Do not infer that every plugin must run as its own process. The docs describe a backend as the unit of deployment and allow multiple plugins to be wired into it. A small installation may keep several features together. Splitting a plugin can increase operational work: deployments, network paths, secrets, health checks, and logs must be managed for each additional backend. Choose separation for a concrete scaling or isolation need, not because the word “plugin” sounds like a microservice mandate.

### Services and shared capabilities

Backend services provide common utilities to plugins. The documented built-in examples include logging, database access, and configuration reading. Services let plugins use shared capabilities without reimplementing them. A backend installation can also customize or override service implementations. This is a supported extension point for operations such as selecting a database implementation or adapting logging behavior, subject to the installed Backstage version and service contract.

Services are distinct from plugins. A plugin exposes a feature; a service supplies infrastructure or utility behavior that plugin implementations can consume. If catalog and scaffolder plugins both show database failures, a shared database service or underlying database can be a better starting point than assuming both plugin implementations broke at once. If only one plugin has a slow operation, examine that plugin's workload and its remote dependencies first.

### Extension points and modules

Some plugins intentionally expose extension points for customization. Examples in the backend documentation include catalog entity providers and scaffolder actions. An extension point lets a plugin or module expose a defined customization interface. A module uses extension points to add behavior to a plugin and is deployed together with the plugin it extends in the same backend instance. A module is not a standalone substitute for the plugin it extends.

This gives administrators a useful choice. Use a module when the customization belongs inside an existing plugin's extension model. Use a separate plugin when the feature has its own responsibility and communication boundary. Avoid reaching into another plugin's private code. It creates a dependency that may break when implementation details change and bypasses the intended interfaces.

### Frontend and backend are related but separate

Backstage has frontend plugins and backend plugins. A frontend plugin contributes browser-side functionality such as pages, navigation, and APIs for frontend extensions. A backend plugin handles server-side behavior. A user-visible capability may depend on both sides, but installing a frontend plugin does not itself install a backend implementation. Conversely, a healthy backend endpoint does not ensure the frontend app includes a page or a route to it.

The high-level architecture also includes databases as a separate part of the system. The backend communicates with storage through appropriate services and plugins; the browser is not the authoritative store for server-side catalog data. During an incident, identify whether the failing hop is browser to backend, backend plugin to another service, or backend service to database. A generic “Backstage is down” alert hides the boundary needed for effective response.

| Component | Responsibility | Operational question |
|---|---|---|
| Backend instance | Wires backend features and services; deployment unit | Which plugins run in this deployment? |
| Backend plugin | Implements a server-side feature | Is the slow or failing behavior isolated to this feature? |
| Service | Supplies reusable utilities such as logging, database access, or config | Do multiple plugins share the failing dependency? |
| Module | Extends one plugin through its extension points | Is the customization deployed with its host plugin? |
| Frontend plugin | Adds browser-facing pages, navigation, or APIs | Is the feature present and routed in the app? |
| Database | Persists Backstage data | Are connection and storage health confirmed? |

## How it works in practice

Return to the incident. First, identify which backend deployment handles catalog and scaffolder traffic. Use the organization's deployment configuration and service routing, not assumptions from package names. Compare request latency and error rates by route and backend instance. Check whether slow requests share a database, remote repository integration, or logging service.

If the queue is limited to repository scaffolding, inspect the scaffolder plugin's own logs, action duration, and its downstream repository calls. If catalog reads and scaffolder writes both slow at the same time, inspect shared backend resources and database service metrics. A shared symptom suggests a shared layer, but it does not prove which dependency is at fault. Correlate timestamps and request identifiers before making a change.

Use this architecture inventory during triage:

```text
Browser
  -> frontend app and frontend plugins
  -> configured backend route
  -> backend instance A: catalog plugin, search plugin
       -> database service -> catalog database
  -> backend instance B: scaffolder plugin
       -> repository API
```

This is an illustrative map, not a required topology. The architecture can isolate scaffolder or keep all three features in one backend. Separate backends need suitable network addresses and authentication. Validate those connections before moving traffic.

For a controlled isolation change, measure baseline latency and resource use, then deploy the selected plugin in a separate backend instance in staging. Configure its required services, secrets, ingress, health checks, and routing. Confirm the frontend or calling backend uses the new endpoint. Run representative requests and verify logs and database access. Compare error rate and latency with the baseline. Roll back the routing change if the isolated instance cannot satisfy its dependencies.

When a customization is needed, check whether the plugin exposes an extension point. A catalog provider should normally use the catalog's supported provider extension rather than modifying internal catalog code. A scaffolder action should be added through its defined extension model. If the extension is packaged as a module, deploy it with the plugin it extends in the same backend instance, as required by the documented model.

Write runbooks around observable boundaries: endpoint, backend instance, plugin, service, and database. For each alert, name evidence that moves investigation to the next layer. A 503 suggests reachability or backend availability. Stale catalog entities may point to ingestion. A page that cannot load data needs browser network evidence and server request logs.

### Worked incident: one plugin fails while other backend routes work

During a maintenance window, the catalog page and search API continue to work, but the scaffolder request times out. The on-call engineer sees healthy backend pods and initially suspects an ingress outage. The ingress access log shows successful responses for catalog routes and repeated upstream timeouts only for scaffolder requests. A second hypothesis is a shared database outage. Catalog requests still return current entity data, and the database health check is green. The difference in route behavior points toward the plugin path or a dependency used specifically by that plugin.

The team compares timestamps from ingress, backend, and plugin logs. The backend receives each scaffolder request, then waits for a configured external service. No corresponding completion appears in the plugin log. A recent configuration change changed that service endpoint. DNS resolution from the backend environment fails for the new host, while the catalog plugin does not use it. This evidence explains why pod readiness, catalog behavior, and database checks all look healthy while scaffolder requests stall.

The change owner restores the last known working endpoint through the approved configuration path, rolls the backend, and submits a small test task. The ingress now records a completed response and the plugin log records the expected downstream call. The team documents the dependency and adds a pre-release connectivity check. It does not scale every backend plugin or restart the database because neither action addresses the route-specific evidence.

A Backstage backend can host multiple plugins and shared services, but that does not make every request share identical dependencies. A healthy process can still expose a broken feature. Trace a request from ingress to backend route, plugin, shared service, and external dependency. Keep the scope tied to evidence: successful routes help establish what remains healthy, and a failure isolated to one plugin is a clue. Separate backend deployments can improve isolation in an architecture that needs it, but introducing that topology is not a substitute for finding a wrong endpoint in the current one.

:::predict Ingress logs show catalog responses succeeding and scaffolder requests timing out. Backend logs show the scaffolder waiting on a host that fails DNS resolution. What is the best first correction?
Validate and correct the scaffolder dependency endpoint through the approved configuration path, then test a representative task and correlate logs across the route. Adding replicas or restarting the database does not address the route-specific DNS evidence.
:::

```oca-lab
{
  "id": "cba-l-018-plugin-trace",
  "type": "branch",
  "title": "Trace the plugin timeout",
  "prompt": "Use route and dependency evidence to choose a focused backend response.",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "Catalog requests succeed. Scaffolder requests time out, and ingress confirms they reach the backend. Which evidence is most useful next?",
      "choices": [
        {
          "label": "Correlate the scaffolder request timestamp with plugin logs and the downstream dependency call.",
          "next": "resolve",
          "verdict": "best",
          "outcome": "Narrow the fault to the plugin path",
          "explain": "Successful catalog traffic weakens a general ingress or backend outage theory. Correlated plugin evidence can identify where the request stops."
        },
        {
          "label": "Restart the shared database and scale every backend deployment.",
          "verdict": "avoid",
          "outcome": "Broad changes without supporting evidence",
          "explain": "The affected route is isolated, while catalog requests work. Database and global capacity changes are not justified by these observations."
        }
      ]
    },
    "resolve": {
      "prompt": "The plugin log shows a call to a newly configured host, and DNS lookup from the backend fails. What is the best next action?",
      "choices": [
        {
          "label": "Add plugin replicas while leaving the unresolvable host unchanged.",
          "verdict": "avoid",
          "outcome": "More instances repeat the same dependency failure",
          "explain": "Replicas cannot resolve an invalid or unavailable configured hostname. Correct the endpoint before revisiting capacity."
        },
        {
          "label": "Validate and correct the configured host through change control, then run a representative scaffolder task and correlate logs.",
          "verdict": "best",
          "outcome": "Fix the evidenced dependency and verify",
          "explain": "The failed DNS lookup and recent endpoint change identify a specific dependency fault. A task-level retest confirms the plugin path recovered."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming each plugin must be a separate deployment.** The backend instance can wire multiple features. Split only when capacity or isolation goals justify the extra operations.
- **Calling a backend service a plugin.** Services provide shared utilities; plugins implement features. Identify which contract owns the failing behavior.
- **Expecting direct in-process calls between backend plugins.** The documented current system uses wire communication between plugins. Trace the actual endpoint and request path.
- **Deploying a plugin module by itself.** A module extends a plugin and must be deployed with that plugin in the same backend instance.
- **Changing a shared database after one plugin reports an error.** Correlate symptoms across consumers and inspect service health before changing shared state.
- **Assuming frontend and backend installation are interchangeable.** Check the frontend feature bundle and backend plugin deployment independently.
:::

:::exam-lens Exam focus
- Describe the backend instance as the unit that wires plugins and services and is deployed.
- Distinguish plugin features from shared services and plugin extension points.
- Explain why multiple backends may support scaling or feature isolation, while recognizing that a single backend can host multiple plugins.
- Trace a request across frontend, backend plugin, service, and database boundaries.
:::

## Summary

- A backend instance wires backend plugins and services and forms a deployment unit.
- Plugins provide features and communicate across the documented backend boundary.
- Services supply shared utilities such as logging, database access, and configuration.
- Modules extend a plugin through its extension points and deploy with that plugin.
- Separate backends can isolate or scale features, but add network and operational responsibilities.
