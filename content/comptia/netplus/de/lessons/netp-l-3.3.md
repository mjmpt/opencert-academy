---
id: netp-l-3.3
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-3.3]
lang: de
title: "Notfallwiederherstellung: RPO, RTO, Ausweichstandorte und Hochverfügbarkeit"
summary: "Konzepte für Disaster Recovery und Verfügbarkeit in Netzen: RPO, RTO, MTTR und MTBF, Cold, Warm und Hot Sites, Active-Active- und Active-Passive-Designs, Backups und DR-Tests."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/recovery_point_objective
    title: "Recovery point objective (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["recovery point objective"]
  - url: https://csrc.nist.gov/glossary/term/recovery_time_objective
    title: "Recovery time objective (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["recovery time objective"]
  - url: https://csrc.nist.gov/pubs/sp/800/34/r1/final
    title: "NIST SP 800-34 Rev. 1, Contingency Planning Guide"
    checked: 2026-11-24
    expect: ["contingency planning"]
  - url: https://csrc.nist.gov/glossary/term/hot_site
    title: "Hot site (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["hot site"]
  - url: https://csrc.nist.gov/glossary/term/warm_site
    title: "Warm site (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["warm site"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Storage-Ausfall testet Wiederherstellungsgeschwindigkeit gegen RTO-Ziele
Eine regionale Versicherungsniederlassung war drei Tage lang nicht nutzbar, nachdem ein Rohrbruch das Erdgeschoss einschließlich des Server- und Netzwerkraums überflutet hatte. Mitarbeitende konnten weder Kundenanrufe entgegennehmen noch Policen-Dateien öffnen. Zwar besaß der Versicherer Backups, doch diese lagen auf einem NAS im selben Raum. Die Geschäftsführung fragt die IT-Leitung nun: Wie lange dürfen wir ausfallen, wie viele Daten dürfen wir verlieren, und was würde eine bessere Lösung kosten? Diese Lektion vermittelt die Begriffe und Optionen für diese Antwort.
:::

## RPO, RTO, MTBF, MTTR sowie Cold-, Warm- und Hot-Sites vergleichen

### Die zentralen Kennzahlen

- **Recovery Point Objective (RPO)**: die maximale Datenmenge, gemessen in Zeit, deren Verlust das Unternehmen akzeptiert. Ein RPO von 4 Stunden bedeutet Backups oder Replikation mindestens alle 4 Stunden.
- **Recovery Time Objective (RTO)**: die maximale Zeit zur Wiederherstellung eines Dienstes nach einer Störung.
- **Maximum Tolerable Downtime (MTD)**: der längste Ausfall, bevor der Schaden untragbar wird. Das RTO muss kürzer als die MTD sein.
- **Mean Time Between Failures (MTBF)**: durchschnittliche Betriebszeit einer Komponente bis zu einem Ausfall. Höher ist besser.
- **Mean Time to Repair oder Restore (MTTR)**: durchschnittliche Zeit zur Behebung oder Wiederherstellung. Niedriger ist besser.

Eine **Business Impact Analysis (BIA)** ermittelt kritische Geschäftsprozesse sowie deren RPO, RTO und MTD und bildet den Ausgangspunkt für jeden Plan.

### Ausweichstandorte (Recovery Sites)

| Standorttyp | Was bereitsteht | Wiederherstellungszeit | Kosten |
|---|---|---|---|
| Cold Site | Fläche, Strom, Kühlung, eventuell Leitungen; keine Geräte oder Daten | Tage bis Wochen | Am niedrigsten |
| Warm Site | Geräte installiert, teilweise Konnektivität, Daten aus Backups wiederhergestellt | Stunden bis Tage | Mittel |
| Hot Site | Geräte, aktuelle Daten (repliziert), sofort übernahmebereit | Minuten bis Stunden | Am höchsten |
| Cloud Site | Ressourcen bei einem Cloud-Anbieter, bei Bedarf gestartet oder skaliert | Minuten bis Stunden, je nach Design | Nutzungsabhängig plus Replikation |

### Hochverfügbarkeitsdesigns

- **Active-Passive**: Ein System verarbeitet den Datenverkehr, ein Standby-System übernimmt bei Ausfall (zum Beispiel ein Firewall-Paar). Einfach, aber das Standby-System muss getestet werden.
- **Active-Active**: Beide Systeme verarbeiten gleichzeitig Datenverkehr und teilen die Last; fällt eines aus, trägt das andere alles. Jedes System muss so dimensioniert sein, dass es die volle Last allein tragen kann.
- **Redundanz** auf jeder Ebene: doppelte Internetleitungen verschiedener Anbieter und Trassen, redundante Netzteile, Link Aggregation, First-Hop-Redundanzprotokolle (VRRP, HSRP) für Standard-Gateways sowie geclusterte Firewalls.
- **Diversität (Trassenvielfalt)**: Zwei Leitungen im selben Leerrohr oder selben Straßenverteiler fallen gemeinsam aus. Fordern Sie bei Anbietern getrennte Leitungswege an.

### Backups

- **Voll- (Full)**, **inkrementelle** (Änderungen seit der letzten Sicherung beliebiger Art) und **differenzielle** (Änderungen seit der letzten Vollsicherung) Backups wägen Sicherungszeit gegen Wiederherstellungszeit ab.
- Die **3-2-1-Regel**: drei Kopien der Daten, auf zwei unterschiedlichen Medien, davon eine Kopie außer Haus (Off-Site, Offline oder unveränderlich/immutable, was zusätzlich vor Ransomware schützt).
- Sichern Sie **Konfigurationen von Netzwerkgeräten** ebenso wie Nutzdaten.
- **Snapshots** sind schnell, liegen aber häufig auf demselben System; sie ersetzen keine Off-Site-Backups.

### Testen des Plans

Ein Plan, der nie getestet wurde, scheitert in der Regel. Testmethoden von leicht bis umfassend:

- **Tabletop Exercise**: Durchsprechen eines Szenarios in einer Besprechung.
- **Validierungstests**: ein Backup wiederherstellen, ein einzelnes System umschalten.
- **Parallelbetrieb (Parallel Processing)**: den Ausweichstandort neben dem Produktivbetrieb laufen lassen.
- **Vollständiger Failover**: die Produktion auf den Ausweichstandort umschwenken.

Erfassen Sie die tatsächlichen Wiederherstellungszeiten und vergleichen Sie diese mit dem RTO.

### Notfalldokumente

Ein **Business Continuity Plan (BCP)** hält den Geschäftsbetrieb während einer Störung am Laufen (Menschen, Prozesse, alternative Arbeitsorte); ein **Disaster Recovery Plan (DRP)** stellt IT-Systeme wieder her. Beide enthalten Kontaktlisten, Rollen, Entscheidungsbefugnisse, Kommunikationsvorlagen und Schritt-für-Schritt-Runbooks. Bewahren Sie gedruckte oder Offline-Kopien auf, da die Dokumente erreichbar sein müssen, wenn das Netz es nicht ist.

## Replikation und HA-Cluster auf Business-SLAs abstimmen

Die IT-Leitung führt mit den Abteilungsleitungen eine schnelle BIA durch:

| Dienst | RPO | RTO | Hinweise |
|---|---|---|---|
| Telefonanlage (Cloud-PBX) | n/a | 1 Stunde | Benötigt Internet von jedem Standort |
| Policen-Datenbank | 15 Minuten | 4 Stunden | Kundenrelevant |
| Dateifreigaben | 24 Stunden | 2 Tage | Intern |
| E-Mail | n/a (Cloud) | 1 Stunde | Bereits in einem SaaS-Dienst |

Empfehlungen:

1. **Policen-Datenbank**: Replikation alle 5 Minuten in eine Cloud-Wiederherstellungsumgebung (eine Warm Site in der Cloud) mit einem Runbook zum Starten in unter 2 Stunden.
2. **Dateifreigaben**: Nächtliche Sicherungen in ein unveränderliches Cloud-Backup, plus lokale Snapshots für schnelle Wiederherstellungen einzelner Dateien.
3. **Netzwerk**: Zwei Internetleitungen zweier Anbieter mit getrennten Gebäudeeinführungen; ein Firewall-Paar im Active-Passive-Modus; nächtliche Konfigurationssicherungen aller Netzwerkgeräte in die Cloud.
4. **Personal**: Mitarbeitende können mit Dienst-Laptops per VPN und Cloud-Telefon-App im Homeoffice arbeiten, was das Telefon-RTO selbst bei Verlust des Gebäudes abdeckt.
5. **Tests**: Jedes Quartal eine Tabletop Exercise und zweimal jährlich ein vollständiger Datenbank-Failover-Test.

Der Vorstand genehmigt die Kosten nach dem Vergleich mit dem dreitägigen Ausfall, der mehr Geschäftsverlust verursacht hat als das gesamte jährliche DR-Budget.

Führen Sie mindestens halbjährlich zeitgemessene Restore-Drills durch.

:::predict Welche Kennzahl legt das maximal tolerierbare Alter verlorener Daten bei einem Ausfall fest?
Recovery Point Objective (RPO) definiert den tolerierbaren Datenverlust und steuert die Backup-Frequenz.
:::

:::warning Nicht auf ungetestete Backups oder Einzelregions-Replikate verlassen
- **Backups im selben Raum wie die Produktion.** Ein einzelner Wasserschaden oder Brand zerstört beides. Halten Sie eine Kopie außer Haus oder in der Cloud vor.
- **Wiederherstellungen nie testen.** Backups können unvollständig oder beschädigt sein. Testen Sie Restores regelmäßig.
- **Zwei Leitungen auf demselben physischen Weg.** Ein einziger Bagger durchtrennt beide. Verlangen Sie Trassenvielfalt.
- **Active-Active-Knoten auf je 50 Prozent dimensionieren.** Fällt einer aus, kann der andere die Last nicht tragen. Dimensionieren Sie jeden Knoten für die volle Last.
- **RTO ohne Abstimmung mit dem Fachbereich festlegen.** Schätzungen der IT entsprechen nicht den geschäftlichen Anforderungen. Nutzen Sie eine BIA.
- **Konfigurationen von Netzwerkgeräten vergessen.** Eine Firewall aus dem Gedächtnis neu aufzubauen verzögert die Wiederherstellung. Sichern Sie diese mit.
- **Menschen und Zugänge im Plan vergessen.** Mitarbeitende müssen wissen, wohin sie gehen, wie sie sich verbinden und wen sie anrufen müssen. Ein Plan, der Server abdeckt, aber VPN-Kapazitäten, Laptops und Kontaktlisten auslässt, scheitert am ersten Morgen eines Notfalls.
:::

:::exam-lens Wiederherstellungsstufen und Verfügbarkeits-Trade-offs berechnen
- Definieren von RPO, RTO, MTD, MTBF und MTTR sowie Anwenden in einem Szenario.
- Vergleichen von Cold, Warm, Hot und Cloud Sites.
- Erklären von Active-Active- und Active-Passive-Designs sowie Redundanz auf jeder Ebene.
- Erklären von Backup-Arten, der 3-2-1-Regel und DR-Testmethoden.

Wichtige Punkte:

- RPO begrenzt den Datenverlust, RTO begrenzt die Ausfallzeit; beide stammen aus einer Business Impact Analysis.
- Ausweichstandorte wägen Kosten gegen Wiederherstellungszeit ab: Cold, Warm, Hot, Cloud.
- Redundante, trassendiverse Komponenten und HA-Paare beseitigen Single Points of Failure.
- Backups benötigen Off-Site- oder unveränderliche Kopien sowie regelmäßige Wiederherstellungstests.
- Testen Sie den Plan und vergleichen Sie reale Wiederherstellungszeiten mit den Zielwerten.
:::
