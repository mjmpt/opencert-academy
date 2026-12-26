---
id: ica-l-027
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-troubleshooting-2
lang: en
title: Trace control-plane configuration from source to proxy
summary: Diagnose whether Istiod is healthy, whether it accepted mesh resources, and
  whether proxies received the intended configuration.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/ops/diagnostic-tools/istioctl-analyze/
  title: Diagnose your Configuration with Istioctl Analyze (Istio)
  checked: '2026-12-13'
  expect:
  - istioctl analyze
- url: https://istio.io/latest/docs/ops/diagnostic-tools/proxy-cmd/
  title: Debugging Envoy and Istiod (Istio)
  checked: '2026-12-13'
  expect:
  - SYNCED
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
A regional payments company reports that a new `VirtualService` rule is absent from requests in production. The Kubernetes resource exists, but one replica still routes to the previous subset after a change window. The platform operator must determine whether the manifest is invalid, Istiod has not distributed an update, or the affected proxy has a separate connection problem.
:::

## What you need to know

### The control plane's job

Istiod watches Kubernetes resources and mesh configuration, validates and translates relevant configuration, then distributes proxy configuration to connected data-plane proxies. A healthy Kubernetes API object does not prove that every proxy has accepted the current configuration. Likewise, a proxy that is connected to Istiod can still receive a configuration that does not express the operator's intent. Troubleshooting therefore separates source configuration, control-plane analysis, delivery status, and the proxy's installed view.

Start with the exact object, namespace, labels, and generation involved in the incident. Confirm that the resource is in the namespace you expect and that its host and selectors refer to actual services or gateway workloads. Inspect recent rollout events and the Istiod pods before changing anything. A control-plane restart can hide symptoms without correcting an invalid host, selector, or reference. Preserve the observed state and timestamps so the next check can be compared with the first.

### Analyze configuration before tracing delivery

`istioctl analyze` runs analyzers against a live cluster, local YAML files, or a combination. It can identify issues such as a gateway selector that matches no workload or a routing resource that refers to a host not found in the mesh. Running analysis on a live cluster gives the analyzer access to relevant current resources. Local-only analysis is useful before a deployment, but the supplied file set is expected to be self-contained. A clean local result cannot prove that cluster dependencies exist.

Analyzer messages are evidence, not a complete proof of runtime behavior. The analyzer can only reason about conditions it knows how to check and resources it can read. A warning about an unmatched host deserves investigation even if a request happens to succeed through another route. Conversely, an analyzer may not detect an application protocol or external network issue. Fix a reported configuration error at its source, rerun analysis, and then inspect the affected proxy.

### Check synchronization and scope

`istioctl proxy-status` provides a mesh-wide view of proxy synchronization with Istiod. Use it to identify proxies that are stale, disconnected, or otherwise not in the expected synchronized state. A single stale row narrows the problem to a workload or its connection. If many proxies are stale at once, investigate the control plane, connectivity, or a broad distribution event before editing each workload. Compare the proxy name and namespace with the exact deployment replica handling the failing request.

The `SYNCED` indication means a proxy has acknowledged the configuration version delivered by Istiod. It does not certify that the configuration is correct for the incident. A synchronized proxy can have no matching route because the intended resource selected a different gateway or service. Synchronization is a delivery signal. Configuration correctness still requires inspecting the relevant resource and the proxy's generated state.

### Control-plane health and logs

Check the Istiod deployment, pod readiness, recent restarts, and logs in the time window when the change was applied. A Kubernetes readiness check answers whether the pod passes its configured probe. It does not tell you whether a particular proxy accepted every resource. Correlate timestamps from the change, analyzer output, proxy status, and Istiod logs. Filter narrowly by the affected proxy or resource when possible; broad logs can obscure the sequence of events.

Use a client and `istioctl` version compatible with the mesh release when managing or diagnosing a production control plane. The example below assumes a client compatible with Istio v1.26. A newer analyzer can sometimes provide useful backward-compatible feedback, but mixing tool versions casually can produce confusing results. Record the binary version in the incident notes and avoid installing a different control plane merely to run a diagnostic.

## How it works in practice

A service team changes the `reviews` route in namespace `shop`. First confirm the namespace and run analysis against the live cluster:

```sh
kubectl get virtualservice reviews -n shop -o yaml
istioctl analyze --namespace shop
istioctl proxy-status
```

Suppose analysis reports no issue for the namespace, and `proxy-status` shows one `reviews-v2` sidecar as stale while its peers are synchronized. Check the proxy's pod age and recent events. Verify it can reach Istiod and that its sidecar is connected. Avoid restarting every Istiod replica: the other proxies have already received the change, so a mesh-wide restart would increase impact without explaining the one stale connection.

If the proxy is synchronized, inspect the configuration resource's selector, host, and namespace scope. Confirm that the intended gateway or service actually matches. Then inspect the relevant proxy configuration in the companion data-plane workflow. If analysis finds a reference error, repair the manifest, apply it through the normal change process, and rerun both checks. Save command output with timestamps before and after the correction. This creates a useful record of whether the problem was acceptance, delivery, or an incorrect desired configuration.

For a proposed manifest that is not yet applied, analyze both the file and live state:

```sh
istioctl analyze ./manifests/shop-routing.yaml
```

The command combines the supplied resources with live cluster context unless local-only mode is selected. If the bundle is designed to be self-contained, use `--use-kube=false`; do not interpret a missing dependency warning from a partial file set as a cluster defect. Include the resources that the local set references, or analyze it against a representative cluster.

### Diagnostic signal comparison

| Signal | What it answers | What it does not prove |
|---|---|---|
| `istioctl analyze` | Are known configuration relationships problematic? | That all runtime requests will succeed |
| `istioctl proxy-status` | Did a proxy synchronize with Istiod? | That the received route is the intended route |
| Istiod pod readiness and logs | Is the control-plane process ready, and what did it report? | That every data-plane proxy accepted a specific update |
| Kubernetes object inspection | What desired resource is stored in the API? | That Istiod translated and delivered it |

```oca-lab
{
  "id": "ica-l-027-proxy-sync-branch",
  "type": "branch",
  "title": "Trace a stale proxy safely",
  "prompt": "Use the saved generation and proxy evidence to isolate a control-plane delivery issue.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Generation 18 is stored, analysis is clean, two proxies are SYNCED on v2, and one proxy is STALE on v1.",
      "choices": [
        {
          "label": "Change the VirtualService back to v1 so all replicas appear consistent.",
          "verdict": "avoid",
          "outcome": "Two synchronized proxies lose the intended route.",
          "explain": "Rolling back the shared route hides the single stale proxy. Compare its connection and effective config first."
        },
        {
          "label": "Capture status details and compare the stale pod route and control-plane connection evidence with a synchronized peer.",
          "verdict": "best",
          "outcome": "The divergence is localized to one proxy.",
          "explain": "Changing desired routing to accommodate one stale instance reverses the reviewed intent for healthy peers. Peer comparison tests delivery while preserving the approved resource.",
          "next": "recheck"
        }
      ]
    },
    "recheck": {
      "prompt": "The stale pod reconnects and now shows v2. What closes the incident?",
      "choices": [
        {
          "label": "Repeat proxy-status and proxy-config on that pod, send a controlled request, and attach timestamped before and after evidence.",
          "verdict": "best",
          "outcome": "The affected proxy converged and the request path is verified.",
          "explain": "The specific proxy and request are now verified. A mesh-wide restart adds impact without evidence of a shared control-plane fault."
        },
        {
          "label": "Restart every Istiod pod to prove the control plane is healthy.",
          "verdict": "avoid",
          "outcome": "Every proxy must reconnect unnecessarily.",
          "explain": "The affected pod has already reconnected. Verify its v2 route with a request before considering any wider intervention."
        }
      ]
    }
  },
  "trademark": "Istio is a trademark of the Linux Foundation. OpenCert Academy is not affiliated with or endorsed by the Linux Foundation."
}
```

:::warning Common pitfalls
- **Treating a stored resource as active configuration.** Confirm analysis and proxy synchronization after applying it.
- **Restarting Istiod before collecting evidence.** Capture status and logs first so the original failure remains diagnosable.
- **Reading `SYNCED` as proof of correct routing.** Inspect the selected host, gateway, and generated proxy route too.
- **Running local-only analysis on an incomplete bundle.** Include referenced resources or analyze against a live cluster.
- **Using a client from an unrelated release.** Record the version and use a release-appropriate diagnostic binary.
:::

:::exam-lens Exam focus
- Distinguish Kubernetes desired resources from configuration distributed to proxies.
- Choose `istioctl analyze` for known configuration validation issues.
- Use `istioctl proxy-status` to locate proxy synchronization problems.
- Correlate Istiod health and logs with the affected namespace and change time.
:::

:::predict Generation 18 is stored and live istioctl analyze reports no findings. Two shop proxies are SYNCED and route to subset v2. Proxy shop/reviews-6c8d9f-7m2kq is STALE and still routes to v1; other replicas serve requests normally. Which failure stage is supported, and what should be compared before editing the VirtualService or restarting Istiod?
The evidence points to delivery or acknowledgement for one stale proxy, not a general validation failure. The stored generation and clean analysis establish desired state and known checks, while the old installed route shows data-plane divergence. Compare that pod identity, proxy status details, its route against a healthy peer, and its control-plane connection and Istiod logs. Preserve timestamps. Do not change the valid route or restart every Istiod replica until the isolated delivery cause is understood.
:::

## Summary

- Istiod translates mesh resources and distributes configuration to proxies.
- `istioctl analyze` checks known configuration relationships against files, a cluster, or both.
- `istioctl proxy-status` identifies proxies whose synchronization needs attention.
- A synchronized proxy may still have the wrong route, so inspect its installed configuration.
- Gather time-correlated evidence before restarting components or changing resources.
