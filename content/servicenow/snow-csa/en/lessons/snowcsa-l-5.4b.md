---
id: snowcsa-l-5.4b
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-5.4]
lang: en
title: "Apply the CSDM data model to CMDB design"
summary: "Place CMDB data in the correct CSDM domains and classes, and explain why model conformance makes products work together."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/servicenow-platform/common-service-data-model-csdm/csdm-landing-page.html
    title: "Common Service Data Model (CSDM) (ServiceNow Docs)"
    checked: 2026-12-17
    expect: ["the CSDM is the data model that admins should follow"]
  - url: https://www.servicenow.com/docs/r/servicenow-platform/common-service-data-model-csdm/csdm-conceptual-model.html
    title: "CSDM data domains (ServiceNow Docs)"
    checked: 2026-12-17
    expect: ["configuration items (CIs) and relationships between CIs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Architecture audit: executive dashboards show Business Services with zero linked infrastructure components, while technical teams maintain thousands of server CIs that never roll up to any Service Offering. The CMDB is populated, yet ITSM, ITOM, and Service Portfolio features cannot connect the dots because the estate skipped the **Common Service Data Model (CSDM)** layers in the middle.
:::

## Why CSDM is a framework, not a plugin to install

The **Common Service Data Model (CSDM)** is the standard, shared data framework that prescribes **which CMDB tables store which service entities** and **how those tables relate**. CSDM is not a paid SKU, separate module, or plugin you activate to fix bad data automatically; rather, it is the architectural contract that ServiceNow applications (ITSM, ITOM Visibility and Health, Strategic Portfolio Management, Customer Service Management, and Security Operations) depend on out of the box.

When an organization invents custom CMDB classes for applications, stores Business Applications directly inside Business Service tables, or omits intermediate service layers, cross-product reporting fails silently. Incident forms cannot roll server outages up to impacted business offerings, Event Management alerts cannot identify which customer service just degraded, and Change risk engines miss production dependencies until an engineer discovers them mid-outage.

## The CSDM domains and Foundation layer

CSDM organizes records according to their **role in the service lifecycle**, anchored underneath by shared **Foundation** data used by every domain:

| CSDM layer / domain | Representative tables & concepts | Purpose | Symptom when skipped |
|---|---|---|---|
| **Foundation** | Companies, Locations, Users, Groups, Contracts, Departments | Core reference context shared by every domain | CIs lack owners, support groups, or locations; routing and reporting fail |
| **Design / Planning** | Business Capability, Business Application (`cmdb_ci_business_app`) | Architectural intent and portfolio planning (not operational incidents) | No trace from strategic applications to running deployments |
| **Manage Technical Services** | Technical Service, Technical Service Offering, Dynamic CI Groups | How IT teams operate and support underlying infrastructure stacks | Servers and databases exist in isolation with no owning technical service |
| **Service Delivery (Build / Run)** | Application Service (`cmdb_ci_service_auto` / service instances), Infrastructure CIs | Operational running instances (PROD vs TEST) linking infrastructure to services | Incidents cannot map a failing server to the specific running service instance |
| **Sell / Consume** | Business Service (`cmdb_ci_service`), Business Service Offering, Service Portfolio | What end users and customers request, subscribe to, and measure SLAs against | Consumption dashboards float without real underlying operational components |

### Ownership and governance across domains

CSDM also clarifies **who owns which data**, preventing Operations from inventing strategic portfolios or Enterprise Architects from editing live server attributes:

- **Foundation data** (`sys_user`, `sys_user_group`, `cmn_location`, `core_company`, `cmn_cost_center`) is maintained by Platform Administration and HR/Finance sync pipelines. Without reliable Support Groups and Locations, even a flawlessly mapped server cannot route an auto-generated Incident to the right team.
- **Design domain** records (`cmdb_ci_business_app`) belong to Enterprise Architects and Application Portfolio owners who track business criticality, software lifecycle stage, and architecture compliance.
- **Manage Technical Services** records (`cmdb_ci_service_technical`, Technical Service Offerings, and **Dynamic CI Groups**) belong to Infrastructure and Platform Operations leads. Notice how powerful **Dynamic CI Groups** (`cmdb_ci_query_based_service`) are here: instead of manually linking 1,500 Linux servers one by one to a patching team, a Dynamic CI Group uses a saved CMDB Group query (such as *All active Linux servers in EU-West Production*) to bind those CIs dynamically to a Technical Service Offering, propagating Support Group and Change Approval ownership cleanly.
- **Service Delivery** records (Application Services and discovered CIs) reflect live operational reality discovered by ITOM Discovery, Service Mapping, or Service Graph Connectors.
- **Sell / Consume** records (Business Services and Business Service Offerings) belong to Service Owners who define catalog exposure, Gold/Silver SLA commitments, and subscriber visibility on Employee Center.

## Bridging Design to Consumption with Service Instances

One of the highest-frequency CMDB modeling errors is linking a **Business Application** (logical design record, such as *"SAP ERP"*) directly to raw Linux servers, or allowing Service Desk agents to select a Business Application in the `Service` field on an Incident or Change Request. In CSDM, a **Business Application** represents the conceptual application across all environments and is **not an operational CI** for tickets or alerts.

Instead, each deployed environment (such as *"SAP ERP Production EU"* versus *"SAP ERP UAT"*) is modeled as an **Application Service** (service instance). That Application Service sits right at the bridge: it connects downward to the specific servers, databases, and load balancers hosting that environment, connects upward via `Consumes::Consumed by` to the **Business Application** for portfolio visibility, and feeds upward via `Depends on::Used by` into the **Business Service Offering** that end users see on Service Portal and Incident forms.

```text
Expected end-to-end traceability chain:
Business Service -> Business Service Offering -> Application Service (Instance) -> Server / DB CI
                                                         ^
                                         Consumes / Operationalized from
                                                         |
                                               Business Application (Design)
```

Walking that chain in both directions demonstrates why strict table separation matters: when `pay-db-01` fires a critical database alert at 03:00, Event Management and Dependency Views walk upward to the exact **Production Application Service** (immediately telling responders that Production, not UAT, is degraded), trace across to the **Business Service Offering** (*Online Customer Checkout (Gold Tier)*) to determine outage severity and SLA breach risk, and simultaneously report reliability trends back to the **Business Application** owner. Meanwhile, patching the underlying OS hosts still stays cleanly grouped under the **Technical Service Offering** (*Linux Platform Support*) via Dynamic CI Groups without breaking business impact paths.

## Validating conformance with CSDM Data Foundations

Never certify CSDM alignment from an architecture slide deck alone. Install and review the **CMDB and CSDM Data Foundations Dashboards** (available to inspect conformance metrics continuously against live instance tables) and execute remediation strictly in ServiceNow's phased maturity sequence:

1. **Foundation first**: cleanse Users, Groups (ensuring active managers and group types), Locations, Companies, and Product Models so every subsequent CI has valid ownership references.
2. **Crawl (Core CMDB + Application Services)**: classify hardware, databases, and applications in their canonical CMDB classes, create **Application Services** for critical production workloads, link them to underlying infrastructure CIs, and connect each Application Service to its parent **Business Application**.
3. **Walk (Technical Services)**: stand up **Technical Services**, **Technical Service Offerings**, and **Dynamic CI Groups** so infrastructure operations teams gain ownership visibility, automated Incident routing, and maintenance-window governance across server and database fleets.
4. **Run / Fly (Business Consumption & Portfolio)**: establish **Business Services** and **Business Service Offerings**, bind Catalog Items and SLA commitments to Offerings, and connect **Business Capabilities** at the top for end-to-end executive portfolio and value-stream analytics.

Review the CSDM Data Foundations metrics on a recurring schedule with CMDB and Service Owners so failed relationship indicators (such as Business Applications lacking Application Services or CIs missing support groups) enter tracked backlog sprints rather than accumulating silently.

:::warning Never rename tables to fake CSDM alignment
Renaming a custom table's label to "Application Service" or repurposing `cmdb_ci_service` for conceptual design records does not make ServiceNow products recognize your hierarchy. Out-of-box workflows, Event Management, Change Impact Calculation, and Portfolio dashboards query the exact canonical CSDM tables (`cmdb_ci_business_app`, `cmdb_ci_service_auto`, `cmdb_ci_service`, `service_offering`) and relationship types (`Depends on::Used by`, `Consumes::Consumed by`). Migrate misclassified records into the prescribed tables class by class.
:::

:::predict Predict the audit gap: a team populates 5,000 Linux server CIs and creates 20 Business Services, skipping Foundation support groups and Application Services completely. Which two CSDM capabilities fail immediately?
**1. Automatic incident/change routing and ownership fail** because Foundation data (support groups, locations, owners) is missing. **2. End-to-end service impact traceability fails** because no Application Service / service instance layer bridges the raw Linux servers to the Business Services and Offerings.
:::

:::exam-lens CSA CSDM checkpoints
- **CSDM is a prescriptive data model framework**, not a paid plugin or standalone app; ServiceNow products assume your CMDB follows its canonical tables and relationship types.
- **Foundation data** (Users, Groups, Locations, Companies) underpins every CSDM domain and must be healthy before Crawl/Walk/Run adoption.
- Distinguish **Business Application** (`cmdb_ci_business_app`, design/portfolio record, non-operational) from **Application Service** (running operational instance such as PROD vs DEV where incidents and changes happen) and **Business Service Offering** (end-user consumption and SLA layer).
- Use **Dynamic CI Groups** under **Technical Service Offerings** to manage large infrastructure groups dynamically, and validate progress continuously via the **CSDM Data Foundations Dashboard**.
:::
