---
id: ccsp-l-6.2
exam: isc2-ccsp
lang: de
title: "Datenschutzfragen in der Cloud"
summary: "Wie Datenschutz im Cloud Computing greift: vertragliche gegenüber gesetzlich regulierten privaten Daten, länderspezifische Gesetzgebung, Unterschiede zwischen Rechtsräumen, Datenschutzprinzipien und -standards wie ISO/IEC 27018 und DSGVO-Grundsätze sowie Datenschutz-Folgenabschätzungen."
---

## Szenario

Ein Unternehmen für eine Gesundheits- und Fitness-App speichert Trainingseinheiten, Herzfrequenzdaten und Zahlungsdetails der Nutzer in einer Public Cloud und nutzt ein Analyse-SaaS. Es expandiert von Europa nach Brasilien und in die Vereinigten Staaten. Der Datenschutzbeauftragte muss klären: Welche Daten sind gesetzlich reguliert, welche nur vertraglich geschützt, welche Gesetze gelten in jedem Markt, was muss der Cloud-Anbieter als Auftragsverarbeiter leisten und ob die neue Funktion zur Auswertung von Herzfrequenzdaten eine Datenschutz-Folgenabschätzung erfordert.

## Was Sie wissen müssen

### Arten privater Daten

- **Gesetzlich regulierte private Daten**: durch Gesetze geschützt, etwa personenbezogene Daten nach DSGVO oder LGPD, Gesundheitsdaten nach Gesundheitsdatenschutzgesetzen sowie Finanzdaten nach Branchenvorschriften. Pflichten gelten unabhängig von Verträgen.
- **Vertraglich geschützte private Daten**: geschützt, weil Verträge dies festlegen, etwa vertrauliche Kundendaten oder Kartendaten nach PCI DSS (einem vertraglich durchgesetzten Branchenstandard). Pflichten ergeben sich aus Vereinbarungen.

Viele Datensätze fallen in beide Kategorien.

### Datenschutzprinzipien

Die meisten Datenschutzgesetze teilen gemeinsame Grundsätze, wie sie sich in der DSGVO finden: **Rechtmäßigkeit, Verarbeitung nach Treu und Glauben, Transparenz**, **Zweckbindung**, **Datenminimierung**, **Richtigkeit**, **Speicherbegrenzung**, **Integrität und Vertraulichkeit** sowie **Rechenschaftspflicht**. Betroffene Personen haben Rechte wie Auskunft, Berichtigung, Löschung, Einschränkung der Verarbeitung, Datenübertragbarkeit und Widerspruch. Einige Datenarten (Gesundheitsdaten, biometrische Daten, Daten von Kindern) erfordern besonderen Schutz.

### Rollen

- **Verantwortlicher (Data Controller)**: entscheidet über Zwecke und Mittel der Verarbeitung personenbezogener Daten (das App-Unternehmen).
- **Auftragsverarbeiter (Data Processor)**: verarbeitet Daten im Auftrag des Verantwortlichen (der Cloud-Anbieter, das Analyse-SaaS).
- **Unterauftragsverarbeiter (Sub-Processor)**: ein Dienstleister des Auftragsverarbeiters.
- **Betroffene Person (Data Subject)**: die Person, auf die sich die Daten beziehen.

Verantwortliche dürfen nur Auftragsverarbeiter einsetzen, die hinreichende Garantien bieten, mit Verträgen (Auftragsverarbeitungsverträgen), die Weisungsbindung, Vertraulichkeit, Sicherheit, Unterauftragsverarbeiter, Unterstützung bei Betroffenenrechten und Vorfällen, Löschung oder Rückgabe von Daten sowie Audits regeln.

### Länderspezifische Gesetzgebung und Unterschiede zwischen Rechtsräumen

- **EU und EWR**: DSGVO, mit strengen Übermittlungsregeln (Angemessenheitsbeschlüsse, Standardvertragsklauseln) und 72-Stunden-Meldefrist bei Datenschutzverletzungen an Aufsichtsbehörden.
- **Brasilien**: LGPD, ähnliche Grundsätze, eine nationale Datenschutzbehörde, Rechtsgrundlagen einschließlich Einwilligung und berechtigtem Interesse.
- **Vereinigte Staaten**: kein einheitliches Bundesgesetz; stattdessen Branchen- und Sektorgesetze (HIPAA für Covered Entities und Business Associates, GLBA für Finanzinstitute, COPPA für Kinder) sowie Gesetze auf Ebene der Bundesstaaten wie das Verbraucherschutzgesetz zum Datenschutz in Kalifornien.
- **Andere Regionen** haben eigene Gesetze, teilweise mit Vorgaben zur Datenlokalisierung.

Unterschiede betreffen unter anderem die Definition personenbezogener Daten, zulässige Rechtsgrundlagen, Anforderungen an Einwilligungen, Meldefristen und Übermittlungsbeschränkungen.

### Standards

- **ISO/IEC 27018**: Leitfaden zum Schutz personenbezogener Daten in Public Clouds, die als Auftragsverarbeiter agieren (Einwilligung zur Nutzung, Transparenz, keine Nutzung von Daten zu Marketingzwecken ohne Einwilligung, Rückgabe und Löschung).
- **ISO/IEC 27701**: Erweiterung von ISO/IEC 27001 um das Management von Datenschutzinformationen.
- **NIST Privacy Framework**: unterstützt Organisationen beim Management von Datenschutzrisiken mit Funktionen ähnlich dem Cybersecurity Framework.

### Datenschutz-Folgenabschätzung

Eine **Datenschutz-Folgenabschätzung (DSFA, englisch PIA oder DPIA)** beschreibt die Verarbeitung, bewertet Erforderlichkeit und Verhältnismäßigkeit, identifiziert Risiken für betroffene Personen und plant Abhilfemaßnahmen; nach der DSGVO ist sie bei voraussichtlich hohem Risiko vorgeschrieben. Neue Technologien, umfangreiche Verarbeitung von Gesundheitsdaten und Profiling erfordern meist eine solche Prüfung.

### Grenzüberschreitende Übermittlungen in der Praxis

Verlassen personenbezogene Daten die EU oder den EWR, verlangt die DSGVO einen Übermittlungsmechanismus: einen Angemessenheitsbeschluss für das Zielland, Standardvertragsklauseln samt Transfer Impact Assessment, verbindliche interne Datenschutzvorschriften (Binding Corporate Rules) oder eine eng begrenzte Ausnahmeregelung. Auch Support-Zugriffe aus anderen Ländern sowie Unterauftragsverarbeiter im Ausland gelten als Übermittlungen. Führen Sie ein Verzeichnis der Übermittlungen je Anbieter samt genutztem Mechanismus und ergänzenden Maßnahmen wie einer Verschlüsselung mit in der EU gehaltenen Schlüsseln. Ähnliche Übermittlungsregeln bestehen in Brasiliens LGPD und anderen Gesetzen mit jeweils eigenen Mechanismen.

### Datenschutz und Sicherheit im Zusammenspiel

Sicherheit schützt Daten vor unbefugtem Zugriff; Datenschutz begrenzt zusätzlich, was befugte Stellen mit ihnen tun dürfen. Ein System kann technisch sicher sein und dennoch gegen Datenschutzregeln verstoßen, etwa wenn Daten ohne Rechtsgrundlage für einen neuen Zweck genutzt werden. Prüfen Sie daher nicht nur neue Systeme, sondern auch neue Verwendungszwecke gemeinsam mit dem Datenschutzteam.

### Ein Praxisbeispiel: die Daten einer Person nachverfolgen
Eine hilfreiche Übung besteht darin, einen einzelnen realen Kundendatensatz auszuwählen und seinen Weg zu verfolgen. Er beginnt im Web-Anmeldeformular, landet in der Produktionsdatenbank, wird in das CRM kopiert, nächtlich an den Analyseanbieter exportiert und taucht in Support-Tickets sowie Backups auf. An jeder Station braucht es eine Antwort auf dieselben Fragen: Wer ist der Verantwortliche, wer ist der Auftragsverarbeiter, in welchem Land liegen die Daten, wie lange werden sie aufbewahrt und wie würde ein Löschantrag diese Stelle erreichen. Teams, die diese Übung einmal im Jahr durchführen, stoßen meist auf mindestens eine Kopie, die niemand auf der Liste hatte, häufig einen alten Export in einem Storage-Bucket.

## So funktioniert es in der Praxis

Der Plan des Datenschutzbeauftragten:

1. **Klassifizierung**: Herzfrequenz- und Trainingsdaten als gesundheitsbezogene personenbezogene Daten (reguliert, besonderer Schutz in der EU); Zahlungsdetails durch den Zahlungsdienstleister abgewickelt (vertraglich, PCI DSS), wobei nur Tokens gespeichert werden.
2. **Auftragsverarbeiter**: Auftragsverarbeitungsverträge mit dem Cloud-Anbieter und dem Analyse-SaaS; die Analyse erhält ausschließlich pseudonymisierte IDs und aggregierte Kennzahlen; das ISO/IEC 27018-Zertifikat des Anbieters wird geprüft.
3. **Rechtsräume**: Daten von EU-Nutzern in EU-Regionen; Daten brasilianischer Nutzer möglichst in einer brasilianischen Region mit LGPD-konformen Hinweisen; US-Nutzer durch bundesstaatliche Hinweise abgedeckt und, da das Unternehmen keine HIPAA Covered Entity ist, soweit anwendbar durch Vorschriften für Gesundheitsdaten von Verbrauchern (von der Rechtsabteilung bestätigt).
4. **DSFA** für die Herzfrequenzauswertung: Zweck, Rechtsgrundlage (ausdrückliche Einwilligung für Gesundheitsdaten), Datenminimierung (keine Rohdaten in der Analyse), Aufbewahrung (Rohdaten 24 Monate), Nutzerkontrollen (Deaktivieren, Löschen) sowie Risikominderungen; mit Auflagen genehmigt.
5. **Bearbeitung von Betroffenenrechten**: Selbstbedienungsfunktion für Export und Löschung in der App, innerhalb von 30 Tagen per API an das Analyse-SaaS weitergegeben.

Beispiel eines Risikoeintrags aus der DSFA:

```
Risiko: Re-Identifikation von Nutzern anhand von Herzfrequenzmustern beim Analyseanbieter
Eintrittswahrscheinlichkeit: mittel | Auswirkung: hoch
Maßnahme: nur Tagesaggregate teilen, Geräte-IDs entfernen, vertragliches Verbot der Re-Identifikation
Restrisiko: niedrig (akzeptiert durch DSB, 2026-11-20)
```

### Privacy by Design

Verankern Sie Datenschutz von Anfang an in Systemen: weniger erheben, kürzer speichern, früh pseudonymisieren, Nutzern Kontrollmöglichkeiten geben und standardmäßig die datenschutzfreundlichsten Einstellungen wählen. Solche Entscheidungen sind einfacher als eine nachträgliche Anpassung nach einer behördlichen Anfrage.

## Häufige Fehler

- **Alle privaten Daten gleich behandeln.** Regulierte und vertragliche Daten begründen unterschiedliche Pflichten.
- **Keine Auftragsverarbeitungsverträge mit Anbietern.** In vielen Rechtsräumen gesetzlich vorgeschrieben. Schließen Sie diese ab.
- **Unterschiede zwischen Rechtsräumen ignorieren.** Einwilligungs- und Meldepflichten variieren. Passen Sie sich je Markt an.
- **Vollständige personenbezogene Daten an die Analyse senden.** Minimieren und pseudonymisieren Sie vorab.
- **Die DSFA bei Gesundheitsdaten oder Profiling auslassen.** Aufsichtsbehörden erwarten sie. Prüfen Sie vor dem Start.
- **Löschung erreicht Auftragsverarbeiter nicht.** Betroffenenanträge bleiben unvollständig. Leiten Sie Löschungen weiter.

## Prüfungsschwerpunkt

- Vertragliche und gesetzlich regulierte private Daten unterscheiden.
- Datenschutzprinzipien und Betroffenenrechte anwenden.
- Pflichten von Verantwortlichen, Auftragsverarbeitern und Unterauftragsverarbeitern erläutern.
- Länderspezifische Datenschutzgesetze und Übermittlungsregeln vergleichen.
- ISO/IEC 27018 sowie PIAs bzw. DSFAs einsetzen.

## Zusammenfassung

- Private Daten sind durch Gesetz, durch Vertrag oder durch beides geschützt.
- Gemeinsame Prinzipien: Transparenz, Zweckbindung, Minimierung, Speicherbegrenzung, Sicherheit, Rechenschaftspflicht.
- Verantwortliche bleiben rechenschaftspflichtig; Auftragsverarbeiter handeln auf Grundlage von Verträgen.
- Gesetze unterscheiden sich je Land; gestalten Sie Lösungen je Rechtsraum.
- DSFAs und Privacy by Design senken Risiken vor der Einführung.
