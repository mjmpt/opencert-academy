---
id: itil-l-4.1
exam: itil5f
lang: de
title: "Das ITIL Wertsystem"
summary: "Erklären Sie die Bestandteile des ITIL Wertsystems und seinen Zweck."
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-4.1]
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["ITIL Value System", "value chain activities"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["The ITIL Value System and its role in translating opportunity and demand into value", "The four dimensions shaping digital product and service management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Abstimmung des Betriebsmodells eines Einzelhändlers
Ein nationaler Einzelhändler betreibt Kassensysteme, E-Commerce und Lagerlogistik nach drei getrennten Leitungsmodellen. Jedes Silo optimiert eigene Kennzahlen. Gemeinsame Lieferanten erhalten widersprüchliche Änderungsmitteilungen, und drei Verbesserungsinitiativen beanspruchen dieselben Datenbankfachkräfte. Die COO braucht ein gemeinsames Systembild, das zeigt, wie **Gelegenheit und Nachfrage** zu **Wert** werden, ohne dass lokale Silos gegeneinander arbeiten.
:::

## Wie das ITIL-Wertsystem Gelegenheit und Nachfrage in Wert umwandelt

### Das Wertsystem verbindet Nachfrage mit Wert

Das ITIL Wertsystem (value system) beschreibt, wie eine Organisation Gelegenheit und Nachfrage durch koordinierte Bestandteile in Wert verwandelt. Leitprinzipien steuern Entscheidungen. Governance bietet Richtung, Aufsicht und Verantwortung. Die Wertschöpfungskette (value chain) führt die Aktivitäten aus, die Wert schaffen und liefern. Management practices bieten bewährte Arbeitsweisen. Kontinuierliche Verbesserung hält jeden Bestandteil im Lernen und in der Anpassung. Der Zweck ist Stimmigkeit: Teile, die sonst lokal optimieren, beginnen einem Ergebnis zu dienen.

Benennen Sie, wenn ein Szenario lokale Optimierung und widersprüchliche Mitteilungen zeigt, die fehlende Systemverbindung. Die richtige Antwort stärkt in der Regel Governance, Kettenfluss, Practice Nutzung oder Verbesserungsverknüpfung.

### Bestandteile steuern, regieren, ausführen und lernen

Jeder Bestandteil beantwortet eine andere Managementfrage. Prinzipien fragen, wie gute Entscheidungen aussehen. Governance fragt, wer innerhalb welcher Grenzen entscheidet und wie Leistung beurteilt wird. Die Wertschöpfungskette fragt, welche Aktivitäten geschehen müssen, um Nachfrage zu Wert zu bewegen. Practices fragen, wie wiederkehrende Arbeit gut erledigt werden sollte. Kontinuierliche Verbesserung fragt, welche Belege sagen, was als Nächstes zu ändern ist. Diese Fragen zu verwischen erzeugt Besprechungen, in denen niemand sagen kann, ob er steuert oder ausführt.

Stufen Sie Szenariohandlungen nach Bestandteil ein, bevor Sie sie beurteilen. Eine neue Genehmigungsgrenze ist Governance. Ein überarbeiteter Erfüllungsschritt ist Arbeit der Wertschöpfungskette. Eine bessere Vorfallsgewohnheit ist eine genutzte Practice.

### Einzelhandelsbedarf als Auslöser erfassen und priorisieren

Vor dem Ferienansturm meldet E-Commerce eine steigende Nachfrage nach Click-and-Collect. Filialbetrieb weist zugleich auf langsamen Kassenabgleich hin. Beide Signale kommen in eine gemeinsame Eingangsliste statt in getrennte Tabellen. Die Leitung prüft Auswirkungen auf Kundinnen und Kunden, freie Kapazität des Datenbankteams und Änderungsrisiken. Governance und Leitprinzipien entscheiden, welche Arbeit finanziert wird. Die Wertschöpfungskette organisiert Planung, Bau und Bereitstellung. Betriebsdaten zu Warteschlangen, Lagerkommissionierung und Vorfällen fließen anschließend in die kontinuierliche Verbesserung. Gelegenheit und Nachfrage lösen die Arbeit aus; erst das System wandelt sie in Wert um.

Fragen Sie, wer den Auslöser eingebracht und wer ihn priorisiert hat. Ungeprüfte Auslastung ist kein Wertbeleg.


## Wertsystem in der Praxis: vom Auslöser zum Ergebnis

```oca-walkthrough
{
  "id": "itil-l-4-1-value-system",
  "mode": "flow",
  "platform": "ITIL (Version 5) Value System",
  "title": "Von Gelegenheit und Nachfrage über fünf Wertsystembestandteile zum Wert",
  "caption": "Gelegenheit und Nachfrage gelangen in das Wertsystem. Leitprinzipien, Governance, Wertschöpfungskette, Practices und kontinuierliche Verbesserung koordinieren die Wertschöpfung.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    {
      "id": "in",
      "role": "Eingaben",
      "label": "Gelegenheit und Nachfrage"
    },
    {
      "id": "gov",
      "role": "Steuern",
      "label": "Leitprinzipien und Governance"
    },
    {
      "id": "vc",
      "role": "Ausführen",
      "label": "Wertschöpfungskette und Practices"
    },
    {
      "id": "ci",
      "role": "Lernen",
      "label": "Kontinuierliche Verbesserung"
    },
    {
      "id": "val",
      "role": "Ergebnis",
      "label": "Wert"
    }
  ],
  "edges": [
    {
      "from": "in",
      "to": "gov",
      "label": "filtern und priorisieren"
    },
    {
      "from": "gov",
      "to": "vc",
      "label": "Richtung und Grenzen"
    },
    {
      "from": "vc",
      "to": "ci",
      "label": "Live-Belege"
    },
    {
      "from": "ci",
      "to": "val",
      "label": "dauerhafte Ergebnisse"
    }
  ],
  "steps": [
    {
      "label": "1. Gelegenheit und Nachfrage lösen das System aus",
      "note": "Arbeit beginnt bei echter Konsumentennachfrage, gesetzlichen Pflichten, Leistungslücken oder strategischen Chancen. Eingänge zu filtern verhindert, dass wenig wertvolle Anforderungen knappe Fachkräfte binden.",
      "activeNodes": [
        "in"
      ],
      "states": {
        "in": "Auslöser geprüft"
      },
      "badge": "Aufwand ohne Auslöser verschwendet knappe Kapazität"
    },
    {
      "label": "2. Leitprinzipien und Governance lenken Entscheidungen",
      "note": "Leitprinzipien fördern konsistente Entscheidungen. Governance legt Befugnisse, Compliance-Grenzen und Verantwortung in Filialen, E-Commerce und Lieferkette fest.",
      "activeNodes": [
        "in",
        "gov"
      ],
      "activeEdge": "in->gov",
      "states": {
        "gov": "Grenzen und Prioritäten festgelegt"
      },
      "badge": "Beendet widersprüchliche Lieferantenmitteilungen"
    },
    {
      "label": "3. Wertschöpfungskette und Management Practices führen Arbeit aus",
      "note": "Aktivitäten der Wertschöpfungskette koordinieren Einbindung, Planung, Gestaltung, Bau, Bereitstellung und Support. Sie nutzen bewährte Management Practices für Incident, Change, Supplier und Problem Management.",
      "activeNodes": [
        "gov",
        "vc"
      ],
      "activeEdge": "gov->vc",
      "states": {
        "vc": "Koordinierte Bereitstellung"
      },
      "badge": "Practices liefern bewährte Fähigkeiten im Wertschöpfungsfluss"
    },
    {
      "label": "4. Kontinuierliche Verbesserung macht Rückmeldung zu dauerhaftem Wert",
      "note": "Leistungsbelege aus Filialen, E-Commerce und Lagern fließen in die kontinuierliche Verbesserung aller Bestandteile ein, damit der realisierte Wert wächst.",
      "activeNodes": [
        "vc",
        "ci",
        "val"
      ],
      "activeEdge": "ci->val",
      "states": {
        "ci": "Siloübergreifend lernen",
        "val": "Stimmiger Wert"
      },
      "badge": "Das Wertsystem ist ein Betriebssystem, kein Organigramm"
    }
  ]
}
```

## Gelegenheit und Nachfrage sind Auslöser, nicht automatisch Arbeit

Zeichnen Sie das Wertsystem des Einzelhändlers auf eine Seite und platzieren Sie die widersprüchlichen Mitteilungen darin.

1. Erfassen Sie die aktuellen Auslöser: Wachstum im E-Commerce, Nachfrage nach Filialservices und Risiko von Lieferunterbrechungen.
2. Platzieren Sie Governanceentscheidungen: Wer setzt Änderungsgrenzen, Lieferantenrichtung und Verbesserungsfinanzierung fest?
3. Platzieren Sie Aktivitäten der Wertschöpfungskette für jeden Auslöser von der Einbindung über Lieferung und Support.
4. Benennen Sie die bereits genutzten Practices und die Verfahren, die sich über die drei Bereiche wiederholen.
5. Leiten Sie Leistungsbelege in kontinuierliche Verbesserung mit verantwortlichen Personen für bereichsübergreifende Korrekturen.
6. Veröffentlichen Sie das einseitige System und stilllegen Sie widersprüchliche Mitteilungswege, die Governance umgehen.

```text
Protokoll zur Abstimmung des Wertsystems im Einzelhandel:
- Gemeinsamer Eingang: eine priorisierte Backlog-Liste für Kassensysteme, Web und Lager-Datenbankteam
- Governance-Grenzen: einheitliches Lieferantenfenster und Risikostufen statt widersprüchlicher Mitteilungen
- Wertschöpfung: Einbindung -> Planung -> Beschaffung/Bau -> Überführung -> Bereitstellung und Support
- Practices: Change Enablement, Incident, Problem und Supplier Management einmal abgestimmt
- Verbesserung: wöchentliche Prüfung kanalübergreifender Kassen- und Bestandsfehler mit benannten Verantwortlichen
```

Das einseitige System gibt dem Einzelhändler eine gemeinsame Karte. Widersprüchliche Mitteilungen werden als Governanceumgehungen sichtbar statt als Persönlichkeitskonflikte. Verbesserungsbelege können jetzt über Filialen, E-Commerce und Supply Systeme wandern, weil jeder Bestandteil einen Platz im Bild und eine angehängte verantwortliche Person hat.

| Bestandteil | Managementfrage | Beispiel aus dem Einzelhandel |
|---|---|---|
| Leitprinzipien | Was macht eine gute Entscheidung aus? | Kollaborieren und Rückmeldung sichtbar halten |
| Governance | Wer entscheidet innerhalb von Grenzen? | Änderungs- und Lieferantenautorität |
| Wertschöpfungskette | Welche Aktivitäten schaffen Wert? | Einbinden, gestalten, liefern, unterstützen |
| Practices und Verbesserung | Wie arbeiten und lernen wir? | Gemeinsame Verfahren, geleitete Belege |

### Siloübergreifende Prüfung mit gemeinsamen Kennzahlen

Vor der Planung des nächsten Quartals vergleicht die COO POS, Web und Lager anhand derselben Eingabeliste. Ein Lieferantenfenster und gemeinsame Risikostufen verhindern widersprüchliche Änderungsmitteilungen. Das Wochenreview ordnet Kassen- und Bestandsfehler einer verantwortlichen Person zu. Eine einzelne Abteilung meldet nicht Erfolg, solange die nächste Übergabe den Fehler wieder erzeugt. Diese gemeinsame Sicht schützt Fachkräfte vor dreifacher Beauftragung und gibt kontinuierlicher Verbesserung konkrete Ansatzpunkte.

### Ähnliche Prüfungsoptionen zu itil-4.1 unterscheiden

- Benennen Sie die fünf Bestandteile und die Frage, die jeder beantwortet.
- Verfolgen Sie Auslöser von Gelegenheit oder Nachfrage zu realisiertem Wert.
- Platzieren Sie Governancegrenzen und Verantwortung, bevor Sie lokale Handlungen beurteilen.
- Leiten Sie Leistungsbelege über die Bestandteile hinweg in die Verbesserung.

### Wertschöpfungskette und Management Practices nicht vermischen

Bei einem ausgefallenen Zahlungsterminal am Samstag aktiviert die Aktivität „Bereitstellen und unterstützen“ der Wertschöpfungskette passende Practices: Incident Management stellt den Kassenbetrieb wieder her, der Service Desk hält Filialleitungen über den Status auf dem Laufenden, und Supplier Management organisiert den Einsatz des Terminallieferanten nach SLA. Tritt derselbe Firmwarefehler in drei Filialen auf, führt Problem Management eine dauerhafte Korrektur herbei. Change Enablement kontrolliert die Änderung, und kontinuierliche Verbesserung prüft, ob die Ausfälle am Wochenende tatsächlich zurückgehen. Practices ersetzen die Wertschöpfungskette nicht; sie liefern Fähigkeiten und Routinen, die in deren Ablauf eingesetzt werden. Governance führt den Patch nicht selbst aus, sondern verlangt etwa Tests an zwei Terminalmodellen vor dem flächendeckenden Rollout.

Die fünf Bestandteile beantworten unterschiedliche Fragen. Leitprinzipien geben Entscheidungshilfen für jede Lage. Governance klärt Befugnisse, Grenzen, Überwachung und Verantwortung. Die Wertschöpfungskette verbindet Aktivitäten, die Nachfrage in ein Live-Angebot überführen. Management Practices stellen wiederkehrende Ressourcen und Routinen bereit. Kontinuierliche Verbesserung nutzt Leistungsbelege, um alle Bestandteile weiterzuentwickeln. Gelegenheit und Nachfrage sind Eingänge, Wert ist das Ergebnis; beides zählt nicht zu den fünf internen Bestandteilen.

:::predict Vorhersage vor der Prüfung: Eine Leitung schlägt fünf starre Abteilungen mit Namen wie „Governance“, „Wertschöpfungskette“, „Practices“, „Leitprinzipien“ und „Verbesserung“ vor, um widersprüchliche Lieferantenmitteilungen zu lösen. Warum passt das nicht zum ITIL-Wertsystem?
Das Wertsystem beschreibt zusammenwirkende Fähigkeiten und Abläufe, kein Organigramm. Fünf neue Abteilungen würden weitere Silos schaffen. Leitprinzipien, Governance, Practices und kontinuierliche Verbesserung wirken über alle Teams hinweg.
:::

:::warning Fehlmuster im ITIL-Wertsystem
- Das Wertsystem als Organigramm behandeln: Die Bestandteile beschreiben koordinierte Funktionen, keine Berichtslinien.
- Jede laute Nachfrage ungefiltert in Arbeit umsetzen: Governance und Leitprinzipien priorisieren begrenzte Fachkapazität.
- Management Practices mit Aktivitäten der Wertschöpfungskette verwechseln: Practices liefern Fähigkeiten für mehrere Aktivitäten.
- Verbesserungsbelege in Abteilungen einsperren: Siloübergreifende Engpässe brauchen gemeinsame Daten und benannte Verantwortliche.
:::

:::exam-lens ITIL Foundation (Version 5), Prüfpunkte zum Lernziel itil-4.1
- Nennen Sie Eingänge Gelegenheit und Nachfrage, Ergebnis Wert und die fünf Bestandteile Leitprinzipien, Governance, Wertschöpfungskette, Management Practices und kontinuierliche Verbesserung.
- Ordnen Sie Richtliniengrenzen Governance, Entscheidungshilfen Leitprinzipien, Ende-zu-Ende-Aktivitäten der Wertschöpfungskette und wiederkehrende Fähigkeiten Practices zu.
- Das System stimmt alle Bestandteile auf Wertschöpfung ab und baut organisatorische Silos ab.
:::
