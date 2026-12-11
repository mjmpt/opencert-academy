---
exam: rhcsa
lang: en
level: Associate
summary: "Essential shell tools, software management, running systems, storage, deployment, networking, users and groups, and security for RHCSA EX200 on RHEL 10."
audience: "Linux administrators preparing for the performance based RHCSA exam who need hands on task practice, not multiple choice theory alone."
goal: "Perform core RHEL system administration tasks on a live system: manage files, packages, services, storage including LVM, boot targets, networking, users, firewalld, SSH keys, and SELinux contexts."
topics: ["Understand and Use Essential Tools", "Manage Software", "Operate Running Systems", "Configure Local Storage", "Deploy, Configure and Maintain Systems", "Manage Basic Networking", "Manage Users and Groups", "Manage Security"]
origin: ai-draft
status: draft
sources:
  - url: https://www.redhat.com/en/services/training/ex200-red-hat-certified-system-administrator-rhcsa-exam
    title: "RHCSA exam EX200 (Red Hat)"
    checked: 2026-12-11
    expect: ["performance-based", "configurations must persist after reboot"]
  - url: https://man7.org/linux/man-pages/man8/dnf.8.html
    title: "dnf manual page (man7.org)"
    checked: 2026-12-11
    expect: ["DNF", "package"]
  - url: https://firewalld.org/documentation/man-pages/firewall-cmd.html
    title: "firewall-cmd manual (firewalld.org)"
    checked: 2026-12-11
    expect: ["manage the runtime and permanent configurations", "Print default zone"]
---
34 lessons cover all 31 EX200 objectives across eight groups: essential tools, software management, running systems, local storage, deployment and maintenance, basic networking, users and groups, and security. Every lesson is built around a live administration task with commands you can run, because EX200 is a performance based exam on Red Hat Enterprise Linux 10 where configurations must persist after reboot. Practice questions simulate task choices and typed commands. Work each lesson at a real shell: read the scenario, run the practice steps, verify end state with read only checks, then attempt the questions.
