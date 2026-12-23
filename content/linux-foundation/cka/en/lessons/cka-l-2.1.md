---
id: cka-l-2.1
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.1]
lang: en
title: "Deployments and rolling updates"
summary: "Create Deployments, understand ReplicaSet management, and perform rolling updates with controlled availability."
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/workloads/controllers/deployment/
    title: "Deployments (Kubernetes)"
    checked: 2026-12-23
    expect: ["Create a Deployment to rollout a ReplicaSet"]
  - url: https://kubernetes.io/docs/tasks/debug/debug-cluster/
    title: "Debugging Clusters (Kubernetes)"
    checked: 2026-12-23
    expect: ["Debugging"]
  - url: https://kubernetes.io/docs/reference/kubectl/generated/kubectl_rollout/kubectl_rollout_status/
    title: "kubectl rollout status command reference"
    checked: 2026-12-23
    expect: ["--revision", "--timeout", "--watch"]
  - url: https://kubernetes.io/docs/concepts/configuration/liveness-readiness-startup-probes/
    title: "Liveness, Readiness, and Startup Probes (Kubernetes)"
    checked: 2026-12-23
    expect: ["readiness probe", "endpointslice"]
  - url: https://hub.docker.com/_/nginx
    title: "NGINX Docker Official Image"
    checked: 2026-12-23
    expect: ["official build of nginx", "stable-alpine"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Release ticket: the new web Pods never become ready
A team serves a small internal site with three replicas in the `stage` namespace. The latest image fails to start and the pipeline marks the release complete as soon as the API accepts it. The on-call administrator needs to identify the failing revision while preserving the original ready replicas. The change ticket requires evidence from the Deployment, its ReplicaSets, and the affected Pod.
:::

## Follow ownership from the Deployment to the Pods

A Deployment declares a desired replica count, a Pod template, and a selector. Its controller manages ReplicaSets, which in turn manage Pods. A Pod that disappears is replaced by its ReplicaSet. When a change modifies the Pod template, the Deployment controller uses a ReplicaSet for that template and manages the transition from the old replicas. For example, `kubectl set image` updates a container image in the Pod template and starts a rollout. `kubectl scale` changes the desired replica count without changing the Pod template, so the scale operation by itself does not create a new rollout revision.

For an `apps/v1` Deployment, the selector must match the Pod template labels. Choose a stable label that identifies this workload and keep it consistent across versions. Do not select Pods owned by another controller. Use commands in the intended namespace even if the Deployment name also exists in another environment. Before changing the image, confirm which namespace and kubeconfig context are active and read the Deployment's current image and readiness.

## Set rollout limits and make readiness observable

The Kubernetes [Deployment documentation for v1.37](https://v1-37.docs.kubernetes.io/docs/concepts/workloads/controllers/deployment/) uses an NGINX Deployment to show how the controller creates a ReplicaSet and performs a rolling update. This adaptation uses the NGINX official image's `stable-alpine` tag for a disposable cluster, three replicas, explicit rollout limits, and an HTTP readiness check. Use a fixed, approved image digest for a real deployment so the tag cannot change between environments.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: rollout-demo
  namespace: stage
spec:
  replicas: 3
  minReadySeconds: 5
  progressDeadlineSeconds: 120
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0
  selector:
    matchLabels:
      app: rollout-demo
  template:
    metadata:
      labels:
        app: rollout-demo
    spec:
      containers:
        - name: web
          image: nginx:stable-alpine
          ports:
            - containerPort: 80
          readinessProbe:
            httpGet:
              path: /
              port: 80
            periodSeconds: 5
```

Apply the example only to an authorized sandbox where the `stage` namespace already exists. The manifest creates a Deployment. It does not expose a Service outside the cluster. In this example, `maxSurge: 1` allows the controller to ask for a fourth replica during a rollout, and `maxUnavailable: 0` prevents the rollout from intentionally reducing the available count below three. This needs spare scheduling capacity. There can also be terminating Pods that still consume resources while their shutdown completes. A node failure, a bad readiness check, or a routing problem can still cause service disruption. Use an application-level check to verify actual availability.

| Setting | What the operator controls | Effect in this example |
|---|---|---|
| `maxSurge` | Extra replicas requested during a rolling update | The new ReplicaSet can start one replacement while three old replicas are available |
| `maxUnavailable` | How far the rollout can reduce available replicas | No reduction is permitted while replacing old replicas |
| `minReadySeconds` | How long a Pod must stay ready before counting as available | A Pod must stay ready for five seconds |
| `progressDeadlineSeconds` | When the controller should report that rollout progress has stalled | The Deployment reports `ProgressDeadlineExceeded` if it stops progressing for the configured interval |

When you use percentages, Kubernetes rounds `maxSurge` up and `maxUnavailable` down. The defaults are both 25 percent. For three desired replicas, 25 percent rounds to one surge replica and zero unavailable replicas. Integer settings stay fixed when the replica count changes. Use `Recreate` when the workload cannot tolerate old and new Pod versions running together and the service can tolerate planned interruption. Let the application's compatibility and capacity determine which strategy belongs in the change ticket.

## Diagnose a blocked rollout from evidence

The [upstream rollout example](https://v1-37.docs.kubernetes.io/docs/concepts/workloads/controllers/deployment/#failed-deployment) shows a rollout that stalls after selecting an image tag the cluster cannot pull. This browser lab uses the same diagnostic sequence on `rollout-demo` and returns simulated output. It does not contact a cluster or change resources. Start by checking status, distinguish the old and new ReplicaSets, then use the Pod's events to tell an image problem from a failed readiness probe.

```oca-lab
{
  "id": "cka-l-2-1-rollout-evidence",
  "type": "terminal",
  "title": "Diagnose an image rollout in the stage namespace",
  "prompt": "Check rollout status, list the matching ReplicaSets, and inspect the failing Pod. Use the stage namespace for all three commands.",
  "trademark": "Browser simulation based on Kubernetes documentation. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with The Linux Foundation.",
  "promptText": "stage-admin$",
  "hostTitle": "Kubernetes rollout lab",
  "envBadge": "kubectl v1.37 simulation",
  "welcome": "Simulated stage namespace. The rollout-demo Deployment has three original ready replicas and one new Pod that cannot pull its image. Use Hint for the exact commands supported by this exercise.",
  "helpText": "This console supports the stage namespace rollout status, get rs, and describe pod commands shown in the task hints.",
  "commands": {
    "kubectl -n stage rollout status deployment/rollout-demo --timeout=10s": "Waiting for deployment \"rollout-demo\" rollout to finish: 1 out of 3 new replicas have been updated...\nerror: timed out waiting for the condition",
    "kubectl -n stage get rs -l app=rollout-demo": "NAME                      DESIRED   CURRENT   READY   AGE\nrollout-demo-67d56f9bdc   3         3         3       22m\nrollout-demo-bf85b58fd    1         1         0       58s",
    "kubectl -n stage describe pod rollout-demo-bf85b58fd-cm4lg": "Name: rollout-demo-bf85b58fd-cm4lg\nNamespace: stage\nControlled By: ReplicaSet/rollout-demo-bf85b58fd\nContainers:\n  web:\n    Image: nginx:invalid-training-tag\n    State: Waiting\n      Reason: ImagePullBackOff\nEvents:\n  Warning  Failed   kubelet  Error: ErrImagePull\n  Normal   BackOff  kubelet  Back-off pulling image \"nginx:invalid-training-tag\""
  },
  "tasks": [
    {
      "id": "watch",
      "prompt": "Check rollout status for the stage Deployment with a ten-second client timeout.",
      "hint": "kubectl -n stage rollout status deployment/rollout-demo --timeout=10s",
      "accept": ["^kubectl -n stage rollout status deployment/rollout-demo --timeout=10s$"],
      "success": "The watch ended before the Deployment completed. The old Pods can still be healthy."
    },
    {
      "id": "replicasets",
      "prompt": "List ReplicaSets with the app=rollout-demo label in stage.",
      "hint": "kubectl -n stage get rs -l app=rollout-demo",
      "accept": ["^kubectl -n stage get rs -l app=rollout-demo$"],
      "success": "The old ReplicaSet has three ready Pods. The new ReplicaSet has one Pod and no ready Pods."
    },
    {
      "id": "pod-events",
      "prompt": "Describe the new Pod rollout-demo-bf85b58fd-cm4lg in stage.",
      "hint": "kubectl -n stage describe pod rollout-demo-bf85b58fd-cm4lg",
      "accept": ["^kubectl -n stage describe pod rollout-demo-bf85b58fd-cm4lg$"],
      "success": "The Pod is waiting on the image pull. Check the image tag and registry access before editing the readiness probe."
    }
  ]
}
```

In the console, `kubectl rollout status --timeout=10s` bounds the client's watch. It does not set the Deployment's progress deadline or undo the update. A Deployment that reaches its progress deadline reports a status condition for the release system to act on. Kubernetes continues reconciling; the Deployment controller does not automatically roll back to the old revision. Check the latest Deployment condition and the Pod events before choosing whether to correct the image or roll back.

Check the actual Pod state. An `ImagePullBackOff` Pod has not pulled the image successfully, so altering the HTTP readiness probe will not help. A running Pod that stays unready points to a different layer: inspect the probe path and port, application logs, and the response to the health check. `kubectl describe` can show evidence from the kubelet while `kubectl rollout status` summarizes the Deployment. Compare both before choosing a change.

:::predict A Deployment has three desired replicas. The old ReplicaSet still has three ready Pods, and the new ReplicaSet has one Pod in `ImagePullBackOff`. With `maxUnavailable: 0`, why does the rollout stop advancing?
The new Pod cannot become available. Reducing the old ReplicaSet at this point would lower the available count below three, so the rolling update does not intentionally remove an old ready Pod for that replacement.
:::

## Verify recovery and record the correct revision

After correcting the image in the intended namespace, watch the new rollout until it completes. Read current state again and check that all three replicas are updated and available. Inspect the active ReplicaSet and confirm it owns the expected Pods. If the Deployment is behind a Service, verify the Service's EndpointSlices and make an application-level request through the real path. A Deployment can be available while the Service selector is wrong. Record the image, revision and verification results alongside the update command.

For a completed sandbox test, use the same label selector as the Deployment to see which Pods back the new ReplicaSet. Use `kubectl rollout history` to confirm that the image correction created a new revision. History is evidence of the template change. Rollout status and the Deployment's current replica counts show whether that revision has finished replacing Pods. When another operator can deploy concurrently, the status command normally follows the latest revision. Use `--revision` when the ticket requires observation of a specific release. The watch reports an error if another rollout supersedes that revision.

```bash
kubectl -n stage rollout history deployment/rollout-demo
kubectl -n stage rollout status deployment/rollout-demo --timeout=2m
kubectl -n stage get deployment rollout-demo
kubectl -n stage get pods -l app=rollout-demo
```

A successful status followed by a failing request is a reason to check the Service and application. Avoid reporting a service recovery based only on the replica count. Record which request you made and from which network location so another operator can reproduce it.

:::exam-lens Distinguish the kind of operation from its evidence
A Pod template change starts a rollout. Scaling changes the desired count. When an exam task combines both, apply the requested changes and verify the image, replica counts, readiness, and namespace from live reads. Identify the owner before editing a managed Pod directly.
:::
