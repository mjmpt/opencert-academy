---
id: ccsp-l-5.6
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-5.6
lang: de
title: 'Steuerung des Sicherheitsbetriebs: SOC, Monitoring, Incident Management und Schwachstellenbewertung'
summary: 'Wie der Sicherheitsbetrieb für die Cloud geführt wird: das Security Operations Center, intelligentes Monitoring von Sicherheitskontrollen
  (Firewalls, IDS, IPS, Honeypots, Network Security Groups), Protokollerfassung und -analyse mit SIEM, Incident Management und Schwachstellenbewertungen.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
  title: NIST SP 800-61 Rev. 3, Incident Response Recommendations
  checked: 2026-11-24
  expect:
  - incident response
- url: https://csrc.nist.gov/glossary/term/honeypot
  title: Honeypot (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - honeypot
- url: https://csrc.nist.gov/glossary/term/security_information_and_event_management
  title: SIEM (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - security information and event management
- url: https://csrc.nist.gov/pubs/sp/800/115/final
  title: NIST SP 800-115
  checked: 2026-11-24
  expect:
  - security testing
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
Ein wachsendes Fintech-Unternehmen hat in jedem Cloud-Konto Sicherheitstools aktiviert, aber niemand überwacht sie konsistent. Warnmeldungen landen in einem gemeinsamen Postfach, zwei Analysten arbeiten zu regulären Bürozeiten, Änderungen an Firewalls und Security Groups werden nicht überwacht, und der letzte Schwachstellenscan fand vor einem größeren Plattformumbau statt. Die Geschäftsleitung genehmigt den Aufbau einer Security-Operations-Funktion. Der Cloud Security Manager muss das SOC, das Monitoring, die Vorfallbearbeitung und das Schwachstellenmanagement entwerfen.
:::

## Was Sie wissen müssen

### Das Security Operations Center

Ein **SOC** überwacht, erkennt, analysiert und reagiert auf Sicherheitsereignisse. Modelle: intern (In-House), ausgelagert (Managed Detection and Response) oder hybrid. Zentrale Elemente sind Menschen (abgestufte Analysten, Threat Hunter, Incident Responder, Engineers), Prozesse (Playbooks, Eskalation, Schichtübergabe) und Technologie (SIEM, SOAR, EDR sowie Cloud-Dienste für Posture- und Bedrohungserkennung).

### Intelligentes Monitoring von Sicherheitskontrollen

Sicherheitskontrollen müssen selbst überwacht werden:

- **Firewalls und Network Security Groups**: Regeländerungen, Muster abgelehnter Verbindungen, unerwartete Freigaben.
- **IDS und IPS**: Alarme bei bekannten Angriffssignaturen und Anomalien; Feinabstimmung zur Reduzierung von Rauschen.
- **Honeypots und Honeytokens**: Ködersysteme, -zugangsdaten oder -dateien, die kein legitimer Benutzer anfasst; jede Interaktion ist ein hochverlässlicher Alarm.
- **Cloud-native Bedrohungserkennung**: Anbieterdienste, die Audit-Protokolle, DNS und Flow-Daten auf verdächtiges Verhalten analysieren.
- **Endpoint Detection and Response (EDR)** auf Workloads.
- **Zustand der Kontrollen**: Alarme, wenn eine Kontrolle ausfällt (Protokollierung deaktiviert, Agent entfernt).

„Intelligentes“ Monitoring bedeutet Korrelation, Anreicherung mit Kontext (Kritikalität der Ressource, Benutzerrolle, Threat Intelligence) und Priorisierung, damit Analysten erkennen, was wichtig ist.

### Protokollerfassung und -analyse

Ein **SIEM** sammelt Protokolle von Cloud-Anbietern, Identity Providern, SaaS, Workloads und Netzwerkkontrollen, normalisiert sie, korreliert Ereignisse, löst Alarme aus und unterstützt Untersuchungen. Bewährte Praxis: definierte Anwendungsfälle (Use Cases), die auf Bedrohungen abgebildet sind (etwa MITRE ATT&CK-Techniken), abgestimmte Regeln, an Untersuchungs- und Compliance-Anforderungen angepasste Aufbewahrungsfristen sowie der Schutz des SIEM selbst.

### Incident Management

NIST SP 800-61 Rev. 3 richtet die Vorfallreaktion an den Funktionen des NIST Cybersecurity Framework aus (Govern, Identify, Protect, Detect, Respond, Recover). Praktisches Incident Management umfasst Vorbereitung (Playbooks, Rollen, Tools, Kontakte), Erkennung und Analyse (Triage, Schweregrad), Eindämmung, Beseitigung und Wiederherstellung, Kommunikation sowie Lessons Learned. Cloud-Playbooks decken Szenarien wie kompromittierte Zugangsdaten, öffentlich zugänglichen Speicher, bösartige Ressourcenerstellung und kompromittierte Workloads ab.

### Schwachstellenbewertungen

Regelmäßige Bewertungen decken Schwächen vor Angreifern auf: authentifizierte Schwachstellenscans von Workloads und Images, Bewertungen der Cloud-Konfiguration (Posture Management), Scans von Webanwendungen sowie regelmäßige Penetrationstests (im Rahmen der Anbieterregeln). Ergebnisse werden nach Schweregrad, Ausnutzbarkeit und Exponierung priorisiert, Verantwortlichen zugewiesen und mit SLAs bis zur Behebung nachverfolgt. NIST SP 800-115 beschreibt Test- und Bewertungstechniken.

### Threat Intelligence und Threat Hunting

Monitoring verbessert sich durch **Threat Intelligence**: Indikatoren (bösartige IPs, Domains, Datei-Hashes) aus kommerziellen Feeds, ISACs und von Anbietern sowie Wissen über Angriffstechniken, die für Ihre Branche relevant sind. Reichern Sie Alarme mit diesen Informationen an und nutzen Sie sie für neue Erkennungsregeln. **Threat Hunting** geht noch weiter: Analysten formulieren Hypothesen („ein Angreifer mit einem gestohlenen Token würde nachts Zugriffsschlüssel erstellen“) und durchsuchen Daten proaktiv nach Hinweisen, um Angriffe aufzudecken, die Regeln übersehen haben. Erkenntnisse aus Hunts werden zu neuen automatisierten Erkennungen.

### Überprüfung der Abdeckung

Bilden Sie bestehende Erkennungen auf Cloud-Techniken von MITRE ATT&CK und auf die Top-Risiken des Unternehmens ab und identifizieren Sie Lücken: Techniken ohne Erkennung oder Protokollquelle. Prüfen Sie die Abdeckung vierteljährlich und planen Sie neue Anwendungsfälle dort, wo das Risiko hoch und die Abdeckung gering ist. Abdeckungskarten helfen auch dabei, der Geschäftsleitung zu erklären, was das SOC sehen kann und was nicht.

### Geteilte Verantwortung bei der Erkennung

Anbieter erkennen Bedrohungen für ihre Infrastruktur und bieten möglicherweise Erkennungsdienste an, doch Kunden müssen diese aktivieren, Ergebnisse an das SOC weiterleiten und reagieren. Vereinbaren Sie mit Managed-Providern (MDR), welche Alarme sie durchgehend selbst bearbeiten, welche sie eskalieren und welche Maßnahmen sie eigenständig ergreifen dürfen, etwa das Deaktivieren von Konten.

## So funktioniert es in der Praxis

Das Design des Managers:

1. **Modell**: Hybrides SOC: Ein MDR-Anbieter übernimmt 24x7-Monitoring und Erstreaktion; zwei interne Analysten bearbeiten Eskalationen, Threat Hunting und Engineering.
2. **SIEM-Anwendungsfälle** (erste 30): Anmeldungen mit unmöglicher Reisezeit (Impossible Travel), Zuweisung neuer Admin-Rollen, Deaktivierung der Audit-Protokollierung, Öffnung einer Security Group zum Internet für sensible Ports, Erstellung eines Zugriffsschlüssels für einen privilegierten Benutzer, Massen-Download aus dem Speicher, Hinweise auf Krypto-Mining, Nutzung eines Honeytokens.
3. **Honeytokens**: Gefälschte Zugriffsschlüssel in einem Code-Repository und einer Konfigurationsdatei; jede Nutzung löst einen kritischen Alarm aus.
4. **Kontroll-Monitoring**: Alarme bei jeder Änderung an Firewall-Richtlinien und Network Security Groups in der Produktion, abgeglichen mit Change-Tickets.
5. **Playbooks** in SOAR für kompromittierte Zugangsdaten (Schlüssel deaktivieren, Sitzungen widerrufen, Aktivitäten prüfen) und öffentlich zugänglichen Speicher (öffentlichen Zugriff sperren, Zugriffsprotokolle prüfen, Eigentümer benachrichtigen).
6. **Schwachstellenmanagement**: tägliches Scannen von Images, wöchentliche authentifizierte Workload-Scans, kontinuierliche Posture-Prüfungen, vierteljährliche externe Penetrationstests; monatliche Überprüfung des SLA-Dashboards.

Eine Erkennungsregel in einfacher Form:

```
Anwendungsfall: Security Group für Admin-Ports zum Internet geöffnet
Quelle: Cloud-Audit-Protokolle (Änderungen an Security-Group-Regeln)
Bedingung: neue Ingress-Regel mit Quelle 0.0.0.0/0 oder ::/0 UND Port in (22, 3389, 5432, 3306)
Anreicherung: Kritikalität des Kontos, Abgleich mit Change-Ticket
Schweregrad: hoch (kritisch bei Produktion ohne Ticket)
Reaktion: SOAR widerruft die Regel, benachrichtigt den Eigentümer und eröffnet einen Vorfall
```

Im ersten Quartal sinkt die mittlere Erkennungszeit (Mean Time to Detect) von Tagen auf unter eine Stunde, und zwei Honeytoken-Alarme decken ein geleaktes Repository auf.

### Kennzahlen für den Sicherheitsbetrieb

Messen Sie die mittlere Erkennungszeit (MTTD), die mittlere Reaktionszeit (MTTR), das Alarmvolumen und die Falsch-Positiv-Rate pro Anwendungsfall, die Abdeckung kritischer Protokollquellen sowie die Einhaltung von Schwachstellen-SLAs. Nutzen Sie diese Kennzahlen, um Regeln zu optimieren, Anwendungsfälle zu ergänzen und Investitionen zu begründen.

:::predict Nachweis prüfen: Das Security Operations Center erhält eine Warnung zu einer ungewöhnlichen Änderung an einer Identitätsrichtlinie in der Produktionsumgebung. Der Dienst ist weiterhin verfügbar, und im Änderungsticket ist keine verantwortliche Person eingetragen. Wie sollte die Warnung eingestuft werden?

Die Änderung der nicht zugeordneten Richtlinie als Sicherheitsereignis behandeln, das zeitnah überprüft werden muss, auch wenn der Dienst normal verfügbar ist. Die Warnung mit genehmigten Änderungsnachweisen, Identitätsprüfprotokollen und der verantwortlichen Person für den Dienst abgleichen. Relevante Nachweise gemäß dem Vorfallverfahren sichern und eskalieren, falls sich die Genehmigung nicht bestätigen lässt. Das SOC sollte seine Entscheidung dokumentieren, eine für den Vorfall verantwortliche Person benennen und prüfen, ob die Überwachung den betroffenen Kontrollbereich abdeckt. Der Zustand des Dienstes allein bestimmt nicht den Schweregrad für die Sicherheit.
:::

:::warning Häufige Fehler
- **Alarme in ein gemeinsames Postfach leiten.** Niemand fühlt sich verantwortlich. Leiten Sie Meldungen an ein SOC mit Triage und Eskalation.
- **Tools ohne Feinabstimmung.** Rauschen verdeckt echte Angriffe. Stimmen Sie Regeln ab und entfernen Sie unbrauchbare Regeln.
- **Die Kontrollen selbst nicht überwachen.** Deaktivierte Protokollierung oder geöffnete Regeln bleiben unbemerkt. Alarmieren Sie bei Änderungen an Kontrollen.
- **Keine Cloud-spezifischen Playbooks.** Einsatzkräfte improvisieren. Bereiten Sie Playbooks für typische Cloud-Vorfälle vor.
- **Schwachstellenbefunde ohne Verantwortliche.** Sie werden nie behoben. Weisen Sie Eigentümer und SLAs zu.
- **Honeytokens ignorieren.** Sie sind kostengünstige, hochpräzise Detektoren. Setzen Sie sie ein.
- **Unklarer MDR-Umfang.** Alarme fallen zwischen Anbieter und internes Team. Vereinbaren Sie Zuständigkeiten und Befugnisse schriftlich.
:::

:::exam-lens Prüfungsschwerpunkt
- Ein SOC-Modell mit Menschen, Prozessen und Technologie entwerfen.
- Sicherheitskontrollen (Firewalls, IDS, IPS, Honeypots, Security Groups) intelligent überwachen.
- Protokolle mit einem SIEM erfassen und über Korrelations-Anwendungsfälle analysieren.
- Incident Management und Schwachstellenbewertungen mit klarer Verantwortlichkeit betreiben.
:::

## Zusammenfassung

- Ein SOC verwandelt Tools durch Menschen und Prozesse in Erkennung und Reaktion.
- Überwachen Sie Kontrollen und deren Änderungen, nicht nur Angriffe.
- Auf Bedrohungen abgebildete SIEM-Anwendungsfälle ermöglichen gezielte Erkennung.
- Vorbereitete Cloud-Playbooks beschleunigen die Reaktion.
- Schwachstellenmanagement erfordert Scans, Priorisierung, Verantwortliche und SLAs.
- Nutzen Sie Threat Intelligence, Threat Hunting und ATT&CK-Abdeckungskarten, um Erkennungslücken zu finden und zu schließen.
