---
id: ccnaauto-l-6.2
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-6.6, ccnaauto-6.7, ccnaauto-6.8, ccnaauto-6.9]
title: "Diagnose network services and application constraints"
summary: "A containerized automation service resolves its API hostname but times out during a change window."
scenario: "A containerized automation service resolves its API hostname but times out during a change window. Operators have a firewall policy, NAT boundary, corporate proxy, and remote-access VPN in the path."
sources:
  - url: https://www.cisco.com/c/en/us/td/docs/security/firepower/70/configuration/guide/fpmc-config-guide-v70/security_internet_access_and_communication_ports.pdf
    title: "Security, Internet Access, and Communication Ports, Cisco"
    checked: 2026-12-19
    expect: ["Synchronize time", "Allow access to MIBs via SNMP polling"]
  - url: https://www.cisco.com/site/us/en/learn/topics/computing/what-is-edge-computing.html
    title: "What Is Edge Computing? Cisco"
    checked: 2026-12-19
    expect: ["bandwidth and latency", "reducing the volume of data"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
A containerized automation service resolves the controller's hostname but times out while submitting a change. The service runs behind a corporate proxy, a firewall, and a remote-access VPN. Another host can make the request from a management subnet. The engineer must check network services, ports, address translation, and application constraints before changing API credentials.
:::

## What you need to know
### Common network services support application operation
DHCP provides configuration such as an IP address, prefix, gateway, and DNS server to clients. A client that receives an unexpected lease can use the wrong subnet or resolver. Verify the lease, relay path, address pool, and option values. DHCP commonly uses UDP ports 67 and 68, but relay behavior and policy must match the network design.

DNS resolves names to records. A successful lookup proves the client received a DNS answer, not that the service is reachable or that the answer is correct for that environment. Check A and AAAA results, resolver, search suffix, TTL, and split DNS. A stale record can point to an old controller. A proxy may perform its own resolution, so compare client-side and proxy-side behavior.

NAT translates IP addresses or ports between network boundaries. It can allow address reuse or hide internal addressing, but it affects which source the remote system observes. Ensure return traffic maps to the right flow and that security policy uses the translated or original addresses as intended. NAT is not an application authorization mechanism. A connection can resolve and route yet fail because the translation or state entry is missing.

SNMP supports monitoring and management information exchange. Polling commonly uses UDP 161 and traps commonly use UDP 162. Restrict community strings or credentials, sources, and views. Prefer secure versions and configurations supported by the device. NTP synchronizes clocks, commonly using UDP 123. Incorrect time can break certificate validation, log correlation, token validity, and scheduled jobs. Confirm both reachability and clock offset.

### Recognize common transport ports in context
Ports identify transport-layer endpoints, not a guarantee of application behavior. TCP 22 is commonly SSH, TCP 53 and UDP 53 are DNS, UDP 67/68 are DHCP, TCP 80 is HTTP, UDP 123 is NTP, UDP 161/162 are SNMP poll and trap traffic, and TCP 443 is HTTPS. Product-specific APIs may use other ports. A service can be configured on a non-default port, and a port number alone does not prove which process is listening.

When a connection fails, identify source and destination addresses, transport protocol, destination port, direction, and the device enforcing policy. Check the service listener, local host firewall, network firewall, and return path. Use a connection test that reports DNS resolution separately from TCP or TLS establishment. An ICMP ping failure does not always prove an application port is blocked, because ICMP may be filtered independently.

| Service | Common port and transport | Diagnostic meaning |
| --- | --- | --- |
| SSH | TCP 22 | Secure remote administration when enabled |
| DNS | TCP/UDP 53 | Name queries and some larger or transferred data |
| DHCP | UDP 67 and 68 | Address configuration and client-server exchange |
| HTTP | TCP 80 | Web traffic without TLS unless upgraded by design |
| NTP | UDP 123 | Clock synchronization |
| SNMP | UDP 161 polling, UDP 162 traps | Management information and notifications |
| HTTPS | TCP 443 | TLS-protected web and API traffic |

These are common values, not a universal firewall rule. Confirm the product documentation for the exact API, direction, and source. Allow only the required flows. If a controller initiates a connection to a managed device, the needed direction differs from an automation host initiating HTTPS to the controller.

### Diagnose NAT, blocked ports, proxies, and VPNs systematically
Start at the application host. Confirm the process is running, the destination hostname and port are correct, and the proxy variables match the deployment design. Determine whether the client uses a proxy for this host or bypasses it. Some HTTP libraries honor environment proxy variables automatically. A proxy can require separate authentication, allow only approved destinations, or terminate TLS.

Check name resolution from the process environment. A container can use a different DNS resolver from its host. Check the route table and source address chosen for the connection. For NAT, inspect translation and session state at the boundary. Verify that the remote service sees an allowed source address. For a stateful firewall, confirm that both directions are part of the same permitted flow.

A VPN adds a tunnel and routing policy. The client may send traffic through a full tunnel or only selected prefixes through a split tunnel. Check whether the controller subnet is included, whether overlapping local and remote prefixes exist, and whether DNS is pushed by the VPN. The VPN can connect successfully while a specific route or policy remains incorrect. Confirm the security posture does not intentionally block API traffic on that tunnel.

TLS errors occur after network reachability but before the application request is trusted. Check certificate name, trust chain, expiration, and system time. A corporate proxy that inspects TLS may present a certificate issued by an enterprise CA. Configure the approved trust chain rather than disabling certificate validation. Do not send credentials over a connection whose peer identity is not verified.

### Network constraints shape application behavior
Latency affects how long synchronous API calls take and how often a client should poll. A service across a high-latency WAN may need longer read timeouts and asynchronous task handling. Bandwidth limits affect payload size, concurrency, and bulk data transfer. Compress or request only needed fields where supported, and avoid sending the same inventory repeatedly.

Loss and intermittent connectivity can cause retries, duplicate writes, and uncertain outcomes. Use bounded retry with backoff for transient failures. Check operation idempotency before repeating a write. A timeout may happen after the server applied the request. Record a task ID or request ID and query current state before resubmitting.

Network MTU can affect larger packets or tunnels. A request may establish TCP but stall when larger payloads are sent if path MTU discovery or fragmentation is blocked. Test small and representative payloads. An API that works for a short response may fail when returning a large inventory page. Use documented pagination and keep payloads bounded.

DNS, proxy, NAT, VPN, and firewall policies may differ between development and production. A local test is not sufficient evidence for a production path. Capture safe connection metadata such as resolver, resolved address, proxy selection, source interface, destination port, TLS result, and request identifier. Exclude tokens and sensitive request bodies.

### Place diagnosis at the failing layer
If DNS fails, inspect resolver and record configuration. If DNS succeeds but TCP does not connect, inspect route, listener, firewall, NAT, proxy, and VPN path. If TCP connects but TLS fails, inspect certificate trust, hostname, protocol, and time. If TLS succeeds and HTTP returns an error, inspect API authentication, authorization, rate limits, and request contract. If HTTP succeeds but no expected data appears, inspect response schema, filter, scope, and pagination.

This layered method prevents unrelated changes. Rotating a token will not fix a missing route. Opening a firewall port will not correct an expired credential. Increasing timeout will not fix a wrong DNS answer. Change one layer based on evidence, then retest the same operation.

## How it works in practice
For the timed-out container, first resolve the hostname from inside the container and inspect its proxy environment. Test a TCP connection to the documented controller port, then validate TLS and system time. Confirm the container's route and source address, and compare the firewall policy with the actual egress path. If a proxy is required, verify that it permits the API host and passes the expected certificate chain. Only after the HTTP request reaches the API should the engineer troubleshoot token permissions or request schema.

:::warning Common pitfalls
- Treating DNS success as proof that the service port is reachable.
- Assuming a standard port applies to every product or deployment.
- Ignoring proxy variables inside containers or service managers.
- Disabling TLS validation to work around a proxy certificate issue.
- Checking only the outbound route and not the return route or NAT state.
- Confusing VPN tunnel establishment with reachability to every remote prefix.
- Retrying a timed-out write without checking whether it completed.
- Increasing timeout or concurrency instead of finding the failing network layer.
:::

:::exam-lens Exam focus
- Describe DHCP, DNS, NAT, SNMP, and NTP functions and typical transports.
- Recognize common service ports while verifying product-specific requirements.
- Diagnose connectivity through NAT, firewalls, proxies, and VPN routes.
- Relate latency, bandwidth, loss, and MTU to application behavior.
- Separate DNS, transport, TLS, HTTP, and response-schema failures.
:::

:::predict A container resolves api.example.test to 192.0.2.44 and completes a TLS handshake, but POST requests time out after 30 seconds. The proxy access log records the POST and a 504 after 31 seconds. The API status endpoint returns quickly from the same container. The application team suspects DNS; the network team suspects a blocked port. What should the operator investigate next?
DNS resolution, TCP establishment, TLS, and proxy forwarding are demonstrated by the successful status request and recorded POST. A 504 after the proxy timeout points toward slow API processing, an upstream dependency, or a request-specific payload path. Correlate the request ID with API logs and check whether the timed-out write completed before retrying. Do not alter DNS or open another port without evidence.
:::

## Summary
- Network services provide address, name, translation, monitoring, and time functions.
- Port values are common defaults; verify protocol, direction, and product documentation.
- Trace proxy, NAT, firewall, and VPN paths from the application environment.
- Network delay and loss affect timeout, retry, polling, and payload design.
- Troubleshoot the layer that failed before changing credentials or application logic.
