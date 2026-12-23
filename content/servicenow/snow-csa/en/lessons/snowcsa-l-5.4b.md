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

The **Common Service Data Model (CSDM)** is the standardized ServiceNow data model that prescribes **which CMDB tables store which service entities** and **how those tables relate**. CSDM is not a separate application or SKU you purchase; it is the shared blueprint that ServiceNow products (ITSM, ITOM, SPM, SecOps, CSM) expect out of the box.

When an organization invents custom tables or stores Business Applications directly inside Business Service tables, every newly activated ServiceNow product breaks or demands expensive custom scripts to bridge the gap.

## The CSDM domains and Foundation layer

CSDM organizes records by their **role in the service lifecycle**, anchored by shared **Foundation** data:

| CSDM layer / domain | Representative tables & concepts | Purpose | Symptom when skipped |
|---|---|---|---|
| **Foundation** | Companies, Locations, Users, Groups, Contracts, Departments | Core reference context shared by every domain | CIs lack owners, support groups, or locations; routing and reporting fail |
| **Design / Planning** | Business Capability, Business Application (`cmdb_ci_business_app`) | Architectural intent and portfolio planning (not operational incidents) | No trace from strategic applications to running deployments |
| **Manage Technical Services** | Technical Service, Technical Service Offering, Dynamic CI Groups | How IT teams operate and support underlying infrastructure stacks | Servers and databases exist in isolation with no owning technical service |
| **Service Delivery (Build / Run)** | Application Service (`cmdb_ci_service_auto` / service instances), Infrastructure CIs | Operational running instances (PROD vs TEST) linking infrastructure to services | Incidents cannot map a failing server to the specific running service instance |
| **Sell / Consume** | Business Service (`cmdb_ci_service`), Business Service Offering, Service Portfolio | What end users and customers request, subscribe to, and measure SLAs against | Consumption dashboards float without real underlying operational components |

## Bridging Design to Consumption with Service Instances

One of the most frequent CMDB modelling errors is linking a **Business Application** (logical design record, such as "SAP ERP") directly to raw servers or opening incidents directly against the Business Application instead of the running **Application Service / Service Instance** (such as "SAP ERP Production EU").

```text
Expected end-to-end traceability chain:
Business Service -> Business Service Offering -> Application Service (Instance) -> Server / DB CI
                                                         ^
                                         Consumes / Operationalized from
                                                         |
                                               Business Application (Design)
```

Walking that chain in both directions proves conformance: an outage on a database CI traces upward to the exact **Application Service** (Production, not Dev), which traces to the impacted **Business Service Offering** and its SLA commitments.

## Validating conformance with CSDM Data Foundations

Do not declare CSDM conformance from an architecture slide deck. Use the **CMDB and CSDM Data Foundations Dashboards** to run automated checks across your actual instance data, then remediate in phased order:

1. **Foundation first**: populate clean Users, Groups, Locations, Companies, and Support Groups.
2. **Crawl (Core CMDB + Application Services)**: link running infrastructure CIs to Application Services and tie them to Business Applications.
3. **Walk (Technical Services)**: group infrastructure under Technical Services and Technical Service Offerings.
4. **Run / Fly (Business Consumption & Portfolio)**: connect Business Services, Offerings, Catalog Items, and portfolio metrics end to end.

:::warning Never rename tables to fake CSDM alignment
Renaming a custom table's label to "Application Service" does not make ServiceNow products recognize it. Out-of-the-box workflows, Event Management, Change Impact, and Portfolio dashboards query the exact canonical CSDM tables and relationship types. Migrate data into the prescribed tables class by class.
:::

:::predict Predict the audit gap: a team populates 5,000 Linux server CIs and creates 20 Business Services, skipping Foundation support groups and Application Services completely. Which two CSDM capabilities fail immediately?
**1. Automatic incident/change routing and ownership fail** because Foundation data (support groups, locations, owners) is missing. **2. End-to-end service impact traceability fails** because no Application Service / service instance layer bridges the raw Linux servers to the Business Services and Offerings.
:::

:::exam-lens CSA CSDM checkpoints
- **CSDM is a prescriptive data model**, not a paid plugin or standalone app; ServiceNow products assume your CMDB follows its tables and relationships.
- **Foundation data** (Users, Groups, Locations, Companies) underpins every CSDM domain and must be healthy first.
- Distinguish **Business Application** (design/portfolio record, non-operational) from **Application Service** (running operational instance such as PROD vs DEV where incidents and changes happen).
- Validate progress using the **CSDM Data Foundations Dashboard** and adopt incrementally (Foundation -> Crawl -> Walk -> Run).
:::
