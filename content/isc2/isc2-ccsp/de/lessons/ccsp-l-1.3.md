---
id: ccsp-l-1.3
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-1.3
lang: de
title: 'Sicherheitskonzepte für die Cloud: Kryptografie, Identität, Bereinigung, Netzwerk- und Virtualisierungssicherheit'
summary: 'Zentrale Sicherheitskonzepte im Cloud Computing: Kryptografie und Schlüsselverwaltung, Identitäts- und Zugriffskontrolle für Benutzer,
  privilegierte Konten und Dienste, Datenbereinigung einschließlich Cryptographic Erase, Netzwerksicherheit, Virtualisierungs- und Containersicherheit,
  häufige Bedrohungen und Sicherheitshygiene.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/57/pt1/r5/final
  title: NIST SP 800-57 Part 1 Rev. 5, Recommendation for Key Management
  checked: 2026-11-24
  expect:
  - key management
- url: https://csrc.nist.gov/pubs/sp/800/88/r1/final
  title: NIST SP 800-88 Rev. 1, Guidelines for Media Sanitization
  checked: 2026-11-24
  expect:
  - sanitization
- url: https://csrc.nist.gov/pubs/sp/800/125/final
  title: NIST SP 800-125, Guide to Security for Full Virtualization Technologies
  checked: 2026-11-24
  expect:
  - virtualization
- url: https://csrc.nist.gov/pubs/sp/800/190/final
  title: NIST SP 800-190, Application Container Security Guide
  checked: 2026-11-24
  expect:
  - container
- url: https://csrc.nist.gov/glossary/term/cryptographic_erase
  title: Cryptographic erase (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - cryptographic erase
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Szenario
Der Auditor eines Softwareunternehmens stellt vier Fragen zur Cloud-Plattform: Wie werden Verschlüsselungsschlüssel geschützt und wer darf sie verwenden? Wie kontrollieren Sie Administrator- und Dienstkonten? Wie weisen Sie beim Löschen von Kundendaten auf gemeinsam genutztem Cloud-Speicher, der Ihnen nicht gehört, nach, dass die Daten wirklich weg sind? Wie sichern Sie die Hypervisoren und Container ab, auf denen Ihre Workloads laufen? Die Sicherheitsleitung kennt die Plattform gut, muss aber in Begriffen antworten, die ein CCSP-Auditor erwartet.
:::

## Was Sie wissen müssen

### Kryptografie und Schlüsselverwaltung

Verschlüsselung schützt Vertraulichkeit und Integrität im Ruhezustand (at rest) und bei der Übertragung (in transit). In der Cloud lautet die Kernfrage, **wer die Schlüssel kontrolliert**:

- **Vom Anbieter verwaltete Schlüssel**: am einfachsten, der Anbieter übernimmt alles.
- **Vom Kunden verwaltete Schlüssel** im Key Management Service des Anbieters: Der Kunde steuert Richtlinien, Rotation und Widerruf.
- **Vom Kunden bereitgestellte oder externe Schlüssel**: Schlüssel außerhalb des Anbieters (Bring Your Own Key, Hold Your Own Key, externe Schlüsselmanager) für maximale Trennung.
- **Hardware-Sicherheitsmodule (HSMs)** schützen Schlüssel in manipulationssicherer Hardware, oft nach FIPS 140 validiert.

NIST SP 800-57 beschreibt den Lebenszyklus von Schlüsseln: Erzeugung, Verteilung, Speicherung, Nutzung, Rotation, Archivierung, Widerruf und Vernichtung. Es gilt das Prinzip der Funktionstrennung (Separation of Duties): Die Personen, die Schlüssel verwalten, sollten nicht dieselben sein, die die Daten verwalten.

### Identitäts- und Zugriffskontrolle

Drei Arten von Zugriffen müssen kontrolliert werden:

- **Benutzerzugriff**: Mitarbeitende und Kunden, mit starker Authentifizierung (MFA), Föderation und geringsten Privilegien (Least Privilege).
- **Privilegierter Zugriff**: Administratoren des Cloud-Mandanten und der Systeme, mit Just-in-Time-Rechteausweitung, Genehmigung, Sitzungsaufzeichnung und separaten Administratorkonten.
- **Dienstzugriff**: Anwendungen und Automatisierungen, die APIs aufrufen, mit Workload-Identitäten, kurzlebigen Zugangsdaten und ohne langlebige Schlüssel im Code.

### Daten- und Datenträgerbereinigung

Kunden können die Festplatten eines Anbieters nicht physisch zerstören. NIST SP 800-88 beschreibt Bereinigungsmethoden: **Clear** (Überschreiben), **Purge** (stärkere Verfahren, einschließlich **Cryptographic Erase**) und **Destroy** (Vernichten). In der Cloud ist **Cryptographic Erase** das praktikable Verfahren: Daten werden verschlüsselt, und das Vernichten der Schlüssel macht sie unwiederbringlich. Verträge sollten außerdem regeln, wie der Anbieter Datenträger am Ende der Lebensdauer bereinigt und vernichtet.

### Netzwerksicherheit

Cloud-Netzwerke stützen sich auf softwaregestützte Kontrollen: **Network Security Groups** und Firewall-Regeln je Workload, **Datenverkehrsinspektion** (Next-Generation Firewalls, IDS und IPS, häufig als virtuelle Appliances oder Anbieterdienste), **Segmentierung** zwischen Schichten und Mandanten, private Konnektivität sowie **Geofencing**, um Zugriff oder Daten nach Standort zu beschränken.

### Virtualisierungssicherheit

- **Hypervisor-Sicherheit**: Der Hypervisor isoliert Mandanten; eine Kompromittierung betrifft jeden Gast. Anbieter sichern ihn ab; Kunden verlassen sich auf Nachweise und darauf, keine eigenen ungepatchten Hypervisoren zu betreiben.
- **Containersicherheit**: Images aus vertrauenswürdigen Quellen, Scanning, minimale Basis-Images, Ausführung ohne Root-Rechte, Laufzeit-Isolierung und Härtung des Orchestrators (NIST SP 800-190).
- **Ephemere und serverlose Umgebungen**: Kurzlebige Ressourcen erschweren Angreifern die Persistenz, machen aber Forensik und Protokollierung schwieriger; Protokolle müssen die Instanz sofort verlassen.
- **Isolierung**: zwischen Mandanten, Workloads und Umgebungen.

### Häufige Bedrohungen und Hygiene

Typische Cloud-Bedrohungen sind Fehlkonfigurationen, kompromittierte Zugangsdaten, unsichere APIs, Innentäter (auf Kunden- oder Anbieterseite), Kontoübernahmen und Datenexfiltration. **Sicherheitshygiene** begegnet vielen davon: Patching, sichere **Baselines**, **Härtung** sowie eine **unveränderliche Architektur (Immutable Architecture)**, bei der Server aus einem geprüften Image ersetzt statt im laufenden Betrieb geändert werden.

### Verwaltung von Geheimnissen und Zertifikaten

Schlüssel sind nicht die einzigen Geheimnisse. Passwörter, API-Tokens, Verbindungszeichenfolgen und TLS-Zertifikate erfordern dieselbe Disziplin: Speichern Sie sie in einem Secrets Manager, niemals im Code oder in Images; gewähren Sie jedem Workload nur Zugriff auf seine eigenen Geheimnisse; rotieren Sie sie planmäßig sowie nach jedem Verdacht auf Offenlegung; und überwachen Sie Ablaufdaten von Zertifikaten, damit Dienste nicht ausfallen oder Benutzer lernen, Warnungen zu ignorieren. Automatisierte Ausstellung und Erneuerung in Kombination mit kurzen Zertifikatslaufzeiten verringern sowohl Ausfälle als auch den Schaden gestohlener Zertifikate.

### Cloud-spezifische Bedrohungen

Einige Bedrohungen entstehen vor allem durch Merkmale der Cloud: Missbrauch der Management-Ebene (ein Angreifer mit Konsolen- oder API-Zugriff kann alles verändern), Ressourcenübernahme für Krypto-Mining, Datenoffenlegung über öffentliche Speicherlinks sowie Seitenkanalrisiken auf gemeinsam genutzter Hardware. Die Kontrollen folgen direkt daraus: Schützen Sie die Management-Ebene mit MFA und geringsten Privilegien, alarmieren Sie bei ungewöhnlicher Ressourcenerstellung und Ausgaben, blockieren Sie öffentliche Freigaben per Richtlinie und stützen Sie sich bei gemeinsam genutzter Hardware auf Isolierungsnachweise des Anbieters.

## So funktioniert es in der Praxis

Die Antworten der Sicherheitsleitung:

1. **Schlüssel**: vom Kunden verwaltete Schlüssel im KMS des Anbieters, HSM-gestützt für Produktionsdaten; Schlüsseladministratoren bilden eine eigene Sicherheitsgruppe; jährliche Rotation; Schlüsselverwendung wird protokolliert und geprüft.
2. **Zugriff**: SSO mit MFA für alle Benutzer; Administratoren nutzen separate Konten mit Just-in-Time-Rechteausweitung und Genehmigung durch eine zweite Person; Dienste nutzen Workload-Identitäten, und eine Richtlinie blockiert die Erstellung langlebiger Zugriffsschlüssel.
3. **Bereinigung**: Die Daten jedes Kunden werden mit einem kundenspezifischen Schlüssel verschlüsselt. Das Offboarding eines Kunden bedeutet das Löschen seiner Daten und das anschließende Vernichten seines Schlüssels, also Cryptographic Erase; die Datenträgerbereinigung des Anbieters ist in dessen Auditbericht abgedeckt.
4. **Virtualisierung und Container**: Das Unternehmen nutzt das verwaltete Kubernetes des Anbieters; Knoten stammen aus einem gehärteten Image, Container laufen ohne Root-Rechte aus gescannten Images, und Knoten werden wöchentlich ersetzt (unveränderliche Infrastruktur).

Ein Protokoll zur Schlüsselvernichtung beim Offboarding:

```
Kunde: ACME-0172
Datenlöschung: abgeschlossen 2026-11-20 (Storage-Buckets, Datenbankschema, Backups laufen ab 2026-12-20)
Schlüssel: projects/sec-keys/locations/eu/keyRings/tenants/cryptoKeys/acme-0172
Aktion: alle Schlüsselversionen zur Vernichtung vorgesehen am 2026-12-21 (nach Ablauf der Backups)
Genehmigt durch: security-key-admins (zwei Genehmigende)
```

### Warum die Reihenfolge wichtig ist

Wird ein Schlüssel vor Ablauf der Backups vernichtet, werden auch die Backups unlesbar, was beabsichtigt sein kann; wird er zu früh vernichtet, bevor ein Legal Hold aufgehoben ist, liegt ein Compliance-Verstoß vor. Die Bereinigung durch Schlüsselvernichtung muss daher mit Aufbewahrungsfristen und Legal Holds abgestimmt werden.

:::predict Die Aufbewahrungsfrist für die Sicherungskopien eines Kunden endet nach Aufhebung einer rechtlichen Aufbewahrungssperre. Was muss vor dem Vernichten des Mandantenschlüssels geschehen?

Bestätigen Sie, dass die Sperre formell aufgehoben wurde und die genehmigte Aufbewahrungsfrist für jede Kopie abgelaufen ist, einschließlich Snapshots und Sicherungen. Prüfen Sie anschließend den Löschumfang, holen Sie die erforderliche doppelte Freigabe ein und dokumentieren Sie die Schlüsselvernichtung samt Nachweisen. Eine frühere Vernichtung kann vorgeschriebene Unterlagen unzugänglich machen. Wird der Schlüssel vernichtet, während eine nicht gelöschte Kopie verbleibt, ist die Aussage zur sicheren Bereinigung möglicherweise unklar. Schlüsselvernichtung ist nur dann eine wirksame kryptografische Löschung, wenn die betreffenden Daten verschlüsselt waren und keine nutzbare Schlüsselkopie mehr vorhanden ist. Der Medienprozess des Anbieters und die logische Löschung des Kunden sind getrennte Nachweise. Die Ausstiegsdokumentation sollte beide benennen.
:::

:::warning Häufige Fehler
- **Dieselben Personen kontrollieren Schlüssel und Daten.** Die Funktionstrennung geht verloren. Trennen Sie Schlüsselverwaltung und Datenverwaltung.
- **Langlebige Dienstzugangsdaten im Code.** Sie werden geleakt und selten rotiert. Nutzen Sie Workload-Identitäten.
- **Physische Vernichtung von Anbieterfestplatten erwarten.** Nutzen Sie Cryptographic Erase und stützen Sie sich für Datenträger auf Nachweise des Anbieters.
- **Protokolle nur auf ephemeren Instanzen speichern.** Sie verschwinden mit der Instanz. Leiten Sie Protokolle sofort extern weiter.
- **Veränderliche Server manuell patchen.** Konfigurationsdrift nimmt zu. Bevorzugen Sie unveränderliche Neuaufbauten.
- **Den Hypervisor bei verwalteten Diensten als Aufgabe des Kunden betrachten.** Er liegt beim Anbieter; prüfen Sie dies über Nachweise.
:::

:::exam-lens Prüfungsschwerpunkt
- Optionen der Schlüsselverwaltung, HSMs und den Lebenszyklus von Schlüsseln in Cloud-Umgebungen erklären.
- Benutzer-, privilegierte und Dienstzugriffe sowie deren Kontrollen unterscheiden.
- Bereinigungsmethoden, insbesondere Cryptographic Erase, in der Cloud anwenden.
- Sicherheitskonzepte für Netzwerke, Virtualisierung, Container, ephemere und serverlose Umgebungen beschreiben.
- Häufige Cloud-Bedrohungen und Hygienepraktiken wie Baselining und unveränderliche Architektur erkennen.
:::

## Zusammenfassung

- Die Kontrolle über die Schlüssel bestimmt maßgeblich den Datenschutz in der Cloud; trennen Sie Schlüssel- und Datenadministratoren.
- Steuern Sie Benutzer-, privilegierte und Dienstzugriffe mit jeweils passenden Kontrollen.
- Cryptographic Erase ist das praktikable Bereinigungsverfahren in gemeinsam genutzter Infrastruktur.
- Software-Defined Networks erfordern Segmentierung, Inspektion und Geofencing.
- Härtung, Patching und unveränderliche Infrastruktur reduzieren häufige Bedrohungen.
