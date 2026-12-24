---
id: cka-l-5.5
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.5]
lang: en
title: "Troubleshooting Services and networking paths"
summary: "Debug Service failures through DNS, endpoints, selectors, ports, and kube-proxy layers systematically."
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-service/
    title: "Debug Services (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Does the Service have any EndpointSlices?", "Does the Service work by IP?"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/service/
    title: "Service (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["targetPort", "EndpointSlices"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/endpoint-slices/
    title: "EndpointSlices (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["publishNotReadyAddresses", "serving"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A Service name resolves but the application will not answer
The reports API responds to its local readiness probe. Consumers in another namespace receive connection failures after a Service manifest update. A previous release changed the container's named port. Identify whether the failing path is name resolution, backend selection, backend connectivity, or forwarding through the Service.
:::

## Reproduce the problem from the affected client

Record the client Pod, namespace, node, Service hostname, protocol, and requested port. Use the same caller first. An administrator's laptop may use different DNS or have no route to a cluster address. Even a ready diagnostic Pod in a different namespace can have different NetworkPolicy treatment. Run read-only checks from an approved client whose identity and traffic path match the incident. Gather the Service object as seen in the API to confirm the published port and address. The [Debug Services walkthrough](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-service/) uses the `hostnames` Service to demonstrate the same investigation.

```bash
kubectl -n reports get service reports-api -o yaml
kubectl -n clients exec report-client -- nslookup reports-api.reports.svc.cluster.local
```

This example assumes the cluster domain is `cluster.local` and the client image already includes `nslookup`. Get the actual cluster DNS suffix from your configuration or the client's resolver settings. Compare the returned address with the expected Service address. A DNS response for an ordinary ClusterIP Service establishes that a name resolves. Backend readiness and the application's response still require separate observations.

If the short name fails but a fully qualified name works, check the namespace and search list before changing CoreDNS. In the example the client is in `clients` and the Service is in `reports`. Testing an unqualified name from both namespaces can select different Services or return different results. If neither name works, test a known internal DNS name from the same client and review the DNS path.

## Follow selection into the EndpointSlices

The Service's selector controls which Pods the EndpointSlice controller considers for that Service. Use the live selector rather than assuming it repeated the Deployment's name. Review the EndpointSlices together. Multiple slices can represent large Services, different address families, or distinct resolved target ports. The [upstream walkthrough's slice query](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-service/#does-the-service-have-any-endpointslices) filters by the Service name label. The example changes only the namespace, Service name and workload labels for the incident.

```bash
kubectl -n reports get pods -l app=reports-api -o wide --show-labels
kubectl -n reports get endpointslices -l kubernetes.io/service-name=reports-api
kubectl -n reports get endpointslices -l kubernetes.io/service-name=reports-api -o yaml
```

The first query assumes the live Service selects `app=reports-api`; use the recorded selector if it differs. A Pod can appear in the API and pass checks for its own controller without matching the Service. If slices exist but contain no eligible backend, compare matched Pods, readiness, and port resolution. The [EndpointSlices reference](https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/endpoint-slices/#conditions) documents separate readiness, serving, and termination information. Check conditions on the specific backend rather than treating every published address as equally available. Services configured to publish unready addresses have different readiness behavior for published endpoints.

When `targetPort` is a string, compare it with the container port names on the selected Pods and the resolved slice ports. A matching name can resolve to different numbers on different Pod versions during a rollout. Check which numbers the applications actually listen on and whether the corresponding slices carry them. When `targetPort` is numeric, compare that number with the listening socket and protocol. A readiness test on a different port can succeed even though the traffic socket is wrong.

:::predict The Service exposes port 80. The selected backend reports port 8080. Which port belongs in the direct Pod IP check?
Use the Pod IP with port `8080`. A direct Pod IP check contacts the application listener. Port `80` belongs to the Service path, where Kubernetes forwards requests to the selected backend.
:::

## Use the same request to compare backend and Service paths

The upstream example probes a Service by its front door port and its individual backends by the backend port. The following records the comparable requests from an authorized client. Replace the illustrative Pod and Service addresses with actual values returned in your scoped test. Use a harmless application health route and a client image that includes curl.

```bash
kubectl -n clients exec report-client -- curl --max-time 4 -fsS http://10.244.2.17:8080/health
kubectl -n clients exec report-client -- curl --max-time 4 -fsS http://10.96.14.20:80/health
kubectl -n clients exec report-client -- curl --max-time 4 -fsS http://reports-api.reports.svc.cluster.local:80/health
```

| Result from the same client | Evidence to collect next |
|---|---|
| DNS fails while Service IP succeeds | Client resolver, DNS Service, DNS reachability and namespace search |
| An eligible backend fails at its resolved port | Application listening address, port and protocol, and authorized Pod network path |
| Backend IP succeeds while Service IP fails | Service port, slices, traffic policy, client node and the actual Service implementation |
| Internal path succeeds while an external path fails | External listener, health checks, and path to the cluster entry point |

A direct Pod request changes the destination address and uses a different port when the Service remaps it. NetworkPolicy and implementation-specific translation can therefore make the results differ. Test with the same application path and account for any Service-specific TLS or virtual host requirements when choosing the protocol. Avoid drawing a cluster-wide conclusion from one Pod. Compare the specific failed backend and an expected healthy backend if the failure is intermittent.

Record whether the request timed out, failed to connect, or returned an application status with details. A valid HTTP response establishes that the request reached an HTTP listener. A 404 may point to a wrong health path or virtual host, and a 503 may come from the backend or a proxy. Use the response and server-side request evidence to identify which component answered. Curl's `-f` flag treats HTTP errors as failures, so record the actual status separately when that distinction is material. If the approved health endpoint performs no authentication, it only verifies that health path. Follow it with the original operation using the expected account and request settings.

In a rolling deployment, note whether a sample taken before a replica transition corresponds to the same EndpointSlice membership as a later request. A successful response from one backend cannot establish that every eligible backend listens on the mapped port. Test each affected version if both are still serving.

## Bound a forwarding diagnosis and verify the repair

Only after checking Service and slice state should you examine its forwarding implementation. The upstream guide also covers clusters that use kube-proxy. Some installations implement Service forwarding through another component, so use the implementation identified in the cluster configuration. If failures occur from one node, verify the client placement and repeat a permitted check from another node with comparable identity, DNS, policy and workload. Check local traffic policies before treating location-dependent routing as unintended. Use component status and logs for the scoped comparison.

If the rollout introduced a Service port error, repair the intended configuration through the source manifest. Confirm that the admitted Service and all relevant EndpointSlices now agree with the listening ports. Then repeat the exact failing request from the original client with the original Service name. Check more than one eligible replica when the issue appeared during traffic distribution. A resolved name or ready Pod alone cannot close a failed application request.

:::exam-lens Distinguish the Service port from the backend port
Read the live Service and the slices. Test the backend and Service separately from the affected client so the observed failure points to the correct part of the path.
:::
