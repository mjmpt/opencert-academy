# OpenCert Academy

[OpenCert Academy](https://opencertacademy.org/) offers free, multilingual IT certification courses. Choose an exam, follow its objectives through worked examples, and test yourself with timed practice questions. Each lesson and question links to official documentation. You can study without an account and keep your progress on your device.

[![OpenCert Academy catalog in dark mode with study tools and suggested starting points](docs/screenshots/home.png)](https://opencertacademy.org/en/)

**For offline study**, save a course from its page while online. Your browser keeps the course and your progress on this device. Use the website for current courses. GitHub releases contain older versions.

The catalog covers cloud, virtualization, networking, security, AI, software development and business certifications. Every lesson and every practice question is written from public vendor documentation, mapped to the official exam objectives and linked to its sources. No exam dumps, no recalled questions, no paywall for learning.

## Why it exists

Certification prep is expensive, and most of it is English only. A help desk technician in São Paulo, a cloud engineer in Seoul or a student in Cairo pays the same price for a course they read in a second language, while the vendor already offers the exam in theirs. Cheap alternatives are often dump sites that leak real exam questions: they break vendor agreements and teach people to memorize instead of understand.

OpenCert Academy aims to be the honest, free option:

- **Free to learn.** Lessons, checkpoint quizzes and timed practice exams cost nothing.
- **Private, no account.** Progress stays in your browser. No sign-in, no email, no cloud, no tracking.
- **Works offline.** Save a course in the browser and study it without a connection.
- **Course languages.** Choose your language in the site menu. Where translations are available, use the catalog language filter to find them. Each course page lists active study and exam languages separately. When a vendor withdraws an exam language, saved links to published lessons and practice questions stay available. The archive notice gives the last exam date.
- **Traceable content.** Every item names an exam objective ID and at least one official documentation URL. A link checker fetches those URLs and confirms the expected phrases are still there.

## Use it in your browser

Open **https://opencertacademy.org/** in any current browser (Chrome, Edge, Firefox, Safari), on a computer or a phone. Nothing to install and nothing to pay. The site is a set of plain files served by GitHub Pages; it has no server code and no database.

- **Your progress stays in your browser.** Lessons you mark as done and your practice results are stored on your device (browser storage), never sent anywhere. The site asks the browser to keep this storage permanently.
- **Keep a backup file.** On **My progress**, save your progress to a small file and load it back on another browser or computer. The site reminds you every week if you have not saved, and warns you when the browser may not keep your data (private windows, storage turned off, low space). Clearing your browser data removes the progress, so keep the file.

### Learning dashboard

Open **Dashboard** or choose **Learning dashboard** on a course page. Set an optional exam date, minutes per study day and a weekly goal. The dashboard starts with 30 minutes and five days a week. It estimates the reading pace needed before the exam, using the remaining lesson times. Allow extra time for labs and practice.

Today's plan links to unfinished practice, due questions, lessons and labs. The dashboard shows recent scores, results by domain and objective, and outstanding labs. Preparation averages the share of lessons completed, the share of labs completed where available, and the share of the question bank last answered correctly with confidence. It is a study indicator, not an exam score prediction.

Schedules and lab completions stay in your browser and travel with new progress backups. Earlier backups still load. To include lab completions from an earlier version, create a fresh backup on the device where you completed them. Save a course again while online to update an older offline copy.

### Career roadmaps

Open **Paths** and choose one of 18 career goals. Pick a starting stage and a course at each step. The planner uses saved lessons and shared skills to suggest a next course. Compare two certifications for reading time, progress, skill overlap and vendor requirements. Shared skills never mark another course complete. Save one roadmap on this device and return to it from **My courses**.

### Practical projects

Each current course has three troubleshooting tickets, two advanced changes and a final project. Choose repairs for the simulated settings and test the result. A hint and a related lesson are available before the solution. If you view the solution, reset the project and complete it independently to record completion. These exercises simulate decisions in the browser. They do not execute commands or change a real environment.

Project completions and the saved roadmap travel with your progress backup. Projects count toward study activity. They do not change the preparation formula. Save a course again to refresh its offline materials. The planner works offline with a saved course. Save each additional course you want to open offline.

### Course quality and coverage

On **Paths**, expand **Course quality and coverage** to search the catalog. The coverage column counts objectives with both a lesson and a question. Open a course for its objective table, recorded reviews, source links and registry date. A missing lab may be appropriate for a conceptual objective. A registry check does not verify each lesson or answer. Translated editions show structural matches to English. A match does not establish translation accuracy.

### Personalized practice

Open a course and choose **Personalized practice** in the practice section. Start with a short assessment or choose a domain, objective and question count. Recommended review puts due questions first, then unseen questions from weaker objectives, followed by other unseen questions. You can also practice only your mistakes or browse the mistake notebook for explanations and related lessons.

After you finish a session, missed and skipped questions are due immediately. A correct answer marked unsure returns in one day. Confident answers at scheduled reviews move through intervals of 1, 3, 7, 14 and 30 days. The counts describe your practice history, not your chances of passing an exam.

Your browser keeps each question's latest review state even when older full attempts leave the 40-attempt history. Progress backups include these records and confidence choices. Older backups can still supply results from the attempts they contain.

### Save a course for offline study

1. While online, open the course in your preferred language and choose **Save this course for offline use**.
2. Wait for the confirmation, then bookmark the course page.
3. Open that bookmark in the same browser on the same device to read lessons and take practice exams offline.

Clearing site data removes saved courses and progress. A progress backup restores your study record. Save the courses again while online to restore the lessons and practice exams.

## What is in the repository today

| Catalog | Coverage |
|---|---|
| Courses | 134 current courses and one retired course across 33 vendor catalogs |
| Lessons | 16,406 including 4,315 English originals |
| Practice questions | 49,001 across all course languages, including saved-attempt records |
| Course languages | 14 including English, Arabic, Chinese (Simplified and Traditional), French, German, Indonesian, Italian, Japanese, Korean, Polish, Portuguese (Brazil), Russian and Spanish |
| Interface languages | 17, including right-to-left Arabic and Urdu |

| Vendor | Courses |
|---|---|
| AWS | [AIF-C01](content/aws/aif-c01/en/intro.md), [AIP-C01](content/aws/aip-c01/en/intro.md), [DEA-C01](content/aws/aws-data-engineer/en/intro.md), [DOP-C02](content/aws/aws-devops-pro/en/intro.md), [SCS-C03](content/aws/aws-security-specialty/en/intro.md), [CLF-C02](content/aws/clf-c02/en/intro.md), [DVA-C03](content/aws/dva-c03/en/intro.md), [DVA-C02 (retired)](content/aws/dva-c02/en/intro.md), [MLA-C02](content/aws/mla-c02/en/intro.md), [SAA-C03](content/aws/saa-c03/en/intro.md), [SAP-C03](content/aws/sap-c03/en/intro.md), [SOA-C03](content/aws/soa-c03/en/intro.md) |
| C++ Institute | [CPA-21-02](content/cpp-institute/cpa/en/intro.md), [CPE-20-01](content/cpp-institute/cpe/en/intro.md) |
| Cisco | [200-901 (CCNA Automation)](content/cisco/ccna-auto/en/intro.md), [200-201](content/cisco/cbrops/en/intro.md), [200-301](content/cisco/ccna-v2/en/intro.md), [100-150](content/cisco/ccst-net/en/intro.md), [350-401](content/cisco/encor/en/intro.md) |
| CompTIA | [CompTIA A+](content/comptia/aplus/en/intro.md), [CompTIA Cloud+](content/comptia/cloudplus/en/intro.md), [CompTIA Cybersecurity Analyst (CySA+) V4](content/comptia/cysa/en/intro.md), [CompTIA Linux+ (V8)](content/comptia/linuxplus/en/intro.md), [CompTIA Network+](content/comptia/netplus/en/intro.md), [CompTIA PenTest+ (V3)](content/comptia/pentestplus/en/intro.md), [CompTIA SecAI+ (V1)](content/comptia/secaiplus/en/intro.md), [CompTIA Security+ (V8)](content/comptia/secplus-v8/en/intro.md), [CompTIA SecurityX (CAS-005)](content/comptia/securityx/en/intro.md) |
| Databricks | [Databricks Certified Data Engineer Associate](content/databricks/databricks-data-engineer-associate/en/intro.md), [Databricks Certified Generative AI Engineer Associate](content/databricks/dbx-genai/en/intro.md), [Databricks Certified Machine Learning Professional](content/databricks/databricks-machine-learning-professional/en/intro.md) |
| FinOps Foundation | [FOCP](content/finops-foundation/focp/en/intro.md) |
| GitHub | [GH-200](content/github/github-actions/en/intro.md), [GH-100](content/github/github-admin/en/intro.md), [GH-500](content/github/github-advanced-security/en/intro.md), [GH-300](content/github/github-copilot/en/intro.md), [GH-900](content/github/github-foundations/en/intro.md) |
| Google | [Generative AI Leader](content/google/gcp-gail/en/intro.md) |
| Google Cloud | [Professional Cloud Developer](content/google-cloud/gcp-pcd/en/intro.md), [Associate Cloud Engineer](content/google-cloud/gcp-ace/en/intro.md), [Cloud Digital Leader](content/google-cloud/gcp-cdl/en/intro.md), [Professional Cloud Architect](content/google-cloud/gcp-pca/en/intro.md), [Professional Cloud Database Engineer](content/google-cloud/gcp-pcdb/en/intro.md), [Professional Cloud Security Engineer](content/google-cloud/gcp-pcse/en/intro.md), [Professional Data Engineer](content/google-cloud/gcp-pde/en/intro.md), [Professional Machine Learning Engineer](content/google-cloud/gcp-pmle/en/intro.md), [Professional Cloud DevOps Engineer](content/google-cloud/google-cloud-devops-pro/en/intro.md), [Professional Cloud Network Engineer](content/google-cloud/google-cloud-network-engineer/en/intro.md), [Associate Data Practitioner](content/google-cloud/google-data-practitioner/en/intro.md) |
| HPE Aruba Networking | [HPE3-U01](content/hpe/hpe3-u01/en/intro.md), [HPE6-A85](content/hpe/hpe6-a85/en/intro.md), [HPE6-A86](content/hpe/hpe6-a86/en/intro.md) |
| HashiCorp | [HashiCorp Certified: Terraform Associate (004)](content/hashicorp/terraform-004/en/intro.md), [HashiCorp Certified: Terraform Authoring & Operations Advanced](content/hashicorp/terraform-advanced/en/intro.md), [HashiCorp Certified: Vault Operations Advanced](content/hashicorp/vault-advanced/en/intro.md), [HashiCorp Certified: Vault Associate](content/hashicorp/vault-associate/en/intro.md) |
| IAPP | [CIPP/E](content/iapp/cippe/en/intro.md) |
| ISACA | [CISA](content/isaca/cisa/en/intro.md), [CISM](content/isaca/cism/en/intro.md), [CRISC](content/isaca/crisc/en/intro.md) |
| ISC2 | [CC](content/isc2/isc2-cc/en/intro.md), [CCSP](content/isc2/isc2-ccsp/en/intro.md), [CGRC](content/isc2/isc2-cgrc/en/intro.md), [CISSP](content/isc2/isc2-cissp/en/intro.md), [SSCP](content/isc2/isc2-sscp/en/intro.md) |
| ISTQB | [CTFL v4.0](content/istqb/istqb-ctfl/en/intro.md) |
| JS Institute | [JSA-41-01](content/js-institute/jsa/en/intro.md), [JSE-40-01](content/js-institute/jse/en/intro.md) |
| Juniper | [Automation and DevOps, Associate (JNCIA-DevOps)](content/juniper/jncia-devops/en/intro.md), [Junos, Associate (JNCIA-Junos)](content/juniper/jncia-junos/en/intro.md), [Mist AI, Associate (JNCIA-MistAI)](content/juniper/jncia-mistai/en/intro.md), [Enterprise Routing and Switching, Specialist (JNCIS-ENT)](content/juniper/jncis-ent/en/intro.md), [Security, Specialist (JNCIS-SEC)](content/juniper/juniper-jncis-sec/en/intro.md) |
| Linux Foundation | [CBA](content/linux-foundation/cba/en/intro.md), [CCA](content/linux-foundation/cilium-cca/en/intro.md), [CKA](content/linux-foundation/cka/en/intro.md), [CKAD](content/linux-foundation/ckad/en/intro.md), [CKS](content/linux-foundation/cks/en/intro.md), [OTCA](content/linux-foundation/cncf-otca/en/intro.md), [CNPA](content/linux-foundation/cnpa/en/intro.md), [CNPE](content/linux-foundation/cnpe/en/intro.md), [CGOA](content/linux-foundation/gitops-cgoa/en/intro.md), [ICA](content/linux-foundation/istio-ica/en/intro.md), [KCA](content/linux-foundation/kca/en/intro.md), [KCNA](content/linux-foundation/kcna/en/intro.md), [KCSA](content/linux-foundation/kubernetes-kcsa/en/intro.md), [LFCS](content/linux-foundation/lfcs/en/intro.md), [PCA](content/linux-foundation/pca-prom/en/intro.md) |
| Linux Professional Institute | [DevOps Tools Engineer](content/lpi/lpi-devops-200/en/intro.md), [Web Development Essentials](content/lpi/lpi-web/en/intro.md) |
| Microsoft | [AI-103](content/microsoft/ai-103/en/intro.md), [AI-200](content/microsoft/ai-200/en/intro.md), [AI-300](content/microsoft/ai-300/en/intro.md), [AI-901](content/microsoft/ai-901/en/intro.md), [AZ-104](content/microsoft/az-104/en/intro.md), [AZ-305](content/microsoft/az-305/en/intro.md), [AZ-700](content/microsoft/az-700/en/intro.md), [AZ-802 (Windows Server and Hyper-V)](content/microsoft/az-802/en/intro.md), [AZ-900](content/microsoft/az-900/en/intro.md), [PL-300](content/microsoft/pl-300/en/intro.md), [SC-100](content/microsoft/sc-100/en/intro.md), [SC-200](content/microsoft/sc-200/en/intro.md), [SC-300](content/microsoft/sc-300/en/intro.md), [SC-500](content/microsoft/sc-500/en/intro.md), [SC-900](content/microsoft/sc-900/en/intro.md), [AB-900](content/microsoft/ab-900/en/intro.md), [PL-900](content/microsoft/pl-900/en/intro.md), [DP-900](content/microsoft/dp-900/en/intro.md), [DP-700](content/microsoft/dp-700/en/intro.md), [DP-600](content/microsoft/dp-600/en/intro.md) |
| NVIDIA | [NCA-AIIO](content/nvidia/nca-aiio/en/intro.md), [NCA-GENL](content/nvidia/nca-genl/en/intro.md) |
| Nutanix | [NCA 7.5](content/nutanix/nutanix-nca/en/intro.md), [NCP-MCI 7.5](content/nutanix/nutanix-ncp-mci/en/intro.md), [NCP-US 7.5](content/nutanix/nutanix-ncp-us/en/intro.md) |
| Oracle | [Cloud Infrastructure Architect Associate (1Z0-1072-26)](content/oracle/oracle-1z0-1072-26/en/intro.md), [Cloud Infrastructure Foundations Associate (1Z0-1085-26)](content/oracle/oracle-1z0-1085-26/en/intro.md), [Java Foundations](content/oracle/oracle-1z0-811/en/intro.md), [Java SE 25 Developer Professional](content/oracle/oracle-1z0-831/en/intro.md) |
| PMI | [PMP](content/pmi/pmp/en/intro.md) |
| PeopleCert | [ITIL Foundation (Version 5)](content/peoplecert/itil5f/en/intro.md) |
| Python Institute | [PCAP: Certified Associate Python Programmer](content/python-institute/pcap/en/intro.md), [PCEP: Certified Entry-Level Python Programmer](content/python-institute/pcep/en/intro.md), [Certified Entry-Level Tester with Python](content/python-institute/python-pcet/en/intro.md), [Certified Professional Python Programmer Level 1](content/python-institute/python-pcpp1/en/intro.md) |
| Red Hat | [EX200](content/redhat/rhcsa/en/intro.md) |
| Redis | [Redis Associate Developer](content/redis/redis-associate/en/intro.md) |
| SAP | [SAP Certified Associate: SAP S/4HANA Cloud Private Edition, Financial Accounting](content/sap/cts4fi/en/intro.md) |
| Salesforce | [Salesforce Certified Platform Administrator](content/salesforce/sf-admin/en/intro.md) |
| Scrum.org | [PSM I](content/scrum-org/psm-i/en/intro.md), [PSPO I](content/scrum-org/pspo-i/en/intro.md) |
| ServiceNow | [Certified System Administrator (CSA)](content/servicenow/snow-csa/en/intro.md) |
| VMware | [2V0-13.25 (VMware Cloud Foundation Architect)](content/vmware/vmware-vcf-architect/en/intro.md), [2V0-16.25 (VMware vSphere Foundation Administrator)](content/vmware/vmware-vvf-admin/en/intro.md), [2V0-17.25 (VMware Cloud Foundation Administrator)](content/vmware/vmware-vcf-admin/en/intro.md) |

The [certification paths](https://opencertacademy.org/en/paths/) also link to vendor training and certifications. The Citrix map groups EUC, NetScaler and Security by experience level. Citrix lists available exams through Webassessor after sign-in. Veeam lists training requirements for VMCE+ and VMCSE on its certification page.

Each English lesson follows one depth standard (`docs/content-depth.md`): a real admin scenario, the concepts, how it works in practice, common traps, the exam focus and a summary, at 1,100 words or more. A checkpoint quiz follows every three lessons.

## Features

- **Practice exams** weighted by the vendor's published domain percentages, with a learning mode (check each answer, read why the others are wrong) and an exam mode (timer, flags, question map). Questions the learner saw recently go to the back of the queue.
- **One question per screen** with keyboard controls, and answers kept if the tab closes.
- **Dashboard** with a study plan, course progress and recent practice results.
- **Certification paths** by level and role, with adjacent skills.
- **Course search** from the top bar with `Ctrl+K`. Filter the catalog by vendor or language.
- **Lesson tools** for bookmarking a page, taking notes and copying code. Use the course outline to move between lessons.

### Inside Azure Fundamentals

The [AZ-900 course page](https://opencertacademy.org/en/exams/az-900/) shows your next lesson and weekly study goal. You can also start a practice simulation or save the course for offline study.

![Azure Fundamentals course overview with weekly progress and offline study controls](docs/screenshots/course.png)

The [first lesson](https://opencertacademy.org/en/exams/az-900/lessons/az900-l-1.1/) opens with a furniture retailer weighing a move to the cloud after a holiday outage. The course outline shows where this scenario fits in the cloud concepts module.

![Cloud computing lesson with exam objectives, a migration brief and the course outline](docs/screenshots/lesson.png)

## How course review works

OpenCert Academy is built and maintained by one person with AI assistance. The assistant supports application development, security reviews, course authoring and translation, with project rules and quality checks guiding each stage. The project maintainer reviews changes before they ship.

AI drafts are a starting point, not the finished product. Every lesson and question records where it came from and how far it has been reviewed (`origin`, `status` and `reviewers` in its front matter; the flow is in `docs/content-accuracy.md`):

- Every item starts as `origin: ai-draft`, `status: draft`.
- The maintainer and a group of IT professionals are reviewing the practice questions against the vendor documentation, one exam at a time. Corrections go back into the files, and the reviewer's name is recorded on the item.
- An item is marked `published` only after a person has signed off on it.

Reviewers and native speakers are very welcome: see [CONTRIBUTING.md](CONTRIBUTING.md).

## How it is built

- **Go** renders HTML from templates without a client framework.
- The `oca static` command renders every page through the same templates into plain files, with the question banks as JSON, a service worker for offline use and a small script (`static.js`) that keeps progress in the browser. The `pages` workflow builds it and publishes it to GitHub Pages on push to `main`.
- `app/scan.sh` runs gofmt, vet, all tests, the style lint, the content rules, govulncheck and gosec. CI runs the same script.
- Content lives as Markdown and YAML under `content/<vendor>/<exam>/<lang>/`, exam facts under `data/`. Exam facts (languages, question counts, time limits, passing scores) are recorded only after they are checked on the vendor's own page, with the URL and the date.

Build and check the site with Go 1.27.5 or newer.

```
cd app
go run ./cmd/oca static -out ../_site -base ""   # build the website
go run ./cmd/oca check          # content rules
sh scan.sh                      # full check, same as CI
```

## Status

Preview. Expert review of the content is in progress. Contributions from certified professionals, especially reviewers and native speakers, are welcome.

## Rules the content follows

Course authors and reviewers should start with the [course review checklist](docs/course-review.md) and [release workflow](docs/content-workflow.md).

1. No exam dumps. Public vendor documentation only.
2. Every item links to an exam objective and an official source.
3. No unconfirmed vendor facts.
4. Microsoft Learn text (CC BY 4.0) is quoted briefly with attribution. Other vendors' documentation is linked and explained in our own words.
5. No vendor logos. Vendor names only say what a course covers.

## License

- Code: [GNU AGPL-3.0](LICENSE).
- Lessons, questions and other content under `content/` and `data/`: [CC BY-SA 4.0](content/LICENSE).

OpenCert Academy is not affiliated with, endorsed by or sponsored by any certification vendor. All product names and trademarks belong to their owners.
