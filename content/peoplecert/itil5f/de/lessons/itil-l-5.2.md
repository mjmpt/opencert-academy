---
id: itil-l-5.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-5.2]
lang: de
title: "Wertstrom-Mapping und -Management"
summary: "Zweck und Zusammenhang von Mapping und Management sowie Bestandteile einer nützlichen Wertstromkarte erklären."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Value Stream Mapping and Management", "identify, map, and manage value streams"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Prüfung der Wartezeit bei Krankenhausentlassungen
Nach einem Winter mit langen Wartezeiten auf Notfallbetten skizzierte ein Klinikteam den Entlassungsablauf auf einem Whiteboard im Besprechungsraum: zwölf Kästen, drei Pfeile. Niemand erfasste tatsächliche Arbeitsminuten, Wartezeit in Warteschlangen, verantwortliche Personen für Schritte oder wie oft die Apotheke Entlassungszusammenfassungen wegen fehlender Dosierungsfreigaben an Stationen zurückschickte. Zwei Monate später war das Whiteboard überholt und die Engpässe hatten sich verlagert. Aus einem statischen Poster wird erst durch **Value Stream Mapping** zusammen mit laufendem **Value Stream Management** ein Werkzeug für den Betrieb.
:::

## Mapping diagnostiziert, Management hält den Fluss auf Kurs

**Value Stream Mapping (VSM)** und **Value Stream Management** ergänzen sich unmittelbar:

- **Value Stream Mapping** schafft gemessene Ende-zu-Ende-Sicht auf den **Istzustand**: wo Arbeit wartet, zurückkommt oder stockt. Daraus wird ein belegter **Sollzustand** abgeleitet, der auf den tatsächlichen Engpass zielt.
- **Value Stream Management** ist die laufende wöchentliche oder monatliche Steuerung. Sie prüft aktuelle Flusskennzahlen, beseitigt Blockaden, verfolgt wandernde Engpässe und aktualisiert die Karte, wenn Nachfrage, Personal oder Lieferantenleistung sich ändern.

Einmaliges Mapping ohne laufendes Management lässt Teams den Engpass des letzten Quartals beheben, während die Wartezeit weiter hinten im Prozess wächst. Im Krankenhaus verkürzt die Beseitigung der **38 %** Rückläufer aus der Apotheke die dortige Warteschlange deutlich. Dadurch wird unmittelbar die externe Terminplanung für Patiententransporte sichtbar. Zuvor war sie hinter den Verzögerungen der Apotheke verborgen. Jetzt ist sie der neue Engpass, der die Freigabe von Notfallbetten verzögert. Nur kontinuierliches **Value Stream Management** entdeckt diese Verschiebung innerhalb von Tagen und nicht erst beim Audit im nächsten Winter.

### Belege für den Istzustand erfassen, ohne Stationen auszubremsen

Klinikteams wehren VSM manchmal ab, weil sie sich monatelange Beratung mit Stoppuhren vorstellen. Stattdessen stützt sich ein wirksames Mapping auf **20 bis 30 kürzlich abgeschlossene Entlassungen**. Dafür werden Zeitstempel aus elektronischer Patientenakte, Apotheke und Transport ausgewertet. Ein **45-minütiger** Rundgang mit einer Pflegekraft der Station, einer pharmazeutischen Fachkraft und einer Transportkoordination ergänzt die Daten. Stichproben zu echten Spitzenzeiten, etwa Montagmorgen oder Freitagnachmittag, verhindern, dass ruhige Sonntagnacht-Durchschnitte gerade jene Warteschlangen verbergen, die Patientinnen und Patienten auf Notfallbetten festhalten.

```oca-walkthrough
{
  "id": "itil-l-5-2-vsm-flow",
  "mode": "flow",
  "platform": "ITIL (Version 5) Value Stream Mapping & Management",
  "title": "Wertstrom Krankenhausentlassung: verborgene Wartezeit und Nacharbeit sichtbar machen",
  "caption": "Die Trennung von Arbeitszeit, Wartezeit und Rückläufern zeigt den wirklichen Engpass. Die wöchentliche Steuerung kann dadurch den richtigen Schritt verbessern.",
  "trademark": "Schematische Darstellung des Service Managements. ITIL ist eine eingetragene Marke von PeopleCert. OpenCert Academy ist weder mit PeopleCert verbunden noch von PeopleCert unterstützt.",
  "nodes": [
    { "id": "trig", "role": "Auslöser", "label": "Entlassungsentscheidung" },
    { "id": "ward", "role": "Schritt 1 (Station)", "label": "Entlassungszusammenfassung" },
    { "id": "pharm", "role": "Schritt 2 (Apotheke)", "label": "Medikamente ausgeben" },
    { "id": "trans", "role": "Schritt 3 (Lieferant)", "label": "Patiententransport" },
    { "id": "bed", "role": "Ergebnis", "label": "Bett freigegeben" }
  ],
  "edges": [
    { "from": "trig", "to": "ward", "label": "25 Min. Wartezeit" },
    { "from": "ward", "to": "pharm", "label": "38 % Rückläufer" },
    { "from": "pharm", "to": "trans", "label": "95 Min. Wartezeit" },
    { "from": "trans", "to": "bed", "label": "abgeschlossen" }
  ],
  "steps": [
    { "label": "1. Karte am Auslöser und gemessenen Istzustand verankern", "note": "Zwanzig kürzliche Entlassungen anhand echter Systemzeitstempel verfolgen. An jedem Schritt aktive Arbeitsminuten getrennt von Warteminuten erfassen.", "activeNodes": ["trig", "ward"], "activeEdge": "trig->ward", "states": { "trig": "Ärztliche Freigabe", "ward": "15 Min. Arbeit / 25 Min. Warten" }, "badge": "Kästen ohne gemessene Zeiten sind Meinungen, keine Karte" },
    { "label": "2. Gemessenen Engpass und Nacharbeit sichtbar machen", "note": "Die Messung zeigt: 38 % der Zusammenfassungen kommen wegen fehlender Unterschriften aus der Apotheke zurück. Das füllt Warteschlangen wieder auf und verursacht über 95 Minuten zusätzliche Verzögerung.", "activeNodes": ["ward", "pharm"], "activeEdge": "ward->pharm", "states": { "pharm": "Nacharbeitsschleife gefunden" }, "badge": "Vollständige Übergaben verkürzen die Apothekenwarteschlange" },
    { "label": "3. Externe Lieferanten und unterstützende Übergaben einbeziehen", "note": "Die externe Transportplanung erhält eine eigene verantwortliche Person und Wartezeit. So bleiben externe Engpässe neben den internen Stationen sichtbar.", "activeNodes": ["pharm", "trans"], "activeEdge": "pharm->trans", "states": { "trans": "Lieferanten-SLA erfasst" }, "badge": "Ohne Lieferanten auf der Karte bleiben echte Wartezeiten verborgen" },
    { "label": "4. Sollzustand wöchentlich steuern, wenn Engpässe wandern", "note": "Die verantwortliche Person prüft Flusszeit, Rückläuferquote und freigegebene Betten wöchentlich und aktualisiert die Karte, wenn der Engpass von der Apotheke zum Transport wandert.", "activeNodes": ["trans", "bed"], "activeEdge": "trans->bed", "states": { "bed": "Wöchentliche VSM-Prüfung" }, "badge": "Mapping diagnostiziert; Management verbessert fortlaufend" }
  ]
}
```

## Bestandteile einer handlungsfähigen Wertstromkarte

Eine Skizze an der Konferenzraumwand mit anonymen Kästen hilft nicht bei Investitionsentscheidungen. Eine brauchbare Karte hält sechs konkrete Elemente mit datierter Datenquelle fest:

| Kartenelement | Zu erfassende Angaben | Unterstützte Entscheidung |
|---|---|---|
| **Auslöser und Ergebnis** | Genauer Start (ärztliche Entlassungsanordnung) und Konsumentenergebnis (sichere Entlassung und freigegebenes Bett) | Ende-zu-Ende-Grenzen festlegen |
| **Schritte und benannte Verantwortliche** | Jeder interne Schritt, Ermöglichungsschritt und externe Lieferantenschritt mit einer rechenschaftspflichtigen Person | Zeigt, wer einen fehlerhaften Schritt ändern kann |
| **Arbeits- und Wartezeit** | Aktive Bearbeitungsminuten getrennt von Warteminuten, auch zu Spitzenzeiten und nicht nur in ruhigen Phasen | Zeigt, wo sich verstrichene Flusszeit ansammelt |
| **Übergaben und Nacharbeit** | Rückläufer, Anteil vollständig und korrekt (`%C&A`) und häufigste Ablehnungsgründe | Zeigt, wo fehlende Daten Warteschlangen erneut füllen |
| **Datenquelle und Datum** | Systemprotokoll und Datum der Stichprobe | Verhindert Entscheidungen auf Basis sechs Monate alter Schätzungen |
| **Ergebnis- und Flusskennzahlen** | Gesamtflusszeit, Durchsatz (Entlassungen pro Tag), Nacharbeitsquote und Qualitätsschutz (Wiederaufnahme prüfen) | Prüft, ob Änderungen am Sollzustand wirklich Wert erzeugten |

## Den Sollzustand aus gemessener Realität entwerfen

Der **Sollzustand** sollte die größte gemessene Wartezeit oder Nacharbeitschleife mit kleinen, umkehrbaren Änderungen beheben. Ein Beispiel ist eine verpflichtende Vollständigkeitsprüfung der Entlassungszusammenfassung vor der Übergabe an die Apotheke. Ein störendes **12-monatiges** Neugestaltungsprogramm für das ganze Krankenhaus ist dafür nicht nötig. Eine namentlich benannte **Value Stream Owner** verfolgt, ob der Engpass nach der ersten Korrektur an anderer Stelle entsteht.

### Die wöchentliche VSM-Besprechung im Krankenhaus durchführen

Nach Start der Vollständigkeitsprüfung hält die Value Stream Owner mit den Leitungen von Station, Apotheke und Patiententransport eine **20-minütige** wöchentliche Besprechung. Auf einem gemeinsamen Dashboard werden vier Werte angesehen:

```text
Wöchentliche VSM-Kennzahlenkarte für Krankenhausentlassungen:
- Flusszeit:          ärztliche Anordnung -> Bett frei (Baseline 265 Min. -> aktuell 175 Min.)
- Nacharbeit (%C&A):  saubere Übergabe Station -> Apotheke (Baseline 62 % -> aktuell 91 %)
- Wandernde Wartezeit: Apotheke -> Transport, zu Schichtwechsel 16:00 Uhr bis auf 95 Min.
- Sicherheit:        ungeplante Wiederaufnahme innerhalb von 7 Tagen stabil
```

Die Sicherheitskennzahl für Wiederaufnahmen innerhalb von **7 Tagen** verhindert, dass Entlassungen nur für bessere Minutenwerte überhastet werden. Die steigende Wartezeit beim **Schichtwechsel um 16:00 Uhr** zeigt den neuen Engpass beim Patiententransport. Die Value Stream Owner und der externe Lieferant können die Abholzeiten für die folgende Woche anpassen.

### Die drei schwersten Fehler beim Value Stream Mapping vermeiden

Auch gut gemeinte Klinik- oder IT-Teams schwächen VSM, wenn sie Messdisziplin oder vorgelagerte Übergaben auslassen:

- **Ideale Richtlinie statt tatsächliches Verhalten abbilden:** Eine ideale Entlassungskarte verschweigt informelle Telefonate, doppelte Medikamentenprüfungen und fehlende Dosierungsfreigaben, die pro Patient tatsächlich **95 Minuten** kosten können. Echte Zeitstempel der letzten **20 bis 30** Entlassungen verwenden.
- **Spitzen und ruhige Zeiten mitteln:** Ein Durchschnitt aus ruhigen Entlassungen um 03:00 Uhr und der Hektik beim Schichtwechsel um 16:00 Uhr verdeckt die Warteschlange, die Notfallbetten füllt. Spitzenzeiten neben dem Gesamtmedian messen.
- **Externe Lieferanten von der Karte weglassen:** Liegt der Patiententransport oder eine externe Cloud-Authentifizierung außerhalb der Karte, sind Wartezeiten an Organisationsgrenzen nicht sichtbar und nicht verhandelbar. Jeden internen Ermöglichungs- und externen Lieferantenschritt mit Owner und SLA-Quelle aufnehmen.

### Ein geschlossenes Experiment für den Sollzustand durchführen

Die Value Stream Owner schreibt nicht für jede Station gleichzeitig die Richtlinie um. Sie testet die verpflichtende Vollständigkeitsprüfung auf **Station B** für **zehn Arbeitstage**. Pflegekräfte und Apotheke prüfen `%C&A` und Warteminuten täglich. Fallen Rückläufer aus der Apotheke unter **10 %**, wird die Checkliste in den übrigen Stationen eingeführt. Danach richtet sich die Aufmerksamkeit auf die Transportwarteschlange um 16:00 Uhr. Jede Kartenänderung erhält Stichprobendatum und Datenquelle. So erkennt die Klinikleitung, ob Werte den Winteranstieg oder eine veraltete Baseline abbilden. Der wöchentliche Vergleich mit der datierten Baseline zeigt, ob die Prüfung auf Station B Entlassungen beschleunigt, ohne Wiederaufnahmen zu erhöhen.

### Ähnliche Prüfungsoptionen zu itil-5.2 unterscheiden

Fragen zu Value Stream Mapping und Management prüfen, ob eine handlungsfähige Karte von einem statischen Wandbild und lebendiger Flusssteuerung unterschieden wird:

- **Value Stream Mapping** erzeugt gemessene Sicht auf Ist- und Sollzustand. **Value Stream Management** prüft laufend Fluss, Qualitätsschutz und wandernde Engpässe.
- Nicht gemessene Kästchendiagramme, Durchschnittswerte aus ruhigen Zeiten oder Karten ohne Lieferanten, Ermöglichungsschritte, `%C&A`-Nacharbeit und datierte Quellen sind unzureichend.
- Bevorzugen Sie die getrennte Messung **aktiver Arbeitszeit** und **Wartezeit**, die schrittweise Behebung des größten gemessenen Engpasses und Geschwindigkeitskennzahlen zusammen mit Qualitäts- und Sicherheitsgrenzen unter einer benannten **Value Stream Owner**.

:::predict Vorhersage: Warum verlangt Value Stream Mapping, **aktive Arbeitszeit** und **Wartezeit** an jedem Schritt getrennt zu erfassen?
Weil in den meisten IT- und Serviceabläufen **Warten in Übergabewarteschlangen den größten Teil der gesamten Flusszeit ausmacht**. Eine vermischte Zahl verbirgt Leerlauf. Sie verleitet Führungskräfte dazu, die aktive Bearbeitung zu beschleunigen, statt Übergabewartezeiten und Nacharbeit zu beseitigen.
:::

:::exam-lens ITIL Foundation (Version 5), Checkpoints zu itil-5.2
- **Value Stream Mapping** (gemessene Sicht auf Ist- und Sollzustand) von **Value Stream Management** (laufende Kennzahlenprüfung und Behebung wandernder Engpässe) unterscheiden.
- Kernelemente der Karte kennen: **Auslöser**, **Schritte und Verantwortliche** einschließlich Ermöglichung und Lieferanten, **Arbeits- und Wartezeit**, **Übergaben und Nacharbeit**, **datierte Quellen** sowie **Ergebniskennzahlen**.
- Sollzustandsänderungen auf **gemessene Engpässe zu Spitzenzeiten** stützen und iterativ testen, nicht auf statische Whiteboards oder Durchschnittswerte aus ruhigen Phasen.
:::
