---
id: cc-l-2.1
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-2.1
lang: de
title: Governance, Risk und Compliance (GRC) planen
summary: 'Wie eine Organisation Governance, Risikomanagement und Compliance als ein gemeinsames Programm plant: Rollen und Geltungsbereich festlegen, ein Framework wählen, rechtliche und vertragliche Anforderungen auf Kontrollen abbilden, Lücken bewerten und Nachweise für Audits pflegen.'
sources:
- url: https://www.nist.gov/cyberframework
  title: Cybersecurity Framework (NIST)
  checked: 2026-11-24
  expect:
  - cybersecurity framework
- url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
  title: SP 800-30 Rev. 1, Guide for Conducting Risk Assessments (NIST)
  checked: 2026-11-24
  expect:
  - risk assessments
---

:::brief Neuer AI-Assistent löst eine bereichsübergreifende GRC-Prüfung aus
Eine mittelgroße Online-Apotheke sieht sich im selben Quartal mit drei Anforderungen konfrontiert. Eine Aufsichtsbehörde kündigt eine Prüfung an, wie Patientenrezepte geschützt werden. Der Zahlungsdienstleister für Kreditkarten schickt sein jährliches Compliance-Formular. Und der Vorstand fragt nach einem Bericht über eine Datenpanne bei einem Wettbewerber: „Woher wissen wir, ob wir sicher genug sind?“ Derzeit führen Sicherheit, Rechtsabteilung und IT jeweils eigene Tabellenkalkulationen, und dieselbe Kontrolle wird auf drei verschiedene Arten beschrieben. Der neue GRC-Analyst erhält den Auftrag, ein einheitliches Programm zu planen, das alle drei Anforderungen beantwortet.
:::

## Governance, Risk und Compliance in den Betrieb integrieren

### Was GRC bedeutet

**GRC** steht für **Governance, Risk und Compliance**. Die drei Bereiche werden gemeinsam geplant, weil sie voneinander abhängen:

- **Governance**: Die Unternehmensleitung legt Richtung, Rollen, Richtlinien und Entscheidungswege fest.
- **Risikomanagement (Risk Management)**: Die Organisation identifiziert, bewertet und behandelt Risiken innerhalb ihrer Risikobereitschaft.
- **Compliance**: Die Organisation erfüllt ihre Verpflichtungen aus Gesetzen, Vorschriften, Verträgen und eigenen Richtlinien und kann dies **nachweisen**.

Ohne Governance trägt niemand die Verantwortung für Risikoentscheidungen. Ohne Risikomanagement wird Compliance zu reinem Abhaken von Checklisten, das echte Bedrohungen übersehen kann. Ohne Compliance drohen der Organisation Bußgelder, verlorene Verträge oder Klagen, selbst wenn sie technisch gut abgesichert ist.

### Schritt 1: Geltungsbereich und Rollen

Ein GRC-Plan beginnt damit, Folgendes festzulegen:

- **Geltungsbereich (Scope)**: welche Geschäftsbereiche, Systeme, Standorte und Daten Teil des Programms sind. Die Apotheke kann mit dem Online-Shop, der Rezeptdatenbank und dem Zahlungsablauf beginnen.
- **Rollen**: wer **gesamtverantwortlich** ist (oft eine Führungskraft auf oberster Ebene), wer das Programm leitet (CISO oder GRC-Leitung), wer für jedes Risiko und jede Kontrolle **verantwortlich** ist und wer eine unabhängige Prüfung durchführt (interne Revision).
- **Governance-Gremien**: ein Lenkungsausschuss oder Risikoausschuss, der regelmäßig tagt und Entscheidungen trifft.

Eine einfache **RACI**-Matrix (Responsible, Accountable, Consulted, Informed) hilft dabei, Rollen klar abzugrenzen.

### Schritt 2: Verpflichtungen

Der nächste Schritt ist eine Liste aller Vorgaben, die die Organisation einhalten muss:

- **Gesetze und Vorschriften**: Datenschutzrecht, Vorgaben für Gesundheitsdaten, Meldefristen für Sicherheitsvorfälle.
- **Verträge und Branchenstandards**: der Payment Card Industry Data Security Standard, Kundenverträge mit Sicherheitsklauseln.
- **Interne Richtlinien**: die eigenen Regeln der Organisation, die nach der Freigabe ebenfalls verbindlich sind.

Jede Verpflichtung wird in konkrete **Anforderungen** zerlegt, zum Beispiel „Rezeptdaten im Ruhezustand verschlüsseln“ oder „Sicherheitsvorfälle innerhalb der gesetzlichen Frist melden“.

### Schritt 3: Framework und Kontrollkatalog wählen

Statt für jede Verpflichtung eigene Kontrollen aufzubauen, wählt die Organisation ein **Framework** und einen **gemeinsamen Kontrollkatalog**:

- Das **NIST Cybersecurity Framework** bietet eine Struktur aus Zielen in den Bereichen Govern, Identify, Protect, Detect, Respond und Recover.
- Ein Kontrollkatalog wie ISO/IEC 27001 Annex A oder NIST SP 800-53 liefert konkrete Kontrollen.

Jede Anforderung wird auf eine oder mehrere Kontrollen **abgebildet** (Mapping). Eine einzige Kontrolle erfüllt oft viele Verpflichtungen zugleich. Beispielsweise kann „MFA für jeden Fernzugriff“ gleichzeitig den Kreditkartenstandard, die Vorschriften für Gesundheitsdaten und einen Kundenvertrag abdecken. Das ist der größte Effizienzgewinn von GRC: **einmal prüfen, mehrfach nachweisen**.

### Schritt 4: Risiken und Lücken bewerten

- Eine **Risikobewertung** ermittelt die wichtigsten Risiken, damit sie priorisiert werden können.
- Eine **Lückenanalyse (Gap Assessment)** vergleicht den Ist-Zustand jeder Kontrolle mit dem Soll-Zustand. Kontrollen können fehlen, nur teilweise umgesetzt sein oder zwar bestehen, aber nicht dokumentiert sein.

Die Ergebnisse fließen in ein **Risikoregister** und einen **Maßnahmenplan** mit Verantwortlichen und Terminen ein.

### Schritt 5: Überwachen, Nachweise sammeln und berichten

Compliance muss belegt und nicht nur behauptet werden. Das Programm umfasst:

- Das Sammeln von **Nachweisen (Evidence)** für jede Kontrolle: Screenshots, Konfigurationsexporte, Protokolle, unterzeichnete Richtlinien und Schulungsnachweise.
- Regelmäßige **Kontrollprüfungen** durch Kontrollverantwortliche oder die interne Revision.
- **Kennzahlenberichte (Metrics)** an die Geschäftsleitung, etwa den Anteil wirksamer Kontrollen und die Anzahl offener hoher Risiken.
- Die Vorbereitung auf **externe Audits** und Prüfungen, wie etwa eine Inspektion durch eine Aufsichtsbehörde.

### Kontinuierliche Verbesserung

Bedrohungen, Gesetze und das Geschäft verändern sich laufend. Ein GRC-Programm folgt einem jährlichen Zyklus: Geltungsbereich und Verpflichtungen prüfen, Risikobewertung aktualisieren, Kontrollen erneut testen und berichten. Größere Ereignisse wie ein neues Produkt oder ein Sicherheitsvorfall lösen eine zusätzliche Überprüfung aus.

### KI und GRC

Neue KI-Vorschriften und Kundenfragen zum Einsatz von KI stellen neue Verpflichtungen dar. Ein GRC-Plan nimmt sie wie alle anderen auf: Anforderungen auflisten, auf Kontrollen abbilden (eine KI-Nutzungsrichtlinie, ein Modellverzeichnis, menschliche Überprüfung), Lücken bewerten und Nachweise sammeln.

### Risiken durch Dritte

Lieferanten und Cloud-Anbieter bringen ebenfalls Verpflichtungen und Risiken mit sich. Ein GRC-Programm umfasst Lieferantenbewertungen vor Vertragsabschluss, Sicherheitsklauseln und regelmäßige Überprüfungen kritischer Dienstleister.

## Ausnahmen, Verantwortliche und Compliance-Nachweise nachhalten

Der Plan des GRC-Analysten:

```text
Geltungsbereich (Jahr 1): Online-Shop, Rezept-DB, Zahlungsablauf, Support-Desk
Rollen: CEO gesamtverantwortlich; CISO leitet das Programm; Systemverantwortliche
        betreuen Kontrollen; interne Revision prüft zweimal jährlich;
        Risikoausschuss tagt monatlich
Verpflichtungsregister:
  - Vorschriften für Gesundheitsdaten (Aufsicht)     -> 18 Anforderungen
  - Kartenbranchenstandard (Zahlungsdienstleister)   -> 40 Anforderungen
  - Datenschutzgesetz                                -> 12 Anforderungen
  - Sicherheitsklauseln aus Kundenverträgen          -> 9 Anforderungen
Gemeinsamer Kontrollkatalog: 65 Kontrollen, abgebildet auf NIST CSF 2.0
  Beispiel: C-12 „MFA für alle Fern- und Admin-Zugriffe“
            erfüllt 6 Anforderungen aus 3 Verpflichtungen
Lückenanalyse: 41 umgesetzt, 15 teilweise umgesetzt, 9 fehlen
Maßnahmenplan: 24 Punkte mit Verantwortlichen und Terminen, monatlich verfolgt
Nachweise: gemeinsames Repository pro Kontrolle, vierteljährlich aktualisiert
```

### Alle drei Anforderungen beantworten

Für die Aufsichtsbehörde exportiert der Analyst die Kontrollen, die auf die Vorschriften für Gesundheitsdaten abgebildet sind, samt zugehörigen Nachweisen. Für den Zahlungsdienstleister erzeugt dasselbe Repository das Formular für den Kartenstandard. Für den Vorstand zeigt ein einseitiges Dashboard den Anteil wirksamer Kontrollen, die fünf größten Risiken und den Fortschritt bei den Maßnahmen. Drei Anforderungen, ein gemeinsamer Satz Kontrollen.

### Was sich für die Teams geändert hat

Zuvor beantwortete das IT-Team dieselbe Frage zur Verschlüsselung dreimal im Jahr in drei verschiedenen Formaten. Jetzt pflegt es einen einzigen Nachweis für Kontrolle C-07 und aktualisiert ihn jedes Quartal. Die eingesparte Zeit fließt in die Behebung der 15 teilweise umgesetzten Kontrollen.

:::predict Ein Unternehmen besteht sein jährliches Compliance-Audit, dennoch verliert ein nicht genehmigtes AI-Tool Kundendaten. Welche Lücke zeigt sich?
Compliance bestätigt nur die Einhaltung einer Basislinie zu einem Stichtag, nicht den vollständigen Schutz vor neuen Risiken und Schatten-IT.
:::

:::warning Compliance-Checklisten nicht mit vollständiger Sicherheit verwechseln
- **Compliance mit Sicherheit gleichsetzen.** Ein bestandenes Audit bedeutet nicht, dass die Organisation vor realen Bedrohungen geschützt ist.
- **Getrennte Tabellen für jede Verpflichtung führen**, was Arbeit verdoppelt und zu widersprüchlichen Antworten führt.
- **Keine benannten Verantwortlichen** für Kontrollen und Risiken festlegen.
- **Nachweise erst kurz vor Audits sammeln**, wodurch sie veraltet sind und unnötigen Druck erzeugen.
- **Verträge vergessen**, wenn Verpflichtungen zusammengestellt werden.
:::

:::exam-lens Governance-Aufsicht von der täglichen Umsetzung trennen
- Erklären, wie Governance, Risikomanagement und Compliance zusammenhängen.
- Die Schritte zur Planung eines GRC-Programms beschreiben: Geltungsbereich und Rollen, Verpflichtungen, Framework und Kontrollen, Bewertung und Überwachung.
- Kontroll-Mapping erklären und erläutern, warum eine Kontrolle mehrere Anforderungen erfüllen kann.
- Die Rolle von Nachweisen, Tests und Berichterstattung für Compliance erkennen.

Wichtige Erkenntnisse:

- GRC vereint Governance, Risikomanagement und Compliance in einem Programm.
- Beginnen Sie mit Geltungsbereich, Rollen und einer Liste aller Verpflichtungen.
- Bilden Sie Anforderungen auf einen gemeinsamen Kontrollkatalog auf Basis eines Frameworks ab.
- Bewerten Sie Risiken und Lücken und beheben Sie diese mit klaren Verantwortlichen und Terminen.
- Halten Sie Nachweise aktuell, testen Sie Kontrollen und berichten Sie an die Geschäftsleitung.
:::
