---
id: pmp-l-prc-8
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-8]
lang: de
title: "Terminplan planen und steuern: Aufbau und Basislinie"
summary: "Erstellen Sie den Terminplan passend zum gewählten Ansatz, schätzen Sie Aufgaben und legen Sie die Basislinie fest."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["180 questions", "4 hours", "Business Environment 26%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "PMP exam update and domain weights (PMI)"
    checked: 2026-12-12
    expect: ["Business Environment"]
  - url: https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701
    title: "Scheduling 101 (PMI)"
    checked: 2026-12-24
    expect: ["critical path"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Projektszenario
Eine Hafenbehörde plant eine Terminalerweiterung mit Tiefbau, Kranbeschaffung und einem neuen Betriebssystem. Der Tiefbau folgt Wetterfenstern und Gezeitentabellen. Die Kranfertigung ist mit 30 Wochen geplant. Das Softwareteam arbeitet in agilen Inkrementen, muss aber feste Inbetriebnahmedaten treffen. Die Programmleitung muss einen einzigen Terminplan mit prädiktivem Rückgrat erstellen, Aufgaben belegt schätzen, mit Hafenbetrieb und dem benachbarten Baggerprojekt abstimmen und die Basislinie festlegen.
:::

## Projektterminplan aufbauen und als Basislinie fixieren

### Die Terminplanerstellung folgt dem Entwicklungsansatz

**Die Terminplanerstellung folgt dem Entwicklungsansatz**: Ein Terminplan richtet sich nach dem gewählten Ansatz je Komponente. Tiefbau erhält ein prädiktives Netzwerk mit Gezeiten- und Wetterbedingungen. Krane erhalten Beschaffungsmeilensteine rückwärts aus der Fertigungsdauer. Software-Inkremente erhalten Iterationspläne, die an Integrationsdaten verankert sind. Hybride Kohärenz entsteht an den Nahtstellen: Software-Integrationen richten sich nach Kranlieferung und Liegeplatzbereitschaft im Rückgrat. Ein einziges Terminplanartefakt trägt alle drei Rhythmen, kurzfristig detailliert und langfristig auf Meilensteinebene.

Beurteilen Sie die Erstellung danach, ob jeder Rhythmus zum Ansatz passt und Nahtstellen an den Rückgratdaten liegen.

### Schätzungen nutzen Benchmarks, Historie und Dreipunkte

**Schätzungen nutzen Benchmarks, Historie und Dreipunkte**: Aufgabenschätzungen verbinden Dauern, Abhängigkeiten, Meilensteine und gegebenenfalls Story Points auf Basis historischer Daten. Das Hafenteam vergleicht die Kranmontage mit zwei ähnlichen Terminals und nutzt bei großer Unsicherheit Dreipunktschätzungen. Ein Paket mit optimistisch 10, wahrscheinlich 14 und pessimistisch 18 Wochen ergibt (10 + 4 × 14 + 18) / 6 = 14 Wochen. Historische Gezeitenausfälle passen Tiefbaudauern realistisch an. Mit ihrer Basis protokollierte Schätzungen lassen spätere Abweichungen sauber in Schätzfehler, Ausführungsverzug oder Umfangsänderung trennen.

Beurteilen Sie Schätzungen danach, ob Basis, historische Quelle und Dreipunktwerte je wesentlicher Aufgabe dokumentiert sind.

### Abhängigkeiten und Koordination zeigen die echten Grenzen

**Abhängigkeiten und Koordination zeigen die echten Grenzen**: Die Terminplanerstellung sequenziert nach Abhängigkeiten einschließlich externer Faktoren: Übergabe der Baggerrinne, Liegeplatzsperrungen im Hafenbetrieb und städtische Leitungsumlegungen. Die Montage wartet sowohl auf die Kranlieferung als auch auf die parallele Kaiverstärkung. Die Basislinie legt beide Vorgänger auf Woche 36. Ein Verzug auf einem der beiden Zweige kann den Montagestart verschieben; daher erhält jeder Zweig eine verantwortliche Person.

Beurteilen Sie das Netzwerk danach, ob externe Abhängigkeiten Verantwortliche und bestätigte Termine tragen.

### Die Basislinie friert die Referenz für Abweichungen ein

**Die Basislinie friert die Referenz für Abweichungen ein**: Die Basislinie hält genehmigte Termine als Leistungsreferenz nach Abstimmung von Meilensteinen und Pufferverantwortung fest. Im Hafen umfasst sie Kranlieferwoche, Liegeplatz-Gate und Software-Integrationen, versioniert und an den Hafenbetrieb sowie das Nachbarprojekt verteilt. Ein Terminplanmanagementplan definiert Aktualisierungsrhythmus, Schwellenwerte und Änderungsweg.

Beurteilen Sie die Basislinie danach, ob genehmigte Meilensteine versioniert, geteilt und änderungsgesteuert sind.


## Kritischen Pfad und Meilensteine abbilden

Erstellen und baselinen Sie den Terminplan der Terminalerweiterung über Tiefbau, Krane und Software.

1. Planen Sie jeden Komponentenrhythmus passend zum Ansatz, kurzfristig detailliert und langfristig auf Meilensteinebene.
2. Schätzen Sie wichtige Aufgaben aus Benchmarks und Historie, bei hoher Unsicherheit mit Dreipunktwerten.
3. Sequenzieren Sie Abhängigkeiten einschließlich Baggerübergabe, Liegeplatzsperrungen und Leitungsumlegungen mit bestätigten Daten.
4. Verfolgen Sie die Krankette, um den bestimmenden Vorgänger zu erkennen und Reserven gezielt zu schützen.
5. Stimmen Sie Meilensteine und Pufferverantwortung mit Stakeholdern ab und versionieren Sie die Basislinie.
6. Veröffentlichen Sie den Terminplanmanagementplan mit Rhythmus, Schwellenwerten und Änderungsweg.

```text
Terminplan-Baseline (Auszug)
Bauarbeiten am Liegeplatz: prädiktives Netzwerk, Tidefenster, Meilenstein Woche 40
Krane: Fertigung endet Woche 30, Versand endet Woche 36
Parallelverstärkung der Kaianlage: bereit Woche 36
Aufrichten Wochen 36 bis 42, danach Inbetriebnahme bis Woche 44
Inbetriebnahme-Gate: Woche 48, gemeinsam mit Hafenbetrieb
Software: Inkremente alle 3 Wochen, Integrationsereignis Woche 44
Drei-Punkt-Beispiel: (10 + 4x14 + 18) / 6 = 14 Wochen
Baseline-Version 1.0, abhängiges Baggerprojekt benachrichtigt
```

Der Auszug zeigt hybride Planung in einem Artefakt. Agile Softwaredetails bleiben kurzfristig, während die Integration fest an der Krankette hängt. Die Dreipunktrechnung bleibt nachvollziehbar, und die frühe Benachrichtigung des Baggerprojekts macht Koordination zu einer gesteuerten Abhängigkeit.

| Komponente | Rhythmus | Zentraler Anker |
|---|---|---|
| Tiefbau | Prädiktives Netzwerk | Gezeitenmeilenstein Woche 40 |
| Krane | Beschaffungsmeilensteine | Versand und Kai bereit Woche 36 |
| Software | 3-Wochen-Inkremente | Integration Woche 44 |

## Auf diese Umsetzungsfallen achten

- **Überall gleiche Detailtiefe.** Ferne Software überplant, wetterabhängiger Bau untergeschützt.
- **Schätzungen ohne Basis.** Spätere Abweichungen lassen sich nicht ursächlich klären.
- **Externe Abhängigkeiten nur angenommen.** Unbestätigte Übergaben werden zu kritischen Überraschungen.
- **Reserve gleichmäßig streuen.** Bestimmende Vorgänger brauchen Schutz statt Gleichverteilung.
- **Keine Basislinie.** Verzögerung wird zur Meinungssache ohne Referenz.

:::predict Aufgabe C besitzt 6 Tage **Gesamtpuffer (Total Float)** und 2 Tage **freien Puffer (Free Float)**. Sie verzögert sich um 4 Tage. Verschiebt sich das Projektenddatum?
Nein. Weil die Verzögerung von 4 Tagen innerhalb des 6-tägigen **Gesamtpuffers** bleibt, verschiebt sich das Projektenddatum nicht. Sie überschreitet jedoch den **freien Puffer** von 2 Tagen und verzögert den unmittelbaren Nachfolger um 2 Tage.
:::

:::warning Auch nahezu kritische Pfade beobachten
Ein Pfad mit nur 1 oder 2 Tagen Puffer kann nach einer kleinen Lieferantenverzögerung sofort zum neuen kritischen Pfad werden. Prüfen Sie jeden Berichtszyklus sowohl Aktivitäten ohne Puffer als auch nahezu kritische Pfade.
:::

### Abhängigkeiten und Puffer realistisch prüfen

Hinterfragen Sie optimistische Dauern vor der Basislinienfreigabe mit historischen Teamdaten und Dreipunktschätzungen bei hoher Unsicherheit. Verankern Sie Vor- und Nachlaufzeiten, externe Lieferantenmeilensteine und behördliche Prüffenster ausdrücklich im Netzplan, damit der kritische Pfad echte Grenzen zeigt.

### Die Pufferentscheidung schließen, ohne das falsche Datum zu verschieben

Die Terminplanung verantwortet die Netzplanberechnung; die Aufgabenverantwortung bestätigt das tatsächliche Ende. Erfassen Sie die sechs Tage Gesamtpuffer getrennt von den zwei Tagen freiem Puffer, bevor Sie eine Wiederherstellungsmaßnahme genehmigen. Eine Verzögerung von vier Tagen verbraucht den freien Puffer vollständig und verschiebt den unmittelbaren Nachfolger um zwei Tage, bleibt aber innerhalb der sechs Tage Gesamtpuffer (zwei Tage Rest). Unter den genannten Netzannahmen verschiebt sich das Projektenddatum nicht. Die Projektleitung aktualisiert die Nachfolgerprognose, berechnet den Pfad neu und benachrichtigt die verantwortliche Person, sollte das Projektende aber nicht als vier Tage verspätet melden.

Der Abnahmenachweis ist ein datierter Terminplanauszug mit Basislinien- und Prognosedatum, beiden Pufferwerten, der Abweichung von vier Tagen und dem resultierenden Nachfolgerdatum. Die Terminplanung protokolliert die Berechnung, die Aufgabenverantwortung bestätigt Ist- und Restdauer, und die Nachfolgerverantwortung bestätigt die Auswirkung auf die Übergabe. Anschließend prüft die Leitung vor der Statusfreigabe weitere Pfade und Randbedingungen, da eine andere Einschränkung oder geänderte Logik die Endprognose verändern könnte. Diese Trennung entspricht auch dem Hafenfall in Lektion 8b, wo die 10 Arbeitstage netzwerkinterner Puffer beim Kranversand und die 10 Tage Gate-Marge getrennte Größen sind. Die Wochenaktualisierung bewahrt die Basislinie, zeigt den verbrauchten Puffer und ordnet erst dann eine Wiederherstellungsentscheidung zu, wenn die neu berechnete Prognose das genehmigte Gate gefährdet.

:::exam-lens Was der ECO vom Juli 2026 prüft
- Terminplanrhythmen je Ansatz mit abgestimmten Nahtstellen in einem Artefakt planen.
- Aus Historie und Benchmarks schätzen und Dreipunktwerte dokumentieren.
- Externe Abhängigkeiten vor der Basislinie mit Verantwortlichen und Terminen bestätigen.
- Genehmigte Meilensteine änderungsgesteuert mit Managementplan als Basislinie fixieren.
:::
