---
id: ctfl-l-2.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.2]
lang: de
title: "Teststufen, Testarten, Fehlernachtests und Regressionstests"
summary: "Unterscheidet die fünf Teststufen von CTFL v4.0.1, ordnet die vier zentralen Testarten den Stufen zu und grenzt Fehlernachtests von Regressionstests in CI- und Releaseabläufen ab."
origin: ai-draft
sources:
  - url: https://sre.google/sre-book/testing-reliability/
    title: "Testing for Reliability (Google SRE Book)"
    checked: '2026-12-30'
    expect:
      - unit test
      - integration test
      - system test
      - regression
      - hermetic
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Black Box Testing (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - black box testing
      - functional
  - url: https://csrc.nist.gov/glossary/term/white_box_testing
    title: "White Box Testing (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - white box testing
      - internal
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Ausfall während des Weihnachtsgeschäfts bei PeakGear Commerce
PeakGear Commerce aktualisiert den Microservice zur Reservierung von Warenbeständen vor einem Winterverkauf. Alle Unit-Tests der Entwickler bestehen. Bei einem Lasttest verliert der Webshop jedoch 12 % der Bestellungen, wenn er die externe ERP-API des Lagers aufruft. Die Führungskräfte fragen, warum „die Tests bestanden“ haben, obwohl der Vertrag der externen API nicht eingehalten wird. Sie fragen außerdem, ob Leistungstests zu Unit- oder Systemtests gehören und weshalb nach der Korrektur einer einzelnen Codezeile alte Checkout-Prüfungen erneut laufen. Die Unterscheidung zwischen **Teststufen**, **Testarten**, **Fehlernachtests** und **Regressionstests** schafft Klarheit.
:::

## Die fünf Teststufen nach CTFL v4.0.1

**Teststufen** sind Gruppen von Testaktivitäten, die gemeinsam organisiert und verwaltet werden. Jede Stufe ist eine zusammenhängende Phase oder Ebene mit eigenen Merkmalen: **Testobjekt, Testziele, Testbasis, typische Fehler und Ausfälle sowie Vorgehen und Verantwortlichkeiten**. Teststufen **überlappen zeitlich** häufig. In agilen Sprints laufen zum Beispiel Komponententests und die Planung von Abnahmetests oft gleichzeitig.

**CTFL v4.0.1 definiert fünf Teststufen**. Dabei werden Integrationstests ausdrücklich in Komponentenintegration und Systemintegration unterteilt:

| Teststufe | Testobjekt | Hauptziel | Typische Testbasis | Typisch verantwortlich |
|---|---|---|---|---|
| **1. Komponententest** *(Unit-Test)* | Einzelne Module, Klassen oder Funktionen, isoliert betrachtet | Interne Logik, Berechnungen und Fehlerbehandlung prüfen; Fehler früh finden | Detaillierter Entwurf, Code, Komponentenspezifikationen, Datenmodelle | Entwickler, meist mit Unit-Testframeworks und Testgerüsten |
| **2. Komponenten-Integrationstest** *(Unit-Integration)* | Schnittstellen und Interaktionen zwischen internen Komponenten | Schnittstellenabweichungen, Datenformatfehler und falsche Aufrufreihenfolge mit Top-down-, Bottom-up- oder Big-Bang-Strategien finden | Software- und Systementwurf, Sequenzdiagramme, interne API-Verträge | Entwickler, oft mit Mocks oder Stubs für benachbarte Komponenten |
| **3. Systemtest** | Vollständiges integriertes System oder Produkt | Durchgängiges Verhalten, funktionale Abläufe und nichtfunktionale Eigenschaften in repräsentativer Umgebung validieren | Systemspezifikationen, User Stories, Risikoanalyse, Architekturdokumente | Unabhängiges Testteam oder eingebettete QA, gegebenenfalls mit Simulation externer Teilsysteme |
| **4. Systemintegrationstest** | Schnittstellen zwischen dem getesteten System und **externen** Systemen oder Diensten | Reale Datenaustausche, Authentifizierung, Wiederholungen und Zeitüberschreitungen mit externen ERP-Systemen, Zahlungsdiensten oder Partner-APIs prüfen | Schnittstellenspezifikationen, OpenAPI- und Nachrichtenschemata, SLAs, Netzwerkprotokolle | Testteam oder Integrationsspezialisten in einer produktionsnahen Umgebung |
| **5. Abnahmetest** | Vollständiges System aus Nutzer-, Geschäfts- oder Betriebssicht | Validierung und Einsatzbereitschaft; Vertrauen schaffen, dass Bedürfnisse erfüllt sind | Geschäftsprozesse, Nutzerbedürfnisse, Verträge, Vorschriften, Betriebsabläufe | Vorgesehene Nutzer, Product Owner, Betrieb, Kunden oder Regulierungsstellen |

### Formen des Abnahmetests

CTFL v4.0.1 hebt sechs verbreitete Formen hervor, die sich danach unterscheiden, wer die Einsatzbereitschaft bewertet:

- **Benutzerabnahmetest (UAT)**: Reale oder repräsentative geschäftliche Nutzer prüfen, ob tägliche Abläufe den betrieblichen Bedürfnissen entsprechen.
- **Betrieblicher Abnahmetest (OAT)**: Betriebs- oder SRE-Teams prüfen Sicherungen, Notfallwiederherstellung, Failover, Überwachungsalarme, Wartungsaufgaben und Sicherheitsupdates.
- **Vertraglicher Abnahmetest**: Prüft, ob die Ergebnisse ausdrücklich vereinbarte Abnahmekriterien in einem Vertrag zwischen Anbieter und Kunde erfüllen.
- **Regulatorischer Abnahmetest**: Belegt die Einhaltung gesetzlicher, branchenbezogener oder sicherheitsbezogener Vorschriften, zum Beispiel HIPAA, PCI DSS oder Luftfahrtregeln.
- **Alpha-Test**: Potenzielle oder bestehende Nutzer beziehungsweise eine unabhängige Gruppe testen vor einer breiten Freigabe bei der **Organisation des Entwicklers**.
- **Beta-Test**: Externe Kunden oder Nutzer testen unter realen Bedingungen an **ihren eigenen Standorten**.

:::exam-lens Komponentenintegration oder Systemintegration
Achten Sie auf die **Grenze**, die in der Frage beschrieben wird. Aufrufe zwischen zwei internen PeakGear-Klassen wie `OrderService` und `DiscountCalculator` gehören zum **Komponenten-Integrationstest**. Aufrufe zwischen der fertigen Handelsplattform von PeakGear und einem **externen** Lager-ERP oder Zahlungsdienst gehören zum **Systemintegrationstest**.
:::

## Die vier zentralen Testarten und ihre Kombination mit Teststufen

**Teststufen** legen fest, *wo und in welchem Umfang* geprüft wird. **Testarten** gruppieren Aktivitäten nach den geprüften **Qualitätsmerkmalen**. Die meisten Testarten sind auf **jeder Teststufe** möglich, auch wenn manche besonders gut zu bestimmten Stufen passen, etwa Nutzbarkeit zu System- oder Abnahmetests.

CTFL v4.0.1 behandelt vier zentrale Testarten:

1. **Funktionales Testen** bewertet, *was* die Software tun soll. Ziele sind funktionale Vollständigkeit, Korrektheit und Angemessenheit. PeakGear kann zum Beispiel prüfen, ob die Umsatzsteuer für verschiedene Bundesstaaten korrekt berechnet und eine negative Menge abgewiesen wird.
2. **Nichtfunktionales Testen** bewertet, *wie gut* die Software unter realistischen Bedingungen arbeitet, nicht nur, ob eine Funktion vorhanden ist. Beispiele sind Leistungseffizienz, Zuverlässigkeit, Sicherheit, Nutzbarkeit, Kompatibilität, Wartbarkeit und Portabilität. Die Prüfung, ob PeakGear 5.000 gleichzeitige Käufer während des Feiertagsgeschäfts bewältigt, ist nichtfunktional.
3. **Black-Box-Testen** ist spezifikationsbasiert. Tests werden aus **externer Dokumentation** wie Anforderungen, User Stories, API-Spezifikationen oder Nutzerabläufen abgeleitet, **ohne interne Struktur oder Quellcode zu untersuchen**. Eine interne Umstrukturierung ändert die Black-Box-Erwartungen nicht, solange externe Verträge gleich bleiben.
4. **White-Box-Testen** ist strukturorientiert. Tests leiten sich aus **internen Implementierungsdetails** ab, etwa Quellcodezweigen, Kontrollflussgraphen, Datenbankschemata oder Systemarchitektur. Zu messen, ob Unit-Tests jeden `if/else`-Zweig des `DiscountCalculator` abdecken, ist White-Box-Testen.

### Teststufen und Testarten in einer zweidimensionalen Matrix

Testarten und Teststufen schließen einander nicht aus. Zusammen bilden sie ein **Raster**:

| Teststufe | Funktionales Beispiel | Nichtfunktionales Beispiel | Black-Box-Beispiel | White-Box-Beispiel |
|---|---|---|---|---|
| **Komponente** | Steuerberechnung ergibt für eine Beispiel-Postleitzahl 8 % | Mikrobenchmark prüft, ob die Schleife unter 1 ms läuft | Grenzwerte aus der Funktionsbeschreibung | 100 % Zweigabdeckung der Steuerlogik erreichen |
| **System** | Käufer schließt den Checkout mit gespeicherter Karte ab | Lasttest hält 5.000 RPS bei unter 300 ms p95 | Durchgängiges Checkout-Szenario aus einer User Story | Protokolle zeigen, dass der Retry-Circuit-Breaker ausgelöst wurde |
| **Abnahme** | Lagerleitung genehmigt den Ablauf für Massenretouren | Barrierefreiheitsprüfung mit Screenreader erfüllt WCAG | Geschäftlicher Ablauf wird von UAT-Nutzern anhand einer Checkliste geprüft | Selten verwendet, da der Fokus meist auf externem Nutzen liegt |

:::predict Ein Entwickler untersucht die `catch`-Blöcke einer internen Zahlungswiederholungsfunktion und schreibt Tests, die gezielt jeden Fehlerbehandlungszweig auslösen, damit die Latenz bei einem Timeout unter 50 ms bleibt. Welche Teststufe und welche Testarten liegen vor?
**Komponententest**, da eine einzelne Funktion isoliert geprüft wird. Es ist **White-Box-Testen**, weil die internen `catch`-Zweige die Tests bestimmen, und **nichtfunktionales Testen**, weil ein Latenz- beziehungsweise Leistungslimit gilt. Zusätzlich wird funktionales Verhalten der Fehlerbehandlung geprüft.
:::

## Fehlernachtest und Regressionstest unterscheiden

Nach jeder Codeänderung, ob Fehlerbehebung oder neue Funktion, schützen zwei unterschiedliche prüfungsbezogene Aktivitäten die Releasequalität:

| Merkmal | **Fehlernachtest** *(Wiederholungstest)* | **Regressionstest** |
|---|---|---|
| **Hauptzweck** | Bestätigen, dass der **ursprüngliche Fehler tatsächlich behoben** wurde | Prüfen, dass die Änderung **unveränderte Teile** der Software oder verbundene Systeme nicht beschädigt hat |
| **Ausgeführte Tests** | Der oder die Tests, die zuvor **fehlgeschlagen** sind, sowie gegebenenfalls neue Tests zur Reproduktion des Fehlers | Zuvor **bestandene** Tests für betroffene Bereiche, gemeinsame Abhängigkeiten und wichtige Abläufe |
| **Umfang** | Eng und auf den konkreten behobenen Fehler begrenzt | Breiter: geänderte Komponente, benachbarte Module und manchmal verbundene externe Systeme |
| **Nutzen der Automatisierung** | Nützlich, wenn sich der Fehler in einem automatisierten Skript reproduzieren lässt; für die Überprüfung oft einmal manuell ausgeführt | **Besonders gut automatisierbar**: Testsuiten laufen wiederholt und wachsen über Releases hinweg |
| **Rolle der Auswirkungsanalyse** | Meist nicht erforderlich, weil der Zieldefekt bekannt ist | Wichtig, um eine passende Teilmenge zu wählen, wenn die ganze Suite bei jedem Commit zu langsam wäre |

Bei PeakGear Commerce löst die Korrektur verlorener ERP-Reservierungen **beides** aus:

1. **Fehlernachtest**: Das konkrete ERP-Timeout-Szenario erneut ausführen, bei dem 12 % der Bestellungen verschwanden, und prüfen, dass keine Bestellung mehr verloren geht.
2. **Regressionstest**: Die breitere automatisierte Testsuite für Warenkorbsummen, kombinierte Rabattaktionen, Zahlungseinzug, E-Mail-Belege und Bestandsrückbuchung ausführen. So wird geprüft, dass die Wiederholungslogik keine doppelten Reservierungen oder langsameren Checkout-Abläufe verursacht.

:::warning Prinzip 5 bei wachsenden Regressionssuiten beachten
Regressionssuiten wachsen mit jedem Release. Alle Tests manuell auszuführen wird daher schnell zu teuer. Automatisieren Sie stabile, wertvolle Regressionstests in CI/CD, insbesondere bei DevOps. Nutzen Sie außerdem eine **Auswirkungsanalyse** und risikobasierte Priorisierung, um umfangreiche Läufe auf Bereiche mit tatsächlicher Änderungswirkung zu konzentrieren.
:::

:::exam-lens Auf den Begriff „Wiederholungstest“ achten
CTFL verwendet **Fehlernachtest** für die Prüfung, ob eine *bekannte Fehlerbehebung funktioniert hat*. Zu prüfen, ob *andere Funktionen* nach der Korrektur weiterhin funktionieren, ist immer **Regressionstest**. Beschreibt eine Frage das erneute Ausführen einer Testsuite nach einem Umgebungs- oder Betriebssystemupdate, um Nebenwirkungen zu prüfen, geht es um **Regressionstest** und zugleich um Wartungstest, der später behandelt wird.
:::

## Teststufen, Testarten und Änderungsprüfungen abstimmen

Klare Begriffe beseitigen die Verwirrung bei PeakGear: Unit-Tests konzentrieren sich auf isolierte Logik und präzise White-Box-Prüfungen. Systemintegrationstests sichern ausdrücklich den Vertrag mit dem externen ERP. Nichtfunktionale Lasttests messen die Spitzenkapazität im Feiertagsgeschäft. Abnahmetests bestätigen die betriebliche Einsatzbereitschaft. CI-Pipelines führen Fehlernachtests und Regressionstests bei jedem Patch automatisch aus.
