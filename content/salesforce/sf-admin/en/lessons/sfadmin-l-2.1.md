---
id: sfadmin-l-2.1
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-2.1]
lang: en
title: Objects and fields in Object Manager
summary: "Create custom objects and fields with correct types, labels, and help text so data lands cleanly the first time."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-setup-and-objects/get-started-with-administrator-certification-prep
    title: "Get Started with Administrator Certification Prep (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Platform Administrator Certification", "Configuration and setup"]
  - url: https://trailhead.salesforce.com/content/learn/modules/lightning_app_builder/lightning_app_builder_intro
    title: "Get Started with the Lightning App Builder (Trailhead)"
    checked: 2026-12-11
    expect: ["Lightning App Builder", "Lightning page"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The service team tracks loaner equipment in a spreadsheet and asks for a custom object before the next audit. The administrator must create the object with the right field types, required fields only where the business truly requires them, and help text that stops the next wrong entry. A draft created in the change window with a text field holding dates would poison every report for a year, so field type choices carry the lesson.

## What you need to know

### Objects are tables with behaviour attached

A custom object defines records with standard fields such as owner, created date, and name, plus custom fields the org adds. Object settings control searchability, activity tracking, and sharing defaults. Creating the object in the wrong place or with the wrong singular and plural labels confuses every later screen, report, and API name. The API name is permanent in practice because integrations and reports reference it, so naming discipline at creation is worth minutes of care.

Choose display labels for humans and API names for the future. The API name outlives every label debate.

### Field types decide what bad data can exist

Text fields accept anything. Date fields reject invalid dates. Picklists constrain values to a known set. Number and currency fields enable arithmetic and reporting. A date stored as text sorts wrongly, filters wrongly, and breaks fiscal grouping. The equipment object needed a real date field for the due date and a picklist for condition, not two text fields that accepted whatever a tired user typed at midnight. Type choice is data quality decided at design time.

Pick the narrowest type the business rule allows. Text is the type of last resort, not the default.

### Required fields need a business owner per field

Marking a field required forces entry on create and edit through the interface, while integrations and imports feel the same constraint through validation. Overuse punishes users with blocked saves and workarounds in notes fields. The administrator agrees each required field with the process owner and writes the reason in help text. Due date and borrower were required. Serial number stayed optional at creation because vendors sometimes delay it, a decision recorded in the ticket instead of rediscovered during the audit.

Every required field needs a named business reason. Without one, the field becomes friction users route around.

### Help text and field descriptions prevent repeat tickets

Inline help text guides the person typing. Field descriptions guide the next administrator and the report builder. Both belong in the build, not in a follow up ticket. A condition picklist with help text defining each value stopped three wrong entries in the first week. Descriptions also protect the org during staff turnover, because the next admin reads intent from the field itself instead of reverse engineering a spreadsheet nobody owns any more.

Write help text for typists and descriptions for builders. Both are part of the field, not documentation extras.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the loaner equipment object build and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Build the loaner equipment object with disciplined types and prove entry behaviour.

1. Create the custom object with final labels and a clean API name before adding fields.
2. Add a date field for due date, a picklist for condition, and a lookup to the borrower account.
3. Mark only borrower and due date required, each with help text stating the business reason.
4. Write field descriptions that define each picklist value for report builders.
5. Create one record as a standard user and confirm wrong type entries are rejected.

```sql
SELECT Id, Equipment_Name__c, Borrower__c, Due_Date__c, Condition__c FROM Equipment__c WHERE Due_Date__c <= TODAY() LIMIT 20
DESCRIBE Equipment__c
```

The query reads the object the way reports will. Due_Date__c compares as a real date, so overdue equipment lists correctly. Condition__c filters as a picklist value instead of free text. DESCRIBE in a developer tool shows the field definitions the build created. The point for the exam is type first: every downstream filter, report grouping, and validation rule inherits the types chosen here.

| Field need | Correct type | Trap avoided |
|---|---|---|
| Due date for overdue lists | Date | Text sorting and invalid dates |
| Condition values | Picklist | Free text variants in reports |
| Borrower link | Lookup to Account | Typed names that never match |
| Serial number sometimes late | Text, optional | Blocked saves while vendor delays |

## Common pitfalls

- **Defaulting every field to text.** Dates and amounts then sort and sum wrongly forever. Choose narrow types.
- **Marking everything required.** Users route around friction into notes fields. Require only with a business reason.
- **Renaming API names later.** Integrations and reports break silently. Commit the API name carefully at creation.
- **Skipping help text.** The next wrong entry becomes the next ticket. Write guidance into the field.
- **Testing only as admin.** Standard user entry exposes required and type behaviour admins miss. Prove with a real entry.

## Exam focus

- Create objects with deliberate labels and permanent API names.
- Choose the narrowest field type the business rule allows.
- Require fields only with a recorded business reason and help text.
- Write descriptions so the next builder inherits intent.

## Summary

- **Objects are tables with behaviour attached**: A custom object defines records with standard fields such as owner, created date, and name, plus custom fields the org adds.
- **Field types decide what bad data can exist**: Text fields accept anything.
- **Required fields need a business owner per field**: Marking a field required forces entry on create and edit through the interface, while integrations and imports feel the same constraint through validation.
- **Help text and field descriptions prevent repeat tickets**: Inline help text guides the person typing.
- Prove the end state as an affected user and record before and after values in the ticket.
