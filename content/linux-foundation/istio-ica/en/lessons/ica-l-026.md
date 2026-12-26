---
id: ica-l-026
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-troubleshooting-1
lang: en
title: Diagnosing Istio configuration before changing the mesh
summary: Diagnosing Istio configuration before changing the mesh. Use a staged diagnostic
  path to validate intent and prove runtime behavior.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/ops/diagnostic-tools/istioctl-analyze/
  title: Diagnose your Configuration with Istioctl Analyze
  checked: '2026-12-13'
  expect:
  - istioctl analyze is a diagnostic tool
  - It can run against a live cluster or a set of local configuration files
- url: https://istio.io/latest/docs/ops/diagnostic-tools/proxy-cmd/
  title: Debugging Envoy and Istiod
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
A healthcare analytics team reports that one service route returns an unexpected response after a configuration release. Other namespaces remain healthy, and the control plane is running. The on-call engineer needs to determine whether the manifest is invalid, references a missing service, or was accepted but not delivered to the affected proxy before making another change.
:::

## What you need to know

### Separate validation from runtime delivery

Istio configuration troubleshooting works best as a sequence of evidence checks. First determine whether the resource is syntactically valid and accepted. Then check whether its references make sense in the cluster. Finally check whether the relevant proxy received and loaded the expected configuration. These are different failure stages. A successful Kubernetes apply only proves that the API server accepted the object under its admission rules. It does not prove that the intended route is active in Envoy or that the destination is reachable.

Use a client version of `istioctl` close to the installed control plane version. The diagnostic documentation recommends matching versions to avoid unexpected behavior. For a local manifest set, `istioctl analyze --use-kube=false` can identify analyzer findings without consulting cluster state. For a live mesh, `istioctl analyze --all-namespaces` checks current resources and can report potential problems. When combining local files and a live cluster, ensure the local set and the selected namespaces reflect the change being reviewed.

Analyzer messages are leads, not a substitute for understanding the intended design. A missing destination service or a host that does not match the route may indicate a real defect. A warning can also reflect an intentional staged rollout. Read the resource names and namespaces in the message, compare them with the change request, and correct the source manifest rather than adding unrelated resources to silence a warning.

### Inspect proxy synchronization

`istioctl proxy-status` provides a mesh-wide view of proxies and their configuration synchronization with Istiod. A proxy absent from the output is not currently connected to an Istiod instance and will not receive configuration. `SYNCED` means Envoy acknowledged the last configuration sent. `STALE` means Istiod sent an update but has not received an acknowledgement; investigate connectivity between Envoy and Istiod or a control-plane problem. `NOT SENT` can mean Istiod has nothing to send, so interpret it with the requested resource and proxy state.

Do not infer that every `STALE` proxy explains every user symptom. Identify the affected workload pod and compare its row with a healthy peer. If only one proxy is stale, investigate that pod's connectivity, lifecycle, and proxy logs. If many proxies across namespaces are stale or absent, broaden the check to Istiod health and network reachability. This comparison avoids restarting the entire mesh when the failure is localized.

### Inspect the configuration Envoy loaded

After identifying a proxy, `istioctl proxy-config` can inspect Envoy's clusters, listeners, routes, and endpoints. These views answer different questions. A missing cluster may point to a destination or policy discovery problem. A listener or route mismatch may point to host, port, gateway, or VirtualService configuration. An endpoint list that lacks ready destinations shifts attention toward Kubernetes service selectors and endpoint readiness.

The proxy's configuration is the runtime evidence. Compare it with the intended resources and with a working proxy for the same service. Avoid editing generated Envoy configuration directly. Fix the Istio or Kubernetes resource that should produce it, then confirm that the proxy becomes synchronized and its runtime view changes as expected.

### Work from narrow to broad

Start with the exact request, timestamp, hostname, client, and affected pod. Reproduce from a known client when safe. Check resource status and analyzer output before restarting components. Then inspect synchronization and proxy configuration. Review logs only after you know which component and time window matter. This ordering reduces noise and preserves evidence that may disappear when a pod restarts.

| Observation | Likely next check | What it establishes |
|---|---|---|
| Analyzer reports missing host or service | Inspect route hosts, namespace, and Service existence | Whether declared references align with cluster resources |
| Affected proxy absent from proxy-status | Check pod and control-plane connectivity | Whether the proxy is connected to Istiod |
| Proxy is `STALE` | Compare with peer proxies and inspect connectivity | Whether an update was not acknowledged |
| Proxy is `SYNCED`, route still wrong | Inspect proxy-config routes, clusters, endpoints | What Envoy actually loaded |

## How it works in practice

The engineer identifies `reports-v2-7d9c.default` as the affected pod and captures the release time. First, they analyze the live configuration, then check whether the proxy is connected and synchronized. They use read-only commands before attempting a restart or rollback.

```sh
istioctl version
istioctl analyze --all-namespaces
istioctl proxy-status
istioctl proxy-status reports-v2-7d9c.default
```

If the route manifest is available in the release directory, the engineer also checks it offline. This catches structural issues without applying it.

```sh
istioctl analyze --use-kube=false ./networking/
kubectl get virtualservice,destinationrule,service -n default
kubectl describe pod reports-v2-7d9c -n default
```

Suppose the affected proxy is `SYNCED`, but its route table lacks the new URI prefix. The engineer inspects the route configuration for that pod and checks the VirtualService host and gateway references. If the route is present but no upstream endpoints exist, they check the Service selector and EndpointSlices instead. Each check narrows the cause to a layer that can be corrected by its owner.

```sh
istioctl proxy-config routes reports-v2-7d9c -n default
istioctl proxy-config clusters reports-v2-7d9c -n default
istioctl proxy-config endpoints reports-v2-7d9c -n default
kubectl get endpointslices -n default
```

Command output varies with Istio release and resource types. Use the command's help output when a flag differs in the installed version. Preserve the output with the incident timestamp and pod identity, but remove sensitive request data before sharing it. A route dump can reveal internal host names, so keep it within the operational access boundary.

Once the source defect is corrected, rerun analysis and apply through the normal change process. Recheck `proxy-status` for the target workload and inspect the specific route or endpoint view that was wrong. Then send a controlled request and confirm the intended response. Close the ticket with the root cause and evidence, not merely a record that a pod restart cleared the symptom.

:::warning Common pitfalls
- **Treating successful apply as runtime proof.** Check analyzer output and the proxy's loaded configuration.
- **Using an outdated istioctl binary.** Match its version to the control plane when diagnosing current behavior.
- **Restarting before collecting evidence.** A restart can erase useful timing and proxy state clues.
- **Reading only aggregate status.** Compare the affected pod with a healthy peer for the same workload.
- **Confusing route presence with endpoint health.** Inspect routes, clusters, and endpoints as separate layers.
- **Fixing generated Envoy state by hand.** Correct the source resource and allow Istiod to distribute it.
:::

:::exam-lens Exam focus
- Choose the right diagnostic tool for local manifest analysis versus live cluster analysis.
- Interpret absent, `SYNCED`, `STALE`, and `NOT SENT` proxy status carefully.
- Select proxy configuration views that distinguish route, cluster, and endpoint causes.
- Follow a narrow evidence path before changing or restarting components.
:::

:::predict A route change was applied at 10:12. Live analysis at 10:14 reports no finding; the VirtualService generation is 18. The affected proxy is SYNCED but its route table still names subset v1, while a healthy peer names v2. The Kubernetes object contains v2 and the destination has matching endpoints. Is validation, delivery, or route intent the strongest explanation, and which observation resolves the disagreement?
The proxy installed view is the unresolved stage. Analysis and the stored object support valid desired state, and matching destination endpoints weaken the missing-subset explanation. SYNCED reports acknowledgement of delivered configuration, not that the intended route is correct or freshly inspected. Compare the exact route on the affected proxy with its peer, check timestamps and the proxy status details, then examine whether the inspected pod is the one handling the failing request. This avoids changing a valid resource based on an unverified proxy identity.
:::

## Summary

- Configuration acceptance, proxy synchronization, and application reachability are separate checks.
- `istioctl analyze` can examine local resources, live resources, or both.
- `proxy-status` identifies proxies that are missing, synchronized, or stale.
- `proxy-config` shows the Envoy view needed to diagnose routes, clusters, and endpoints.
- Preserve evidence, correct source configuration, and verify the specific runtime effect.
