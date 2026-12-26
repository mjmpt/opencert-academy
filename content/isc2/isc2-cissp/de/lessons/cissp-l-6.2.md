---
id: cissp-l-6.2
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-6.2
lang: de
title: Tests von Sicherheitskontrollen durchführen
summary: 'Die wichtigsten Techniken für Kontrolltests: Schwachstellenbewertung, Penetrationstests, Protokollprüfungen, synthetische Transaktionen,
  Code-Reviews, Missbrauchsfälle, Abdeckungsanalyse, Schnittstellentests, Breach and Attack Simulation und Compliance-Prüfungen.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/115/final
  title: SP 800-115, Technical Guide to Information Security Testing and Assessment (NIST)
  checked: 2026-11-25
  expect:
  - information security testing
- url: https://csrc.nist.gov/glossary/term/penetration_testing
  title: Penetration testing (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - penetration
- url: https://owasp.org/www-project-web-security-testing-guide/
  title: Web Security Testing Guide (OWASP)
  checked: 2026-11-25
  expect:
  - testing guide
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
Ein Gesundheitsdienstleister startet nächsten Monat ein Patientenportal. Der Projektleiter bittet das Sicherheitsteam vor dem Produktivstart um „einen Pen-Test“. Die Sicherheitsleiterin erklärt, dass ein einzelner Test nicht jede Frage beantworten kann. Ein Penetrationstest zeigt, was ein Angreifer in wenigen Tagen erreichen könnte, beweist aber nicht, dass Protokolle gesichtet werden, das Portal nachts erreichbar bleibt, der Code frei von Injection-Fehlern ist oder die Konfiguration dem Härtungsstandard entspricht. Sie schlägt ein Bündel von Techniken vor, die jeweils danach ausgewählt sind, was sie nachweisen können, sowie einen Plan für die verbleibenden vier Wochen.
:::

## Was Sie wissen müssen

### Schwachstellenbewertung

Eine **Schwachstellenbewertung** (Vulnerability Assessment) erkennt bekannte Schwachstellen, meist mithilfe automatisierter Scanner, die Systeme mit Schwachstellendatenbanken und Konfigurationsprüfungen abgleichen. Scans können **unauthentifiziert** (die Außensicht) oder **authentifiziert** (mit Zugangsdaten, wodurch fehlende Patches und schwache Einstellungen zuverlässiger erkannt werden) ablaufen. Scanner erzeugen Fehlalarme, weshalb Ergebnisse validiert und priorisiert werden müssen. Eine Bewertung findet und bewertet Schwachstellen; sie nutzt sie nicht aus.

### Penetrationstests

Ein **Penetrationstest** simuliert einen Angreifer, der versucht, Schwachstellen auszunutzen, um definierte Ziele zu erreichen. NIST SP 800-115 beschreibt die Phasen: **Planung** (Umfang, Rules of Engagement), **Erkundung (Discovery)** (Informationsbeschaffung und Schwachstellenanalyse), **Angriff** (Ausnutzung, Rechteerweiterung, Lateral Movement) und **Berichterstattung**. Wissensstufen:

| Testtyp | Wissen des Testers | Simuliert |
|---|---|---|
| Black Box (kein Vorwissen) | Nichts außer dem Zielnamen | Externen Angreifer |
| Gray Box (Teilwissen) | Einige Dokumentationen oder ein Benutzerkonto | Angreifer mit erstem Zugriff oder Innentäter mit begrenzten Rechten |
| White Box (Vollwissen) | Architektur, Code, Zugangsdaten | Gründliche Prüfung in begrenzter Zeit |

Auch das Wissen der Belegschaft variiert: Bei einem **Blind-Test** wissen die Tester wenig; bei einem **Double-Blind-Test** wissen auch die Verteidiger nicht, dass ein Test läuft, was Erkennung und Reaktion prüft. **Red-Team**-Übungen gehen noch weiter und verfolgen Ziele verdeckt über Wochen, während ein **Blue Team** verteidigt und ein **Purple-Team**-Ansatz Ergebnisse in Echtzeit teilt, um die Erkennung zu verbessern.

### Protokollprüfungen

Die Prüfung von Protokollen testet, ob Überwachungskontrollen funktionieren: Werden die richtigen Ereignisse protokolliert, zentral gesammelt, Alarme ausgelöst und reagiert jemand darauf? Eine Protokollprüfung nach einem Penetrationstest ist besonders wertvoll: Hat es überhaupt jemand bemerkt?

### Synthetische Transaktionen und Real User Monitoring

**Synthetische Transaktionen** sind skriptgestützte Aktionen, die nach einem Zeitplan gegen ein System laufen, etwa alle fünf Minuten anmelden und einen Termin buchen, um Verfügbarkeit, Leistung und korrekte Funktion zu prüfen. **Real User Monitoring** beobachtet tatsächliche Benutzersitzungen. Synthetische Tests erkennen Probleme nachts und noch vor den Nutzern; Real User Monitoring zeigt, was Nutzer tatsächlich erleben.

### Code-Review und Code-Tests

- **Manuelles Code-Review**: Menschen lesen Code, oft mit Fokus auf sicherheitskritische Teile.
- **Static Application Security Testing (SAST)**: Werkzeuge analysieren Quell- oder Binärcode, ohne ihn auszuführen.
- **Dynamic Application Security Testing (DAST)**: Werkzeuge testen die laufende Anwendung von außen.
- **Fuzzing**: Senden fehlerhafter oder zufälliger Eingaben, um Abstürze und unerwartetes Verhalten aufzudecken.

Der OWASP Web Security Testing Guide bietet eine strukturierte Methode zum Testen von Webanwendungen.

### Testen von Missbrauchsfällen

Ein **Anwendungsfall (Use Case)** beschreibt, wie ein berechtigter Benutzer ein Ziel erreicht. Ein **Missbrauchsfall (Misuse Case)** beschreibt, wie ein Angreifer dieselbe Funktion missbrauchen würde, etwa durch Ändern einer Patienten-ID in einer URL, um die Akte eines anderen Patienten einzusehen. Aus Missbrauchsfällen abgeleitete Tests prüfen, ob die Anwendung solchen Missbräuchen widersteht.

### Testabdeckungsanalyse

Die **Abdeckungsanalyse** (Coverage Analysis) misst, wie viel vom System durch die Tests abgedeckt wird: Codepfade, Funktionen, Anforderungen oder Schnittstellen. Ein Bericht mit „keine Probleme gefunden“ sagt wenig aus, wenn die Tests nur 30 Prozent des Codes abgedeckt haben.

### Schnittstellentests

Systeme treffen an Schnittstellen aufeinander: Benutzeroberflächen, APIs, Netzwerkschnittstellen, Datenbankverbindungen und physische Schnittstellen. **Schnittstellentests** prüfen, ob jede Schnittstelle Authentifizierung, Autorisierung und Eingabevalidierung durchsetzt und Fehler sicher behandelt. APIs verfügen oft über schwächere Kontrollen als die davorliegende Benutzeroberfläche.

### Breach and Attack Simulation

**Breach and Attack Simulation (BAS)**-Werkzeuge führen kontinuierlich sichere, automatisierte Angriffstechniken gegen die Umgebung aus, um zu prüfen, ob Kontrollen diese erkennen und blockieren. Sie ergänzen periodische Penetrationstests durch häufige, wiederholbare Prüfungen.

### Compliance-Prüfungen

**Compliance-Prüfungen** vergleichen Konfigurationen und Prozesse mit einer geforderten Baseline, etwa einem Härtungs-Benchmark, einer Vorschrift oder einem internen Standard. Sie beantworten „Erfüllen wir die Vorgabe?“, was nicht dasselbe ist wie „Sind wir sicher?“, doch beides zählt.

## So funktioniert es in der Praxis

### Der Testplan für das Portal

```text
Woche 1  Authentifizierter Schwachstellen-Scan der Portalserver; Compliance-Prüfung
         gegen die Härtungs-Baseline; SAST für den Portalcode
Woche 2  DAST des Staging-Portals; API-Schnittstellentests (Autorisierung an jedem Endpunkt);
         Missbrauchsfall-Tests: Patienten-ID ändern, Buchung wiederholen, MFA-Schritt umgehen
Woche 3  Gray-Box-Penetrationstest durch externes Unternehmen mit Test-Patientenkonto;
         SOC kennt den genauen Zeitpunkt nicht (prüft Erkennung)
Woche 4  Protokollprüfung: Welche Testaktionen haben Alarme ausgelöst? Lücken schließen;
         Feststellungen nachtesten; synthetische Transaktionsmonitore für Anmeldung und Buchung einrichten
```

### Zuordnung von Technik zu Fragestellung

| Frage | Technik |
|---|---|
| Welche bekannten Schwachstellen bestehen? | Schwachstellenbewertung |
| Was könnte ein Angreifer erreichen? | Penetrationstest |
| Würden wir es bemerken? | Protokollprüfung, Double-Blind-Test, BAS |
| Funktioniert der Dienst gerade jetzt? | Synthetische Transaktionen |
| Ist der Code sicher? | Code-Review, SAST, DAST, Fuzzing |
| Kann ein Benutzer eine Funktion missbrauchen? | Testen von Missbrauchsfällen |
| Haben wir genug getestet? | Abdeckungsanalyse |
| Erfüllen wir den Standard? | Compliance-Prüfungen |

### Ein gemischtes Testergebnis auswerten

Das Portalteam erhält drei Ergebnisse zum selben Freigabekandidaten. Ein authentifizierter Scan meldet eine veraltete Komponente in der Webebene. Eine synthetische Anmeldung gelingt alle fünf Minuten. Bei der Codeprüfung stellt sich heraus, dass für einen API-Handler kein Test seiner Berechtigungsentscheidung vorhanden ist. Diese Ergebnisse beantworten unterschiedliche Fragen. Der Scan weist auf eine bekannte Schwachstelle hin, die geprüft und priorisiert werden muss. Die synthetische Transaktion belegt, dass der überwachte Pfad derzeit verfügbar ist. Sie belegt jedoch nicht, dass jeder API-Vorgang geschützt ist. Wegen der Abdeckungslücke kann das Team das saubere Prüfergebnis nicht als Nachweis für diesen Handler verwenden. Die Leitung erfasst den Komponentenbefund zur Prüfung, ergänzt einen genehmigten Test der API-Entscheidung und behält die Anmeldeüberwachung bei. Kein einzelnes Ergebnis ersetzt die anderen. So kann die Freigabeentscheidung auf getrennten Nachweisen zu Angriffsfläche, Dienstzustand und Testabdeckung beruhen, statt auf der pauschalen Behauptung, das Portal sei getestet worden.

:::predict Die planmäßige Anmeldung am Portal gelingt, doch der Bericht zur Codeabdeckung zeigt, dass der Berechtigungszweig der API für Patientenakten nicht ausgeführt wurde. Kann das Team daraus schließen, dass die API geschützt ist?
Nein. Die synthetische Transaktion belegt, dass der überwachte Anmeldepfad zu diesem Zeitpunkt funktionierte. Sie belegt nicht, dass jeder API-Berechtigungspfad eine unzulässige Anfrage abweist. Ergänzen Sie für diesen Zweig einen gezielten Schnittstellen- oder Missbrauchsfalltest, prüfen Sie das Ergebnis und behalten Sie die Transaktionsüberwachung als Verfügbarkeitsnachweis bei.
:::

:::warning Häufige Fehler
- **Einen Scan als Penetrationstest behandeln.** Scans finden bekannte Probleme; Pen-Tests zeigen die Auswirkung.
- **Nur die Benutzeroberfläche testen.** Den dahinterliegenden APIs fehlen oft Prüfungen.
- **Erkennung ignorieren.** Ein Test, den niemand bemerkt hat, ist selbst eine Feststellung.
- **„Keine Feststellungen“ ohne Abdeckungsdaten melden.** Geringe Abdeckung verbirgt Probleme.
- **Intrusive Tests ohne Genehmigung in der Produktion ausführen.** Halten Sie die Rules of Engagement ein.
- **Compliance mit Sicherheit gleichsetzen.** Eine Checkliste zu bestehen bedeutet noch nicht, Angreifern standzuhalten.
:::

:::exam-lens Prüfungsschwerpunkt
- Schwachstellenbewertung von Penetrationstests unterscheiden.
- Phasen eines Penetrationstests sowie Black-, Gray- und White-Box-Ansätze kennen.
- Synthetische Transaktionen, Protokollprüfung, Code-Review, Missbrauchsfälle oder Schnittstellentests passend zu einem Bedarf auswählen.
- Abdeckungsanalyse, Breach and Attack Simulation und Compliance-Prüfungen erklären.
:::

## Zusammenfassung

- Schwachstellenbewertungen finden und bewerten bekannte Schwachstellen; Penetrationstests nutzen sie aus, um Auswirkungen zu zeigen.
- Black-, Gray- und White-Box-Tests unterscheiden sich im Wissen der Tester; Double-Blind-Tests prüfen zusätzlich die Erkennung.
- Protokollprüfungen und BAS prüfen, ob die Überwachung funktioniert.
- Synthetische Transaktionen testen Verfügbarkeit und Funktion nach Zeitplan.
- SAST, DAST, Fuzzing, Missbrauchsfälle und Schnittstellentests decken Anwendungssicherheit ab.
- Die Abdeckungsanalyse zeigt, wie viel getestet wurde; Compliance-Prüfungen zeigen Regelkonformität.
