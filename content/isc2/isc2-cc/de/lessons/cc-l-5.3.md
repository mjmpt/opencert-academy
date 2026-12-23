---
id: cc-l-5.3
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-5.3
lang: de
title: 'Incident Response: Vorbereitung, Erkennung, Eindämmung, Wiederherstellung und Lessons Learned'
summary: Was ein Sicherheitsvorfall ist, der Incident-Response-Lebenszyklus von der Vorbereitung über Erkennung und Analyse, Eindämmung, Beseitigung und Wiederherstellung bis zur Nachbereitung sowie die Rollen, Kommunikation und Beweissicherung, die ihn wirksam machen.
sources:
- url: https://csrc.nist.gov/glossary/term/incident
  title: Incident (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - incident
- url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
  title: SP 800-61 Rev. 3, Incident Response Recommendations and Considerations for Cybersecurity Risk Management (NIST)
  checked: 2026-11-24
  expect:
  - incident response
---

:::brief Ransomware-Alarm löst eine koordinierte Incident Response aus
An einem Dienstag um 08:40 Uhr erhält der Helpdesk eines regionalen Versicherungsmaklers drei Anrufe: In freigegebenen Ordnern tragen Dateien eine merkwürdige Endung, und eine Textdatei fordert eine Zahlung. Bis 09:30 Uhr sind weitere Abteilungen betroffen. Niemand weiß, wer die Leitung hat, jemand schaltet einen Dateiserver aus (wodurch Beweise im Arbeitsspeicher verloren gehen), und die Geschäftsführerin erfährt von einem Kunden davon. Nach der Wiederherstellung beauftragt die Geschäftsleitung die Sicherheitsleitung damit, eine echte Incident-Response-Fähigkeit aufzubauen.
:::

## Vorbereitung, Erkennung, Eindämmung, Wiederherstellung und Lessons Learned befolgen

### Ereignisse und Vorfälle

- Ein **Ereignis (Event)** ist jeder beobachtbare Vorgang in einem System oder Netzwerk, etwa eine Anmeldung, eine Dateiänderung oder eine Firewall-Blockierung. Die meisten Ereignisse sind normal.
- Ein **nachteiliges Ereignis (Adverse Event)** hat negative Folgen, etwa einen Systemabsturz oder die Ausführung von Malware.
- Ein **Sicherheitsvorfall (Security Incident)** ist ein Ereignis, das die Vertraulichkeit, Integrität oder Verfügbarkeit von Informationen oder Systemen tatsächlich oder potenziell gefährdet oder gegen Sicherheitsrichtlinien verstößt. Ransomware, ein Datenabfluss und eine unbefugte Administratoranmeldung sind Vorfälle.
- Eine **Datenschutzverletzung (Breach)** ist ein Vorfall, bei dem bestätigt wurde, dass unbefugt auf Daten zugegriffen oder diese offengelegt wurden. Solche Verletzungen lösen oft gesetzliche Meldepflichten aus.

### Warum ein Plan notwendig ist

Vorfälle sind stressig und entwickeln sich schnell. Ohne Plan treffen Menschen Entscheidungen, die Beweise vernichten, Schäden ausweiten oder die Wiederherstellung verzögern. Ein **Incident Response Plan (IRP)** legt Rollen, Abläufe und Kommunikationswege im Voraus fest.

### Der Incident-Response-Lebenszyklus

Die NIST-Empfehlung (SP 800-61) verknüpft Incident Response heute mit den Funktionen des Cybersecurity Framework, aber die klassischen Phasen bleiben der klarste Weg, den Ablauf zu verstehen:

1. **Vorbereitung**: Richtlinien, IR-Plan, geschultes Team, Kontaktlisten, Werkzeuge (EDR, SIEM, Forensik-Kits), Playbooks für häufige Vorfälle, Backups und Übungen. Zur Vorbereitung gehört auch, Risiken zu reduzieren, damit weniger Vorfälle entstehen.
2. **Erkennung und Analyse**: Hinweise auf einen Vorfall in Alarmen, Protokollen, Nutzermeldungen oder Hinweisen Dritter erkennen. Feststellen, ob ein echter Vorfall vorliegt, welchen Umfang er hat, welche Systeme betroffen sind und wie hoch der Schweregrad ist. **Priorisierung** nach geschäftlicher Auswirkung. Alles mit Zeitstempeln dokumentieren.
3. **Eindämmung (Containment)**: verhindern, dass sich der Schaden ausbreitet. **Kurzfristige** Eindämmung isoliert betroffene Systeme rasch (vom Netzwerk trennen, Konten deaktivieren, Adressen blockieren). **Langfristige** Eindämmung wendet vorübergehende Schutzmaßnahmen an, während ein sauberer Neuaufbau vorbereitet wird. Eindämmungsentscheidungen wägen Schadensbegrenzung gegen Beweissicherung ab.
4. **Beseitigung (Eradication)**: die Ursache entfernen, also Malware, Angreiferkonten, Backdoors und ausgenutzte Schwachstellen.
5. **Wiederherstellung (Recovery)**: Systeme aus sauberen Backups wiederherstellen oder neu aufbauen, patchen, engmaschig auf Anzeichen einer Rückkehr überwachen und schrittweise in den Normalbetrieb zurückkehren.
6. **Nachbereitung (Post-Incident Activity / Lessons Learned)**: innerhalb weniger Tage auswerten, was passiert ist, was funktioniert hat und was nicht, und Kontrollen, Pläne sowie Schulungen aktualisieren. Den Abschlussbericht aufbewahren.

In der Praxis überschneiden sich die Phasen: Eindämmung, Beseitigung und Wiederherstellung laufen oft in Schleifen ab.

### Rollen

- **Incident Response Team (CSIRT/CIRT)**: Sicherheitsfachleute, die die technische Reaktion leiten.
- **Incident Manager oder Einsatzleitung**: koordiniert, trifft Entscheidungen und verfolgt Maßnahmen.
- **IT-Betrieb**: isoliert Systeme, stellt sie wieder her und baut sie neu auf.
- **Management**: genehmigt weitreichende Entscheidungen, etwa das Abschalten eines Dienstes.
- **Recht und Compliance**: Meldepflichten, Beweise, Verträge, Strafverfolgungsbehörden.
- **Kommunikation / PR** und **Personalabteilung (HR)**: interne und externe Mitteilungen sowie personelle Themen.
- **Externe Partner**: Forensik-Spezialisten, Cyberversicherung, Strafverfolgung, Internetanbieter.

### Kommunikation

Der Plan legt fest, wer wen wann und wie informiert. Nutzen Sie **Out-of-Band**-Kanäle (Telefon, separater Messenger), wenn E-Mail oder das Netzwerk kompromittiert sein könnten. Gesetzliche Vorgaben können die Meldung an Aufsichtsbehörden und Betroffene innerhalb fester Fristen verlangen. Informationen außerhalb des Teams werden nach dem Need-to-Know-Prinzip geteilt.

### Umgang mit Beweisen

Wenn ein Vorfall zu rechtlichen Schritten, Versicherungsansprüchen oder disziplinarischen Maßnahmen führen könnte, müssen Beweise sorgfältig behandelt werden:

- **Flüchtige Daten** zuerst sichern (Arbeitsspeicher, laufende Prozesse, Netzwerkverbindungen), bevor ein System ausgeschaltet wird, sofern dies sicher möglich ist.
- **Forensische Kopien** (Images) erstellen und mit Hashes verifizieren.
- Eine **Beweismittelkette (Chain of Custody)** führen: wer jedes Beweisstück wann gesichert hat, wo es aufbewahrt wurde und wer darauf zugegriffen hat.

### Playbooks

**Playbooks** bieten schrittweise Handlungsanweisungen für häufige Vorfallsarten: Ransomware, Phishing mit Diebstahl von Zugangsdaten, verlorener Laptop, Datenabfluss, DDoS. Sie machen die erste Stunde schneller und konsistenter.

### Schweregrad und Eskalation

Nicht jeder Vorfall erfordert um 3 Uhr morgens das gesamte Team. Eine **Schweregradskala** knüpft die Reaktion an die Auswirkung:

- **Kritisch**: Geschäftsbetrieb steht still, sensible Daten sind offengelegt oder Malware breitet sich aus. Gesamtes Team, Geschäftsleitung innerhalb einer Stunde informiert.
- **Hoch**: wichtige Systeme betroffen oder Daten gefährdet. Incident Manager und technische Leitungen.
- **Mittel**: begrenzte Auswirkung, auf wenige Benutzer oder Systeme beschränkt. Bearbeitung während der Arbeitszeit durch das SOC.
- **Niedrig**: geringfügige Richtlinienverstöße oder fehlgeschlagene Angriffe. Protokolliert und geprüft.

Eskalationsregeln definieren, wann ein Vorfall hochgestuft wird, etwa wenn eine zweite Abteilung betroffen ist oder bestätigt wird, dass personenbezogene Daten involviert sind.

### Aus Beinahe-Vorfällen lernen

Ereignisse, die beinahe zu einem Vorfall geworden wären, etwa eine Phishing-E-Mail, die ein Benutzer fast geöffnet hätte, verdienen ebenfalls eine kurze Auswertung. Sie zeigen Schwachstellen auf, ohne dass echter Schaden entsteht.

```oca-lab
{
  "id": "cc-l-5-3-ir-triage",
  "type": "branch",
  "title": "Einen aktiven Endpoint-Vorfall einordnen",
  "prompt": "Ein Alarm meldet verdächtigen ausgehenden Verkehr und schnelle Dateiverschlüsselung auf einem Finanz-PC. Wählen Sie die Schritte.",
  "trademark": "Browser-Simulation gemäß dem ISC2 Certified in Cybersecurity (CC) Exam Outline. ISC2 und Certified in Cybersecurity sind Marken von ISC2, Inc. OpenCert Academy steht in keiner Verbindung zu ISC2.",
  "start": "contain",
  "nodes": {
    "contain": {
      "prompt": "Die Verschlüsselung könnte verbundene Netzlaufwerke erreichen. Was tut das Team zuerst?",
      "choices": [
        {
          "label": "Arbeitsplatz vom Netzwerk isolieren und für flüchtige Beweise eingeschaltet lassen, sofern autorisiert",
          "next": "lessons",
          "verdict": "best",
          "outcome": "Die Ausbreitung stoppt, während forensische Artefakte erhalten bleiben",
          "explain": "Eindämmung begrenzt Schäden ohne Verlust wichtiger Spuren zur Ursachenfindung."
        },
        {
          "label": "Festplatte sofort formatieren und das Gerät zurückgeben",
          "verdict": "avoid",
          "outcome": "Beweise gehen verloren und der Eintrittsweg bleibt offen",
          "explain": "Voreiliges Löschen verhindert die Klärung des Angriffswegs und weiterer betroffener Systeme."
        }
      ]
    },
    "lessons": {
      "prompt": "Nach Bereinigung und geprüfter Wiederherstellung aus sauberen Backups: Was schließt den Zyklus ab?",
      "choices": [
        {
          "label": "Schuldzuweisungsfreie Lessons-Learned-Prüfung durchführen und Kontrollen anpassen",
          "verdict": "best",
          "outcome": "Ursachen werden geschlossen und künftige Reaktionen verbessert",
          "explain": "Die Nachbereitung verwandelt Erkenntnisse in stärkere präventive und detektive Kontrollen."
        },
        {
          "label": "Nachbereitung überspringen, weil die Systeme wieder laufen",
          "verdict": "avoid",
          "outcome": "Dieselbe Schwachstelle kann leicht erneut zu einem Vorfall führen",
          "explain": "Lessons Learned sind zentral für kontinuierliche Sicherheitsverbesserung."
        }
      ]
    }
  }
}
```

## Ausbreitung stoppen, ohne flüchtige forensische Spuren zu zerstören

Die neue Aufstellung der Sicherheitsleitung:

```text
IR-Plan von der Geschäftsführung genehmigt; Incident Manager im 24/7-Bereitschaftsdienst
Schweregrade: 1 (kritisch, Geschäftsbetrieb gestoppt) bis 4 (niedrig)
Playbook: Ransomware
  Erkennen: EDR-Alarm oder Benutzermeldung -> SOC-Triage innerhalb von 15 Min.
  Eindämmen: betroffene Endgeräte per EDR isolieren (nicht ausschalten);
             kompromittierte Konten deaktivieren; bekannte C2-Adressen blockieren
  Beweise: Arbeitsspeicher von 2 Hosts sichern; Festplatten-Images; Chain-of-Custody-Formular
  Melden: Incident Manager -> Geschäftsführung, Rechtsabteilung, Versicherungs-Hotline binnen 1 Std.
  Beseitigen: Malware entfernen, Zugangsdaten zurücksetzen, Einfallstor schließen
  Wiederherstellen: aus unveränderlichen Backups wiederherstellen; 14 Tage eng überwachen
  Lessons Learned: Besprechung innerhalb von 5 Arbeitstagen; Bericht an die Geschäftsleitung
Übungen: Tabletop-Übung jedes Quartal; eine technische Übung pro Jahr
Out-of-Band: Telefonkette und separater Messaging-Workspace
```

### Der nächste Vorfall

Sechs Monate später meldet das EDR um 14:05 Uhr Ransomware-Verhalten auf einem PC. Das SOC isoliert ihn um 14:12 Uhr aus der Ferne, der Arbeitsspeicher wird gesichert, und der Incident Manager informiert die Leitung bis 14:40 Uhr. Einfallstor war ein Phishing-Anhang; das Passwort des Benutzers wird zurückgesetzt und die Mailfilter-Regel verbessert. Nur ein PC muss neu aufgebaut werden, und der Lessons-Learned-Bericht ergänzt die Sperrliste um einen neuen Anhangstyp.

:::predict Auf einem Arbeitsplatz läuft eine aktive Ransomware-Verschlüsselung. Sollte man die Festplatte sofort löschen?
Nein. Zuerst den Host isolieren, um die Ausbreitung zu stoppen und Beweise für die Ursachenanalyse zu sichern.
:::

:::warning Infizierte Systeme nicht vor der Beweissicherung löschen
- **Systeme sofort ausschalten** und flüchtige Beweise verlieren, obwohl eine Isolierung ausgereicht hätte.
- **Kein klarer Incident Manager**, sodass Entscheidungen ins Stocken geraten.
- **Wiederherstellung aus Backups**, die ebenfalls infiziert sind.
- **Lessons Learned überspringen**, sobald die Systeme wieder laufen.
- **Kompromittierte E-Mail-Systeme nutzen**, um die Reaktion zu koordinieren.
:::

:::exam-lens Schritte der Incident Response unter Zeitdruck richtig reihen
- Ereignisse, Vorfälle und Datenschutzverletzungen unterscheiden.
- Die Incident-Response-Phasen in die richtige Reihenfolge bringen und wissen, was in jeder Phase geschieht.
- Entscheidungen zur Eindämmung und den Umgang mit Beweisen einschließlich Chain of Custody beschreiben.
- Rollen in der Incident Response und Kommunikationsanforderungen benennen.

Wichtige Erkenntnisse:

- Ein Vorfall gefährdet CIA oder verstößt gegen Richtlinien; eine Datenschutzverletzung bestätigt unbefugten Datenzugriff.
- Phasen: Vorbereitung, Erkennung und Analyse, Eindämmung, Beseitigung, Wiederherstellung, Lessons Learned.
- Dämmen Sie schnell ein und sichern Sie dabei Beweise.
- Rollen, Kommunikationswege und Playbooks werden festgelegt, bevor Vorfälle eintreten.
- Lessons Learned machen aus jedem Vorfall bessere Kontrollen.
:::
