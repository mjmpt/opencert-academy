---
id: ckad-l-1.2b
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-1.2
lang: en
title: Choosing batch execution and node placement
summary: Finite work and node agents are different shapes. Apply the pattern to a
  concrete Kubernetes workload and verify its runtime behavior.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - A Deployment manages a set of Pods
- url: https://kubernetes.io/docs/concepts/workloads/controllers/daemonset/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - A DaemonSet ensures that all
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
An online retailer has a nightly inventory reconciliation and a node-level security sensor. The first task should finish and report a result; the second must follow newly added eligible nodes. A prior design used a Deployment for both, leaving report Pods running and missing sensors on tainted infrastructure nodes.
:::

## What you need to know

### Finite work has a completion condition

A Job creates one or more Pods to perform work that should finish. Its status records progress toward the requested completions, and its retry settings govern what happens when a Pod fails. A Job is not a service controller. Once its work completes, it does not keep a successful Pod alive to receive requests. This lifecycle fits a reconciliation task that reads a bounded input, writes a result, and exits.

A CronJob is a schedule controller whose job template creates Jobs. Each created Job has its own identity and status. Editing the CronJob template changes future Jobs; an existing Job continues with the specification it already received. This separation is useful during incident response. If a bad command has already been launched, correcting the parent prevents future bad runs but does not retroactively alter the active child.

CronJob concurrency policy addresses overlap among Jobs created by that CronJob. `Allow` permits concurrent runs, `Forbid` skips a new run while the prior one remains active, and `Replace` replaces the active Job with a newer scheduled one. These choices do not create application-level exactly-once behavior. Manual Jobs, external retries, and partial writes can still duplicate effects. A reconciliation task should use stable record keys, transactions, or checkpoints so rerunning it is safe.

A Job's retry policy must match the operation. Retrying a transient network failure can be useful. Retrying a command that commits partial changes without a safe resume point can make damage worse. Inspect the Pod exit reason and application output before increasing retries. A successful Job condition means Kubernetes observed the configured completion criteria, not that downstream records have been independently audited.

### Node agents follow eligible nodes

A DaemonSet maintains a Pod on each node that matches its scheduling rules. It is appropriate for the retailer's security sensor because node-local observation must follow newly added eligible nodes. Its target count changes with the selected node population. It does not use a fixed replica count in the way a Deployment does.

Eligibility is shaped by labels, affinity, taints, tolerations, and resource fit. A node selector can express that the sensor supports a particular worker class. A toleration permits scheduling despite a matching taint, but it does not attract a Pod to that node by itself. A node with a taint and no matching toleration can remain intentionally excluded. Document why exclusions exist so that a future operator does not broaden placement merely to make counts match.

DaemonSet Pods also have ordinary container health and resource needs. A desired Pod can remain pending if the node has insufficient capacity. A running container can fail its readiness check. Therefore compare desired, current, and ready counts, then inspect Pods and events. Total cluster node count is not a substitute for the eligible-node count.

### Change scope and verification

A CronJob change affects future scheduled work. A DaemonSet template change can affect many nodes, so evaluate its rollout scope before changing image, configuration, privileges, or resource requests. For the sensor, confirm which nodes carry the target label and what operational role that label represents. A label should be managed consistently when autoscaling or provisioning adds nodes.

The retailer's report and sensor should have separate identities, service accounts, permissions, and resource declarations appropriate to their jobs. A batch process may need read and write access to inventory records. A node sensor may need host access for collection. Sharing one broadly privileged identity makes both workloads harder to audit and increases impact if either image is compromised.

Monitor the effect the business cares about. For reconciliation, compare input and output counts or a completion marker. For a sensor, confirm that each eligible node is sending recent events to the destination. Object health is necessary, but it does not establish data quality. Logs should distinguish a successful no-op from a failure that happened to exit zero.

A manual run can be useful when the team must validate a corrected CronJob before the next scheduled time. Create a separately named Job from the CronJob only after checking whether an automatic run is active and whether the operation is safe to repeat. The CronJob's concurrency policy may not serialize an independently created Job. A database lock or idempotent operation may be required.

## How it works in practice

Suppose the approved workers carry the label `sensor=enabled`, while some infrastructure nodes carry a taint that the security team has not approved for this agent. The excerpt below shows the placement intent. It deliberately omits tolerations, so the sensor remains excluded from tainted nodes unless the change owner adds a specific approved toleration.

```yaml
apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: host-sensor
  namespace: security
spec:
  selector:
    matchLabels:
      app: host-sensor
  template:
    metadata:
      labels:
        app: host-sensor
    spec:
      nodeSelector:
        sensor: enabled
      containers:
        - name: sensor
          image: registry.example.invalid/security/host-sensor:1.8
          resources:
            requests:
              cpu: 100m
              memory: 96Mi
```

The registry hostname is illustrative and must be replaced with the approved image location. Apply the label through the provisioning workflow so autoscaled nodes receive it consistently. Inspect the selected nodes and resulting placement:

```bash
kubectl get nodes -l sensor=enabled
kubectl apply -f host-sensor.yaml
kubectl rollout status daemonset/host-sensor -n security
kubectl get daemonset host-sensor -n security
kubectl get pods -l app=host-sensor -n security -o wide
kubectl get events -n security --sort-by=.lastTimestamp
```

For a scheduled reconciliation, create a CronJob with a bounded command and a concurrency choice that matches the data operation. This example uses a placeholder image and command, so substitute the maintained image and real application arguments before use.

```yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: inventory-reconcile
  namespace: batch
spec:
  schedule: "15 2 * * *"
  concurrencyPolicy: Forbid
  successfulJobsHistoryLimit: 3
  failedJobsHistoryLimit: 2
  jobTemplate:
    spec:
      backoffLimit: 2
      template:
        spec:
          restartPolicy: Never
          containers:
            - name: reconcile
              image: registry.example.invalid/retail/reconcile:3.1
              command: ["/app/reconcile", "--mode", "nightly"]
```

The cron expression is interpreted by the cluster's CronJob controller according to its configured time-zone behavior. Verify the intended local-time requirement against the Kubernetes version and cluster configuration. `Forbid` prevents overlapping Jobs created by this CronJob, but the application should still handle retries safely. The history limits retain a bounded number of completed child objects for diagnosis.

After applying, inspect the parent and child separately:

```bash
kubectl get cronjob inventory-reconcile -n batch
kubectl get jobs -n batch --sort-by=.metadata.creationTimestamp
kubectl describe job -n batch
kubectl logs job/inventory-reconcile-<suffix> -n batch
```

Use the actual Job name returned by the listing. Confirm its completion condition, examine logs, and verify the reconciliation output in the application data. If a Job is still active at the next run, determine whether the duration is expected before changing concurrency policy. If a sensor is absent, use node labels and Pod events to find the scheduling reason rather than changing the workload kind.

| Work pattern | Appropriate object | Key operational check |
|---|---|---|
| One bounded execution now | Job | Completion condition, retries, result validation |
| Repeated bounded execution | CronJob | Schedule, overlap policy, child Job history |
| Persistent service with selected count | Deployment | Ready replicas, rollout, Service endpoints |
| Node-local agent coverage | DaemonSet | Eligible node set, ready count, placement events |

A Deployment is not a batch scheduler. If its command exits, the controller typically tries to restore its desired Pod count, which can repeat work without a schedule. A DaemonSet is not a batch runner either: it places one copy on each eligible node, so a report could execute many times. The desired behavior must be represented by the correct parent resource.

```oca-lab
{
  "id": "ckad-1-2b-retail-reconcile-branch",
  "type": "branch",
  "title": "Triage the nightly inventory run",
  "prompt": "Use the controller state and node evidence to choose the next safe diagnostic step.",
  "start": "job-review",
  "nodes": {
    "job-review": {
      "prompt": "The `inventory-reconcile` CronJob created a Job at 02:15. Its Pod is Pending on a node labeled `batch=enabled` with taint `maintenance=reserved:NoSchedule`; no toleration is configured. What should the operator check before editing the workload?",
      "choices": [
        {
          "label": "Add a toleration for every `NoSchedule` taint so the job can run on any available node.",
          "verdict": "avoid",
          "outcome": "Placement scope is broadened without approval",
          "explain": "A broad toleration can place batch work on nodes deliberately reserved for maintenance or another workload class. The Pending state is evidence to investigate, not authority to expand the job's node access."
        },
        {
          "label": "Read the Pod scheduling events and compare the node's labels and taint with the job's approved placement requirements before changing anything.",
          "next": "job-result",
          "verdict": "best",
          "outcome": "The scheduling constraint is tied to the intended node policy",
          "explain": "The event identifies the immediate scheduling reason, while labels and taints show the configured boundary. Confirming the desired target population distinguishes a real configuration defect from a deliberately excluded maintenance node."
        }
      ]
    },
    "job-result": {
      "prompt": "The platform owner confirms that a different eligible batch node should run the job. The Job now completes, but the inventory count is unchanged. What should happen before closing the ticket?",
      "choices": [
        {
          "label": "Confirm the Job condition and logs, then validate the reconciliation result in the inventory system using the run identifier.",
          "verdict": "best",
          "outcome": "Controller completion and business effect are checked separately",
          "explain": "A Complete Job condition proves the container exited successfully according to Kubernetes. It does not prove that the expected records changed, so correlate the run with application output and the inventory data."
        },
        {
          "label": "Delete the completed Job because its status is Complete, then report that the inventory was reconciled.",
          "verdict": "avoid",
          "outcome": "The application result remains unverified and useful evidence is discarded",
          "explain": "Completion is not proof of the intended business result. Preserve the child Job long enough to inspect its logs and confirm the inventory state before cleanup."
        }
      ]
    }
  },
  "trademark": "Illustrative Kubernetes administration exercise. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with or endorsed by The Linux Foundation."
}
```

:::predict A scheduled `inventory-reconcile` Job is Pending; its Pod event says no nodes match because the only node with label `batch=enabled` carries `maintenance=reserved:NoSchedule`, and the Job has no toleration. What should be established before changing tolerations?
Confirm with the platform owner whether the reserved node is an approved target for this batch workload, using the Pod event, node labels, and maintenance policy as evidence. If it is intentionally excluded, preserve the boundary and find the intended eligible capacity. If the owner approves placement there, make only the required narrow toleration change and verify scheduling. A broad toleration based only on the Pending phase could send the job to nodes outside its approved scope.
:::

:::warning Common pitfalls
- **Leaving a finite command under a Deployment.** The Deployment seeks to restore replicas after exit. Move bounded work to a Job or CronJob.
- **Assuming `Forbid` guarantees exactly one execution.** It only affects overlapping Jobs created by that CronJob. Make writes idempotent and consider manual runs.
- **Changing the CronJob and expecting an active Job to change.** Existing children retain their own specifications. Inspect or stop the child through an explicit operational decision.
- **Treating all cluster nodes as DaemonSet targets.** Selectors and taints define eligible placement. Compare counts against that population.
- **Adding a toleration to clear a pending state without review.** A toleration can expand the security sensor's reach. Confirm that the node class is approved.
- **Checking object status but not business output.** A completed Job may still produce an incomplete reconciliation. Validate the output independently.
:::

:::exam-lens Exam focus
- Choose Job versus CronJob based on one-time or recurring bounded execution.
- Interpret concurrency policy without assuming application-level exactly-once semantics.
- Select DaemonSet when one Pod should track each eligible node.
- Diagnose absent DaemonSet Pods through labels, taints, tolerations, capacity, and events.
- Distinguish future CronJob template changes from already-created Jobs.
:::

## Summary

- Jobs run finite work and report completion through Job status.
- CronJobs create Jobs from a schedule and template.
- Concurrency policy controls overlap among scheduled child Jobs, not every possible duplicate.
- DaemonSets follow eligible nodes, not a fixed replica target.
- Verify scheduling and controller state, then validate the workload's actual result.
