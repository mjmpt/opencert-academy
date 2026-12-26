---
id: ckad-l-2.1
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-2.1
lang: en
title: Blue-green and canary delivery with Services
summary: Use Deployments to create candidate Pods and Service selectors to control
  which version receives traffic.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
  title: Deployments (Kubernetes)
  checked: '2026-12-12'
  expect:
  - A Deployment provides declarative updates for Pods and ReplicaSets
  - maxUnavailable
- url: https://kubernetes.io/docs/concepts/workloads/pods/
  title: Pods (Kubernetes)
  checked: '2026-12-12'
  expect:
  - Pods are the smallest deployable units of computing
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
A retail team is replacing the checkout API before a busy sales window. The release manager wants a quick way to switch back if the new version fails, then a later rollout that exposes the candidate to a small test group. The cluster has Kubernetes primitives only, so the change uses separate Deployments and Services with explicit labels. The lesson distinguishes a full blue-green switch from a canary rollout and identifies what Kubernetes does not provide automatically.
:::

## What you need to know

### A Deployment manages one desired Pod template

A Deployment declares a desired replica count and Pod template. Its controller creates and manages ReplicaSets as the template changes. A Deployment is useful for stateless application replicas that can be replaced without identity tied to a particular volume. The Pod template carries labels, image, ports, probes, and resource settings. A Service selects Pods by labels and provides a stable network endpoint. Those objects have separate responsibilities: the Deployment reconciles replicas; the Service selects endpoints.

The labels form the traffic-control contract. A Service selector matching both `app: checkout` and `track: stable` selects only the Pods carrying both labels. If it selects only the shared app label, it may send traffic to every version. Before a change, inspect the selector and the labels on the existing Pods. A typo can leave a Service with no endpoints or can unintentionally expose candidate Pods to all clients.

### Blue-green uses two parallel versions and a switch

In a blue-green design, the current Deployment is blue and the replacement Deployment is green. Both versions can run concurrently. A Service selects the active color. The operator validates green through a separate test Service or controlled request path, then changes the production Service selector to green. If the new version misbehaves, changing the selector back to blue can restore routing while blue Pods remain available.

This mechanism is only a routing switch. It does not migrate database schemas safely, drain every connection instantly, or prove that green is healthy. Readiness probes keep unready Pods out of Service endpoints, but readiness is only as good as the check implemented. Compatibility across versions matters during the period both versions run. A schema change that makes blue unable to read green-written records can make a traffic rollback unsafe even when the selector change is simple.

### Canary exposes a subset, but needs a traffic design

A canary release sends a limited portion of traffic to a candidate while the stable version continues serving the rest. Kubernetes Services select endpoints, but a basic Service selector does not assign a precise percentage to each Deployment. If the Service selects both stable and canary Pods, ordinary endpoint selection does not mean that traffic is split according to a configured business percentage. Unequal replica counts are not a reliable percentage policy across every client and connection pattern.

A canary can use a separate Service for a test cohort, a gateway or ingress capability that supports weighted routing, or another traffic-management layer. The chosen mechanism should state how requests are assigned and how metrics are compared. When only core primitives are available, the learner can create a candidate Deployment and isolate it with labels, but should not claim a deterministic weighted rollout without a traffic controller that implements weights.

### Rollback requires keeping the old version viable

For blue-green, rollback is fast only while the old Deployment and its compatible dependencies remain available. Scaling blue to zero immediately after switching removes the ready endpoints needed for a quick reversal. For canary, rollback means stopping candidate exposure and returning traffic to stable, then investigating. Retain the old version until the release window and health criteria are satisfied.

The database and external side effects are part of the release, even if they are outside the Pod spec. Expand-and-contract schema changes allow old and new application versions to coexist through the switch. Irreversible message format changes, one-way migrations, or external API changes can defeat a traffic rollback. A change plan should state the rollback trigger, the switch action, and the dependency compatibility assumptions before production traffic moves.

## How it works in practice

Use version-specific labels so the production Service selects exactly one color. Keep a second Service for candidate checks. Apply both Deployments and inspect their labels and ready replicas before changing the production selector.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: checkout-green
  namespace: shop
spec:
  replicas: 3
  selector:
    matchLabels:
      app: checkout
      color: green
  template:
    metadata:
      labels:
        app: checkout
        color: green
    spec:
      containers:
        - name: api
          image: registry.example.invalid/shop/checkout:v8
          ports:
            - containerPort: 8080
```

The active Service can select blue first, then be updated after the green health checks pass.

```yaml
apiVersion: v1
kind: Service
metadata:
  name: checkout
  namespace: shop
spec:
  selector:
    app: checkout
    color: blue
  ports:
    - port: 80
      targetPort: 8080
```

```bash
kubectl -n shop get deploy,pod,svc
kubectl -n shop get endpointslice -l kubernetes.io/service-name=checkout
kubectl -n shop patch service checkout --type=merge -p '{"spec":{"selector":{"app":"checkout","color":"green"}}}'
kubectl -n shop get endpointslice -l kubernetes.io/service-name=checkout
```

Before switching, validate green through an isolated path and verify it has ready endpoints. After the patch, inspect the EndpointSlice and application metrics. Revert the selector if the defined error or latency threshold is breached, provided blue remains ready and schema-compatible. For a canary percentage, use a routing component that explicitly supports weighting; do not infer a percentage from replica count alone.

| Strategy | Kubernetes primitive pattern | Main operational requirement |
|---|---|---|
| Blue-green | Two Deployments; Service selects one color | Keep old color ready until rollback window closes |
| Canary | Stable and candidate Deployments; controlled partial routing | A gateway or traffic layer must define candidate exposure |
| Rolling update | One Deployment gradually replaces old Pods | Tune availability and surge behavior, then observe rollout |

Blue-green offers a clear selector switch but temporarily runs both fleets. Canary supports incremental exposure, but only when request routing and measurement are explicit. Both strategies need health signals and a rollback rule. A green Pod reaching Running state is not sufficient evidence for user-visible correctness; examine readiness, logs, metrics, and representative requests.

A rollout strategy also depends on what receives traffic. A Service selector usually matches Pods from both ReplicaSets during a rolling update, while a blue-green design often changes the Service selector only after the new version is ready. A plain Kubernetes Service does not provide a built-in percentage-based canary control. If a team needs a fixed traffic percentage, it must use an appropriate ingress controller, service mesh, or another traffic manager, and verify that component's behavior. Keep the old version available until the observation window ends and the rollback path has been tested. Compare readiness, error rate, and key application signals before shifting more users. The Kubernetes Deployment controller manages Pod rollout state, but it does not decide whether the application is healthy enough for a business release.

:::predict The green checkout Deployment has three Ready Pods and its isolated Service returns correct test responses. The production Service still has selector `color: blue`, and the release ticket asks for a 10 percent canary. Is changing the selector to `color: green` a 10 percent canary?
No. That selector switch sends the Service to green endpoints as a group, which is a blue-green cutover. The evidence establishes candidate readiness, not weighted traffic. Keep production on blue until a routing layer with explicit weighting is configured, or approve a full switch with a rollback trigger and blue capacity retained.
:::

```oca-lab
{
  "id": "ckad-2-1-checkout-release-decision",
  "type": "branch",
  "title": "Choose a checkout release path",
  "prompt": "Use endpoint and application evidence to decide how to expose the candidate.",
  "start": "candidate",
  "nodes": {
    "candidate": {
      "prompt": "Green has three Ready Pods and passes isolated checkout tests. Production still selects blue. The ticket requires gradual exposure. What should the operator verify next?",
      "choices": [
        {
          "label": "Check whether the installed ingress or gateway supports weighted routing, then define and observe the requested candidate share.",
          "next": "observe",
          "verdict": "best",
          "outcome": "A real gradual exposure mechanism is identified",
          "explain": "Ready green Pods prove candidate availability, but a basic Service selector does not express a traffic percentage. The routing layer must own the split and provide evidence that the intended cohort receives it."
        },
        {
          "label": "Add one green replica beside nine blue replicas and claim exactly ten percent of requests will reach green.",
          "verdict": "avoid",
          "outcome": "Replica count is mistaken for a request guarantee",
          "explain": "Endpoint counts do not guarantee a precise request share across client connections and routing behavior. Use a component that implements weights and confirm its observed distribution."
        }
      ]
    },
    "observe": {
      "prompt": "Weighted routing is configured. During the observation window, green shows elevated checkout errors while blue remains healthy. What is the next action?",
      "choices": [
        {
          "label": "Keep the candidate share unchanged until the scheduled review because green Pods remain Ready.",
          "verdict": "avoid",
          "outcome": "Application failure evidence is ignored",
          "explain": "Readiness is not a complete release-quality signal. The elevated checkout errors breach the stated observation concern, so exposure should not continue unchanged."
        },
        {
          "label": "Set candidate weight to zero, confirm production traffic returns to blue, and preserve green logs and metrics for diagnosis.",
          "verdict": "best",
          "outcome": "Exposure stops while incident evidence is retained",
          "explain": "The routing control can withdraw the candidate while blue remains healthy. Verify endpoint and request behavior after the change, then investigate the recorded green errors before another attempt."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **One selector matches both colors accidentally.** Include a version or color label in the production selector.
- **Calling equal replicas a fixed canary percentage.** Request distribution depends on the routing layer and connection behavior.
- **Removing blue immediately after the switch.** Keep rollback capacity during the release window.
- **Using readiness as the only release test.** A shallow probe may pass while checkout behavior is broken.
- **Ignoring database compatibility.** The traffic switch cannot undo incompatible data writes.
- **Changing labels without checking endpoints.** Verify the Service's selected endpoint set before and after the patch.
:::

:::exam-lens Exam focus
- Distinguish a parallel blue-green fleet from a gradually exposed canary.
- Use labels and Service selectors to control which Pods are eligible endpoints.
- Recognize that a basic Service does not express a precise traffic weight.
- Keep the previous version viable until rollback conditions are met.
- Include health evidence and data compatibility in the release decision.
:::

## Summary

- Deployments reconcile the desired replicas for each version.
- Services route to Pods selected by labels; selectors must be exact.
- Blue-green switches the active selector between parallel versions.
- Canary needs an explicit mechanism for controlled traffic allocation.
- A rollback plan includes data compatibility and old-version capacity.
