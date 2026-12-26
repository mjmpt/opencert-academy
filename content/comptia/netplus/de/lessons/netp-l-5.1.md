---
id: netp-l-5.1
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-5.1]
lang: de
title: "Die Methodik zur Fehlerbehebung"
summary: "Die siebenschrittige Methode zur Netzwerkfehlerbehebung: Problem identifizieren, Theorie aufstellen und testen, Lösung planen und umsetzen, volle Funktionalität prüfen sowie Erkenntnisse dokumentieren, mit praktischen Techniken für jeden Schritt."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/baseline
    title: "Baseline (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["baseline"]
  - url: https://csrc.nist.gov/glossary/term/configuration_management
    title: "Configuration management (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["configuration management"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
    title: "ipconfig (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["ipconfig"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Techniker startet Core-Switch neu, bevor ein loses Patchkabel geprüft wurde
Am Montag um 08:30 Uhr erhält der Helpdesk innerhalb von zehn Minuten 15 Tickets mit der Meldung „Internet funktioniert nicht“. Ein Junior-Techniker beginnt sofort, den Core-Switch neu zu starten, wodurch jedes Telefongespräch im Gebäude unterbrochen wird und das Problem dennoch bestehen bleibt. Der Senior-Ingenieur stoppt ihn und geht methodisch vor: Wer genau ist betroffen, was hat sich geändert, was sagen die Belege und welcher Test verursacht die geringste Störung. Als Ursache stellt sich ein DNS-Server heraus, dem über Nacht der Speicherplatz ausgegangen ist. Diese Lektion behandelt das strukturierte Vorgehen, das Rätselraten vermeidet.
:::

## Sieben Schritte der CompTIA-Troubleshooting-Methodik befolgen

### Die sieben Schritte

Die CompTIA-Methodik zur Fehlerbehebung in Netzwerken folgt diesen Schritten in fester Reihenfolge:

1. **Problem identifizieren (Identify the problem)**
   - Informationen sammeln: Fehlermeldungen, Logs, Monitoring-Alarme.
   - **Benutzer befragen**: Was genau schlägt fehl, seit wann, für wen, von wo aus.
   - **Symptome erkennen** und **feststellen, ob sich etwas geändert hat** (Änderungen, Updates, neue Geräte, Wetter, Stromereignisse).
   - **Problem reproduzieren**, falls möglich.
   - **Mehrere Probleme getrennt behandeln**: Hinter einem Ticket können zwei Ursachen stecken.
2. **Theorie der wahrscheinlichen Ursache aufstellen (Establish a theory of probable cause)**
   - **Das Offensichtliche hinterfragen** (ist das Kabel eingesteckt, läuft der Dienst).
   - Ansatz wählen: **Top-to-bottom** oder **Bottom-to-top** durch die OSI-Schichten, oder **Divide-and-Conquer** (in der Mitte starten, etwa mit einem Ping, und je nach Ergebnis nach oben oder unten gehen).
   - Mehrere mögliche Ursachen in Betracht ziehen.
3. **Theorie testen, um die Ursache zu bestimmen (Test the theory to determine the cause)**
   - Wenn die Theorie bestätigt ist, die nächsten Schritte zur Behebung festlegen.
   - Wenn nicht, eine neue Theorie aufstellen oder **eskalieren**.
4. **Aktionsplan aufstellen (Establish a plan of action)**, um das Problem zu lösen, und mögliche Auswirkungen ermitteln (Ausfallzeit, weitere Benutzer, Change-Freigabe).
5. **Lösung umsetzen oder eskalieren (Implement the solution or escalate)**, je nach Bedarf.
6. **Volle Systemfunktionalität prüfen (Verify full system functionality)** und, falls sinnvoll, **präventive Maßnahmen umsetzen**.
7. **Erkenntnisse, Maßnahmen, Ergebnisse und gewonnene Lehren dokumentieren (Document findings, actions, outcomes and lessons learned).**

### Ansätze im Vergleich

| Ansatz | Vorgehen | Geeignet wenn |
|---|---|---|
| Bottom-to-top (OSI 1 bis 7) | Kabel und LEDs prüfen, dann Adressierung, dann Dienste | Physische Probleme wahrscheinlich sind, etwa nach einer Neuinstallation |
| Top-to-bottom (OSI 7 bis 1) | Bei der Anwendung beginnen und nach unten arbeiten | Eine Anwendung fehlschlägt, andere aber funktionieren |
| Divide-and-Conquer | Auf Layer 3 oder 4 mit Ping oder Port-Test beginnen | Schnelles Eingrenzen in großen Netzen erforderlich ist |
| Pfad verfolgen | Hop für Hop vom Client bis zum Server prüfen | Routing- und WAN-Probleme vorliegen |
| Mit funktionierendem System vergleichen | Den Unterschied finden | Ein Benutzer oder Standort fehlschlägt, andere jedoch funktionieren |

### Fragen zur schnellen Eingrenzung

- **Ein Benutzer, eine Gruppe oder alle?** Ein Benutzer deutet auf das Endgerät oder dessen Port hin; ein ganzes VLAN auf Switch oder Gateway; alle auf einen zentralen Dienst oder die Internetleitung.
- **Eine Anwendung oder alle?** Wenn alle Anwendungen fehlschlagen, liegt die Ursache meist im Netzwerk; bei einer einzigen eher beim Dienst.
- **Seit wann?** Gleichen Sie den Zeitpunkt mit Änderungen, Logs und dem Monitoring ab.
- **Per Name oder per IP?** Wenn `ping 10.0.5.30` funktioniert, `ping fileserver` aber fehlschlägt, prüfen Sie DNS.

### Werkzeuge in den ersten Minuten

`ipconfig /all` oder `ip addr`, `ping`, `tracert` oder `traceroute`, `nslookup` oder `dig`, das Monitoring-Dashboard, aktuelle Change-Tickets und Geräte-Logs. Weitere Werkzeuge behandelt die Lektion zu den Fehlerbehebungstools.

### Fragen, die Änderungen aufdecken

Auf „Hat sich etwas geändert?“ lautet die Antwort oft „Nein“. Gezieltere Fragen liefern bessere Antworten: Haben Sie etwas installiert oder aktualisiert? Haben Sie den Schreibtisch umgestellt oder ein neues Gerät eingesteckt? Begann das Problem nach einem Neustart, einem Stromausfall oder einem Unwetter? Tritt es zu einer bestimmten Tageszeit auf? Tritt es im Homeoffice ebenfalls auf? Kombinieren Sie diese Antworten mit dem Change-Log, dem Update-Verlauf und Monitoring-Graphen aus demselben Zeitfenster.

```oca-lab
{
  "id": "netp-l-5-1-troubleshooting-steps",
  "type": "branch",
  "title": "CompTIA-Troubleshooting-Methodik anwenden",
  "prompt": "Eine Finanz-Workstation verliert nach dem morgendlichen Patch-Zyklus den Zugriff auf das Abrechnungsportal.",
  "trademark": "Simuliertes Browser-Labor ausgerichtet an den Themen des CompTIA Network+ (N10-009) Prüfungsplans. CompTIA und Network+ sind eingetragene Marken von CompTIA, Inc. OpenCert Academy ist nicht mit CompTIA verbunden.",
  "start": "identify",
  "nodes": {
    "identify": {
      "prompt": "Was tun Sie vor dem Ändern von Switch- oder Firewall-Einstellungen?",
      "choices": [
        {
          "label": "Problemumfang klären, Benutzer befragen und letzte Änderungen prüfen",
          "next": "verify",
          "verdict": "best",
          "outcome": "Sie erkennen, dass nur ein Subnetz DNS nach dem Update verlor",
          "explain": "Schritt 1 sammelt Fakten und Umfang vor Hypothesen."
        },
        {
          "label": "Core-Router sofort ohne Analyse neu starten",
          "verdict": "avoid",
          "outcome": "Größerer Ausfall und Verlust flüchtiger Logs",
          "explain": "Überspringen der Eingrenzung riskiert unnötige Ausfälle."
        }
      ]
    },
    "verify": {
      "prompt": "Nach der gezielten Korrektur lädt das Portal wieder. Wie schließen Sie das Ticket ab?",
      "choices": [
        {
          "label": "Volle Funktion prüfen, Prävention umsetzen und Befunde dokumentieren",
          "verdict": "best",
          "outcome": "Regression wird ausgeschlossen und Ursache festgehalten",
          "explain": "Die letzten Schritte sichern Betrieb und Wissen."
        },
        {
          "label": "Ticket schließen, ohne weitere Arbeitsplätze zu prüfen",
          "verdict": "avoid",
          "outcome": "Teillösungen lassen andere Hosts unbemerkt gestört",
          "explain": "Immer Gesamtfunktion prüfen und dokumentieren."
        }
      ]
    }
  }
}
```

## Theorien aufstellen, Variablen isolieren und Fehlerbehebungen dokumentieren

Der Senior-Ingenieur geht den Ausfall vom Montag Schritt für Schritt durch:

1. **Identifizieren**: Tickets kommen von Benutzern in allen VLANs. Laut ihren Angaben laden Webseiten nicht, Teams-Anrufe funktionieren jedoch. Das Monitoring zeigt eine normale Auslastung der Internetverbindung. Im Änderungsprotokoll gibt es für das Wochenende keinen Eintrag, doch um 03:12 Uhr löste der Festplattenalarm des DNS-Servers aus.
2. **Theorie**: Da Anrufe funktionieren, die zuvor ermittelte IP-Adressen verwenden, und das Surfen im Web scheitert, ist die Namensauflösung eine wahrscheinliche Ursache. Die Eingrenzung erfolgt auf Layer 3 und 7:

```
C:\> ping 8.8.8.8
Reply from 8.8.8.8: bytes=32 time=12ms TTL=117
C:\> ping www.example.com
Ping request could not find host www.example.com.
C:\> nslookup www.example.com 10.0.5.10
*** dns1.corp.example can't find www.example.com: Server failed
```

3. **Testen**: IP-Konnektivität funktioniert; DNS-Anfragen an den internen Server schlagen fehl. Die Theorie ist bestätigt. Auf dem DNS-Server ist das Log-Volume voll und der DNS-Dienst wurde beendet.
4. **Planen**: Speicherplatz durch Verschieben alter Logs freigeben und den DNS-Dienst neu starten; die Auswirkung ist minimal, da DNS bereits ausgefallen ist. Für die Notfallbehebung ist keine reguläre Change-Freigabe nötig; der Vorgang wird als Emergency Change erfasst.
5. **Umsetzen**: Logs archiviert, Dienst neu gestartet.
6. **Prüfen**: Benutzer können wieder surfen; das Monitoring zeigt normale DNS-Antwortzeiten. **Präventive Maßnahmen**: Log-Rotation eingerichtet, Festplattenalarm statt an ein ungelesenes Postfach an das Bereitschaftstelefon geleitet und einen zweiten DNS-Server in den DHCP-Optionen ergänzt.
7. **Dokumentieren**: Das Ticket hält Symptome, Tests, Ursache, Behebung und Folgemaßnahmen fest.

Ein Neustart des Core-Switches hätte einen neuen Ausfall verursacht, ohne die eigentliche Ursache zu berühren.

Testen Sie immer genau eine Hypothese pro Änderung und halten Sie Ausgangssymptom und Ergebnis schriftlich fest.

:::predict Was ist nach der Überprüfung der vollen Systemfunktion der letzte Schritt der CompTIA-Methodik?
Dokumentieren Sie Befunde, durchgeführte Maßnahmen und Ergebnisse für künftige Störungsfälle.
:::

:::warning Nicht mehrere Konfigurationsparameter gleichzeitig ändern
- **Direkt zur Lösung springen.** Neustarts oder Umkonfigurationen ohne Theorie können neue Probleme verursachen.
- **Nicht nach Änderungen fragen.** Die meisten Ausfälle folgen auf eine Änderung, ein Update oder ein Ereignis.
- **Mehrere Änderungen gleichzeitig testen.** Sie wissen dann nicht, welche geholfen hat. Ändern Sie immer nur eine Sache auf einmal.
- **Nicht mit den Benutzern verifizieren.** Die Behebung kann bei Ihnen funktionieren, bei den Betroffenen aber nicht.
- **Fehlende Dokumentation.** Dasselbe Problem kehrt zurück und der nächste Techniker beginnt wieder bei null.
- **Zu spät oder ohne Informationen eskalieren.** Eskalieren Sie stets zusammen mit den gesammelten Belegen.
- **Nur das Symptom beheben und das Ticket schließen.** Der Neustart eines Dienstes stellt ihn heute wieder her, während die Ursache wie eine volle Festplatte oder ein Speicherleck nächste Woche zurückkehrt. Halten Sie präventive Maßnahmen fest und eröffnen Sie einen Problem-Datensatz, wenn die Ursache noch nicht vollständig beseitigt ist.
:::

:::exam-lens Troubleshooting-Schritte korrekt reihen und voreilige Resets vermeiden
- Die sieben Schritte der Fehlerbehebung in die richtige Reihenfolge bringen und erkennen, zu welchem Schritt eine beschriebene Maßnahme gehört.
- Top-to-bottom, Bottom-to-top oder Divide-and-Conquer passend zu einem Szenario wählen.
- Gute Fragen zur Eingrenzung eines Problems und zum Aufdecken von Änderungen identifizieren.
- Verifizierung, präventive Maßnahmen und Dokumentation erklären.

Wichtige Punkte:

- Problem identifizieren, Theorie aufstellen, testen, planen, umsetzen oder eskalieren, prüfen, dokumentieren.
- Problem eingrenzen: wer, was, seit wann, was hat sich geändert.
- OSI-basierte Ansätze oder Divide-and-Conquer nutzen, um die Ursache einzuengen.
- Immer nur eine Änderung gleichzeitig vornehmen und mit den Benutzern verifizieren.
- Dokumentieren, damit Lösung und Erkenntnisse erhalten bleiben.
:::
