---
id: cissp-l-7.12
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.12
lang: de
title: Disaster-Recovery-Pläne testen
summary: 'Warum und wie DR-Pläne getestet werden: Read-Through, Walkthrough oder Tabletop, Simulation, Parallel- und Vollunterbrechungstests,
  wie man zwischen ihnen wählt und wie Ergebnisse gemessen und verbessert werden.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/84/final
  title: SP 800-84, Guide to Test, Training, and Exercise Programs for IT Plans and Capabilities (NIST)
  checked: 2026-11-25
  expect:
  - exercise
- url: https://csrc.nist.gov/glossary/term/tabletop_exercise
  title: Tabletop exercise (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - tabletop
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
Der DR-Plan eines Online-Reisebüros besagt, dass seine Buchungsplattform innerhalb von zwei Stunden auf eine zweite Cloud-Region umschalten kann. Der Plan existiert seit drei Jahren und wurde nie über eine Dokumentenprüfung hinaus getestet. Ein neuer CTO verlangt vor der Hochsaison einen Nachweis. Der Betriebsleiter schlägt vor, die Primärregion an einem Samstag abzuschalten, um zu sehen, was passiert. Der CISO und der Business-Continuity-Manager widersprechen: Eine vollständige Umschaltung ohne vorherige Tests könnte einen Test zur ungünstigsten Zeit in einen echten Ausfall verwandeln. Sie schlagen ein Testprogramm vor, das schrittweise Vertrauen aufbaut, von der Dokumentenprüfung bis zum vollständigen Failover. Diese Lektion behandelt diese Testarten und wie man zwischen ihnen auswählt.
:::

## Was Sie wissen müssen

### Warum testen

Ein DR-Plan, der nicht getestet wurde, ist eine Sammlung von Annahmen. Tests zeigen, ob der Plan aktuell ist, ob die Beteiligten ihre Rollen kennen, ob die Technik funktioniert und ob RTO- und RPO-Ziele erreicht werden können. Außerdem schulen sie die Belegschaft. NIST SP 800-84 beschreibt Test-, Schulungs- und Übungsprogramme für IT-Pläne und behandelt sie als fortlaufenden Zyklus, nicht als einmaliges Ereignis.

### Testarten

| Testart | Was passiert | Betriebsunterbrechung | Gewonnene Sicherheit |
|---|---|---|---|
| Read-Through (Checkliste) | Planverantwortliche und Teammitglieder prüfen den Plan sowie Kontakte, Schritte und Ressourcen | Keine | Findet veraltete oder fehlende Inhalte |
| Walkthrough oder Tabletop | Teammitglieder treffen sich und gehen ein Szenario Schritt für Schritt unter Anleitung eines Moderators durch | Keine | Prüft Verständnis, Rollen und Entscheidungen |
| Simulation | Ein realistisches Szenario wird durchgespielt; Teams führen Handlungen bis kurz vor dem tatsächlichen Umschalten der Produktion aus | Gering | Prüft Verfahren, Werkzeuge und Koordination |
| Paralleltest | Systeme werden am Ausweichstandort hochgefahren und laufen neben der weiterlaufenden Produktion | Gering bis moderat | Beweist, dass Ausweichstandort und Daten tatsächlich funktionieren |
| Vollunterbrechungstest (Cut-over) | Die Produktion wird heruntergefahren und der Betrieb wechselt zum Ausweichstandort | Hoch | Stärkster Nachweis; reales Ausfallrisiko |

### Tabletop- und Funktionsübungen

NIST SP 800-84 beschreibt eine **Tabletop-Übung** als diskussionsbasierte Übung, bei der Mitarbeitende zusammenkommen, um ihre Rollen und Reaktionen auf ein Szenario zu besprechen. **Funktionsübungen (Functional Exercises)** lassen Mitarbeitende ihre Aufgaben in einer simulierten Betriebsumgebung ausführen. Beides ist nützlich: Tabletops sind kostengünstig und gut für Entscheidungen und Kommunikation geeignet; Funktionstests prüfen, ob Verfahren und Systeme wirklich funktionieren.

### Einen Test auswählen

Die Wahl hängt vom Reifegrad des Plans, dem vom Unternehmen akzeptierten Risiko und davon ab, was nachgewiesen werden muss.

- Neue oder geänderte Pläne beginnen mit Read-Throughs und Tabletops.
- Sobald der Plan stabil ist, belegen Simulationen und Paralleltests die Technik.
- Vollunterbrechungstests bleiben reifen Plänen vorbehalten, sorgfältig terminiert, mit Managementfreigabe und einem getesteten Rollback.
- Einzelne Komponenten lassen sich getrennt testen: ein Wiederherstellungstest für eine Datenbank, ein Failover-Test für eine Anwendung, ein Telefonkettentest für die Kommunikation.

### Einen Test planen

Ein Testplan nennt die Ziele (zum Beispiel "Buchungsdatenbank innerhalb der RPO von 15 Minuten wiederherstellen"), Umfang, Szenario, Teilnehmende, Zeitplan, Erfolgskriterien, Sicherheitsmaßnahmen und Rollback, Beobachter sowie die Art der Ergebnisaufzeichnung. Das Management genehmigt Tests, die ein Risiko mit sich bringen.

### Messen und verbessern

Während des Tests erfassen Beobachter Zeiten, Probleme und Abweichungen vom Plan. Anschließend vergleicht ein **Nachbereitungsbericht (After-Action Report)** die Ergebnisse mit den Zielen, listet Lücken auf und weist Verbesserungsmaßnahmen mit Verantwortlichen und Terminen zu. Der Plan wird aktualisiert, und der nächste Test prüft, ob die Korrekturen greifen.

### Wann testen

Testen Sie in regelmäßigen Abständen, etwa mindestens jährlich für kritische Systeme, sowie nach größeren Änderungen: neuen Systemen, neuen Standorten, Umorganisationen oder wesentlichen Änderungen an der Infrastruktur. Die Ergebnisse fließen in die Sicherheitsprozessdaten ein, die an das Management berichtet werden.

### Wer teilnimmt

Ein sinnvoller Test bezieht die Personen ein, die auch im Ernstfall handeln würden, nicht nur das IT-Team. Fachverantwortliche bestätigen, dass wiederhergestellte Systeme ihre Arbeit tatsächlich unterstützen, Kommunikationsmitarbeitende üben ihre Meldungen, und Lieferanten, die einen Teil des Dienstes betreiben, nehmen teil, sofern Verträge dies vorsehen. Unabhängige Beobachter, oft aus der internen Revision oder dem BC-Büro, protokollieren das Geschehen, ohne mitzuwirken, was den After-Action Report ehrlich hält.

## So funktioniert es in der Praxis

### Das Testprogramm des Reisebüros

```text
Monat 1  Read-Through: Verantwortliche aktualisieren Kontakte, Runbooks, Cloud-Kontodaten
         Gefunden: Runbook nutzt einen alten Datenbanknamen; zwei Kontakte sind ausgeschieden
Monat 2  Tabletop: Szenario "Ausfall der Primärregion um 10:00 an einem stark gebuchten Samstag"
         Gefunden: unklar, wer ausruft; Marketing würde weiter Werbe-E-Mails senden
Monat 3  Simulation: Teams führen Runbooks in einer Staging-Kopie der DR-Region aus
         Ergebnis: App-Schicht in 70 min oben; Datenbank-Wiederherstellung dauerte 3 h (Ziel 2 h)
         Behebung: Wechsel von nächtlicher Backup-Wiederherstellung auf kontinuierliche Replikation
Monat 4  Paralleltest: DR-Region läuft mit replizierten Daten; synthetische Buchungen getestet
         Ergebnis: RTO 85 min, RPO 2 min; Allow-List des Zahlungsanbieters fehlten DR-IPs
Monat 6  Vollunterbrechung (genehmigt, Zeitfenster mit wenig Traffic, Rollback-Plan bereit):
         Produktions-Traffic für 4 h auf DR umgeleitet; echte Buchungen verarbeitet
         Ergebnis: RTO 52 min; ein Berichtsjob schlug fehl; in Plan v3.1 behoben
```

### Beispiel für Erfolgskriterien

```text
Ziel 1: Buchungs-API in DR-Region innerhalb von 2 h nach Ausrufung verfügbar
Ziel 2: Datenverlust höchstens 15 Minuten an Buchungen
Ziel 3: Kunden innerhalb von 30 min mit der freigegebenen Vorlage benachrichtigt
Ziel 4: alle Sicherheitskontrollen (WAF, Protokollierung, MFA) in der DR-Region aktiv
```

### Wählen Sie einen Test aus, der den fehlenden Nachweis erbringt

Der Plan des Reisebüros sieht vor, dass die Umschaltung auf die regionale Ausweichumgebung weniger als zwei Stunden dauert. Eine Durchsicht bestätigt, dass die Kontaktpersonen und Angaben zu den Cloud-Konten aktuell sind, misst jedoch nicht die Wiederherstellungsdauer. Als Nächstes führt das Team eine Simulation in einer Kopie der Testumgebung durch und hält fest, dass die Anwendung in 70 Minuten startet, während die Wiederherstellung der Datenbank drei Stunden dauert. Damit wird das Ziel verfehlt. Das Team beauftragt daher eine Änderung des Wiederherstellungsverfahrens und setzt eine zweite Simulation an. Sobald die Simulation die Zeitvorgaben erfüllt, kann ein Paralleltest nachweisen, dass die alternative Umgebung replizierte Daten annimmt, während die Produktionsumgebung weiterhin in Betrieb ist. Vor einer vollständigen Unterbrechung prüft die Leitung den Umfang, die Auswirkungen auf Kunden, die Erfolgskriterien und die Schritte zur Rücknahme. Beobachtende halten den Zeitpunkt der Ausrufung, die Dienstverfügbarkeit, den Datenstand und die geschäftliche Validierung fest. Im Bericht nach der Übung werden jede Lücke, die verantwortliche Person und der Fälligkeitstermin genannt. Ein späterer Test prüft, ob die Änderung wirksam war. Jeder Schritt beantwortet eine andere Frage. Deshalb wertet das Team weder ein aktuelles Betriebshandbuch noch einen erfolgreichen Start in der Testumgebung als Nachweis dafür, dass eine Umschaltung der Produktionsumgebung sicher ist. Beobachtende halten auch Entscheidungen und Verzögerungen in der Kommunikation fest, da bei der Übung neben der technischen Wiederherstellung auch Personen und Abstimmung bewertet werden. Im Bericht sollte klar unterschieden werden, ob das Ziel während der Übung verfehlt wurde oder ob ein Test aus Sicherheitsgründen vorzeitig beendet wurde. Diese Unterscheidung gibt die Richtung für Abhilfemaßnahmen vor und bestimmt, was bei der nächsten Übung nachgewiesen werden muss.

:::predict Bei der Simulationsübung des Reisebüros in der Testumgebung startet die Anwendung in 70 Minuten, die Wiederherstellung der Datenbank dauert jedoch drei Stunden, obwohl das Ziel bei zwei Stunden liegt. Was sollte die Testleitung als Nächstes empfehlen?
Halten Sie die Zielverfehlung fest, benennen Sie eine verantwortliche Person für die Änderung des Wiederherstellungsverfahrens und wiederholen Sie die Simulation anhand derselben Kriterien. Sobald das Verfahren stabil ist, weisen Sie die Funktionsfähigkeit der alternativen Umgebung mit einem Paralleltest nach. Ziehen Sie eine vollständige Unterbrechung nur mit Genehmigung, festgelegtem Rücknahmeverfahren und klaren Erfolgskriterien in Betracht.
:::

:::warning Häufige Fehler
- **Mit einem Vollunterbrechungstest beginnen.** Bauen Sie zuerst Vertrauen mit risikoärmeren Tests auf.
- **Nur auf dem Papier testen.** Tabletops beweisen nicht, dass Systeme wiederhergestellt werden können.
- **Keine Erfolgskriterien.** Ohne Zielwerte lässt sich jeder Test als Erfolg bezeichnen.
- **Ohne Managementfreigabe testen.** Risikoreiche Tests benötigen eine ausdrückliche Freigabe und ein Rollback.
- **Feststellungen nicht beheben.** Der Wert eines Tests liegt in den anschließenden Verbesserungen.
- **Nur einmal testen.** Systeme und Personen ändern sich; testen Sie regelmäßig und nach größeren Änderungen.
:::

:::exam-lens Prüfungsschwerpunkt
- DR-Testarten von der geringsten bis zur stärksten Betriebsunterbrechung ordnen.
- Eine Testart passend zum Reifegrad des Plans und zur Risikotoleranz des Unternehmens wählen.
- Tabletop (diskussionsbasiert) von Funktions- oder Paralleltests unterscheiden.
- Testplanung, Erfolgskriterien und After-Action-Berichterstattung beschreiben.
:::

## Zusammenfassung

- Ungetestete DR-Pläne sind Annahmen; Tests erbringen den Nachweis und schulen.
- Read-Through- und Tabletop-Tests verursachen keine Unterbrechung und decken Plan- und Rollenlücken auf.
- Simulationen und Paralleltests belegen Verfahren und Wiederherstellungstechnik.
- Vollunterbrechungstests liefern den stärksten Nachweis, bergen aber ein reales Risiko.
- Jeder Test braucht Ziele, Erfolgskriterien, eine Freigabe und einen After-Action Report.
- Testen Sie regelmäßig sowie nach größeren Änderungen und verfolgen Sie Korrekturen bis zum Abschluss.
