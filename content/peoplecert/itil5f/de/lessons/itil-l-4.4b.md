---
id: itil-l-4.4b
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-4.4]
lang: de
title: "Aktivitäten und Kennzahlen der Wertschöpfungskette"
summary: "Kennzahlen der Wertschöpfungskette erklären, die Fluss, Ergebnis und Verbesserung belegen."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["ITIL Value System", "value chain activities"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["A shared understanding of how value is defined and delivered", "Measurable performance and informed decision-making"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 40-tägiger Engpass bei der Hypothekenbearbeitung
Ein Hypothekengeber misst jede Abteilung an ihrem lokalen Output: Mitarbeitende im Antragseingang zählen erfasste Anträge, Kreditprüferinnen und Kreditprüfer zählen geprüfte Akten, und Callcenter-Teams zählen angenommene Anrufe. Alle erreichen ihre grünen Monatsziele. Trotzdem warten Kundinnen und Kunden **40 verstrichene Tage** auf ein Angebot. Unvollständige Akten pendeln wiederholt zwischen Teams, und Antragstellende brechen nach wochenlangem Schweigen ab. Eine gute Messung der Wertschöpfungskette braucht **durchgängige Fluss-, Qualitäts-, Ergebnis-, Kosten- und Erfahrungskennzahlen**, die in ausgewogenen Paaren geprüft werden.
:::

## Warum durchgängige Flusskennzahlen verbergen, was lokale KPIs übersehen

Lokale Bearbeitungszeiten zu addieren, verbirgt oft den eigentlichen Engpass wissensintensiver Arbeit: **Wartezeit zwischen Übergaben** ist meist viel länger als die aktive Bearbeitung innerhalb eines Teams.

| Kennzahlenfamilie | Konkrete Kennzahl | Was sie misst | Signal beim Hypothekengeber |
|---|---|---|---|
| **Fluss** | **Durchgängige Flusszeit** und **Übergabeverzögerung** | Verstrichene Zeit vom Antragseingang bis zum Angebot, getrennt nach Warteschlange und aktiver Arbeit | **40 Tage** insgesamt, davon **31 Tage** Wartezeit zwischen Teams |
| **Qualität** | **Korrektheit beim ersten Durchlauf** | Anteil der Akten, die alle Übergaben ohne Rückgabe oder Nacharbeit bestehen | Viele Rückläufer wegen fehlender Einkommensunterlagen, die erst bei der Kreditprüfung auffallen |
| **Ergebnis und Kosten** | **Abschlussquote** und **Kosten je erfolgreichem Angebot** | Gesamtkosten einschließlich Nacharbeit und Anrufen geteilt durch erfolgreiche Angebote | Günstige Einzelschritte verdecken Aufwand für gescheiterte und abgebrochene Akten |
| **Erfahrung** | **Abbruchquote** und **Beschwerden über Funkstille** | Verhaltensbelege dafür, wie Antragstellende die Wartezeit erleben | Rückzüge während **14-tägiger** Phasen ohne Statusmeldung in der Kreditprüfung |

## Teamkennzahlen über Kennzahlenbäume mit Ergebnissen verbinden

Eine isolierte Aktivitätskennzahl, etwa „beantwortete Anrufe pro Stunde“, lädt zu Manipulation ein. Mitarbeitende beenden Gespräche schneller, ohne das Problem zu lösen. Die Anrufleistung steigt, während Rückrufe und Abbrüche zunehmen.

Ein **Kennzahlenbaum** führt jede Teamkennzahl nachvollziehbar zu einem Ergebnis für Konsumentinnen und Konsumenten:

- Bessere Qualität der Checkliste beim Antragseingang führt zu weniger Rückläufern aus der Kreditprüfung. Das senkt die durchgängige Flusszeit, verbessert **pünktliche Hypothekenangebote** und verringert die **Kosten je erfolgreichem Angebot**.
- Klare Statusmeldungen zu Meilensteinen verhindern **14 Tage** ohne Rückmeldung. Dadurch sinken wiederholte Statusanrufe und weniger Antragstellende brechen ab.
- Lässt sich eine vorgeschlagene Teamkennzahl nicht schlüssig mit einem Konsumentenergebnis verbinden, misst sie Aktivität und nicht Wert.

Wenn die Checkliste beim Antragseingang zum gemeinsamen Ergebnis **„beim ersten Mal durch die Kreditprüfung“** beiträgt, achten Mitarbeitende früh auf fehlende Einkommensnachweise. Sie reichen keine unvollständigen Akten weiter, nur um eine tägliche Erfassungsquote zu erreichen.

## Kennzahlen stets paarweise und mit benannten Verantwortlichen prüfen

Einzelne „Heldenkennzahlen“ verzerren Verhalten. Reife Governance prüft **ausgleichende Kennzahlenpaare** regelmäßig gemeinsam und benennt pro Kennzahl eine verantwortliche Person:

- **Geschwindigkeit** zusammen mit **Qualität:** durchgängige Flusszeit neben Korrektheit beim ersten Durchlauf.
- **Kosten** zusammen mit **Ergebnis:** Bearbeitungskosten je Einzelschritt neben Gesamtkosten je erfolgreichem Angebot.
- **Durchsatz** zusammen mit **Erfahrung:** Anzahl bearbeiteter Akten neben Abbruchquote und wiederholten Statusanrufen.

Bei der monatlichen Prüfung des Hypothekenflusses wird zuerst die **längste Übergabewartezeit oder Nacharbeitschleife** behoben. Vier zusätzliche Kreditprüferinnen und Kreditprüfer einzustellen, obwohl **31 von 40 Tagen** in Warteschlangen beim Antragseingang und bei zurückgegebenen Akten vergehen, verbessert das Kundenergebnis kaum und erhöht die Kosten je abgeschlossenem Angebot.

```text
Ausgewogene monatliche Kennzahlenkarte für Hypotheken:
- Fluss:       durchgängige Tage (Ziel <= 15 Tage) | Wartezeitanteil bei Übergaben (Ziel < 35 %)
- Qualität:    beim ersten Mal vollständiger Antrag -> erfolgreiche Kreditprüfung (Ziel >= 90 %)
- Ergebnis:    Kosten je abgeschlossenem Angebot (Nacharbeit + Statusanrufe einrechnen)
- Erfahrung:   Abbruchquote + Lücken ohne Statusmeldung > 3 Arbeitstage
```

### Kennzahlenkarte bei der monatlichen Flussprüfung kontrollieren

Die verantwortliche Person für den Hypothekenwertstrom prüft drei operative Zusammenhänge, statt isolierte grüne Abteilungswerte zu feiern:

1. **Warten und Arbeit trennen:** Zwanzig abgeschlossene Angebote betrachten. Aktive Bearbeitungsstunden und Wartezeiten in Tagen bei Antragseingang, Kreditprüfung und rechtlichem Abschluss getrennt erfassen. Jede Warteschlange über **35 %** der gesamten verstrichenen Zeit erhält sofort Vorrang.
2. **Nacharbeitskosten erfassen:** Stunden für Statusanrufe im Callcenter und erneute Prüfung zurückgegebener Akten in **Kosten je abgeschlossenem Angebot** einrechnen. Sonst kann eine günstige Erfassung beim Eingang spätere Verschwendung verdecken.
3. **Handlungen verantworten:** Jedes rote oder gelbe Kennzahlenpaar braucht eine benannte Person, ein finanziertes Experiment und einen Zieltermin. Es darf nicht bei passivem Kommentar bleiben.

### Kennzahlenspiel bei Antragseingang, Kreditprüfung und Anrufen beenden

Ausgewogene Kennzahlenpaare verändern das Verhalten im Wertstrom:

- Bisher beendeten Callcenter-Mitarbeitende Gespräche früh, um eine Quote zur durchschnittlichen Gesprächsdauer einzuhalten. Verunsicherte Kreditnehmende riefen dadurch in derselben Woche **dreimal** zurück. Werden Durchsatz und **Quote wiederholter Statusanrufe** sowie **Lücken über 3 Arbeitstage** gemeinsam bewertet, zählt eine vollständige Statusauskunft beim ersten Gespräch.
- Bisher reichten Mitarbeitende am Antragseingang unvollständige Anträge weiter, um tägliche Erfassungsquoten zu erfüllen. Die Kreditprüfung erhielt dadurch viele unbrauchbare Akten. Werden Fallzahl und **Anteil beim ersten Mal vollständiger Anträge** gepaart, prüfen Mitarbeitende Einkommensunterlagen früher. Die Wartezeit soll von **40 Tagen** in Richtung des Ziels von **15 Tagen** sinken, ohne zusätzliche Kreditprüfende einzustellen.
- Bisher erfassten Kreditprüfende nur „Akten pro Tag“ und verbargen so zurückgesandte Vorgänge. Die Paarung mit **Kosten je abgeschlossenem Angebot** macht Nacharbeitskosten sichtbar und richtet alle Schritte auf korrekte, abgeschlossene Angebote aus.

Eine namentlich zuständige Person verhindert, dass die Kennzahlenkarte zu einem herrenlosen Diagramm wird. Sinkt der Anteil beim ersten Mal vollständiger Anträge unter **90 %**, testet die Leitung des Antragseingangs eine klarere Checkliste vor der nächsten Monatsprüfung, statt über die Geschwindigkeit der Kreditprüfung zu streiten.

### Ähnliche Prüfungsoptionen zu itil-4.4 unterscheiden

Fragen zu Kennzahlen der Wertschöpfungskette prüfen, ob Sie irreführende lokale KPIs erkennen und Fluss ausgewogen steuern können:

- Bevorzugen Sie **durchgängige verstrichene Flusszeit**, getrennt nach Wartezeit und aktiver Arbeit, sowie **Korrektheit beim ersten Durchlauf** statt addierter lokaler Bearbeitungszeiten.
- Ersetzen Sie Einzelziele wie Anrufe pro Stunde, geschlossene Tickets oder erfasste Anträge durch **Kennzahlenpaare** für Geschwindigkeit, Qualität, Kosten je Ergebnis und Erfahrung.
- Führen Sie lokale KPIs über einen **Kennzahlenbaum** zu Konsumentenergebnissen zurück. Investieren Sie in die gemessene Warteschlange oder Nacharbeit, nicht in einen bereits schnellen lokalen Schritt.

:::predict Vorhersage: Die Kreditprüfung stellt vier zusätzliche Personen ein und senkt die aktive Prüfzeit von **2 Tagen auf 1 Tag**. Die gesamte Bearbeitung sinkt dennoch nur von **40 auf 39 Tage**. Welche Kennzahl hätte die Investition in den falschen Engpass verhindert?
**Durchgängige Flusszeit, aufgeschlüsselt nach Übergabeverzögerung und Nacharbeitsquote.** Mehr als **30 Tage** gingen beim Warten in Übergabewarteschlangen und beim Hin- und Herschicken unvollständiger Anträge verloren. Zusätzliche Kapazität in einem lokalen Schritt von **2 Tagen** bewegt eine Gesamtwartezeit von **40 Tagen** kaum.
:::

:::warning Fallen bei Kennzahlen für Wertschöpfungsketten
- **Lokale Aufgabenzeiten als Gesamtgeschwindigkeit addieren:** Wartezeit zwischen Teams verschwindet, wenn nur die aktive Arbeit gemessen wird.
- **Eine einzige Hauptkennzahl steuern:** Ein ungeschützter Einzelwert wird zulasten von Qualität, Kosten oder Vertrauen optimiert.
- **Lokale Stellen aufbauen, bevor Übergaben kartiert sind:** Personal in einem Nicht-Engpass erhöht Kosten, ohne das Konsumentenergebnis zu beschleunigen.
- **Kennzahlen ohne Verantwortliche oder Auslöser prüfen:** Herrenlose Diagramme bleiben Monatskommentar statt Grundlage für Verbesserung.
:::

:::exam-lens ITIL Foundation (Version 5), Checkpoints zu itil-4.4
- **Durchgängige Flusszeit**, **Übergabeverzögerung** und **Korrektheit beim ersten Durchlauf** messen, um verborgene Warteschlangen und Nacharbeit offenzulegen.
- **Durchsatz und Geschwindigkeit** mit **Qualität, Ergebnis, Kosten je erfolgreichem Ergebnis und Erfahrung** paaren, damit Kennzahlenspiel sichtbar wird.
- Lokale Team-KPIs über einen **Kennzahlenbaum** zu Konsumentenergebnissen führen und für jede Kennzahl eine **benannte verantwortliche Person** festlegen.
:::
