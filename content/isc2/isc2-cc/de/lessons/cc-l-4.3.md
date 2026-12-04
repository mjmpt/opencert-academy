---
id: cc-l-4.3
exam: isc2-cc
lang: de
title: "Cloud-Sicherheit: Dienst- und Bereitstellungsmodelle, geteilte Verantwortung und häufige Risiken"
summary: "Die NIST-Definition von Cloud-Computing (wesentliche Merkmale, Dienst- und Bereitstellungsmodelle), wer im Modell der geteilten Verantwortung was absichert, und die häufigsten Cloud-Risiken (Fehlkonfiguration, schwache Identitäten, Datenoffenlegung, KI-Dienste) samt ihren Kontrollen."
---

## Szenario

Ein Reisebüro verlagert innerhalb von sechs Monaten sein Buchungssystem, seine E-Mails und seine Dateiablage in die Cloud. Kurz darauf meldet sich ein Sicherheitsforscher per E-Mail: Ein Speicher-Bucket mit 80.000 Reisepass-Scans ist öffentlich im Internet zugänglich. Der Support des Cloud-Anbieters antwortet, die Plattform sei sicher und die Bucket-Einstellungen lägen in der Wahl des Kunden. Der Geschäftsführer ist irritiert: „Ich dachte, der Cloud-Anbieter kümmert sich um die Sicherheit.“ Die neue Sicherheitsbeauftragte wird gebeten zu erklären, wer wofür verantwortlich ist, und dafür zu sorgen, dass sich so etwas nicht wiederholt.

## Was Sie wissen müssen

### Was Cloud-Computing ist

NIST SP 800-145 definiert **Cloud-Computing** als ein Modell, das bequemen, bedarfsgerechten Netzwerkzugriff auf einen gemeinsam genutzten Pool konfigurierbarer Rechenressourcen ermöglicht, die sich mit minimalem Verwaltungsaufwand schnell bereitstellen und wieder freigeben lassen.

### Fünf wesentliche Merkmale

1. **On-Demand-Self-Service**: Kunden stellen Ressourcen selbst bereit, ohne menschliches Eingreifen beim Anbieter.
2. **Breiter Netzwerkzugriff**: Dienste stehen über das Netzwerk auf vielen Gerätetypen zur Verfügung.
3. **Ressourcen-Pooling**: Der Anbieter bedient viele Kunden (**Mandantenfähigkeit / Multi-Tenancy**) aus gemeinsam genutzten Ressourcen.
4. **Schnelle Elastizität**: Ressourcen lassen sich schnell und oft automatisch hoch- und herunterskalieren.
5. **Messbarer Dienst**: Die Nutzung wird erfasst, sodass Kunden bezahlen, was sie verbrauchen.

### Dienstmodelle

- **Infrastructure as a Service (IaaS)**: Der Anbieter stellt virtuelle Maschinen, Speicher und Netzwerke bereit. Der Kunde verwaltet Betriebssystem, Middleware, Anwendungen und Daten. Beispiel: eigene Server auf Cloud-VMs betreiben.
- **Platform as a Service (PaaS)**: Der Anbieter verwaltet Infrastruktur und Plattform (Betriebssystem, Laufzeitumgebung, Datenbank-Engine). Der Kunde verwaltet Anwendungen und Daten. Beispiel: eine verwaltete Datenbank oder ein App-Hosting-Dienst.
- **Software as a Service (SaaS)**: Der Anbieter stellt eine vollständige Anwendung bereit. Der Kunde verwaltet seine Daten, Benutzer und Einstellungen. Beispiel: Online-E-Mail und Office-Pakete.

### Bereitstellungsmodelle

- **Public Cloud**: Dienste, die ein Anbieter der breiten Öffentlichkeit auf gemeinsam genutzter Infrastruktur anbietet.
- **Private Cloud**: Wird von einer einzelnen Organisation genutzt, entweder vor Ort oder gehostet.
- **Community Cloud**: Wird von Organisationen mit gemeinsamen Anforderungen geteilt, etwa Behörden.
- **Hybrid Cloud**: Kombination aus zwei oder mehr dieser Modelle, wobei Daten und Anwendungen zwischen ihnen wechseln können.
- **Multicloud** (kein NIST-Modell, aber weit verbreitet): Nutzung von Diensten mehrerer Public-Cloud-Anbieter.

### Geteilte Verantwortung

In jedem Modell wird die Sicherheit zwischen Anbieter und Kunde **geteilt**:

- Der **Anbieter** ist immer für die physischen Rechenzentren, die Hardware und die zugrunde liegende Cloud-Infrastruktur verantwortlich.
- Der **Kunde** ist immer für seine **Daten**, seine **Identitäten und Zugriffe** sowie die **Konfiguration** der genutzten Dienste verantwortlich.
- Dazwischen verschiebt sich die Verantwortung je nach Modell: Bei IaaS patcht der Kunde das Betriebssystem, bei PaaS übernimmt das der Anbieter, und bei SaaS betreibt der Anbieter die gesamte Anwendung.

Der offene Bucket fällt in die Verantwortung des Kunden: Der Anbieter hat einen sicheren Speicherdienst bereitgestellt, aber der Kunde hat den öffentlichen Zugriff gewählt.

### Häufige Cloud-Risiken

- **Fehlkonfiguration**: öffentlicher Speicher, offene Verwaltungsports, deaktivierte Protokollierung. Die häufigste Ursache für Datenoffenlegungen in der Cloud.
- **Schwaches Identitäts- und Zugriffsmanagement**: fehlende MFA, zu weit gefasste Rollen, geleakte Zugriffsschlüssel in Code-Repositories.
- **Unsichere Schnittstellen und APIs**: offengelegte APIs ohne Authentifizierung oder Ratenbegrenzung.
- **Datenoffenlegung und Datenresidenz**: Daten werden in der falschen Region gespeichert oder zu breit freigegeben.
- **Kontoübernahme**: gestohlene Administratorzugangsdaten verschaffen Kontrolle über die gesamte Umgebung.
- **Mangelnde Transparenz**: Schatten-IT und unbekannte Ressourcen.
- **Anbieterabhängigkeit (Vendor Lock-in) und Anbieterausfall**: Abhängigkeit von Verfügbarkeit und Bedingungen eines einzelnen Anbieters.
- **KI-Dienste**: Daten, die an Cloud-KI-Dienste gesendet werden, können über das Erwartete hinaus gespeichert oder verwendet werden; Prompt Injection kann KI-Anwendungen dazu bringen, Daten preiszugeben.

### Cloud-Sicherheitskontrollen

- **Starkes IAM**: MFA, Rollen nach dem Prinzip der geringsten Rechte, keine langlebigen Schlüssel, regelmäßige Überprüfungen.
- **Verschlüsselung** ruhender Daten und während der Übertragung mit Schlüsselverwaltung (vom Anbieter oder vom Kunden verwaltete Schlüssel).
- **Sichere Konfigurations-Baselines** und **Cloud Security Posture Management (CSPM)**-Tools, die Fehlkonfigurationen erkennen.
- **Protokollierung und Überwachung** von Verwaltungsaktionen und Datenzugriffen.
- **Netzwerkkontrollen**: private Endpunkte, Sicherheitsgruppen, standardmäßig kein öffentlicher Zugriff.
- **Verträge und Nachweise**: Service Level Agreements, Vereinbarungen zur Auftragsverarbeitung, Prüfberichte des Anbieters (wie SOC 2 oder ISO/IEC-27001-Zertifikate), Prüfungsrechte und Ausstiegspläne.
- **Backups**, die von einem einzelnen Konto oder einer einzelnen Region unabhängig sind.

### Planung des Cloud-Ausstiegs

Verträge sollten festlegen, wie Daten zurückgegeben und gelöscht werden, wenn die Organisation den Anbieter verlässt, damit der Ausstieg nicht selbst zu einem Datenrisiko wird.

## So funktioniert es in der Praxis

Die Reaktion der Sicherheitsbeauftragten:

```text
Sofortmaßnahmen
  - Öffentlichen Zugriff auf den Bucket blockieren; kontoweites "Block Public Access" aktivieren
  - Zugriffsprotokolle prüfen: wer hat was wann heruntergeladen (Bewertung der Datenschutzverletzung)
  - Datenschutzbeauftragten für Entscheidungen zur Meldepflicht informieren
Verantwortungsübersicht (mit der Geschäftsleitung geteilt)
  Buchungssystem (IaaS-VMs): Reisebüro patcht OS, konfiguriert Firewall, Daten, IAM
  E-Mail (SaaS): Anbieter betreibt App; Reisebüro verwaltet Benutzer, MFA, Freigabeeinstellungen
  Dateiablage (PaaS-Objektspeicher): Anbieter betreibt Dienst; Reisebüro legt Zugriff fest
Laufende Kontrollen
  - MFA für alle Cloud-Admins; 14 ungenutzte Zugriffsschlüssel entfernen
  - CSPM-Tool: täglicher Scan, Alarme bei öffentlichem Speicher oder offenen Ports
  - Verschlüsselung ruhender Daten mit kundenverwalteten Schlüsseln für Reisepass-Scans
  - Protokollierung aller Datenzugriffe in ein separates Sicherheitskonto
  - KI-Richtlinie: keine Reisepass- oder Kundendaten in öffentliche KI-Tools eingeben
  - SOC-2-Bericht des Anbieters jährlich prüfen
```

### Erklärung für die Geschäftsführung

Die Sicherheitsbeauftragte erstellt eine einfache Tabelle: Zeilen für den Anbieter (Gebäude, Hardware, Plattformsoftware) und Zeilen für das Reisebüro (Daten, Benutzer, Einstellungen). Der offene Bucket liegt klar in den Zeilen des Reisebüros. Der Geschäftsführer versteht nun, dass der Umzug in die Cloud zwar die Hardwarearbeit ausgelagert hat, nicht aber die Pflicht zum Schutz von Kundendaten.

### Wiederholung verhindern

Das CSPM-Tool meldet bereits in der ersten Woche zwei weitere riskante Einstellungen: eine Datenbank mit öffentlicher IP-Adresse und eine in einer Region deaktivierte Protokollierung. Beide werden innerhalb eines Tages behoben.

## Häufige Fehler

- **Annehmen, dass der Anbieter die gesamte Sicherheit übernimmt.** Daten, Zugriffe und Konfiguration liegen immer beim Kunden.
- **Dienstmodelle verwechseln.** Bei IaaS patcht der Kunde das Betriebssystem, bei PaaS und SaaS nicht.
- **Standard- oder öffentliche Einstellungen** bei Speicher und Datenbanken belassen.
- **Zugriffsschlüssel im Quellcode speichern.**
- **Verträge und Ausstiegspläne ignorieren**, wenn ein Anbieter ausgewählt wird.

## Prüfungsschwerpunkt

- Die wesentlichen Merkmale von Cloud-Computing nach NIST wiedergeben.
- IaaS, PaaS und SaaS sowie die Bereitstellungsmodelle unterscheiden.
- Das Modell der geteilten Verantwortung auf ein Szenario anwenden.
- Häufige Cloud-Risiken und die passenden Kontrollen benennen.

## Zusammenfassung

- Cloud-Computing ist bedarfsgerecht, über das Netzwerk erreichbar, gepoolt, elastisch und messbar.
- IaaS, PaaS und SaaS verlagern in dieser Reihenfolge immer mehr Verwaltungsaufgaben zum Anbieter.
- Public, Private, Community und Hybrid sind die NIST-Bereitstellungsmodelle.
- Kunden tragen immer die Verantwortung für ihre Daten, Identitäten und Konfigurationen.
- Fehlkonfiguration und schwaches IAM sind die größten Cloud-Risiken; CSPM, MFA, Verschlüsselung und Protokollierung reduzieren sie.
