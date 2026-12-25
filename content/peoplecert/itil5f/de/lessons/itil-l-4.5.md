---
id: itil-l-4.5
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-4.5]
lang: de
title: "Management Practices und Practice Guides"
summary: "Management Practices, Practice Guides und ihre lokale Einführung erklären."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["management practices", "official practice guides support consistent"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["The guiding principles that inform practical decision-making", "The practices that enable digital product and service delivery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Einheitliche Abläufe in mehreren Depots einführen
Eine landesweite Facility-Organisation bearbeitet Ausfälle, Ursachenanalysen und Wartungsänderungen anhand ungeschriebener Gewohnheiten, die erfahrene Depotkoordinatorinnen und -koordinatoren weitergeben. Als eine erfahrene Person in den Ruhestand geht, sinkt die Reaktionsqualität deutlich. Neue Mitarbeitende erfinden widersprüchliche Ticketschritte, und Compliance-Prüfungen finden in den Depots keine einheitlichen Belege. Aus persönlicher, fragiler Routine muss eine verlässliche organisatorische Fähigkeit werden. Dafür führt die Organisation **ITIL Management Practices** mithilfe offizieller **Practice Guides** ein und passt sie sinnvoll an ihre örtliche Realität an.
:::

## Was eine Management Practice ist

Eine **Management Practice** ist eine Kombination organisatorischer Ressourcen: geschulte Menschen, festgelegte Prozesse und Verfahren, Werkzeuge, Informationen, Regeln für Partner und Kennzahlen für Ergebnisse. Sie dient dazu, wiederkehrende Arbeit auszuführen und ein bestimmtes Ziel konsistent zu erreichen.

Eine Practice ist deshalb mehr als ein Ablaufdiagramm oder eine PDF-Datei. Sie umfasst alle vier Dimensionen:

- **Incident Management** stellt den normalen Servicebetrieb zuverlässig und schnell wieder her.
- **Problem Management** verringert Wahrscheinlichkeit und Auswirkungen wiederkehrender Incidents, indem es Ursachen untersucht und Workarounds sowie bekannte Fehler verwaltet.
- **Change Enablement** erhöht den Erfolg von Serviceänderungen und steuert zugleich das Risiko.
- **Service Level Management**, **Supplier Management** und **Continual Improvement** verantworten jeweils andere wiederkehrende Ergebnisse im Value System.

Verlässt sich eine Organisation nur auf nicht dokumentiertes Heldentum einzelner Personen, geht Fähigkeit verloren, sobald jemand die Stelle wechselt. In der Facility-Organisation bedeutet die Umwandlung von Depotwissen in echte Management Practices, alle vier Dimensionen einzubeziehen:

- **Organisationen und Menschen:** Für jede Practice eine verantwortliche **Practice Owner** benennen und Depotkoordinatorinnen und -koordinatoren in gemeinsamen Regeln für Triage und Eskalation schulen.
- **Information und Technologie:** Pflichtfelder für Ticketklassifizierung, bekannte Fehler und Änderungsrisiken in der gemeinsamen Serviceplattform einrichten, statt private Notizbücher zu verwenden.
- **Partner und Lieferanten:** Externe Wartungsfirmen auf dieselben Incident-Prioritäten und Ankündigungsfristen für Änderungen verpflichten wie die internen Depots.
- **Wertströme und Prozesse:** Kurze, einseitige Verfahren in den täglichen Dispositionsablauf einbetten. So entstehen Belege während der Arbeit, statt dass sie Wochen später für Auditoren rekonstruiert werden müssen.

## Practice Guides sinnvoll verwenden: anpassen statt blind kopieren

Offizielle **ITIL Practice Guides** dokumentieren Zweck, zentrale Konzepte, Rollen, Abläufe, Erfolgsfaktoren, Kennzahlen und Beziehungen zu anderen Practices. Eine gute Einführung liegt zwischen zwei problematischen Extremen:

| Einführungsstil | Vorgehen der Teams | Vorhersehbares Scheitern |
|---|---|---|
| **Alles lokal neu erfinden** | Bewährte Guides ignorieren und in jedem Depot eigene Gewohnheiten entwickeln | Uneinheitliche Qualität, langsame Einarbeitung und wiederholbare Fehler |
| **Unverändert alles kopieren** | Rollen, Gremien und Dokumente aus **30 Guides** gleichzeitig einem kleinen Team auferlegen | Bürokratie und „Shelfware“, die Mitarbeitende im Frontline-Betrieb umgehen |
| **Schmerzgeleitete, geführte Anpassung (empfohlen)** | Mit den **2 oder 3** Practices beginnen, die Ergebnisse heute am stärksten beeinträchtigen; offizielle Strukturen zu schlanken lokalen Abläufen anpassen, Owners benennen und Ergebnisse messen | Schnelle Glaubwürdigkeit, gemeinsame Sprache und belastbare Auditbelege |

Ein offizieller Practice Guide ist eine bewährte architektonische Referenz, kein starres Gesetzbuch. Ein Depot-Supportteam mit **15 Personen** braucht für **Change Enablement** keine fünf getrennten Prüfungsgremien. Es braucht klare Risikostufen, vorab genehmigte Standardwartungsvorlagen und eine schnelle Peer-Prüfung für risikoreichere Änderungen.

## Practices in den Fluss der Wertschöpfungskette einbetten

Practices sind keine voneinander getrennten Silos. Sie arbeiten *innerhalb* der Aktivitäten der **Wertschöpfungskette**, werden von **Guiding Principles** gelenkt und durch **Governance** begrenzt. Ein Ende-zu-Ende-Wertstrom für einen Nutzerincident nutzt regelmäßig **Service Desk**, **Incident Management**, **Problem Management**, **Change Enablement** und **Knowledge Management**.

Wenn genau festgelegt ist, wo jede Practice in den Wertstrom eingreift, werden zwei dauerhafte Lücken geschlossen:

1. Zwei Teams schreiben nicht unabhängig voneinander doppelte lokale Verfahren für dieselbe Übergabe.
2. Wiederkehrende Arbeit bleibt nicht ohne Owner und Kennzahl, nur weil beschäftigte Mitarbeitende sie bisher informell übernommen haben.

```text
Stufenplan für die Practices in den Facility-Depots:
- Welle 1 (nach aktuellem Schmerz): Incident Management, Problem Management, Change Enablement
- Verantwortung:              je Practice eine benannte Practice Owner mit Bezug zum offiziellen Practice Guide
- Lokales Verfahren:          knappe einseitige Depotanleitung + Pflichtfelder für Ticketbelege
- Ergebniskennzahlen:         Wiederherstellungszeit | beseitigte Wiederholungsincidents | Erfolgsrate von Changes
- Prüfrhythmus:                monatliche Ergebnisprüfung, lokale Verfahren an veränderte Depotrealität anpassen
```

### Prüfen, ob die Practices in den Depots wirklich eingeführt sind

Neunzig Tage nach dem Start der ersten Welle prüfen die Practice Owners die gelebte Einführung anhand operativer Belege, nicht anhand unterschriebener Handbücher:

1. **Tickets im Betrieb auditieren:** Zwanzig aktuelle Depotstörungen stichprobenartig prüfen. Koordinatorinnen und Koordinatoren sollen Priorität, Workaround-Status und Wiederherstellungszeit konsistent dokumentiert haben, ohne erfahrene Kolleginnen und Kollegen anrufen zu müssen.
2. **Wiederholungsincidents verfolgen:** Prüfen, ob wiederkehrende Klima- und Elektrofehler aus Incident-Warteschlangen in **Problem Management** überführt wurden. Dort sollen dauerhafte Wartungsmaßnahmen entstehen, nicht immer neue temporäre Rücksetzungen.
3. **Change-Erfolg messen:** Bestätigen, dass Routinewartung zügig und ohne zentrale Blockade durchgeführt wird, während riskante Abschaltungen am Wochenende dokumentierte Risikoprüfungen enthalten.

Sobald sich die Kennzahlen der ersten Welle stabilisieren, kann die Organisation mit einer zweiten Welle beginnen, etwa **Supplier Management** und **Knowledge Management**.

### Practice Guides bei Einarbeitung und Audits praktisch halten

Einer neuen Depotkoordination einen kopierten **90-seitigen** ITIL-Guide zu überreichen, verlangsamt die Einarbeitung. Unter dem Druck eines Freitags entstehen dann fast sicher improvisierte Abkürzungen. Jede Practice Owner hält stattdessen zwei miteinander verbundene Hilfen aktuell:

- **Ein einseitiges Arbeitsblatt für den Betrieb:** Es nennt die fünf verpflichtenden Ticketfelder, Schweregrade, vorab genehmigte Wartungsvorlagen und Eskalationsfristen für den täglichen Einsatz in jedem Depot.
- **Einen kurzen Verweis zur Practice-Governance:** Er verbindet das Arbeitsblatt mit Zweck, Erfolgsfaktoren und monatlichen Auditprüfungen im offiziellen Practice Guide und nennt die Practice Owner. Auditoren erkennen so die Grundlage, ohne dass Frontline-Teams mit ungenutzten Handbüchern belastet werden.

Diese Balance hält die organisatorische Fähigkeit konsistent, auch wenn erfahrene Depotkoordinatorinnen und -koordinatoren ausscheiden oder in eine andere Region wechseln.

### Ähnliche Prüfungsoptionen zu itil-4.5 unterscheiden

Prüfungsfragen zu Management Practices testen, ob Sie eine praktikable Einführung zwischen Bürokratie und persönlichem Heldentum erkennen:

- Eine **Management Practice** ist eine vollständige Kombination organisatorischer Ressourcen für ein wiederkehrendes Ziel, mit Menschen, Werkzeugen, Partnern, Verfahren und Kennzahlen. Sie ist nicht bloß ein Ablaufdiagramm.
- Antworten mit einem gleichzeitigen Big-Bang-Rollout aller **34 ITIL Practices** oder mit unverändert kopierten Practice Guides ohne Anpassung an Teamgröße und Risiko sind unplausibel.
- Bevorzugen Sie eine **schmerzgeleitete Einführung in Stufen**, angeleitet durch offizielle **Practice Guides**, mit benannten **Practice Owners** und **Ergebniskennzahlen** für nachweisbare operative Verbesserungen.

:::predict Vorhersage: Ein mittelgroßes Unternehmen erhält Zugriff auf alle **34 ITIL Practice Guides**. Es ordnet an, jede Practice in einem **90-tägigen** „Vollständigkeitsprogramm“ gleichzeitig einzuführen. Als Erfolg zählt, ob jedes Team ein unterschriebenes Verfahrenshandbuch in SharePoint abgelegt hat. Nennen Sie zwei Gründe, warum das scheitert.
**Erstens erzeugt eine vollständigkeitsgetriebene Big-Bang-Einführung Papierarbeit, statt nach den größten betrieblichen Problemen zu priorisieren. Zweitens belegt der Besitz von Dokumenten („Shelfware“) nichts.** Eine eingeführte Practice zeigt sich an besseren Ergebnissen, etwa schnellerer Wiederherstellung, weniger Wiederholungsincidents und höherem Change-Erfolg.
:::

:::warning Fehlmuster bei der Einführung von Practices
- **Persönliches Heldentum mit einer Practice verwechseln:** Ungeschriebene Einzelroutine ist fragil und verschwindet bei einem Personalwechsel.
- **Alle Practices gleichzeitig einführen:** Zuerst dort beginnen, wo der operative Schmerz am größten ist, messbaren Wert nachweisen und danach erweitern.
- **Guides unverändert kopieren:** Erforderliche Kontrollen bewahren und Schritte entfernen, die im lokalen Kontext keinen Wert schaffen.
- **Einführung anhand der Dokumentenzahl beurteilen:** Ergebnisse und auditfähige Betriebsaufzeichnungen belegen, ob eine Practice gelebt wird, nicht ungenutzte Ordner.
:::

:::exam-lens ITIL Foundation (Version 5), Checkpoints zu itil-4.5
- **Management Practice** als vollständiges Set organisatorischer Ressourcen (Menschen, Verfahren, Werkzeuge, Partner und Kennzahlen) für ein bestimmtes wiederkehrendes Ergebnis definieren.
- Eine **schmerzgeleitete Einführung in Stufen** mit angepassten offiziellen **Practice Guides**, schlanken lokalen Verfahren, benannten **Practice Owners** und **Ergebniskennzahlen** bevorzugen.
- Verstehen, wie mehrere Practices über Aktivitäten der **Wertschöpfungskette** hinweg zusammenarbeiten, um doppelte Verfahren und wiederkehrende Arbeit ohne Owner zu beseitigen.
:::
