---
id: cissp-l-7.10
exam: isc2-cissp
lang: de
title: "Wiederherstellungsstrategien umsetzen"
summary: "Backup-Typen und Speicherstrategien, Optionen für Ausweichstandorte, mehrere Verarbeitungsstandorte, Systemresilienz, Hochverfügbarkeit, Quality of Service und Fehlertoleranz, ausgewählt zur Erfüllung von RTO- und RPO-Zielen."
---

## Szenario

Eine mittelgroße Online-Apotheke schließt eine Business Impact Analysis ab. Das Bestellsystem darf höchstens zwei Stunden ausfallen und höchstens fünf Minuten an Bestellungen verlieren. Das Finanzsystem darf drei Tage ausfallen und einen Tag an Daten verlieren. Die aktuelle Einrichtung des Unternehmens erfüllt keines von beiden: nächtliche Backups auf ein NAS im selben Serverraum und kein zweiter Standort. Als die CFO die Zahlen sieht, verlangt sie vom IT-Leiter vor der nächsten Budgetsitzung eine Wiederherstellungsstrategie für jedes System samt Kosten. Diese Lektion behandelt die Bausteine: Backups, Standorte, Resilienz, Hochverfügbarkeit und Fehlertoleranz.

## Was Sie wissen müssen

### Wiederherstellungsziele bestimmen die Strategie

Die Business Impact Analysis (BIA) legt die Ziele fest:

- **Recovery Time Objective (RTO)**: die maximal akzeptable Zeit zur Wiederherstellung eines Systems oder Prozesses nach einer Störung.
- **Recovery Point Objective (RPO)**: der maximal akzeptable Datenverlust, gemessen in Zeit.
- **Maximum Tolerable Downtime (MTD)**: die gesamte Zeit, die das Unternehmen den Ausfall eines Prozesses überstehen kann; die RTO muss darin Platz finden.

Niedrigere RTO und RPO kosten mehr. Die Strategie passt die Ausgaben an den Wert jedes Systems an. NIST SP 800-34 beschreibt, wie Notfallstrategien aus diesen Zielen abgeleitet werden.

### Backup-Typen

| Typ | Was gesichert wird | Backup-Geschwindigkeit | Anforderungen bei Wiederherstellung |
|---|---|---|---|
| Vollständig (Full) | Alle ausgewählten Daten | Am langsamsten | Nur das Voll-Backup |
| Inkrementell | Änderungen seit dem letzten Backup beliebigen Typs | Am schnellsten | Letztes Voll-Backup plus jedes inkrementelle Backup seitdem |
| Differenziell | Änderungen seit dem letzten Voll-Backup | Mittel, wächst täglich | Letztes Voll-Backup plus das neueste differenzielle Backup |

Weitere Techniken: **Snapshots** (Zeitpunktkopien von Volumes oder virtuellen Maschinen, schnell, aber oft auf demselben Speicher), **Replikation** (kontinuierliche oder nahezu kontinuierliche Kopie auf ein anderes System, was sehr niedrige RPO ermöglicht, aber auch Beschädigungen und Löschungen repliziert) und **Journaling** (Protokolle von Transaktionen, die erneut abgespielt werden können).

### Backup-Speicherstrategien

- Folgen Sie dem bewährten **3-2-1**-Prinzip: mindestens drei Kopien, auf zwei unterschiedlichen Medien oder Systemen, eine davon extern (offsite).
- Halten Sie mindestens eine Kopie **offline oder unveränderlich (immutable)**, da Ransomware erreichbare Backups angreift.
- **Verschlüsseln** Sie Backups und schützen Sie die Schlüssel getrennt.
- Nutzen Sie **Electronic Vaulting** (Massenübertragung von Backups an einen externen Standort) oder **Remote Journaling** (Übertragung von Transaktionsprotokollen), um Daten extern abzulegen.
- **Testen Sie Wiederherstellungen** regelmäßig; ein Backup ist erst durch eine erfolgreiche Wiederherstellung bewiesen.

### Ausweichstandorte (Recovery Sites)

| Standort | Ausstattung | Wiederherstellungszeit | Kosten |
|---|---|---|---|
| Hot Site | Voll ausgestattet, Daten aktuell oder nahezu aktuell, betriebsbereit | Minuten bis Stunden | Am höchsten |
| Warm Site | Ausrüstung und Konnektivität vorhanden, Daten müssen eingespielt werden | Stunden bis Tage | Mittel |
| Cold Site | Nur Fläche, Strom und Kühlung | Tage bis Wochen | Am niedrigsten |
| Mobile Site | Ausrüstung in einem Anhänger oder Container, bei Bedarf verlegbar | Variiert | Mittel |
| Gegenseitige Vereinbarung (Reciprocal Agreement) | Eine andere Organisation nimmt Sie im Katastrophenfall auf | Ungewiss | Niedrig, aber schwer durchsetzbar |
| Cloud-Wiederherstellung | Replizierte Systeme oder Images werden bei Bedarf in der Cloud gestartet | Minuten bis Stunden | Zahlung meist erst bei Nutzung |

### Mehrere Verarbeitungsstandorte

Werden Workloads **Aktiv-Aktiv (Active-Active)** an zwei oder mehr Standorten betrieben, verringert der Ausfall eines Standorts lediglich die Kapazität. **Aktiv-Passiv (Active-Passive)** hält einen Standby-Standort bereit, der übernehmen kann. Standorte müssen weit genug voneinander entfernt sein, um nicht von derselben regionalen Katastrophe betroffen zu sein.

### Resilienz, Hochverfügbarkeit und Fehlertoleranz

- **Fehlertoleranz (Fault Tolerance)** sorgt dafür, dass ein System beim Ausfall einer Komponente ohne Unterbrechung weiterläuft: redundante Netzteile, **RAID**, redundante Netzwerkpfade.
- **Hochverfügbarkeit (High Availability, HA)** hält einen Dienst mit minimaler Ausfallzeit verfügbar, oft durch Clustering und automatisches Failover; eine kurze Unterbrechung kann auftreten.
- **Resilienz (Resilience)** ist die umfassendere Fähigkeit, Störungen standzuhalten und sich davon zu erholen, einschließlich Entwurfsentscheidungen wie kontrollierter Leistungsminderung (Graceful Degradation).

Wichtige RAID-Level: **RAID 0** verteilt Daten (Striping) ohne Redundanz (nur Leistung); **RAID 1** spiegelt; **RAID 5** verteilt mit verteilter Parität und übersteht einen Festplattenausfall; **RAID 6** nutzt doppelte Parität und übersteht zwei Ausfälle; **RAID 10** kombiniert Spiegelung und Striping. RAID schützt vor Festplattenausfall, **nicht** vor Löschung, Datenbeschädigung oder Ransomware, und ist daher niemals ein Backup.

### Quality of Service

**Quality of Service (QoS)** priorisiert kritischen Datenverkehr, etwa Sprache, Replikation oder Bestellverarbeitung, gegenüber weniger wichtigem Verkehr bei Engpässen und hält zentrale Dienste unter eingeschränkten Bedingungen nutzbar.

## So funktioniert es in der Praxis

### Die Strategie der Apotheke

```text
Bestellsystem (RTO 2 h, RPO 5 min)
  Datenbank: synchrone Replikation in eine 300 km entfernte Cloud-Region (RPO nahe null)
  Anwendungsschicht: Images in der Cloud bereit; automatisiertes Failover-Runbook (RTO < 1 h)
  Schutz vor Beschädigung: Snapshots alle 15 min + unveränderliches tägliches Backup
  Lokale Resilienz: geclusterte App-Server, RAID 10-Speicher, doppelte Stromversorgung, zwei ISPs

Finanzsystem (RTO 3 Tage, RPO 24 h)
  Nächtliches Voll-Backup in unveränderlichen Cloud-Speicher; Wiederherstellung in der Cloud bei Bedarf
  Vierteljährliche Testwiederherstellung mit Validierung der Daten durch das Finanzteam

Alle Systeme
  3-2-1-Backups; eine unveränderliche Kopie; Backup-Admin-Konten mit phishingsicherem MFA
  QoS priorisiert Replikations- und Bestellverkehr auf dem WAN
```

### Überprüfung der Zahlen

Der IT-Leiter bestätigt mit einem Test: Das Failover des Bestellsystems dauert 47 Minuten, und der Datenverlust im Test liegt unter einer Minute. Die Wiederherstellung des Finanzsystems dauert 9 Stunden. Beide erfüllen ihre Ziele, und die Ergebnisse fließen in den BC-Bericht ein.

## Häufige Fehler

- **RAID oder Replikation als Backup behandeln.** Beide kopieren auch Löschungen und Beschädigungen.
- **Backups im selben Raum wie die Server lagern.** Ein Feuer oder ein Ransomware-Angriff vernichtet beides.
- **Wiederherstellungen nie testen.** Ungetestete Backups scheitern oft genau dann, wenn sie gebraucht werden.
- **Eine Cold Site für ein System mit zwei Stunden RTO wählen.** Wählen Sie den Standort passend zur RTO.
- **Gegenseitige Vereinbarungen ohne Kapazitätsprüfung.** Der Partner kann vom selben Ereignis betroffen sein.
- **Die Backup-Sicherheit vergessen.** Angreifer zielen auf Backup-Konsolen und -Konten ab.

## Prüfungsschwerpunkt

- RTO, RPO und MTD mit Wiederherstellungsentscheidungen verknüpfen.
- Vollständige, inkrementelle und differenzielle Backups sowie ihre Wiederherstellungsanforderungen vergleichen.
- Zwischen Hot Site, Warm Site, Cold Site, Mobile Site, gegenseitiger Vereinbarung und Cloud-Wiederherstellung wählen.
- Fehlertoleranz, Hochverfügbarkeit und Resilienz unterscheiden; RAID-Level kennen.
- Erklären, warum Offline- oder unveränderliche Backups sowie Testwiederherstellungen wichtig sind.

## Zusammenfassung

- RTO und RPO aus der Business Impact Analysis bestimmen die Strategie und die Kosten.
- Inkrementelle Backups lassen sich schnell erstellen, aber langsam wiederherstellen; differenzielle liegen dazwischen.
- Halten Sie 3-2-1-Kopien vor, mit mindestens einer offline oder unveränderlichen, verschlüsselten und getesteten Kopie.
- Hot, Warm und Cold Sites wägen Kosten gegen Wiederherstellungszeit ab; Cloud-Wiederherstellung schafft Flexibilität.
- Fehlertoleranz vermeidet Unterbrechungen; HA minimiert sie; RAID ist kein Backup.
- QoS hält kritischen Datenverkehr bei knapper Kapazität am Laufen.
