---
id: cissp-l-3.8
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-3.8
lang: de
title: Sicherheitsprinzipien bei Standortwahl und Gebäudeplanung anwenden
summary: Auswahl und Planung eines Standorts unter Berücksichtigung von Gefahrenanalyse, CPTED, Sicherheitszonen, gestaffelten Barrieren und Personensicherheit,
  bevor die erste Wand gebaut wird.
origin: ai-draft
sources:
- url: https://www.cisa.gov/topics/physical-security
  title: Physical Security (CISA)
  checked: 2026-11-25
  expect:
  - physical security
- url: https://csrc.nist.gov/glossary/term/defense_in_depth
  title: Defense-in-depth (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - defense-in-depth
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Szenario
Ein regionaler Versicherer plant ein neues Rechenzentrum und Betriebsgebäude. Das Gebäudemanagement wählt drei Grundstücke in die engere Auswahl. Das günstigste liegt in einer Überschwemmungsebene eines Flusses, neben einer Chemiefabrik, mit einem öffentlichen Parkplatz direkt an der Gebäudewand. Das zweite befindet sich in einem Gewerbegebiet mit nur einer Zufahrtsstraße. Das dritte kostet mehr, liegt aber höher, in der Nähe von zwei Umspannwerken und zwei Glasfasertrassen. Der CFO bittet den Sicherheitsarchitekten bis Freitag um eine einseitige Empfehlung: „Welches Grundstück, und was muss der Entwurf enthalten, damit wir für Sicherheit nicht zweimal zahlen?“ Die Antwort beginnt lange vor Schlössern und Kameras. Standortwahl und Gebäudeplanung sind die günstigsten physischen Sicherheitsentscheidungen, die eine Organisation jemals trifft, weil alles später Hinzugefügte mehr kostet und schlechter wirkt.
:::

## Was Sie wissen müssen

### Warum die Planung zuerst kommt

Physische Kontrollen, die in einen Standort eingebaut werden, etwa Abstand, Gelände, Wände und Raumaufteilung, wirken jeden Tag ohne Personal, Strom oder Software. Später ergänzte Kontrollen wie Wachpersonal und zusätzliche Kameras kosten jedes Jahr Geld und hängen davon ab, dass Menschen aufmerksam bleiben. Ein guter Entwurf macht spätere Kontrollen zudem günstiger: Ein Gebäude mit einem öffentlichen Eingang braucht einen Empfang, nicht drei. Das Prinzip hinter dieser Lektion ist dasselbe **Defense in Depth**, das überall in der Sicherheit gilt: mehrere unabhängige Schichten, sodass der Ausfall einer Schicht das Schutzgut nicht freilegt.

### Faktoren der Standortwahl

Eine Standortprüfung betrachtet Bedrohungen und Abhängigkeiten, nicht nur den Preis.

- **Naturgefahren**: Überschwemmungsgebiete, Erdbebenzonen, Waldbrandrisiko, schwere Stürme, Erdrutsche. Öffentliche Gefahrenkarten und Versicherungsdaten helfen hier.
- **Menschliche und industrielle Gefahren**: Nachbarn, die Chemikalien oder Kraftstoffe lagern, Flughäfen und Flugschneisen, Bahnstrecken mit Gefahrgut, Gebiete mit hoher Kriminalität.
- **Zugang und Einsatzkräfte**: Entfernung zu Feuerwehr, Polizei und Rettungsdienst; mehr als eine Zufahrtsstraße, damit eine einzelne blockierte Straße den Standort nicht abschneidet.
- **Versorgung**: Strom aus mehr als einem Umspannwerk, Wasserversorgung sowie getrennte Telekommunikationswege, die sich keinen Graben und keine Brücke teilen.
- **Sichtbarkeit**: Eine sensible Einrichtung profitiert meist von geringer Auffälligkeit. Keine großen Schilder, die „Rechenzentrum“ ankündigen.
- **Abstand zu anderen Standorten**: Ein Ausweichstandort muss weit genug entfernt sein, um nicht von derselben regionalen Katastrophe getroffen zu werden, aber nah genug für Personal und Datenreplikation.

### Kriminalprävention durch bauliche Gestaltung (CPTED)

**CPTED** nutzt die bauliche Umgebung, um Kriminalität abzuschrecken, statt sich allein auf Wachpersonal oder Technik zu verlassen. Es beruht auf vier Grundideen:

- **Natürliche Überwachung**: freie Sichtlinien, gute Beleuchtung und Fenster mit Blick auf Wege, sodass sich Annähernde beobachtet fühlen.
- **Natürliche Zutrittskontrolle**: Gehwege, Bepflanzung, Zäune und Gebäudeform lenken Personen zu wenigen kontrollierten Eingängen und weg von sensiblen Bereichen.
- **Territoriale Abgrenzung**: klare Grenzen, Schilder, wechselnde Bodenbeläge und Tore zeigen, wo öffentlicher Raum endet und privater Raum beginnt.
- **Instandhaltung**: gepflegte Bereiche signalisieren, dass sich jemand kümmert und hinsieht. Defekte Lampen und überwucherte Hecken signalisieren das Gegenteil.

CPTED ist in der Entwurfsphase günstig und in der Nachrüstung teuer. Es ergänzt zudem technische Kontrollen: Eine Kamera liefert bessere Ergebnisse, wenn der überwachte Bereich beleuchtet ist und der Weg daran vorbei der einzige Weg bleibt.

### Zonen und Schichten

Eine Einrichtung lässt sich leichter schützen, wenn sie in **Zonen** steigender Sensitivität mit jeweils eigenen Kontrollen unterteilt ist.

| Schicht | Beispiele für Kontrollen | Zweck |
|---|---|---|
| Perimeter | Zäune, Tore, Poller, Erdwälle, Beleuchtung, Kameras | Abschrecken und verzögern; Grenze festlegen |
| Grundstück | Kontrolliertes Parken, Abstand zwischen Parkplatz und Gebäude, Bepflanzung ohne Verstecke | Fahrzeuge und Herumlungernde von Wänden fernhalten |
| Gebäudeaußenseite | Wenige Eingänge, verstärkte Türen, keine Erdgeschossfenster bei sensiblen Räumen, Kontrolle des Dachzugangs | Zutritt verlangsamen und sichtbar machen |
| Empfang und Lobby | Besucherregistrierung, Drehkreuze, Empfangsschalter | Jeden identifizieren, der eintritt |
| Innere Arbeitsbereiche | Ausweiszonen, Clean Desk, verschlossene Büros | Bewegung auf das Notwendige begrenzen |
| Kern | Serverraum, Tresore, Netzwerkräume ohne Außenwände | Die wertvollsten Güter am tiefsten im Inneren schützen |

Die sensibelsten Räume gehören in die Mitte des Gebäudes: keine Außenwände, keine Fenster, keine mit öffentlichen Bereichen geteilten Zwischendecken oder Doppelböden und eigene Gebäudetechnik. Ein Eindringling muss dann mehrere Schichten überwinden, von denen jede erkennen und verzögern kann.

### Abschrecken, erkennen, verzögern, reagieren

Physische Sicherheit wird oft als Abfolge beschrieben. Angreifer mit sichtbaren Kontrollen **abschrecken**. Sie mit Sensoren, Kameras und aufmerksamem Personal **erkennen**. Sie mit Barrieren lange genug **verzögern**, bis die **Reaktion** eintrifft. Eine Entwurfsprüfung lässt sich einfach formulieren: Ist die Verzögerung jeder Schicht länger als die Zeit, die die Reaktion benötigt? Braucht der Sicherheitsdienst zehn Minuten bis zum Eintreffen, reicht eine Tür, die einen entschlossenen Eindringling zwei Minuten aufhält, allein nicht aus.

### Personensicherheit geht immer vor

Menschenleben hat immer Vorrang vor Sachwerten. Brandschutz- und Bauvorschriften verlangen Notausgänge, beleuchtete Fluchtwege und Türen, durch die Menschen im Notfall entkommen können. Das erzeugt ein klassisches Spannungsfeld: Eine Tür, die Eindringlinge draußen halten muss, muss Mitarbeitenden zugleich die Flucht ermöglichen. Die Lösung liegt im Entwurf, etwa Türen, die von außen verschlossen sind, sich von innen aber jederzeit mit Alarm bei Nutzung öffnen lassen, sowie **Fail-Safe**-Elektroschlösser an Fluchttüren, die bei Stromausfall entriegeln. **Fail-Secure**-Schlösser, die ohne Strom verschlossen bleiben, gehören an Türen, durch die niemand fliehen muss, etwa an einen Käfig innerhalb eines Rechenzentrums.

## So funktioniert es in der Praxis

### Bewertung der drei Grundstücke

Der Architekt erstellt eine einfache Bewertungstabelle und fügt sie der Empfehlung bei.

```text
Faktor (Gewichtung)                  Grundstück A  Grundstück B    Grundstück C
                                     (günstig)     (Gewerbegebiet) (höher gelegen)
Überschwemmung und Naturgefahren (3) 1             3               5
Industrielle Nachbarn (2)            1             3               4
Zufahrten und Einsatzkräfte (2)      3             2               4
Strom- und Glasfaserdiversität (3)   2             2               5
Perimeter und Abstand (2)            1             3               4
Gewichtete Summe (max. 60)           19            31              54
```

Grundstück C gewinnt beim Risiko, obwohl es mehr kostet. Die Notiz an den CFO erklärt, dass der Parkplatz direkt an der Wand von Grundstück A explosionsgeschützte Wände oder ständiges Wachpersonal erfordern würde und das Überschwemmungsrisiko eine Anhebung des gesamten Rechenzentrums nötig machte: Beides kostet über zehn Jahre mehr als der Preisunterschied.

### Entwurfsanforderungen für das gewählte Grundstück

Die Empfehlung listet Entwurfsregeln auf, die die Architekten einhalten müssen:

1. Fahrzeugabstand: kein Parken innerhalb eines festgelegten Abstands zum Gebäude, durchgesetzt mit Pollern und Geländegestaltung.
2. Ein besetzter öffentlicher Eingang; Personaleingang mit Ausweislesern und Drehkreuzen; Lieferungen über eine separate Laderampe mit eigenem Wartebereich.
3. Rechenzentrum im Gebäudekern, ohne Außenwände, eigene Klima- und Brandschutzzone.
4. Beleuchtung und Kameraabdeckung auf jedem Zugang, ohne tote Winkel an Türen.
5. Notausgänge, die nach außen öffnen, alarmgesichert und bei Stromausfall Fail-Safe sind.

### Zuordnung von Kontrollen zu Schichten

| Anforderung | Schicht | Funktion |
|---|---|---|
| Poller und Abstand | Grundstück | Fahrzeuge verzögern |
| Beleuchtung und offene Bepflanzung | Grundstück | Abschrecken und erkennen |
| Drehkreuze und Ausweise | Gebäudeeingang | Erkennen und verzögern |
| Rechenzentrum im Kern | Innenbereich | Verzögern |
| Alarmierte Fail-Safe-Ausgänge | Gebäude | Personensicherheit, Missbrauch erkennen |

:::predict Nachweis: Das günstigste Grundstück ist überschwemmungsgefährdet, liegt neben einem Chemiewerk und ist öffentlich zugänglichen Parkplätzen ausgesetzt. Ein anderes Grundstück hat nur eine Zufahrtsstraße. Welcher Standort sollte die Empfehlung anführen?
Führen Sie den höher gelegenen Standort an, sofern Gefahrenlage, Zufahrt, Notfallreaktion und Ausfallsicherheit der Versorgung bestätigt werden. Das günstigere, überschwemmungsgefährdete Grundstück neben einem Chemiewerk bringt vermeidbare externe Abhängigkeiten mit sich. Für den Standort mit nur einer Zufahrtsstraße ist eine dokumentierte Prüfung von Zugang und Geschäftskontinuität nötig. Vergleichen Sie Restrisiken und Lebenszykluskosten. Planen Sie für den ausgewählten Standort gestaffelte Barrieren und Verzögerungen für die Reaktion.
:::

:::warning Häufige Fehler
- **Standortwahl allein nach dem Preis.** Gefahren und fehlende Versorgungsdiversität kosten über die Lebensdauer des Gebäudes mehr als die Einsparung beim Grundstück.
- **Sicherheit erst nach dem Bau hinzufügen.** Das Nachrüsten von Wänden, Abständen und Raumaufteilung ist langsam und teuer; planen Sie es von Beginn an ein.
- **Serverraum an einer Außenwand oder direkt unter dem Dach platzieren.** Wasser, Fahrzeuge und Eindringlinge erreichen ihn dort viel leichter.
- **Ausgänge Fail-Secure auslegen.** Fluchttüren müssen Menschen bei Stromausfall hinauslassen; Personensicherheit hat Vorrang.
- **Die Einrichtung bewerben.** Große Schilder und sichtbare Technik verraten Angreifern, was sich im Inneren befindet.
- **Reaktionszeit ignorieren.** Barrieren, die kürzer verzögern als die Reaktion braucht, bremsen den Eindringling nur kurz.
:::

:::exam-lens Prüfungsschwerpunkt
- Erklären Sie, wie die Standortwahl Risiken durch natürliche, menschliche und versorgungsbezogene Bedrohungen senkt.
- Beschreiben Sie die CPTED-Prinzipien und nennen Sie Beispiele für jedes Prinzip.
- Wenden Sie gestaffelte Zonen mit den sensibelsten Gütern im Kern an.
- Verknüpfen Sie Abschrecken, Erkennen, Verzögern und Reagieren mit Entwurfsentscheidungen.
- Wählen Sie Fail-Safe- oder Fail-Secure-Verriegelung und erklären Sie, warum Personensicherheit Vorrang hat.
:::

## Zusammenfassung

- Standortwahl und Raumplanung sind die günstigsten und langlebigsten physischen Kontrollen.
- Bewerten Sie Gefahren, Nachbarn, Zufahrten, Versorgung, Sichtbarkeit und Abstand zu anderen Standorten.
- CPTED nutzt natürliche Überwachung, natürliche Zutrittskontrolle, territoriale Abgrenzung und Instandhaltung.
- Staffeln Sie die Einrichtung vom Perimeter bis zum Kern, mit den sensibelsten Räumen am tiefsten im Inneren.
- Die Verzögerung jeder Schicht muss die benötigte Reaktionszeit abdecken.
- Personensicherheit geht immer vor: Fluchttüren öffnen im Notfall und sind Fail-Safe.
