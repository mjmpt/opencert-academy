---
id: ctfl-l-6.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-6.1]
lang: de
title: "Kategorien von Testwerkzeugen und ihre Unterstützung beim Testen"
summary: "Ordnen Sie Testaktivitäten im gesamten SDLC den zentralen Kategorien von Testwerkzeugen zu, von Testmanagement und statischer Analyse bis hin zu Testausführung, nichtfunktionalem Testen, DevOps-Pipelines, Zusammenarbeit und standardisierter Bereitstellung."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Test Tools"]
  - url: https://owasp.org/www-community/Source_Code_Analysis_Tools
    title: "Source Code Analysis Tools (OWASP)"
    checked: '2026-12-30'
    expect: ["static analysis", "source code", "false positive"]
  - url: https://dora.dev/capabilities/continuous-integration/
    title: "DORA Capability: Continuous Integration"
    checked: '2026-12-30'
    expect: ["continuous integration", "automated", "trunk"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Auswahl einer Werkzeuglandschaft für eine wachsende Cloud-Commerce-Plattform
Ein E-Commerce-Unternehmen wächst von einem kleinen Shop-Team auf sechs Teams, die jede Woche APIs, mobile Apps und Lager-Microservices ausliefern. Bisher erfassten Tester ihre Fälle in einer gemeinsamen Tabelle, führten manuelle Lastprüfungen auf einem einzelnen Laptop aus und fügten Screenshots in den Chat ein, wenn Builds fehlschlugen. Die Leitung möchte in Testwerkzeuge investieren, ohne redundante Plattformen zu kaufen. Wer weiß, welche **Kategorie von Testwerkzeugen** die jeweilige Tätigkeit unterstützt, vermeidet den klassischen Fehler, einen teuren UI-Testausführer zu kaufen, obwohl der eigentliche Engpass fehlende statische Analyse, instabile Testumgebungen oder nicht nachverfolgbare Anforderungen sind.
:::

## Testwerkzeugkategorien den Testaktivitäten zuordnen

Ein **Testwerkzeug** ist jedes Softwarewerkzeug, das beim Planen, Entwerfen, Ausführen, Überwachen, Kommunizieren oder Skalieren von Tests hilft (FL-6.1.1, K2). CTFL v4.0 fasst den Begriff bewusst weit: Selbst eine einfache **Tabelle** zählt als Testwerkzeug, wenn sie zum Ordnen von Grenzwerten, Verwalten von Abdeckungsmatrizen oder Erfassen von Leitfäden für explorative Tests dient.

Statt sich Produktnamen von Herstellern einzuprägen, die sich jedes Jahr ändern und bei CTFL v4.0 nie als erforderliche Antworten vorkommen, gruppieren Sie Werkzeuge nach dem **Testproblem, das sie lösen**:

| Werkzeugkategorie | Unterstützte primäre Testaktivitäten | Praktische Funktionen und Beispiele |
|---|---|---|
| **Testmanagementwerkzeuge** | Planung, Überwachung, Steuerung, Fehlerverfolgung, Konfiguration, Rückverfolgbarkeit | Verwalten SDLC-Elemente, Anforderungen, Testfälle, Ausführungsstatus, Fehlerberichte, Baselines und Verknüpfungen zur Rückverfolgbarkeit von Anforderungen zu Tests (z. B. Jira-Plugins, TestRail, Zephyr, ALM-Suites). |
| **Werkzeuge für statisches Testen** | Statische Reviews und statische Analyse ohne Ausführung der Software | Unterstützen Review-Checklisten, Kommentar-Workflows, Linter, Durchsetzung von Codierungsstandards, Stilprüfungen und SAST-Sicherheitsscanner, die den Quellcode auf Fehler prüfen. Statische Analysewerkzeuge können Fehlalarme erzeugen, die von Menschen bewertet werden müssen. |
| **Werkzeuge für Testentwurf und Testimplementierung** | Erstellung von Testfällen, Testdaten und Testprozeduren | Erzeugen Testfälle aus Modellen oder Entscheidungstabellen, leiten paarweise oder kombinatorische Eingaben ab, erstellen realistische anonymisierte Testdaten oder stellen automatisierte Test-Harnesses und Stubs zusammen. |
| **Werkzeuge für Testausführung und Testabdeckung** | Ausführen automatisierter Tests und Messen der Abdeckung | Führen Unit-, API- oder UI-Testskripte automatisch aus (z. B. pytest, JUnit, Playwright, Cypress) und instrumentieren Code, um Anweisungs-, Zweig- oder Bedingungsabdeckung zu messen (z. B. coverage.py, JaCoCo). |
| **Werkzeuge für nichtfunktionales Testen** | Bewerten von Qualitätsmerkmalen, die manuell schwer oder gar nicht testbar sind | Erzeugen Tausende virtuelle Benutzer für Last- und Stresstests, analysieren Speicherlecks und Latenz, prüfen Barrierefreiheitsregeln oder führen dynamische Sicherheits- und Schwachstellenscanner (DAST) gegen aktive Endpunkte aus. |
| **DevOps-Werkzeuge** | Orchestrierung von Delivery-Pipelines, Workflow-Verfolgung, automatisierte Builds, CI/CD | Starten Builds bei Commits auf dem Haupt-Branch, führen bei jedem Pull Request mehrschichtige automatisierte Testsuiten aus, veröffentlichen JUnit-Berichte, setzen Quality Gates durch und automatisieren Artefaktpromotion und Bereitstellung. |
| **Werkzeuge für die Zusammenarbeit** | Kommunikation zwischen Rollen und gemeinsame Übersicht | Ermöglichen Echtzeit-Chat, Video-Pairing für Mob Testing, gemeinsame Wikis für laufende Testpläne, interaktive Whiteboards für Risiko-Workshops und asynchrone Review-Threads zu Pull Requests. |
| **Werkzeuge für Skalierbarkeit und Bereitstellungsstandardisierung** | Reproduzierbare, elastische Testumgebungen | Stellen schnell konsistente, isolierte Testumgebungen mit virtuellen Maschinen, Containerisierung (Docker), Orchestrierung (Kubernetes) oder Infrastructure-as-Code-Vorlagen bereit. |
| **Weitere unterstützende Werkzeuge** | Ad-hoc-Unterstützung, wenn sie im jeweiligen Kontext nützlich ist | Tabellen für Entscheidungstabellen und Checklisten, JSON/XML-Formatierer, API-Clients, SQL-Abfrageeditoren oder Bildschirmrekorder zum Festhalten von Belegen aus explorativen Sitzungen. |

Beachten Sie, dass **keine einzelne Kategorie die anderen ersetzt**. Ein Team kann ein erstklassiges UI-Testausführungswerkzeug kaufen und dennoch schwer behebbare Ausfälle ausliefern, wenn ihm statische Analysewerkzeuge zum Finden von Fehlern vor der Kompilierung, Werkzeuge für nichtfunktionale Tests von Lastspitzen am Black Friday oder Containerisierungswerkzeuge zum zuverlässigen Zurücksetzen von Staging-Datenbanken zwischen Testläufen fehlen.

## Zentrale Kategorien genauer betrachten

Einige Kategorien verdienen besondere Aufmerksamkeit, weil Prüfungsszenarien ihre Grenzen häufig vermischen:

### Testmanagementwerkzeuge und DevOps-Werkzeuge
**Testmanagementwerkzeuge** konzentrieren sich auf *Testartefakte und Steuerung*: Anforderungen mit Testfällen verknüpfen, manuelle oder automatisierte Testläufe planen, Fehlerlebenszyklen verfolgen, Baselines verwalten und Fortschritts- oder Abschlussberichte erstellen. **DevOps-Werkzeuge** konzentrieren sich auf den *automatisierten Delivery-Ablauf*: Build-Pipelines vom Quellcode bis zum Artefakt, Workflow-Auslöser, CI/CD-Ausführungsschranken und Feedbackschleifen der kontinuierlichen Integration. In reifen Organisationen sind beide eng integriert: Eine DevOps-Pipeline führt bei jedem Commit automatisierte Testsuiten aus und überträgt Bestehens- oder Fehlergebnisse zurück an das Testmanagementwerkzeug, damit Dashboards automatisch aktuell bleiben.

### Werkzeuge für statisches Testen und dynamische Ausführungswerkzeuge
**Werkzeuge für statisches Testen** untersuchen Arbeitsergebnisse, *ohne* das zu testende Programm auszuführen. Linter, Compiler, Scanner für statische Anwendungssicherheit (SAST) und Review-Kommentarplattformen finden Syntaxverstöße, ungenutzte Variablen, unsichere API-Aufrufe und fehlende Fehlerbehandlung direkt im Quellcode oder in Spezifikationen. Denken Sie daran, dass statische Analysewerkzeuge **Fehlalarme** ausgeben können, also sicheren Code als verdächtig markieren. Deshalb müssen Entwickler die Befunde kritisch prüfen.

**Werkzeuge für Testausführung und Testabdeckung** gehören dagegen zum **dynamischen Testen**: Sie führen die Software mit konkreten Eingaben aus, vergleichen tatsächliche Ergebnisse mit erwarteten Orakeln und erfassen, welche Anweisungen oder Zweige während des Laufs ausgeführt wurden.

### Warum Werkzeuge für nichtfunktionales Testen oft unverzichtbar sind
Manche Tests lassen sich allein durch Menschen nicht zuverlässig durchführen. Stellen Sie sich vor, Sie müssten prüfen, ob die Checkout-API eines Onlinehändlers bei 8.000 gleichzeitigen Kunden, die Rabattcodes einlösen, unter 400 Millisekunden bei p95 bleibt, oder 1.500 Endpunkte auf fehlerhafte SQL-Injection-Payloads untersuchen. **Werkzeuge für nichtfunktionales Testen** automatisieren Lastgenerierung, Telemetrieerfassung, dynamische Schwachstellenscans, Failover-Injektion und Ressourcenprofilierung, die manuelles Klicken niemals leisten könnte.

:::predict Ein Team nutzt einen Skriptgenerator, der eine OpenAPI-Spezifikation liest und automatisch 120 JSON-Payload-Varianten erstellt, darunter gültige Werte, Grenzwerte und Datensätze mit fehlenden Feldern. Ein separater CI-Runner führt diese Payloads in Staging aus und meldet die Zweigabdeckung. Welche zwei unterschiedlichen Werkzeugkategorien arbeiten zusammen?
Der Payload-Generator ist ein **Werkzeug für Testentwurf und Testimplementierung**, weil er Testfälle und Testdaten erstellt. Der CI-Runner und der Abdeckungsbericht kombinieren **Werkzeuge für Testausführung und Testabdeckung**, weil sie Prüfungen ausführen und die Abdeckung messen. Das geschieht innerhalb eines **DevOps-Werkzeugs**, der CI-Pipeline, welche die Ausführung orchestriert.
:::

## Werkzeugkategorien im Cloud-Commerce-Szenario zuordnen

Wenn man die Probleme der sechs E-Commerce-Teams auf die Werkzeugtabelle bezieht, wird klar, wo Investitionen tatsächlich helfen:

- **Problem 1: Tabellenchaos löst die Verknüpfung zwischen Anforderungen und Fehlern auf.** Führen Sie ein **Testmanagementwerkzeug** (oder einen integrierten Issue Tracker) ein, das User Stories, Testfälle, Testläufe und Fehlerberichte mit vollständiger Rückverfolgbarkeit verknüpft.
- **Problem 2: Sicherheitsfehler und uneinheitliche Formatierung werden erst nach dem Merge entdeckt.** Ergänzen Sie **Werkzeuge für statisches Testen** (Linter und SAST-Prüfungen) direkt in Pull-Request-Reviews.
- **Problem 3: Langsame, manuelle Regressionstests vor jeder Microservice-Freigabe.** Ergänzen Sie **Werkzeuge für Testentwurf** zum Erzeugen synthetischer Bestell- und Warenkorbdaten sowie **Werkzeuge für Testausführung und Testabdeckung**, die in **DevOps-CI/CD-Pipelines** eingebunden sind.
- **Problem 4: Der Checkout stürzt bei Blitzverkäufen ab.** Nutzen Sie **Werkzeuge für nichtfunktionales Testen** für wiederholbare Last-, Stress- und Latenzbenchmarks.
- **Problem 5: „Auf meinem Laptop funktioniert es“: unterschiedliche Umgebungen in sechs Teams.** Standardisieren Sie kurzlebige Testumgebungen mit **Werkzeugen für Containerisierung und Virtualisierung**.
- **Problem 6: Tester in drei Zeitzonen verpassen den Kontext instabiler Tests.** Kombinieren Sie **Werkzeuge für die Zusammenarbeit** (strukturierte Wikis, Chat-Benachrichtigungen und aufgezeichnete Reproduktionsclips) mit transparenten Pipeline-Dashboards.

:::warning Ein Werkzeug verstärkt Ihren vorhandenen Testprozess
Die Anschaffung von Werkzeugen behebt keine unklaren Anforderungen, schwaches Testdesign oder fehlende Disziplin bei der Fehlertriage. Wenn ein Team schlecht entworfene, schwer wartbare Prüfungen manuell ausführt, erzeugt ihre Automatisierung in einem CI-Werkzeug lediglich schneller verwirrendes Rauschen. Verbessern Sie zuerst den Testansatz und wählen Sie danach Werkzeuge, die zu konkreten Engpässen passen.
:::

:::exam-lens Was CTFL v4.0 in Abschnitt 6.1.1 prüft
Rechnen Sie mit kurzen, szenariobasierten K2-Fragen, in denen Sie eine beschriebene Funktion oder Aktivität der passenden Werkzeugkategorie **zuordnen** müssen. Achten Sie besonders auf diese leicht zu verwechselnden Zuordnungen:
- Synthetische Testdaten erstellen oder Testfälle aus Modellen erzeugen = **Werkzeuge für Testentwurf und Testimplementierung**, nicht Testausführung.
- Messen, welche Zeilen oder Zweige ausgeführt wurden = **Werkzeuge für Testausführung und Testabdeckung**.
- Last-, Stress- und Zuverlässigkeitstests oder DAST-Sicherheitsscans = **Werkzeuge für nichtfunktionales Testen**.
- Code-Reviews unterstützen oder Fehler im Quellcode ohne dessen Ausführung finden = **Werkzeuge für statisches Testen**.
- Container und VMs stabilisieren Testumgebungen = **Werkzeuge für Skalierbarkeit und Bereitstellungsstandardisierung**.
- Auch eine einfache **Tabelle** zählt als Testwerkzeug, wenn sie beim Testen hilft.
:::
