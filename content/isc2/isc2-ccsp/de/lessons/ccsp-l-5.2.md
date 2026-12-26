---
id: ccsp-l-5.2
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-5.2
lang: de
title: Cloud-Infrastruktur betreiben und warten
summary: 'Wie Sie Cloud-Infrastruktur im Alltag sicher betreiben: Zugriffskontrollen für lokalen und Fernzugriff, sichere Netzwerkkonfiguration,
  OS-Härtung und Baselines, Patch-Management, Verfügbarkeit geclusterter und eigenständiger Hosts, Verfügbarkeit des Gastbetriebssystems, Leistungs-
  und Kapazitätsüberwachung sowie Infrastructure as Code.'
origin: ai-draft
sources:
- url: https://www.cisecurity.org/controls
  title: CIS Critical Security Controls
  checked: 2026-11-24
  expect:
  - cis controls
- url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
  title: NIST SP 800-40 Rev. 4, Guide to Enterprise Patch Management Planning
  checked: 2026-11-24
  expect:
  - patch management
- url: https://csrc.nist.gov/pubs/sp/800/53/r5/final
  title: NIST SP 800-53 Rev. 5
  checked: 2026-11-24
  expect:
  - security and privacy controls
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
Sechs Monate nach dem Produktivstart zeigt die Cloud-Plattform eines Einzelhändlers Verschleißerscheinungen: 30 Prozent der VMs hängen bei Patches hinterher, eine „vorübergehend“ für einen Lieferanten geöffnete Firewall-Regel ist noch immer aktiv, zwei Datenbank-Cluster laufen mit nur einem Knoten, weil ein ausgefallener Knoten nie ersetzt wurde, und Administratoren verbinden sich von privaten Laptops mit der Produktion. Oberflächlich läuft der Betrieb stabil, doch die Sicherheitslage verschlechtert sich. Der Cloud-Sicherheitsmanager muss festlegen, wie die Infrastruktur sicher betrieben und gewartet wird.
:::

## Was Sie wissen müssen

### Zugriffskontrollen im Betrieb

- **Lokaler Zugriff** (Konsolenzugriff auf Hosts in Private Clouds) beschränkt auf autorisiertes Personal mit physischen Kontrollen und Protokollierung.
- **Fernzugriff** über sichere Kanäle: VPN oder Zero-Trust-Zugriff, Jump-Hosts oder Bastions, SSH mit zentral verwalteten Schlüsseln oder anbietereigenen Sitzungswerkzeugen, RDP hinter Gateways. Keine direkte Freigabe von Verwaltungsports im Internet.
- **Privilegierte Sitzungen** mit MFA, JIT-Rechteerhöhung und Sitzungsaufzeichnung.
- **Verwaltete Geräte** für Administratoren.

### Sichere Netzwerkkonfiguration

Halten Sie die Netzwerk-Baseline aufrecht: Segmentierung, Default-Deny-Regeln, dokumentierte Ausnahmen mit Ablaufdatum, regelmäßige Überprüfung von Firewall- und Sicherheitsgruppenregeln, DNS-Sicherheit und Überwachung von Änderungen. Typische abzusichernde Protokolle: TLS für Verwaltungsschnittstellen, SSH statt Telnet, SNMPv3 statt älterer Versionen, DNSSEC und sichere Resolver, wo relevant.

### Härtung und Baselines

Wenden Sie Baselines (CIS Benchmarks, Herstellerleitfäden) auf Hosts, Hypervisoren, Container und Cloud-Konten an und halten Sie sie über Konfigurationsmanagement und Drift-Erkennung durchgesetzt. Ändert sich eine Baseline, bauen Sie Images neu und rollen Sie sie aus, statt laufende Systeme von Hand zu bearbeiten.

### Patch-Management

NIST SP 800-40 Rev. 4 betrachtet Patchen als präventive Wartung, die die Organisation plant. Ein Patch-Prozess umfasst:

- **Inventar** der Assets und Softwareversionen.
- **Überwachung** von Herstellerhinweisen und Schwachstellen-Feeds.
- **Priorisierung** nach Schweregrad, aktiver Ausnutzung und Exponierung.
- **Testen** im Staging, danach gestaffelter Rollout.
- **Bereitstellung** innerhalb festgelegter Fristen (zum Beispiel kritisch mit Internetverbindung innerhalb von Tagen).
- **Verifizierung** und Berichterstattung; Ausnahmen mit kompensierenden Kontrollen und Ablaufdatum.

In der Cloud ersetzt **Immutable Infrastructure** häufig das Patchen im laufenden Betrieb: neues Image bauen, ausrollen, alte Instanzen abschalten.

### Verfügbarkeit von Hosts und Gästen

- **Geclusterte Hosts**: Redundanz (N+1) erhalten, ausgefallene Knoten zeitnah ersetzen, rollierende Wartung nutzen, damit Cluster verfügbar bleiben, und Failover testen.
- **Eigenständige Hosts**: Wartungsfenster planen und Wiederherstellungsverfahren bereithalten.
- **Verfügbarkeit des Gastbetriebssystems**: Health Checks, Auto-Healing-Gruppen, Backups und Snapshots sowie Überwachung der Dienste innerhalb der Gäste.

### Leistungs- und Kapazitätsüberwachung

Überwachen Sie CPU, Arbeitsspeicher, Speicher, Netzwerk und Anwendungsmetriken; setzen Sie Alarme auf Schwellenwerte und Trends; planen Sie Kapazität für Wachstum und Lastspitzen. Unerwartete Ressourcennutzung kann auch auf Angriffe hinweisen (Krypto-Mining, Datenexfiltration).

### Infrastructure as Code

**IaC** (Vorlagen und Werkzeuge wie Terraform) hält Konfigurationen konsistent, überprüfbar und wiederholbar. Änderungen laufen über Versionskontrolle und Pipelines mit Richtlinienprüfungen; Drift-Erkennung vergleicht die laufende Umgebung mit dem Code.

### Betrieb in IaaS, PaaS und SaaS

Betriebspflichten verschieben sich je nach Dienstkategorie. In IaaS patcht der Kunde Betriebssysteme, pflegt Host-Firewalls und Agenten, verwaltet Cluster und hält Images aktuell. In PaaS patcht der Anbieter die Plattform, aber der Kunde verwaltet weiterhin Konfiguration, Netzwerkexponierung, Identitäten, Backups und die Versionen gewählter Laufzeitumgebungen (etwa Aktualisierung vor Support-Ende einer Laufzeit). In SaaS konzentriert sich der Betrieb auf Mandantenkonfiguration, Benutzer- und Admin-Zugriff, Integrationen, Audit-Protokolle und Datenexporte. Verfassen Sie je Dienst eine kurze Betriebscheckliste, damit nichts als „Aufgabe des Anbieters“ angenommen wird, wenn es das nicht ist, und prüfen Sie Wartungs- und Abkündigungshinweise des Anbieters, damit geplante Änderungen das Team nicht überraschen.

### Wartungsfenster und Kommunikation

Selbst bei rollierenden Updates erfordern manche Wartungen Fenster. Stimmen Sie Fenster mit Fachbereichen ab, kündigen Sie sie vorab an, überwachen Sie während und nach der Maßnahme engmaschig und halten Sie ein Rollback bereit. Erfassen Sie alle Schritte für Audits und Fehlersuche im Change-System.

## So funktioniert es in der Praxis

Der Betriebsstandard des Managers:

1. **Fernzugriff**: Administratoren nutzen verwaltete Laptops, verbinden sich über einen Zero-Trust-Zugriffsdienst zu einem Bastion mit MFA und JIT-Rollen; private Geräte werden durch Conditional Access blockiert.
2. **Patch-SLAs**: Kritische und ausgenutzte Schwachstellen auf Systemen mit Internetverbindung innerhalb von 3 Tagen, kritische interne innerhalb von 14 Tagen, hohe innerhalb von 30 Tagen; wöchentlicher Neubau von Golden Images; VM-Flotten werden per rollierender Bereitstellung ersetzt.
3. **Ausnahmenregister**: Jede vorübergehende Firewall-Regel oder Patch-Ausnahme hat einen Verantwortlichen und ein Ablaufdatum; abgelaufene Ausnahmen werden automatisch entfernt oder eskaliert.
4. **Cluster**: Das Monitoring alarmiert, sobald ein Cluster unter sein Redundanzniveau fällt; Ersatz innerhalb von 24 Stunden.
5. **Drift**: Ein nächtlicher IaC-Lauf im Erkennungsmodus meldet jede Abweichung zwischen Code und laufender Umgebung.
6. **Berichterstattung**: Monatliches Dashboard zu Patch-Konformität, offenen Ausnahmen, Drift-Befunden und Kapazitätstrends.

Auszug aus dem Patch-Konformitätsbericht:

```
Patch-Konformität 2026-11 (Zielwert in Klammern)
Mit Internetverbindung, kritisch innerhalb von 3 Tagen: 97 % (100 %), 2 Hosts warten auf Hersteller-Patch, kompensierende WAF-Regel
Intern, kritisch innerhalb von 14 Tagen:                 94 % (95 %)
Images älter als 14 Tage in Produktion:                  3 % (0 %)
Offene Ausnahmen nach Ablaufdatum:                       0
```

Nach drei Monaten steigt die Patch-Konformität von 70 auf 96 Prozent, und die Lieferantenregel ist verschwunden.

### Änderungsmanagement im Betrieb

Auch Routinearbeiten brauchen Änderungskontrolle: Standardänderungen (vorab genehmigt, geringes Risiko, etwa Skalierung einer Gruppe) laufen zügig durch; normale Änderungen durchlaufen eine Prüfung; Notfalländerungen werden nachträglich geprüft. Verknüpfen Sie Änderungen mit Tickets und IaC-Commits, damit Untersuchungen nachvollziehen können, was wann geändert wurde.

:::predict Nachweis prüfen: In einem Wartungsticket wird vorgeschlagen, das Host-Image während eines Zeitfensters mit geringem Datenverkehr zu aktualisieren. Für den betroffenen Dienst gibt es eine Kapazitätswarnung, doch das Rücksetzungsimage wurde nicht getestet. Was sollte die Betriebsleitung vor der Genehmigung verlangen?

Die Genehmigung zurückstellen, bis das Team die Dienstkapazität bestätigt, den Rücksetzungsweg testet und die für die Änderung verantwortliche Person sowie das Wartungsfenster dokumentiert hat. Die Kapazitätswarnung ist wichtig, weil auch eine routinemäßige Image-Aktualisierung die verfügbaren Reserven verringern kann. Im Ticket sollten die betroffenen virtuellen Maschinen, Überwachungssignale, Validierungsschritte und die Person genannt sein, die zum Anhalten oder Rückgängigmachen der Änderung befugt ist. Eine erfolgreiche Bereitstellung wird am Zustand des Dienstes nach der Änderung gemessen, nicht daran, ob der Befehl ausgeführt wurde.
:::

:::warning Häufige Fehler
- **Vorübergehende Regeln, die nie ablaufen.** Sie häufen Risiko an. Geben Sie jeder Ausnahme einen Verantwortlichen und ein Ablaufdatum.
- **Von Hand patchen.** Es fällt zurück. Automatisieren Sie und bevorzugen Sie Image-Neubauten.
- **Degradierte Cluster weiterlaufen lassen.** Redundanz geht unbemerkt verloren. Alarmieren und zeitnah ersetzen.
- **Admin-Zugriff von nicht verwalteten Geräten.** Kompromittierte Laptops erreichen die Produktion. Verlangen Sie verwaltete Geräte.
- **Drift zwischen Code und Realität.** Manuelle Änderungen umgehen Prüfungen. Erkennen und korrigieren Sie Drift.
- **Keine Kapazitätsüberwachung.** Ausfälle und verdeckter Missbrauch bleiben unbemerkt. Überwachen Sie Trends.

- **Abkündigungen von Laufzeiten und Diensten in PaaS ignorieren.** Plattformen beenden die Unterstützung alter Versionen zu festen Terminen. Verfolgen Sie Abkündigungshinweise und planen Sie Upgrades.
:::

:::exam-lens Prüfungsschwerpunkt
- Kontrollieren Sie lokalen und administrativen Fernzugriff sicher.
- Pflegen Sie sichere Netzwerkkonfiguration und gehärtete Baselines.
- Betreiben Sie Patch-Management mit Priorisierung, Tests, SLAs und Ausnahmen.
- Halten Sie geclusterte und eigenständige Hosts sowie Gäste verfügbar.
- Überwachen Sie Leistung und Kapazität und nutzen Sie IaC mit Drift-Erkennung.
:::

## Zusammenfassung

- Betriebliche Sicherheit erodiert ohne feste Routinen; definieren und messen Sie sie.
- Administratoren verbinden sich über sichere, überwachte Pfade von verwalteten Geräten.
- Patchen Sie nach klaren Fristen oder bauen Sie Images in unveränderlichen Architekturen neu.
- Halten Sie Redundanz intakt und testen Sie Failover.
- IaC und Drift-Erkennung halten die Infrastruktur konsistent.
- Verfassen Sie je Dienstkategorie eine Betriebscheckliste, damit Pflichten von Anbieter und Kunde eindeutig sind.
