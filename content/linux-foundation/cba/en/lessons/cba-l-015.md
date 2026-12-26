---
id: cba-l-015
exam: cba
exam_version: Current public CBA curriculum, unversioned
objective_ids:
- cba-2.3
lang: en
title: Run Backstage as a stateless application in Kubernetes
summary: Prepare a production Backstage deployment with an external database, isolated namespace, and deliberate
  rollout checks.
origin: ai-draft
sources:
- url: https://backstage.io/docs/deployment/k8s/
  title: Deploying with Kubernetes (Backstage)
  checked: '2026-12-13'
  expect:
  - Backstage is designed to fit this model and run as a stateless application
  - Backstage in production uses PostgreSQL as a database
- url: https://backstage.io/docs/overview/architecture-overview/
  title: Architecture overview (Backstage)
  checked: '2026-12-13'
  expect:
  - Databases host your Backstage data
  - Databases host your Backstage data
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
A regional engineering company is moving its internal developer portal from a test VM into a Kubernetes cluster. The operations ticket asks for multiple app replicas, a recoverable catalog database, and a rollout that does not lose user data when a pod restarts. The platform team needs to decide which parts belong in the Backstage container and which require independent persistence and operational ownership.
:::

## What you need to know

### Application and data have different lifecycles

Backstage combines a frontend application with a backend that hosts plugins and core services. The backend can be deployed in more than one container when scaling or feature isolation calls for it. Databases host application data and have their own lifecycle. A Kubernetes pod is replaceable. Its writable filesystem is not a suitable durable home for production catalog or plugin data because a replacement pod may start on a different node or with a clean filesystem.

The Backstage Kubernetes guide describes the app as stateless and uses an external PostgreSQL database. This design allows the deployment controller to replace or scale app pods without treating a pod as the authoritative database. The database still needs its own backup, access, capacity, and recovery plan. External means separate from the app process and its ephemeral container filesystem. It can be a managed database or a separately operated service, according to local standards.

### Kubernetes objects support separate responsibilities

A Namespace gives the application a scoped place for its objects and helps separate workloads in a shared cluster. A Deployment declares the desired set of app pods and controls rollout. A Service gives other cluster components a stable network endpoint for those pods. Configuration and credentials are supplied to containers through Kubernetes mechanisms or an approved external integration. A database endpoint, username, and secret must be available to the backend at startup, but the password should not be placed in a public image or a committed manifest in clear text.

A Secret object stores values in base64 form in the Kubernetes API representation. Base64 is an encoding, not encryption. Cluster encryption-at-rest and access controls matter, and an organization may use a secret management integration instead. This is a useful distinction during review: YAML readability does not tell you whether data is protected in storage or who can read it through the API.

### Scale the stateless tier deliberately

Adding app replicas can improve availability and handle more concurrent requests, but it does not automatically make every plugin or dependency horizontally scalable. Confirm that the backend configuration, plugin behavior, database capacity, and any shared service support the desired topology. Start with the organization’s standard deployment model, then add replicas only after checking resource requests, health checks, and operational signals. The Backstage deployment overview recommends following the same deployment practices used for other software in the organization.

The browser communicates with the frontend, which calls backend routes for plugin functions. A reverse proxy or ingress usually provides the public endpoint and TLS handling according to the cluster design. Verify that configured public URLs match the reachable endpoint. A running pod alone does not demonstrate that users can authenticate, reach the backend, or use catalog features.

| Concern | App Deployment | Database service |
| --- | --- | --- |
| Typical lifecycle | Replaceable pods managed by a rollout | Stateful service with a separate recovery plan |
| Persistent data | Avoid relying on the container filesystem | Store application records durably |
| Scaling decision | Add replicas after validating plugin and backend behavior | Size connections and capacity for app demand |
| Main verification | Ready pods, service routing, application health | Connectivity, backups, restore procedure, access |

## How it works in practice

A change ticket proposes moving the test app to a production namespace. The team first confirms the PostgreSQL endpoint and backup owner, then creates the namespace and deploys the app image through the existing CI process. A small illustrative Namespace manifest is:

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: backstage
```

Apply reviewed manifests through the team’s approved delivery mechanism. For a local controlled exercise, the documented command is:

```sh
kubectl apply -f kubernetes/namespace.yaml
kubectl get pods -n backstage
kubectl get services -n backstage
```

The team does not put an embedded PostgreSQL process in each app pod. Instead, it configures the backend to connect to the external database. A secret reference supplies credentials at runtime. The exact secret injection method depends on the cluster and company policy. Verify permissions so only the relevant workload and operators can read it. Do not copy example credentials from documentation into production.

Before rollout, the release owner checks that the image was built from the intended source revision and pushed to the organization’s registry. The deployment manifest references that image. The operator checks that the rollout reaches its desired replica count and that the Service selects ready pods. They then test the externally routed URL and sign in using the configured identity provider. A catalog page load is a better end-to-end check than a pod status alone because it exercises the browser, backend route, and database connection.

If a pod crashes during rollout, inspect its logs and events before increasing replicas. A database connection failure can look like an app availability issue. Check the service name, network policy, credential reference, and database health. If the deployment has changed its image or config, compare the running pod template with the approved release. Do not delete database storage or reset credentials as a first response. Preserve the incident evidence and follow the database owner’s recovery procedure.

The team also records how it will restore service. It identifies who owns PostgreSQL backups, where restore tests are documented, and how the Backstage app is reconnected after a database recovery. App replicas can be recreated from the image and configuration, but database recovery depends on the chosen service and its backup design. This separation makes the failure boundary visible in the runbook.

### Worked incident: replicas are ready, but the catalog is empty

At 09:10 the change owner reports three Ready Backstage pods and a successful deployment rollout. At 09:14 the catalog page returns an error. The database team reports that PostgreSQL is accepting connections, while the app logs show repeated authentication failures. A teammate argues that the cluster needs a fourth replica because the portal is busy. Another suspects that the Service selector is routing to old pods. The evidence does not support either change yet. Ready status only says the configured readiness check passed. It does not prove that the configured identity can use the database.

The operator compares the active Deployment template with the approved revision. The image digest matches, the Service endpoints list the three new pods, and requests reach the new backend. In the pod environment, the secret reference names `backstage-db-current`; the namespace contains `backstage-db-previous`. This gives a direct explanation for the authentication errors. The database itself is reachable, so changing replica count or restarting PostgreSQL would add risk without addressing the credential mismatch.

The resolution follows the credential owner’s rotation procedure. The team confirms the active credential version, updates the Kubernetes secret through its approved secret workflow, and restarts the backend pods in a controlled rollout. It then checks logs for successful database initialization, opens a catalog entity through the public route, and verifies that the page remains available after replacing one app pod. The incident record includes timestamps, the secret reference mismatch, and the recovery owner. It does not include the secret value.

This case separates four checks that are often collapsed into “the deployment is up”: pod readiness, service routing, database reachability, and application authentication. Each check has different evidence. A replica increase can help capacity, but it cannot repair an incorrect credential reference. A database restart can interrupt healthy clients. The most useful next action is the smallest change that explains the observed failure and can be verified at the boundary where it occurred.

:::predict The pods are Ready, service endpoints point to the new revision, PostgreSQL accepts connections, and application logs show authentication failure. Which evidence should you inspect next?
Compare the backend’s configured secret reference with the current secret name and rotation state, without displaying or copying the secret value. The evidence already weakens the routing and database availability explanations. Confirm the reference with the credential owner, then test a controlled correction through the normal rollout and verify a catalog request end to end.
:::

```oca-lab
{
  "id": "cba-l-015-stateless-triage",
  "type": "branch",
  "title": "Triage a Backstage rollout failure",
  "prompt": "Follow the deployment evidence to locate the failing boundary before choosing a change.",
  "start": "route",
  "nodes": {
    "route": {
      "prompt": "Three pods are Ready and the Service lists all three endpoints. The public catalog request reaches the backend but fails during database authentication. Which check comes next?",
      "choices": [
        {
          "label": "Increase the replica count and restart PostgreSQL immediately.",
          "verdict": "avoid",
          "outcome": "Changes unrelated to the observed failure",
          "explain": "More app replicas do not repair an incorrect credential reference, and restarting a reachable database can add disruption."
        },
        {
          "label": "Compare the runtime secret reference with the current credential rotation state, without exposing the value.",
          "next": "verify",
          "verdict": "best",
          "outcome": "Investigate the evidenced authentication boundary",
          "explain": "Routing and pod readiness have evidence of success. The error occurs at database authentication, so inspect the reference and rotation state with the credential owner."
        }
      ]
    },
    "verify": {
      "prompt": "The deployment references `backstage-db-current`, but the namespace contains only `backstage-db-previous`. What should the operator do?",
      "choices": [
        {
          "label": "Confirm the active version with the credential owner, correct the reference through the approved secret workflow, and test a catalog request after rollout.",
          "verdict": "best",
          "outcome": "Correct the mismatch and verify end to end",
          "explain": "The reference mismatch explains the authentication evidence. A controlled correction and user-path check validate the fix without recording secret contents."
        },
        {
          "label": "Copy the previous secret value into the ticket and restart all cluster workloads.",
          "verdict": "avoid",
          "outcome": "Exposes sensitive data and broadens impact",
          "explain": "Secret values do not belong in tickets, and unrelated workloads do not need to restart. Keep the correction scoped to the Backstage credential workflow."
        }
      ]
    }
  }
}
```


:::warning Common pitfalls
- **Putting durable records on pod-local storage.** Use an independently managed database for production data and verify its recovery path.
- **Treating base64 as secret protection.** Restrict API access and use cluster encryption or an approved secret manager.
- **Assuming replica count solves every fault.** Check database availability, plugin behavior, ingress, and authentication separately.
- **Using the default development authentication setup in a container.** Configure an authentication provider suitable for the deployment.
- **Declaring success from Ready pods alone.** Exercise the public route and a representative feature that reaches the backend.
- **Running a database inside every app replica.** Keep stateful database operations outside the replaceable app tier.
:::

:::exam-lens Exam focus
- Explain why the production app tier should be replaceable while its data has independent persistence.
- Select Kubernetes objects that provide namespace isolation, deployment control, and stable service routing.
- Recognize that base64 encoding does not encrypt Kubernetes Secret values.
- Distinguish pod readiness from a successful user-facing and database-backed check.
:::

## Summary

- Backstage is designed to run as a stateless application with an external PostgreSQL database in the documented Kubernetes pattern.
- App pods can be replaced independently when durable data is stored outside their filesystems.
- Namespaces, Deployments, and Services address different operational needs.
- Secrets need access control and storage protection beyond base64 encoding.
- Verify the full user path and database recovery ownership before calling a deployment production-ready.
