---
id: cplus-l-4.5
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-4.5]
lang: en
title: "Firewalls, WAF, DLP and DDoS protection in front of a workload"
summary: "Places each cloud security control at the layer it can actually see, compares network ACLs, security groups, web application firewalls and DDoS protection, and shows where data loss prevention and endpoint controls sit."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/what-is-aws-waf.html
    title: "What is AWS WAF (AWS)"
    checked: 2027-01-02
    expect:
      - "aws waf is a web application firewall that lets you monitor the http and https requests that are forwarded to your protected web application resources."
      - "this lets you confirm your new configuration settings before you switch your rules to allow or block matching requests."
  - url: https://learn.microsoft.com/en-us/azure/ddos-protection/ddos-protection-overview
    title: "DDoS Protection overview (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "azure ddos protection, combined with application design best practices, provides enhanced ddos mitigation features to defend against ddos attacks."
      - "ddos mitigation occurs for an ip address under attack only when the policy threshold is exceeded."
  - url: https://learn.microsoft.com/en-us/azure/virtual-network/security-overview
    title: "Azure network security overview (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "security admin rules always have a higher priority than network security group rules and thus are evaluated first."
      - "security rules a network security group contains network security rules as desired, within azure subscription limits ."
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
    title: "Network ACLs (AWS)"
    checked: 2027-01-02
    expect:
      - "network acl associations each subnet in your vpc must be associated with a network acl."
      - "if you don't explicitly associate a subnet with a network acl, the subnet is automatically associated with the default network acl ."
  - url: https://learn.microsoft.com/en-us/purview/dlp-learn-about-dlp
    title: "Learn about data loss prevention (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "this helps to protect your organization's sensitive items from risky activities, even if your users are unaccustomed to data loss prevention thinking and practices."
  - url: https://owasp.org/www-project-modsecurity-core-rule-set/
    title: "OWASP ModSecurity Core Rule Set (OWASP)"
    checked: 2027-01-02
    expect:
      - "the crs aims to protect web applications from a wide range of attacks, including the owasp top ten, with a minimum of false alerts."
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Pergola Tickets and the onsale flood

Pergola Tickets sells seats for small music venues, and its one big event each season is an onsale that puts 40,000 buyers on the checkout page in ten minutes. Last season the page stayed up but the queue filled with junk: credential stuffing attempts against the login form, scraping of seat maps, and a burst of traffic from a few thousand addresses that looked like a flood. The founder wants one firewall purchase to cover all three problems. The architect knows the problems happen at different layers and need different controls. The change window is Friday night, two days before the next onsale.

:::

## Four filters, four different views of a request

Each control in front of a workload reads a different part of the traffic. A network ACL sees a subnet and a packet. A network security group sees a resource and a connection. A web application firewall sees an HTTP request and its headers, path and body. DDoS protection sees traffic volume and patterns across the network edge. Buy one and you get one view.

Pergola's three problems map to different layers. The flood is a volume problem, handled at the network layer. Credential stuffing and scraping arrive as HTTP requests. A WAF can inspect request details and apply suitable detection or rate limits, but it does not guarantee that every malicious request can be distinguished from a buyer.

## Security groups and network ACLs: stateful versus stateless

Both filter by address and port. They differ in where they apply and whether they remember anything.

| Control | Scope | State | Rule evaluation | Typical use |
|---|---|---|---|---|
| Network ACL | Subnet boundary | Stateless | Numbered rules, lowest number first | Coarse subnet guard, deny a range |
| Network security group | Resource or interface | Stateful | Priority order, lowest number first | Port and source rules per workload |
| Web application firewall | HTTP and HTTPS request | Request aware | Rules, managed rule groups, count mode | Block injection, scraping, bad bots |
| DDoS protection | Public IP at the edge | Adaptive profile | Thresholds learned from traffic | Absorb volumetric floods |

A network ACL is stateless. AWS documents the consequence: an inbound allow does not automatically allow the response back out. Every direction needs its own rule. Consider a client at 203.0.113.24 using source port 49152 to reach the checkout service at TCP 443. The inbound rule matches destination port 443. The service's reply travels outbound from port 443 to the client's destination port 49152, so the outbound rule must allow that destination port toward the client address. The exact ephemeral port range depends on the client operating system and configuration. This example fixes one observed flow only. Do not copy its narrow range as a universal client range. Every subnet carries exactly one network ACL, and a subnet nobody assigned lands on the default ACL. AWS ACL rules are numbered from 1 through 32766 and evaluated from the lowest number, so teams leave gaps such as 100, 110 and 120 for later changes.

A network security group is stateful. If it allows an inbound connection, the response is allowed without a matching outbound rule. Rules run in priority order, lower numbers first, and the first match ends evaluation. Removing a rule that allowed a connection does not cut the sessions already open, which is why a blocked attacker can keep an established session until it closes. In Azure, security admin rules from Virtual Network Manager are evaluated before network security group rules, so a central team can enforce a deny that no local rule overrides.

```text
observed client: 203.0.113.24, TCP source port 49152
service: checkout, TCP port 443
subnet acl, inbound, evaluated lowest number first
  100  allow tcp 443 from 203.0.113.24/32       # request to service
subnet acl, outbound, evaluated lowest number first
  100  allow tcp 49152 to 203.0.113.24/32       # reply to this observed client port
```

In Pergola's incident capture, the inbound 443 rule existed but the outbound ACL had no matching rule for the reply's destination port. The request reached the service, but the reply was dropped at the subnet boundary. Confirm both directions from the packet flow before changing an ACL. A broad ephemeral range may be required for a real client population, but define it from the supported clients and scope the destination addresses where possible.

## A web application firewall reads the request

AWS WAF monitors the HTTP and HTTPS requests forwarded to a protected resource and decides, per request, whether to allow it, block it with a 403, or answer with a custom response. Rules can match on IP address, country, header values, strings, regular expressions, request length, and patterns that look like SQL injection or cross-site scripting. Managed rule groups supply prebuilt rule sets, and rate based rules block a source that exceeds a request count in a one or five minute window.

The action set includes a count mode. A rule in count mode tracks matching traffic without changing how the request is handled, which is how a team confirms new settings before switching rules to allow or block. For Pergola, that means deploying the seat map scraper rule on Thursday, reading the counts for a day, and only then turning it to block before Friday's onsale.

Two details decide whether the WAF helps or hurts. First, the rule set quality. The OWASP Core Rule Set is a generic set of attack detection rules for ModSecurity or compatible firewalls, aimed at the OWASP Top Ten, and its maintainers tune it to keep false alerts low while covering SQL injection, cross-site scripting and local file inclusion. Second, the tuning. A rule that blocks every request containing a single quote will block a buyer named O'Brien. Count mode exists for that reason.

## Absorbing the flood before it reaches the queue

Volumetric attacks try to exhaust an application's resources so real users cannot reach it. Azure DDoS Protection is tuned to the resources in a virtual network and works at layers 3 and 4: it applies mitigation policies for TCP SYN, TCP and UDP per public IP, with thresholds learned from traffic profiling. Mitigation for an address under attack happens only when the policy threshold is exceeded. Layer 7 protection is not part of that service. For the application layer, the documentation points to a web application firewall, and the two are designed to run together: network layer at the edge, request inspection in front of the site.

For Pergola the layering is the answer to the founder's question. The DDoS control keeps the pipe open during the flood. The WAF keeps the junk requests out of the checkout queue. The security group keeps everything except 443 from reaching the instances. No single purchase covers all three.

## Where endpoint protection, intrusion detection and DLP sit

Two more controls complete the picture, and both are often confused with the network filters above.

Endpoint protection runs on the servers and laptops themselves: agent based anti-malware, file integrity monitoring, and host level detection. Intrusion detection watches for patterns of known attacks and raises alerts; intrusion prevention does the same and drops the traffic. Both are detective or preventive controls that sit beside the firewall, not instead of it.

Data loss prevention addresses a different question: not who is attacking, but where sensitive data is allowed to go. DLP policies identify, monitor and protect sensitive information such as card numbers, health records and financial data across email, file shares, endpoint devices and cloud applications. Policies can warn a user with a tip, block a share, or quarantine an item, and they run in a simulation mode first so the team can measure false positives before enforcement. For Pergola, a DLP rule that stops a support agent from emailing a spreadsheet of buyer card numbers is unrelated to the onsale flood, and it should not be filed under the same project.

IAM policies belong to this list as well, because a firewall in front of an over privileged role protects very little. Every control above assumes the identity calling the service is scoped to what it needs. A WAF that blocks scraping does nothing about a storage role that can read every bucket.

The packet capture is enough to state the fault precisely: client 203.0.113.24 sent from TCP port 49152 to service port 443. The inbound ACL allowed the request. The response from service port 443 to client port 49152 had no matching outbound allow. Keep that observed flow separate from a broad production rule. First confirm the client population and its ephemeral port range, then test both directions after the change.

:::brief Interactive ACL flow review

Pergola has one failed HTTPS flow. Use the packet facts to diagnose the ACL and choose a scoped correction. This is a rule-review simulation, not a live firewall. It does not configure a cloud network.

:::

```oca-lab
{
  "id": "cplus-acl-return-flow",
  "type": "branch",
  "title": "Trace the stateless ACL return path",
  "start": "trace",
  "nodes": {
    "trace": {
      "prompt": "Client 203.0.113.24:49152 sent TCP traffic to the service on port 443. Inbound port 443 is allowed. The reply is dropped. What evidence should you inspect next?",
      "choices": [
        {"label": "Inspect the outbound rule for client port 49152 and its address", "verdict": "best", "outcome": "The response path is tested.", "explain": "A stateless ACL evaluates the response separately. Its destination is the client's ephemeral port.", "next": "change"},
        {"label": "Add another inbound allow for TCP port 443 from that client", "verdict": "error", "outcome": "The missing direction is unchanged.", "explain": "The request already passes the inbound rule. The observed failure is on the outbound response.", "next": "change"},
        {"label": "Check whether the ACL stores accepted connection state", "verdict": "error", "outcome": "The state model is wrong.", "explain": "Network ACLs are stateless. The response requires a matching outbound rule.", "next": "change"}
      ]
    },
    "change": {
      "prompt": "The outbound rule is absent. What is a defensible correction for this observed client?",
      "choices": [
        {"label": "Allow every outbound port to every destination address", "verdict": "error", "outcome": "The rule is broader than the evidence.", "explain": "A blanket rule exposes unrelated destinations and ports. Define the actual supported client range and scope.", "next": "verify"},
        {"label": "Allow TCP destination port 443 back toward the client address", "verdict": "error", "outcome": "The reply's destination is still wrong.", "explain": "Port 443 is the service destination for the request. The reply goes to the client's ephemeral port.", "next": "verify"},
        {"label": "Allow TCP destination port 49152 to client address 203.0.113.24/32", "verdict": "best", "outcome": "The observed reply is permitted narrowly.", "explain": "The response destination is the client's source port. A /32 limits this example to the observed client.", "next": "verify"}
      ]
    },
    "verify": {
      "prompt": "After the rule change, what confirms the correction without assuming all clients use the same port range?",
      "choices": [
        {"label": "Copy port 49152 to every client because this connection now works", "verdict": "error", "outcome": "One observed port is treated as universal.", "explain": "A single flow does not establish the ephemeral range used by all supported clients."},
        {"label": "Retest both directions, then derive production scope from supported clients", "verdict": "best", "outcome": "The rule and its production scope are checked.", "explain": "Verify the request and response, then use supported client configurations to set the range."},
        {"label": "Allow all outbound ports to every address and skip another test", "verdict": "error", "outcome": "The rule is broad and unverified.", "explain": "A broad allow exceeds the evidence and does not confirm the intended flow."}
      ]
    }
  }
}
```

A successful test of one client proves only that flow. For a production ACL, identify the supported operating systems and configured ephemeral ranges, inspect other required outbound traffic, and keep destinations limited to the service's actual clients. Then test a normal connection and confirm that unrelated traffic remains denied.

:::exam-lens Placing the control at the right layer

Objective 4.5 asks which control fits a described symptom. Read the symptom for what the traffic is, then pick the control that can see it. A subnet wide block on a port range is a network ACL task. A per instance port rule that must allow return traffic is a security group or network security group task. An attack that arrives as valid HTTP, such as injection or scraping, needs a web application firewall, and volumetric floods need DDoS protection at layers 3 and 4 plus a WAF for layer 7. The common wrong turn is answering that a network ACL is stateful, or expecting a network layer DDoS service to inspect request bodies.

:::
