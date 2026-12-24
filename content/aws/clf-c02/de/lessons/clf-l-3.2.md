---
id: clf-l-3.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.2]
lang: de
title: "Globale AWS-Infrastruktur: Regionen, Availability Zones und Edge Locations"
summary: "Wie AWS weltweit aufgebaut ist, wie Sie eine Region wählen, wie Availability Zones Hochverfügbarkeit liefern und wann Edge Locations, Local Zones, Wavelength oder Outposts passen."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-regions-availability-zones.html
    title: "Regions and Zones (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Availability Zones", "Local Zones", "Wavelength"]
  - url: https://docs.aws.amazon.com/global-infrastructure/latest/regions/aws-regions.html
    title: "AWS Regions (AWS documentation)"
    checked: 2026-11-24
    expect: ["Region"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront? (AWS documentation)"
    checked: 2026-11-24
    expect: ["edge locations"]
  - url: https://docs.aws.amazon.com/global-infrastructure/latest/regions/az-ids.html
    title: "AZ IDs (AWS Regions and Availability Zones documentation)"
    checked: 2026-12-24
    expect: ["accounts created before November 2025", "All other Regions use a uniform mapping", "use1-az1"]
  - url: https://docs.aws.amazon.com/local-zones/latest/ug/how-local-zones-work.html
    title: "How AWS Local Zones work (AWS documentation)"
    checked: 2026-12-24
    expect: ["extension of an AWS Region in geographic proximity to your users", "Local Zones"]
  - url: https://docs.aws.amazon.com/outposts/latest/userguide/what-is-outposts.html
    title: "What is AWS Outposts? (AWS documentation)"
    checked: 2026-12-24
    expect: ["on premises", "Availability Zone"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Infrastrukturentscheidung einer deutschen Online-Bank
Eine deutsche Direktbank stellt ihr Kundenportal unter drei strengen Auflagen auf AWS bereit: Kundendaten müssen in der EU bleiben, das Portal muss einen Brand im Rechenzentrum ohne manuellen Eingriff überstehen und Kunden in Brasilien sollen nicht mehr mehrere Sekunden auf statische Bilder und öffentliche Broschüren warten. Die richtige Wahl aus **Region**, **Multi-AZ**-Aufbau und **Edge-Location**-Auslieferung erfüllt alle drei Punkte, ohne die EU-Datenresidenz zu verletzen.
:::

## Eine AWS-Region in Prioritätsreihenfolge auswählen

Eine **AWS-Region** (wie Europe Frankfurt, `eu-central-1`) ist ein isolierter geografischer Verbund von Rechenzentren. Eine Region bildet für viele Ressourcen eine geografische Grenze, aber gehen Sie nicht pauschal davon aus, dass jeder Dienst oder jede Steuerungsebene dasselbe Residenzverhalten zeigt. Prüfen Sie Dienst, Funktion und Replikationseinstellungen Ihres Designs. Bewerten Sie Kandidaten in genau vier Schritten:

1. **Compliance und Datenresidenz (erster Filter)**: Gesetzliche oder regulatorische Vorgaben (wie EU-Residenz) schließen unzulässige Regionen sofort aus.
2. **Nähe und Latenz**: Wählen Sie die zulässige Region, die der Mehrheit Ihrer Benutzer am nächsten liegt.
3. **Verfügbarkeit von Diensten und Funktionen**: Prüfen Sie, ob alle benötigten AWS-Dienste und EC2-Familien in dieser Region bereits verfügbar sind.
4. **Preise**: Vergleichen Sie regionale Einheitspreise erst, wenn Compliance, Latenz und Dienstverfügbarkeit erfüllt sind.

## Availability Zones gegen Edge Locations, Local Zones, Wavelength und Outposts

| Infrastrukturschicht | Physische Form | Hauptzweck | Bank- oder Unternehmensbeispiel |
|---|---|---|---|
| **Availability Zone (AZ)** | Ein oder mehrere getrennte Rechenzentren innerhalb einer Region mit eigener Stromversorgung, Kühlung und privater Niedriglatenz-Vernetzung | **Hochverfügbarkeit** innerhalb einer Region durch Bereitstellung über **zwei oder mehr AZs** | EC2 Auto Scaling und RDS Multi-AZ über `eu-central-1a/1b/1c` betreiben, um einen Rechenzentrumsbrand zu überstehen |
| **Edge Location** | Globales Netz aus Caching- und Edge-Standorten in weit mehr Städten als Regionen | Grundlage für **Amazon CloudFront** (CDN), **Route 53** und **AWS Global Accelerator** | Öffentliche Bilder und Skripte nahe brasilianischen Nutzern cachen, während uncached EU-Kontodaten in Frankfurt bleiben |
| **AWS Local Zones** | AWS-Compute und -Speicher direkt in großen Metropolregionen | Latenz im einstelligen Millisekundenbereich für Medien, Spiele oder Echtzeit-Workloads in einer Stadt | Niedriglatenz-Handel oder Rendering in einer bestimmten Metropole |
| **AWS Wavelength** | AWS-Infrastruktur eingebettet in **5G-Netze von Telekommunikationsanbietern** | Ultraniedrige Latenz für mobile und 5G-vernetzte Geräte | Vernetzte Fahrzeuge oder mobiles AR über 5G in Echtzeit |
| **AWS Outposts** | Von AWS verwaltete Hardware-Racks/Server **in Ihrem eigenen lokalen Rechenzentrum** | Lokale Datenverarbeitung und Residenz mit nativen AWS-APIs und -Diensten | Fabrik- oder Krankenhaussysteme, die physisch im eigenen Haus bleiben müssen |

AZ-Namen und AZ-IDs erfüllen unterschiedliche Zwecke. In einigen älteren Regionen und Kontokontexten kann ein logischer Name wie `us-east-1a` je nach Konto auf eine andere physische Zone zeigen; eine AZ-ID wie `use1-az1` bezeichnet kontoübergreifend dieselbe physische Zone. Die aktuelle Zuordnungsregel hängt von Region und Konto-Erstellungsdatum ab:

```bash
aws ec2 describe-availability-zones \
  --region eu-central-1 \
  --query "AvailabilityZones[].[ZoneName,ZoneId]" \
  --output table
```

## Ausfallsicherheit von Single-AZ, Multi-AZ und Multi-Region vergleichen

| Muster | Übersteht | Typischer Einsatz |
|---|---|---|
| **Single-AZ** | Nur den Neustart eines einzelnen Prozesses | Günstige Dev-/Testumgebungen |
| **Multi-AZ** | Vollständigen Brand oder Stromausfall eines Rechenzentrums bzw. einer AZ | **Produktionsstandard** (Auto Scaling und RDS Multi-AZ) |
| **Multi-Region** | Seltenen Ausfall einer ganzen Region; senkt zudem globale Benutzerlatenz | Geschäftskritische globale Anwendungen mit Budget für regionsübergreifende Replikation und Failover |

:::predict Prüfen Sie vor dem Aufdecken: Ein Krankenhaus muss sensible Patiententelemetrie physisch im eigenen Gebäude behalten und gleichzeitig EC2 und EBS über Standard-AWS-APIs bereitstellen. Gleichzeitig braucht ein Telekom-Startup ultraniedrige Latenz innerhalb eines 5G-Mobilfunknetzes. Welche zwei AWS-Erweiterungen passen?
**1. AWS Outposts** (von AWS verwaltete Hardware direkt im eigenen Rechenzentrum des Krankenhauses). **2. AWS Wavelength** (AWS-Compute und -Speicher eingebettet in die 5G-Netze von Mobilfunkanbietern).
:::

:::warning Prüfungsfallen zur globalen Infrastruktur
- **Region nach niedrigstem Preis statt Compliance wählen**: **Compliance und Datenresidenz** kommen immer zuerst.
- **Availability Zones mit Edge Locations verwechseln**: Workloads laufen in **AZs** innerhalb einer Region; **Edge Locations** cachen und beschleunigen den Verkehr (CloudFront, Route 53, Global Accelerator).
- **Local Zones, Wavelength und Outposts mischen**: **Local Zones** = Metropolstädte; **Wavelength** = 5G-Netzrand von Mobilfunkanbietern; **Outposts** = Racks im eigenen Rechenzentrum.
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.2) Prüfpunkte
- Ordnen Sie die vier **Region-Auswahlfaktoren**: **Compliance/Residenz -> Latenz -> Dienstverfügbarkeit -> Preise**.
- Merken Sie sich: **Multi-AZ** (2+ Availability Zones mit unabhängiger Energie und Vernetzung) ist der Standard für Hochverfügbarkeit innerhalb einer Region.
- Ordnen Sie Edge- und Hybrid-Infrastruktur sauber zu: **CloudFront Edge Locations** (CDN-Caching), **Local Zones** (einstellige ms in Metropolen), **Wavelength** (5G-Mobilfunknetze) und **Outposts** (AWS-Racks im eigenen Rechenzentrum).
:::


## Eine Standortanfrage in Belege überführen

Beim Bankportal beginnt die Entscheidung mit der Datenresidenz. Stellen Sie eine Auswahlliste nur aus Regionen zusammen, die der rechtliche Verantwortliche freigibt. Prüfen Sie dann, ob die benötigte EC2-Familie, Datenbankoptionen, Sicherheitsdienste und Supportfunktionen in jeder Kandidatenregion verfügbar sind. Vergleichen Sie die Latenz von realen Kundengruppen nur zwischen zulässigen Regionen. Der Preis ist der letzte Vergleich, kein Grund zum Umgehen von Residenzvorgaben. Räumliche Nähe beweist noch keine Verfügbarkeit einer Funktion oder Kapazität.

Halten Sie im Architekturticket den exakten Regionscode fest, etwa `eu-central-1`, nicht nur den Stadtnamen. Bestätigen Sie, wo Backups, Logs, Support-Exporte und regionsübergreifende Replikate gespeichert werden. Eine primäre Datenbank in Frankfurt mit Backup-Replikation in eine andere Region verletzt unter Umständen die ursprüngliche Vorgabe. Sowohl die Dienstdokumentation als auch das konfigurierte Ziel zählen. Die Regionsentscheidung nennt Dateneigentümer, erlaubte Ziele, benötigte Dienste, Latenzbelege und Preisschätzung.

## AZ-IDs nutzen, wenn Konten dieselbe physische Zone teilen müssen

Die Zuordnung von Availability-Zone-Namen kennt eine wichtige Ausnahme nach Region und Kontoalter. In älteren, unabhängig zugeordneten Regionen kann ein Konto, das vor November 2025 erstellt wurde, `us-east-1a` einer anderen physischen Zone zuordnen als ein anderes Konto. Ab November 2025 erstellte Konten erhalten in diesen Regionen dieselbe Namenszuordnung. Alle übrigen Regionen nutzen eine einheitliche Zuordnung. Das Beispiel `eu-central-1a` im Bankszenario belegt daher nicht, dass diese Region die alte kontospezifische Zuordnung verwendet.

Bevorzugen Sie für kontoübergreifende Platzierung die AZ-ID, wenn genau dieselbe physische Zone getroffen werden muss. `use1-az1` bezeichnet in `us-east-1` für alle Konten dieselbe physische Zone, auch bei abweichenden Altnamen. Die offizielle Liste umfasst unter anderem US East (N. Virginia), US West (N. California und Oregon), Europe (Ireland), Tokio, Singapur, Sydney, São Paulo und AWS GovCloud (US-West). Prüfen Sie Region und Konto-Erstellungsdatum, bevor Sie einen Zonenbuchstaben deuten. Die CLI-Abfrage in dieser Lektion gibt sowohl `ZoneName` als auch die stabile `ZoneId` zurück.

Zwei AZs schaffen die Möglichkeit zur Hochverfügbarkeit, liefern sie aber nicht automatisch. Die Anwendung muss unabhängige Kapazität in jeder Zone betreiben, die Datenschicht das geplante Ausfallverhalten stützen und Health Checks einen gestörten Zielserver aus dem Verkehr nehmen. Eine einzelne EC2-Instanz in einem Subnetz bleibt eine Single-AZ-Abhängigkeit, selbst wenn die Region drei Zonen besitzt. Eine Multi-AZ-Datenbank und eine EC2 Auto Scaling Group lösen verschiedene Teile des Designs und brauchen beide einen getesteten Wiederherstellungspfad.

## Die Edge-Erweiterung passend zur echten Latenzgrenze wählen

Ein Ticket aus Brasilien meldet langsame öffentliche Bilder, während Kontodaten in der EU bleiben müssen. CloudFront Edge Locations können öffentliche statische Objekte nahe den Nutzern cachen, während der Ursprung in einer freigegebenen Region bleibt. Kopieren Sie keine sensiblen Datensätze in einen Edge-Cache, nur um Bilder schneller auszuliefern. Benötigt ein Spiel-Renderer Rechenleistung nahe einer bestimmten Stadt, prüfen Sie eine Local Zone inklusive Dienstliste und Netzpfad. Benötigt eine mobile Anwendung extrem niedrige Latenz im 5G-Netz eines Anbieters, kann Wavelength passen. Muss ein Krankenhaus AWS-verwaltete Infrastruktur physisch im eigenen Haus betreiben, ist Outposts die passende Erweiterung.

## Den Netzpfad validieren, nicht nur den gewählten Standort

Für ein hybrides Lager ist Site-to-Site VPN oft der schnellere Startpfad über einen IPsec-Tunnel auf einer vorhandenen Internetleitung. Ist planbare private Bandbreite gefordert, benötigt Direct Connect eine bereitgestellte Leitung und einen Übergabepunkt. Die bestehende VPN kann als Backup dienen, wenn Topologie und Routing für Failover entworfen und getestet sind. Eine VPN übersteht den Ausfall ihrer einzigen ISP-Leitung nicht. Dokumentieren Sie beide Richtungen der Route, Gateways, Kundengeräte und den benötigten Anwendungsport. Für einzelne Remote-Mitarbeitende ist Client VPN ein Benutzerzugang, kein Ersatz für ein ganzes Lagernetzwerk.

Eine Regions- oder Zonenentscheidung wird erst akzeptiert, wenn die Belege zur Anforderung passen: genehmigte Residenzgrenze, Dienstverfügbarkeit, Latenzmessung, AZ-Platzierung und Wiederherstellungstest. Fehlt ein Pflichtdienst in der geplanten Region, kehren Sie zur Auswahlliste zurück, statt sensible Daten still zu verschieben. Fällt eine Zone aus, messen Sie, ob die Anwendung erreichbar bleibt und die Datenschicht Schreibvorgänge annimmt. Fällt eine Standortleitung aus, prüfen Sie, ob der Ersatzpfad den Anwendungsverkehr tatsächlich trägt. Der Architekturdatensatz hält fest, wer jeden Test verantwortet und welches Ergebnis einen Start blockiert.
