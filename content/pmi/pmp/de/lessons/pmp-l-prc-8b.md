---
id: pmp-l-prc-8b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-8]
lang: de
title: "Terminplan planen und steuern: Analysieren und Kontrollieren"
summary: "Setzen Sie den Terminplanmanagementplan um, analysieren Sie Abweichungen und sichern Sie den kritischen Pfad."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "New PMP exam (PMI)"
    checked: 2026-12-11
    expect: ["July 2026"]
  - url: https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701
    title: "Scheduling 101 (PMI)"
    checked: 2026-12-24
    expect: ["longest path through the project", "critical path"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Projektszenario
Am Ende von Statuswoche 30 prüft ein Team für eine Terminalerweiterung zwei Pfadverzögerungen. Die Kranfertigung soll in Woche 30 enden. Der Versand dauert danach sechs Wochen. Die Kaiverstärkung und Kaibereitschaft ist ein paralleler Vorgänger, ebenfalls geplant für Ende Woche 36, nun jedoch auf Woche 38 prognostiziert, also zwei Wochen spät. Die Montage darf erst starten, wenn Versand und Kaibereitschaft beide abgeschlossen sind, dauert dann sechs Wochen, gefolgt von zwei Wochen Inbetriebnahme. Bagger- und Liegeplatzarbeiten bilden einen eigenen 42-Wochen-Pfad, dessen Übergabe drei Arbeitstage verspätet ist. Das genehmigte Inbetriebnahme-Gate liegt bei Woche 48. Verwenden Sie in diesem vereinfachten Modell fünf Arbeitstage je Woche, Ende-Anfang-Beziehungen, keine Vor- oder Nachlaufzeiten und keinen Ressourcenausgleich. Die Projektleitung muss den netzwerkinternen Pfadpuffer klar von der Gate-Marge trennen.
:::

## Abweichungen analysieren und den Terminplan steuern

### Die Kritische-Pfad-Analyse zeigt, wo Verzögerungen wirklich wirken

**Die Kritische-Pfad-Analyse zeigt, wo Verzögerungen wirklich wirken**: Die Analyse von Terminabweichungen startet mit der Netzplanlogik, nicht mit der lautesten verspäteten Aktivität. Die Abfolge ist eindeutig: Kranfertigung endet in Woche 30, dann läuft der Versand bis Woche 36. Die Kaiverstärkung und Kaibereitschaft ist ein paralleler Vorgänger mit Basislinie Woche 36 und aktueller Prognose Woche 38. Die Montage wartet auf beide Vorgänger, startet daher in Woche 38, endet in Woche 44, und die Inbetriebnahme endet in Woche 46. Der genehmigte Basislinienpfad betrug 30 + 6 + 6 + 2 = 44 Wochen. Der verspätete Kaizweig bestimmt nun die Prognose bei Woche 46. Der Versand hat zwei Wochen oder 10 Arbeitstage relativen Netzwerk-Puffer gegenüber der Kaibereitschaft. Die aktuelle Prognose erreicht das Gate in Woche 48 weiterhin mit zwei Wochen oder 10 Arbeitstagen Gate-Marge. Die bisherige Verzögerung hat die Hälfte der ursprünglichen Marge von 20 Arbeitstagen verbraucht, das externe Gate aber nicht verschoben. Weitere 10 Arbeitstage Verzögerung würden die restliche Marge aufbrauchen. Die dreitägige Baggerverzögerung liegt auf dem anderen Pfad und verändert die bestimmende Prognose nicht, solange ihr Puffer positiv bleibt.

Beurteilen Sie die Analyse danach, ob Verzögerungswirkungen Pfad für Pfad über den Netzplan berechnet sind.

### Puffer ist gemeinsames Gut und wird bewusst eingesetzt

**Puffer ist gemeinsames Gut und wird bewusst eingesetzt**: Puffer muss stets gegen eine benannte Referenz berichtet werden. Für den Kran- und Kaipfad liegt die Prognose Woche 46 genau 10 Arbeitstage vor dem Gate in Woche 48. Der Versandzweig endet in Woche 36, zwei Wochen vor der Kaibereitschaft in Woche 38, und hat damit 10 Arbeitstage relativen Netzwerk-Puffer. Das sind getrennte Kennzahlen: einmal Luft vor dem Gate, einmal Luft vor Start des Nachfolgers. Auf dem Liegeplatzpfad ergibt Basislinie Woche 42 plus drei Arbeitstage Verzögerung eine Prognose von Woche 42.6. Er besitzt 27 Arbeitstage bis zum Gate in Woche 48 und 17 Arbeitstage relativ zum bestimmenden Ende in Woche 46. Der Verzug verbraucht drei Arbeitstage in beiden Liegeplatzmaßen.

Beurteilen Sie die Puffersteuerung danach, ob der Verbrauch je Pfad mit vereinbarten Beobachtungsschwellen verfolgt wird.

### Erholungsoptionen werden gegen das Gate bepreist

**Erholungsoptionen werden gegen das Gate bepreist**: Ein gefährdetes Gate zu sichern bedeutet die Wahl zwischen Umsequenzierung, zusätzlichen Ressourcen, gestufter Umsetzung und akzeptierter Terminverschiebung, jeweils bepreist in Kosten, Risiko und Qualitätsfolgen. Da die aktuelle Prognose bei Woche 46 liegt, darf die Leitung das Gate nicht als bereits verschoben darstellen. Optionen zeigen, ob sie einen Teil oder die gesamten verbleibenden 10 Arbeitstage schützen: eine zweite Schicht für die Kaibereitschaft, vorgezogene Prüfvorbereitung ohne Verstoß gegen die Startlogik oder gestufte Inbetriebnahme. Fast Tracking darf die Montage nicht einfach vor Fertigstellung beider Vorgänger starten.

Beurteilen Sie Erholung danach, ob Optionen Gate-Wirkung, Kosten und Qualitätsrisiko vor der Entscheidung ausweisen.

### Die Umsetzung hält Abweichungen wöchentlich sichtbar

**Die Umsetzung hält Abweichungen wöchentlich sichtbar**: Terminplansteuerung bedeutet wöchentliche Aktualisierungen aus echten Start- und Enddaten, Neuberechnung des Netzplans und Abweichungsberichte gegen Basislinien-Schwellenwerte. Die zweiwöchige Kaiverzögerung überschreitet die Eskalationsschwelle von fünf Arbeitstagen. In Woche 30 erfasst das Team die Prognose Woche 38, prüft Versand- und Ressourcenannahmen und eskaliert die verbleibenden 10 Arbeitstage Gate-Marge. Jede Erholungsentscheidung aktualisiert die Basislinie nur über die Änderungssteuerung, sodass der ursprüngliche Abweichungsnachweis für Lessons Learned erhalten bleibt.

Beurteilen Sie die Umsetzung danach, ob wöchentliche Neuberechnungen Erholungsentscheidungen binnen eines Zyklus anstoßen.


## Crashing und Fast Tracking sicher einsetzen

Analysieren Sie die Terminabweichung des Terminals in Woche dreißig und bereiten Sie bepreiste Erholungsoptionen für das Inbetriebnahme-Gate vor.

1. Berechnen Sie das Netzwerk aus Ist-Daten neu und bestimmen Sie die Pfadlängen für den kritischen Pfad.
2. Ordnen Sie Kaiverzögerung und Baggerverzögerung ihren Pfaden zu und weisen Sie Gate-Effekte getrennt aus.
3. Verfolgen Sie den Pufferverbrauch je Pfad und setzen Sie nahezu kritische Pfade unter Beobachtung.
4. Bepreisen Sie Erholungsoptionen: Nachtarbeit, parallele Vorbereitung, gestufte Inbetriebnahme, Terminverschiebung.
5. Legen Sie dem Hafenbetrieb die Optionen mit Kosten, Risiko, Qualität und Pufferfolgen vor.
6. Protokollieren Sie die gewählte Maßnahme, aktualisieren Sie Prognosen wöchentlich und bewahren Sie die Basislinie.

```text
Prüfung des kritischen Pfads (durchgerechneter Auszug)
Statusstichtag: Ende Woche 30; genehmigtes Inbetriebnahme-Gate: Woche 48
Kalender: 5 Arbeitstage/Woche; Ende-zu-Anfang-Verknüpfungen; keine Vorläufe oder Nachläufe; kein Ressourcenausgleich
Kranfertigung: Ende Woche 30; Versand: 6 Wochen, Ende Woche 36
Verstärkung/Bereitschaft Kaianlage: Baseline-Ende Woche 36; aktuelle Prognose Woche 38, 2 Wochen verspätet
Aufrichten wartet auf Versand und Bereitschaft der Kaianlage; 6 Wochen von Woche 38 bis Woche 44
Inbetriebnahme: 2 Wochen; aktueller maßgeblicher Abschluss Woche 46
Maßgeblicher Baseline-Pfad: 30 + max(6 Versand, 6 Bereitschaft Kaianlage) + 6 Aufrichten + 2 Inbetriebnahme = 44 Wochen
Baseline-Puffer bis Gate: 48 - 44 = 4 Wochen = 20 Arbeitstage
Aktueller Puffer bis Gate: 48 - 46 = 2 Wochen = 10 Arbeitstage; bestehender Verzug hat 10 von 20 Tagen aufgebraucht
Weitere 10 Arbeitstage führen zu Woche 48; jede weitere Verzögerung verfehlt das Gate ohne Aufholen oder Änderung
Relativer Puffer des Versandzweigs: Woche 38 - Woche 36 = 2 Wochen = 10 Arbeitstage
Liegeplatzpfad: Baseline Woche 42 + 3 Arbeitstage = Prognose Woche 42.6
Puffer des Liegeplatzpfads bis Gate: 48 - 42.6 = 5.4 Wochen = 27 Arbeitstage
Relativer Puffer des Liegeplatzpfads: 46 - 42.6 = 3.4 Wochen = 17 Arbeitstage
```

Die Rechnung zeigt, dass die Kaiverzögerung die Hälfte der ursprünglichen Gate-Marge verbraucht, während der externe Meilenstein in Woche 48 unversehrt bleibt. Versand und Kaibereitschaft sind parallele Vorgänger; daher sind die zwei Wochen Differenz relativer Netzwerk-Puffer auf dem Versandzweig. Der Liegeplatzpfad besitzt 27 Arbeitstage bis zum Gate und 17 Arbeitstage relativ zu Woche 46.

| Pfad | Länge | Gate-Wirkung |
|---|---|---|
| Versand und Kaibereitschaft, parallel | Versand Woche 36, Kai bereit Woche 38 | Versandzweig hat 10 Arbeitstage relativen Puffer |
| Montage und Inbetriebnahme | Start Woche 38, Ende Woche 46 | 10 Arbeitstage Rest bis Gate Woche 48 |
| Liegeplatzarbeiten | Basislinie Woche 42, Prognose Woche 42.6 | 17 Arbeitstage relativer Puffer, 27 zum Gate |
| Software-Inkremente | An Integration ausgerichtet | Durch Stufungsoption geschützt |

## Häufige Fehltritte vermeiden

- **Lauteste Verzögerung zuerst.** Aufmerksamkeit folgt Klagen statt der Netzplanlogik.
- **Puffer still verbrauchen.** Unverfolgter Verbrauch macht gesunde Pfade ohne Warnung kritisch.
- **Erholung ohne Preis.** Unkalkuliertes Crashing tauscht Terminrisiko gegen Qualitätsfehler.
- **Nur monatliche Updates.** Spät erkannte Überschreitungen verlieren das günstige Erholungsfenster.
- **Abweichung weg-baselinen.** Alte Daten zu löschen zerstört Verantwortlichkeit und Lernen.

```oca-walkthrough
{
  "id": "pmp-l-prc-8b-schedule-control",
  "mode": "flow",
  "platform": "PMI Schedule Control",
  "title": "Überwachung des kritischen Pfads und Terminkomprimierung",
  "caption": "Meilensteine schützen durch Verfolgung von Puffer, Abweichung und gesteuerten Komprimierungsoptionen.",
  "trademark": "Illustrative scenario simulation based on the PMP Examination Content Outline (July 2026 update). PMP and PMI are registered trademarks of Project Management Institute, Inc. OpenCert Academy is not affiliated with or endorsed by PMI.",
  "nodes": [
    {
      "id": "cp",
      "label": "Kritischer Pfad",
      "sub": "Pfad- und Gate-Puffer"
    },
    {
      "id": "var",
      "label": "Terminabweichung",
      "sub": "Ist vs Basislinie"
    },
    {
      "id": "comp",
      "label": "Komprimierungsoptionen",
      "sub": "Crash oder Fast Track"
    },
    {
      "id": "upd",
      "label": "Neu baselinen / Prüfen",
      "sub": "Risiko- & Kostenprüfung"
    }
  ],
  "steps": [
    {
      "label": "1. Kritischen Pfad überwachen",
      "note": "Vergleichen Sie den längsten Prognosepfad mit dem Gate in Woche 48; das aktuelle Ende in Woche 46 lässt 10 Arbeitstage Gate-Marge.",
      "activeNodes": [
        "cp"
      ]
    },
    {
      "label": "2. Abweichung messen",
      "note": "Erfassen Sie in Woche 30 die Prognose Kaibereitschaft Woche 38 gegen die Basislinie Woche 36 und aktualisieren Sie Pfaddaten.",
      "activeNodes": [
        "var"
      ]
    },
    {
      "label": "3. Komprimierung prüfen",
      "note": "Bewerten Sie Crashing oder Fast Tracking erst nach Prüfung von Vorgängerlogik, Ressourcen, Kosten und Nacharbeitsrisiko.",
      "activeNodes": [
        "comp"
      ]
    },
    {
      "label": "4. Aktualisieren & Melden",
      "note": "Die Prognose liegt bei Woche 46 gegen das unveränderte Gate in Woche 48; eskalieren Sie, sobald die Marge gegen null läuft.",
      "activeNodes": [
        "upd"
      ]
    }
  ]
}
```

:::predict Ein Sponsor verlangt zwei Wochen Erholung bei einem festen Startdatum. Sie erwägen **Fast Tracking** zweier aufeinanderfolgender Phasen (Sicherheitsprüfung parallel zur Entwicklung). Welchen Zielkonflikt müssen Sie zuerst nennen?
**Fast Tracking** vermeidet gegenüber **Crashing** sofortige Zusatzkosten für Personal, erhöht aber das Risiko von **Nacharbeit, Fehlern und übersehenen Compliance-Befunden**. Dokumentieren Sie den Risikoanstieg und holen Sie vorab die Freigabe des Sponsors ein.
:::

:::warning Nur Aktivitäten auf dem kritischen Pfad verdichten
Überstunden oder Zusatzressourcen auf eine Aufgabe mit reichlich Puffer zu setzen kostet Geld, ohne das Projektenddatum auch nur um einen einzigen Tag zu verkürzen.
:::

### Erholungsoptionen ehrlich kommunizieren

Bedroht eine Verzögerung auf dem kritischen Pfad einen zugesagten Meilenstein, legen Sie Sponsoren konkrete Alternativen vor: Mehrkosten (**Crashing**), höheres Nacharbeitsrisiko (**Fast Tracking**), gestufte Freigabe (**De-Scoping**) oder ein geändertes Basisdatum. Transparente Abwägungen schaffen Vertrauen.

:::exam-lens Was der ECO vom Juli 2026 prüft
- Abweichungen über Netzplanlogik und berechnete Pfadlängen analysieren.
- Puffer je Pfad als gemeinsames Gut mit Beobachtungsschwellen verfolgen.
- Erholungsoptionen mit Kosten und Qualitätsrisiko gegen das Gate bepreisen.
- Wöchentlich aus Ist-Daten aktualisieren und Basislinienabweichungen unter Änderungssteuerung sichtbar halten.
:::


## Quellenhinweis

PMIs [Scheduling 101](https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701) beschreibt den längsten Pfad durch ein Aktivitätennetzwerk und die Prüfung von Pfaden mit geringem Puffer. Die gerechneten Dauern und das Gate sind Annahmen für diesen Fall. Prüfen Sie reale Kalender, Verknüpfungen, Einschränkungen und Ressourcenzuweisungen im genehmigten Terminplan.
