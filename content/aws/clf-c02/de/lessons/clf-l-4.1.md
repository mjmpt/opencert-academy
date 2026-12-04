---
id: clf-l-4.1
exam: clf-c02
lang: de
title: "AWS-Preismodelle: On-Demand, Savings Plans, Reserved, Spot und dedizierte Optionen"
summary: "Welche Compute-Kaufoption zu welchem Workload passt, wie Vorauszahlungen und das Teilen von Rabatten in AWS Organizations funktionieren, wie Datenübertragung abgerechnet wird und wie Speicherklassen den Preis verändern."
---

## Szenario

Ein Videoanalyse-Startup betreibt vier Arten von Compute-Workloads und hat eine Rechnung, die schneller gewachsen ist als der Umsatz. Eine Web-API läuft jede Stunde des Jahres unter gleichmäßiger Last. Ein nächtlicher Batch-Job verarbeitet Videomaterial, kann bei einer Unterbrechung neu starten und endet, wann immer er fertig ist. Eine lizenzierte Datenbank benötigt einen physischen Server, weil die Lizenz nach Sockets zählt. Zweimal im Jahr führt das Unternehmen eine große Kundendemo durch und muss sicherstellen, dass an diesem Tag Kapazität in einer bestimmten Availability Zone vorhanden ist. Der Finanzverantwortliche eröffnet ein Ticket: „Was ist für jeden Workload die günstigste Option, die zuverlässig funktioniert, und wozu verpflichten wir uns dabei?“

## Was Sie wissen müssen

### Kaufoptionen für Compute

| Option | Funktionsweise | Verpflichtung | Eignet sich für |
|---|---|---|---|
| **On-Demand Instances** | Abrechnung pro Sekunde oder Stunde für das, was läuft | Keine | Kurze, unvorhersehbare oder neue Workloads, Tests |
| **Savings Plans** | Verpflichtung auf einen Dollarbetrag an Compute-Nutzung pro Stunde für ein oder drei Jahre gegen einen niedrigeren Tarif | 1 oder 3 Jahre | Gleichmäßige Nutzung, bei der sich Instance-Typ oder Dienst ändern können |
| **Reserved Instances (RIs)** | Verpflichtung auf eine bestimmte Instance-Konfiguration in einer Region oder AZ für ein oder drei Jahre | 1 oder 3 Jahre | Gleichmäßige Nutzung eines bekannten Instance-Typs; auch für RDS und weitere Dienste verfügbar |
| **Spot Instances** | Nutzung freier EC2-Kapazität mit hohem Rabatt; AWS kann sie mit zwei Minuten Vorwarnung zurückfordern | Keine | Fehlertolerante, flexible Jobs: Batch, CI-Builds, Rendering, Analysen |
| **Dedicated Hosts** | Ein physischer Server vollständig für Sie reserviert, mit Sichtbarkeit auf Sockets und Kerne | On-Demand oder reserviert | Lizenzen pro Socket oder pro Kern, Compliance |
| **Dedicated Instances** | Ihre Instances auf Hardware, die nicht mit anderen Kunden geteilt wird, ohne Kontrolle auf Host-Ebene | On-Demand oder reserviert | Isolationsanforderungen ohne spezielle Lizenzvorgaben |
| **On-Demand Capacity Reservations** | Reservierung von Kapazität in einer bestimmten AZ für beliebige Dauer, Abrechnung zu On-Demand-Tarifen | Keine; jederzeit kündbar | Garantierte Kapazität für Events oder Wiederherstellungspläne |

### Savings Plans im Detail

Es gibt mehrere Arten von Savings Plans. Zwei sind für diese Prüfung besonders wichtig:

- **Compute Savings Plans** gelten für EC2-Nutzung unabhängig von Instance-Familie, Größe, AZ, Region oder Betriebssystem sowie für AWS Fargate und AWS Lambda. Sie sind am flexibelsten.
- **EC2 Instance Savings Plans** gelten für eine Instance-Familie in einer Region und bieten im Gegenzug für geringere Flexibilität einen höheren Rabatt.

Sie verpflichten sich auf einen Betrag pro Stunde, etwa 10 Dollar Compute pro Stunde. Nutzung bis zu diesem Betrag erhält den rabattierten Tarif; Nutzung darüber hinaus wird als On-Demand abgerechnet.

### Vorauszahlungsoptionen

Savings Plans und Reserved Instances bieten die Zahlungsoptionen **All Upfront**, **Partial Upfront** und **No Upfront**. Mehr Vorauszahlung bringt einen höheren Rabatt. Dreijahreslaufzeiten bieten höhere Rabatte als Einjahreslaufzeiten.

### Rabatte in AWS Organizations teilen

Mit Consolidated Billing in AWS Organizations kann der Rabatt aus Reserved Instances und Savings Plans, die in einem Konto gekauft wurden, auf passende Nutzung in anderen Konten derselben Organisation angewendet werden. Das Management Account kann das Teilen für bestimmte Konten deaktivieren. So kann ein zentrales Team Verpflichtungen für das gesamte Unternehmen erwerben.

### Preise für Datenübertragung

| Datenverkehr | Typische Gebühr |
|---|---|
| **Eingehend (Inbound)** aus dem Internet zu AWS | In der Regel kostenlos |
| **Ausgehend (Outbound)** von AWS ins Internet | Abrechnung pro GB, günstiger pro GB bei höherem Volumen |
| **Zwischen Regionen** | Abrechnung pro GB |
| **Zwischen Availability Zones** in einer Region | Für viele Dienste kostenpflichtig |
| **Innerhalb einer AZ** über private IP-Adressen | Häufig kostenlos |

Ausgehende Datenübertragung gehört neben Compute und Speicher zu den drei wichtigsten Kostentreibern. Amazon CloudFront kann die Kosten für die Auslieferung von Inhalten an Benutzer senken.

### Speicherpreise

Speicher wird vor allem pro GB-Monat abgerechnet. Günstigere Klassen tauschen einen niedrigeren Speicherpreis gegen Abrufgebühren, Mindestspeicherdauern oder langsameren Zugriff. S3 Standard kostet pro GB mehr als S3 Glacier Deep Archive, hat aber keine Abrufgebühr. EBS-Volume-Typen unterscheiden sich im Preis nach Leistung, und Provisioned IOPS verursachen zusätzliche Kosten. Auch Anfragen wie S3-PUT- und GET-Aufrufe werden berechnet.

## So funktioniert es in der Praxis

Der Finanzverantwortliche und der Architekt gehen die Workloads durch.

```text
Workload                 Muster                        Wahl
Web-API                  24x7, gleichmäßig, wechselt   Compute Savings Plan, 1 Jahr,
                         nächstes Jahr evtl. zu        No Upfront, bemessen an der Grundlast
                         Containern
Nächtlicher Batch        Unterbrechbar, flexibler      Spot Instances, mehrere Instance-
                         Start und Abschluss           Typen, Job speichert Checkpoints
Lizenzierte Datenbank    Pro-Socket-Lizenz             Dedicated Host
Demo-Tage                Kapazität in einer AZ nötig   On-Demand Capacity Reservation für
                         an zwei Tagen im Jahr         das Demo-Fenster, danach kündigen
Alles über Grundlast     Lastspitzen, Tests            On-Demand
```

### Den Savings Plan bemessen

Der Architekt öffnet die Savings-Plans-Empfehlungen in der Billing-and-Cost-Management-Konsole. Auf Basis der letzten 30 Tage schlägt das Tool eine stündliche Verpflichtung vor und zeigt die geschätzte Einsparung. Das Team verpflichtet sich auf etwas weniger als die konstante Grundlast, sodass jeder zugesagte Dollar genutzt wird, und lässt Lastspitzen als On-Demand laufen.

### Spot zuverlässig einsetzen

Der Batch-Job speichert nach jeder Videodatei den Fortschritt. Wenn AWS eine Spot Instance zurückfordert, reicht die Zwei-Minuten-Warnung aus, um die aktuelle Datei abzuschließen, und die nächste Instance setzt am letzten Checkpoint fort. Die Nutzung mehrerer Instance-Typen erhöht die Wahrscheinlichkeit, dass freie Kapazität verfügbar ist.

### Vergleich der Rechnung

```text
Monatliches Compute, Planungseinheiten
                     Vorher (alles On-Demand)  Nachher
Web-API                       100                 72   (Savings Plan)
Nächtlicher Batch              60                 18   (Spot)
Lizenzierte Datenbank          40                 40   (Dedicated Host, erforderlich)
Demo-Kapazität                  0                  3   (Reservierung, 2 Tage)
Gesamt                        200                133
```

## Häufige Fehler

- **Unterbrechbare Batch-Jobs als On-Demand ausführen.** Spot ist genau dafür gedacht und bietet einen hohen Rabatt.
- **Eine Produktionsdatenbank, die nicht anhalten darf, auf Spot betreiben.** Spot-Kapazität kann mit zwei Minuten Vorwarnung zurückgefordert werden.
- **Eine Verpflichtung kaufen, die größer ist als die gleichmäßige Nutzung.** Ungenutzte Verpflichtungen werden trotzdem bezahlt; orientieren Sie sich an der Grundlast.
- **Dedicated Hosts mit Dedicated Instances verwechseln.** Nur Dedicated Hosts bieten Sichtbarkeit auf Sockets und Kerne für die Lizenzierung.
- **Eine Capacity Reservation für einen Rabatt halten.** Sie garantiert Kapazität zu On-Demand-Tarifen; kombinieren Sie sie für einen Rabatt mit einem Savings Plan.

## Prüfungsschwerpunkt

- On-Demand, Savings Plans, Reserved Instances, Spot, Dedicated Hosts, Dedicated Instances oder Capacity Reservations für einen beschriebenen Workload auswählen.
- Die Laufzeiten von einem und drei Jahren sowie die Vorauszahlungsoptionen kennen.
- Erklären, wie Rabatte über Konten hinweg in AWS Organizations geteilt werden.
- Gebühren für Datenübertragung beschreiben: eingehend in der Regel kostenlos, ausgehend und zwischen Regionen kostenpflichtig.
- Verstehen, dass Speicherklassen den Speicherpreis gegen Abrufkosten und Geschwindigkeit abwägen.

## Zusammenfassung

- On-Demand erfordert keine Verpflichtung; Savings Plans und Reserved Instances tauschen eine 1- oder 3-Jahres-Verpflichtung gegen niedrigere Tarife.
- Compute Savings Plans sind am flexibelsten und decken auch Fargate und Lambda ab.
- Spot ist am günstigsten für unterbrechbare Arbeit; AWS warnt zwei Minuten vor der Rückforderung.
- Dedicated Hosts unterstützen Pro-Socket-Lizenzen; Capacity Reservations garantieren Kapazität in einer AZ.
- Eingehende Daten sind in der Regel kostenlos, ausgehender und regionsübergreifender Transfer kostet, und der Speicherpreis hängt von der Klasse ab.
