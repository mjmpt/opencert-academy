---
id: clf-l-3.2
exam: clf-c02
lang: de
title: "Globale AWS-Infrastruktur: Regions, Availability Zones und Edge Locations"
summary: "Wie AWS weltweit aufgebaut ist, wie Sie eine Region auswählen, wie Availability Zones Hochverfügbarkeit ermöglichen und wann Edge Locations, Local Zones, Wavelength oder Outposts passen."
---

## Szenario

Eine deutsche Onlinebank plant ein neues Kundenportal auf AWS. Die Rechtsabteilung verlangt, dass Kundendaten in der Europäischen Union bleiben. Der Vorstand möchte, dass das Portal weiterläuft, wenn in einem Rechenzentrum ein Brand oder Stromausfall auftritt. Das Marketingteam berichtet, dass Kunden in Brasilien, wo die Bank ein kleines Geschäft betreibt, mehrere Sekunden warten, bis Bilder und Kontoauszüge geladen sind. Die Architekturleitung muss vor dem Design-Review drei Entscheidungen festhalten: welche Region, wie viele Availability Zones und wie Inhalte für entfernte Nutzer beschleunigt werden können, ohne Daten aus der EU auszulagern.

## Was Sie wissen müssen

### Regions

Eine **Region** ist ein physischer Standort auf der Welt, an dem AWS einen Verbund von Rechenzentren betreibt, etwa Europe (Frankfurt) mit dem Code `eu-central-1`. Jede Region ist darauf ausgelegt, von anderen Regions isoliert zu sein, was die Auswirkungen eines Ausfalls begrenzt. Daten, die Sie in einer Region speichern, bleiben dort, sofern Sie sie nicht selbst kopieren oder verschieben. Die meisten Dienste sind regional: Eine EC2-Instanz, eine RDS-Datenbank oder eine VPC befindet sich in genau einer Region.

### Wie Sie eine Region auswählen

Die AWS-Empfehlungen nennen vier Hauptfaktoren. Gehen Sie sie in dieser Reihenfolge durch:

1. **Compliance und Datenresidenz.** Gesetze, Aufsichtsbehörden oder Verträge können vorschreiben, dass Daten in einem bestimmten Land oder Gebiet bleiben. Dieser Filter kommt zuerst, weil er Optionen ausschließt.
2. **Latenz.** Wählen Sie eine Region nahe bei den meisten Nutzern.
3. **Verfügbarkeit von Diensten und Funktionen.** Neue Dienste und Funktionen erscheinen nicht gleichzeitig in jeder Region. Prüfen Sie, ob alles Benötigte dort verfügbar ist.
4. **Preisgestaltung.** Derselbe Dienst kann in verschiedenen Regions unterschiedlich viel kosten.

### Availability Zones

Eine **Availability Zone (AZ)** besteht aus einem oder mehreren getrennten Rechenzentren mit redundanter Stromversorgung, Netzwerktechnik und Anbindung innerhalb einer Region. Jede Region umfasst mehrere AZs. Sie sind räumlich getrennt, oft um viele Kilometer, sodass ein Brand, Hochwasser oder Stromausfall in einer Zone die anderen nicht beeinträchtigt. Die AZs einer Region sind über Netzwerke mit hoher Bandbreite und geringer Latenz verbunden, sodass eine Anwendung als ein System über sie hinweg laufen kann. Kopien einer Anwendung in **zwei oder mehr AZs** zu betreiben, ist der Standardweg zu Hochverfügbarkeit.

AZ-Namen wie `eu-central-1a` verweisen in jedem Konto auf unterschiedliche physische Zonen. AWS veröffentlicht zusätzlich **AZ-IDs** wie `euc1-az1`, die für alle identisch sind.

### Edge Locations und Amazon CloudFront

**Edge Locations** sind AWS-Standorte in weitaus mehr Städten, als es Regions gibt. **Amazon CloudFront**, das Content Delivery Network (CDN), speichert Bilder, Videos, Dateien und Webseiten an Edge Locations zwischen, sodass Nutzer sie von einem nahegelegenen Standort erhalten. Anfragen, die nicht im Cache liegen, gehen zurück zum **Origin**, etwa einem S3-Bucket oder einem Load Balancer in der Region der Bank. Route 53 DNS und AWS Global Accelerator nutzen ebenfalls das Edge-Netzwerk.

### Infrastruktur näher bei den Nutzern oder vor Ort

| Option | Was es ist | Anwendungsfall |
|---|---|---|
| **AWS Local Zones** | AWS-Compute, Speicher und weitere Dienste in einer großen Metropolregion nahe bei den Nutzern | Latenz im einstelligen Millisekundenbereich für Medien, Gaming oder Echtzeit-Apps in dieser Stadt |
| **AWS Wavelength** | AWS-Infrastruktur innerhalb der 5G-Netze von Telekommunikationsanbietern | Extrem geringe Latenz für mobile und vernetzte Geräte |
| **AWS Outposts** | Von AWS verwaltete Racks oder Server, die in Ihrem eigenen Rechenzentrum installiert werden | Workloads, die vor Ort bleiben müssen, aber AWS-APIs und -Dienste nutzen sollen |

### Muster für Hochverfügbarkeit

| Muster | Schützt vor | Kosten und Aufwand |
|---|---|---|
| **Single AZ** | Nichts über den Ausfall einer einzelnen Instanz hinaus | Am geringsten; geeignet für Tests |
| **Multi-AZ** | Ausfall eines Rechenzentrums oder einer Zone | Moderat; Standard für Produktion |
| **Multi-Region** | Einem regionsweiten Ereignis; bedient zudem Nutzer auf anderen Kontinenten | Am höchsten; Datenreplikation und Failover-Design nötig |

## So funktioniert es in der Praxis

Die Architekturleitung erstellt das Infrastruktur-Entscheidungsdokument.

```text
Entscheidungsdokument: Infrastruktur Kundenportal

Region:              eu-central-1 (Frankfurt)
  Grund:             EU-Datenresidenz (Recht), nahe bei den meisten Kunden,
                     alle benötigten Dienste verfügbar
Verfügbarkeit:       Multi-AZ, drei AZs
  Web-Ebene:         Auto Scaling Group über eu-central-1a, 1b, 1c
  Datenbank:         Amazon RDS Multi-AZ, Standby in einer zweiten AZ
Inhaltsauslieferung: Amazon CloudFront vor dem Portal
  Zwischengespeich.: Bilder, Skripte, öffentliche PDFs
  Nicht im Cache:    Kontodaten (aus Frankfurt ausgeliefert, verschlüsselt)
Nicht gewählt:       Multi-Region (Kosten; erneut prüfen, falls Aufsicht es fordert)
```

### Die Zonen der Region prüfen

```text
aws ec2 describe-availability-zones --region eu-central-1 --query "AvailabilityZones[].[ZoneName,ZoneId]" --output table
```

Die Tabelle listet Namen und ID jeder Zone auf. Die Architekturleitung verwendet die IDs im Design, damit andere Teams dieselben physischen Zonen abgleichen können.

### Das Design an der Frage des Vorstands prüfen

Fällt ein Rechenzentrum in einer AZ aus, sendet der Load Balancer keinen Datenverkehr mehr an die dortigen Instanzen, Auto Scaling startet Ersatzinstanzen in den übrigen AZs, und RDS schaltet auf das Standby um. Kunden bemerken möglicherweise eine kurze Pause beim Datenbank-Failover, danach läuft das Portal weiter.

### Langsame Bilder in Brasilien beheben

CloudFront liefert zwischengespeicherte Bilder von einer Edge Location in Südamerika aus. Die erste Anfrage in einer Stadt geht nach Frankfurt; spätere Anfragen kommen direkt vom Edge. Kundendaten werden nicht zwischengespeichert und bleiben in der EU, sodass die rechtliche Vorgabe erfüllt bleibt, während das Ladeproblem verschwindet.

## Häufige Fehler

- **Eine Region nach Latenz vor Compliance wählen.** Vorgaben zur Datenresidenz kommen zuerst; sie schließen Optionen aus.
- **Availability Zones mit Edge Locations verwechseln.** AZs führen Ihre Workloads innerhalb einer Region aus. Edge Locations speichern Inhalte zwischen und betreiben Edge-Dienste.
- **Denken, eine AZ reiche für Produktion.** Eine einzelne AZ ist ein Single Point of Failure auf Rechenzentrumsebene.
- **Annehmen, jeder Dienst existiere in jeder Region.** Prüfen Sie die Verfügbarkeit, bevor Sie sich festlegen.
- **Outposts für niedrige Latenz in einer Stadt wählen.** Outposts bringt AWS in Ihr Rechenzentrum; Local Zones bringen AWS in eine Metropolregion.

## Prüfungsschwerpunkt

- Beschreiben Sie Regions, Availability Zones und Edge Locations sowie deren Zusammenspiel.
- Wählen Sie eine Region anhand von Compliance, Latenz, Dienstverfügbarkeit und Preis.
- Erklären Sie, wie mehrere AZs Hochverfügbarkeit bieten und wann Multi-Region gerechtfertigt ist.
- Wissen Sie, dass CloudFront Edge Locations nutzt, um Inhalte nahe bei den Nutzern zwischenzuspeichern.
- Ordnen Sie Local Zones, Wavelength und Outposts ihren Anwendungsfällen zu.

## Zusammenfassung

- Eine Region ist ein isoliertes geografisches Gebiet mit mehreren Availability Zones.
- Availability Zones sind getrennte Rechenzentrumsgruppen mit eigener Stromversorgung und eigenem Netzwerk, die über schnelle Leitungen verbunden sind.
- Wählen Sie eine Region zuerst nach Compliance, dann nach Latenz, Dienstverfügbarkeit und Preis.
- Betreiben Sie Produktion über mindestens zwei AZs; nutzen Sie Multi-Region für regionsweite Ereignisse oder globale Nutzer.
- CloudFront Edge Locations speichern Inhalte nahe bei den Nutzern; Local Zones, Wavelength und Outposts erweitern AWS näher an den Einsatzort.
