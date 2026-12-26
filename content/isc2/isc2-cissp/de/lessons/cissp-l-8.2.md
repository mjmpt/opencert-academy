---
id: cissp-l-8.2
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-8.2
lang: de
title: Sicherheitskontrollen in Softwareentwicklungs-Ökosystemen
summary: 'Absicherung des gesamten Entwicklungsökosystems: Programmiersprachen und Bibliotheken, Toolsets und IDEs, Laufzeitumgebungen, CI/CD-Pipelines,
  Quellcodeverwaltung und Repositories, SOAR-Integration sowie Anwendungssicherheitstests wie SAST, DAST, SCA und IAST.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/204/d/final
  title: SP 800-204D, Software Supply Chain Security in DevSecOps CI/CD Pipelines (NIST)
  checked: 2026-11-25
  expect:
  - software supply chain
- url: https://owasp.org/www-community/Source_Code_Analysis_Tools
  title: Source Code Analysis Tools (OWASP)
  checked: 2026-11-25
  expect:
  - source code analysis
- url: https://csrc.nist.gov/glossary/term/software_composition_analysis
  title: Software composition analysis (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - composition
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
Ein Softwareunternehmen erfährt, dass ein Angreifer über ein vergessenes Testkonto Zugriff auf den Build-Server erlangte, einige Zeilen in das Build-Skript einfügte und ein mit einer Backdoor versehenes Update an Kunden auslieferte. Der Anwendungscode war sauber; die Pipeline war es nicht. Einen Monat später wird der Laptop eines Entwicklers mit einem geklonten Repository und gespeicherten Cloud-Schlüsseln gestohlen. Der CISO kommt zu dem Schluss, dass die Absicherung der Anwendung allein nicht ausreicht. Das gesamte Ökosystem, das sie hervorbringt, vom Editor auf dem Entwickler-Laptop bis hin zur Produktionsbereitstellung, muss abgesichert werden, weil Angreifer den schwächsten Punkt ins Visier nehmen.
:::

## Was Sie wissen müssen

### Das Entwicklungsökosystem

Das Ökosystem umfasst alles, was zum Schreiben, Bauen, Testen und Ausliefern von Software verwendet wird: Programmiersprachen und ihre Paketökosysteme, Bibliotheken und Frameworks, Entwicklertools und IDEs, Quellcode-Repositories, Build- und CI/CD-Systeme, Artefakt-Repositories, Laufzeitumgebungen sowie die Integrationen zwischen ihnen. NIST SP 800-204D konzentriert sich auf die Absicherung von CI/CD-Pipelines als Teil der **Software-Lieferkette (Software Supply Chain)**.

### Programmiersprachen und Bibliotheken

- Wählen Sie Sprachen und Frameworks mit guten Sicherheitsfunktionen, wie Speichersicherheit, integrierter Ausgabe-Kodierung und sicherem Datenbankzugriff.
- Der größte Teil des Codes in einer modernen Anwendung stammt aus **Drittanbieter-Bibliotheken**. **Software Composition Analysis (SCA)** identifiziert Open-Source-Komponenten sowie deren bekannte Schwachstellen und Lizenzen.
- Fixieren Sie Abhängigkeitsversionen (Pinning), nutzen Sie vertrauenswürdige Paketquellen, achten Sie auf Typosquatting und Dependency Confusion und halten Sie Komponenten aktuell.

### Toolsets und IDEs

Entwicklergeräte und IDEs enthalten Quellcode und häufig auch Zugangsdaten. Kontrollen: verwaltete, verschlüsselte Geräte; geprüfte IDE-Plugins und Erweiterungen; Geheimnisse aus lokalen Dateien heraushalten; Pre-Commit-Hooks zur Prüfung auf Secrets; sowie Sicherheits-Linter in der IDE, die frühes Feedback geben.

### Quellcodeverwaltung und Repositories

Repositories sind hochwertige Assets. Kontrollen:

- starke Authentifizierung mit MFA für alle Benutzer sowie Zugriff nach dem Prinzip der minimalen Rechte (Least Privilege) pro Repository;
- **Branch Protection**: keine direkten Pushes auf Haupt-Branches; verpflichtende Reviews und bestandene Prüfungen vor dem Merge;
- **signierte Commits**, wo praktikabel, um zu zeigen, wer eine Änderung vorgenommen hat;
- Secrets-Scanning zum Auffinden von Zugangsdaten im Code und in der Historie;
- Audit-Logs über Zugriffe und Änderungen.

### CI/CD-Pipelines

Die Pipeline baut, testet und stellt Code automatisch bereit, oft mit weitreichenden Berechtigungen. Kontrollen:

- Build-Server härten und patchen; wo möglich ephemere Build-Umgebungen verwenden;
- kurzlebige Zugangsdaten mit minimalen Rechten für Pipeline-Jobs, gespeichert in einem Secrets Manager;
- Pipeline-Konfiguration als Code speichern und wie Anwendungscode prüfen;
- Build-, Test- und Produktionsstufen trennen, mit Freigaben für die Produktion;
- **Signierung und Verifizierung von Artefakten**, sodass nur Artefakte aus der vertrauenswürdigen Pipeline bereitgestellt werden;
- Provenance-Aufzeichnungen, die belegen, aus welchem Quellcode und mit welchen Schritten jedes Artefakt entstanden ist.

### Laufzeitumgebungen

Container, virtuelle Maschinen, Serverless-Plattformen und Sprachlaufzeiten benötigen gehärtete Basis-Images, minimale Pakete, Schwachstellenscans, Ausführung mit minimalen Rechten und Laufzeitschutz. **Runtime Application Self-Protection (RASP)**-Tools können Angriffe aus dem Inneren der laufenden Anwendung erkennen und blockieren.

### SOAR und Sicherheitsautomatisierung

Tools für Security Orchestration, Automation and Response lassen sich an das Entwicklungsökosystem anbinden: zum Beispiel, um Tickets im Tracker der Entwickler zu eröffnen, wenn Scanner Probleme finden, geleakte Schlüssel automatisch zu widerrufen oder ein Deployment zu blockieren, wenn eine kritische Schwachstelle in einer Komponente bekannt wird.

### Anwendungssicherheitstests

| Tool-Typ | Funktionsweise | Stärken | Grenzen |
|---|---|---|---|
| SAST (statisch) | Analysiert Quell- oder Binärcode, ohne ihn auszuführen | Frühzeitig, deckt alle Codepfade ab | Fehlalarme (False Positives); übersieht Laufzeit- und Konfigurationsprobleme |
| DAST (dynamisch) | Testet die laufende Anwendung von außen | Findet Laufzeit- und Konfigurationsprobleme | Benötigt laufende App; begrenzte Sicht in den Code |
| IAST (interaktiv) | Agent in der laufenden App beobachtet Code während Tests | Präzise, weniger Fehlalarme | Benötigt Instrumentierung und gute Testabdeckung |
| SCA | Inventarisiert Drittanbieterkomponenten und bekannte Schwachstellen | Deckt den größten Teil modernen Codes ab | Nur bekannte Schwachstellen |
| Secrets-Scanning | Findet Zugangsdaten im Code und in der Historie | Verhindert eine häufige Ursache für Sicherheitsvorfälle | Erfordert schnelle Rotation bei Funden |

Die OWASP-Seite für Source Code Analysis Tools listet zahlreiche SAST-Werkzeuge auf und zeigt, wie sie zu bewerten sind. Kein einzelnes Tool deckt alles ab; kombinieren Sie sie in der Pipeline.

### Secrets und Build-Integrität

Zwei Probleme verursachen viele reale Vorfälle in Entwicklungsökosystemen. Das erste sind Secrets am falschen Ort: API-Schlüssel im Quellcode, Passwörter in Pipeline-Variablen, die für jeden Job sichtbar sind, oder Token in Container-Images. Die Lösung ist ein Secrets Manager, der kurzlebige Zugangsdaten zur Laufzeit einfügt, kombiniert mit dem Scannen von Commits und Images, das einen Push blockiert, sobald ein Schlüsselmuster auftaucht. Das zweite Problem ist die Build-Integrität. Kann ein Angreifer den Build-Server verändern, ist jedes Release kompromittiert, obwohl der Quellcode sauber aussieht. Isolierte, ephemere Build-Runner, signierte Artefakte und eine protokollierte Provenance für jeden Build ermöglichen es dem Release-Team nachzuweisen, dass das Ausgelieferte aus geprüftem Code stammt.

## So funktioniert es in der Praxis

### Die Ökosystem-Kontrollen des Unternehmens nach den Vorfällen

```text
Repositories: SSO + phishing-resistente MFA; Branch Protection mit 2 Prüfern für
              main; signierte Commits für Release-Branches; Secrets-Scanning bei Push
Entwickler:   verwaltete Laptops mit Festplattenverschlüsselung; keine langlebigen
              Cloud-Schlüssel auf Laptops (kurzlebige Token via SSO); Liste freigegebener IDE-Erweiterungen
Pipeline:     Build-Server wöchentlich aus Code neu aufgebaut; Testkonten entfernt; Jobs
              nutzen kurzlebige Zugangsdaten aus dem Vault; Änderungen an der Pipeline-Konfiguration
              erfordern Review; Build-Schritte erzeugen signierte Artefakte mit Provenance
Testen:       SAST + SCA + Secrets-Scan bei jedem Pull Request; DAST nächtlich auf Staging;
              kritische Befunde blockieren Merge ohne Freigabe durch Sicherheit
Deployment:   Produktion akzeptiert nur Artefakte, die von der Release-Pipeline signiert wurden
Automatisierung: SOAR widerruft jeden beim Secrets-Scanning gefundenen Schlüssel und eröffnet ein Ticket
```

### Warum der ursprüngliche Angriff jetzt scheitern würde

Das vergessene Testkonto existiert nicht mehr, Build-Server werden regelmäßig neu aufgebaut, und jede Änderung am Build-Skript erfordert einen geprüften Pull Request. Selbst wenn ein Angreifer einen Build verändern würde, würde die Produktion Artefakte ohne gültige Signatur und Provenance ablehnen.

:::predict Ein Build-Protokoll enthält nach einem Fehler in der Pipeline einen Zugangsdatenwert. Was ist sofort zu tun?
Beschränken Sie den Zugriff auf das offengelegte Protokoll, widerrufen oder wechseln Sie die Zugangsdaten nach dem genehmigten Verfahren für Geheimnisse und untersuchen Sie, wo sie verwendet wurden. Entfernen Sie den Wert aus aufbewahrten Protokollen, soweit die Richtlinie dies zulässt, beheben Sie die Pipeline, damit es nicht erneut geschieht, und dokumentieren Sie den Vorfall. Eine maskierte Anzeige macht die Zugangsdaten allein nicht sicher.
:::

Eine Entwicklungsumgebung sollte den vertrauenswürdigen Weg leicht nutzbar und riskante Wege sichtbar machen. Das Unternehmen kann festlegen, welche Repositories, Build-Agenten und Artefaktspeicher genehmigt sind, und verantwortliche Personen für die Pflege dieser Grenzen benennen. Repository-Berechtigungen sollten zu den Aufgaben passen. Änderungen an Pipeline-Definitionen müssen geprüft werden, weil diese Dateien steuern, wie Software erstellt und veröffentlicht wird. Build-Protokolle brauchen genügend Details für Fehlersuche und Untersuchung, Zugangsdatenwerte dürfen darin aber nicht erscheinen. Ein Freigabeartefakt sollte auf seine Quellrevision und den Build-Prozess zurückführbar sein, damit der Betrieb feststellen kann, was ausgeführt wird. Sicherheitstests gehören an sinnvolle Stellen in der Pipeline. Für Befunde, die eine Veröffentlichung blockieren oder eine genehmigte Ausnahme benötigen, braucht es klare Verfahren. Laufzeitüberwachung bleibt nötig, denn erfolgreiche statische Prüfungen zeigen nicht, wie sich eine Anwendung in der Produktionsumgebung verhält. Prüfen Sie die Entwicklungsumgebung erneut, wenn sich Team, Werkzeug oder Bereitstellungsmodell ändern. So wird die Produktivität der Entwicklung mit wiederholbaren Kontrollen verbunden und Einsatzkräften steht ein verlässlicher Überblick über den Software-Lieferweg zur Verfügung.

:::warning Häufige Fehler
- **Die App absichern, aber nicht die Pipeline.** Angreifer zielen auf Build-Systeme, um jeden Kunden zu erreichen.
- **Langlebige Secrets in Code und Pipelines.** Nutzen Sie Secret Manager und kurzlebige Zugangsdaten.
- **Ungeprüfte Abhängigkeits-Updates.** Schädliche oder verwundbare Pakete gelangen unbemerkt hinein.
- **Sich auf ein einziges Test-Tool verlassen.** SAST, DAST, SCA und IAST finden unterschiedliche Probleme.
- **Direkte Pushes auf main.** Branch Protection und Reviews verhindern Änderungen durch Einzelpersonen.
- **Entwickler-Endpunkte und IDE-Plugins ignorieren.** Sie enthalten Code und Zugangsdaten.
:::

:::exam-lens Prüfungsschwerpunkt
- Die Bestandteile des Entwicklungsökosystems und ihre Hauptrisiken identifizieren.
- Kontrollen für Repositories, CI/CD-Pipelines, Bibliotheken und Laufzeitumgebungen auswählen.
- SAST, DAST, IAST und SCA vergleichen.
- Artefaktsignierung, Provenance und Sicherheit der Software-Lieferkette erklären.
- Beschreiben, wie Sicherheitsautomatisierung und SOAR die Entwicklung unterstützen können.
:::

## Zusammenfassung

- Das gesamte Ökosystem, nicht nur der Code, gehört zur Angriffsfläche.
- SCA verwaltet Drittanbieterkomponenten; fixieren, aktualisieren und beziehen Sie diese sorgfältig.
- Repositories benötigen MFA, Branch Protection, Reviews und Secrets-Scanning.
- Pipelines benötigen Härtung, kurzlebige Zugangsdaten, geprüfte Konfiguration und signierte Artefakte.
- Laufzeitumgebungen benötigen gehärtete Images und Least Privilege.
- Kombinieren Sie SAST, DAST, IAST, SCA und Secrets-Scanning; automatisieren Sie Reaktionen, wo möglich.
