---
id: itil-l-1.4b
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.4]
lang: de
title: "Gemeinsame Wertschöpfung in der Praxis"
summary: "Wenden Sie gemeinsame Wertschöpfung auf Servicenutzung, Feedback und gemeinsame Verbesserungsentscheidungen an."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Discover how value is co-created", "Value co-creation", "Digital product and service management concepts", "value creation"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Jährliche Krise bei der Anmeldung zu Zusatzleistungen
Jedes Jahr schnellen in der ersten Woche der Anmeldung zu Mitarbeiter-Zusatzleistungen die Fehler bei Gehaltsabzügen hoch. HR-Koordinatoren fügen veraltete Mitarbeiterlisten aus alten Tabellen ein, Führungskräfte genehmigen Tarifwechsel nach Annahmeschluss, und Beschäftigte erhalten drei unklare E-Mail-Benachrichtigungen, weshalb sie aus Sorge doppelte Anträge absenden. Der IT-Anbieter hat die Datenbankleistung zweimal optimiert, doch die Fehlerquote sank kaum. Gemeinsame Wertschöpfung in die Praxis umzusetzen bedeutet, einen gemeinsamen Betriebsrhythmus mit beobachtbaren Konsumentenpflichten, eindeutigen Bestätigungen und schnellen gemeinsamen Feedbackschleifen aufzubauen.
:::

## Konsumentenpraxis fest in den Service einbauen

Gemeinsame Wertschöpfung scheitert, wenn Konsumentenpflichten vage bleiben („bitte saubere Daten früh liefern“). Hektische Kampagnenwochen fallen stets auf verlässliche schriftliche Abläufe oder alte Routinen zurück. Erreichen Abzugsfehler in der Anmeldewoche 14 %, behandelt mehr Datenbankkapazität oder schnelleres Ticketschließen im IT-Support nur eine Seite der Beziehung. Co-Creation zu operationalisieren verlangt, **Konsumentenverantwortlichkeiten** genauso konkret, terminiert und prüfbar zu gestalten wie Service-Level des Anbieters.

Erkennen Sie in der folgenden Übersicht, wie jeder Co-Creation-Hebel ein konkretes Fehlermuster zwischen HR, Führungskräften, Belegschaft und IT schließt:

| Co-Creation-Hebel | Konkrete Anbieteraktion | Konkrete Konsumentenaktion | Verhinderter Wertverlust |
|---|---|---|---|
| **Vereinbarter Kampagnenrhythmus** | Freeze-Fenster veröffentlichen und eine taggleiche Fehleranalyse und -zuweisung sicherstellen | T-48h-Datenannahmeschluss durchsetzen und benannte HR-Vorprüfung zuweisen | Veraltete eingefügte Zeilen und späte Freigaben gefährden den Gehaltslauf |
| **Vertrauenswürdige Bestätigungen** | Genau einen eindeutigen Endstatus, Gültigkeitsdatum und Korrekturweg anzeigen | Offizielle Bestätigungsregel vor Kampagnenstart an Beschäftigte kommunizieren | Verunsicherte Beschäftigte senden Doppelmeldungen und fluten den Support |
| **Schnelle gemeinsame Feedbackschleife** | Tägliche Fehlerursachen-Aufschlüsselung mit HR teilen | Erinnerungen an Führungskräfte und Eingabevorlagen noch in derselben Woche anpassen | Getrennte Quartalsfolien, die erst Monate nach Gehaltsfehlern eintreffen |
| **Gemeinsames Ergebnis-Maß** | Gemeinsam **beim ersten Mal korrekte Anmeldungen** verfolgen (nicht nur IT-Ticketzahlen) | Datenqualitätsanteil derselben gemeinsamen Kennzahl verantworten | Lokale Optimierung, bei der IT schnell schließt, während Anmeldegenauigkeit stagniert |

### Konsumentenpflichten in das Betriebshandbuch aufnehmen

Informelle Erwartungen verdampfen unter Kampagnendruck. Vor Öffnung der Anmeldung dokumentiert der Service Owner drei explizite Konsumentenverpflichtungen direkt neben den technischen SLAs:
1. **Vorab-Validierungsgate vor Upload**: Der benannte HR-Koordinator führt 48 Stunden vor Start eine automatisierte Format- und Berechtigungsprüfung durch und klärt fehlende Personalnummern vor dem Sammelimport.
2. **Freigabefenster für Führungskräfte**: Abteilungsleitungen schließen Tarifgenehmigungen vor dem veröffentlichten Freeze-Zeitstempel ab, statt Ausnahmen nach Fristende an die Entgeltabrechnung zu mailen.
3. **Regel zur einzigen offiziellen Bestätigung**: HR-Mitteilungen weisen Beschäftigte an, sich ausschließlich auf den einzigen finalen Portalbeleg zu stützen und bei Änderungswünschen den veröffentlichten Bearbeitungsweg zu nutzen, was angstgetriebene Doppeleinreichungen beseitigt.

Verfehlt eine Seite einen Schritt, hält das Fehlerprotokoll exakt den Übergabepunkt fest (etwa verspätete Managerfreigabe versus unklaren Maskentext), damit beide Teams den Mechanismus reparieren statt nach dem Abrechnungslauf Schuld zuzuweisen.

### Verstehen, warum einseitige Technik-Fixes bei 14 % Fehlerquote stecken bleiben

Betrachten Sie, was geschieht, wenn ein Unternehmen Anmeldefehler allein innerhalb des IT-Engineerings bekämpft. Ingenieure skalieren Datenbank-Lesereplikas, verschärfen API-Timeouts und führen ein 4-Stunden-Ticket-SLA ein. Die Serverlatenz sinkt von 450 auf 120 Millisekunden. Dennoch verharrt die Fehlerquote in Woche eins bei 14 %. Warum? Schnellere Server verarbeiten veraltete Tabellen-Uploads schlicht schneller, und kürzere Ticket-SLAs belohnen Agents dafür, Doppel-Tickets als „Gelöst (Duplikat)“ zu schließen, ohne die verwirrende Bestätigungsmeldung zu beheben, die Beschäftigte dreimal auf Senden klicken ließ.

Echte Co-Creation durchbricht diese Blockade durch Abstimmung von vier Elementen über beide Bereiche hinweg:
- **Gemeinsamer Kalender und Freeze-Disziplin**: IT veröffentlicht das Batch-Annahmeschlussfenster, während HR einen benannten Koordinator 48 Stunden vorab prüfen lässt, damit fehlerhafte Zeilen gar nicht in die Abrechnungswarteschlange gelangen.
- **Eindeutiges Nutzerfeedback am Wirkungsort**: Das Portal ersetzt drei widersprüchliche E-Mails durch ein einziges zeitgestempeltes Bestätigungsbadge mit wirksamem Abrechnungszyklus und genau einem „Auswahl ändern“-Link.
- **Gemeinsame Ursachenverantwortung**: Statt IT-Fehler und HR-Datenbeschwerden getrennt zu führen, klassifizieren beide Teams jeden Defekt nach derselben Taxonomie (veraltete Quellzeile, verspätete Managerfreigabe, unklarer UI-Status oder Rechenfehler).
- **Eine gemeinsame Ergebniskennzahl**: IT Service Owner und HR-Kampagnenleitung berichten beim Wochen-Huddle gemeinsam über **beim ersten Mal korrekte Anmeldungen**, sodass keine Seite Erfolg meldet, solange Gehaltsfehler auftreten.

## Interaktives Entscheidungslabor: Co-Creation in einen Betriebsrhythmus verwandeln

Durchlaufen Sie zwei aufeinanderfolgende Governance-Entscheidungen im Anmeldereview, um wiederkehrende Fehler abzustellen und Vertrauen zurückzugewinnen.

```oca-lab
{
  "id": "itil-l-1-4b-cocreation-branch",
  "type": "branch",
  "title": "Gemeinsame Wertschöpfung während der Leistungsanmeldung operationalisieren",
  "prompt": "Treffen Sie zwei aufeinanderfolgende Servicemanagement-Entscheidungen, um einseitiges Technik-Tuning in wirksame Anbieter-Konsumenten-Co-Creation zu verwandeln.",
  "trademark": "Illustrative governance exercise. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "start": "s1",
  "nodes": {
    "s1": {
      "prompt": "Schritt 1: Nach zwei Monaten Server-Tuning durch die IT liegen die Fehler der ersten Woche weiter bei 14 %. Fehlerprotokolle zeigen je zur Hälfte veraltete HR-Uploads plus späte Freigaben sowie verwirrende Bestätigungsmasken. Was sollte der Service Owner als Nächstes vorschlagen?",
      "choices": [
        {
          "label": "Einen gemeinsamen Kampagnen-Betriebsrhythmus einrichten: schriftliche HR-Annahmeschlüsse mit benanntem Prüfer, überarbeitete Endbestätigungen und ein wöchentliches gemeinsames Review über beim ersten Mal korrekte Anmeldungen",
          "outcome": "Echter gemeinsamer Co-Creation-Rhythmus",
          "verdict": "best",
          "explain": "Gemeinsame Wertschöpfung erfordert beobachtbare Beiträge von Anbieter und Konsument, gesteuert über ein gemeinsames Ergebnis-Maß und eine schnelle Feedbackschleife.",
          "next": "s2"
        },
        {
          "label": "IT-Engineering um zusätzliche Serverkapazität bitten und das interne Ticket-Abschluss-SLA von 8 auf 4 Stunden verschärfen",
          "outcome": "Einseitige lokale Optimierung",
          "verdict": "avoid",
          "explain": "Schnellere Server und schnellere Ticketabschlüsse verhindern weder veraltete Konsumenten-Uploads noch verwirrende Bestätigungen; die Anmeldegenauigkeit bleibt flach."
        }
      ]
    },
    "s2": {
      "prompt": "Schritt 2: In der Kampagnenwoche schlägt ein Entwickler vor, den finalen Bestätigungs-Überblicksschritt zu entfernen, um 90 Sekunden in der nächtlichen Stapelverarbeitung zu sparen, obwohl Beschäftigte dann nicht mehr klar erkennen, welche Einreichung endgültig ist. Wie sollte der Service Owner entscheiden?",
      "choices": [
        {
          "label": "Die Entfernung genehmigen, um den Durchsatz der internen Batch-Verarbeitung zu maximieren",
          "outcome": "Untergräbt Konsumentenvertrauen und löst Doppelarbeit aus",
          "verdict": "avoid",
          "explain": "Vertrauen ist Kernbestandteil des wahrgenommenen Werts. Mehrdeutige Bestätigungen in sensiblen Abrechnungswochen führen zu doppelten Einreichungen und Supportanrufen."
        },
        {
          "label": "Den eindeutigen finalen Bestätigungsstatus für Beschäftigte sichtbar lassen und messen, ob Doppeleinreichungen sinken",
          "outcome": "Schützt Vertrauen am Punkt der Nutzung",
          "verdict": "best",
          "explain": "In kritischen Situationen schützt ein klarer, verlässlicher Endstatus den wahrgenommenen Wert und vermeidet Doppeltickets weit stärker als 90 Sekunden Einsparung in einem Hintergrundjob."
        }
      ]
    }
  }
}
```

## Workarounds und Vertrauenssignale richtig lesen

Jeder Workaround ist eine Diagnosekarte dafür, wo Co-Creation leckt. Führen HR-Koordinatoren private Sicherungslisten oder rufen Beschäftigte eine vertraute Abrechnungskraft an, um zu fragen „kam meine Änderung wirklich an?“, hat der offizielle Weg bei Brauchbarkeit, Klarheit oder Vertrauen versagt. Solche Anrufe als Ungeduld abzutun verkennt die Beweislage: Mitarbeitende handeln rational, wenn drei unklare E-Mails offenlassen, welcher Abzug auf der Abrechnung landet.

Führen Sie in volumenstarken Zyklen ein kurzes **wöchentliches Defekt-Huddle** durch, statt auf einen quartalsweisen Lenkungsausschuss zu warten. Gemeinsames Sichten der Top-Ursachen ermöglicht es dem Anbieter, eine Bildschirmmeldung zu präzisieren, während der Konsument noch in derselben Woche eine Eingaberoutine korrigiert.

### Die Feedbackschleife innerhalb von fünf Arbeitstagen schließen

Während der Kampagnenwoche prüfen IT Service Owner und HR-Kampagnenleitung eine kompakte Tagesübersicht mit drei Zahlen: **Quote beim ersten Mal korrekter Anmeldungen**, **Anzahl doppelter Einreichungen** und **verspätete Upload-Ausnahmen**. Zeigen am zweiten Tag 40 Doppeleinreichungen auf eine missverständliche Tarifbezeichnung, aktualisiert IT den Bestätigungstext über Nacht, während HR am nächsten Morgen gezielt betroffene Führungskräfte informiert.

```text
Enrolment co-creation operating log (Week 1 check):
- Gemeinsames Ergebnis: Beim ersten Versuch korrekte Anmeldungen von 86 % auf 97 % gestiegen
- Anbietermaßnahme:     Eindeutige Abschlussbestätigung mit Gültigkeitsdatum vor Tag 3 aktiv
- Konsumentenmaßnahme:  HR-Prüfung T-48h erkannte 22 veraltete Tabellenzeilen vor dem Import
- Vertrauensbeleg:      Doppelte Einreichungen der Beschäftigten um 70 % gesunken
- Nächste Prüfung:      Rückblick binnen 5 Arbeitstagen nach Kampagnenende
```

Nach Kampagnenschluss halten beide Teams binnen fünf Arbeitstagen eine 30-minütige Retrospektive ab, solange Eindrücke frisch sind, und verankern bewährte Vorabprüfungen und Bestätigungsvorlagen fest im jährlichen Standardhandbuch.

### Ähnliche Prüfungsoptionen zu itil-1.4b unterscheiden

Szenariofragen zur praktischen Wertschöpfung locken häufig mit schnellem Technik-Tuning oder strengeren internen Ticketzielen. Wenden Sie drei Prüfungen an:
- Verwerfen Sie Optionen, bei denen der IT-Anbieter allein Servertempo oder Ticket-SLAs optimiert, ohne Eingabequalität, Freigaben oder Bestätigungsklarheit beim Konsumenten anzugehen.
- Bevorzugen Sie Optionen, die **beobachtbare Konsumentenzusagen** (benannte Prüfer, Annahmeschlüsse, klare Kommunikation) mit **schnellen gemeinsamen Feedbackschleifen** verbinden.
- Wählen Sie Antworten, die Erfolg an einer **gemeinsamen Ergebniskennzahl** unter geteilter Verantwortung von Anbieter und Konsument messen statt an isolierten Abteilungs-KPIs.

:::predict Vorher einschätzen: Warum hält die getrennte Messung von IT-Ticketlösungstempo und HR-Datengenauigkeit die Anmeldefehlerquote häufig über Jahre hinweg hoch?
Weil getrennte Aktivitätskennzahlen jede Gruppe für lokale Silo-Optimierung belohnen (IT schließt Tickets schneller; HR lädt fristgerecht hoch), ohne offenzulegen, wie Übergaben, späte Freigaben und unklare Bestätigungen zusammenwirken. Ein **gemeinsames Ergebnis-Maß** (beim ersten Mal korrekte Anmeldungen) zwingt beide Seiten, Ursachen gemeinsam zu beseitigen.
:::

:::exam-lens Praxis-Prüfpunkte für Lernziel itil-1.4 in ITIL Foundation (Version 5)
- Übersetzen Sie gemeinsame Wertschöpfung in **beobachtbare Konsumentenhandlungen** (Annahmeschlüsse, Prüfer, Freigaben) gepaart mit Anbieterhandlungen (klare Bestätigungen, schnelle Fehleranalyse und -zuweisung).
- Bevorzugen Sie **kurze, gemeinsame Feedbackschleifen** unter einer gemeinsamen Ergebniskennzahl gegenüber langsamen getrennten Abteilungsberichten.
- Behandeln Sie **Workarounds** und **Vertrauensverlust** (mehrdeutige Endzustände) als handlungsleitendes Design-Feedback statt als Nutzerfehler.
:::
