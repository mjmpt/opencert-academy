---
id: cissp-l-1.6
exam: isc2-cissp
lang: de
title: "Richtlinien, Standards, Verfahren, Leitlinien und Baselines"
summary: "Die Dokumentenhierarchie, wer welche Ebene genehmigt, wie sie zusammenhängen und wie Sie sie aktuell halten."
---

## Szenario

Ein Startup im Bereich Gesundheitstechnologie ist innerhalb von zwei Jahren von 20 auf 300 Mitarbeitende gewachsen. Bei einem Kundenaudit verlangt der Prüfer Einsicht in die „Informationssicherheitsrichtlinie“, den „Passwortstandard“ und das „Verfahren zum Entzug von Zugriffsrechten“. Das Startup legt ein einziges 40-seitiges Dokument vor, das übergeordnete Absichten, konkrete Einstellungen, Schritt-für-Schritt-Screenshots und persönliche Ratschläge vermischt. Niemand weiß, welche Teile verpflichtend sind, wer sie genehmigt hat oder wann sie zuletzt überprüft wurden. Der Prüfer verfasst eine Feststellung. Der neue Sicherheitsmanager wird beauftragt, die Dokumentation neu aufzubauen, sodass Geschäftsleitung, Administratoren und reguläre Mitarbeitende jeweils genau das erhalten, was sie benötigen.

## Was Sie wissen müssen

### Die Dokumentenhierarchie

Sicherheitsdokumentation bildet Schichten. Jede Schicht beantwortet eine andere Frage für eine andere Zielgruppe.

| Ebene | Beantwortete Frage | Verpflichtend? | Zielgruppe | Stabilität |
|---|---|---|---|---|
| Richtlinie (Policy) | Was fordert die Organisation und warum? | Ja | Alle, genehmigt durch die Geschäftsleitung | Ändert sich selten |
| Standard | Welche konkrete Technologie, Einstellung oder Maßnahme muss genutzt werden? | Ja | IT- und Sicherheitspersonal | Ändert sich mit der Technologie |
| Baseline | Welche Mindestkonfiguration gilt für eine Systemklasse? | Ja | Administratoren | Aktualisierung bei Versionswechseln |
| Verfahren (Procedure) | Was sind die genauen Schritte zur Ausführung einer Aufgabe? | Ja, wenn die Aufgabe ausgeführt wird | Operatives Personal | Ändert sich häufig |
| Leitlinie (Guideline) | Welche Empfehlungen helfen bei der guten Umsetzung? | Nein, empfohlen | Alle | Flexibel |

Richtlinien sind allgemein gehalten und kurz. Eine Richtlinie besagt beispielsweise: „Der Zugriff auf vertrauliche Daten muss vom Dateneigentümer genehmigt und regelmäßig überprüft werden.“ Ein Standard besagt: „Genehmigungen erfolgen über das Zugriffsanforderungsformular, und Überprüfungen finden vierteljährlich statt.“ Ein Verfahren führt einen Administrator Schritt für Schritt durch das Entfernen eines Kontos im Verzeichnisdienst.

### Arten von Richtlinien

- **Organisatorische (Programm-)Richtlinie**: legt Zweck, Geltungsbereich und Befugnisse des Sicherheitsprogramms fest und wird von der obersten Leitung unterzeichnet.
- **Themenspezifische Richtlinie**: deckt ein bestimmtes Thema ab, etwa zulässige Nutzung, mobiles Arbeiten, Mobilgeräte oder Verschlüsselung.
- **Systemspezifische Richtlinie**: gilt für ein einzelnes System oder eine Systemklasse, etwa die Lohnabrechnungsplattform.

Richtlinien sollten angeben, für wen sie gelten, was gefordert wird, wer die Einhaltung durchsetzt, welche Folgen ein Verstoß hat und wie Ausnahmen beantragt werden.

### Wirksame Richtlinien verfassen

- Klare Sprache und kurze Anforderungssätze („muss“, „darf nicht“).
- Eindeutiger Geltungsbereich und klare Zuständigkeiten.
- Verknüpfung mit Geschäftszielen und gesetzlichen Pflichten.
- Genehmigung durch eine befugte Instanz, Kommunikation an alle Betroffenen und Bestätigung durch die Mitarbeitenden.
- Durchsetzung mit Konsequenzen, die Personalabteilung und Rechtsabteilung mittragen müssen.
- Überprüfung mindestens jährlich sowie nach größeren Änderungen oder Vorfällen.

### Schrittweiser Aufbau des Dokumentenwerks

1. Bedarf ermitteln: Gesetz, Vertrag, Risiko, Auditfeststellung oder Vorfall.
2. Entwurf unter Einbindung von Rechtsabteilung, Personalwesen, IT und Fachbereichen erstellen.
3. Prüfen und überarbeiten.
4. Genehmigung durch das zuständige Gremium einholen.
5. Veröffentlichen und schulen.
6. Einhaltung messen und Ausnahmen steuern.
7. Überprüfen und außer Kraft setzen oder aktualisieren.

### Ausnahmen und Verzichtserklärungen

Manchmal lässt sich eine Vorgabe nicht einhalten. Eine dokumentierte Ausnahme benennt die Anforderung, den Grund, das akzeptierte Risiko, die Ausgleichsmaßnahmen, den Verantwortlichen und ein Ablaufdatum. Ausnahmen werden nachverfolgt und überprüft. Eine Ausnahme ohne Enddatum wird zu einer dauerhaften, unsichtbaren Sicherheitslücke.

### Baselines

Eine Baseline definiert die sichere Mindestkonfiguration für einen Systemtyp, zum Beispiel ein Server-Betriebssystem, eine Datenbank oder ein Netzwerkgerät. Branchenbenchmarks wie von CIS oder Härtungsleitfäden der Hersteller sind gängige Ausgangspunkte. Durch Tailoring wird die Baseline an die Anforderungen der Organisation angepasst, und Abweichungen werden dokumentiert. Baselines verknüpfen Richtlinien mit dem Konfigurationsmanagement und erleichtern die Bereitstellung von Auditnachweisen.

### Gesetze und Vorschriften prägen den Inhalt

Einige Richtlinien sind gesetzlich oder vertraglich vorgeschrieben, etwa zur Meldung von Datenschutzverletzungen oder zur Aufbewahrung von Unterlagen. Verweisen Sie auf die jeweilige Quelle, damit der Richtlinienverantwortliche bei einer Regeländerung weiß, welche Dokumente aktualisiert werden müssen.

## So funktioniert es in der Praxis

### Die 40 Seiten des Startups neu strukturieren

1. Listen Sie jede Aussage im Dokument auf und markieren Sie sie als Absicht, Anforderung, Einstellung, Arbeitsschritt oder Ratschlag.
2. Überführen Sie Absichten in eine zwei- bis vierseitige Informationssicherheitsrichtlinie.
3. Überführen Sie Anforderungen in thematische Standards: Authentifizierung, Verschlüsselung, Protokollierung, Aufbewahrung, Drittanbieter.
4. Überführen Sie Einstellungen in Baselines, jeweils eine pro Plattform.
5. Überführen Sie Arbeitsschritte in Verfahren im Verantwortungsbereich der jeweiligen Teams.
6. Sammeln Sie Ratschläge in Leitlinien, etwa einem Merkblatt zur Nutzung von Passwortmanagern.

Eine kompakte Nachverfolgbarkeitstabelle hält das Regelwerk konsistent.

| Richtlinienaussage | Standard | Baseline | Verfahren |
|---|---|---|---|
| Zugriff auf Patientendaten ist auf den Bedarf beschränkt und wird überprüft | Zugriffskontroll-Standard v2.1 | Baseline für Verzeichnisgruppennamen und MFA | Runbook für die vierteljährliche Zugriffsüberprüfung |
| Daten bei Übertragung und im Ruhezustand sind verschlüsselt | Kryptografie-Standard v1.4 | TLS-Konfigurations-Baseline | Verfahren zur Zertifikatserneuerung |
| Ausscheidende Mitarbeitende verlieren den Zugriff sofort | Standard für Ein-, Um- und Austritte | Baseline für Kontolebenszyklus-Automatisierung | Austritts-Checkliste für Führungskräfte |

### Beispiel für einen Ausnahmedatensatz

```
Ausnahme-ID:         EX-0231
Anforderung:         MFA auf allen Admin-Konsolen (Access Control Standard 4.2)
System:              Legacy-Laborsteuerung, keine MFA-Unterstützung
Akzeptiertes Risiko: Mittel, geprüft durch CISO
Ausgleichsmaßnahmen: Dedizierter Jump-Host mit MFA, Konsole nur darüber erreichbar,
                     Sitzungsaufzeichnung, vierteljährliche Überprüfung
Verantwortlicher:    Leiter Laborbetrieb
Ablaufdatum:         2027-03-31 (Austausch der Steuerung, Projekt PRJ-88)
```

### Überprüfungszyklus

Ein Kalender führt jedes Dokument mit Verantwortlichem, Genehmigungsdatum und nächster Prüfung auf. Außerplanmäßige Auslöser sind ein schwerwiegender Vorfall, eine Fusion, eine neue Vorschrift oder eine neue Technologie. Eine Versionshistorie hält fest, was geändert wurde und wer die Änderung genehmigt hat. Außer Kraft gesetzte Dokumente werden für Audits archiviert.

## Häufige Fehler

- **Ebenen vermischen.** Eine Richtlinie voller technischer Befehle veraltet schnell und verwirrt die Geschäftsleitung.
- **Richtlinien ohne Genehmigung oder Lesebestätigung.** Ein nicht genehmigtes Dokument hat keine Autorität, und ein ungelesenes wird nicht befolgt.
- **Fehlende Durchsetzung.** Regeln ohne Konsequenzen oder Überwachung sind bloße Wünsche.
- **Dauerhafte Ausnahmen.** Legen Sie stets ein Ablaufdatum und Ausgleichsmaßnahmen fest.
- **Leitlinien als verpflichtend behandeln.** Leitlinien sind Empfehlungen, und in der Prüfung wird erwartet, dass Sie den Unterschied kennen.
- **Vorlagen unverändert übernehmen.** Richtlinien müssen zu Risiko, Kultur und Rechtsrahmen der Organisation passen.

## Prüfungsschwerpunkt

- Ordnen Sie eine vorgegebene Aussage als Richtlinie, Standard, Baseline, Verfahren oder Leitlinie ein.
- Wissen Sie, dass die Geschäftsleitung Richtlinien genehmigt und dafür rechenschaftspflichtig ist.
- Erkennen Sie den Nutzen der Anpassung (Tailoring) einer Baseline und der Dokumentation von Abweichungen.
- Verstehen Sie den Lebenszyklus einer Richtlinie: Bedarf, Entwurf, Genehmigung, Kommunikation, Durchsetzung, Überprüfung.
- Wählen Sie Antworten, die Dokumente an Geschäftszielen und gesetzlichen Pflichten ausrichten.

## Zusammenfassung

- Eine Richtlinie formuliert verbindliche Absichten. Standards, Baselines und Verfahren konkretisieren sie. Leitlinien geben Empfehlungen.
- Die Geschäftsleitung genehmigt Richtlinien und setzt sie durch; Mitarbeitende bestätigen deren Kenntnisnahme.
- Baselines definieren eine prüfbare, sichere Mindestkonfiguration.
- Ausnahmen erfordern Risikoakzeptanz, Ausgleichsmaßnahmen und ein Enddatum.
- Überprüfen Sie Dokumente nach Kalender sowie nach Auslösern wie Vorfällen oder Gesetzesänderungen.
- Halten Sie die Ebenen getrennt, damit jede Zielgruppe genau das findet, was sie braucht.
