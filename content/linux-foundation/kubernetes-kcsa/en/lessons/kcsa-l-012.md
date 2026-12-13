---
id: kcsa-l-012
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-2.6
lang: en
title: kube-proxy service routing and node exposure
summary: Explain how kube-proxy programs node packet forwarding for Services and how mode and firewall choices affect
  exposure.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/networking/virtual-ips/
  title: Virtual IPs and Service Proxies (Kubernetes)
  checked: '2026-12-13'
  expect:
  - The kube-proxy starts up in different modes
  - kube-proxy configures packet forwarding rules
  - ensure that it is properly configured to allow Kubernetes traffic through
- url: https://kubernetes.io/docs/reference/command-line-tools-reference/kube-proxy/
  title: kube-proxy command reference (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Which proxy mode to use
  - NodePort services are only accessible on node IPs covered by the list
- url: https://kubernetes.io/docs/tasks/debug/debug-application/debug-service/
  title: Debug Services (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Using iptables Proxier
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A healthcare software team moves a Kubernetes cluster from an older Linux node image to a supported image with nftables enabled. After the maintenance window, internal Service traffic works, but an external scan finds a NodePort reachable on a management interface. The platform engineer must explain what kube-proxy configures, identify how proxy mode changes firewall behavior, and narrow the node addresses that may receive NodePort traffic.

## What you need to know

### Service virtual IPs and node agents

A Kubernetes Service gives clients a stable virtual address and port for a changing set of backend Pods. kube-proxy runs on nodes and watches Service and EndpointSlice data. It programs the node's packet-forwarding implementation so traffic addressed to a Service can reach a selected endpoint. The exact mechanism depends on platform and configured proxy mode. The service proxy is part of the data path. It does not authenticate application users or replace a network policy.

On Linux, kube-proxy supports iptables and nftables modes in current Kubernetes documentation. The older IPVS mode is deprecated, and its status changes across Kubernetes releases. Windows uses kernelspace mode. An administrator should check documentation for the deployed Kubernetes release and node kernel rather than assume that all modes have identical behavior. A cluster can also use a networking implementation that replaces kube-proxy, in which case that implementation's documentation defines the actual service path.

In iptables mode, kube-proxy installs rules that match Service traffic and direct it toward endpoint addresses. In nftables mode it programs rules through the nftables API. Both are kernel packet-forwarding mechanisms, but they have different prerequisites and interaction with local firewall policy. On Linux, nftables mode requires a sufficiently recent kernel. Validate kernel support on every node before changing the setting.

### Security boundaries in service routing

The proxy changes where packets go. It is not a policy engine for application intent. A ClusterIP Service is generally a cluster-facing virtual address, while NodePort exposes a Service through a port on node addresses, subject to proxy configuration and firewall behavior. A LoadBalancer Service depends on a cloud or other external load balancer implementation. These exposure types should be reviewed separately from namespace NetworkPolicy and application authentication.

In iptables mode, kube-proxy has historically added rules intended to allow NodePort traffic through restrictive local firewall behavior. In nftables mode, kube-proxy does not perform that firewall accommodation. The node firewall must explicitly allow the Kubernetes traffic that the cluster needs. This distinction matters during migration: a firewall that appeared permissive because of proxy-created rules may behave differently after the mode changes.

NodePort address selection can reduce reachable interfaces. The `--nodeport-addresses` setting accepts address ranges and supported keywords. On current documentation, unset behavior differs by mode: iptables and IPVS use all node addresses, while nftables defaults to primary node addresses. A configuration file can override command-line settings, so inspect the active configuration source. Choose the management and service interfaces deliberately, then confirm the effective setting on each node.

Restricting NodePort addresses does not replace firewall rules. A host firewall, cloud security group, and upstream network ACL may all affect reachability. Rules should admit only required source ranges and ports. Avoid opening the complete NodePort range as a shortcut when only a defined set of applications must be reachable. Keep node management interfaces on a separate, restricted path.

### Observability and configuration drift

Each node runs its own proxy process and programs local state. A partial rollout can therefore produce inconsistent routing or exposure. Inspect the DaemonSet or managed control plane configuration, the kube-proxy arguments or configuration object, and the node's actual rules. Logs can reveal the active proxier. Metrics and packet captures can help distinguish a Service selection problem from firewall filtering or an unavailable endpoint.

Do not edit generated iptables or nftables rules by hand as a durable fix. kube-proxy reconciles its desired state and may replace manual changes. Correct the managed configuration or firewall policy, then let the responsible controller apply it. Keep a record of the old mode, kernel prerequisites, address selection, firewall rules, and validation results so a rollback can restore a known state.

## How it works in practice

The team first lists the Services and endpoints involved, then checks whether the affected Service uses NodePort. It confirms the cluster's Kubernetes version, the node kernel, and whether kube-proxy is actually present. The operator reads the kube-proxy configuration from the platform's supported source and checks logs for the active mode. A packet capture on the management interface confirms that the unwanted packets reach the node before forwarding.

The rollout plan explicitly chooses the mode and node addresses. In a kube-proxy configuration object, a relevant configuration fragment may resemble this:

```yaml
apiVersion: kubeproxy.config.k8s.io/v1alpha1
kind: KubeProxyConfiguration
mode: nftables
nodePortAddresses:
  - 10.40.8.0/24
```

The address range is only an example. The network team must replace it with the approved service-facing node subnet, and verify that the nodes' primary addresses and routing match the design. The configuration API version and fields must also match the Kubernetes release. If a managed provider controls kube-proxy, use that provider's supported configuration interface rather than editing a generated object that will be overwritten.

Before rollout, operators verify that every target Linux kernel meets nftables mode requirements and that the host firewall admits the necessary traffic. They document health probes, internal Service tests, permitted NodePort sources, and a rollback path. They update a small node pool first. Test from an allowed client and from a denied management network. Confirm both that the application endpoint is reachable as intended and that unrelated interfaces no longer accept the connection.

After the canary, compare proxy logs and service connectivity across nodes. Check that EndpointSlices have ready backends and that policy controls remain effective. Then roll through the remaining nodes. If traffic fails, determine whether the cause is an unsupported kernel, a firewall rule, an address mismatch, or a missing endpoint before changing several controls at once. A rollback to a prior mode also requires restoring compatible firewall expectations.

For incident analysis, keep the questions separate: Did the client reach the node? Did the node recognize a Service address or NodePort? Did the proxy direct the packet to a ready endpoint? Did the application accept the request? This sequence prevents a successful network connection from being mistaken for authorization and helps assign evidence to the right layer.

### Comparing service exposure and proxy controls

| Mechanism | Exposure or responsibility | Security review |
|---|---|---|
| ClusterIP | Stable virtual address for cluster clients | NetworkPolicy and application identity still matter |
| NodePort | Service reachable through selected node addresses and port | Restrict addresses, host firewall, and upstream sources |
| LoadBalancer | External implementation forwards to a Service | Review provider firewall and load balancer configuration |
| kube-proxy mode | Programs node-level forwarding behavior | Check kernel support, release behavior, and rollout consistency |
| NetworkPolicy | Controls permitted Pod network flows when supported by the network plugin | Validate policy enforcement and default-deny intent |
| Application authentication | Determines whether a request is authorized by the service | Required even when network access is restricted |

## Common pitfalls

- **Treating kube-proxy as an authorization control.** It forwards traffic; application identity and network policy serve different purposes.
- **Assuming the firewall is unchanged after a mode migration.** nftables mode does not add the same NodePort firewall accommodation as iptables mode.
- **Leaving NodePort available on every interface.** Set an intentional address scope and verify the active configuration.
- **Checking only the control plane object.** Confirm the mode and resulting behavior on every node.
- **Editing generated packet rules directly.** Change the controller's configuration or host firewall policy instead.
- **Changing proxy mode without checking the kernel.** Verify prerequisites and test a canary before cluster-wide rollout.

## Exam focus

- Explain kube-proxy's role in implementing Service virtual IP and endpoint forwarding.
- Compare the purpose of proxy modes without treating them as authentication systems.
- Identify NodePort exposure and the role of node address selection.
- Recognize the firewall implications when moving from iptables to nftables mode.
- Troubleshoot Service reachability by checking node, proxy, endpoint, policy, and application layers.

## Summary

- kube-proxy watches Service data and programs node packet forwarding, unless another component replaces it.
- Linux modes use different kernel interfaces and may have different prerequisites and firewall interactions.
- NodePort can expose a Service through node addresses, so address scope and firewall rules need deliberate review.
- kube-proxy routing does not authenticate clients or replace NetworkPolicy.
- Validate effective configuration and traffic on each node during a staged mode change.
- Diagnose reachability one layer at a time and preserve a tested rollback path.
