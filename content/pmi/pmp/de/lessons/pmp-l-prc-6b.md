---
id: pmp-l-prc-6b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-6]
lang: de
title: "Finanzen planen und steuern: Ausgaben kontrollieren und prognostizieren"
summary: "Überwachen Sie Finanzabweichungen, arbeiten Sie mit der Governance und prognostizieren Sie Endkosten mit Earned Value."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "New PMP exam (PMI)"
    checked: 2026-12-11
    expect: ["July 2026"]
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%"]
  - url: https://www.pmi.org/blog/earned-value-management
    title: "Earned Value Management: Reading the Numbers (PMI)"
    checked: 2026-12-23
    expect: ["Estimate at completion (EAC)", "Cost Performance Index (CPI)"]
  - url: https://www.pmi.org/learning/library/make-earned-value-work-project-6001
    title: "How to make earned value work on your project (PMI)"
    checked: 2026-12-23
    expect: ["Estimate at Completion (EAC)", "To Complete Performance Index"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Projektszenario
Achtzehn Monate nach Start des Laborprojekts zeigt das Monatsreporting Probleme. Die bis dahin erledigte Arbeit war für diesen Zeitraum mit 100000 geplant, erreichte einen Earned Value von 85000 und kostete tatsächlich 95000. Das Budget at Completion beträgt 400000 für den gemessenen Umfang. Baugrundrisiken sind eingetreten, und Gerätepreise haben sich bewegt. Der Finanzausschuss fragt, ob mehr Geld nötig ist, wer es freigibt und ob sich die Leistung erholt oder ehrlich neu prognostiziert werden muss.
:::

## Ausgaben kontrollieren und Fertigstellung prognostizieren

### Die Abweichungsanalyse trennt Kosten-, Termin- und Umfangseffekte

**Die Abweichungsanalyse trennt Kosten-, Termin- und Umfangseffekte**: Finanzabweichungen zu überwachen beginnt mit der Zerlegung nach Ursachen. Die Kostenabweichung (CV) vergleicht Earned Value mit Ist-Kosten: 85000 minus 95000 ergibt minus 10000; die erledigte Arbeit war teurer als geplant. Die Terminabweichung (SV) vergleicht Earned Value mit Planned Value: 85000 minus 100000 ergibt minus 15000; es wurde weniger Arbeit geleistet als geplant. Beide Zahlen erzählen getrennte Geschichten. Hier sind beide negativ: Baugrundprobleme haben die Arbeit zugleich verlangsamt und verteuert. Eine einzige rote Zahl würde verdecken, welcher Hebel nötig ist.

Beurteilen Sie die Abweichungsanalyse danach, ob Kosten- und Terminabweichungen getrennt mit Ursachen ausgewiesen sind.

### Indizes machen Abweichungen zu vergleichbaren Leistungssignalen

**Indizes machen Abweichungen zu vergleichbaren Leistungssignalen**: Der Cost Performance Index (CPI) teilt Earned Value durch Ist-Kosten: 85000 durch 95000 gleich 0.895. Jede ausgegebene Geldeinheit erzeugt rund 0.89 des geplanten Werts. Der Schedule Performance Index (SPI) teilt Earned Value durch Planned Value: 85000 durch 100000 gleich 0.850. Indizes unter eins bestätigen das Bild als vergleichbares Verhältnis. Der Trend zählt ebenso wie das Niveau: Drei Monate mit einem CPI nahe 0.89 zeigen ein Muster, das sich ohne Eingriff kaum selbst korrigiert.

Beurteilen Sie die Indexberichterstattung danach, ob CPI und SPI berechnet, im Trend verfolgt und mit Ursachen erklärt werden.

### Prognosen wenden die Leistung ehrlich auf Restarbeit an

**Prognosen wenden die Leistung ehrlich auf Restarbeit an**: Die Prognose der Endkosten projiziert die aktuelle Effizienz auf die Restarbeit. Der Estimate at Completion (EAC) über den Kostenindex lautet Budget at Completion geteilt durch CPI: 400000 geteilt durch (85000/95000) ergibt rund 447059. Der Estimate to Complete (ETC) ist diese Prognose minus Ist-Kosten: 447059 minus 95000 gleich etwa 352059. Die Variance at Completion (VAC) beträgt 400000 minus 447059, also etwa minus 47059, die prognostizierte Überschreitung bei aktueller Effizienz. Die Prognose nennt ihre Annahme offen: Künftige Arbeit läuft mit der beobachteten Kosteneffizienz weiter. Haben sich Baugrundrisiken erledigt und trägt die Restarbeit ein anderes Kostenprofil, erstellen Sie einen dokumentierten Bottom-up-ETC und berechnen EAC als Ist-Kosten plus diesen ETC. In diesem Fall preist die Bottom-up-Alternative den genehmigten Restumfang, offene Bestellungen, Preissteigerungen, Tests und den Abschluss. Vergleichen Sie beide Methoden und begründen Sie, welche die Restarbeit besser abbildet. Jede Basislinienänderung benötigt weiter eine Genehmigung über die Änderungssteuerung.

Beurteilen Sie Prognosen danach, ob EAC, ETC und VAC mit offengelegter Effizienzannahme berechnet sind.

### Reserven und Governance verwandeln Prognosen in Entscheidungen

**Reserven und Governance verwandeln Prognosen in Entscheidungen**: Durch Governance überwacht löst die Prognose Reserveentscheidungen nach Regel aus. Eingetretene bewertete Baugrundrisiken greifen auf die dafür vorgesehene Risikovorsorge zu, freigegeben durch den Projektvorstand mit Abweichungsprotokoll. Eine darüber hinausgehende erwartete Überschreitung wird zur Frage für die Managementreserve beim Finanzausschuss oder zu einer Umfangskürzung. Finanzkontrolle endet in einer protokollierten Entscheidung, nicht in einer unkommentierten roten Grafik.

Beurteilen Sie den Abschluss danach, ob Reservefreigaben und Finanzierungsentscheidungen gegen die auslösende Prognose protokolliert sind.


## Abweichungen mit Earned Value auslegen

Legen Sie dem Finanzausschuss Abweichung, Indizes, Prognose und Reserveentscheidung des Labors vor.

1. Berechnen Sie Kosten- und Terminabweichung getrennt für den Zeitraum und benennen Sie die Ursachen.
2. Berechnen Sie CPI und SPI, zeigen Sie den Dreimonatstrend und fügen Sie Ursachen hinzu.
3. Prognostizieren Sie EAC, ETC und VAC auf Basis aktueller Effizienz mit expliziter Annahme.
4. Zeigen Sie Stände von Risikovorsorge und Managementreserve samt Freigaberegeln neben der Prognose.
5. Bieten Sie bepreiste Governance-Optionen: Reserve freigeben, Umfang kürzen, umsequenzieren oder nachfinanzieren.
6. Protokollieren Sie die Entscheidung des Ausschusses und aktualisieren Sie Basislinie und Trackingplan.

```text
Paket des Finanzausschusses (Auszug, Monat 18)
PV 100000, EV 85000, AC 95000, BAC 400000
CV -10000 (85000-95000), SV -15000 (85000-100000)
CPI 85000/95000 = 0.895, SPI 85000/100000 = 0.850
EAC 400000/(85000/95000) ≈ 447059, ETC 352059, VAC -47059
Angeforderte Entscheidung: Contingency für Bodenrisiko freigeben, Ausschussentscheidung über den Restbetrag

```

Das Paket liefert dem Ausschuss nachprüfbare Arithmetik. Getrennte Abweichungen zeigen, dass Baugrundprobleme zugleich verzögern und verteuern. Die Prognose bei gezeigter Effizienz bleibt ehrlich, während Reservenstände die Entscheidung sauber in Governance überführen.

| Signal | Wert | Bedeutung |
|---|---|---|
| Kostenabweichung | -10000 | Weniger erarbeitet als ausgegeben |
| CPI | 0.895 | Unter 1, ineffiziente Kosten |
| Prognostizierte Überschreitung | Etwa 47059 | VAC bei aktueller Effizienz |

## Häufige Fehltritte vermeiden

- **Eine gemischte rote Zahl.** Ungetrennte Abweichung verbirgt, ob Kosten, Termin oder beides zu steuern sind.
- **Trends wegzumitteln.** Ein einzelner Monatsindex ohne Verlauf verleitet zu Wunschprognosen.
- **Prognose mit Planeffizienz.** Sofortige Erholung zu unterstellen verdeckt Überschreitungen, bis Reserven leer sind.
- **Reserven informell ausgeben.** Freigaben ohne Governance-Protokoll zerstören die Reservelogik.
- **Berichten ohne Entscheidung.** Rote Grafiken ohne Optionen verschwenden die Ausschusszeit.

```oca-walkthrough
{
  "id": "pmp-l-prc-6b-evm-control",
  "mode": "flow",
  "platform": "PMI Financial Control",
  "title": "Schleife für Earned-Value-Tracking und Kostenprognose",
  "caption": "Geplante, erarbeitete und tatsächliche Leistung vergleichen, um die Gesamtkosten zu prognostizieren.",
  "trademark": "Illustrative scenario simulation based on the PMP Examination Content Outline (July 2026 update). PMP and PMI are registered trademarks of Project Management Institute, Inc. OpenCert Academy is not affiliated with or endorsed by PMI.",
  "nodes": [
    {
      "id": "base",
      "label": "Kostenbasislinie",
      "sub": "PV & BAC"
    },
    {
      "id": "ev",
      "label": "Leistung messen",
      "sub": "EV vs AC"
    },
    {
      "id": "var",
      "label": "Abweichungsindizes",
      "sub": "CPI & SPI"
    },
    {
      "id": "fc",
      "label": "Prognose & Handeln",
      "sub": "EAC, VAC & Änderungen"
    }
  ],
  "steps": [
    {
      "label": "1. Budget baselinen",
      "note": "Verfolgen Sie den zeitlich gestaffelten Planned Value (PV) in Summe bis zum Budget at Completion (BAC).",
      "activeNodes": [
        "base"
      ]
    },
    {
      "label": "2. Ist-Werte erfassen",
      "note": "Vergleichen Sie den Earned Value (EV der erledigten Arbeit) mit den gezahlten Ist-Kosten (AC).",
      "activeNodes": [
        "ev"
      ]
    },
    {
      "label": "3. Indizes analysieren",
      "note": "CPI = EV/AC (< 1 bedeutet über Budget); SPI = EV/PV (< 1 bedeutet hinter Zeitplan).",
      "activeNodes": [
        "var"
      ]
    },
    {
      "label": "4. Neu prognostizieren",
      "note": "Berechnen Sie den Estimate at Completion (EAC) und stoßen Sie Korrekturen an, bevor Reserven erschöpft sind.",
      "activeNodes": [
        "fc"
      ]
    }
  ]
}
```

:::predict Zur Projektmitte gilt `EV = $400k`, `AC = $500k` und `PV = $400k`. Was zeigen `CPI` und `SPI`?
`CPI = EV / AC = 0.80` (über Budget: \$0.80 Wert je ausgegebenem \$1.00) und `SPI = EV / PV = 1.00` (im Zeitplan). Richten Sie Korrekturmaßnahmen auf die Kosteneffizienz und erstellen Sie sofort eine neue **EAC**-Prognose.
:::

:::warning Nicht annehmen, frühe Kostenüberschreitungen heilten sich selbst
Ein niedriger kumulierter CPI ist ein Warnsignal, keine universelle Regel darüber, wann sich die Leistung erholt. Prüfen Sie mehrere konsistente Berichtszeiträume, den Kostenstichtag und die Restarbeit, bevor Sie eine Prognose wählen. Eine einmalige Aushubrechnung wirkt anders als wiederholte Arbeitsineffizienz über vergleichbare Arbeitspakete.
:::

### Earned Value mit der Betriebsrealität koppeln

Quantitative Kennzahlen wie `CPI`, `SPI` und `EAC` zeigen Abweichungen schnell, erklären aber allein keine Grundursache. Verbinden Sie Abweichungstrends direkt mit Teamhinweisen, Lieferantenstatus und Umfangsprotokollen, bevor Sie Korrekturmaßnahmen wählen, damit Eingriffe echte Engpässe beheben statt Symptome zu überdecken.

Wenn Sie Szenariooptionen bewerten, klären Sie zuerst, ob das Team prädiktiv, adaptiv oder hybrid arbeitet und welche Governance-Schwelle gilt. Vergleichen Sie anschließend jede Option gegen dokumentierte Basislinien, Stakeholder-Vereinbarungen und geprüfte Leistungsdaten, damit Sie den proaktiven, ethischen Schritt wählen, der den Wert schützt. Dokumentieren Sie Entscheidung, verantwortliche Person und nächstes Prüfdatum im passenden Projektartefakt.

:::exam-lens Was der ECO vom Juli 2026 prüft
- Abweichungen in Kosten- und Termineffekte mit Ursachen zerlegen.
- CPI und SPI berechnen, im Trend verfolgen und der Governance erklären.
- EAC, ETC und VAC mit offengelegten Effizienzannahmen prognostizieren.
- Reservefreigaben und Finanzierungsentscheidungen protokolliert über Governance steuern.
:::


## Quellenhinweise

Der aktuelle [Earned-Value-Überblick](https://www.pmi.org/blog/earned-value-management) von PMI definiert die gängigen Kennzahlen und stellt den EAC als Effizienzprojektion dar. Der [Praxisartikel zu Earned Value](https://www.pmi.org/learning/library/make-earned-value-work-project-6001) erläutert Fortschrittsmessung, Prognoseannahmen und historische CPI-Beobachtungen als Untersuchungskontext.
