# Privacy Notice: browser edition

Version 2026-12-26. This notice covers the browser edition of OpenCert Academy, the version of the site that runs in your browser and keeps your progress on your own device.

> **The short version.**
>
> - There is **no account** and no sign-in. If you choose a nickname, it stays in this browser.
> - Your **progress stays in your browser**, on your device. It is never sent to us, and we cannot see it.
> - **No ads, no analytics, no tracking, no cookies, no third-party scripts.**
> - The site is hosted on **GitHub Pages**. Like any web host, GitHub receives your IP address when your browser loads a page (section 4).
> - You can **save, move and delete** your progress yourself, at any time, on the My progress page.

## 1. Who runs the site

OpenCert Academy is an open-source project. The site is a set of plain files published from the project repository on GitHub. There is no server of our own, no database and no account system behind it.

## 2. What stays on your device

The site keeps a few items in your browser's storage. They stay on your device and are never sent to us or to anyone else.

| Item | What it holds | How long |
|---|---|---|
| `oca:progress` | Lessons you marked as done, your practice exams (questions shown, your answers, score, dates), the course you studied last, and when you last saved a backup file. Study plans, learning paths, review history, completed labs and projects, bookmarks and notes | Until you clear it |
| `oca:labs` | Completed lab IDs and dates | Until you clear them |
| `oca:sim:<id>` | Your place in an unfinished practice exam, so a reload loses nothing | Until you finish the exam, and at most 2 days |
| `oca:nickname`, `oca:rail` | Optional nickname and sidebar layout | Until you clear them |
| `oca:theme`, `oca:lang` | The appearance and language you picked | Until you clear them |
| `oca:persist` | Whether the browser agreed to keep the site's storage | Until you clear it |
| `oca:risk` | That the storage warning was already shown in this tab | Until you close the tab |
| `oca-pages`, `oca-assets` | Copies of pages, question files, fonts and images, so the site and the courses you saved for offline use open with no connection | Until you clear them or the site replaces them with newer copies |

The site asks your browser to keep this storage permanently ("persistent storage"). Your browser decides, and may still delete it, for example in a private window or when you clear your browsing data.

## 3. The backup file

On the My progress page you can save your progress to a file (`opencert-progress-<date>.json`) and load it again in another browser or on another device. The file is created by your browser and saved where you choose. It is never uploaded. Anyone who has the file can read your progress, so keep it like any other personal file.

The file includes your bookmarks and notes. Your nickname and answers in an unfinished exam stay in the original browser.

## 4. Hosting: GitHub Pages

The site is served by GitHub Pages, a service of GitHub, Inc. When your browser asks for a page, GitHub receives the request, including your IP address and your browser's user-agent text. GitHub states that it logs the IP address of visitors to GitHub Pages sites for security purposes. GitHub handles this data under its own privacy statement (docs.github.com, "GitHub General Privacy Statement"). We do not receive these logs, and we use no analytics service of GitHub or anyone else.

The service worker that makes the site work offline only reads files from this site. The site loads nothing from other domains: fonts, images and scripts all come from the same address.

## 5. Links and problem reports

Lessons link to vendor documentation (for example Microsoft, AWS or Cisco pages). Those sites have their own privacy policies.

The "Report a problem" links open a new issue in the project repository on GitHub, with the question or lesson filled in. Nothing is sent until you submit the issue yourself, signed in to your own GitHub account. Issues are public: do not include personal details. GitHub's privacy statement applies there.

## 6. Data we do not collect

We do not collect or store any personal data about you. That means no account, no email address, no IP address, no usage statistics, no cookies and no fingerprinting. We do not sell data, show ads or use your data to train artificial intelligence models.

## 7. Your choices and rights

Because we hold no personal data about you, there is nothing for us to send you, correct or delete. Everything the site keeps is on your device, under your control:

- **See and move it**: save a backup file on the My progress page.
- **Delete it**: use "Clear progress" on the My progress page, or clear the site's data in your browser settings.
- **Keep it**: save a backup file regularly. Clearing your browser data removes your progress for good unless you have a backup.

For anything GitHub holds about your visit, contact GitHub as described in its privacy statement. You can also contact your data protection authority at any time.

## 8. Children

The courses prepare people for professional IT certifications. The site collects no data from anyone, of any age.

## 9. Changes to this notice

If the browser edition starts to process data in a new way, we will update this notice first. The version at the top shows which notice is in force.

## 10. Questions

Ask questions about this notice in the project repository on GitHub (the "Report a problem" link at the bottom of every page). Issues are public, so do not include personal details.
