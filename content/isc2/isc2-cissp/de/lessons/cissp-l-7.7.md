---
id: cissp-l-7.7
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.7
lang: de
title: Erkennungs- und Präventivmaßnahmen betreiben und warten
summary: Betrieb von Firewalls, IDS und IPS, Allow- und Deny-Listen, Sicherheitsdiensten Dritter, Sandboxing, Honeypots, Anti-Malware sowie auf
  Machine Learning basierenden Werkzeugen, damit sie funktionsfähig bleiben, abgestimmt sind und geprüft werden.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
  title: SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy (NIST)
  checked: 2026-11-25
  expect:
  - firewall
- url: https://csrc.nist.gov/glossary/term/honeypot
  title: Honeypot (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - honeypot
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
Ein Logistikunternehmen verfügte auf dem Papier über einen guten Sicherheits-Stack: Next-Generation-Firewalls, ein IPS, eine E-Mail-Sandbox und EDR auf jedem Laptop. Eine Überprüfung nach einem durch Phishing ausgelösten Einbruch zeigt, wie er in der Praxis verfallen war. Die Firewall enthielt 3.800 Regeln, darunter 900 „any any“-Regeln aus alten Projekten. Das IPS lief im reinen Erkennungsmodus, weil eine Regel einmal eine Geschäftsanwendung blockiert hatte. Die E-Mail-Sandbox wurde für eine Liste „vertrauenswürdiger“ Partner-Domains umgangen, von denen eine kompromittiert war. Und EDR war auf 11 Prozent der Laptops von Benutzern mit lokalen Admin-Rechten deaktiviert worden. Die Botschaft des CISO an das Betriebsteam ist kurz: „Kontrollen zu kaufen ist nicht dasselbe, wie sie zu betreiben.“
:::

## Was Sie wissen müssen

### Firewalls

Firewalls setzen Regeln für den Datenverkehr zwischen Zonen durch. Sie gut zu betreiben bedeutet:

- **Default Deny**: Nur das Nötige erlauben; alles andere verbieten.
- **Regeldokumentation**: Jede Regel hat einen Verantwortlichen, eine geschäftliche Begründung, ein Ticket und möglichst ein Ablaufdatum.
- **Regelüberprüfungen**: Ungenutzte, doppelte, verdeckte (shadowed) und zu weit gefasste Regeln planmäßig entfernen. NIST SP 800-41 empfiehlt risikobasierte Richtlinien und regelmäßige Überprüfungen.
- **Änderungskontrolle**: Regeländerungen durchlaufen den Änderungsprozess.
- **Protokollierung**: Abgelehnten und wichtigen erlaubten Verkehr an das SIEM protokollieren.

Die Bandbreite reicht von Paketfiltern und Stateful Firewalls bis hin zu Application Proxies, Next-Generation-Firewalls und Web Application Firewalls.

### IDS und IPS

Intrusion Detection Systems alarmieren; Intrusion Prevention Systems blockieren inline. Zum Betrieb gehören Signatur-Updates, Feintuning zur Reduzierung von Fehlalarmen, Platzierung an Stellen mit sichtbarem Verkehr (einschließlich entschlüsseltem Verkehr, sofern die Richtlinie dies erlaubt) sowie ein Plan, Regeln nach Tests vom Erkennungs- in den Blockiermodus zu überführen, statt das gesamte System dauerhaft im Erkennungsmodus zu belassen.

### Allow-Listen und Deny-Listen

| Ansatz | Funktionsweise | Stärke | Schwäche |
|---|---|---|---|
| Deny-Liste (Blockliste) | Bekannt schädliche Elemente blockieren: Malware-Hashes, schädliche Domains, IPs | Leicht einzuführen; geringe Beeinträchtigung des Betriebs | Verpasst neue und unbekannte Bedrohungen |
| Allow-Liste | Nur bekannt gute Elemente zulassen: freigegebene Anwendungen, Ziele | Stark gegen unbekannte Bedrohungen | Erfordert Pflege; kann legitime Arbeit blockieren |

Application Allow-Listing auf Servern und kritischen Endpunkten gehört zu den wirksamsten Kontrollen gegen Malware. Listen benötigen Verantwortliche und regelmäßige Überprüfungen.

### Sicherheitsdienste Dritter

Organisationen nutzen häufig Managed Security Services: Managed Detection and Response (MDR), verwaltete Firewalls, DDoS-Schutz, E-Mail-Sicherheit und Secure Web Gateways aus der Cloud. Auch ihr Betrieb erfordert Aufsicht: klare SLAs, Zugriff auf Protokolle und Alarme, festgelegte Eskalations- und Reaktionsbefugnisse sowie regelmäßige Überprüfung der Leistung des Anbieters.

### Sandboxing

Eine **Sandbox** führt verdächtige Dateien oder Links in einer isolierten Umgebung aus und beobachtet ihr Verhalten vor der Zustellung. Sandboxes fangen Malware ab, die Signaturen übersehen, doch Angreifer versuchen sie mit Verzögerungen und Umgebungsprüfungen zu umgehen. Ausnahmelisten, etwa für „vertrauenswürdige“ Absender-Domains, schwächen sie.

### Honeypots und Honeynets

Ein **Honeypot** ist ein Locksystem, das Angreifer anziehen soll, sodass jede Interaktion per Definition verdächtig ist. Ein Honeynet ist ein Netzwerk aus Honeypots. **Honeytokens** sind gefälschte Zugangsdaten oder Datensätze, die dort platziert werden, wo nur ein Eindringling sie nutzen würde. Sie liefern verlässliche Alarme mit wenigen Fehlalarmen. Sie müssen isoliert sein, damit sie nicht als Ausgangspunkt für weitere Angriffe dienen können, und dürfen keine Verleitung (Entrapment) darstellen: Sie erkennen Angriffe, regen aber keine Straftaten an, die sonst nicht stattgefunden hätten.

### Anti-Malware

Anti-Malware hat sich von signaturbasiertem Antivirus zu **Endpoint Protection Platforms** und **EDR** weiterentwickelt, die Signaturen, Verhaltensanalyse, Exploit-Prävention und Reaktionsmaßnahmen kombinieren. NIST SP 800-83 behandelt die Prävention und Handhabung von Malware. Zum Betrieb gehören Abdeckungsüberwachung (jedes Gerät hat einen gesunden Agenten), Manipulationsschutz (Tamper Protection), damit Benutzer ihn nicht deaktivieren können, zeitnahe Updates und Untersuchung von Alarmen.

### Werkzeuge auf Basis von Machine Learning und KI

Viele Erkennungswerkzeuge nutzen **Machine Learning**, um Dateien zu klassifizieren, anomales Verhalten zu erkennen oder Risiken zu bewerten. Sie können neue Bedrohungen entdecken, benötigen jedoch gute Trainingsdaten, Feintuning und menschliche Überprüfung der Ergebnisse. Angreifer könnten versuchen, Modelle zu umgehen oder zu vergiften. Behandeln Sie deren Ausgaben als Signale für Analysten, mit gemessenen Raten für False Positives und False Negatives.

### Kontrollen wirksam halten

Alle präventiven und detektiven Kontrollen brauchen dieselbe Betriebsroutine: Abdeckungsprüfungen, Zustandsüberwachung, Updates, Feintuning, Änderungskontrolle, Tests (etwa durch Breach and Attack Simulation) und regelmäßige Überprüfungen.

### Prüfen, ob Kontrollen noch wirken

Kontrollen versagen oft unbemerkt. Eine Firewall-Regeländerung kann einen Port öffnen, ein EDR-Update kann auf einigen Geräten stehen bleiben, und eine Sandbox kann ihre Lizenz verlieren. Regelmäßige Prüfungen decken dies auf: sichere Testdateien, die Anti-Malware erkennen muss, geplante Scans zur Bestätigung, dass nur freigegebene Ports offen sind, sowie simulierte Angriffstechniken, die Alarme auslösen sollten. Eine Kontrolle, die längere Zeit nicht getestet wurde, sollte als unbewiesen gelten.

## So funktioniert es in der Praxis

### Der Betriebsplan des Logistikunternehmens

```text
Firewall:    Regelbereinigungsprojekt -> 900 any-any-Regeln auf Verantwortliche zurückgeführt;
             640 entfernt, 260 eingeschränkt; vierteljährliche Prüfung; jede neue Regel braucht Verantwortlichen + Ablaufdatum
IPS:         Blockierung für hochzuverlässige Signaturen aktiviert; Ausnahme für Geschäftsanwendung
             auf ihre zwei Server eingegrenzt; übrige Regeln in 3 Wellen auf Blockieren umgestellt
Sandbox:     Ausnahmeliste „vertrauenswürdige Domains“ entfernt; Partner werden wie alle anderen gescannt
EDR:         lokale Admin-Rechte bei Benutzern entfernt; Tamper Protection aktiviert; täglicher
             Abdeckungsbericht, Geräte ohne gesunden Agenten verlieren Netzwerkzugriff über NAC
Allow-Liste: Application Allow-Listing auf allen Servern und Lager-Kiosksystemen
Honeytokens: gefälschtes Admin-Konto und gefälschte „passwords.xlsx“ auf Dateiservern,
             jede Nutzung -> Alarm mit Schweregrad 1
MDR:         Anbietervertrag aktualisiert mit 15-Minuten-Eskalation bei kritischen Alarmen
             und Befugnis zur Isolierung von Endpunkten
```

### Messung des Kontrollzustands

| Kennzahl | Ziel |
|---|---|
| Endpunkte mit gesundem EDR-Agenten | >= 99% |
| Firewall-Regeln mit Verantwortlichem und Prüfdatum | 100% |
| IPS-Signaturen im Blockiermodus (hohe Zuverlässigkeit) | 100% |
| Sandbox-Ausnahmeeinträge | 0 ohne dokumentierte Ausnahme |

:::predict Der Agent auf einem Lagerendgerät meldet einen einwandfreien Zustand, doch seine letzte zentrale Rückmeldung liegt vier Tage zurück. Welche Schlussfolgerung sollte die Analystin ziehen?
Der Schutzstatus des Endgeräts ist nicht verifiziert. Prüfen Sie den Verwaltungsdienst und die Verbindung des Endgeräts. Bestätigen Sie den lokalen Richtlinien- und Signaturstatus anhand genehmigter Zustandsaufzeichnungen und erstellen Sie ein Vorfall- oder Wartungsticket, falls die Meldelücke bestehen bleibt. Zählen Sie das Gerät erst dann als überwacht, wenn aktuelle Belege den Zustand bestätigen.
:::

Eine Kontrollprüfung sollte jedes Werkzeug mit einem festgelegten Sicherheitszweck und einer verantwortlichen Person verknüpfen. In einem Logistikunternehmen kann eine Firewallregel einen Lagerdienst schützen, während der Endgeräteschutz die Arbeitsplätze der Beschäftigten absichert. Das Team sollte für jede Kontrolle System, erwartetes Verhalten, Ziel der Meldungen und Überprüfungsdatum festhalten. Ein Dashboard, das die Installation eines Agenten zeigt, beweist nicht, dass dieser wie vorgesehen meldet oder blockiert. Eine sichere Validierung verwendet genehmigte Testereignisse, den Zustandsstatus des Anbieters und dokumentierte Konfigurationsprüfungen. Die Analystin hält das Ergebnis fest und eröffnet ein Änderungsticket, wenn eine Kontrolle veraltet oder falsch konfiguriert ist. Diese Belege helfen außerdem, eine Abdeckungslücke von einer Überwachungslücke zu unterscheiden. Bei einem Ausfall sollte die Reaktion den vorgesehenen Schutz wiederherstellen, den Zeitraum der möglichen Gefährdung bewerten und die verantwortliche Person informieren. Eine erneute Prüfung nach der Behebung bestätigt, dass die Korrektur funktioniert hat. Die Aufzeichnung unterstützt betriebliche Entscheidungen, ohne die Anzahl der Werkzeuge mit dem erreichten Schutz gleichzusetzen.

:::warning Häufige Fehler
- **Regelwucher.** Firewalls sammeln breite, ungenutzte Regeln an; prüfen Sie sie und setzen Sie Ablaufdaten.
- **IPS dauerhaft im reinen Erkennungsmodus lassen.** Stimmen Sie Regeln ab und wechseln Sie schrittweise in den Präventionsmodus.
- **Ausnahmelisten für „vertrauenswürdige“ Partner.** Auch vertrauenswürdige Partner werden kompromittiert.
- **Benutzern erlauben, den Endpunktschutz zu deaktivieren.** Nutzen Sie Tamper Protection und entfernen Sie lokale Admin-Rechte.
- **Honeypots einsetzen, von denen aus andere angegriffen werden können.** Isolieren Sie sie sorgfältig.
- **Ausgaben von Machine Learning blind vertrauen.** Messen und überprüfen Sie die Ergebnisse.
:::

:::exam-lens Prüfungsschwerpunkt
- Beschreiben, wie Firewalls, IDS und IPS wirksam betrieben werden.
- Allow-Listen und Deny-Listen vergleichen.
- Sandboxing, Honeypots und Honeytokens sowie deren Grenzen erklären.
- Die erforderliche Aufsicht über Sicherheitsdienste Dritter beschreiben.
- Rolle und Grenzen von Anti-Malware- und Machine-Learning-Werkzeugen erläutern.
:::

## Zusammenfassung

- Kontrollen wirken nur, wenn sie betrieben werden: gewartet, abgestimmt, überwacht und überprüft.
- Firewalls brauchen Default Deny, zugewiesene Verantwortliche je Regel und regelmäßige Bereinigung.
- IPS sollten hochzuverlässige Bedrohungen blockieren und nicht nur alarmieren.
- Allow-Listen stoppen unbekannte Bedrohungen; Deny-Listen stoppen nur bekannte.
- Sandboxes, Honeypots und Honeytokens erhöhen die Erkennungstiefe.
- Endpunktschutz erfordert vollständige Abdeckung und Manipulationsschutz; ML-Werkzeuge brauchen menschliche Überprüfung.
