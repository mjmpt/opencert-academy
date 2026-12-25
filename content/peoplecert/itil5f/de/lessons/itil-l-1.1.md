---
id: itil-l-1.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.1]
lang: de
title: "Konzepte des Produkt- und Servicemanagements"
summary: "Definieren Sie Produkt, Service sowie Produkt- und Servicemanagement in klaren operativen Begriffen."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Digital product and service management concepts", "value creation"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["A shared understanding of how value is defined and delivered", "Measurable performance and informed decision-making"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Fall für das Executive Governance Review
Die Leitung des Service Desk eröffnet ein Quartalsreview, nachdem drei Abteilungen dieselbe Entgeltabrechnungsplattform unterschiedlich beschrieben haben. Engineering nennt sie ein Produkt, weil dort Code entwickelt und veröffentlicht wird. Support nennt sie einen Service, weil Mitarbeitende an jedem Zahltag auf sie angewiesen sind. Finance fragt, warum Softwarelizenzen in einem Budget stehen, Bereitschaftsschichten hingegen in einem anderen. Ihr Ziel ist ein gemeinsames operatives Vokabular, das verbindet, was gebaut wird, welchen Wert Konsumenten erleben und wer Lebenszyklusentscheidungen von der Entstehung bis zur Stilllegung verantwortet.
:::

## Produkt, Service, Ergebnis und Ressourcen sauber trennen

In ITIL Foundation (Version 5) stützt sich das Management digitaler Produkte und Services auf ein gemeinsames Verständnis darüber, wie Wert teamübergreifend definiert und bereitgestellt wird:

- **Produkt**: ein greifbares oder digitales Angebot, das eine Organisation bereitstellt, etwa eine Entgeltabrechnungssoftware, ein verwalteter Cloud-Mandant oder ein Firmenlaptop. Ein Produkt ist eine Konfiguration von Ressourcen, die erstellt oder beschafft wurde, um sie Konsumenten anzubieten. Allein für sich liegt ein unkonfiguriertes Softwarepaket oder ein nicht provisioniertes Cloud-Konto brach, ohne im Alltag Geschäftsergebnisse zu liefern.
- **Service**: ein Mittel zur Wertlieferung für Konsumenten, indem angestrebte Ergebnisse ermöglicht werden, ohne dass die Konsumenten alle zugrunde liegenden Betriebskosten und Risiken selbst tragen oder steuern müssen (zum Beispiel Unterstützung beim Abrechnungslauf, Zugriffsverwaltung, Hosting-Betrieb und Störungswiederherstellung). Der Konsument verlässt sich auf den Service, damit sich Abrechnungsfachleute auf korrekte Gehälter und gesetzliche Regeln konzentrieren können statt auf Datenbank-Patches oder Server-Failover.
- **Ergebnis (Outcome)**: das greifbare Resultat, das für den Konsumenten tatsächlich zählt (Mitarbeitende am Zahltag korrekt bezahlt, Steuererklärungen fehlerfrei übermittelt und Prüfungsnachweise auf Anfrage abrufbar). Ergebnisse liegen bei den Geschäftszielen des Konsumenten, während technische Verfügbarkeit oder bereitgestellte Funktionen vom Anbieter erzeugte **Outputs** sind.
- **Ressourcen**: begrenzte Einsatzmittel, die während des Managements verbraucht oder genutzt werden, darunter Personal, Budget, Räume, Lieferanten, Technologie und verlässliche Informationen. Jede Änderung, Supportschicht und Lizenzverlängerung greift auf diesen begrenzten Bestand zu; Kapazitäts- und Finanzierungsgrenzen müssen Lebenszyklusentscheidungen daher vom ersten Tag an prägen.

Viele reale Angebote verbinden Güter und Services. Ein Laptop ist ein physisches Gut, während Image-Bereitstellung, Sicherheits-Patches, Garantieaustausch und Helpdesk-Unterstützung die begleitenden Services sind, die Beschäftigte arbeitsfähig halten. Ebenso kombiniert die Entgeltplattform ein Softwareprodukt (Berechnungsmodul, Steuertabellen, Berichtsmasken) mit fortlaufenden Services (Freigabetests, Identitätsprovisionierung, Überwachung des Abrechnungslaufs und Notfallwiederherstellung). Wer trennt, was gebaut wird, von dem, was es nutzbar hält, verhindert, dass Engineering und Support aneinander vorbeireden.

| Governance-Ebene | Beispiel Entgeltplattform | Zentrale Managementfrage |
|---|---|---|
| Produkt | Abrechnungsanwendung, Berichtsmodul, Hosting-Mandant | Welche genaue Konfiguration wurde gebaut oder gekauft? |
| Service | Abrechnungs-Support, Zugriffsverwaltung, Incident-Wiederherstellung | Welche laufende Fähigkeit schützt den Konsumenten in jedem Zyklus? |
| Ergebnis | Belegschaft pünktlich und korrekt bezahlt | Welcher Wert bricht weg, wenn dies fehlschlägt? |
| Ressource | Spezialisierte Engineering-Stunden, Lieferantengebühren, HR-Datenqualität | Welche knappen Inputs begrenzen die Leistung und verursachen Kosten? |

### Bauentscheidungen, Betriebskosten und Konsumentenrisiko verknüpfen

Bewertet Engineering eine Abrechnungsfunktion ausschließlich als Produkt-Release, wird versteckter Supportaufwand leicht übersehen. Angenommen, Engineering liefert eine neue Steuerexport-Maske ohne automatische Eingabeprüfung oder verständliche Fehlermeldungen aus. Die Freigabeliste wirkt grün, weil der Code kompiliert und Unit-Tests besteht. Doch bei jedem monatlichen Lauf stoßen Sachbearbeitende auf kryptische Exportabbrüche, öffnen 40 dringende Tickets und verbringen 30 Arbeitsstunden damit, CSV-Dateien von Hand abzugleichen. Diese 30 Stunden und verzögerte Meldungen gehören zu den realen Kosten und Risiken des Angebots.

Werden Lizenzen und Support gemeinsam unter einer Lebenszyklussicht finanziert, müssen Teams Entwicklungsabkürzungen gegen laufenden Betriebsaufwand abwägen. Zwei zusätzliche Tage für Eingabevalidierung und Betriebshandbücher während der Erstellung können über die nächsten drei Jahre hunderte Supportstunden einsparen. Umgekehrt ignoriert das Festhalten an einem veralteten Eigenbaumodul nur wegen bereits bezahlter Lizenz die steigenden Engineering-Stunden, Compliance-Risiken und die Überlastung der Belegschaft bei jedem Abrechnungslauf.

## Ganzheitliches Lebenszyklusmanagement und messbare Wertschöpfung

Produkt- und Servicemanagement umspannt den gesamten Lebenszyklus: entscheiden, was gebaut oder beschafft wird, entwerfen und überführen, im Live-Betrieb unterstützen und betreiben, Leistung messen, fortlaufend verbessern und bei sinkendem Wert geordnet stilllegen oder ersetzen. Den Launch-Tag als Ziellinie zu behandeln lässt ein Angebot ohne klare Mittel für Upgrades, Sicherheitskonformität oder spätere Außerbetriebnahme zurück.

Um den gesamten Lebenszyklus sauber zu steuern, beantwortet jede Phase vor dem Weitergehen eine konkrete Managementfrage:
1. **Konzept und Finanzierung**: Welches Konsumentenergebnis rechtfertigt hier knappe Fachkräfte und Mittel, und welche Alternativen wurden verworfen?
2. **Design sowie Erstellung oder Beschaffung**: Umfasst der Entwurf neben Fachfunktionen auch Operabilität (Monitoring, Zugriffskontrolle, Backups, Betriebshandbücher)?
3. **Transition und Live-Betrieb**: Sind Supportteams geschult, Datenflüsse geprüft und Eskalationsschwellen aktiv, bevor Konsumenten auf das Angebot angewiesen sind?
4. **Messung und fortlaufende Verbesserung**: Bestätigen Ergebnispünktlichkeit, Kosten je Abrechnungslauf, Betriebsrisiko und Nutzererlebnis, dass der Wert stabil bleibt?
5. **Stilllegung oder Ablösung**: Wenn Wartungslast, Lieferantenrisiko oder Regulierungslücken den Nutzen übersteigen, wie werden historische Entgeltdaten archiviert und Nutzende sauber migriert?

```oca-walkthrough
{
  "id": "itil-l-1-1-lifecycle",
  "mode": "flow",
  "platform": "ITIL (Version 5) Value Lifecycle",
  "title": "Wie Produkt- und Servicemanagement Bauentscheidungen mit laufendem Wert verbindet",
  "caption": "Wertschöpfung verlangt messbare Ergebnisse und klare Verantwortung vom Konzept bis zur Stilllegung, nicht nur beim Start.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    { "id": "plan", "role": "Entscheiden", "label": "Umfang & Ressourcen" },
    { "id": "build", "role": "Erstellen", "label": "Produkt-Release" },
    { "id": "run", "role": "Betreiben", "label": "Serviceerbringung" },
    { "id": "eval", "role": "Steuern", "label": "Messen & Stilllegen" }
  ],
  "edges": [
    { "from": "plan", "to": "build", "label": "Budget & Owner" },
    { "from": "build", "to": "run", "label": "Transition" },
    { "from": "run", "to": "eval", "label": "Ergebnismetriken" }
  ],
  "steps": [
    {
      "label": "1. Ergebnis, Owner und knappe Ressourcen vorab benennen",
      "note": "Dokumentieren Sie Personal, Lieferantenkosten und Zielergebnisse vor Baubeginn, damit Pläne keine unbegrenzte Arbeitszeit voraussetzen.",
      "activeNodes": ["plan"],
      "states": { "plan": "Owner & Budget fixiert" },
      "badge": "Verhindert unfinanzierte Supportübergaben"
    },
    {
      "label": "2. Produkt liefern und in den Live-Service überführen",
      "note": "Ein billiger Bau ohne Monitoring oder Runbooks verursacht nach dem Launch jahrelange hohe Supportkosten.",
      "activeNodes": ["build", "run"],
      "activeEdge": "build->run",
      "states": { "build": "App veröffentlicht", "run": "Support aktiv" },
      "badge": "Ein Produkt entfaltet Wert nur als Teil des laufenden Service"
    },
    {
      "label": "3. Ergebnisse messen und über Fortführung, Verbesserung oder Stilllegung entscheiden",
      "note": "Nutzen Sie messbare Leistung (Kosten, Risiko, Nutzererlebnis, Ergebnis), um das Angebot über die gesamte Lebensdauer zu steuern.",
      "activeNodes": ["run", "eval"],
      "activeEdge": "run->eval",
      "states": { "eval": "Quartalsreview" },
      "badge": "Wert zeigt sich durch Ergebnisse, nicht durch Startapplaus oder Nutzungsmenge"
    }
  ]
}
```

## Interaktives Entscheidungsszenario: das Entgelt-Review steuern

Durchlaufen Sie unten das vierteljährliche Governance-Meeting. Wählen Sie die Managementmaßnahme, die Produkt, Service, Ressourcen und Lebenszyklusverantwortung am besten aufeinander abstimmt.

```oca-lab
{
  "id": "itil-l-1-1-branch",
  "type": "branch",
  "title": "Eigentümersplit zwischen Entgeltprodukt und Entgeltservice auflösen",
  "prompt": "Treffen Sie zwei aufeinanderfolgende Governance-Entscheidungen für messbaren Wert und klare Lebenszyklusverantwortung.",
  "trademark": "Illustrative management scenario. ITIL is a registered trademark of PeopleCert.",
  "start": "n1",
  "nodes": {
    "n1": {
      "prompt": "Schritt 1: Engineering argumentiert, da die Entgelt-App pünktlich mit null Release-Fehlern gestartet sei, sei der eigene Managementauftrag erledigt. Der Support meldet jedoch 40 dringende Tickets bei jedem Lauf. Was sollte der Service-Desk-Leiter vorschlagen?",
      "choices": [
        {
          "label": "Einen gemeinsamen Service-Datensatz definieren, der Produkt-Releases, laufenden Support, knappe Ressourcen und das Zahltagsergebnis unter einem benannten Owner verbindet",
          "outcome": "Starke Lebenszyklus-Governance",
          "verdict": "best",
          "explain": "Produkt- und Servicemanagement umfasst Entwicklung, Betrieb, Verbesserung und Stilllegung gemeinsam. Releases an laufende Supportkosten und Konsumentenergebnisse zu binden beendet die Trennung zwischen Build und Run.",
          "next": "n2"
        },
        {
          "label": "Ein separates Budget-Silo genehmigen, sodass Engineering Startmetriken und Support Ticketzahlen unabhängig verfolgt",
          "outcome": "Verstärkt organisatorische Silos",
          "verdict": "avoid",
          "explain": "Baumetriken von Betriebsergebnissen zu trennen verschleiert die wahren Kosten billiger Launches, die hohen laufenden Support erzeugen."
        }
      ]
    },
    "n2": {
      "prompt": "Schritt 2: Sechs Monate später sind die Anmeldezahlen hoch, weil sich jede Person für Gehaltsabrechnungen einloggen muss, doch manuelle Workarounds kosten 30 Stunden monatlich und gefährden gesetzliche Meldungen. Finance fragt, ob die Plattform starken Wert liefert. Wie sollte der Owner antworten?",
      "choices": [
        {
          "label": "Berichten, dass hohe Login-Zahlen hohen Wert beweisen, und Änderungen auf nächstes Jahr verschieben",
          "outcome": "Verwechselt Pflichtnutzung mit Wert",
          "verdict": "avoid",
          "explain": "Beliebtheit oder erzwungene Nutzung beweist keinen Wert. Steigende Betriebskosten, manuelle Mehrarbeit und Compliance-Risiko zeigen sinkenden Wert."
        },
        {
          "label": "Messbare Nachweise zu Ergebnis, Kosten, Risiko und Personalstunden vorlegen, um eine Verbesserungs- oder Ablöseentscheidung auszulösen",
          "outcome": "Evidenzbasierte Lebenszyklusentscheidung",
          "verdict": "best",
          "explain": "ITIL Version 5 betont messbare Leistung und fundierte Entscheidungen über Kosten, Risiko, Erlebnis und Nachhaltigkeit zur Steuerung von Fortführung, Verbesserung oder Stilllegung."
        }
      ]
    }
  }
}
```

## Einen gemeinsamen Management-Datensatz strukturieren

Um Engineering, Support und Finance auf ein Angebot auszurichten, führen Sie einen knappen, prüfbaren Datensatz statt einer aufgeblähten Präsentation:

```text
Angebot: Lohnabrechnungsplattform
Produkt: Abrechnungsanwendung, Berichtsmodul, Hosting-Mandant
Service: Support für Abrechnungsläufe, Zugriffsverwaltung, Störungsbehebung
Ergebnis: Beschäftigte erhalten am Zahltag korrekte Gehälter
Ressourcen: 0,5 FTE Support-Rotation, Lieferantenlizenz, Qualität der HR-Daten
Entscheidungsverantwortung: Payroll Service Owner
Nächster Lebenszyklus-Review: Quartalsende
```

Dieser zentrale Datensatz erlaubt es Finance, Lizenz- und Personaleinsatz gemeinsam zu verfolgen, zeigt dem Support klar, welches Ergebnis seine Bereitschaft schützt, und benennt, wer über Korrekturinvestitionen oder die Ablösung entscheidet, wenn Risiken den Wert übersteigen.

### Das Quartalsreview mit prüfbaren Nachweisen durchführen

Im Quartalsreview prüft der Service Owner den gemeinsamen Datensatz anhand von vier konkreten Nachweisen statt auf bloßes Bauchgefühl zu vertrauen:

1. **Ergebnisprüfung**: Prüfen Sie, ob alle geplanten Läufe am Zahltag exakt abgeschlossen wurden und gesetzliche Meldungen ohne manuelle Notkorrekturen fristgerecht erfolgten.
2. **Ressourcen- und Kostenabgleich**: Addieren Sie Lizenzgebühren, Cloud-Hosting, 0,5 FTE Supportbereitschaft sowie die monatlich 30 Stunden manueller Sachbearbeiter-Abgleiche zu den realen Kosten pro Lauf.
3. **Risiko- und Resilienzinspektion**: Prüfen Sie Beinahe-Vorfälle, ungepatchte Abhängigkeiten und Wissensmonopole in der Bereitschaftsrotation.
4. **Erlebnis- und Workaround-Check**: Befragen Sie Sachbearbeitende direkt, um Schatten-Tabellen oder wiederkehrende Beschwerden aufzudecken, die Verfügbarkeitsgrafiken verbergen.

Bleiben manuelle Workarounds zwei Quartale in Folge über dem Schwellenwert oder steigt das Compliance-Risiko, nutzt der Service Owner diese Belege, um gezielte Automatisierung zu finanzieren oder einen geordneten Plattformwechsel zu terminieren, inklusive Budgetwirkung und nächstem Review-Datum im gemeinsamen Datensatz.

### Ähnliche Prüfungsoptionen zu itil-1.1 unterscheiden

Prüfungsszenarien zu diesem Lernziel testen oft, ob Sie **Outputs** von **Outcomes** und **einmalige Launch-Projekte** von **vollständigem Lebenszyklusmanagement** trennen. Prüfen Sie zwei konstruktiv klingende Optionen anhand von drei Filtern:
- Konzentriert sich eine Option auf termingerechten Codeabschluss, während die andere Bauentscheidungen an Supportkapazität und Zahltagsergebnis knüpft, wählen Sie die Lebenszyklus-Option.
- Nimmt eine Option Login-Zahlen, Feature-Tempo oder 99,95 % Serververfügbarkeit als Wertbeweis, während die andere konsumentenseitige Ergebnisse gegen Kosten, Risiko und Erlebnis abwägt, wählen Sie die Option für messbaren Wert.
- Behandelt eine Option interne Engineering-Stunden als kostenlos, weil Gehälter ohnehin gezahlt werden, während die andere Mitarbeiterzeit als knappe Ressource zählt, wählen Sie die ressourcenbewusste Option.

:::predict Vorher einschätzen: Eine Anwendung erreicht 99,95 % Verfügbarkeit und 10.000 tägliche Logins, erfordert aber ständige manuelle Workarounds zur Vermeidung von Abrechnungsfehlern. Beweist die hohe Verfügbarkeit starken Servicewert?
Nein. Verfügbarkeit misst einen technischen Produkt-Output, und Anmeldehäufigkeit kann schlicht Pflichtnutzung widerspiegeln. Wert hängt davon ab, ob Konsumenten das angestrebte Ergebnis zu vertretbaren Kosten, Risiken und Erlebnissen erreichen.
:::

:::warning Typische Audit- und Prüfungsfehler in der Service-Governance
- **Produkt mit Service gleichsetzen**: Eine fehlerfreie Software kann als Service scheitern, wenn Support, Zugriffsverwaltung oder Wiederherstellung versagen.
- **Verantwortung beim Go-Live beenden**: Lebenszyklusmanagement läuft durch Betrieb, Verbesserung und spätere Stilllegung weiter.
- **Knappe Ressourcen weglassen**: Pläne ohne Personalkapazität, Lieferantengebühren oder Datenqualität brechen unter Last zusammen.
- **Nutzungsvolumen mit Wert verwechseln**: Gefangene Nutzende erzeugen hohen Traffic selbst bei teuren, fehleranfälligen Angeboten.
- **Entscheidungsverantwortung vage in Gremien streuen**: Zusammenarbeit ist wertvoll, doch eine benannte Person muss für Fortführen, Ändern oder Stilllegen geradestehen.
:::

:::exam-lens Entscheidungskriterien für Lernziel itil-1.1 in ITIL Foundation (Version 5)
- Ordnen Sie Beispiele vor der Antwortwahl sauber in Produkt, Service, Ergebnis und Ressource ein.
- Bevorzugen Sie Antworten mit durchgängigem Lebenszyklusmanagement (Konzept bis Stilllegung) statt einmaliger Startmeilensteine.
- Erkennen Sie, dass fundierte Entscheidungen auf messbarer Leistung bei Ergebnis, Kosten, Risiko und Erlebnis beruhen, nicht auf Popularität.
- Wählen Sie Optionen, die explizit begrenzte Ressourcen und benannte Entscheidungsverantwortung berücksichtigen.
:::
