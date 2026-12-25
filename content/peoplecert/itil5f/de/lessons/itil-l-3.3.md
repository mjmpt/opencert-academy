---
id: itil-l-3.3
exam: itil5f
lang: de
title: "Aktivitäten zu Beschaffung und Bau"
summary: "Erklären Sie die Beschaffung und den Bau von Angeboten, einschließlich der Entscheidungen für Eigenbau, Kauf und Partner."
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.3]
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support", "management practices", "official practice guides support consistent"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Entscheidung zum Austausch der Routenplanungssoftware
Ein regionales Logistikunternehmen muss veraltete Routenplanungssoftware in zwölf Depots ersetzen. Die Finanzabteilung vergleicht drei Angebote: eine Standard-SaaS-Lösung mit den niedrigsten Lizenzkosten im ersten Jahr, eine vollständige Eigenentwicklung und eine Plattform eines regionalen Partners, die für drei spezialisierte Kühlketten-Depots angepasst wird. Bei Beschaffung und Bau zählen Gesamtkosten über den Lebenszyklus, Integration, Schulung, Support, Ausstiegsklauseln und Betriebsfähigkeit vor der Überführung.
:::

## Eigenbau, Kauf und Partner nach Lebenszykluswert vergleichen

### Beschaffen oder bauen ist eine Wertentscheidung

Die Aktivitäten Beschaffung und Bau (acquire and build) schaffen oder beschaffen die Angebotselemente, die für das Ergebnis nötig sind: Software, Geräte, Lieferantenservices, Konfiguration, Daten und Dokumentation. Die Entscheidung vergleicht Passung zum Ergebnis, Gesamtkosten über die Nutzungsdauer, Zeit bis zum Wert, Risiko, benötigte Fähigkeiten und Fähigkeit zum späteren Ausstieg oder Wechsel. Der Lizenzpreis allein führt in die Irre, weil Support, Integration, Schulung und Ersatzkosten oft dominieren. Prüfungsszenarien verbergen diese Kosten vor den Augen der sorgfältigen Leserin beziehungsweise des sorgfältigen Lesers.

Lesen Sie jede Erwähnung von Kosten als Teil der Entscheidung. Schulung, Integration und Ausstiegsbedingungen gehören neben den Angebotspreis in die Vergleichstabelle. Eine SaaS-Lizenz, die im ersten Jahr 40 Prozent günstiger aussieht, kann bis zum dritten Jahr zur teuersten Wahl werden, sobald Schnittstellen, Schulung in den Depots, Anbietergebühren für Änderungen und Ausstiegsstrafen eingerechnet sind. Bei einem Eigenbau muss die Firma zudem dauerhaft über Entwicklungs-, Sicherheitspatch- und 24/7-Supportkompetenz verfügen. Fehlt diese Bereitschaft, ist die scheinbar genaue Eigenlösung ein nicht tragfähiges Betriebsrisiko.

### Konfiguration schützt die Standardpassung

Beim Kauf eines Standardprodukts passt Konfiguration Einstellungen, Arbeitsabläufe und Daten an lokale Bedürfnisse an, ohne den Kern neu zu schreiben. Übermäßige Anpassung kann Upgrade Pfade und den Wert des Lieferantensupports zerstören. Der Gestaltungsdatensatz sollte nennen, welche lokalen Regeln wirklich zählen, welche Gewohnheiten sich ändern können und wo das Produkt standard bleiben muss. Diese Disziplin hält Beschaffungsentscheidungen über die Flotte hinweg wirtschaftlich.

Bevorzugen Sie Konfiguration für lokale Abweichungen, sofern keine gesetzliche oder ergebniskritische Regel tiefere Änderungen verlangt. Optionen, die alles anpassen, zeigen in der Regel Kosten- und Supportrisiken an.

### Bauergebnisse müssen die Bereitschaft für die Überführung beweisen

Bauarbeit erzeugt mehr als einen konfigurierten Service. Sie erzeugt Testbelege, Monitoring hooks, Verfahren für Bereitstellung und Rückfall sowie Betriebsdokumentation, auf die sich die Überführung stützen wird. Wenn Bauteams diese Artefakte als Papierkram behandeln, erbt die Überführung ein unbewährtes Angebot und entdeckt Lücken im Livebetrieb. Die Aktivitäten Beschaffung und Bau tragen daher ausdrückliche Austrittskriterien, die mit der Überführung geteilt werden, sodass Bereitschaft durch Artefakte nachgewiesen wird statt in einer Besprechung behauptet zu werden.

Beurteilen Sie die Vollständigkeit des Baus an Artefakten der Überführung: getesteter Rückfall, Dashboards, Runbooks und Supportbereitschaft und nicht nur Featurechecklisten.

### Bauarbeit braucht Betriebsfähigkeit von Anfang an

Bauen umfasst Programmierung, Konfiguration, Testen, Dokumentation, Schulungsmaterial und Betriebsbereitschaft. Betriebsfähigkeit (operability) bedeutet, dass Monitoring, Supportverfahren, Zugangskontrolle, Sicherung und bekannte Fehlerbehandlung vor der Überführung existieren. Ein Bau, der nicht unterstützt werden kann, wird zu einem Vorfallsgenerator mit einem Einführungsdatum. Lebenszyklusdenken beurteilt Bauergebnisse daher an der Betriebslast, die sie erzeugen, und nicht nur an der Vollständigkeit der Features.

Fragen Sie, was das Supportteam bei der Übergabe erhält. Runbooks, Kennzahlen und geschulte Mitarbeitende sind Lieferergebnisse des Baus und keine nachträglichen Gedanken der Überführung.


## Interaktives Entscheidungslabor: Routenplanung beschaffen und bauen

```oca-lab
{
  "id": "itil-l-3-3-acquire-branch",
  "type": "branch",
  "title": "Entscheidung über Eigenbau, Kauf oder Partner für die Routenplanung steuern",
  "prompt": "Treffen Sie zwei aufeinanderfolgende Beschaffungs- und Bauentscheidungen, die Gesamtnutzen und Betriebsbereitschaft schützen.",
  "trademark": "Illustrative governance exercise. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "start": "a1",
  "nodes": {
    "a1": {
      "prompt": "Schritt 1: Die Standard-SaaS-Lösung hat die niedrigste Lizenzgebühr im ersten Jahr. Depotleitungen fordern jedoch, 14 Kernmodule des Anbieters umzuschreiben, damit jede Eigenheit ihrer alten Tabellen erhalten bleibt. Was sollte der Service Owner empfehlen?",
      "choices": [
        {
          "label": "Gesamtkosten über den Lebenszyklus für Integration, Schulung, Support und Ausstieg vergleichen, das Standardprodukt nur für echte gesetzliche oder ergebnisrelevante Regeln konfigurieren und vor dem Flottenstart ein Depot pilotieren",
          "outcome": "Schützt Standardpassung und Lebenszykluswert",
          "verdict": "best",
          "explain": "Konfiguration erhält Lieferantensupport und künftige Upgrades und hält die Lebenszykluskosten nachvollziehbar. Ein Pilot in nur einem Depot deckt Lücken in der Betriebsanpassung auf, bevor Verpflichtungen für mehrere Depots eingegangen werden.",
          "next": "a2"
        },
        {
          "label": "Sofort die günstigste SaaS-Lizenz für das erste Jahr unterzeichnen und den Anbieter für tiefe Anpassungen aller 14 alten Depotabläufe zusätzlich bezahlen",
          "outcome": "Zerstört Upgradepfad und verschleiert Lebenszykluskosten",
          "verdict": "avoid",
          "explain": "Tiefe Änderungen an einem Standardprodukt behindern künftige Upgrades, erhöhen laufende Supportkosten und beseitigen den Kostenvorteil des Standardkaufs."
        }
      ]
    },
    "a2": {
      "prompt": "Schritt 2: Alle Funktionen zur Routenoptimierung sind zwei Wochen früher fertig. Monitoring-Alarme, Support-Runbooks der Depots und Rückfallverfahren wurden jedoch noch nicht erstellt oder geprüft. Die Entwicklung will bereits nächsten Montag direkt in die Überführung starten. Wie entscheiden Sie?",
      "choices": [
        {
          "label": "Die Überführung sofort genehmigen, weil alle Funktionen Unit-Tests bestanden haben und der Support Runbooks nach dem Go-live schreiben kann",
          "outcome": "Übergibt einen nicht betriebsfähigen Service",
          "verdict": "avoid",
          "explain": "Ein funktionsvollständiger Bau ohne Monitoring, Runbooks, Zugriffskontrollen und getesteten Rückfall macht den Starttag zur Quelle neuer Vorfälle."
        },
        {
          "label": "Das Austrittstor geschlossen halten, bis neben den Funktionen auch Betriebsartefakte geprüft sind: Monitoring-Dashboards, getesteter Rückfall, Support-Runbooks und geschulte Übergabe an den Service Desk",
          "outcome": "Verankert Betriebsfähigkeit im Bau",
          "verdict": "best",
          "explain": "Zu den Ergebnissen von Beschaffung und Bau gehören von Beginn an Betriebsfähigkeit und Überführungsbereitschaft, nicht nur funktionierender Code oder konfigurierte Masken."
        }
      ]
    }
  }
}
```

## Arbeitsblatt für den Beschaffungs- und Bau-Review

Vergleichen Sie die drei Routenplanungsoptionen mit einem Entscheidungsdatensatz, dem sowohl Finanzabteilung als auch Betrieb vertrauen.

1. Bewerten Sie jede Option anhand der Ergebnisregeln, einschließlich Depotunterschieden und gesetzlicher Fahrgrenzen.
2. Summieren Sie die Kosten über die erwartete Dauer: Lizenz oder Bau, Integration, Schulung, Support und Ausstieg.
3. Prüfen Sie die Anpassungstiefe gegen die Folgen für Upgrade und Support beim Standardprodukt.
4. Bewerten Sie die intern und von Partnern benötigten Fähigkeiten, mit bepreisten Handlungen zu Einstellung oder Schulung.
5. Testen Sie die führende Option in einem Depot pilotartig und messen Sie Ergebnis, Erfahrung und Supportlast.
6. Unterschreiben Sie erst, nachdem Überführungsbereitschaft, Betriebsfähigkeit und Ausstiegsbedingungen in demselben Datensatz stehen.

```text
Austrittsprotokoll Beschaffung und Bau (Routenplanungsplattform):
- Beschaffungsmix: Standard-SaaS für 9 Depots konfiguriert, Partnermodul für Kühlkette in 3 Depots
- Lebenszykluskosten: 3-Jahres-TCO mit Lizenz, API-Integration, Schulung und Datenausstieg berechnet
- Anpassung: 12 von 14 alten Tabellenregeln verworfen, 2 gesetzliche Kühlkettenregeln konfiguriert
- Betriebsfähigkeit: Alarmgrenzen, getesteter Rückfall unter 15 Minuten und Depot-Runbooks im Pilot verifiziert
- Torregel: Rollout in mehreren Depots erst nach 14-tägigem Pilot mit bestandenen Betriebs- und Dispositions-SLAs
```

Der Datensatz ersetzt Preissuche durch Lebenszyklusurteil. Die günstigste Lizenz kann verlieren, sobald Integrations und Ausstiegskosten eintreten. Die Partneroption erhält eine faire Anhörung, weil Anpassungstiefe und Supportbedingungen ausdrücklich sind. Der Betrieb vertraut den Pilotbelegen mehr als den Vorführungen der Anbieter.

| Wahl | Stärke | Zu bepreisender versteckter Preis |
|---|---|---|
| Standard beschaffen | Geschwindigkeit und Lieferantensupport | Passungslücken und Ausstiegsbedingungen |
| Eigenbau erstellen | Genaue Regelpassung | Fähigkeiten, Support, langfristige Pflege |
| Partneranpassung | Lokale Expertise | Abhängigkeit und Änderungsrechte |

### Den Ein-Depot-Pilot als Austrittstor verwenden

Ein Pilot zeigt, ob die Routenplattform im Depotalltag funktioniert. Der Service Owner prüft GPS-Telemetriealarme, Kühlkettenausnahmen und Dispositions-SLAs, bevor elf weitere Depots gebunden werden. Die drei Kühlkettenstandorte brauchen klare Zuständigkeiten für Temperaturregeln und gemeinsame Störungsanalyse. Wenn ein Alarm zwischen SaaS-Kern und Partnermodul verloren geht, muss der Lieferant innerhalb vereinbarter Zeit reagieren. Ein bestandener Funktionscheck allein ersetzt diese Probe nicht.

### Ähnliche Prüfungsoptionen zu itil-3.3 unterscheiden

- Vergleichen Sie Optionen für Eigenbau, Kauf und Partner nach Passung, Gesamtkosten, Risiko, Geschwindigkeit und Ausstieg.
- Bepreisen Sie Integration, Schulung, Support und Ausstieg neben dem Angebotspreis.
- Schützen Sie den Wert von Standardprodukten durch Konfigurationsdisziplin.
- Verlangen Sie Belege für Betriebsfähigkeit vor der Genehmigung der Überführung.

### Betriebsfähigkeit ist ein verbindliches Bau-Ergebnis

Ob Kauf, Eigenbau oder Partnerschaft: Der Bau ist nicht abgeschlossen, sobald der Code kompiliert. Vor der Überführung müssen gemeinsam sichtbare Dashboards Fehlermeldungen aus Fahrplandaten und Disposition auslösen. Bereitstellung und Rückfall werden in der Testumgebung geübt, damit eine fehlerhafte Routentabelle in Minuten zurückgenommen werden kann. Rollenbasierte Zugriffe, eine nachgewiesene Wiederherstellung aus Sicherungen und Runbooks für bekannte Fehler gehören ebenso dazu wie die Schulung der Service-Desk-Mitarbeitenden und Depotkoordination vor dem ersten Live-Pilot.

### Partnerabhängigkeiten und Ausstieg vor Vertragsabschluss klären

Für die drei Kühlketten-Depots muss der Vertrag festlegen, welche Temperaturregeln der Partner konfigurieren darf und wer Erweiterungen bei Änderungen an der Basis-API pflegt. Anbieter und Logistikunternehmen stimmen Reaktionszeiten und gemeinsame Fehleranalyse ab, wenn eine Temperaturwarnung zwischen SaaS-Kern und Partnermodul verloren geht. Der Vertrag sichert außerdem standardisierte Exporte der Routenhistorie, dokumentierte API-Abkündigungsfristen und feste Kosten für Überführungshilfe. Damit bleibt ein Wechsel im vierten Jahr möglich.

Vor dem Ende der Bauphase simuliert das Team im Testbetrieb einen beschädigten Depotplan-Import. Ein Alarm muss innerhalb von fünf Minuten ausgelöst werden. Support muss das passende Runbook finden, Auditprotokolle müssen den Zugriff belegen und der getestete Rückfall muss die vorherige Routentabelle in weniger als 15 Minuten wiederherstellen. Eine Checkliste ersetzt diesen praktischen Nachweis nicht.

:::predict Vorhersage vor der Prüfung: Warum warnt ITIL vor umfangreichen Anpassungen eines gekauften Standardprodukts, wenn Konfiguration und eine kleine Prozessänderung dasselbe Ergebnis erreichen?
Tiefe Anpassungen zerstören Standard-Upgradepfade, erhöhen Regressionstests bei jedem Anbieter-Patch und schwächen den normalen Support. Ein zunächst günstiger Kauf kann dadurch zu dauerhaft teurer Wartung werden.
:::

:::exam-lens ITIL Foundation (Version 5), Prüfpunkte zum Lernziel itil-3.3
- Vergleichen Sie Eigenbau, Kauf und Partner nach Gesamtkosten über den Lebenszyklus, Passung, Zeit bis zum Wert, Fähigkeiten, Risiko und Ausstieg.
- Bevorzugen Sie Konfiguration gegenüber tiefen Anpassungen, damit Upgrades und Standardsupport erhalten bleiben.
- Betriebsartefakte wie Monitoring, getesteter Rückfall, Runbooks, Sicherheit und geschulter Support sind Austrittskriterien vor der Überführung.
:::
