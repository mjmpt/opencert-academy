---
id: ace-l-3.1c
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.1]
lang: en
title: "Operating GKE and Cloud Run in production"
summary: "Upgrade clusters, scale and troubleshoot workloads, and manage Cloud Run revisions, traffic and configuration."
origin: ai-draft
sources:
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/horizontalpodautoscaler
    title: "Horizontal Pod autoscaling (Google Cloud)"
    checked: 2026-11-23
    expect: ["horizontal pod autoscaler"]
  - url: https://cloud.google.com/run/docs/managing/revisions
    title: "Managing revisions (Google Cloud)"
    checked: 2026-11-23
    expect: ["revision"]
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/choose-cluster-mode
    title: "Compare GKE Autopilot and Standard (Google Cloud)"
    checked: 2026-11-23
    expect: ["autopilot", "standard"]
  - url: https://docs.cloud.google.com/artifact-registry/docs/analysis
    title: "Artifact Analysis for container images"
    checked: 2026-12-23
    expect: ["vulnerability scanning"]
  - url: https://docs.cloud.google.com/kubernetes-engine/docs/concepts/cluster-autoscaler
    title: "About GKE cluster autoscaling"
    checked: 2026-12-23
    expect: ["node pools"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
A GKE Pod keeps restarting after a release, a node pool needs bigger machines before a sale, and the Cloud Run form API returns errors for 5 percent of requests after a deploy. You need a method to find the cause quickly, a safe way to change capacity, and a way to return to the last good version.
:::

## Day-two GKE and Cloud Run operations

### Reading the state of a Kubernetes workload

Start from the outside in. `kubectl get pods` shows status, restarts and age. `kubectl describe pod` shows events such as scheduling failures, image pulls and probe failures. `kubectl logs` shows application output, and `--previous` shows the logs of the last crashed container. Common Pod states and what they usually mean:

| State | Likely cause |
|---|---|
| `Pending` | No node has room (CPU, memory), unbound volume, node selector mismatch |
| `ImagePullBackOff` | Wrong image name or tag, or no permission on Artifact Registry |
| `CrashLoopBackOff` | The application exits, bad config, failing startup |
| `OOMKilled` | Memory limit too low |
| `Running` but not ready | Readiness probe failing, so the Service sends no traffic |

**Probes** matter: a **readiness probe** controls whether a Pod receives traffic, a **liveness probe** restarts a stuck container, and a **startup probe** gives slow starters time before the others apply.

### Changing capacity

In Standard clusters you resize node pools (`gcloud container clusters resize`), change autoscaling limits, or add a pool with a different machine type. Existing pools cannot change machine type in place, so you create a new pool, cordon and drain the old nodes and delete it. In Autopilot you change Pod requests and Google provides the nodes. HPAs adjust replicas, and a **PodDisruptionBudget** keeps a minimum number of Pods available during voluntary disruptions such as upgrades.

### Upgrades

GKE upgrades the control plane first, then nodes. **Release channels** (Rapid, Regular, Stable) and **maintenance windows** control timing. For Standard node pools, **surge upgrades** add temporary nodes (surge) and limit how many nodes are unavailable. Autopilot handles node upgrades for you.

### Cloud Run operations

Every deploy makes a **revision**. The service sends traffic to the **latest revision** or to a fixed percentage across several. You can tag a revision to give it a private URL for testing before it receives traffic. Changing an environment variable or a memory limit also creates a new revision. Logs and metrics are per revision, which is how you compare a canary with the stable version. Key metrics include request count, request latency, container instance count and CPU and memory utilization.

## Roll out, inspect and recover workloads

Diagnose the crashing Pod:

```bash
kubectl get pods -l app=catalog
kubectl describe pod catalog-6d9c7b8f5-abcde | tail -20
kubectl logs catalog-6d9c7b8f5-abcde --previous
kubectl rollout history deployment/catalog
kubectl rollout undo deployment/catalog --to-revision=3
```

If the `describe` output shows `OOMKilled` and a 256Mi limit, raise the memory request and limit in the manifest, and apply it. If it shows `FailedScheduling: Insufficient cpu`, a Standard cluster needs more nodes or a bigger pool:

```bash
gcloud container clusters resize retail-std --node-pool=default-pool --num-nodes=3 --region=europe-west4
gcloud container node-pools create big-pool --cluster=retail-std --region=europe-west4 \
  --machine-type=e2-standard-8 --num-nodes=1 --enable-autoscaling --min-nodes=1 --max-nodes=6
kubectl cordon -l cloud.google.com/gke-nodepool=default-pool
kubectl drain -l cloud.google.com/gke-nodepool=default-pool --ignore-daemonsets --delete-emptydir-data
gcloud container node-pools delete default-pool --cluster=retail-std --region=europe-west4
```

Keep a minimum of two Pods during the drain:

```yaml
apiVersion: policy/v1
kind: PodDisruptionBudget
metadata:
  name: catalog-pdb
spec:
  minAvailable: 2
  selector:
    matchLabels: { app: catalog }
```

Handle the Cloud Run error spike. Compare revisions, then shift traffic back while you investigate:

```bash
gcloud run revisions list --service=form-api --region=europe-west4
gcloud run services update-traffic form-api --region=europe-west4 --to-revisions=form-api-00041-xyz=100
gcloud run services describe form-api --region=europe-west4 --format="value(status.traffic)"
gcloud logging read 'resource.type="cloud_run_revision" AND resource.labels.service_name="form-api" AND severity>=ERROR' --limit=20 --freshness=1h
```

Adjust scaling and concurrency when the cause is saturation instead of code:

```bash
gcloud run services update form-api --region=europe-west4 --max-instances=40 --concurrency=40 --memory=1Gi
```

Lowering concurrency gives each request more CPU share, and raising memory avoids out-of-memory restarts. Check the **Container instance count** and **CPU utilization** charts in Cloud Monitoring after the change.

### Choosing the response

| Symptom | First action |
|---|---|
| New release breaks | Roll back (kubectl undo, or route traffic to the old revision) |
| Pods Pending, no capacity | Add nodes or a bigger pool, or reduce requests |
| Memory kills | Raise limit and check for leaks |
| Latency during a spike | Raise min instances or HPA limits |
| Node upgrade impact | Add PodDisruptionBudgets and maintenance windows |

### Observability while you operate

Use Google Cloud Observability for both platforms. GKE sends system and application logs to Cloud Logging and metrics to Cloud Monitoring by default, and you can add **Google Cloud Managed Service for Prometheus** to collect Prometheus metrics without running the server. Filter logs by `resource.type="k8s_container"` with the cluster, namespace and Pod name. For Cloud Run, logs are written to standard output and appear under `cloud_run_revision`, and the built-in dashboard shows request count, latency percentiles and instance count per revision.

Alerting should reflect the user experience: an error rate above a threshold, latency at the 95th percentile above a limit, or Pod restart counts increasing. Attach an alert policy to a notification channel for the on-call team. During a release, watch the new revision or ReplicaSet for ten minutes before you move all traffic, because many failures show up only under real load. Document the rollback command beside the deploy command in the runbook, so the person on call does not have to look it up under pressure.

```oca-lab
{
  "id": "ace-l-3-1c-gke-kubectl",
  "type": "terminal",
  "title": "Diagnose a stalled GKE Deployment rollout",
  "prompt": "Check Deployment rollout status, list Pods in checkout, read failing Pod logs, and roll back the bad revision.",
  "trademark": "Illustrative browser simulation based on Google Cloud documentation. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage, and Cloud IAM are trademarks of Google LLC. OpenCert Academy is not affiliated with or endorsed by Google.",
  "promptText": "gke-admin$",
  "hostTitle": "GKE day-two kubectl lab",
  "envBadge": "kubectl / GKE simulation",
  "welcome": "A new image rollout stalled in namespace checkout. Inspect the failure evidence before rolling back.",
  "helpText": "Use Hint for exact commands supported in this simulated console.",
  "commands": {
    "kubectl -n checkout rollout status deployment/cart": "Waiting for deployment \"cart\" rollout to finish: 1 old replicas are pending termination...",
    "kubectl -n checkout get pods -l app=cart": "NAME                    READY   STATUS             RESTARTS   AGE\ncart-6c9d8f4b2-k8x2p    1/1     Running            0          3d\ncart-7b4f9c1d5-m9p4q    0/1     CrashLoopBackOff   4          3m",
    "kubectl -n checkout logs cart-7b4f9c1d5-m9p4q --previous": "Error: missing required env var PAYMENT_API_URL",
    "kubectl -n checkout rollout undo deployment/cart": "deployment.apps/cart rolled back"
  },
  "tasks": [
    {
      "id": "status",
      "prompt": "Check rollout status for deployment/cart in namespace checkout.",
      "hint": "kubectl -n checkout rollout status deployment/cart",
      "accept": [
        "^kubectl -n checkout rollout status deployment/cart$"
      ],
      "success": "Rollout is waiting because the new replica is not ready."
    },
    {
      "id": "pods",
      "prompt": "List Pods with label app=cart in namespace checkout.",
      "hint": "kubectl -n checkout get pods -l app=cart",
      "accept": [
        "^kubectl -n checkout get pods -l app=cart$"
      ],
      "success": "New Pod cart-7b4f9c1d5-m9p4q is in CrashLoopBackOff while the old Pod stays Running."
    },
    {
      "id": "logs",
      "prompt": "Read the previous container logs for cart-7b4f9c1d5-m9p4q.",
      "hint": "kubectl -n checkout logs cart-7b4f9c1d5-m9p4q --previous",
      "accept": [
        "^kubectl -n checkout logs cart-7b4f9c1d5-m9p4q --previous$"
      ],
      "success": "Missing PAYMENT_API_URL env var identified immediately."
    },
    {
      "id": "undo",
      "prompt": "Roll back deployment/cart in namespace checkout.",
      "hint": "kubectl -n checkout rollout undo deployment/cart",
      "accept": [
        "^kubectl -n checkout rollout undo deployment/cart$"
      ],
      "success": "Deployment rolled back cleanly while the ConfigMap fix is prepared."
    }
  ]
}
```

## Operational gotchas to watch for

- **Debugging before rolling back.** In production, restore service first, investigate second.
- **No readiness probe.** Traffic reaches Pods that are not ready, and the first requests fail.
- **Setting requests equal to nothing.** The scheduler cannot place Pods well and Autopilot bills defaults.
- **Draining the last node of a pool without a replacement.** Pods remain Pending.
- **Assuming a Cloud Run env change is not a deploy.** It creates a revision and can alter behavior.
- **Ignoring PodDisruptionBudgets during upgrades.** All replicas can be evicted together.

:::warning Check the Cloud Run revision before shifting all traffic
A Cloud Run deployment creates an immutable revision. Shift a small share, such as 10%, to the new revision. Check the error rate and p95 latency for each revision before promotion. Keep the previous revision available as a rollback target.
:::

:::predict A GKE Deployment with maxUnavailable set to zero rolls out an image that fails at startup. Why can earlier replicas still serve?
Readiness keeps the failing Pods out of Service traffic. The rolling update keeps available old replicas while a replacement fails to become Ready. Use `kubectl` to check Pod events and previous logs. After confirming the rollout introduced the problem, use `kubectl rollout undo` to return to the last working version.
:::

Set Pod resource requests to reflect the CPU and memory needed for the workload. Horizontal Pod Autoscaling adjusts replica counts. With GKE Standard, cluster autoscaling can resize node pools based on the Pods’ requests. In Autopilot clusters, GKE manages node provisioning and scaling. Check that Cloud Logging receives container stdout and stderr, and record the affected Deployment or Cloud Run revision in your investigation.

Set liveness, readiness, and startup probe delays from measured startup behavior. For Cloud Run services, review instance limits against the database connection budget. Capture error rates and p95 latency during the rollout and put exact rollback commands, dashboard links, and on-call contacts in the runbook. Store images in Artifact Registry, enable vulnerability scanning through Artifact Analysis, and review the reported findings before deployment.

:::exam-lens What the exam tests
- Diagnose Pod states and choose the corrective action.
- Resize or replace node pools without losing availability.
- Roll back a Deployment or shift Cloud Run traffic to a previous revision.
- Know what probes do and why readiness matters.
- Use logs and metrics per revision to compare releases.
:::
