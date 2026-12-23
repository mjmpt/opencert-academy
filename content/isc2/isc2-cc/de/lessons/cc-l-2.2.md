---
id: cc-l-2.2
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-2.2
lang: de
title: Redundanz, Business Continuity und Disaster Recovery
summary: Wie Redundanz und Hochverfügbarkeit Systeme bei Komponentenausfällen am Laufen halten und wie Business Impact Analysis, RTO, RPO, Backups, Ausweichstandorte und getestete Pläne den Betrieb bei größeren Störungen sichern.
sources:
- url: https://csrc.nist.gov/glossary/term/high_availability
  title: High availability (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - high availability
- url: https://csrc.nist.gov/glossary/term/business_continuity_plan
  title: Business continuity plan (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - business continuity plan
- url: https://csrc.nist.gov/glossary/term/disaster_recovery_plan
  title: Disaster recovery plan (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - disaster recovery plan
- url: https://csrc.nist.gov/pubs/sp/800/34/r1/upd1/final
  title: SP 800-34 Rev. 1, Contingency Planning Guide (NIST)
  checked: 2026-11-24
  expect:
  - contingency planning
---

:::brief Stromausfall im Hauptrechenzentrum prüft RTO- und RPO-Ziele
Die Notrufzentrale einer Stadt betreibt ihr Anrufvermittlungssystem auf zwei Servern in einem einzigen Gebäude. An einem Sonntagabend überflutet ein geplatztes Wasserrohr den Serverraum. Die Sicherungskopien liegen auf einem NAS im selben Raum. Neun Stunden lang werden Notrufe manuell auf Papier vermittelt. In der Nachbesprechung fordert die Stadtdirektion vom IT-Sicherheitsteam einen Plan, damit der nächste Ausfall, ob durch eine Festplatte, einen Server, ein Gebäude oder einen Ransomware-Angriff, den lebensrettenden Dienst nicht mehr unterbricht.
:::

## Redundanz, Business Continuity und Disaster Recovery unterscheiden

### Redundanz und Hochverfügbarkeit

**Redundanz** bedeutet, dass von einer kritischen Komponente mehr als ein Exemplar vorhanden ist, sodass bei einem Ausfall eine andere übernimmt. Sie beseitigt **Single Points of Failure**. Häufige Formen sind:

- **Stromversorgung**: doppelte Netzteile, unterbrechungsfreie Stromversorgungen (USV/UPS) für kurze Ausfälle, Generatoren für längere Ausfälle.
- **Speicher**: RAID-Verbünde, bei denen mehrere Festplatten Daten speichern, sodass eine Festplatte ohne Datenverlust ausfallen kann.
- **Server**: Cluster mit zwei oder mehr Knoten, sodass Arbeitslasten auf einen gesunden Knoten verlagert werden.
- **Netzwerk**: zwei Internetanbieter, zwei Switches, zwei Firewalls als Failover-Paar.
- **Standorte**: ein zweiter Standort, der den Dienst übernehmen kann, wenn der erste ausfällt.

**Hochverfügbarkeit (High Availability, HA)** ist das Ziel, dem Redundanz dient: ein System, das über einen sehr hohen Prozentsatz der Zeit betriebsbereit bleibt, oft ausgedrückt in „Neunen“ (99,9 % entspricht rund 8,8 Stunden Ausfallzeit pro Jahr; 99,99 % liegt unter einer Stunde). HA-Konzepte nutzen **Failover**, also das automatische Umschalten von einer ausgefallenen Komponente auf eine Ersatzkomponente.

Redundanz ist nicht dasselbe wie ein Backup. Eine gespiegelte Festplatte übernimmt ein versehentliches Löschen oder eine Ransomware-Verschlüsselung sofort. Backups liefern dagegen eine getrennte Kopie von einem früheren Zeitpunkt.

### Business Continuity und Disaster Recovery

- **Business Continuity (BC)** hält **wesentliche Geschäftsfunktionen** während und nach einer Störung am Laufen. Sie umfasst Menschen, Prozesse, Gebäude und Lieferanten, nicht nur IT. Ein **Business Continuity Plan (BCP)** beschreibt das Vorgehen.
- **Disaster Recovery (DR)** stellt **IT-Systeme und Daten** nach einer Katastrophe wieder her. Ein **Disaster Recovery Plan (DRP)** ist in der Regel Teil des umfassenderen Kontinuitätskonzepts.
- **Incident Response** behandelt ein Sicherheitsereignis. Ein Ransomware-Angriff kann als Sicherheitsvorfall beginnen und anschließend den DR-Plan auslösen.

NIST fasst diese Bereiche unter dem Begriff **Contingency Planning** (Notfallplanung) zusammen.

### Business Impact Analysis

Eine **Business Impact Analysis (BIA)** ermittelt, welche Funktionen am wichtigsten sind und wie lange die Organisation ohne sie auskommen kann. Für jede Funktion legt sie fest:

- **Maximum Tolerable Downtime (MTD)**: die längste Zeitspanne, die eine Funktion ausfallen darf, bevor der Schaden nicht mehr tragbar ist.
- **Recovery Time Objective (RTO)**: die Zielzeit zur Wiederherstellung der Funktion oder des Systems nach einer Störung. Die RTO muss kürzer sein als die MTD.
- **Recovery Point Objective (RPO)**: der maximal akzeptable **Datenverlust**, gemessen in Zeit. Eine RPO von 15 Minuten bedeutet, dass Backups oder Replikation Daten mindestens alle 15 Minuten sichern müssen.

Niedrige RTO- und RPO-Werte verursachen höhere Kosten. Die BIA hilft der Leitung zu entscheiden, wo diese Investition gerechtfertigt ist.

### Backups

Übliche Backup-Arten:

- **Vollbackup (Full)**: kopiert alle Daten. Einfach wiederherzustellen, aber langsam und speicherintensiv.
- **Inkrementelles Backup (Incremental)**: kopiert Änderungen seit dem letzten Backup beliebigen Typs. Schnell zu erstellen, aber langsamer wiederherzustellen (Vollbackup plus jedes inkrementelle Backup).
- **Differenzielles Backup (Differential)**: kopiert Änderungen seit dem letzten Vollbackup. Für die Wiederherstellung werden das Vollbackup und das letzte differenzielle Backup benötigt.

Eine bewährte Regel ist **3-2-1**: drei Kopien der Daten, auf zwei verschiedenen Medientypen, davon eine Kopie **außer Haus (off-site)**. Viele Organisationen ergänzen eine **Offline- oder unveränderliche (immutable)** Kopie, die Ransomware nicht verschlüsseln kann. Backups, deren Wiederherstellung nie getestet wurde, sind nicht vertrauenswürdig.

### Ausweichstandorte (Recovery Sites)

- **Hot Site**: vollständig ausgestattet, mit aktuellen Daten und laufenden Systemen, in Minuten bis Stunden einsatzbereit. Am teuersten.
- **Warm Site**: Hardware und Netzanbindung sind vorhanden, Daten und Systeme müssen jedoch noch geladen werden. In Stunden bis Tagen einsatzbereit.
- **Cold Site**: nur Räume, Strom und Kühlung. Hardware muss erst beschafft und aufgebaut werden. In Tagen bis Wochen einsatzbereit. Am günstigsten.
- **Cloud Recovery**: Replikate oder Backups in einer Cloud-Region, die bei Bedarf gestartet werden, oft eine kosteneffiziente Warm- oder Hot-Option.

### Pläne testen

Pläne müssen regelmäßig getestet werden. Testarten von leicht bis umfassend:

- **Checklistenprüfung (Checklist Review)** und **Planübung (Tabletop Exercise)**: Beteiligte gehen den Plan theoretisch durch.
- **Simulation** oder **Walk-through** eines Szenarios mit den beteiligten Teams.
- **Paralleltest**: Ausweichsysteme werden hochgefahren und laufen parallel zum Produktivbetrieb.
- **Vollunterbrechungstest (Full Interruption Test)**: Der Produktivbetrieb wird abgeschaltet und der Ausweichstandort übernimmt. Am realistischsten, aber mit dem höchsten Risiko verbunden.

```oca-lab
{
  "id": "cc-l-2-2-bcdr-triage",
  "type": "branch",
  "title": "Richtige BC/DR-Reaktion bei einem regionalen Ausfall wählen",
  "prompt": "Der Strom im Hauptserverraum fällt aus. Die Bestellplattform hat ein RPO von 15 Minuten und ein RTO von 1 Stunde. Wählen Sie den nächsten Schritt.",
  "trademark": "Browser-Simulation gemäß dem ISC2 Certified in Cybersecurity (CC) Exam Outline. ISC2 und Certified in Cybersecurity sind Marken von ISC2, Inc. OpenCert Academy steht in keiner Verbindung zu ISC2.",
  "start": "outage",
  "nodes": {
    "outage": {
      "prompt": "Ein Failover auf den Zweitstandort ist möglich, die Stromwiederherstellung dauert aber 8 Stunden. Was leitet die Einsatzleitung ein?",
      "choices": [
        {
          "label": "Disaster-Recovery-Failover auf den Warm/Hot-Standby-Standort auslösen",
          "next": "verify",
          "verdict": "best",
          "outcome": "Die Wiederherstellung startet innerhalb des 1-Stunden-RTO",
          "explain": "8 Stunden zu warten verletzt das genehmigte RTO trotz verfügbarer Ausweichkapazität."
        },
        {
          "label": "Auf die Rückkehr des Hauptstroms warten, bevor Backups geprüft werden",
          "verdict": "avoid",
          "outcome": "Der Ausfall überschreitet das 1-Stunden-RTO deutlich",
          "explain": "BC/DR-Pläne sollen kritische Abläufe zügig aufrechterhalten oder wiederherstellen."
        }
      ]
    },
    "verify": {
      "prompt": "Der Ausweichstandort läuft. Was muss vor dem Abschluss bestätigt werden?",
      "choices": [
        {
          "label": "Datenaktualität gegen das 15-Minuten-RPO prüfen und kritische Abläufe testen",
          "verdict": "best",
          "outcome": "Die Wiederherstellung ist mit geprüfter Integrität und Verfügbarkeit bestätigt",
          "explain": "Bestätigte Funktion und Datenaktualität belegen die Einhaltung von RTO und RPO."
        },
        {
          "label": "Den Vorfall sofort schließen, sobald die Server starten",
          "verdict": "avoid",
          "outcome": "Verdeckte Replikationslücken oder gestörte Schnittstellen bleiben unbemerkt",
          "explain": "Ein Serverstart allein beweist keine wiederhergestellte Geschäftsfähigkeit."
        }
      ]
    }
  }
}
```

## Ausweichstandorte und Backups auf RTO und RPO abstimmen

Der Plan des Teams für die Leitstelle:

```text
BIA: Anrufvermittlung   MTD 15 Min  RTO 5 Min   RPO 0 (keine verlorenen Anrufe)
     Einsatzdaten (CAD) MTD 4 Std   RTO 1 Std   RPO 5 Min
     Lohnabrechnung     MTD 5 Tage  RTO 2 Tage  RPO 24 Std
Redundanz (Hauptstandort):
  - Zwei Vermittlungsserver im Aktiv/Standby-Cluster, USV + Generator
  - Zwei Netzanbieter, zwei Firewalls im Failover-Paar
Zweitstandort (Hot Site): Vermittlungscluster im Kreisgebäude in 12 km Entfernung,
  synchrone Replikation des Anrufstatus, monatlicher Failover-Test
Backups: CAD-Datenbank alle 5 Min an den Zweitstandort; nächtliches Vollbackup;
  wöchentliche unveränderliche Kopie in einem Cloud-Vault (3-2-1 plus offline)
Tests: vierteljährliche Tabletop-Übung; halbjährlicher Paralleltest; ein
  Vollunterbrechungstest pro Jahr in einem verkehrsarmen Zeitfenster
```

### Warum jede Entscheidung so getroffen wurde

Die Anrufvermittlung toleriert weder Ausfallzeiten noch Datenverlust und erhält daher eine Hot Site mit synchroner Replikation, die teuerste Option. Die Lohnabrechnung kann mehrere Tage warten, weshalb nächtliche Backups und eine manuelle Wiederherstellung ausreichen. Die Ausgaben richten sich nach der geschäftlichen Auswirkung.

### Der erste Volltest

Beim jährlichen Test wird der Hauptstandort um 03:00 Uhr abgeschaltet. Die Vermittlung wechselt innerhalb von 3 Minuten zum Kreisstandort und bleibt damit innerhalb der RTO. Das Team entdeckt eine Lücke: Die Funkkonsole am Zweitstandort nutzt eine veraltete Konfiguration. Sie wird korrigiert und in die monatliche Checkliste aufgenommen.

:::predict Ein Dienst toleriert höchstens 15 Minuten Datenverlust und muss binnen 2 Stunden wieder laufen. Welche Kennzahl ist was?
15 Minuten ist das Recovery Point Objective (RPO), und 2 Stunden ist das Recovery Time Objective (RTO).
:::

:::warning Ein ungetestetes Backup nicht als Wiederherstellungsplan bezeichnen
- **RAID oder Replikation als Backup betrachten.** Beide übertragen Fehler und Schadsoftware sofort.
- **Backups im selben Raum aufbewahren** wie die geschützten Systeme.
- **RTO und RPO ohne BIA festlegen**, sodass sie weder dem Geschäftsbedarf noch dem Budget entsprechen.
- **Wiederherstellungen oder Failover nie testen.**
- **Annehmen, dass DR alles abdeckt.** Business Continuity erfordert auch Personal, Arbeitsplätze und Lieferanten.
:::

:::exam-lens RTO- und RPO-Zielkonflikte bei Ausfällen bewerten
- Redundanz, Single Points of Failure, Failover und Hochverfügbarkeit erklären.
- Business Continuity, Disaster Recovery und Incident Response voneinander abgrenzen.
- MTD, RTO und RPO definieren und zur Auswahl geeigneter Lösungen anwenden.
- Voll-, inkrementelle und differenzielle Backups sowie die 3-2-1-Regel vergleichen.
- Hot, Warm und Cold Sites sowie die verschiedenen Testarten für Notfallpläne vergleichen.

Wichtige Erkenntnisse:

- Redundanz beseitigt Single Points of Failure und unterstützt Hochverfügbarkeit.
- Business Continuity hält wesentliche Funktionen aufrecht; DR stellt die IT nach einer Katastrophe wieder her.
- Eine BIA legt MTD, RTO und RPO für jede Funktion fest.
- Backups erfordern Kopien außer Haus und offline sowie regelmäßige Wiederherstellungstests.
- Hot, Warm und Cold Sites wägen Kosten gegen Wiederherstellungsgeschwindigkeit ab.
:::
