---
id: ccsp-l-3.2
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-3.2]
lang: en
title: "Designing a secure data center"
summary: "How secure data centers are designed for cloud services: logical design with tenant partitioning and access control, physical design with location and build-or-buy decisions, environmental design (HVAC, multi-vendor connectivity) and resilience of power, cooling and connectivity."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/final
    title: "NIST SP 800-53 Rev. 5 (physical and environmental protection)"
    checked: 2026-11-24
    expect: ["security and privacy controls"]
  - url: https://csrc.nist.gov/pubs/sp/800/34/r1/final
    title: "NIST SP 800-34 Rev. 1, Contingency Planning Guide"
    checked: 2026-11-24
    expect: ["contingency planning"]
  - url: https://www.iso.org/standard/27001
    title: "ISO/IEC 27001"
    checked: 2026-11-24
    expect: ["27001"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A government agency decides to build a private cloud for classified-adjacent workloads that cannot go to public providers, and a regional cloud provider wants to expand into a new country. Both need data center designs that are secure and resilient. The agency's CISO asks the cloud security architect to define requirements for the facility, its location, environmental systems and logical separation of tenants, and to explain when it is better to build, lease colocation space or buy from a provider.
:::

## What you need to know

### Logical design

- **Tenant partitioning**: separate tenants through virtualization, network segmentation (VLANs, VXLAN, VRFs), separate storage pools or encryption keys per tenant, and for high-assurance needs, dedicated hardware.
- **Access control**: role-based access to management systems, separation between operations staff and tenant data, privileged access management, and logging of all administrative access.
- **Management networks** isolated from tenant traffic; out-of-band access for operations.
- **Secure configuration** baselines for hypervisors, switches and storage controllers.

### Physical design

- **Location**: avoid flood plains, earthquake zones, flight paths and hazardous neighbors; consider political stability, legal jurisdiction, proximity to staff, latency to users, and availability of power and network carriers. A secondary site should be far enough away to avoid the same regional disaster.
- **Build or buy**: building a data center gives full control but costs years and capital; leasing **colocation** space provides facility services while the customer controls its racks; buying cloud services moves the facility responsibility to the provider. The decision weighs control, compliance, cost, time and expertise.
- **Perimeter and building security**: fences, bollards, controlled entry points, guards, cameras, mantraps, badge and biometric access, visitor procedures, and zones with increasing restriction (lobby, operations, data hall, cages).

### Environmental design

- **HVAC**: cooling capacity with redundancy, hot and cold aisle containment, temperature and humidity monitoring within ranges recommended by industry guidance (such as ASHRAE).
- **Fire detection and suppression**: early smoke detection and suppression suited to electronics (gaseous clean agents or pre-action sprinklers).
- **Water and leak detection**.
- **Multi-vendor pathway connectivity**: network connectivity from several carriers entering through physically separate paths (different conduits and building entry points), so one cut cable does not isolate the site.

### Resilient design

- **Power**: multiple utility feeds where possible, uninterruptible power supplies, generators with fuel for days and fuel supply contracts, automatic transfer switches, and redundancy models such as N+1 or 2N.
- **Cooling** redundancy to match.
- **Connectivity** redundancy with diverse carriers and routes.
- **Tier ratings** from industry bodies describe redundancy and maintainability levels; they help compare facilities.
- **Testing**: regular generator load tests, failover tests and maintenance without downtime (concurrent maintainability).

### Evaluating a provider's facilities

Most organizations never build a data center; they evaluate the facilities of their cloud and colocation providers. Use the same structure as a design: location risks, perimeter and building security, data hall access, environmental controls, power and cooling redundancy, carrier diversity, and testing records. Evidence comes from certifications (ISO/IEC 27001 with the facilities in scope), SOC 2 reports with physical controls, tier certifications for the facility design, and site visits where the contract allows them. Ask specifically how the provider separates customer areas, how it handles maintenance that affects redundancy, how much fuel it holds, and how it communicates facility incidents. For public cloud, physical visits are usually not allowed; rely on reports and on the provider's regional design, such as several isolated zones per region.

### Physical security and staff

People are part of facility security: background checks for staff with physical access, training, clear procedures for deliveries and contractors, and termination of access the same day someone leaves. Logs of physical access should be kept and reviewed, just like logical access logs.

## How it works in practice

The architect's requirements for the agency's private cloud:

| Area | Requirement |
|---|---|
| Location | Two sites at least 100 km apart, outside flood zones, in national territory |
| Build or buy | Colocation in a certified government-approved facility for site 1 (faster), purpose-built site 2 in year 3 |
| Perimeter | Fenced, vehicle barriers, 24x7 guards, mantrap entry with badge and PIN, visitor escort |
| Data hall | Locked cages per security zone, cameras with 90-day retention, two-person rule for cage access |
| Power | 2N UPS, N+1 generators with 72 hours of fuel, two utility feeds |
| Cooling | N+1 cooling units, hot aisle containment, monitored temperature and humidity |
| Connectivity | Three carriers, two physically separate building entries |
| Logical | Tenant workloads in separate virtual networks and storage encryption keys; management network out-of-band; admin access through a PAM system with session recording |
| Testing | Monthly generator test under load, yearly full failover between sites |

For the regional provider, the same structure becomes part of its compliance program, with evidence for auditors and customers (certifications, test records, visitor logs).

### Shared facilities and customer assurance

Customers of colocation and cloud providers cannot inspect every control. Contracts should grant audit rights or access to third-party reports, define incident and change notifications for facility events, and specify maintenance windows. For the most sensitive workloads, customers may require dedicated cages, their own locks and their own camera coverage within the shared facility.

### Worked example: facility resilience

A service depends on a small on-premises network room that connects to cloud workloads. Its risk review should include access authorization, environmental monitoring, power, connectivity, and recovery arrangements. A second circuit is useful only if its physical path and provider dependencies are sufficiently independent for the event being considered. UPS capacity should cover the intended transition, and generator or failover procedures need assigned operators and recorded results. Water sensors and temperature alerts are meaningful only when someone receives and acts on them. Facility access records should be reviewed against current staff and contractor assignments. The recovery plan names the services that must return first and the dependencies required to restore them. A tabletop can expose unclear decision authority; a controlled technical exercise can verify that the documented sequence works. Capture findings, owners, and due dates so that resilience claims remain tied to evidence.

:::predict A facility has two cloud connections from different carriers. Both cables use one building entrance. Which failure should the continuity exercise cover?
Model loss of that entrance, identify which services would lose both routes and test the approved alternate path during a controlled window. Require evidence of physical route diversity before counting the connections as independent. Two carrier contracts cannot resolve a shared conduit failure.
:::

:::warning Common pitfalls
- **Choosing a site for cost alone.** Natural hazards and jurisdiction matter. Assess location risks.
- **Two carriers in the same conduit.** One excavator isolates the site. Require diverse physical paths.
- **Generators never tested under load.** They fail when needed. Test regularly.
- **Weak separation between tenants and operators.** Staff can reach tenant data. Separate duties and log access.
- **Secondary site too close.** A regional event takes out both. Keep enough distance.
- **No visitor control.** Contractors and visitors become a risk. Escort and log.
- **Relying on certificates without checking scope.** A facility certificate may not cover the building or services you use. Read the scope and dates.
- **No same-day removal of physical access.** Former staff keep badges. Tie physical access to HR leaver processes.
:::

:::exam-lens Exam focus
- Design logical separation: tenant partitioning, access control, management networks.
- Choose locations and decide between build, colocation and buy.
- Specify environmental controls (HVAC, fire, water) and multi-vendor connectivity.
- Design resilient power, cooling and connectivity, and test them.
:::

## Summary

- Secure data centers combine logical, physical and environmental design.
- Location affects hazards, jurisdiction and latency.
- Build, lease or buy depending on control, cost, time and compliance.
- Redundant power, cooling and diverse connectivity provide resilience.
- Test facilities regularly and document evidence for assurance.
