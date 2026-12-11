# OpenCert Academy

Free training for real IT certifications, in the languages people actually take the exams in. Open it in your browser, install it if you like, and keep studying offline.

**Start here: https://opencertacademy.org/**

OpenCert Academy teaches industry certifications from Microsoft, AWS, Google, Google Cloud, Cisco, CompTIA, ISC2, Juniper, HPE Aruba Networking, Oracle, Python Institute, JS Institute, C++ Institute, NVIDIA, Databricks, PeopleCert, PMI, SAP, Red Hat, Linux Foundation, ServiceNow and Salesforce. Every lesson and every practice question is written from public vendor documentation, mapped to the official exam objectives and linked to its sources. No exam dumps, no recalled questions, no paywall for learning.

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

No package needed: with the full code and Go you get the same offline app. You need [Go 1.27.5 or newer](https://go.dev/dl/) and about 300 MB of disk space. Get the code with `git clone https://github.com/mjmpt/opencert-academy.git`, or use **Code > Download ZIP** on this page and unpack it.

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

| | |
|---|---|
| Courses | 63 certifications from 22 vendor catalogs (and growing) |
| Lessons | 8,205 (2,038 in English, the rest translations) |
| Practice questions | 25,919 |
| Course languages | 13: English, Arabic, Chinese (Simplified and Traditional), French, German, Indonesian, Italian, Japanese, Korean, Portuguese (Brazil), Russian, Spanish |
| Interface languages | 16, including right-to-left Arabic and Urdu |

Courses: AZ-900, AZ-104, AZ-305, AI-901, AI-103, SC-900, SC-200, SC-500, PL-300 (Microsoft); CLF-C02, AIF-C01, SAA-C03, DVA-C02, SOA-C03, AIP-C01, SAP-C03 (AWS); Cloud Digital Leader, Generative AI Leader, Associate Cloud Engineer, Professional Cloud Architect, Professional Cloud Security Engineer, Professional Data Engineer, Professional Machine Learning Engineer (Google Cloud); CCST Networking, CCNA, CyberOps Associate, ENCOR 350-401 (Cisco); A+, Network+, Security+, CySA+, Linux+, PenTest+, SecAI+ (CompTIA); CC, SSCP, CISSP, CCSP, CGRC (ISC2); JNCIA-Junos, JNCIA-MistAI, JNCIS-ENT (Juniper); HPE3-U01 Network Technician, HPE6-A85, HPE6-A86 (HPE Aruba Networking); 1Z0-811 Java Foundations, 1Z0-831 Java SE 25 Developer Professional (Oracle); PCEP, PCAP (Python Institute); JSE, JSA (JS Institute); CPE, CPA (C++ Institute); NCA-GENL, NCA-AIIO (NVIDIA); Certified Generative AI Engineer Associate (Databricks); ITIL Foundation (Version 5) (PeopleCert); Project Management Professional, PMP (PMI); SAP S/4HANA Financial Accounting, C_TS4FI (SAP); RHCSA EX200 (Red Hat); CKA (Linux Foundation); CSA (ServiceNow); Salesforce Certified Platform Administrator (Salesforce).

Each English lesson follows one depth standard (`docs/content-depth.md`): a real admin scenario, the concepts, how it works in practice, common traps, the exam focus and a summary, at 1,100 words or more. A checkpoint quiz follows every three lessons.

## Features

- **Practice exams** weighted by the vendor's published domain percentages, with a learning mode (check each answer, read why the others are wrong) and an exam mode (timer, flags, question map). Questions the learner saw recently go to the back of the queue.
- **One question per screen** with keyboard controls, and answers kept if the tab closes.
- **Progress tracking**: lessons done, a "pick up where you left off" link, simulation history with domain scores, a backup file (browser) or data export (desktop app).
- **Certification paths** by level and role, with adjacent skills.
- **Cobalt Studio interface**: product-first course catalog with live search (`/` shortcut) and vendor filter tabs, light and dark themes, one-click copy on lesson code blocks, mobile layout, and full right-to-left support.

![Lesson page](docs/screenshots/lesson.png)
![Course page](docs/screenshots/course.png)

## Built with Claude, reviewed by people

OpenCert Academy is built by one person with [Claude Code](https://claude.com/claude-code). Claude acts as the lead engineer and editor: it wrote the Go application, the security hardening and the English courses, and it checks every batch of work against the project rules. Teams of Claude agents translated the courses into the vendor languages, and a separate review pass checked each translation against the English.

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

Run it from source (Linux, macOS or WSL, Go 1.27):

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
