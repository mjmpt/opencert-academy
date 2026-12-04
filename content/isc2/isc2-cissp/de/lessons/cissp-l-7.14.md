---
id: cissp-l-7.14
exam: isc2-cissp
lang: de
title: "Physische Sicherheit implementieren und verwalten"
summary: "Täglicher Betrieb der physischen Perimeter- und Innensicherheit: Barrieren, Beleuchtung, Überwachung, Zutrittskontrollsysteme, Wachpersonal, Schlösser, Einbruchserkennung, Besuchermanagement, Überwachung und Tests."
---

## Szenario

Ein von einem Pharmaunternehmen beauftragtes Red Team gelangt in weniger als 20 Minuten in das Forschungsgebäude. Ein Tester folgt Mitarbeitenden mit zwei Kaffeebechern in der Hand durch den Personaleingang. Ein weiterer findet nahe der Laderampe eine Brandschutztür, die mit einem Keil offengehalten wird. Im Inneren verfügt ein Labor mit sensiblen Forschungsdaten zwar über einen Ausweisleser, doch der Türalarm wurde abgeschaltet, weil er „ständig ausgelöst hat“. Die Kameras zeichneten alles auf, aber niemand sah sich das Videomaterial an, bis der Bericht eintraf. Der Sicherheitsleiter des Standorts hat Kontrollen auf dem Papier; das Problem ist die tägliche Umsetzung. Diese Lektion behandelt die Implementierung und Verwaltung physischer Sicherheit als tägliche Praxis.

## Was Sie wissen müssen

### Perimeterkontrollen

- **Zäune und Mauern** legen die Grundstücksgrenze fest und verzögern Eindringlinge; Höhe und Aufsätze (wie Übersteigschutz) bestimmen, wie stark die Verzögerung ausfällt.
- **Tore** steuern die Ein- und Ausfahrt von Fahrzeugen sowie den Zutritt von Personen; sie sind besetzt oder über eine Zutrittskontrolle automatisiert.
- **Poller und Barrieren** hindern Fahrzeuge daran, Gebäude zu erreichen.
- **Beleuchtung** schreckt ab und unterstützt Kameras; sie muss Zugänge und Eingänge ohne tote Winkel abdecken und regelmäßig gewartet werden.
- **Videoüberwachung**: Kameras (CCTV) zur Abdeckung von Eingängen, Perimetern und kritischen Bereichen, mit ausreichend langer Aufbewahrungsdauer für Untersuchungen sowie Überwachung oder Analytik, die Alarme auslöst.
- **Perimetereinbruchserkennung**: Sensoren an Zäunen sowie Bewegungserkennung auf offenen Flächen.

### Gebäude- und interne Kontrollen

- **Zutrittskontrollsysteme**: Ausweise, PINs und Biometrie mit Zutrittsstufen nach Zone und Zeit; Protokollierung jedes Zutrittsversuchs.
- **Personenschleusen** (Mantraps) und Drehkreuze, um **Tailgating** (unbemerktes Mitgehen hinter einer berechtigten Person) und **Piggybacking** (Mitgehen mit Einwilligung der berechtigten Person) zu verhindern.
- **Schlösser**: mechanische Schlösser mit Schlüsselverwaltung, Kombinations- und elektronische Schlösser; Schließanlagen mit Hauptschlüsseln erfordern eine strenge Verwaltung.
- **Türalarme**: Alarme bei gewaltsamem Öffnen und bei zu lange offen stehenden Türen.
- **Einbruchserkennung im Innenbereich**: Bewegungsmelder, Glasbruchsensoren sowie Kontaktsensoren an Türen und Fenstern.
- **Wachpersonal**: kann Situationen beurteilen, auf Vorfälle reagieren und abschreckend wirken; benötigt Schulungen, klare Dienstanweisungen und Aufsicht. Für Perimeterstreifen werden mitunter auch Diensthunde eingesetzt.
- **Besuchermanagement**: Registrierung, Ausweiskontrolle, sichtbar getragene Besucherausweise, Begleitung, Abmeldung und Rückgabe des Ausweises.

### Fail-Safe und Fail-Secure

Fällt die Stromversorgung oder ein Steuerungssystem aus, geht ein elektrisches Schloss entweder in den Zustand **Fail-Safe** (entriegelt) oder **Fail-Secure** (bleibt verriegelt). NIST beschreibt Fail-Secure als einen Modus, in dem Sicherheitskontrollen bei einem Ausfall wirksam bleiben. Türen auf Fluchtwegen müssen Personen das Verlassen des Gebäudes ermöglichen; daher verlangen Brandschutz- und Lebenssicherheitsvorschriften, dass sie im Fail-Safe-Modus arbeiten oder von innen jederzeit frei geöffnet werden können. Türen zu Bereichen, die nicht als Fluchtweg dienen, etwa Lagerräume oder Käfige, können Fail-Secure ausgelegt werden.

### Erkennen, Verzögern und Reagieren im Betrieb

Physische Kontrollen wirken als Gesamtsystem. Barrieren **verzögern**, Sensoren und Kameras **erkennen**, und Wachpersonal oder Polizei **reagieren**. Dieses System zu betreiben bedeutet sicherzustellen, dass jeder Teil täglich funktioniert: Alarme werden bearbeitet, Kameras arbeiten und werden überwacht, Türen schließen und verriegeln zuverlässig, und Reaktionszeiten sind bekannt.

### Verwaltung des Programms

| Aktivität | Zweck |
|---|---|
| Zutrittsüberprüfungen | Nicht mehr benötigte Ausweisberechtigungen entfernen; Hochsicherheitszonen häufiger prüfen |
| Alarmmanagement | Ursachen von Fehlalarmen beheben, statt Alarme abzuschalten |
| Streifengänge und Inspektionen | Offengehaltene Türen, defekte Schlösser und ausgefallene Beleuchtung erkennen |
| Funktionsprüfungen der Kameras | Bestätigen, dass Kameras aufzeichnen, korrekt ausgerichtet sind und Aufnahmen für den festgelegten Zeitraum speichern |
| Schlüssel- und Ausweisverwaltung | Inventarisierung, Ausgabe und Rücknahme; verlorene Ausweise sofort deaktivieren |
| Tests | Red-Team-Besuche, Tailgating-Tests, Alarmreaktionsübungen |
| Sensibilisierung | Mitarbeitende sprechen Personen ohne sichtbaren Ausweis an und melden offengehaltene Türen |
| Kennzahlen | Alarme bei gewaltsamem Öffnen und offen stehenden Türen, Reaktionszeiten, Ergebnisse von Tailgating-Tests |

### Integration mit der logischen Sicherheit

Physische Zutrittssysteme sind ebenfalls IT-Systeme: Controller, Server und Kameras im Netzwerk benötigen Patching, Segmentierung, starke Zugangsdaten und Protokollierung. Werden Ausweisdaten mit IT-Protokollen kombiniert, lassen sich Anomalien erkennen, etwa eine Remote-Anmeldung einer Person, die gleichzeitig laut Ausweis im Gebäude eingecheckt ist.

### Besucher- und Auftragnehmermanagement in der Praxis

Besucher und Auftragnehmer sind ein häufiger Einstiegspunkt für Eindringlinge, da Mitarbeitende in diesen Bereichen an fremde Personen gewöhnt sind. Ein guter Prozess gleicht die Identität mit einem vorab registrierten Besuch ab, gibt einen datierten Ausweis aus, der sich optisch deutlich von Mitarbeiterausweisen unterscheidet, weist eine namentlich benannte Begleitperson für eingeschränkte Zonen zu und zieht den Ausweis beim Verlassen wieder ein. Auftragnehmer mit häufigen Besuchen erhalten zeitlich begrenzte, an ihren Vertrag gebundene Berechtigungen, die von der beauftragenden Führungskraft überprüft werden, und werden in Standortregeln wie Clean Desk und Fotografierverbote eingewiesen.

## So funktioniert es in der Praxis

### Korrekturmaßnahmen des Pharmaunternehmens

```text
Tailgating:          Drehkreuze mit Anti-Tailgate-Sensoren am Personaleingang;
                     Sensibilisierungskampagne: „Ein Ausweis, eine Person“; monatliche Testbesuche
Offene Brandschutztür: Alarm für offen stehende Tür nach 30 Sekunden an die Sicherheitszentrale;
                     Streifenkontrollen alle 2 Stunden; Brandschutztür bleibt für die Flucht Fail-Safe
Labortüralarm:       Ursache gefunden (Türschließer zu schwach) und behoben; Alarm wieder aktiviert;
                     Fehlalarme wöchentlich ausgewertet statt abgeschaltet
Kameras:             Analytik alarmiert bei offen stehender Tür und Bewegung außerhalb der Arbeitszeiten;
                     Operator prüft Alarme live; Aufnahmen werden 30 Tage aufbewahrt
Zutrittskontrolle:   vierteljährliche Überprüfung der Laborzutritte durch Laborleitungen;
                     Ausweis-Controller in segmentiertes Netzwerk mit Patching und SIEM-Protokollierung verlagert
```

### Messung der Verbesserung

Nach drei Monaten gelingen Tailgating-Tests nur noch 2 von 20 Mal statt 17 von 20 Mal, Alarme wegen offen stehender Türen sinken nach den Türreparaturen um 60 Prozent, und jeder Laboralarm wird innerhalb von vier Minuten beantwortet.

## Häufige Fehler

- **Alarme wegen Fehlalarmen abschalten.** Beheben Sie die Ursache; ein stummgeschalteter Alarm schützt nichts.
- **Kameras, die niemand ansieht.** Aufzeichnungen helfen bei Untersuchungen; Erkennung erfordert Live-Überwachung oder Analytik.
- **Sich an belebten Türen allein auf Ausweise verlassen.** Tailgating umgeht sie; ergänzen Sie Drehkreuze, Personenschleusen und Sensibilisierung.
- **Fluchttüren als Fail-Secure auslegen.** Die Lebenssicherheit erfordert freien Ausgang.
- **Vergessen, dass physische Sicherheitssysteme IT-Systeme sind.** Controller und Kameras benötigen Patching und Segmentierung.
- **Zutrittsstufen nicht überprüfen.** Ausweisberechtigungen häufen sich wie IT-Berechtigungen an.

## Prüfungsschwerpunkt

- Perimeter- und interne Kontrollen für einen Standort auswählen und ihre Rollen bei Abschreckung, Erkennung, Verzögerung und Reaktion erklären.
- Tailgating und Piggybacking sowie die Gegenmaßnahmen erläutern.
- Fail-Safe oder Fail-Secure für eine Tür auswählen und begründen.
- Den täglichen Betrieb, Tests und Kennzahlen eines Programms für physische Sicherheit beschreiben.

## Zusammenfassung

- Perimeterkontrollen grenzen ab, schrecken ab und verzögern; interne Kontrollen begrenzen Bewegungen nach Zonen.
- Personenschleusen, Drehkreuze und Sensibilisierung verhindern Tailgating und Piggybacking.
- Wachpersonal bringt Urteilsvermögen und Reaktion ein; Kameras müssen überwacht werden, um zu erkennen und nicht nur aufzuzeichnen.
- Fluchttüren arbeiten Fail-Safe; sicherheitsrelevante Bereiche ohne Fluchtweg können Fail-Secure sein.
- Betreiben Sie das Programm aktiv: Zutrittsüberprüfungen, Alarmmanagement, Streifengänge, Tests und Kennzahlen.
- Physische Sicherheitssysteme sind vernetzte IT-Systeme und brauchen denselben Schutz.
