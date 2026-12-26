---
id: ccsp-l-3.5
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-3.5
lang: de
title: Planung von Business Continuity und Disaster Recovery für die Cloud
summary: 'Wie BC und DR in Cloud-Umgebungen geplant werden: Strategieoptionen, geschäftliche Anforderungen wie RTO, RPO und Recovery Service Levels,
  Erstellung, Umsetzung und Testen des Plans sowie Ausfallszenarien von Providern.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/34/r1/final
  title: NIST SP 800-34 Rev. 1, Contingency Planning Guide
  checked: 2026-11-24
  expect:
  - contingency planning
- url: https://csrc.nist.gov/glossary/term/business_impact_analysis
  title: Business impact analysis (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - business impact analysis
- url: https://cloudsecurityalliance.org/research/guidance
  title: CSA Security Guidance
  checked: 2026-11-24
  expect:
  - security guidance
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
Ein Logistikunternehmen betreibt seine Routenplanung bei einem einzigen Cloud-Provider in einer einzigen Region. Ein regionaler Ausfall im vergangenen Jahr stoppte Lkw für sechs Stunden, und ein Ransomware-Angriff bei einem Partner zeigte, dass Backups von Angreifern mit Admin-Zugriff gelöscht werden können. Der Vorstand bittet den Cloud-Security-Manager um einen Kontinuitäts- und Wiederherstellungsplan: was weiterlaufen muss, wie schnell es zurückkehren muss, was geschieht, wenn der gesamte Provider ausfällt, und woher das Unternehmen weiß, dass der Plan funktioniert.
:::

## Was Sie wissen müssen

### BC- und DR-Strategie

- **Business Continuity (BC)** hält kritische Geschäftsfunktionen während einer Störung am Laufen, einschließlich Personal, Prozessen, Standorten und Lieferanten.
- **Disaster Recovery (DR)** stellt IT-Systeme und Daten nach einer Störung wieder her.

NIST SP 800-34 beschreibt die Schritte der Notfallplanung: Richtlinie entwickeln, BIA durchführen, präventive Kontrollen identifizieren, Wiederherstellungsstrategien erstellen, Plan entwickeln, testen und schulen sowie den Plan pflegen.

### Geschäftliche Anforderungen

Aus der **BIA**:

- **RTO**: maximale Zeit bis zur Wiederherstellung eines Dienstes.
- **RPO**: maximal akzeptabler Datenverlust.
- **Recovery Service Level (RSL)**: der Prozentsatz der normalen Kapazität oder Funktionalität, der während der Wiederherstellung benötigt wird (zum Beispiel 50 Prozent der Lkw disponiert oder nur Kernfunktionen).
- **Maximum Tolerable Downtime (MTD)**: der Zeitpunkt, ab dem der Schaden untragbar wird; die RTO muss kürzer sein.

### Cloud-Wiederherstellungsstrategien

| Strategie | Beschreibung | RTO und RPO | Kosten |
|---|---|---|---|
| Backup and Restore | Backups in einer anderen Region oder einem anderen Konto, Wiederherstellung bei Bedarf | Stunden bis Tage | Niedrig |
| Pilot Light | Minimaler Kern (Datenreplikation, kleine Komponenten) läuft in der DR-Region | Zehn Minuten bis Stunden | Mittel-niedrig |
| Warm Standby | Herunterskalierte vollständige Umgebung im Betrieb | Minuten | Mittel |
| Multi-Site Active-Active | Volle Kapazität in zwei oder mehr Regionen | Nahe null | Hoch |
| Multi-Cloud | Kritische Dienste können auf einem zweiten Provider laufen | Abhängig vom Entwurf | Hoch, komplex |

Cloud-Szenarien, für die geplant werden muss: Zonenausfall, Regionsausfall, providerweiter Dienstausfall, Kontokompromittierung (Angreifer löscht Ressourcen), Datenbeschädigung, Ausfall eines SaaS-Providers und Verlust der Konnektivität zur Cloud.

### Schutz der Wiederherstellungsfähigkeit

Backups und DR-Umgebungen müssen dieselben Ereignisse überstehen: separate Konten mit eigenen Zugangsdaten für Backups, unveränderliche oder gesperrte Backups, regionsübergreifende Kopien, Speicherung von Infrastructure as Code außerhalb des Primärkontos und dokumentierter Break-Glass-Zugriff.

### Erstellung, Umsetzung und Testen des Plans

Der Plan benennt Rollen, Aktivierungskriterien, Kommunikation, Wiederherstellungsschritte je System, Abhängigkeiten (Identität, DNS, Schlüssel) und den Rückweg. Tests reichen von **Tabletop-Übungen** und **Walkthroughs** bis zu **Simulationen**, **Paralleltests** (Wiederherstellungsstandort läuft parallel zur Produktion) und **Full-Interruption-Tests** (Produktion wird auf die Wiederherstellung umgeschaltet). Dokumentieren Sie Ergebnisse, vergleichen Sie tatsächliche RTO und RPO mit den Zielen und aktualisieren Sie den Plan.

### Geteilte Verantwortung bei der Wiederherstellung

Provider entwerfen ihre Dienste auf Verfügbarkeit (mehrere Zonen, Replikation) und veröffentlichen SLAs, aber ein SLA ist ein Versprechen von Gutschriften, kein Wiederherstellungsplan. Der Kunde bleibt verantwortlich für die Entscheidung, welche Dienste Multi-Zone- oder Multi-Region-Designs benötigen, für die Konfiguration von Backups und Replikation, für den Schutz der Backups vor eigenen Administratoren und Angreifern sowie für das Testen der Wiederherstellung. Prüfen Sie bei SaaS, was der Provider sichert, wie lange gelöschte Daten wiederhergestellt werden können, ob der Kunde einzelne Elemente wiederherstellen kann und ob ein Drittanbieter-Backup der SaaS-Daten nötig ist. Viele Organisationen stellen fest, dass SaaS-Provider vor eigenen Infrastrukturausfällen schützen, nicht aber davor, dass ein Kundenadministrator Daten löscht oder ein mit Ransomware infizierter Sync-Client Dateien überschreibt.

### Aktivierung und Entscheidungsbefugnisse

Pläne scheitern, wenn niemand weiß, wer einen Notfall ausrufen darf. Benennen Sie die Rollen, die den Plan aktivieren dürfen, die Kriterien (zum Beispiel ein regionaler Ausfall, der voraussichtlich die RTO überschreitet) und die Eskalation, falls diese Personen nicht erreichbar sind. Genehmigen Sie Budgets für Notfallkapazitäten vorab, damit die Wiederherstellung nicht durch Beschaffungsprozesse verzögert wird. Nach der Wiederherstellung muss der Plan zudem beschreiben, wie in die Primärregion zurückgekehrt und wie die Datenkonsistenz vor dem Zurückschalten bestätigt wird.

## So funktioniert es in der Praxis

Der Plan des Managers:

1. **BIA**: Routenplanung RTO 1 Stunde, RPO 5 Minuten, RSL 70 Prozent; Fahrer-App RTO 30 Minuten; Reporting RTO 2 Tage.
2. **Strategie**: Routenplanung wechselt zu einem Warm Standby in einer zweiten Region mit Datenbankreplikation und Infrastructure as Code; die API der mobilen App läuft Active-Active über zwei Regionen hinter globalem Load Balancing; Reporting nutzt Backup and Restore.
3. **Providerweiter Ausfall**: ein minimaler Fallback auf einem zweiten Provider ausschließlich für die Disposition (ein statischer Routendatei-Dienst, den die Fahrer-Apps nutzen können), zweimal jährlich getestet; vollständiges Multi-Cloud wurde als zu teuer bewertet.
4. **Ransomware-Resilienz**: Backups in ein separates Backup-Konto mit Object Lock und anderen Administratoren kopiert; eine Löschung erfordert die Genehmigung von zwei Personen.
5. **Tests**: vierteljährliche Tabletop-Übungen, halbjährlicher Regions-Failover-Test der Routenplanung in einem Wartungsfenster, jährlicher Test der Wiederherstellung aus unveränderlichen Backups in ein sauberes Konto.

Ergebnisse des ersten Failover-Tests:

```
Test: regionaler Failover Routenplanung (2026-11-16)
Ziel RTO 60 min / RPO 5 min / RSL 70 %
Tatsächlich: RTO 48 min, RPO 2 min, Kapazität 75 % nach 20 min nach Failover
Probleme: DNS-TTL 300 s verzögerte einige Fahrer; Secrets für einen Dienst noch nicht repliziert
Maßnahmen: TTL auf 60 s senken; Secrets replizieren; Nachtest im Q1
```

### Personal und Lieferanten

Kontinuität hängt auch von Personal und Lieferanten ab: Bereitschaftspersonal, das während eines Ausfalls auf die Tools zugreifen kann, alternative Kommunikationskanäle bei Ausfall des eigenen Chat-Dienstes, Kontaktdaten für den Provider-Support sowie Verträge, die die Pflichten des Providers bei Vorfällen regeln. Beziehen Sie all dies in den Plan und in Übungen ein.

:::predict Der Routingdienst hielt sein regionales RTO ein, doch DNS verzögerte die Auflösung und einem Dienst fehlten Geheimnisse. Was sollte die verantwortliche Person verlangen, bevor sie den Failover als erfolgreich bewertet?
Die verantwortliche Person sollte den Test als teilweise bestanden werten und nicht als Beleg dafür, dass der Dienst bereit ist. Die gemessene Wiederherstellung innerhalb von 48 Minuten, der Datenverlust von zwei Minuten und die Kapazität von 75 Prozent erfüllen die genannten Zielwerte. Die verzögerte Auflösung der Treiber und die fehlenden Geheimnisse zeigen jedoch, dass einige Benutzer und eine Abhängigkeit nicht planmäßig wiederhergestellt werden konnten. Halten Sie beide Lücken als Korrekturmaßnahmen fest, weisen Sie Verantwortliche und Termine zu und wiederholen Sie den Failover, nachdem die DNS TTL gesenkt und die Geheimnisse repliziert wurden. Beim nächsten Test sollte aus Sicht der Benutzer gemessen werden, einschließlich des Zugriffs auf die Disposition und der Aktualität der Routen. Behandeln Sie den anbieterweiten Ausweichbetrieb gesondert, denn ein regionaler Test belegt keine Wiederherstellung nach einem Ausfall des Anbieters.
:::

:::warning Häufige Fehler
- **DR-Ziele ohne BIA.** Ausgaben passen nicht zum Bedarf. Beginnen Sie mit der BIA.
- **Backups erreichbar mit Produktionszugangsdaten.** Angreifer löschen sie. Trennen und sperren Sie sie.
- **Abhängigkeiten vergessen.** Identität, DNS, Schlüssel und Secrets müssen bei der Wiederherstellung ebenfalls verfügbar sein.
- **Pläne nie getestet.** Die tatsächliche RTO ist unbekannt. Testen und protokollieren Sie.
- **Providerweite Ausfälle ignorieren.** Konzentrationsrisiko ist bei kritischen Diensten real. Planen Sie zumindest einen minimalen Fallback.
- **Pläne nur in der ausgefallenen Umgebung gespeichert.** Halten Sie Kopien offline zugänglich.
:::

:::exam-lens Prüfungsschwerpunkt
- Definieren von BC und DR sowie Ableiten von RTO, RPO, RSL und MTD aus der BIA.
- Auswählen von Cloud-Wiederherstellungsstrategien und Planen für Zonen-, Regions-, Provider- und Kontokompromittierungs-Szenarien.
- Schützen von Backups und Wiederherstellungsfähigkeit.
- Erstellen, Umsetzen und Testen von Plänen mit geeigneten Testarten.
:::

## Zusammenfassung

- BC hält den Geschäftsbetrieb am Laufen; DR stellt Systeme wieder her.
- Die BIA legt RTO, RPO und Recovery Service Levels fest.
- Cloud-Strategien reichen von Backup and Restore bis Active-Active und Multi-Cloud.
- Die Wiederherstellungsfähigkeit muss Angriffe und Provider-Ausfälle überstehen.
- Testen Sie den Plan und verbessern Sie ihn nach jedem Test.
