---
id: cissp-l-7.6
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.6
lang: de
title: Vorfallmanagement durchführen
summary: 'Einen Sicherheitsvorfall von der Erkennung bis zu den Lessons Learned steuern: Vorbereitung, Erkennung und Analyse, Reaktion und Eindämmung,
  Meldung, Wiederherstellung, Behebung und Verbesserung, mit Rollen, Schweregraden und Kommunikation.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
  title: SP 800-61 Rev. 3, Incident Response Recommendations and Considerations (NIST)
  checked: 2026-11-25
  expect:
  - incident response
- url: https://csrc.nist.gov/pubs/sp/800/83/r1/final
  title: SP 800-83 Rev. 1, Guide to Malware Incident Prevention and Handling (NIST)
  checked: 2026-11-25
  expect:
  - malware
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
An einem Sonntag um 02:40 Uhr meldet die EDR-Konsole eines Ingenieurbüros den Beginn einer Dateiverschlüsselung auf drei Dateiservern. Die Bereitschaftsanalystin ist neu. Sie ist unsicher, ob sie Server ohne Rückfrage trennen darf, wen sie fragen müsste und ob sie den CEO anrufen soll. Bis der Incident Manager auf ihren dritten Anruf reagiert, sind 40 Prozent der Netzlaufwerke verschlüsselt. Die Nachbetrachtung ergibt keinen Mangel an Werkzeugen, sondern nur einen Mangel an Vorbereitung: keine Schweregrade, keine Befugnis zur Eindämmung, keine Kontaktliste und kein geübtes Playbook. Diese Lektion zeigt, wie Vorfallmanagement Schritt für Schritt ablaufen sollte.
:::

## Was Sie wissen müssen

### Ereignisse, Alarme und Vorfälle

Ein **Ereignis (Event)** ist jedes beobachtbare Vorkommnis, etwa eine Anmeldung oder eine Dateiänderung. Ein **Alarm (Alert)** ist eine Benachrichtigung darüber, dass ein Ereignis relevant sein könnte. Ein **Sicherheitsvorfall (Security Incident)** ist ein Ereignis, das die Vertraulichkeit, Integrität oder Verfügbarkeit von Informationen oder Systemen tatsächlich oder unmittelbar gefährdet oder gegen eine Sicherheitsrichtlinie verstößt. Die Triage macht Alarme zu Vorfällen oder schließt sie.

### Vorfallmanagement als Teil des Risikomanagements

NIST SP 800-61 Rev. 3 ordnet die Vorfallreaktion in das gesamte Cybersicherheits-Risikomanagement der Organisation ein, abgestimmt auf die Funktionen des NIST Cybersecurity Framework 2.0: Govern, Identify, Protect, Detect, Respond und Recover. Frühere Ausgaben beschrieben einen Lebenszyklus aus Vorbereitung; Erkennung und Analyse; Eindämmung, Beseitigung und Wiederherstellung; sowie Nachbereitung. Der CISSP-Prüfungsleitfaden benennt die folgenden Schritte, die beide Sichtweisen abbilden.

### Vorbereitung

Vorbereitung geschieht vor jedem Vorfall: eine Richtlinie und ein Plan für die Vorfallreaktion, ein definiertes Team mit Rollen (Incident Manager, Analysten, Kommunikation, Rechtsabteilung, IT-Betrieb, Executive Sponsor), **Schweregrade** mit Eskalationsregeln, **vorab erteilte Befugnisse** zur Eindämmung (zum Beispiel darf der Bereitschaftsanalyst Hosts isolieren), Kontaktlisten, Playbooks für typische Szenarien wie Ransomware, Phishing und Datenverlust, einsatzbereite Werkzeuge und regelmäßige Übungen.

### Erkennung

Vorfälle werden durch Überwachungswerkzeuge (SIEM, EDR, IDS), durch Meldungen von Benutzern und Helpdesk sowie durch externe Parteien wie Kunden, Partner, Sicherheitsforschende oder Strafverfolgungsbehörden erkannt. Gute Erkennung stützt sich auf das Protokollierungs- und Überwachungsprogramm.

### Reaktion und Analyse

Das Team bestätigt den Vorfall, bestimmt den Umfang (welche Systeme, Konten und Daten), legt den Schweregrad fest und eröffnet eine **Vorfallakte (Incident Record)** mit einer Zeitachse jeder Maßnahme. Beweise werden von Anfang an gesichert, da der Fall in rechtlichen Schritten oder Versicherungsansprüchen münden kann.

### Eindämmung (Mitigation / Containment)

**Eindämmung (Containment)** begrenzt Schaden und Ausbreitung. Kurzfristige Eindämmung handelt schnell: Hosts isolieren, kompromittierte Konten deaktivieren, schädliche Domains blockieren. Längerfristige Eindämmung hält den Betrieb aufrecht, während die vollständige Behebung vorbereitet wird, etwa indem Benutzer auf saubere Systeme umgezogen werden. Eindämmungsentscheidungen wägen Schadensbegrenzung gegen geschäftliche Auswirkungen und Beweissicherung ab; genau deshalb muss die Befugnis vorab vereinbart sein.

### Meldung (Reporting)

Die Meldung hat interne und externe Teile. Intern: Eskalation je nach Schweregrad an Management und Geschäftsleitung. Extern: Aufsichtsbehörden, Datenschutzbehörden, Kunden, Versicherer, Strafverfolgungsbehörden und Partner müssen möglicherweise informiert werden, oft innerhalb gesetzlicher Fristen. Rechtsabteilung und Kommunikationsteam stimmen ab, was durch wen und wann mitgeteilt wird.

### Wiederherstellung (Recovery)

**Wiederherstellung (Recovery)** bringt Systeme und Dienste zurück in den Normalbetrieb: Neuaufbau aus nachweislich sauberen Images, Rücksicherung von Daten aus sauberen Backups, Zurücksetzen von Zugangsdaten sowie engmaschige Überwachung auf Anzeichen einer Rückkehr des Angreifers. Systeme gehen in einer mit dem Fachbereich abgestimmten Prioritätsreihenfolge wieder in Produktion.

### Behebung (Remediation)

**Behebung (Remediation)** beseitigt die Grundursache und den Zugangspunkt des Angreifers, damit sich der Vorfall nicht wiederholt: die ausgenutzte Schwachstelle patchen, Persistenzmechanismen entfernen, die Fehlkonfiguration korrigieren und die versagte Kontrolle stärken. Die Behebung kann länger dauern als die Wiederherstellung.

### Lessons Learned

Eine **Nachbetrachtung (Post-Incident Review)**, möglichst ohne Schuldzuweisungen, fragt, was geschehen ist, was gut lief, was nicht funktionierte und was zu ändern ist. Maßnahmen erhalten Verantwortliche und Termine. Erkenntnisse fließen zurück in die Vorbereitung: Playbooks, Erkennungsregeln, Schulungen und Architektur.

| Schritt | Zentrale Frage | Beispielergebnis |
|---|---|---|
| Vorbereitung | Sind wir bereit? | Plan, Rollen, Playbooks, Befugnisse, Übungen |
| Erkennung | Stimmt etwas nicht? | Alarm oder Meldung |
| Reaktion | Was geschieht und wie schlimm ist es? | Umfang, Schweregrad, Vorfallakte |
| Eindämmung | Wie stoppen wir den Schaden? | Hosts isoliert, Konten deaktiviert |
| Meldung | Wer muss informiert werden? | Briefing der Geschäftsleitung, Behördenmeldung |
| Wiederherstellung | Wie stellen wir den Dienst wieder her? | Systeme neu aufgebaut, Daten zurückgesichert |
| Behebung | Wie verhindern wir eine Wiederholung? | Grundursache behoben |
| Lessons Learned | Was verbessern wir? | Maßnahmenliste mit Verantwortlichen |

### Kommunikation während eines Vorfalls

Bei Vorfällen scheitert die Kommunikation häufiger als die Technik. Legen Sie einen festen Rhythmus für Statusmeldungen fest, etwa stündlich bei Schweregrad 1, selbst wenn es nichts Neues gibt. Nutzen Sie einen Kanal, den der Angreifer nicht mitlesen kann: Wenn E-Mail oder Chat kompromittiert sein könnten, wechseln Sie auf eine separate Telefonbrücke oder ein Out-of-Band-Werkzeug. Benennen Sie eine verantwortliche Person für externe Stellungnahmen, abgestimmt mit der Rechtsabteilung, damit Kunden und Behörden eine einheitliche Botschaft erhalten.

## So funktioniert es in der Praxis

### Das Ransomware-Playbook, erste Stunde

```text
T+0     EDR-Alarm: Massenverschlüsselung auf Dateiservern (per Definition Schweregrad 1)
T+5     Bereitschaftsanalyst isoliert betroffene Server über EDR (vorab erteilte Befugnis);
        deaktiviert das Konto, das den Verschlüsselungsprozess ausführt
T+10    Incident Manager alarmiert; Telefonbrücke eröffnet; Vorfallakte gestartet
T+20    Umfang: Patient Null identifizieren, weitere Hosts mit denselben Indikatoren prüfen,
        kontrollieren, ob Backups intakt und Offline-Kopie unberührt sind
T+30    CISO und Rechtsabteilung informiert; Rechtsabteilung beginnt Meldepflicht-Prüfung
T+45    Command-and-Control-Domains des Angreifers an Proxy und DNS blockieren
T+60    Management-Briefing: Auswirkung, Maßnahmen, Zeitpunkt des nächsten Updates
```

### Nach dem Vorfall

Die Wiederherstellung stellt Dateifreigaben aus unveränderlichen Backups wieder her, baut Server aus Images neu auf und setzt alle Admin-Passwörter zurück. Die Behebung patcht die vom Angreifer genutzte VPN-Appliance und erzwingt phishingsichere MFA beim Fernzugriff. Die Nachbetrachtung führt zu klareren Schweregraddefinitionen, einer schriftlichen Befugnismatrix und einer vierteljährlichen Ransomware-Planübung.

:::predict Eine Analystin entdeckt Verschlüsselungsaktivitäten auf mehreren Dateiservern. Im Reaktionsplan ist jedoch nicht festgelegt, wer einen Server isolieren darf, und die Vorfallleitung antwortet nicht. Was sollte die Organisation vor diesem Ereignis festgelegt haben?
Der Vorfallplan sollte eine entscheidungsbefugte Person im Bereitschaftsdienst benennen, Schweregrade und Eskalationswege festlegen und der Analystin vorab genehmigte Befugnisse für angemessene Eindämmungsmaßnahmen erteilen, etwa das Isolieren eines nachweislich betroffenen Hosts. Außerdem sollte darin stehen, wie Belege gesichert und Entscheidungen dokumentiert werden und wie der Betrieb benachrichtigt wird, damit die Eindämmung vermeidbare geschäftliche Schäden verhindert. Im aktuellen Vorfall sollte die Analystin dem dokumentierten Notfallweg folgen, Alarm und zeitlichen Ablauf sichern und nur Befugnisse nutzen, die ihr bereits durch Richtlinie erteilt wurden. Das Team sollte nicht auf eine nicht erreichbare Führungskraft warten, wenn eine genehmigte dringende Maßnahme nötig ist. Danach sollte die Überprüfung die Lücke bei den Befugnissen feststellen, eine verantwortliche Person und einen Fälligkeitstermin zuweisen und den überarbeiteten Ablauf erproben. Klare Befugnisse ermöglichen eine rechtzeitige und nachvollziehbare Reaktion auf einen Werkzeugalarm.
:::

:::warning Häufige Fehler
- **Keine vorab vereinbarte Befugnis zur Eindämmung.** Verzögerungen beim Warten auf Freigaben lassen den Schaden wachsen.
- **Systeme vor der Beweissicherung bereinigen.** Sichern Sie zuerst, was Sie benötigen.
- **Wiederherstellen, bevor der Angreifer entfernt wurde.** Angreifer kehren über denselben Zugang zurück.
- **Gesetzliche Fristen vergessen.** Behördliche Meldefristen beginnen oft ab Kenntnisnahme.
- **Wiederherstellung als Abschluss betrachten.** Ohne Behebung und Lessons Learned wiederholt sich der Vorfall.
- **Einzelpersonen in Reviews beschuldigen.** Schuldzuweisungen verdecken die Prozessfehler, die Sie beheben müssen.
:::

:::exam-lens Prüfungsschwerpunkt
- Ereignisse, Alarme und Vorfälle unterscheiden.
- Die Schritte des Vorfallmanagements in Reihenfolge bringen und jeden beschreiben.
- Eindämmungsmaßnahmen auswählen und gegen geschäftliche Auswirkungen sowie Beweissicherung abwägen.
- Interne und externe Meldepflichten erklären.
- Wiederherstellung von Behebung unterscheiden und Lessons Learned erläutern.
:::

## Zusammenfassung

- Vorbereitung entscheidet darüber, wie gut jeder weitere Schritt gelingt.
- Erkennung kommt von Werkzeugen, Mitarbeitenden und externen Parteien.
- Reaktion bestimmt Umfang und Schweregrad des Vorfalls und sichert Beweise.
- Eindämmung begrenzt Schäden schnell auf Basis vorab erteilter Befugnisse.
- Wiederherstellung stellt den Betrieb wieder her; Behebung beseitigt die Grundursache.
- Lessons Learned führen Verbesserungen zurück in die Vorbereitung.
