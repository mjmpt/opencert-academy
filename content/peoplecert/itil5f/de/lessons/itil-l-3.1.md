---
id: itil-l-3.1
exam: itil5f
lang: de
title: "Der Produkt- und Servicelebenszyklus"
summary: "Erklären Sie den Lebenszyklus, seine Phasen und seine iterative Nutzung in Managemententscheidungen."
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.1]
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Prüfung des Lebenszyklus einer ÖPNV-Plattform
Ein Verkehrsverbund betreibt eine Fahrgastinformationsplattform, die vor fünf Jahren als kleiner Pilot für eine Stadt begann. Heute liefern vier verschiedene Anbieter Fahrpläne, Störungsmeldungen, Ticketlinks und Hinweise zur Barrierefreiheit. Niemand kann sagen, welche Lebenszyklusphase für welche Fähigkeit gilt. Fahrplanupdates brauchen schnelle wöchentliche Releases. Änderungen an Barrierefreiheit und Lieferantenverträgen erfordern dagegen gründliche Absicherung. Ohne einen gemeinsamen Produkt- und Servicelebenszyklus mit klaren Iterationsschleifen wirkt jedes Routine-Release wie eine improvisierte Krise.
:::

## Wie der Produkt- und Servicelebenszyklus iterativ funktioniert

### Lebenszyklusphasen folgen dem Wert und nicht den Projektdaten

Der Produkt- und Servicelebenszyklus (lifecycle) beschreibt die Spanne von der Entdeckung eines Bedarfs über Gestaltung, Bau oder Beschaffung, Überführung, Betrieb, Lieferung und Support bis zu Verbesserung und Stilllegung. Phasen überschneiden sich in der Praxis, weil Rückmeldungen aus dem Betrieb eine Neugestaltung auslösen können, während der Service noch läuft. Beschaffungs-, Personal- und Governanceentscheidungen unterscheiden sich nach Phase, sodass ein falsches Lesen der Phase zu falschen Genehmigungen und falschen Kennzahlen führt. Ein stabiler Service braucht Betriebskennzahlen, während ein neues Angebot Entdeckungs- und Gestaltungsbelege braucht.

Verorten Sie das Szenario im Lebenszyklus, bevor Sie Dringlichkeit beurteilen. Eine Anforderung, einen doppelten Warnkanal stillzulegen, gehört zu einem anderen Entscheidungstyp als eine Anforderung, Nachfrage nach einem neuen Kanal zu entdecken.

### Iteration findet innerhalb des Lebenszyklus statt

Iteration bedeutet, Phasenarbeit in kurzen Zyklen unter Nutzung von Rückmeldung zu wiederholen, statt jede Phase einmal in einer langen Reihenfolge abzuschließen. Entdeckung kann erneut aufgenommen werden, nachdem Betriebsdaten eintreffen. Gestaltung kann nach Erfahrungen aus der Überführung angepasst werden. Bauarbeit kann in Schritten vorgehen, die Kundinnen und Kunden früh testen. Iteration entfernt keine Phasen; sie plant sie wiederholt in einem Maßstab, der zu Risiko und Rückmeldungsgeschwindigkeit passt. Wöchentliche Fahrplanbereitstellungen brauchen schnelle interne Zyklen innerhalb eines stabilen Betriebsrahmens.

Wählen Sie Iteration, wenn Rückmeldung häufig ist und die Umkehrbarkeit hoch ist. Wählen Sie vollere Absicherung, wenn Risiko, Regulierung oder die Kosten einer Umkehr hoch sind. Prüfungsoptionen testen dieses Abgleichsurteil.

### Lebenszyklusverantwortung überlebt Projektenden

Projekte enden, Produkte und Services bestehen fort. Der Lebenszyklus braucht eine verantwortliche Person, die die Verantwortung über Projektgrenzen hinweg trägt: Ergebnisqualität, Konsumentenerfahrung, Lieferantenleistung und Zeitpunkt der Stilllegung. Ohne diese Kontinuität optimiert jedes Projekt sein eigenes Lieferobjekt und niemand besitzt den alternden Service, die sich ansammelnden Umgehungen oder die Entscheidung zur Stilllegung. Lebenszyklusdenken weist den langen Blick einer benannten Rolle zu, selbst wenn die Lieferung als zeitweilige Projekte organisiert ist.

Fragen Sie, wer das Angebot nach dem Abschluss des Projekts besitzt. Verwaiste Verantwortung ist die Lücke, die das Lebenszykluskonzept verhindern soll.

### Der Lebenszyklus verhindert verwaiste Verantwortung

Verwaiste Services erscheinen, wenn Bauteams sich bei der Einführung auflösen und Betriebsteams undokumentierte Entscheidungen erben. Lebenszyklusmanagement hält Verantwortung, Kennzahlen und Stilllegungskriterien über die Phasen hinweg am Angebot. Kontinuierliche Verbesserung speist jede Phase, während Governance die Phasenübergänge beobachtet, an denen Kosten und Risiko springen. Auch Nachhaltigkeit gehört hierher: Doppelte Kanäle stillzulegen senkt gleichzeitig Lieferantenkosten und Verwirrung der Benutzer.

Fragen Sie, welche Phase die aktuelle Entscheidung besitzt und welcher Datensatz beweist, dass das Angebot dorthin gehört. Fehlende Phasenbelege bedeuten in der Regel, dass Verantwortung und nicht Aufwand die echte Lücke ist.


```oca-walkthrough
{
  "id": "itil-l-3-1-lifecycle-flow",
  "mode": "flow",
  "platform": "ITIL (Version 5) Product and Service Lifecycle",
  "title": "Iterative Phasen des Produkt- und Servicelebenszyklus",
  "caption": "Phasen überschneiden sich und werden anhand von Betriebserkenntnissen und Risiko wiederholt, statt als starre lineare Abfolge nur einmal durchlaufen zu werden.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    {
      "id": "disc",
      "role": "Phase 1",
      "label": "Entdecken und Gestalten"
    },
    {
      "id": "build",
      "role": "Phase 2",
      "label": "Beschaffen und Bauen"
    },
    {
      "id": "trans",
      "role": "Phase 3",
      "label": "Überführen"
    },
    {
      "id": "ops",
      "role": "Phase 4",
      "label": "Betreiben, Bereitstellen und Unterstützen"
    },
    {
      "id": "ret",
      "role": "Phase 5",
      "label": "Verbessern oder Stilllegen"
    }
  ],
  "edges": [
    {
      "from": "disc",
      "to": "build",
      "label": "bestätigter Umfang"
    },
    {
      "from": "build",
      "to": "trans",
      "label": "betriebsfähiges Release"
    },
    {
      "from": "trans",
      "to": "ops",
      "label": "Bereitschaftstor"
    },
    {
      "from": "ops",
      "to": "ret",
      "label": "Live-Belege"
    }
  ],
  "steps": [
    {
      "label": "1. Reale Nachfrage entdecken und Randbedingungen festlegen",
      "note": "Nachfrage der Fahrgäste, Barrierefreiheitsvorgaben und Finanzierungsumfang prüfen, bevor Entwicklungs- oder Beschaffungsmittel gebunden werden.",
      "activeNodes": [
        "disc"
      ],
      "states": {
        "disc": "Nachfrage und Gestaltung festgelegt"
      },
      "badge": "Falsche Phasenkennzahlen führen zu falschen Freigaben"
    },
    {
      "label": "2. Betriebsfähige Schritte beschaffen oder bauen",
      "note": "Fahrplandaten-Updates bauen oder Partnermodule beschaffen. Monitoring, Runbooks und Rückfallkriterien gehören von Anfang an dazu.",
      "activeNodes": [
        "disc",
        "build"
      ],
      "activeEdge": "disc->build",
      "states": {
        "build": "Schritt gebaut"
      },
      "badge": "Projekte enden, Lebenszyklusverantwortung bleibt"
    },
    {
      "label": "3. Sicher in den Livebetrieb überführen",
      "note": "Absicherung an das Risiko anpassen: schnelle automatisierte Prüfungen für umkehrbare wöchentliche Fahrplanupdates, gründlichere Bereitschaftstore für größere Barrierefreiheits- oder Vertragsänderungen.",
      "activeNodes": [
        "build",
        "trans",
        "ops"
      ],
      "activeEdge": "trans->ops",
      "states": {
        "trans": "Tor bestanden",
        "ops": "Live-Service"
      },
      "badge": "Iterationstempo passt zu Umkehrbarkeit und Risiko"
    },
    {
      "label": "4. Live-Rückmeldungen für Iteration oder Abschaltung doppelter Kanäle nutzen",
      "note": "Betriebsbelege fließen für Verbesserungen zurück in Entdecken und Gestalten oder lösen die geplante Abschaltung überlappender alter Warnkanäle aus.",
      "activeNodes": [
        "ops",
        "ret"
      ],
      "activeEdge": "ops->ret",
      "states": {
        "ret": "Iterieren oder stilllegen"
      },
      "badge": "Redundante Kanäle abzuschalten senkt Kosten und Verwirrung"
    }
  ]
}
```

## Iterationstempo auf Risiko und Umkehrbarkeit abstimmen

Bilden Sie den Fahrgastinformationsservice über seinen Lebenszyklus ab und legen Sie Iterationsregeln für die wöchentliche Fahrplanänderung fest.

1. Ordnen Sie jede aktuelle Fähigkeit in entdecken, gestalten, beschaffen oder bauen, überführen, betreiben, liefern und unterstützen oder stilllegen ein.
2. Markieren Sie Fähigkeiten mit fehlenden verantwortlichen Personen oder fehlenden Kennzahlen als Lebenszyklusrisiken im Datensatz.
3. Definieren Sie die wöchentliche Iterationsschleife: Fahrplandatenprüfung, kleine Bereitstellung, Benutzermitteilung, Vorfallbeobachtung.
4. Definieren Sie die langsamere Schleife für Barrierefreiheit und Beschaffungsänderungen, die vollere Absicherung brauchen.
5. Legen Sie Stilllegungskriterien für doppelte Warnkanäle fest, mit Mitteilungsfristen für Konsumenten.
6. Veröffentlichen Sie die Lebenszykluskarte im Service Datensatz und prüfen Sie sie bei jeder vierteljährlichen Planungssitzung.

```text
Datensatz zur Lebenszyklussteuerung der Transitplattform:
- Service Owner: Verantwortlich für Fahrgastinformation über alle Lieferanten hinweg
- Schnelle Schleife (wöchentlich): Fahrplandaten -> automatisierte Schema- und Rückfallprüfung -> Überführung -> Live
- Kontrollierte Schleife (größere Änderungen): Barrierefreiheit und Lieferantenvertrag -> Entdecken/Gestalten -> vollständiges Bereitschaftstor
- Feedbackschleife: Supportthemen und verpasste Warnungen alle zwei Wochen in den Gestaltungs-Backlog übernehmen
- Stilllegung: doppelten alten SMS-Warnkanal nach Vorabmitteilung in Q3 abschalten
```

Die Karte beendet die Neustartgewohnheit. Wöchentliche Änderungen werden zu einer geplanten Iteration innerhalb des Betriebs statt zu einer vierteljährlichen Krise. Langsame Entscheidungen behalten ihren Absicherungspfad. Phasenverantwortung überlebt Lieferantenwechsel, weil der Datensatz und nicht das persönliche Gedächtnis die Angebotshistorie trägt.

| Lebenszyklusphase | Typische Entscheidung | Benötigte Belege |
|---|---|---|
| Entdecken und gestalten | Form von Problem und Lösung | Nachfrage- und Machbarkeitsbelege |
| Beschaffen und bauen | Selbst herstellen, kaufen oder Partner | Kosten, Risiko und Eignungstests |
| Überführen | Bereitstellung zur gültigen Nutzung | Bereitschafts und Rückfallplan |
| Betreiben und unterstützen | Betreiben und verbessern | Ergebnis- und Erfahrungskennzahlen |

### Doppelte Warnkanäle geordnet stilllegen

Die alte SMS-Warnung läuft noch parallel zur gemeinsamen Fahrgastplattform. Bei einem Sturm müssen Betriebsteams beide Datenströme aktualisieren, Lieferanten stellen zwei Wartungsrechnungen, und Fahrgäste sehen widersprüchliche Ankunftszeiten. Eine Stilllegung verlangt vorher eine Migrationsprüfung, eine Ankündigung an die Fahrgäste, Archivierung von Compliance-Protokollen und das Ende der Lieferantenlizenz. Danach wird geprüft, ob Berichte oder andere Kanäle noch auf den alten Endpunkt zeigen. So bleibt kein verwaister Dienst zurück.

### Ähnliche Prüfungsoptionen zu itil-3.1 unterscheiden

- Verorten Sie die Angebotsphase, bevor Sie beurteilen, welche Entscheidung oder Kennzahl passt.
- Stimmen Sie die Iterationsgeschwindigkeit auf Rückmeldungshäufigkeit und Umkehrkosten ab.
- Halten Sie Verantwortung und Stilllegungskriterien über alle Phasen hinweg befestigt.
- Lehnen Sie Beschreibungen des Lebenszyklus in Szenariooptionen ab, die nur einen Durchlauf kennen.

### Governance über alle fünf Lebenszyklusphasen hinweg

Die verantwortliche Person für den Fahrgastinformationsservice führt eine gemeinsame Karte für jeden aktiven Datenstrom und Lieferanten. Wöchentliche Fahrplandaten laufen durch automatisierte Schema- und Rückfallprüfungen, dann durch Überführung in den Livebetrieb. Größere Änderungen an Barrierefreiheit oder Lieferantenverträgen durchlaufen Entdecken und Gestalten sowie ein vollständiges Bereitschaftstor. Supportthemen und verpasste Warnungen werden alle zwei Wochen in den Gestaltungs-Backlog aufgenommen. Der doppelte SMS-Warnkanal wird erst im dritten Quartal abgeschaltet, nachdem Fahrgäste vorab informiert wurden.

Im Quartalsreview prüft der Service Owner, ob die wöchentlichen Releases ohne Notfall-Rollback durch die automatisierten Prüfungen kamen und ob doppelte Kanäle wirklich abgeschaltet wurden. Ein Kanal, der weiterläuft, bindet Lieferantenbudget und kann widersprüchliche Ankunftszeiten anzeigen. Die Stilllegung braucht deshalb dieselbe Disziplin wie ein Start: Migration der Fahrgäste prüfen, Abschaltung ankündigen, Compliance-Protokolle archivieren, Lizenzen beenden und nachgelagerte Berichte auf verwaiste Verweise prüfen.

### Iteration nicht mit ungesteuerter Geschwindigkeit verwechseln

Ein starres Phasenmodell ist keine Iteration: Wenn Betriebsbelege sechs Monate nach dem Start nicht in den Gestaltungs-Backlog gelangen, entstehen informelle Umgehungen an veralteten Warnformaten. Das Gegenstück ist unkontrollierte Geschwindigkeit. Wöchentliche Releases ohne Übergangsprüfung können Barrierefreiheitsfehler oder Störungen wiederholen. Umkehrbarkeit und Folgen bestimmen das Gewicht der Absicherung. Für Fahrplandaten können Schema-Prüfung und Rückfall in fünf Minuten genügen. Für gesetzlich relevante Barrierefreiheit, mehrere Lieferanten-SLAs oder Vertragsänderungen braucht es ein vollständiges Bereitschaftstor.

:::predict Vorhersage vor der Prüfung: Eine Verkehrsleitung will jede wöchentliche Fahrplandatenaktualisierung durch dasselbe achtwöchige Governance-Board schicken wie den Austausch eines Ticketing-Lieferanten im Millionenbereich. Welches Lebenszyklusprinzip wird verletzt?
**Das Iterationstempo muss zu Risiko und Umkehrbarkeit passen.** Wöchentliche Fahrplandatenänderungen sind häufig und schnell rückgängig zu machen. Sie gehören in eine schnelle, standardisierte Schleife. Eine mehrwöchige Prüfung ist für folgenreiche, schwer umkehrbare Änderungen wie Barrierefreiheitsvorgaben oder Lieferantenverträge angemessen.
:::

:::warning Häufige Irrtümer zum Produkt- und Servicelebenszyklus
- Den Lebenszyklus als einmalige Wasserfallfolge behandeln: Betriebserkenntnisse fließen zurück in Entdecken, Gestalten und Bauen.
- Für jede Änderung dasselbe Tempo verlangen: eine regulatorische Änderung braucht mehr Absicherung als eine umkehrbare Fahrplandatenkorrektur.
- Verantwortung mit dem Projektende auflösen: benannte Lebenszyklusverantwortung bleibt nach dem Go-live bestehen.
- Stilllegung auslassen: doppelte Warnkanäle verursachen Kosten und verwirren Fahrgäste.
:::

:::exam-lens ITIL Foundation (Version 5), Prüfpunkte zum Lernziel itil-3.1
- Ordnen Sie die Entscheidung der passenden Phase zu: Entdecken, Gestalten, Beschaffen/Bauen, Überführen, Betreiben/Bereitstellen/Unterstützen oder Verbessern/Stilllegen.
- Lebenszyklusphasen wiederholen sich anhand von Betriebsrückmeldungen. Das Tempo richtet sich nach Risiko, Rückmeldegeschwindigkeit und Umkehrkosten.
- Lebenszyklusverantwortung und Kriterien zur geordneten Stilllegung bleiben auch nach Projektabschluss beim Angebot.
:::
