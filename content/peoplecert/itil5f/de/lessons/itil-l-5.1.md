---
id: itil-l-5.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-5.1]
lang: de
title: "Wertströme: Kern-, Ermöglichungsströme und Komplexität"
summary: "Wertströme definieren, Kern- und Ermöglichungsströme unterscheiden und Komplexitätsdenken auf Arbeitsabläufe anwenden."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Value Stream Mapping and Management", "identify, map, and manage value streams"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["The ITIL Value System and its role in translating opportunity and demand into value", "The four dimensions shaping digital product and service management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Verzögerung bei der Kreditvergabe
Ein Einzelhandels-Kreditgeber drängt sein Kreditprüfungsteam, Anträge schneller zu bearbeiten. Die Prüfenden verkürzen ihre interne Bearbeitungszeit um **30 %**. Kreditnehmende warten trotzdem fast **zwei Wochen** auf ein Angebot, weil Anträge bei fehlenden Unterlagen, in Warteschlangen zur Identitätsprüfung und durch Rückläufer unvollständiger Erfassungsformulare stecken bleiben. Eine Ende-zu-Ende-Karte mit **Kern- und Ermöglichungswertströmen** zeigt, wo der eigentliche Engpass liegt.
:::

## Kernwertströme und Ermöglichungswertströme unterscheiden

Ein **Wertstrom** ist die vollständige Abfolge von Schritten, mit der eine Organisation einen konkreten Nachfrageauslöser, etwa einen Kreditantrag oder einen größeren Ausfall, in ein Ergebnis für Konsumentinnen und Konsumenten umwandelt. Der Weg kann Abteilungen, automatisierte Werkzeuge und externe Lieferanten umfassen.

Die Unterscheidung zwischen **Kern-** und **Ermöglichungswertströmen** verhindert, dass Teams nur sichtbare Frontline-Aufgaben optimieren, während ein unbeobachteter unterstützender Strom den gesamten Durchsatz begrenzt:

| Stromtyp | Sichtbarkeit für Konsumentinnen und Konsumenten | Zweck | Beispiel Kreditvergabe | Wichtigster Verbesserungshebel |
|---|---|---|---|---|
| **Kernwertstrom** | Das interne oder externe Gegenüber erlebt ihn direkt | Liefert das angefragte Hauptergebnis durchgängig | Antragseingang -> Kreditbewertung -> Kreditentscheidung -> endgültiges Angebot | Wartezeiten an Übergaben, Nacharbeit und unnötige Genehmigungen entfernen |
| **Ermöglichungswertstrom** | Wirkt indirekt, indem er interne Schritte versorgt | Stellt Daten, Identitätsprüfung, Zugriff, Werkzeuge oder Kapazität für Kernströme bereit | KYC-Identitätsprüfung, Dokumentenprüfung, Kreditauskunfts-API und Plattforminfrastruktur | Vollständigkeit, Bearbeitungs-SLAs und Datenqualität der Zulieferung verbessern |

Prüfen Sie einen Schritt mit einer kurzen Frage: *Würde die kreditnehmende Person direkt bemerken, wenn dieses Ergebnis ausbleibt?* Wenn ja, gehört der Schritt zu einem **Kernwertstrom**. Dient er dazu, einen anderen internen Schritt zu versorgen oder zu unterstützen, ist er ein **Ermöglichungswertstrom**.

Vernachlässigte Ermöglichungsströme begrenzen den Kreditgeber auf unterschiedliche Weise:

- Liefert die **KYC-Identitätsprüfung** mehrdeutige Treffercodes, stoppt die Kernprüfung, während Mitarbeitende manuell nach Passkopien per E-Mail suchen.
- Akzeptiert der **Dokumentenprüfdienst** bereits beim Eingang unscharfe oder unvollständige Uploads, schicken Kreditprüfende **40 %** ihrer Prüfungsplätze mit Rückfragen an die Kundschaft zurück.
- Wird die **Kreditauskunfts-API** abends zur Spitzenzeit langsam, brechen Online-Antragstellende ab, bevor eine menschliche Prüfung beginnt.

Eine bessere Kreditvergabe hängt deshalb direkt von Genauigkeit, Vollständigkeit und Durchlaufzeit der Ermöglichungsströme ab, die den Kernstrom versorgen.

## Komplexitätsdenken auf reale Arbeitsabläufe anwenden

Wertströme in Unternehmen sind **komplexe adaptive Systeme**, keine vorhersagbaren Fließbänder. Eine kleine Änderung kann mit Verzögerung und nichtlinear an einer drei Übergaben entfernten Stelle einen Engpass verursachen. Was in einer Regionalfiliale funktioniert, muss in einer anderen nicht dieselbe Wirkung haben. Menschen, externe Kreditauskunfteien und regulatorische Kontrollen beeinflussen sich laufend. Eine Tabellenkalkulation kann deshalb nicht alle Folgen vorhersagen.

Mit **Komplexitätsdenken** ersetzt die Leitung starre mehrjährige Vorhersagepläne durch vier anpassungsfähige Gewohnheiten:

1. **Kurze Feedbackschleifen:** Flusskennzahlen wöchentlich betrachten statt erst beim Jahres-Audit. So werden Nebenwirkungen sichtbar, solange die Änderung noch klein ist.
2. **Kleine Batches und WIP-Grenzen:** Work-in-Progress begrenzen, damit Warteschlangen sichtbar bleiben, Rückläufer sich nicht unbemerkt stapeln und die Durchlaufzeit sinken kann.
3. **Sondieren, wahrnehmen, reagieren:** Eine gezielte Änderung am gemessenen Engpass testen, etwa eine Vollständigkeitsprüfung in einer Regionalfiliale. Die Wirkung auf den ganzen Strom beobachten und erst danach anpassen oder skalieren.
4. **Den Engpass optimieren, nicht jedes Team:** Mehr Personal in einem Schritt, der **nicht** der Engpass ist, erhöht die Kosten, ohne die Wartezeit der Kundschaft zu verkürzen.

### Warum eine WIP-Grenze Kreditzusagen beschleunigt

Schieben Teams jeden unvollständigen Antrag sofort in die Kreditprüfung, damit der eigene Tisch leer aussieht, füllen defekte Akten die Warteschlange der Prüfenden. Eine Grenze für **Work-in-Progress (WIP)** und eine verpflichtende Vollständigkeitsprüfung vor der Übergabe verhindern, dass halbfertige Anträge die Kreditprüfung überfluten. Die verfügbare Prüfkapazität wechselt von der Suche nach fehlenden Unterlagen zur Fertigstellung vollständiger Angebote. So sinkt die Wartezeit, ohne zusätzliche Kreditprüfende einzustellen.

```text
Aufteilung des Kreditgenehmigungsstroms:
- Kernpfad:             Antragseingang -> Kreditbewertung -> Entscheidung -> Angebot
- Ermöglichungszufluss: KYC-Identitätsprüfung, Dokumentenprüfung, Kreditauskunfts-API
- Gemessener Engpass:   fehlende Unterlagen zwischen Antragseingang und Bewertung
- Erste Maßnahme:       Pflichtprüfung der Vollständigkeit vor Übergabe an die Bewertung
- Erwartetes Ergebnis:  weniger Rückläufer und kürzere Gesamtwartezeit ohne Beschleunigungsdruck
```

### Die Maßnahme nach zwei Wochen prüfen

Zwei Wochen nach Einführung der Vollständigkeitsprüfung in der Pilotfiliale überprüft die verantwortliche Person für den Wertstrom drei Belege, bevor die Änderung erweitert wird:

1. **Rückläuferquote:** Ist der Anteil unvollständiger Dokumente, die zwischen Antragseingang und Kreditbewertung zurückgesendet werden, gegenüber der Baseline deutlich gesunken?
2. **Gesamtwartezeit:** Hat die frühe Vollständigkeitsprüfung die Ende-zu-Ende-Tage bis zum Angebot verkürzt, oder ist die Wartezeit nur an den Anfang des Stroms verschoben worden?
3. **SLA der Ermöglichungszuflüsse:** Bleiben Reaktionszeiten von KYC und Kreditauskunfts-API innerhalb ihrer Grenzwerte, wenn sauberere Pakete ankommen?

### Ermöglichungsströme mit ausdrücklichen Serviceerwartungen steuern

Kreditnehmende rufen den KYC-Dienst oder die Dokumentenprüfung nicht direkt an. Deshalb haben Ermöglichungsströme oft keine klaren, an Konsumenten ausgerichteten SLAs. Beim Kreditgeber führten unsichtbare interne Hilfsdienste zu nicht gemessenen **48 Stunden** Wartezeit in der Identitätsprüfung. Damit wurden alle Kreditprodukte gleichzeitig gebremst.

Die Kernstromleitung und jede Leitung eines Ermöglichungsstroms vereinbaren drei einfache Regeln:

- **Klare Eintrittskriterien:** Format, Vollständigkeitswert und Identitätstoken festlegen, die ein Antrag erfüllen muss, bevor er von der Erfassung zur Kreditbewertung geht.
- **Gemessene Durchlaufziele:** Wartezeit und Fehlerrate des Ermöglichungsschritts neben der Kernflusszeit überwachen. So fallen langsame APIs sofort auf und verstecken sich nicht in der Warteschlange der Kreditprüfung.
- **Gemeinsame Engpassproben:** Ändert eine Regel die erforderlichen KYC-Belege, zunächst **50 Anträge** in einer kleinen Charge testen. Kernangebotstempo und Alter der Ermöglichungswarteschlange gemeinsam beobachten. So werden regionale Ausnahmen innerhalb von Tagen sichtbar statt als mehrwöchige Kreditstaus.

### Ähnliche Prüfungsoptionen zu itil-5.1 unterscheiden

Prüfungsfragen zu Wertströmen und Komplexitätsdenken testen die Diagnose des Gesamtsystems, nicht isolierte Geschwindigkeitsgewinne:

- **Kernwertströme** liefern ein Konsumentenergebnis direkt. **Ermöglichungswertströme** liefern interne Prüfungen, Daten, Werkzeuge oder Support, die Kernschritte benötigen.
- Mehr Personal oder Tempo an einem **nicht gemessenen Engpass** behebt den Gesamtfluss nicht. Starre mehrjährige Vorhersagen passen ebenfalls schlecht zu komplexen, veränderlichen Abläufen.
- Bevorzugen Sie **kurze Feedbackschleifen**, **WIP-Grenzen**, kleine Probeänderungen am Engpass und bessere Qualität der **ermöglichenden Eingaben**.

:::predict Vorhersage: Warum führte eine um **30 %** schnellere Kreditprüfung nicht zu kürzerer Gesamtwartezeit?
**Der Engpass des Systems lag außerhalb der Kreditprüfung, bei einem Ermöglichungs- oder Übergabeschritt mit unvollständigen Dokumenten und wiederholten Rückläufern.** Wird ein Schritt optimiert, der nicht die Einschränkung des Stroms ist, verschiebt sich Arbeit in die nächste Warteschlange. Die Ende-zu-Ende-Flusszeit verbessert sich dadurch nicht.
:::

:::warning Fehlmuster bei der Gestaltung von Wertströmen
- **Teams einfach zu mehr Tempo auffordern:** Appelle entfernen keine strukturellen Übergabewartezeiten und Nacharbeitschleifen.
- **Ermöglichungsströme übersehen:** Langsame Identitätsprüfung, schlechte Eingabedaten und verspätete Lieferantendaten begrenzen oft den ganzen Kernstrom.
- **Komplexe Abläufe wie sichere Prognosen behandeln:** Kleine Experimente, sichtbare Warteschlangen und schnelles Feedback sind starren Langzeitplänen vorzuziehen.
- **Überall gleich viel Kapazität ergänzen:** Zuerst gezielt am gemessenen Engpass investieren.
:::

:::exam-lens ITIL Foundation (Version 5), Checkpoints zu itil-5.1
- **Wertstrom** als Ende-zu-Ende-Abfolge definieren, die Team- und Lieferantengrenzen überschreitet und eine konkrete Nachfrage in Konsumentenwert umwandelt.
- **Kernwertströme** (liefern Ergebnisse direkt) von **Ermöglichungswertströmen** (stellen Kernströmen Fähigkeiten, Daten oder Prüfungen bereit) unterscheiden.
- **Komplexitätsdenken** anwenden: kurze Feedbackschleifen, kleine Batches, Probeänderungen und Optimierung des gemessenen Engpasses statt lokaler Geschwindigkeitsgewinne.
:::
