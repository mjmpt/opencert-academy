---
id: cka-l-3.6
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.6]
lang: en
title: "CoreDNS: cluster name resolution service"
summary: "Operate CoreDNS, inspect its configuration, and debug Service DNS resolution failures."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/services-networking/service/
    title: "Service (Kubernetes)"
    checked: 2026-12-23
    expect: ["Service abstraction enables this decoupling"]
  - url: https://kubernetes.io/docs/concepts/cluster-administration/networking/
    title: "Cluster Networking (Kubernetes)"
    checked: 2026-12-23
    expect: ["networking"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incident ticket: Service DNS lookups fail cluster-wide after a Corefile edit
Following a maintenance change to add a custom internal forwarding domain, application Pods across multiple namespaces suddenly fail to resolve Service names such as `api.payments.svc.cluster.local`. Monitoring shows the `coredns` Pods in `kube-system` are restarting repeatedly in `CrashLoopBackOff`. You need to diagnose the outage from client lookup down to the `coredns` ConfigMap, fix the syntax error in the Corefile, and verify both cluster Service resolution and external name forwarding.
:::

## How CoreDNS provides cluster service discovery

Kubernetes runs **CoreDNS** as a Deployment in the `kube-system` namespace (usually two or more replicas for redundancy), fronted by a ClusterIP Service named `kube-dns`. On every node, the `kubelet` injects that ClusterIP address (along with search domains and options) into each Pod's `/etc/resolv.conf` unless the Pod explicitly overrides `dnsPolicy`.

By default, a Pod running in namespace `payments` receives search entries resembling:

```text
nameserver 10.96.0.10
search payments.svc.cluster.local svc.cluster.local cluster.local
options ndots:5
```

Because `ndots:5` is set by default, any queried hostname containing fewer than five dots is first expanded through each search domain in order before querying it as an absolute external domain. That is why short names like `api` resolve to `api.payments.svc.cluster.local` inside the same namespace, while cross-namespace queries can use `api.payments` or the full FQDN `api.payments.svc.cluster.local`.

CoreDNS watches the Kubernetes API server continuously and generates DNS records live:

- **ClusterIP and NodePort Services**: `A` / `AAAA` records at `<service>.<namespace>.svc.cluster.local` resolving to the Service's ClusterIP, plus `SRV` records for named ports.
- **Headless Services** (`clusterIP: None`): `A` / `AAAA` records pointing directly to the IPs of the ready backing Pods, and per-Pod records for StatefulSets (`<pod-name>.<service>.<namespace>.svc.cluster.local`).
- **Pods**: optional `A` / `AAAA` records formatted as `<pod-ip-dashed>.<namespace>.pod.cluster.local` (for example, `10-244-1-15.payments.pod.cluster.local`).

## Read the Corefile inside the coredns ConfigMap

CoreDNS reads its configuration from a ConfigMap named `coredns` in `kube-system`, under the key `Corefile`. Each server block lists plugins that process DNS queries in pipeline order:

```text
.:53 {
    errors
    health {
       lameduck 5s
    }
    ready
    kubernetes cluster.local in-addr.arpa ip6.arpa {
       pods insecure
       fallthrough in-addr.arpa ip6.arpa
       ttl 30
    }
    prometheus :9153
    forward . /etc/resolv.conf {
       max_concurrent 1000
    }
    cache 30
    loop
    reload
    loadbalance
}
```

Key plugins every administrator should recognize include:

- `kubernetes`: answers queries for the `cluster.local` zone from the Kubernetes API.
- `forward`: forwards non-cluster queries (such as public domains or corporate DNS zones) to upstream resolvers listed in `/etc/resolv.conf` or a custom IP address.
- `reload`: detects ConfigMap changes and reloads the Corefile automatically after a short delay (though rolling out the Deployment ensures clean replacement during troubleshooting).
- `loop`: detects infinite forwarding loops (for example, if upstream DNS forwards back to CoreDNS) and exits safely with an error rather than melting the cluster.
- `health` and `ready`: serve HTTP health probes on ports `8080` and `8181` used by kubelet readiness and liveness checks.

:::warning Keep a backup copy of the working Corefile before editing
A single missing brace or misspelled plugin directive inside the `coredns` ConfigMap can crashloop every CoreDNS replica simultaneously, breaking Service discovery across the entire cluster. Save the current ConfigMap YAML locally (`kubectl -n kube-system get cm coredns -o yaml > coredns-backup.yaml`) before making any edit.
:::

## Interpret DNS response codes accurately

Distinguishing DNS response codes immediately narrows down where the fault lives:

| DNS symptom | Meaning | Most likely layer to inspect |
|---|---|---|
| `NXDOMAIN` (non-existent domain) | Resolver answered authoritatively that the name does not exist | Wrong Service name, wrong namespace, or deleted Service |
| Empty / `NODATA` answer | Name exists, but no matching record type exists | Headless Service with zero ready Endpoints, or wrong port/record type |
| `SERVFAIL` | CoreDNS or upstream resolver encountered an internal or upstream error | Upstream `forward` target unreachable, loop detection, or Corefile error |
| Timeout / connection refused | Client could not reach CoreDNS on UDP/TCP port `53` | CoreDNS Pods down, `kube-dns` Service/EndpointSlice missing, or NetworkPolicy blocking egress port 53 |

## Debug CoreDNS from client Pod down to Corefile

Always follow a disciplined top-down order: reproduce the failure inside a Pod, verify `kube-dns` Service and EndpointSlices, inspect CoreDNS Pod status and logs, and read the `Corefile` ConfigMap.

```oca-lab
{
  "id": "cka-l-3-6-coredns-debug",
  "type": "terminal",
  "title": "Diagnose a CrashLooping CoreDNS outage",
  "prompt": "Check CoreDNS Pod status, read its logs to spot the Corefile parse error, inspect the coredns ConfigMap, and restart the Deployment after repair.",
  "trademark": "Browser simulation based on Kubernetes documentation. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with The Linux Foundation.",
  "promptText": "admin$",
  "hostTitle": "Kubernetes CoreDNS debugging lab",
  "envBadge": "kubectl v1.37 simulation",
  "welcome": "Service lookups are timing out cluster-wide after a recent Corefile edit. Inspect CoreDNS in kube-system to locate the fault and verify recovery.",
  "helpText": "Use Hint for the exact kubectl commands supported in this console.",
  "commands": {
    "kubectl get pods -n kube-system -l k8s-app=kube-dns": "NAME                      READY   STATUS             RESTARTS      AGE\ncoredns-66bc5c9577-4b2xk  0/1     CrashLoopBackOff   5 (32s ago)   6m\ncoredns-66bc5c9577-9m7pq  0/1     CrashLoopBackOff   5 (28s ago)   6m",
    "kubectl logs -n kube-system -l k8s-app=kube-dns --tail=20": "plugin/forward: too many arguments for 'forward' or unknown directive\n.:53\nCorefile:14 - Error during parsing: Unknown directive 'forwrd'",
    "kubectl get configmap coredns -n kube-system -o yaml": "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: coredns\n  namespace: kube-system\ndata:\n  Corefile: |\n    .:53 {\n        errors\n        health\n        ready\n        kubernetes cluster.local in-addr.arpa ip6.arpa\n        forwrd . /etc/resolv.conf\n        cache 30\n        reload\n    }",
    "kubectl rollout status deployment/coredns -n kube-system": "deployment \"coredns\" successfully rolled out"
  },
  "tasks": [
    {
      "id": "pods",
      "prompt": "List CoreDNS Pods in kube-system using the k8s-app=kube-dns label selector.",
      "hint": "kubectl get pods -n kube-system -l k8s-app=kube-dns",
      "accept": ["^kubectl get pods -n kube-system -l k8s-app=kube-dns$"],
      "success": "Both CoreDNS replicas are in CrashLoopBackOff, which explains the cluster-wide DNS timeout."
    },
    {
      "id": "logs",
      "prompt": "Check the last 20 lines of CoreDNS logs in kube-system.",
      "hint": "kubectl logs -n kube-system -l k8s-app=kube-dns --tail=20",
      "accept": ["^kubectl logs -n kube-system -l k8s-app=kube-dns --tail=20$"],
      "success": "Logs pinpoint a Corefile parse error on line 14: Unknown directive 'forwrd'."
    },
    {
      "id": "configmap",
      "prompt": "Inspect the coredns ConfigMap YAML in kube-system.",
      "hint": "kubectl get configmap coredns -n kube-system -o yaml",
      "accept": ["^kubectl get configmap coredns -n kube-system -o yaml$"],
      "success": "Confirmed the typo 'forwrd' inside the Corefile server block. Fix it to 'forward' with kubectl edit cm."
    },
    {
      "id": "rollout",
      "prompt": "After fixing the typo, verify deployment/coredns rollout status in kube-system.",
      "hint": "kubectl rollout status deployment/coredns -n kube-system",
      "accept": ["^kubectl rollout status deployment/coredns -n kube-system$"],
      "success": "Verified. CoreDNS rolled out cleanly. Re-test nslookup from an application Pod to confirm resolution."
    }
  ]
}
```

:::predict A Pod in namespace `payments` cannot resolve `api.payments.svc.cluster.local` and reports a timeout. You check `kubectl get pods -n kube-system -l k8s-app=kube-dns` and see both CoreDNS Pods are `1/1 Running` with zero restarts. What should you check next before editing the Corefile?
Check whether a `NetworkPolicy` in `payments` restricts egress traffic on UDP/TCP port `53` to `kube-system`, and verify that `kubectl get endpointslices -n kube-system -l kubernetes.io/service-name=kube-dns` lists the healthy CoreDNS Pod IPs.
:::

## Verify recovery from a real Pod

Never close a CoreDNS incident based on Pod status alone. After correcting the Corefile and verifying `kubectl rollout status deployment/coredns -n kube-system`, run a temporary DNS lookup Pod (or exec into an affected workload Pod) to confirm both internal Service discovery and external forwarding work as expected:

```bash
kubectl run dns-check --rm -it --restart=Never --image=busybox:1.36 -- \
  nslookup kubernetes.default.svc.cluster.local
kubectl get endpointslices -n kube-system -l kubernetes.io/service-name=kube-dns
```

Record the resolved ClusterIP (`10.96.0.1` in default kubeadm clusters), confirm the EndpointSlices contain every healthy CoreDNS Pod IP, and note any `ndots` or NetworkPolicy rules if a specific namespace still sees failures.

## Customizing DNS policies and scaling CoreDNS

Not every Pod uses the default `ClusterFirst` DNS policy. Kubernetes supports four `spec.dnsPolicy` values that change how `kubelet` populates `/etc/resolv.conf`:

- `ClusterFirst`: default for standard Pods; sends cluster queries to CoreDNS and forwards external names upstream.
- `ClusterFirstWithHostNet`: required for Pods running with `hostNetwork: true` that still need to resolve cluster Services via CoreDNS.
- `Default`: inherits the underlying Linux node's `/etc/resolv.conf` directly, bypassing CoreDNS.
- `None`: lets you specify custom `nameservers`, `searches`, and `options` through `spec.dnsConfig`.

If a cluster runs hundreds of nodes or experiences high DNS latency from short-name lookups, verify CoreDNS CPU throttling, confirm at least two replicas are spread across different nodes with pod anti-affinity, and check whether application clients can use trailing dots on external FQDNs (for example, `api.vendor.example.`) to skip unnecessary `ndots:5` search path expansions.

When diagnosing slow lookups or intermittent failures across namespaces, test both short names and full FQDNs from a Pod, then query a CoreDNS Pod IP directly to isolate whether the issue is in CoreDNS itself, in `kube-proxy` Service routing for `kube-dns`, or in upstream forwarding latency. Also verify that `kubectl get svc kube-dns -n kube-system` matches the `clusterDNS` address configured in kubelet on the affected worker node.

For custom internal domains that should bypass the public internet, add a dedicated server block to the `Corefile` rather than modifying the default `.:53` block (for example, forwarding `corp.internal:53` to your private corporate DNS IP). Separate server blocks keep cluster-wide `cluster.local` resolution isolated from domain-specific forwarding rules and make syntax reviews much clearer during change windows. Always run a quick `nslookup` against both a `cluster.local` Service and the custom domain after the CoreDNS rollout finishes, and keep the old ConfigMap backup until both lookups succeed from at least two different namespaces.

:::exam-lens Know DNS naming, Corefile edits, and NetworkPolicy traps
CKA tasks frequently test Service and Pod FQDN patterns (`<svc>.<ns>.svc.cluster.local` and `<pod-ip-dashed>.<ns>.pod.cluster.local`), editing the `coredns` ConfigMap in `kube-system` to fix syntax or forwarding rules, inspecting `kube-dns` EndpointSlices, and confirming that DNS still works when a restrictive NetworkPolicy is applied (allowing UDP and TCP port `53` egress).
:::
