---
id: awsscs-l-030
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-data-5.1
lang: en
title: Private paths and encryption between AWS resources
summary: Separate network privacy from TLS encryption and validate encryption on service-to-service
  paths.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain5.html
  title: 'Content Domain 5: Data Protection'
  checked: '2026-12-13'
  expect:
  - Design and implement controls for data in transit
  - AWS PrivateLink
- url: https://docs.aws.amazon.com/vpc/latest/userguide/flow-logs.html
  title: Logging IP traffic using VPC Flow Logs
  checked: '2026-12-13'
  expect:
  - capture information about the IP traffic
  - does not affect network throughput or latency
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingEncryptionInTransit.html
  title: Protecting data in transit with encryption (Amazon S3)
  checked: '2026-12-13'
  expect:
  - TLS protects against eavesdropping, data tampering, and man-in-the-middle attacks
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
A financial services company moves transaction files from an application VPC to a managed service and runs analytics across a separate data VPC. Network review shows that the service endpoint is reached privately, but the application team assumes that private routing alone encrypts the payload. The security architect must define what private connectivity provides, where TLS remains necessary, and how to verify traffic without disrupting it.
:::

## What you need to know

### Network path privacy and cryptographic protection solve different problems

A private path limits how traffic reaches a service. AWS PrivateLink and VPC endpoints are examples in the SCS-C03 task skills for secure and private access. These choices can keep service access on AWS network paths rather than requiring public internet routing. They support network reachability and exposure controls, but a private route is not by itself proof that application data is encrypted. Evaluate the service protocol and its encryption configuration separately.

TLS protects data on a connection by encrypting it and authenticating the peer according to the client’s trust configuration. It is relevant even when packets stay on a private network. The architecture decision should identify each hop: workload to endpoint, load balancer to target, and one service node to another. For each hop, identify the protocol, endpoint identity, supported TLS versions, and evidence source. A diagram that labels a subnet private does not answer these questions.

### Private connectivity patterns

A VPC endpoint provides a private access path to supported AWS services or endpoint services. Gateway endpoints and interface endpoints differ in how they are represented and routed, so choose the type supported by the target service and the organization’s routing design. AWS PrivateLink exposes a service through endpoint network interfaces in the consumer VPC. This can reduce the need for broad inbound connectivity between provider and consumer networks. The service owner and consumer still need to coordinate DNS, security groups, endpoint policies where applicable, and authorization.

Private access is not equivalent to access authorization. A reachable endpoint can still reject a request due to IAM, resource policy, endpoint policy, or service-level controls. Conversely, an overly broad policy can grant access over a private path to more principals than intended. Review route scope and identity policy together. If a service supports both public and private endpoints, confirm that clients resolve and use the expected endpoint, and consider controls that prevent unintended public access.

### Encryption between resources

The exam objective includes inter-resource encryption in transit, with examples such as inter-node encryption configurations for Amazon EMR, Amazon EKS, SageMaker AI, and Nitro encryption. The specific control depends on the service and traffic type. A customer-facing HTTPS listener does not automatically protect traffic from the load balancer to targets or between application nodes. Likewise, a private endpoint to a managed service says nothing by itself about the service’s internal or client protocol encryption guarantees.

Map the data flow before selecting controls. Determine whether traffic crosses an account, VPC, service endpoint, cluster node, or external partner boundary. Identify the service’s documented encryption capabilities and configuration requirements. Where a service offers an explicit encryption option, verify the setting in its configuration and assess whether changing it requires a restart or workload migration. Where transport encryption is provided by the protocol, ensure clients validate certificates and do not silently fall back to plaintext.

### Observe without confusing logs for encryption

VPC Flow Logs capture information about IP traffic going to and from network interfaces and can help diagnose network reachability. They are collected outside the path of network traffic, so AWS says they do not affect throughput or latency. Flow Logs are useful for identifying source, destination, protocol and allowed or rejected traffic according to the configured record format. They do not reveal application payload contents, and their presence does not prove TLS was negotiated.

Use the right evidence for each question. Flow Logs can confirm that a connection traversed the expected interfaces. Service logs or TLS connection metadata can establish protocol negotiation where available. Configuration review shows intended settings, while runtime evidence shows observed behavior. Keep the time window, resource identifiers, and relevant log fields together so an incident responder can correlate the path without collecting sensitive payloads.

| Design question | Relevant control or evidence | What it does not prove |
|---|---|---|
| Should the service be reachable without a public route? | PrivateLink or a suitable VPC endpoint | Payload encryption at the application layer |
| Did traffic traverse expected network interfaces? | VPC Flow Logs | TLS version or payload confidentiality |
| Did a client negotiate TLS? | TLS-aware service logs or connection metadata | That every other hop uses TLS |
| Is node-to-node traffic protected? | Service-specific inter-node encryption setting | Authorization for the service operation |

## How it works in practice

For the analytics workflow, first list the components and the data direction. The application writes to a managed endpoint; the analytics cluster reads the data; administrators reach the control plane separately. For each arrow, record the endpoint name, DNS resolution, route, security group boundary, service authorization, and encryption mechanism. This table exposes gaps such as a private endpoint with a client configured for an unencrypted protocol.

Next, validate private routing in a nonproduction account. Confirm that the workload resolves the service name to the expected endpoint addresses and that only the required source security groups can connect. Check the endpoint policy and the service resource policy for the correct principals and actions. Test both an authorized request and an intentionally unauthorized request. The second test should fail for an authorization reason, demonstrating that network reachability is not the only control.

Then verify encryption on each supported hop. For an HTTPS API, require TLS in the client and validate the service identity. For a service with an explicit inter-node encryption setting, inspect the service configuration and compare it with the vendor documentation for that service. Do not infer this setting from the existence of a private subnet. If enabling encryption changes a cluster or workload lifecycle, schedule a controlled maintenance window and test performance and client compatibility first.

Enable VPC Flow Logs at the relevant resource scope and deliver them to an approved logging destination. Review records during a controlled request to see the expected source and destination path and whether traffic was accepted. Correlate with service-side TLS evidence to answer the cryptographic question. Avoid packet capture of sensitive production payloads when metadata and service logs are sufficient. Record gaps explicitly: a flow record may establish that a connection occurred, but it does not certify the negotiated cipher or the confidentiality of the application protocol.

For an incident response handoff, preserve the endpoint ID, network interface IDs, time range, source identity, service request IDs, and relevant configuration revision. This lets a second engineer distinguish a routing problem from an authorization denial or a TLS handshake failure. If evidence shows an unexpected public route, fix the path and validate from the client. If the route is expected but the connection is plaintext, change the protocol or enforce encryption at the service boundary. Apply the smallest control that closes the demonstrated gap, then repeat both positive and negative tests.

:::predict Evidence check: Flow Logs show that an application reached a managed service through the expected private endpoint, but the team has no evidence about encryption on that connection. What should it check next?
Treat the flow record as network-path evidence only. Check the client protocol and service documentation or TLS-aware connection metadata to establish whether the application connection uses TLS. Record each hop separately, since a private endpoint does not prove payload encryption or protect other connections.
:::

:::warning Common pitfalls
- **Calling a private endpoint encryption.** Treat it as path control and verify protocol encryption separately.
- **Assuming a frontend TLS listener protects every internal hop.** Trace and assess each connection independently.
- **Using Flow Logs as proof of TLS.** They describe IP traffic, not negotiated encryption details.
- **Ignoring endpoint authorization.** Pair network reachability with identity and resource policy review.
- **Turning on service encryption without lifecycle planning.** Check service-specific requirements and test a staged change.
:::

:::exam-lens Exam focus
- Distinguish private connectivity from cryptographic protection in transit.
- Select an endpoint pattern based on service support and network exposure needs.
- Identify service-specific inter-resource encryption settings.
- Match Flow Logs and TLS-aware logs to the questions each can answer.
:::

## Summary

- PrivateLink and VPC endpoints can provide controlled private access to services.
- Private routing does not by itself establish encryption of application data.
- Review every hop, including load balancer, target, and node-to-node connections.
- Flow Logs help validate network paths without carrying traffic in-band.
- Use service configuration and TLS metadata to verify encryption behavior.
