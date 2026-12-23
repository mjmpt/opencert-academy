---
id: netp-l-3.2
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-3.2]
lang: de
title: "Netzwerküberwachung: SNMP, Protokolle, Flow-Daten und Leistungskennzahlen"
summary: "Wie Sie Netze überwachen: SNMP-Versionen, MIBs und Traps, Syslog und SIEM, NetFlow und IPFIX, Paketmitschnitte, Port Mirroring sowie wichtige Kennzahlen (Auslastung, Fehler, Latenz, Jitter, Verfügbarkeit)."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc3411
    title: "RFC 3411, An Architecture for Describing SNMP Management Frameworks"
    checked: 2026-12-23
    expect: ["snmp"]
  - url: https://www.rfc-editor.org/rfc/rfc5424
    title: "RFC 5424, The Syslog Protocol"
    checked: 2026-12-23
    expect: ["syslog"]
  - url: https://www.rfc-editor.org/rfc/rfc7011
    title: "RFC 7011, IPFIX Protocol Specification"
    checked: 2026-12-23
    expect: ["ipfix"]
  - url: https://csrc.nist.gov/glossary/term/jitter
    title: "Jitter (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["jitter"]
  - url: https://csrc.nist.gov/glossary/term/siem
    title: "SIEM (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["security information and event management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Unbemerkter Glasfaser-Flap fällt erst durch Anrufe am Helpdesk auf
Ein Callcenter meldet "abgehackte Sprache jeden Morgen zwischen 09:00 und 10:00 Uhr". Das Netzwerkteam hat keine Überwachung außer Ping-Prüfungen, die alles als "up" anzeigen. Die Leitung bittet das Team, die Ursache zu finden und ein Monitoring einzurichten, damit Störungen auffallen, bevor sich Agentinnen und Agenten melden. Diese Lektion behandelt die Werkzeuge, die ein Netzwerk beobachtbar machen, und die Kennzahlen, die Beschwerden von Nutzenden erklären.
:::

## SNMP-Metriken, Syslog, Flow-Daten und Baselines erfassen

### Was gemessen wird

| Kennzahl | Bedeutung | Typisches Warnsignal |
|---|---|---|
| Verfügbarkeit (Uptime) | Ist das Gerät oder die Leitung aktiv und antwortet | Unterhalb des SLA-Ziels |
| Bandbreitenauslastung | Genutzter Prozentsatz der Leitungskapazität | Dauerhaft über 70 bis 80 % |
| Durchsatz (Throughput) | Tatsächlich pro Sekunde übertragene Nutzdaten | Niedriger als für die Leitung erwartet |
| Latenz | Verzögerung eines Pakets auf dem Weg durch das Netz | Über etwa 150 ms in eine Richtung für Sprache |
| Jitter | Schwankung der Latenz zwischen Paketen | Über etwa 30 ms für Sprache |
| Paketverlust (Packet Loss) | Pakete, die niemals ankommen | Über etwa 1 % beeinträchtigt Sprache und Video |
| Schnittstellenfehler | CRC-Fehler, Runts, Giants, Discards | Jeder stetige Anstieg |
| CPU und Speicher | Geräteressourcen | Dauerhaft hohe Auslastung |
| Temperatur und Stromversorgung | Umgebungsdaten | Oberhalb der Herstellergrenzwerte |

### SNMP

Das **Simple Network Management Protocol** erlaubt es einem **Manager** (dem Überwachungssystem), Daten von **Agenten** auf Geräten auszulesen. Daten sind in einer **Management Information Base (MIB)** organisiert, und jeder Wert besitzt einen **Object Identifier (OID)**. Operationen sind **Get** (Wert lesen), **Set** (Wert ändern), **Walk** (Teilbaum auslesen) und **Trap** oder **Inform** (der Agent alarmiert den Manager). SNMP nutzt UDP **161** für Abfragen und **162** für Traps.

- **SNMPv1 und v2c** verwenden **Community Strings**, die im Klartext übertragen werden. v2c ergänzte Bulk-Abfragen.
- **SNMPv3** ergänzt das **User-based Security Model** mit Authentifizierung und Verschlüsselung (authPriv). Nutzen Sie v3, wo immer möglich.

### Protokolle: Syslog und SIEM

Geräte senden Ereignismeldungen per **Syslog** (UDP oder TCP **514**, TLS auf 6514) an einen zentralen Server. Jede Meldung besitzt eine **Facility** und eine **Severity** von 0 (Emergency) bis 7 (Debug). Durch zentrale Sammlung lassen sich Ereignisse geräteübergreifend durchsuchen und nach einem Neustart eines Geräts erhalten. Ein **SIEM** sammelt Protokolle aus vielen Quellen, korreliert sie, löst Alarme aus und bewahrt Aufzeichnungen für Untersuchungen auf.

### Flow-Daten

**NetFlow** (Cisco) und der Standard **IPFIX** exportieren Zusammenfassungen von Verkehrsflüssen: Quell- und Zieladressen sowie -ports, Protokoll, Bytes und Pakete sowie Zeitstempel. Ein Flow Collector zeigt, **wer mit wem und wie viel kommuniziert**, ohne Nutzdaten aufzuzeichnen. sFlow tastet Pakete stichprobenartig für ähnliche Einblicke ab.

### Paketmitschnitt und Port Mirroring

**Paketanalysatoren** (Wireshark, tcpdump) zeichnen Pakete auf und dekodieren sie für eine detaillierte Fehlersuche. Um Datenverkehr mitzuschneiden, der nicht an Ihren Rechner adressiert ist, nutzen Sie **Port Mirroring** (SPAN) auf einem Switch, der den Verkehr eines Ports oder VLANs auf einen Monitoring-Port kopiert, oder einen Netzwerk-**TAP**, ein Hardware-Gerät, das den Verkehr direkt in der Leitung abzweigt.

### Weitere Überwachungswerkzeuge

- **API-basiertes Monitoring** und **Streaming Telemetry** moderner Geräte.
- **Synthetische Tests** (geplante Messsonden, die Antwortzeiten von verschiedenen Standorten messen).
- **Network Discovery**-Werkzeuge, die Geräte und Verbindungen kartieren.
- **Alarmierung (Alerting)** mit Schwellenwerten und Eskalation sowie Dashboards für Trends.

### Auswahl geeigneter Alarme

Monitoring erzeugt weit mehr Daten, als Menschen lesen können; entscheiden Sie daher, was einen Alarm verdient:

- **Verfügbarkeit**: Ausfall eines Core-Geräts, Uplinks oder Internetanschlusses.
- **Sättigung**: Auslastung über einem Schwellenwert über einen anhaltenden Zeitraum (zum Beispiel 80 Prozent für 10 Minuten), nicht bei einzelnen Spitzen.
- **Fehler**: Fehlerzähler auf Schnittstellen, die kontinuierlich steigen.
- **Qualität**: Latenz, Jitter oder Paketverlust oberhalb der Zielwerte für Sprache und Video.
- **Umgebung**: Ausfälle von Temperatur-, Netzteil- oder Lüfterwerten.
- **Sicherheitsereignisse**: Konfigurationsänderungen, fehlgeschlagene Anmeldungen, Port-Security-Verstöße.

Jeder Alarm benötigt eine verantwortliche Stelle und eine dokumentierte erste Maßnahme. Alarme, auf die niemand reagiert, sollten angepasst oder entfernt werden, weil sie das Team daran gewöhnen, das Alarmsystem zu ignorieren. Dashboards, Berichte und Kapazitätstrends decken alles ab, was nützlich, aber nicht zeitkritisch ist.

## Normale Lastspitzen von Störanomalien unterscheiden

Das Team richtet das Monitoring ein und untersucht den Vorfall:

1. **SNMPv3** auf allen Switches und Routern, jede Minute abgefragt für Schnittstellenzähler, CPU und Speicher:

```
snmp-server group MON v3 priv
snmp-server user nms MON v3 auth sha <auth-pass> priv aes 128 <priv-pass>
snmp-server host 10.0.99.20 version 3 priv nms
```

2. **Syslog** an einen zentralen Server ab Severity 6 (Informational) aufwärts.
3. **IPFIX**-Export vom Internet-Router zu einem Flow Collector.
4. **Synthetische Sprachtests** zwischen dem Callcenter und dem VoIP-Anbieter im Minutentakt zur Messung von Latenz, Jitter und Paketverlust.

Am nächsten Morgen zeigen die Diagramme:

```
09:00-10:00  WAN link utilization 96 %   jitter 48 ms   loss 2.1 %
Top flow:    10.1.20.33 -> update CDN, 410 Mbps, TCP 443
```

Die Flow-Daten zeigen, dass ein Software-Update-Server um 09:00 Uhr große Updates für alle Agenten-PCs herunterlädt und die WAN-Leitung auslastet. Sprachpakete stauen sich dahinter, was Jitter und Paketverlust verursacht. Die Lösung: Das Update-Zeitfenster wird auf 02:00 Uhr verlegt und eine **QoS**-Richtlinie priorisiert Sprache. Alarme werden nun ausgelöst, wenn die WAN-Auslastung 10 Minuten lang über 80 Prozent bleibt oder der Jitter 30 ms überschreitet.

Erzwingen Sie SNMPv3 mit Authentifizierung und Verschlüsselung sowie NTP-synchronisiertes Syslog.

### Ein Symptom in einen begrenzten Monitoringtest überführen

Beim Ticket des Callcenters dokumentieren Sie Zeitfenster, Standort, Anwendung und Auswirkungen gemeinsam. Vergleichen Sie eine fünfminütige Basislinie aus einer ruhigen Zeit mit dem Zeitraum von 09:00 bis 10:00 Uhr. Der Flow-Collector identifiziert den Update-Server und die Ziel-CDN; Schnittstellenzähler zeigen anhaltende WAN-Auslastung und zunehmende Discards. Synthetische Sprachtests liefern Jitter- und Verlustwerte, die zu den Meldungen passen. Ein einzelner hoher Messpunkt genügt nicht für einen Alarm. Die vereinbarte Schwelle lautet: mehr als 80 Prozent Auslastung über zehn Minuten oder Jitter über 30 ms. Der Alarm nennt die zuständige Bereitschaft und die erste Maßnahme. Vergleichen Sie nach der Terminänderung dieselben Kennzahlen im selben Zeitfenster des nächsten Arbeitstags. Bestätigen Sie den Abschluss der Softwareverteilung, die Rückkehr der Sprachqualität zur Basislinie und das Ende des Alarms. SNMP-Abfragen und Benachrichtigungen laufen über einen geschützten Managementpfad mit SNMPv3 authPriv; Lese- und Schreibrechte sind auf die Monitoringrolle begrenzt. Protokolle werden zentral mit synchronisierter Zeit gespeichert. Paketmitschnitte sind geschützt, weil sie Benutzer- oder Anwendungsdaten enthalten können. Wiederholt sich ein Link-Flap, erfassen Sie nur kurz auf dem freigegebenen SPAN-Monitoringport und beenden die Aufnahme, sobald die Belege ausreichen. Fügen Sie Diagramm, Flow-Datensatz, Konfigurationsänderung und Nachher-Vergleich dem Ticket hinzu.

:::predict Welcher SNMP-Mechanismus erlaubt einem Switch, einen Link-Down sofort zu melden?
Ein SNMP-Trap (oder Inform) meldet Ereignisse aktiv an das NMS, statt auf das nächste Polling zu warten.
:::

:::warning Keine SNMPv1- oder SNMPv2c-Community-Strings in gerouteten Netzen einsetzen
- **Nur Ping-Überwachung.** Ein Gerät kann auf Ping antworten, während seine Leitungen überlastet sind oder Fehler produzieren. Überwachen Sie Auslastung, Fehler, Latenz und Jitter.
- **SNMPv2c mit dem Standard-Community-String "public".** Jede Person im Netz kann Gerätedaten auslesen. Nutzen Sie SNMPv3 mit Authentifizierung und Verschlüsselung.
- **Protokolle nur lokal auf Geräten belassen.** Sie gehen beim Neustart verloren und lassen sich schlecht durchsuchen. Senden Sie sie an einen zentralen Server.
- **Auf dem falschen Port mitschneiden.** Ohne SPAN oder TAP sehen Sie nur Ihren eigenen Verkehr.
- **Alarme bei jeder einzelnen Spitze.** Teams beginnen, sie zu ignorieren. Alarmieren Sie bei anhaltenden Schwellenwertüberschreitungen und wichtigen Ereignissen.
- **Keine Baseline.** Ohne Historie lässt sich nicht beurteilen, ob 60 Prozent Auslastung normal sind.
- **Das Monitoringsystem nur aus sich selbst heraus überwachen.** Fällt der Monitoring-Server oder dessen Netzpfad aus, erhält niemand Alarme. Ergänzen Sie eine externe Heartbeat-Prüfung, etwa einen Cloud-Dienst, der alle paar Minuten ein Signal erwartet und bei Ausbleiben alarmiert.
:::

:::exam-lens Monitoring-Protokolle und Kennzahlen für proaktive Transparenz wählen
- Auswählen von Monitoring-Werkzeugen für ein Szenario: SNMP (Versionen, MIB, OID, Traps), Syslog, SIEM, Flow-Daten, Paketmitschnitt, Port Mirroring.
- Kennen der Ports: SNMP 161/162, Syslog 514.
- Interpretieren von Kennzahlen: Auslastung, Durchsatz, Latenz, Jitter, Paketverlust und Schnittstellenfehler.
- Erklären von Alarmierung, Baselines und Dashboards.

Wichtige Punkte:

- Überwachen Sie Verfügbarkeit, Auslastung, Fehler, Latenz, Jitter und Paketverlust, nicht nur Ping.
- SNMPv3 liest Gerätedaten sicher aus; Traps senden Alarme.
- Syslog und SIEM zentralisieren und korrelieren Ereignisse.
- NetFlow und IPFIX zeigen, wer mit wem kommuniziert; Paketmitschnitte mit SPAN oder TAP zeigen die Details.
- Baselines und sinnvolle Alarmschwellen verwandeln Messdaten in Frühwarnsignale.
:::
