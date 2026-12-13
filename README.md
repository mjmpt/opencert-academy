# OpenCert Academy

Free training for real IT certifications, in the languages people actually take the exams in. Open it in your browser, install it if you like, and keep studying offline.

**Start here: https://opencertacademy.org/**

The catalog covers cloud, networking, security, AI, software development and business certifications. Every lesson and every practice question is written from public vendor documentation, mapped to the official exam objectives and linked to its sources. No exam dumps, no recalled questions, no paywall for learning.

![Landing page](docs/screenshots/home.png)

## Why it exists

Certification prep is expensive, and most of it is English only. A help desk technician in São Paulo, a cloud engineer in Seoul or a student in Cairo pays the same price for a course they read in a second language, while the vendor already offers the exam in theirs. Cheap alternatives are often dump sites that leak real exam questions: they break vendor agreements and teach people to memorize instead of understand.

OpenCert Academy aims to be the honest, free option:

- **Free to learn.** Lessons, checkpoint quizzes and timed practice exams cost nothing.
- **Private, no account.** Progress stays on your own device: in your browser, or in a local profile of the desktop app. No sign-in, no email, no cloud, no tracking.
- **Works offline.** Save a course in the browser and study it with no connection, or use the desktop app.
- **Vendor languages.** Each course is offered in the languages the vendor offers that exam in, so a learner studies in the same language they will sit the test in.
- **Traceable content.** Every item names an exam objective ID and at least one official documentation URL. A link checker fetches those URLs and confirms the expected phrases are still there.

## Use it in your browser

Open **https://opencertacademy.org/** in any current browser (Chrome, Edge, Firefox, Safari), on a computer or a phone. Nothing to install and nothing to pay. The site is a set of plain files served by GitHub Pages; it has no server code and no database.

- **Your progress stays in your browser.** Lessons you mark as done and your practice results are stored on your device (browser storage), never sent anywhere. The site asks the browser to keep this storage permanently.
- **Keep a backup file.** On **My progress**, save your progress to a small file and load it back on another browser or computer. The site reminds you every week if you have not saved, and warns you when the browser may not keep your data (private windows, storage turned off, low space). Clearing your browser data removes the progress, so keep the file.
- **Study offline.** On a course page, choose **Save this course for offline use**. The lessons and practice exam of that course then open with no connection. Browsers that support it can also install the site as an app (Install in the address bar, or Add to Home Screen on a phone).
- **Practice exams run in the browser**, with the same question selection and scoring as the desktop app.

## Desktop app

Prefer a program on your computer, with progress in a file you control? Download the package for your system from the [releases page](https://github.com/mjmpt/opencert-academy/releases), unpack it anywhere and start it:

| System | Start |
|---|---|
| Windows (x64, Arm) | double-click `OpenCertAcademy.exe` |
| macOS (Apple silicon, Intel) | double-click `Start OpenCert Academy.command` |
| Linux (x64, Arm) | run `./start.sh` |

Your browser opens the site at `http://127.0.0.1:8642/`. Create a profile (just a name) and start studying. Several people can share one computer, each with their own profile.

- The program listens only on 127.0.0.1, so other computers cannot reach it. It also refuses requests addressed to any other host name, and every change needs a same-origin CSRF token, so web pages you visit cannot read your progress or change it.
- It makes no network calls of its own: no telemetry, no sign-in service, no update check.
- Progress lives in one SQLite file in your user folder (`%APPDATA%\OpenCertAcademy`, `~/Library/Application Support/OpenCertAcademy` or `~/.config/OpenCertAcademy`). Copy that folder to back up or move your progress. `-data <folder>` keeps it somewhere else, for example on a USB stick.
- The packages are not code-signed yet, so Windows SmartScreen and macOS Gatekeeper warn on first start. `README.txt` in each package explains the steps. Each release lists SHA-256 checksums.

### Run it from the source code

No package needed: with the full code and Go you get the same offline app. You need [Go 1.27.5 or newer](https://go.dev/dl/) and space for the checkout, Go modules and build cache. Get the code with `git clone https://github.com/mjmpt/opencert-academy.git`, or use **Code > Download ZIP** on this page and unpack it.

**Windows.** Install Go with the `.msi` from go.dev. Open PowerShell in the project folder and run:

```
cd app
go run ./cmd/oca local
```

If Windows blocks the program it just built ("An Application Control policy has blocked this file", which Smart App Control does to unsigned programs), run the same commands inside WSL (`wsl --install`, then install Go for Linux there).

**macOS.** Install Go with the `.pkg` from go.dev, or `brew install go`. In Terminal:

```
cd opencert-academy/app
go run ./cmd/oca local
```

**Linux.** Install Go from go.dev (distribution packages are often older than 1.27). In a terminal:

```
cd opencert-academy/app
go run ./cmd/oca local
```

The first run downloads the Go dependencies and builds the program, which takes a minute. Then your default browser opens `http://127.0.0.1:8642/`. Keep the terminal open while you study and press Ctrl+C to stop. Your progress is saved in the same user folder as the packaged app, so it survives updates of the code (`git pull`).

To build a program you can keep and start without Go: `go build -o oca ./cmd/oca` (on Windows `-o oca.exe`), then run `./oca` from the `app` folder.

## What is in the repository today

| Catalog | Coverage |
|---|---|
| Courses | 100 certifications across 27 vendor catalogs |
| Lessons | 11,188 including 3,276 English originals |
| Practice questions | 33,725 across all course languages |
| Course languages | 14 including English, Arabic, Chinese (Simplified and Traditional), French, German, Indonesian, Italian, Japanese, Korean, Polish, Portuguese (Brazil), Russian and Spanish |
| Interface languages | 17, including right-to-left Arabic and Urdu |

| Vendor | Courses |
|---|---|
| AWS | [AIF-C01](content/aws/aif-c01/en/intro.md), [AIP-C01](content/aws/aip-c01/en/intro.md), [DEA-C01](content/aws/aws-data-engineer/en/intro.md), [DOP-C02](content/aws/aws-devops-pro/en/intro.md), [SCS-C03](content/aws/aws-security-specialty/en/intro.md), [CLF-C02](content/aws/clf-c02/en/intro.md), [DVA-C02](content/aws/dva-c02/en/intro.md), [SAA-C03](content/aws/saa-c03/en/intro.md), [SAP-C03](content/aws/sap-c03/en/intro.md), [SOA-C03](content/aws/soa-c03/en/intro.md) |
| C++ Institute | [CPA-21-02](content/cpp-institute/cpa/en/intro.md), [CPE-20-01](content/cpp-institute/cpe/en/intro.md) |
| Cisco | [200-201](content/cisco/cbrops/en/intro.md), [200-301](content/cisco/ccna-v2/en/intro.md), [100-150](content/cisco/ccst-net/en/intro.md), [350-401](content/cisco/encor/en/intro.md) |
| CompTIA | [CompTIA A+](content/comptia/aplus/en/intro.md), [CompTIA Cybersecurity Analyst (CySA+) V4](content/comptia/cysa/en/intro.md), [CompTIA Linux+ (V8)](content/comptia/linuxplus/en/intro.md), [CompTIA Network+](content/comptia/netplus/en/intro.md), [CompTIA PenTest+ (V3)](content/comptia/pentestplus/en/intro.md), [CompTIA SecAI+ (V1)](content/comptia/secaiplus/en/intro.md), [CompTIA Security+ (V8)](content/comptia/secplus-v8/en/intro.md) |
| Databricks | [Databricks Certified Data Engineer Associate](content/databricks/databricks-data-engineer-associate/en/intro.md), [Databricks Certified Generative AI Engineer Associate](content/databricks/dbx-genai/en/intro.md) |
| GitHub | [GH-200](content/github/github-actions/en/intro.md), [GH-100](content/github/github-admin/en/intro.md), [GH-900](content/github/github-foundations/en/intro.md) |
| Google | [Generative AI Leader](content/google/gcp-gail/en/intro.md) |
| Google Cloud | [Associate Cloud Engineer](content/google-cloud/gcp-ace/en/intro.md), [Cloud Digital Leader](content/google-cloud/gcp-cdl/en/intro.md), [Professional Cloud Architect](content/google-cloud/gcp-pca/en/intro.md), [Professional Cloud Database Engineer](content/google-cloud/gcp-pcdb/en/intro.md), [Professional Cloud Security Engineer](content/google-cloud/gcp-pcse/en/intro.md), [Professional Data Engineer](content/google-cloud/gcp-pde/en/intro.md), [Professional Machine Learning Engineer](content/google-cloud/gcp-pmle/en/intro.md), [Professional Cloud DevOps Engineer](content/google-cloud/google-cloud-devops-pro/en/intro.md), [Professional Cloud Network Engineer](content/google-cloud/google-cloud-network-engineer/en/intro.md), [Associate Data Practitioner](content/google-cloud/google-data-practitioner/en/intro.md) |
| HPE Aruba Networking | [HPE3-U01](content/hpe/hpe3-u01/en/intro.md), [HPE6-A85](content/hpe/hpe6-a85/en/intro.md), [HPE6-A86](content/hpe/hpe6-a86/en/intro.md) |
| HashiCorp | [HashiCorp Certified: Terraform Associate (004)](content/hashicorp/terraform-004/en/intro.md), [HashiCorp Certified: Terraform Authoring & Operations Advanced](content/hashicorp/terraform-advanced/en/intro.md), [HashiCorp Certified: Vault Operations Advanced](content/hashicorp/vault-advanced/en/intro.md), [HashiCorp Certified: Vault Associate](content/hashicorp/vault-associate/en/intro.md) |
| ISC2 | [CC](content/isc2/isc2-cc/en/intro.md), [CCSP](content/isc2/isc2-ccsp/en/intro.md), [CGRC](content/isc2/isc2-cgrc/en/intro.md), [CISSP](content/isc2/isc2-cissp/en/intro.md), [SSCP](content/isc2/isc2-sscp/en/intro.md) |
| JS Institute | [JSA-41-01](content/js-institute/jsa/en/intro.md), [JSE-40-01](content/js-institute/jse/en/intro.md) |
| Juniper | [Junos, Associate (JNCIA-Junos)](content/juniper/jncia-junos/en/intro.md), [Mist AI, Associate (JNCIA-MistAI)](content/juniper/jncia-mistai/en/intro.md), [Enterprise Routing and Switching, Specialist (JNCIS-ENT)](content/juniper/jncis-ent/en/intro.md), [Security, Specialist (JNCIS-SEC)](content/juniper/juniper-jncis-sec/en/intro.md) |
| Linux Foundation | [CBA](content/linux-foundation/cba/en/intro.md), [CCA](content/linux-foundation/cilium-cca/en/intro.md), [CKA](content/linux-foundation/cka/en/intro.md), [CKAD](content/linux-foundation/ckad/en/intro.md), [CKS](content/linux-foundation/cks/en/intro.md), [OTCA](content/linux-foundation/cncf-otca/en/intro.md), [CNPA](content/linux-foundation/cnpa/en/intro.md), [CNPE](content/linux-foundation/cnpe/en/intro.md), [CGOA](content/linux-foundation/gitops-cgoa/en/intro.md), [ICA](content/linux-foundation/istio-ica/en/intro.md), [KCA](content/linux-foundation/kca/en/intro.md), [KCNA](content/linux-foundation/kcna/en/intro.md), [KCSA](content/linux-foundation/kubernetes-kcsa/en/intro.md), [LFCS](content/linux-foundation/lfcs/en/intro.md), [PCA](content/linux-foundation/pca-prom/en/intro.md) |
| Linux Professional Institute | [DevOps Tools Engineer](content/lpi/lpi-devops-200/en/intro.md), [Web Development Essentials](content/lpi/lpi-web/en/intro.md) |
| Microsoft | [AI-103](content/microsoft/ai-103/en/intro.md), [AI-901](content/microsoft/ai-901/en/intro.md), [AZ-104](content/microsoft/az-104/en/intro.md), [AZ-305](content/microsoft/az-305/en/intro.md), [AZ-700](content/microsoft/az-700/en/intro.md), [AZ-900](content/microsoft/az-900/en/intro.md), [PL-300](content/microsoft/pl-300/en/intro.md), [SC-200](content/microsoft/sc-200/en/intro.md), [SC-500](content/microsoft/sc-500/en/intro.md), [SC-900](content/microsoft/sc-900/en/intro.md) |
| NVIDIA | [NCA-AIIO](content/nvidia/nca-aiio/en/intro.md), [NCA-GENL](content/nvidia/nca-genl/en/intro.md) |
| Oracle | [Java Foundations](content/oracle/oracle-1z0-811/en/intro.md), [Java SE 25 Developer Professional](content/oracle/oracle-1z0-831/en/intro.md) |
| PMI | [PMP](content/pmi/pmp/en/intro.md) |
| PeopleCert | [ITIL Foundation (Version 5)](content/peoplecert/itil5f/en/intro.md) |
| Python Institute | [PCAP: Certified Associate Python Programmer](content/python-institute/pcap/en/intro.md), [PCEP: Certified Entry-Level Python Programmer](content/python-institute/pcep/en/intro.md), [Certified Entry-Level Tester with Python](content/python-institute/python-pcet/en/intro.md), [Certified Professional Python Programmer Level 1](content/python-institute/python-pcpp1/en/intro.md) |
| Red Hat | [EX200](content/redhat/rhcsa/en/intro.md) |
| Redis | [Redis Associate Developer](content/redis/redis-associate/en/intro.md) |
| SAP | [SAP Certified Associate: SAP S/4HANA Cloud Private Edition, Financial Accounting](content/sap/cts4fi/en/intro.md) |
| Salesforce | [Salesforce Certified Platform Administrator](content/salesforce/sf-admin/en/intro.md) |
| Scrum.org | [PSM I](content/scrum-org/psm-i/en/intro.md) |
| ServiceNow | [Certified System Administrator (CSA)](content/servicenow/snow-csa/en/intro.md) |

Each English lesson follows one depth standard (`docs/content-depth.md`): a real admin scenario, the concepts, how it works in practice, common traps, the exam focus and a summary, at 1,100 words or more. A checkpoint quiz follows every three lessons.

## Features

- **Practice exams** weighted by the vendor's published domain percentages, with a learning mode (check each answer, read why the others are wrong) and an exam mode (timer, flags, question map). Questions the learner saw recently go to the back of the queue.
- **One question per screen** with keyboard controls, and answers kept if the tab closes.
- **Progress tracking**: lessons done, a "pick up where you left off" link, simulation history with domain scores, a backup file (browser) or data export (desktop app).
- **Certification paths** by level and role, with adjacent skills.
- **Cobalt Studio interface**: product-first course catalog with live search (`/` shortcut) and vendor filter tabs, light and dark themes, one-click copy on lesson code blocks, mobile layout, and full right-to-left support.

![Lesson page](docs/screenshots/lesson.png)
![Course page](docs/screenshots/course.png)

## How course review works

OpenCert Academy is built and maintained by one person with AI assistance. The assistant supports application development, security reviews, course authoring and translation, with project rules and quality checks guiding each stage. The project maintainer reviews changes before they ship.

AI drafts are a starting point, not the finished product. Every lesson and question records where it came from and how far it has been reviewed (`origin`, `status` and `reviewers` in its front matter; the flow is in `docs/content-accuracy.md`):

- Every item starts as `origin: ai-draft`, `status: draft`.
- The maintainer and a group of IT professionals are reviewing the practice questions against the vendor documentation, one exam at a time. Corrections go back into the files, and the reviewer's name is recorded on the item.
- An item is marked `published` only after a person has signed off on it.

Reviewers and native speakers are very welcome: see [CONTRIBUTING.md](CONTRIBUTING.md).

## How it is built

- **Go**, one binary, server-rendered HTML, no client framework. SQLite (pure Go driver, no cgo), so one build script produces every desktop package.
- **Browser edition**: `oca static` renders every page through the same templates into plain files, with the question banks as JSON, a service worker for offline use and a small script (`static.js`) that keeps progress in the browser. The `pages` workflow builds it and publishes it to GitHub Pages on push to `main`.
- Strict security headers (CSP without `unsafe-inline`), CSRF tokens, rate limits, parameterized SQL only.
- `app/scan.sh` runs gofmt, vet, all tests, the style lint, the content rules, govulncheck and gosec. CI runs the same script.
- Content lives as Markdown and YAML under `content/<vendor>/<exam>/<lang>/`, exam facts under `data/`. Exam facts (languages, question counts, time limits, passing scores) are recorded only after they are checked on the vendor's own page, with the URL and the date.
- The same binary can also run as a hosted site (`oca serve`) with accounts, two-step sign-in, a consent ledger and retention jobs. Deploy files and runbooks are in `app/deploy/` and `docs/`. A hosted version is not the current focus.

Run it from source (Linux, macOS or WSL, Go 1.27.5 or newer):

```
cd app
go run ./cmd/oca local          # offline edition, opens http://127.0.0.1:8642/
go run ./cmd/oca static -out ../_site -base ""   # browser edition
go run ./cmd/oca check          # content rules
sh scan.sh                      # full check, same as CI
sh deploy/desktop.sh            # build the six desktop packages into app/dist/desktop/
```

## Status

Preview. The application, the content, the browser edition and the offline packages work; expert review of the content is in progress. Contributions from certified professionals, especially reviewers and native speakers, are welcome.

## Rules the content follows

1. No exam dumps. Public vendor documentation only.
2. Every item links to an exam objective and an official source.
3. No unconfirmed vendor facts.
4. Microsoft Learn text (CC BY 4.0) is quoted briefly with attribution. Other vendors' documentation is linked and explained in our own words.
5. No vendor logos. Vendor names only say what a course covers.

## License

- Code: [GNU AGPL-3.0](LICENSE).
- Lessons, questions and other content under `content/` and `data/`: [CC BY-SA 4.0](content/LICENSE).

OpenCert Academy is not affiliated with, endorsed by or sponsored by any certification vendor. All product names and trademarks belong to their owners.
