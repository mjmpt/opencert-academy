---
id: ctfl-l-3.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-3.1]
lang: de
title: "Grundlagen des statischen Testens: Arbeitsergebnisse, Nutzen und Abgrenzung zum dynamischen Testen"
summary: "Erkennt Arbeitsergebnisse für manuelle Reviews und automatisierte statische Analysen, erklärt den wirtschaftlichen und qualitativen Nutzen statischer Tests und grenzt sie in der ISTQB CTFL v4.0 Prüfung von dynamischen Tests ab."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Static Testing
  - url: https://owasp.org/www-community/Source_Code_Analysis_Tools
    title: "Source Code Analysis Tools (OWASP)"
    checked: '2026-12-30'
    expect:
      - static analysis
      - source code
      - false positive
  - url: https://owasp.org/www-community/Vulnerability_Scanning_Tools
    title: "Vulnerability Scanning Tools (OWASP)"
    checked: '2026-12-30'
    expect:
      - dynamic
      - automated
      - vulnerabilities
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Ein Fehler in einer Abrechnungsregel, bevor eine Codezeile existiert
Bei der Sprint-Verfeinerung für eine regionale Rechnungsplattform liest ein Tester einen Entwurf für eine User Story zur Rundung der Umsatzsteuer. Ein Absatz verlangt kaufmännisches Runden je Einzelposition, eine Fußnote dagegen Banker's Rounding auf der Rechnungssumme. Anwendungs-Code und Testumgebung existieren noch nicht. Wird der Widerspruch bei der Verfeinerung des Backlogs erkannt, kostet die Klärung fünfzehn Minuten statt mehrere Tage Fehlersuche bei strittigen Centbeträgen in Tausenden produktiven Rechnungen.
:::

## Was statisches Testen ausmacht

Statisches Testen bewertet ein Software-Arbeitsergebnis, ohne die zu testende Software auszuführen. Statt Eingaben zu liefern und Laufzeitausgaben zu beobachten, untersuchen Teams Artefakte direkt mit zwei ergänzenden Verfahren: manueller Prüfung, also Reviews, und werkzeuggestützter Bewertung durch statische Analyse.

Bei manuellen Reviews beurteilen Menschen Verständlichkeit, Korrektheit, Vollständigkeit, Konsistenz, Lesbarkeit und Testbarkeit. Statische Analyse verwendet automatisierte Werkzeuge, die strukturierte Artefakte wie Quellcode, Infrastrukturvorlagen, API-Schemata oder formale Modelle anhand von Regeln verarbeiten. Auch Rechtschreib- und Lesbarkeitsprüfungen zählen dazu, weil sie Dokumentstrukturen automatisch untersuchen, ohne ein Programm auszuführen.

Statisches Testen unterstützt sowohl **Verifikation**, also die Prüfung, ob ein Arbeitsergebnis festgelegte Anforderungen und Standards erfüllt, als auch **Validierung**, also die Prüfung, ob es tatsächliche Stakeholder-Bedürfnisse erfüllt. Tester arbeiten häufig bereits bei Example Mapping, gemeinsamer Story-Erstellung und Backlog-Verfeinerung mit Product Ownern, Business-Analysten und Entwicklern. Sie prüfen, ob Backlog-Einträge die Definition of Ready des Teams erfüllen und vor dem Programmieren testbare Abnahmekriterien enthalten.

In modernen Bereitstellungspipelines läuft statische Analyse automatisch in CI-Workflows bei jedem Pull Request. Teams konfigurieren Linter, Typprüfer, Komplexitätsanalysatoren und SAST-Scanner für statische Anwendungssicherheit. Diese melden Fehler, Wartbarkeitsprobleme und Sicherheitslücken unmittelbar nach einem Commit.

## Mit statischen Tests prüfbare Arbeitsergebnisse (FL-3.1.1)

Fast jedes lesbare Arbeitsergebnis kann statisch geprüft werden. Manuelle Reviews und automatisierte statische Analyse stellen jedoch unterschiedliche Anforderungen an das Format des Artefakts. Reviews eignen sich für nahezu jedes von Menschen lesbare und interpretierbare Artefakt. Statische Analyse benötigt eine formale Struktur oder Syntax, die Werkzeuge zuverlässig verarbeiten können.

| Arbeitsergebnis | Manuelles Review geeignet? | Statische Analyse geeignet? | Typische gefundene Fehler |
|---|---|---|---|
| Anforderungsspezifikationen und User Stories | Ja | Eingeschränkt, etwa Lesbarkeit, Rechtschreibung und Formatregeln | Mehrdeutigkeit, Widersprüche, fehlende Abnahmekriterien, nicht testbare Aussagen |
| Quellcode und Unit-Test-Code | Ja | Ja, etwa Linter, SAST und Typprüfer | Nicht deklarierte Variablen, unerreichbarer Code, hohe Komplexität, unsichere Injection-Punkte |
| Architektur- und Entwurfsmodelle | Ja | Ja, sofern eine formale Modellierungssyntax genutzt wird | Schlechte Modularisierung, ineffiziente Datenschemata, fehlerhafte Schnittstellenverträge |
| Testpläne, Testfälle und Test-Charta | Ja | Eingeschränkt, etwa Vorlagenkonformität und Grammatik | Lücken in der Abdeckung der Testbasis, unklare erwartete Ergebnisse, doppelte Fälle |
| Backlog-Einträge und Verträge | Ja | Eingeschränkt, etwa Rechtschreibung und Strukturregeln | Umfangslücken, widersprüchliche rechtliche oder SLA-Pflichten, unrealistische Annahmen |
| Kompilierte ausführbare Dateien Dritter | Nein, schwer zu interpretieren | Im Allgemeinen nein, oft durch Lizenzbedingungen untersagt | Keine geeigneten Ziele für gewöhnliche statische Tests |
| Verschlüsselte Nutzdaten oder nicht transparente Binärdateien | Nein | Nein | Nicht lesbar und strukturell nicht zulässig analysierbar |

Wenn eine Prüfungsfrage fragt, ob ein konkretes Dokument statisch geprüft werden kann, wenden Sie zwei Filter an. Kann eine fachkundige Person es lesen und bewerten? Dann ist ein Review möglich. Hat es eine formale Syntax, die ein Parser rechtmäßig untersuchen kann? Dann ist auch statische Analyse möglich. Nicht transparente ausführbare Dateien Dritter scheitern an beiden Punkten: Menschen können sie kaum lesen und Lizenzbedingungen verbieten oft Reverse Engineering oder Werkzeuganalysen.

:::predict Ein Team übernimmt ein nicht mehr gewartetes Zahlungs-SDK eines Drittanbieters. Es liegt nur als signierte Binärbibliothek vor und die strenge Endbenutzerlizenz untersagt Dekompilierung. Welche statische Testtechnik sollte das Team auf das SDK selbst anwenden?
Weder manuelles Review noch statische Analyse eignen sich für die Binärdatei des Drittanbieters. Menschen können kompilierten Maschinencode nicht zuverlässig interpretieren, und die Lizenz untersagt Dekompilierung oder Analyse. Das Team sollte stattdessen den eigenen Wrapper-Code und die Integrationsverträge statisch prüfen und das SDK zur Laufzeit dynamisch testen, etwa mit API-Integrations- und Vertragstests.
:::

## Der praktische Nutzen statischer Tests (FL-3.1.2)

Teams zögern manchmal, formelle Reviews zu planen oder Regeln für statische Analyse zu pflegen, weil dafür sichtbar Arbeitszeit anfällt. In echten Projekten bringt statisches Testen jedoch meist deutliche Nettoeinsparungen bei Zeitplan, Fehlerzahl und Wartungsaufwand.

Fünf wesentliche Vorteile erklären den Nutzen:

1. **Fehler früh im SDLC erkennen**: Reviews decken fehlerhafte Anforderungen, Entwürfe und vage Abnahmekriterien auf, lange bevor Code vorliegt. Das setzt den Grundsatz des frühen Testens um und verhindert, dass Fehler in nachgelagerte Implementierungen und Testartefakte gelangen.
2. **Fehler erkennen, die dynamische Tests nicht sichtbar machen**: Bei der Programmausführung lassen sich Fehler in nicht ausführbaren Dokumenten wie Verträgen oder Architekturdiagrammen nicht aufdecken. Auch bei ausführbarem Code sind tote oder unerreichbare Zweige, Abweichungen von Codierungsstandards und nicht wie vorgesehen umgesetzte Architektur schwer dynamisch zu erkennen.
3. **Qualität bewerten und Vertrauen stärken**: Stakeholder prüfen Spezifikationen darauf, ob der Text tatsächlich den Nutzerbedarf wiedergibt und nicht nur Annahmen. Erfolgreiche statische Prüfungen stärken das Vertrauen in Anforderungen und Code, bevor teure Systemumgebungen belegt werden.
4. **Gemeinsames Verständnis und bessere Kommunikation**: Entwickler, Tester, Business-Analysten, Betrieb und Sicherheit schaffen in Reviews eine gemeinsame Sprache und legen verborgene Annahmen früh offen.
5. **Gesamtkosten und Nacharbeit senken**: Ein Review kostet zunächst Zeit. Eine Mehrdeutigkeit bei der Verfeinerung zu beheben dauert jedoch Minuten statt integrierte Dienste umzuschreiben, beschädigte Daten zu migrieren und nach Systemtests erneut zu prüfen. Automatisierte statische Analyse findet bestimmte Codefehler schneller und mit weniger Aufwand als vollständige dynamische Testsuiten.

:::warning Meldungen aus statischer Analyse brauchen menschliche Prüfung
Automatisierte statische Analyse erzeugt häufig **falsch positive Meldungen**. Dabei erscheinen Code-Muster syntaktisch riskant, obwohl sie im Laufzeitkontext sicher sind. Wird jede Warnung ohne Prüfung zur Release-Sperre, ignorieren Entwickler das Werkzeug irgendwann. Teams sollten Regelwerke anpassen, bekannte Altbefunde als Baseline festhalten und menschliche Prüfungen auf schwerwiegende Kategorien konzentrieren.
:::

## Statisches und dynamisches Testen im Vergleich (FL-3.1.3)

Statisches und dynamisches Testen verfolgen dasselbe Ziel: Fehler finden und Softwarequalität verbessern. Sie **ergänzen einander**, sind aber nicht austauschbar. Eine ausgereifte Qualitätsstrategie verbindet beides, weil die Verfahren unterschiedliche Problemklassen besonders gut aufdecken.

| Merkmal | Statisches Testen | Dynamisches Testen |
|---|---|---|
| **Ausführung erforderlich?** | Nein, das Arbeitsergebnis wird nicht ausgeführt | Ja, Software muss kompiliert, bereitgestellt oder gestartet werden |
| **Wie Fehler sichtbar werden** | Fehler werden direkt im Artefakt gefunden | Es treten Ausfälle auf; anschließende Fehlersuche bestimmt den zugrunde liegenden Fehler |
| **Umfang der Artefakte** | Ausführbare und nicht ausführbare Arbeitsergebnisse | Nur ausführbare Software |
| **Schwer erreichbare Pfade** | Seltene Fehlerbehandlungen und tote Codepfade lassen sich einfach prüfen | Konkrete Testdaten und Umgebungszustände sind nötig, um Pfade zu erreichen |
| **Bewertete Qualitätsmerkmale** | Merkmale ohne Ausführung, etwa Lesbarkeit, Wartbarkeit, Komplexität und Standardkonformität | Laufzeitmerkmale wie Leistungseffizienz, Speicherverbrauch, gleichzeitige Nutzung und Bedienbarkeit |
| **Benötigte Haupteingaben** | Arbeitsergebnis, Standards, Checklisten und Analyseregeln | Ausführbarer Build, Testumgebung, Testdaten und Testfälle |

Ein häufiger Prüfungsfehler ist die Verwechslung dessen, was statisches Testen **direkt** findet, mit dem, was dynamisches Testen **indirekt** sichtbar macht. Liest ein Reviewer `if (discount > 100)` und erkennt einen Logikfehler, hat er den Fehler selbst identifiziert. Ein automatisierter End-to-End-Test, der einen Coupon anwendet und eine negative Rechnungssumme erhält, beobachtet einen **Ausfall**. Danach muss ein Entwickler das System untersuchen und den Ausfall auf den verantwortlichen Fehler zurückführen.

### Fehlerarten, die statisch einfacher oder günstiger zu finden sind

Der CTFL-v4.0-Lehrplan nennt mehrere Fehlerkategorien, bei denen statisches Testen dynamische Tests hinsichtlich Geschwindigkeit, Zuverlässigkeit oder Abdeckung übertrifft:

- **Anforderungsfehler**: Widersprüche, Mehrdeutigkeiten, Auslassungen, Duplikate, Ungenauigkeiten und Inkonsistenzen in User Stories und Spezifikationen.
- **Entwurfsfehler**: Schlechte Modularisierung, starke Kopplung, zyklische Abhängigkeiten oder ineffiziente Datenbankstrukturen in Diagrammen und Schemata.
- **Bestimmte Programmierfehler**: Nicht definierte oder deklarierte Variablen, unerreichbarer Code, doppelte Logik und übermäßige zyklomatische Komplexität.
- **Abweichungen von Standards**: Verstöße gegen Namenskonventionen, Formatvorgaben, Dokumentationsvorlagen oder verpflichtende API-Muster.
- **Falsche Schnittstellenspezifikationen**: Unterschiedliche Parameteranzahl, inkompatible Datentypen oder vertauschte Argumentreihenfolge zwischen Aufrufer und Ziel.
- **Bestimmte Sicherheitslücken**: Statische Muster wie Pufferüberläufe, fest codierte Geheimnisse, SQL-Zeichenfolgenverkettung oder unsichere Deserialisierung.
- **Lücken in der Abdeckung der Testbasis**: Fehlende Tests für ein Abnahmekriterium, eine Vorschrift oder einen Grenzfall, die beim Review von Testmitteln auffallen.

Dynamisches Testen bleibt notwendig, um Laufzeitverhalten unter realistischen Lasten zu validieren, Datenbanksperren bei gleichzeitiger Nutzung zu prüfen, Latenz zu messen, Browserdarstellung zu kontrollieren und externe Integrationen ohne verfügbaren Quellcode auszuführen.

### Beide Verfahren in einem Ablauf kombinieren

Ein Pull Request führt eine Wiederholungsschleife für eine externe Steuer-API ein. Die automatisierte statische Analyse meldet sofort einen fest codierten Ersatz-Timeout, einen unerreichbaren `catch`-Block und eine nicht protokollierte Ausnahmevariable. Ein menschlicher Reviewer entdeckt zusätzlich eine Lücke in der Spezifikation: Die Wiederholungslogik ignoriert HTTP-`429 Retry-After`-Header. Nach der Korrektur starten dynamische Integrationstests eine simulierte API mit den Antworten `429`, `503` und langsamen Antworten. Sie prüfen, ob reale Wartezeiten innerhalb der SLA-Grenzen liegen. Keines der Verfahren allein findet alle vier Fehler effizient.

:::exam-lens Statische und dynamische Hinweise in CTFL v4.0 erkennen
Aufgaben zu **FL-3.1.1** bis **FL-3.1.3** beschreiben oft einen Fehler oder eine Aktivität und fragen nach der Einordnung:
- Begriffe wie *unerreichbarer Code*, *Verstoß gegen Codierungsstandards*, *mehrdeutige Anforderung*, *direkt gefunden*, *nicht ausführbares Dokument* und *Wartbarkeit* sprechen für **statisches Testen**.
- Begriffe wie *Laufzeitfehler*, *Antwortzeit*, *Last*, *ausgeführter Testfall* und *Fehlersuche zur Lokalisierung des Fehlers nötig* sprechen für **dynamisches Testen**.
- **Statisches Testen erkennt Fehler direkt**. **Dynamisches Testen erzeugt Ausfälle**, die analysiert werden müssen, um den Fehler zu lokalisieren.
- Für Reviews reicht menschliche Interpretierbarkeit. Statische Analyse benötigt formale Syntax und die rechtliche Erlaubnis zur Untersuchung des Artefakts.
:::

## Praktische Checkliste für statische Tests

Teams können statische Tests schrittweise einführen, ohne die Bereitstellung zu blockieren:

- Formatierung, Lint-Regeln und SAST in CI aktivieren, damit grundlegende Syntax- und Sicherheitsprüfungen vor dem menschlichen Review automatisch laufen.
- Bei der Backlog-Verfeinerung eine fünfminütige Prüfung der Anforderungen ergänzen, um Widersprüche, fehlende Negativfälle und nicht testbare Formulierungen früh zu finden.
- Pull-Request-Diffs klein halten, damit Reviewer Logik und Schnittstellenverträge sorgfältig beurteilen können, statt Hunderte Zeilen nur zu überfliegen.
- Statische Befunde mit gezielten dynamischen Tests ergänzen, sobald Laufzeit, Parallelität, externe Dienste oder Nutzerabläufe die Korrektheit bestimmen.
