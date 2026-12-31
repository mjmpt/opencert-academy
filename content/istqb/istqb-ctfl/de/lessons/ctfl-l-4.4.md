---
id: ctfl-l-4.4
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.4]
lang: de
title: "Erfahrungsbasierte Testverfahren: Fehlervorhersage, exploratives Testen und Checklisten"
summary: "Unterscheiden Sie Fehlervorhersage und Fehlerangriffe, führen Sie strukturiertes sitzungsbasiertes exploratives Testen mit Test-Charta und Nachbesprechung durch und erstellen Sie kompakte, wertvolle Checklisten als Ergänzung zu formalen Black-Box- und White-Box-Tests."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Test Analysis
  - url: https://csrc.nist.gov/glossary/term/defect
    title: "Defect glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - defect
  - url: https://csrc.nist.gov/glossary/term/penetration_testing
    title: "Penetration testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - penetration testing
      - security
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Der Fehler, den keine Spezifikation erwähnte
Ein Werkzeug zum Hochladen von Dokumenten besteht alle Äquivalenzklassen-, Grenzwert- und Unit-Zweigtests. Minuten nach dem Beta-Start zieht ein erfahrener QA Engineer eine leere PDF-Datei namens `Q4 report (final)%.pdf` in den Uploader. Mitten im Upload fällt das WLAN aus und wird wiederhergestellt. Der Fortschrittsbalken bleibt dauerhaft bei 99% stehen und sperrt den Entwurfsordner der Person. Formale Spezifikationen erwähnen selten instabile Mobilfunknetze oder prozentkodierte Dateinamen. Erfahrungsbasierte Verfahren prüfen solche Fälle gezielt.
:::

## Überblick über erfahrungsbasierte Verfahren

**Erfahrungsbasierte Testverfahren** nutzen Fachwissen, Intuition, Kenntnisse früherer Fehler und Untersuchungskompetenz der Testenden, um Tests zu entwerfen und auszuführen. Sie ersetzen Black-Box- oder White-Box-Verfahren nicht. Sie **ergänzen** diese, indem sie unerwartete Ausfallarten finden, die systematische Modelle und Prüfungen der Code-Struktur übersehen.

| Verfahren | Grundprinzip | Strukturgrad | Hauptstärke | Wichtige Grenze |
|---|---|---|---|---|
| **Fehlervorhersage** | Wahrscheinliche Fehler voraussehen und gezielte **Fehlerangriffe** aufbauen | Niedrig, oder listenbasiert durch Fehlertaxonomien | Findet schnell typische Programmierfallen und bekannte Fehlerhäufungen | Stark an persönliche Erinnerung früherer Fehler gebunden |
| **Exploratives Testen** | Tests **gleichzeitig** entwerfen, ausführen und bewerten, während das System erkundet wird | Niedrig bis mittel, höher bei **sitzungsbasiertem** Vorgehen mit Test-Charta | Eignet sich bei dünner Spezifikation, schnellen Änderungen und knappen Fristen | Schwerer identisch zu wiederholen, abhängig von den Fähigkeiten der Testenden |
| **Checklistenbasiertes Testen** | Eine kuratierte Liste erfahrungsbasierter Testbedingungen und Fragen abarbeiten | Mittel | Wiederholbare Orientierung ohne langwierige Skripte | Risiko veralteter, überladener oder zu ungenauer Listen |

## Fehlervorhersage und Fehlerangriffe (FL-4.4.1)

**Fehlervorhersage** schätzt anhand von drei hauptsächlichen Wissensquellen voraus, wo Fehler, Defekte und Ausfälle wahrscheinlich sind:

1. **Früheres Verhalten der Anwendung** (Bereiche mit wiederkehrenden Regressionen oder empfindliche alte Module).
2. **Häufige Fehler von Entwickelnden** (Off-by-one-Schleifen, Null-Dereferenzierungen, Zeitzonenannahmen, fehlende Berechtigungsprüfungen).
3. **Fehler ähnlicher Anwendungen** (Vorfälle in der Branche, Eigenheiten von Browsern, Wiederholungen von Zahlungs-Webhooks und konkurrierende Schreibvorgänge).

### Häufige Kategorien von Fehlerangriffen

Der CTFL-Lehrplan v4.0 nennt sechs häufige Kategorien, in denen Fehlervorhersagetests Defekte aufdecken:

| Kategorie | Typische Prüfungen |
|---|---|
| **Eingabe** | Gültige Eingabe wird fälschlich abgewiesen, leere Zeichenfolge, fehlender Pflichtparameter, unerwartete Unicode-Zeichen oder Emoji, Leerzeichen am Anfang oder Ende |
| **Ausgabe** | Abgeschnittene Dezimalrundung, fehlerhafte Zeichencodierung, falsches Datumsformat für die Region, veraltete zwischengespeicherte Zusammenfassung |
| **Logik** | Fehlender `else`- oder Standardfall, umgekehrte boolesche Bedingung, falscher Operator (`&&` statt `||`), übersprungene Zustandsprüfung |
| **Berechnung** | Division durch null, Ganzzahlüberlauf, Abweichung durch Gleitkommagenauigkeit (`0.1 + 0.2`), falscher Operand in der Steuerformel |
| **Schnittstellen** | Falsche Anzahl oder Art von Parametern, vertauschte Argumente, abgelaufenes API-Token, fehlerhafte Wiederholungsbehandlung bei HTTP `429` oder Timeout |
| **Daten** | Nicht initialisierter Standardwert, doppelter Primärschlüssel, verwaister Fremdschlüssel, beschädigte Migration von null auf nullwertige Zahl |

### Fehlervorhersage mit Fehlerangriffen strukturieren

**Fehlerangriffe** machen aus ungeplanter Intuition eine wiederholbare Praxis. Testende erstellen oder übernehmen eine schriftliche **Liste plausibler Fehler, Defekte und Ausfälle**, gestützt auf:

- Persönliche und gemeinsame Testerfahrung
- Frühere Fehlerdatenbanken und Nachbesprechungen von Produktionsvorfällen
- Öffentlich bekanntes Wissen über häufige Fehler, etwa OWASP-Sicherheitsmuster bei Penetrationstests und Sicherheitsprüfungen

Für jeden Eintrag der Fehlerliste werden gezielte Testfälle entworfen, die den jeweiligen Fehler auslösen oder den zugehörigen Ausfall sichtbar machen sollen. Ein Fehlerangriff auf einen Datumsauswähler prüft zum Beispiel systematisch den 29. Februar in Schalt- und Nichtschaltjahren, übersprungene Uhrzeiten beim Beginn der Sommerzeit und den Tageswechsel in UTC um Mitternacht.

:::predict Ein Team sieht nach Bereitstellungen wiederholt Produktionsfehler durch veraltete Browser-Caches. Wie kann es diese Erfahrung in einen Fehlerangriff umwandeln?
Ergänzen Sie einen konkreten Angriff zur Cache-Invalidierung in die Fehlerliste, zum Beispiel: *„App vor der Bereitstellung laden, eine inkompatible Änderung am API-Payload bereitstellen und danach das Formular ohne vollständiges Neuladen absenden.“* Bei jeder größeren Version wird dieser Angriff gezielt ausgeführt. So werden frühere Erkenntnisse in strukturierte Vorbeugung überführt.
:::

## Exploratives und sitzungsbasiertes Testen (FL-4.4.2)

Beim **explorativen Testen entwirft, führt und bewertet** die testende Person Tests **gleichzeitig**, während sie das Verhalten der Software kennenlernt. Statt einem eingefrorenen Schritt-für-Schritt-Skript zu folgen, bestimmt jede Beobachtung das nächste Experiment. Eine Person könnte eine große CSV-Datei hochladen, einen langsamen Vorschaubildschirm bemerken und sofort das Abbrechen während des Uploads oder einen zweiten Browser-Tab mit demselben Datensatz untersuchen.

Exploratives Testen bringt besonders viel, wenn:

- Spezifikationen **fehlen, unvollständig sind oder sich schnell ändern**
- die Testzeit **stark begrenzt** ist
- Teams formale, skriptgesteuerte Tests um neue menschliche Untersuchungen **ergänzen** möchten

Die Wirksamkeit hängt stark von **erfahrenen Testenden** ab, die Fachwissen mit analytischem Denken, Neugier und Kreativität verbinden. Während explorativer Sitzungen werden häufig auch formale Verfahren eingesetzt. Wer etwa ein Ganzzahlfeld entdeckt, kann spontan Grenzwertprüfungen durchführen.

### Erkundung mit sitzungsbasiertem Testen strukturieren

Unbegrenztes Erkunden kann den Fokus verlieren oder Beteiligten unklar lassen, was geprüft wurde. **Sitzungsbasiertes Testen** gibt dem Vorgehen eine leichte Struktur, ohne die Anpassungsfähigkeit zu verlieren:

1. **Test-Charta**: Kurzer Auftrag mit eindeutigen **Testzielen**, die als übergeordnete Testbedingungen gelten.
2. **Zeitfenster**: Feste Dauer, typischerweise 45 bis 90 Minuten, für ununterbrochene Konzentration.
3. **Sitzungsprotokoll**: Kurze Notizen zu untersuchten Schritten, geprüften Überdeckungselementen, offenen Fragen, gefundenen Defekten und Zeitaufwand.
4. **Nachbesprechung**: Kurzes Gespräch nach der Sitzung, in dem Ergebnisse, Risiken und Folgeideen mit Beteiligten wie Entwickelnden oder Product Owner geteilt werden.

| Bestandteil der Test-Charta | Konkretes Beispiel (Gutscheinmodul im Checkout) |
|---|---|
| **Ziel / Umfang** | Aktionscodefeld und Neuberechnung der Warenkorbsumme im mobilen Web |
| **Ressourcen / Werkzeuge** | Zwei Testkonten (Gast, Treuekunde), abgelaufene, gültige und kombinierbare Codes, Netzwerkdrosselung |
| **Auftrag / Ziel** | Rundungsfehler, doppelte Übermittlung und unklare Ablehnungsmeldungen beim Anwenden oder Entfernen von Aktionscodes finden |
| **Zeitfenster** | 60 Minuten plus 10-minütige Nachbesprechung mit der Checkout-Entwicklerin |

Sitzungsbasiertes Testen macht den Fortschritt für Verantwortliche sichtbar und lässt erfahrene Testende Auffälligkeiten verfolgen, sobald sie auftreten.

:::warning Exploratives Testen ist kein zufälliges Klicken
Zufälliges Klicken hat keine Test-Charta, keinen Lernkreislauf, keine Notizen und keine Nachbesprechung. Wirksames **exploratives Testen** ist eine disziplinierte, hypothesengeleitete Untersuchung mit klarem Testziel und dokumentierten Erkenntnissen.
:::

## Checklistenbasiertes Testen (FL-4.4.3)

Beim **checklistenbasierten Testen** entwerfen, implementieren und führen Testende Tests aus, die **aus einer Checkliste abgeleitete Testbedingungen** abdecken. Checklisten bündeln gesammeltes Wissen darüber, was für Benutzende wichtig ist, was häufig kaputtgeht und welche Qualitätsheuristiken für ähnliche Funktionen gelten, etwa Bedienbarkeits- oder Barrierefreiheitsprüfungen.

Checklisten unterstützen **funktionale** und **nichtfunktionale** Tests:

- **Checkliste zur Formularvalidierung**: *„Bleiben gültige Eingaben nach dem Entfernen äußerer Leerzeichen gültig? Sind Fehlermeldungen über die Tastatur erreichbar?“*
- **Checkliste zur Freigabesicherheit**: *„Liefert jeder authentifizierte Endpunkt `403`, wenn mit der Ressourcen-ID eines anderen Mandanten zugegriffen wird?“*
- **Bedienbarkeitscheckliste**: *„Zeigt die Oberfläche nach einem fehlgeschlagenen destruktiven Vorgang klare Schritte zur Wiederherstellung?“*

### Regeln für wirksame Checklisten

Gut gestaltete Checklisten erfordern redaktionelle Sorgfalt:

- **Formulieren Sie Punkte als direkte Fragen**, die einzeln und eindeutig geprüft werden können. Vermeiden Sie vage Erinnerungen wie *„Sicherheit testen“*.
- **Automatisierte Prüfungen weglassen**: Verwenden Sie menschliche Aufmerksamkeit nicht für Regeln, die CI-Linter oder automatisierte Tests bereits verlässlich prüfen.
- **Eintritts- und Austrittskriterien weglassen**: Bereitschaftsbedingungen gehören in Testpläne, nicht in Checklisten mit Testbedingungen.
- **Punkte kurz und aktuell halten**: Entfernen Sie Punkte, die keine Fehler mehr finden, weil das Team die Praxis verinnerlicht hat. Ergänzen Sie neu entdeckte, schwerwiegende Fehler.
- **Überladene Checklisten vermeiden**: Zu lange Listen ermüden und werden überflogen. Teilen Sie sie nach Funktionsbereich oder Risikostufe auf.

### Abwägung zwischen Variabilität und Wiederholbarkeit

Fehlen detaillierte Testskripte, bieten Checklisten praktische Orientierung und eine einheitliche Grundlage. **Allgemeine Checklisten lassen jedoch Interpretationsspielraum**: Zwei Testende können denselben Punkt wie *„Verhalten bei leerem Zustand prüfen“* mit unterschiedlichen Eingaben und Abläufen testen.

- **Vorteil**: Mehr Vielfalt bei der Erkundung kann im Team zu **breiterer Fehlerabdeckung** führen.
- **Nachteil**: **Geringere Wiederholbarkeit** und weniger identische Schritt-für-Schritt-Vergleiche zwischen Freigaben.

Verlangen gesetzliche Vorgaben oder Auditregeln jedes Mal dieselbe schrittweise Ausführung, kombinieren Sie Checklisten mit formalen skriptgesteuerten Testfällen.

:::exam-lens Erfahrungsbasierte Verfahren im CTFL v4.0 FL-4.4 erkennen
- **Gleichzeitiger Testentwurf, Ausführung und Bewertung** -> **Exploratives Testen**.
- **Zeitfenster, Test-Charta, Sitzungsprotokoll und Nachbesprechung** -> **Sitzungsbasiertes Testen**.
- **Häufige Fehler und Defekte voraussehen, kuratierte Fehlerlisten verwenden** -> **Fehlervorhersage / Fehlerangriffe**.
- **Direkte, prüfbare Fragen, regelmäßige Pflege, keine automatisierten Prüfungen oder Ein- und Austrittskriterien, variablere Abdeckung** -> **Checklistenbasiertes Testen**.
- Keine dieser Methoden ersetzt in regulierten Kontexten Black-Box- oder White-Box-Verfahren. Sie ergänzen formale Ansätze und sind bei unvollständigen Spezifikationen oder knappen Zeitplänen besonders nützlich.
:::
