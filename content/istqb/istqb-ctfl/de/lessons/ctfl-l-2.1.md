---
id: ctfl-l-2.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.1]
lang: de
title: "Testen in verschiedenen SDLC-Modellen: Test-First-Ansätze und DevOps-Pipelines"
summary: "Erklärt, wie sequenzielle, iterative und inkrementelle Lebenszyklen das Testen prägen, vermittelt allgemeine gute Praktiken für SDLC-Modelle, unterscheidet TDD, ATDD und BDD und bewertet Vorteile und Risiken von DevOps für das Testen."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/software_development_life_cycle
    title: "Software Development Life Cycle (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - software development life cycle
  - url: https://dora.dev/capabilities/continuous-integration/
    title: "Continuous Integration (DORA)"
    checked: '2026-12-30'
    expect:
      - continuous integration
      - automated
      - trunk
  - url: https://dora.dev/capabilities/test-automation/
    title: "Test Automation (DORA)"
    checked: '2026-12-30'
    expect:
      - test automation
      - automated tests
      - feedback
  - url: https://agilemanifesto.org/
    title: "Manifesto for Agile Software Development"
    checked: '2026-12-30'
    expect:
      - working software
      - responding to change
      - customer collaboration
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Zwei Bereitstellungsmodelle in einem Fintech-Unternehmen: LedgerLink
LedgerLink betreibt zwei sehr unterschiedliche Produkte. Das zentrale Gateway für den Zahlungsausgleich wird unter strenger Bankenaufsicht mit einem phasenbasierten, sequenziellen Lebenszyklus zweimal pro Jahr veröffentlicht. Die kundenorientierte Webanwendung für Rechnungen wird dagegen über eine CI/CD-Pipeline mehrmals täglich bereitgestellt. Ein frisch beförderter Engineering-Direktor versucht, beiden Teams dieselben Sprint-Zeremonien, Regressionstermine und manuellen Freigabeformulare vorzuschreiben. Daraufhin kommt die Webanwendung kaum noch voran, während das Abrechnungsteam wegen fehlender regulatorischer Abschlussgates alarmiert ist. Wer versteht, wie die Wahl des SDLC das Testen verändert, vermeidet diese Fehlanpassung.
:::

## Wie das gewählte SDLC-Modell das Testen prägt

Ein **Softwareentwicklungslebenszyklusmodell (SDLC)** beschreibt die Phasen, ihre Reihenfolge und den Takt des Feedbacks, mit denen Ideen in bereitgestellte Software umgesetzt werden. Ein Team kann ein **sequenzielles Modell** wie Wasserfall oder V-Modell, ein **iteratives Modell** wie Prototyping oder Spiralmodell oder ein **inkrementelles beziehungsweise agiles Modell** wie Scrum oder Kanban verwenden. Die Wahl wirkt sich direkt auf mehrere Aspekte des Testens aus:

- **Umfang und Zeitpunkt der Testaktivitäten**: In sequenziellen Modellen konzentriert sich die dynamische Testausführung oft auf das Projektende, wenn Phasen abgeschlossen sind. Iterative und inkrementelle Modelle führen Testaktivitäten fortlaufend in jedem kurzen Zyklus aus.
- **Detailgrad der Testdokumentation**: Phasenorientierte Projekte pflegen meist im Voraus ausgearbeitete Testpläne, Rückverfolgbarkeitsmatrizen und formelle Abschlussberichte. Agile Teams setzen eher auf schlanke, fortlaufend gepflegte Dokumentation, gemeinsam festgelegte Kriterien für User Stories und automatisierte ausführbare Prüfungen.
- **Auswahl der Testverfahren und des Testansatzes**: Bei sequenziellen Bereitstellungen mit hohen Sicherheitsanforderungen stehen formaler spezifikationsbasierter Entwurf und vollständige Auditnachweise im Vordergrund. Schnell veränderliche inkrementelle Teams verwenden häufiger risikobasierte Prüfungen, exploratives Testen und automatisierte Regressionssicherung.
- **Umfang der Testautomatisierung**: Bei häufigen Releases ist eine starke Automatisierung wichtig, damit Regressionstests Minuten statt Tage dauern. Bei einmaligen oder selten veränderten Builds kann sich eine geringere Investition in Automatisierung rechtfertigen.
- **Rolle und Verantwortung der Tester**: In sequenziellen Teams arbeiten spezialisierte Testteams oft nach einer Übergabe in getrennten Phasen. In Agile- und DevOps-Teams arbeiten Tester fachübergreifend mit, wirken an Anforderungen mit und unterstützen Entwickler bei Qualitätspraktiken.

| SDLC-Stil | Bereitstellungsrhythmus | Zeitpunkt der dynamischen Ausführung | Typische Dokumentation | Regressionsstrategie |
|---|---|---|---|---|
| **Sequenziell (Wasserfall / V-Modell)** | Lineare Phasen, seltene große Releases | Nach Implementierung der jeweiligen Phase oder des Builds | Umfangreiche formelle Testpläne, Matrizen und Phasenfreigaben | Manuelle oder geplante automatisierte Regression vor einem größeren Release |
| **Iterativ** | Wiederholte Zyklen zur Weiterentwicklung eines Gesamtsystems oder Prototyps | In jeder Iteration, während sich Funktionen entwickeln | Mittlerer Umfang, Aktualisierung mit zunehmender Reife der Prototypen | Wachsende Regressionssuite für stabilisierte Arbeitsabläufe |
| **Inkrementell / agil (Scrum, Kanban)** | Kurze feste Iterationen mit lieferbaren Inkrementen | Fortlaufend in jedem Sprint, überlappende Teststufen | Schlank, mit Abnahmekriterien und lebender Dokumentation | Stark automatisierte CI-Regression bei jedem Merge oder über Nacht |

## Gute Testpraktiken für alle SDLC-Modelle

Trotz unterschiedlicher Takte und Werkzeuge gelten **vier gute Testpraktiken für jedes SDLC-Modell**, ob sequenziell, agil oder DevOps:

1. **Jeder Softwareentwicklungsaktivität entspricht eine Testaktivität.** Dadurch wird jedes erzeugte Arbeitsergebnis geprüft, von den ersten Anforderungen bis zu den Bereitstellungspaketen.
2. **Jede Teststufe hat eigene Testziele.** Komponententests isolieren zum Beispiel einzelne Funktionen, während Abnahmetests prüfen, ob das System für echte geschäftliche Nutzer geeignet ist. So werden Lücken und unnötige Doppelarbeit vermieden.
3. **Testanalyse und Testentwurf für eine Teststufe beginnen während der entsprechenden Entwicklungsaktivität.** Das ist eine konkrete Anwendung von Shift Left: Testbedingungen für das System entstehen bereits beim Schreiben der Systemspezifikation und nicht erst nach Fertigstellung des Codes.
4. **Tester wirken an der Prüfung von Arbeitsergebnissen mit, sobald Entwürfe vorliegen.** So lassen sich Unklarheiten, fehlende Randfälle und Probleme der Testbarkeit erkennen, solange Änderungen noch wenig kosten.

:::exam-lens Allgemeine Praktiken und SDLC-spezifische Entscheidungen
Fragt eine CTFL-Aufgabe nach einer Testpraxis, die für **alle SDLC-Modelle** gilt, sind diese vier Prinzipien relevant: passende Testaktivitäten zu Entwicklungsaktivitäten, stufenspezifische Ziele, frühzeitige Analyse und Entwurf passend zur Entwicklung sowie frühe Beteiligung von Testern an Entwurfsprüfungen. Umfangreiche Dokumentation und Scrum-Zeremonien hängen vom jeweiligen Kontext ab.
:::

## Test-First-Ansätze: TDD, ATDD und BDD

Drei verbreitete Entwicklungsansätze nutzen Tests, um Programmierung und Entwurf **anzuleiten**, statt Tests erst nach Abschluss der Implementierung zu schreiben. Alle drei setzen das Prinzip des frühen Testens und Shift Left um, weil Teams ausführbare Erwartungen **vor** dem Schreiben des Produktivcodes festlegen.

### Testgetriebene Entwicklung (TDD)

**TDD** arbeitet auf Entwickler- beziehungsweise Komponentenebene in einer engen Schleife aus Rot, Grün und Refactoring:
1. Einen kleinen automatisierten Test schreiben, der ein gewünschtes Verhalten beschreibt und zunächst fehlschlägt (Rot).
2. Gerade genug Produktivcode schreiben, damit der Test besteht (Grün).
3. Den Code bereinigen und umstrukturieren, während alle Tests weiterhin bestehen.

TDD fördert eine sauberere, stärker modulare Codegestaltung und erzeugt automatisch eine schnelle Regressionstestsuite auf Komponentenebene.

### Abnahmetestgetriebene Entwicklung (ATDD)

Bei **ATDD** kommen Entwickler, Tester und geschäftliche Stakeholder, die sogenannten „Three Amigos“, vor der Implementierung einer User Story zusammen. Gemeinsam leiten sie konkrete Abnahmekriterien und ausführbare Abnahmetests ab, die das erwartete Verhalten für reale Nutzer beschreiben. Die Entwicklung erfolgt anhand dieser gemeinsam vereinbarten Tests. Dadurch sinkt das Risiko, dass geschäftliche Erwartungen und implementierter Code auseinanderliegen.

### Verhaltensgetriebene Entwicklung (BDD)

**BDD** beschreibt das gewünschte Anwendungsverhalten in **einfacher, strukturierter natürlicher Sprache**, oft in der Form Given/When/Then. Fachfremde Stakeholder, Product Owner, Tester und Entwickler können diese Beschreibungen lesen und gemeinsam vereinbaren. Lesbare Szenarien lassen sich häufig direkt in automatisierte Abnahmetests umsetzen und dienen als fortlaufende Dokumentation des Systemverhaltens.

| Ansatz | Schwerpunkt | Hauptbeteiligte | Zuerst erstelltes zentrales Arbeitsergebnis | Hauptvorteil |
|---|---|---|---|---|
| **TDD** | Code- und Komponentenverhalten | Entwickler | Fehlgeschlagener Unit- oder Komponententest | Modulare Gestaltung und schnelles Feedback für Entwickler |
| **ATDD** | User Story und Abnahme | Fachbereich, Entwicklung und Test | Gemeinsame Abnahmetests aus den Story-Kriterien | Missverständnisse der Anforderungen vor dem Programmieren aufdecken |
| **BDD** | Systemverhalten in Fachbegriffen | Stakeholder, Produkt, Entwicklung und Test | Strukturierte Szenarien in natürlicher Sprache, etwa Given/When/Then | Gemeinsames Verständnis und fortlaufende Dokumentation |

:::predict Das Rechnungsteam von LedgerLink möchte, dass Product Manager, Compliance-Analysten und Entwickler vor dem Schreiben des API-Codes die Regeln für Rechnungsfreigaben in einfacher Sprache abstimmen und genau diese Szenarien anschließend automatisieren. Welcher Test-First-Ansatz passt am besten?
**Verhaltensgetriebene Entwicklung (BDD)**, eng verbunden mit der Zusammenarbeit aus ATDD. BDD nutzt Szenarien in natürlicher Sprache, die technische und nichttechnische Beteiligte verstehen und die Werkzeuge direkt als ausführbare Prüfungen automatisieren können.
:::

## DevOps und seine Auswirkungen auf das Testen

**DevOps** ist ein organisatorischer und kultureller Ansatz, der Entwicklung einschließlich Testen und Betrieb auf gemeinsame Bereitstellungsziele ausrichtet. QA und Betrieb werden nicht als getrennte Kontrollinstanzen behandelt, die erst nach dem Programmieren aktiv werden. DevOps betont **Teamautonomie, schnelle Feedbackschleifen, integrierte Toolchains, kontinuierliche Integration (CI) und kontinuierliche Bereitstellung (CD)**.

### Vorteile von DevOps für das Testen

- **Schnelles Feedback zur Codequalität**: Automatisierte CI-Builds führen Unit-, Komponenten- und Integrationstests sowie statische Analysen bei jedem Commit auf dem Hauptzweig aus. Regressionen fallen dadurch oft innerhalb von Minuten auf.
- **Stärkeres Shift Left**: Entwickler liefern vor dem Merge besseren Code mit automatisierten Prüfungen. Fehlerhafte Builds blockieren dadurch seltener die Arbeit der Kollegen.
- **Automatisierte Bereitstellung und reproduzierbare Umgebungen**: Infrastructure as Code und automatisierte Bereitstellung verringern Unterschiede zwischen Test und Produktion, die sonst zu „Bei mir funktioniert es“ führen.
- **Sichtbarkeit nichtfunktionaler Eigenschaften**: Automatisierte Pipelines machen Leistungs-, Sicherheits- und Zuverlässigkeitskennzahlen fortlaufend sichtbar, statt erst in einer späten Testphase vor dem Start.
- **Weniger wiederkehrende Regressionsrisiken**: Häufige automatisierte Regressionstests senken die Wahrscheinlichkeit, dass kleine Änderungen ausgereifte Funktionen beschädigen.

### Risiken und Herausforderungen von DevOps beim Testen

DevOps ist keine kostenlose Magie. CTFL hebt konkrete Abwägungen hervor, die Teams bewusst handhaben müssen:

- **Kosten für Einrichtung und Wartung der Pipeline**: Eine verlässliche CI/CD-Bereitstellungspipeline zu entwerfen, abzusichern und zu betreiben erfordert laufenden Entwicklungsaufwand.
- **Anforderungen an CI-Werkzeuge**: Teams müssen automatisierte Testframeworks, kurzlebige Umgebungen und Artefaktregister einführen, konfigurieren und warten.
- **Hoher Automatisierungsaufwand und instabile Tests**: Schnelle, verlässliche Testsuiten benötigen disziplinierte Wartung. Schlecht entworfene automatisierte Tests erzeugen Fehlalarme und verzögern jeden Merge.
- **Manuelles Testen bleibt wichtig**: Ein hoher Automatisierungsgrad beseitigt nicht den Bedarf an manuellem explorativem Testen, Nutzbarkeitsbewertungen oder der Untersuchung komplexer Nutzerabläufe, insbesondere bei schnell wechselnden Anforderungen.

:::warning Eine grüne CI-Pipeline bedeutet nicht, dass manuelles Testen entfällt
Das Rechnungsteam von LedgerLink feiert gelegentlich eine vollständig automatisierte Pipeline und lässt explorative Sitzungen aus. Automatisierte Prüfungen erkennen bekannte Regressionen schnell. Menschen mit Erfahrung werden weiterhin gebraucht, um unerwartete Reibung in Abläufen, verwirrende Fehlermeldungen und nicht vorab beschriebene Randfälle zu finden.
:::

## Die Strategie an LedgerLinks zwei Produkte anpassen

LedgerLink erzwingt keine starre Vorlage mehr für beide Produkte, sondern berücksichtigt den Einfluss des SDLC auf das Testen. Das zweimal jährlich veröffentlichte Gateway für den Zahlungsausgleich behält eine strukturierte Rückverfolgbarkeit nach dem V-Modell, formelle Phasenabschlussberichte und regulatorische Abnahmeprüfungen. Statische Prüfungen und Testanalyse beginnen trotzdem früher, bereits beim Entwurf der Anforderungen. Die Rechnungs-Webanwendung nutzt TDD, BDD-Szenarien, automatisierte CI/CD-Regressionsgates und gezieltes exploratives Testen innerhalb kurzer Inkremente. Beide Produkte folgen den vier allgemeinen Testpraktiken für SDLC-Modelle, jeweils in dem Takt und Umfang, der zum jeweiligen Kontext passt.
