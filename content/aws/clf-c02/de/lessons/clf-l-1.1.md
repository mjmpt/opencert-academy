---
id: clf-l-1.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.1]
lang: de
title: "Warum Unternehmen zu AWS wechseln: die sechs Vorteile des Cloud-Computings"
summary: "Variable Kosten, Skaleneffekte, kein Raten bei der Kapazität, Geschwindigkeit, kein eigener Rechenzentrumsbetrieb und globale Reichweite sowie Hochverfügbarkeit, Elastizität und Agilität, jeweils verknüpft mit realen Entscheidungen."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/six-advantages-of-cloud-computing.html
    title: "Six advantages of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["Trade fixed expense for variable expense", "economies of scale", "Stop guessing capacity", "Go global in minutes"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-instance-lifecycle.html
    title: "Amazon EC2 instance state changes (Amazon EC2 User Guide)"
    checked: 2026-12-24
    expect: ["Billing by instance state", "Charges are incurred for the storage of any Amazon EBS volumes"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-regions-availability-zones.html
    title: "Regions and Zones (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Availability Zones"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Entscheidungsvorlage zur Hardware-Erneuerung
Ein regionaler Einzelhändler betreibt seinen Webshop auf sechs veralteten Servern in einem gemieteten Colocation-Rack. Jedes Jahr im November während des Weihnachtsgeschäfts läuft der Checkout bei Spitzenlast in Timeouts; jedes Jahr im Februar liegen dieselben Server bei 10 % CPU-Auslastung. Bevor ein Vierjahresangebot für neue Hardware unterschrieben wird, möchte die Finanzleitung eine klare Einordnung der **sechs Vorteile des Cloud-Computings** von AWS und konkrete Kennzahlen, die belegen, ob ein Wechsel zu AWS tatsächlichen Geschäftswert bringt.
:::

## Die sechs Vorteile des Cloud-Computings von AWS auf reale Entscheidungen beziehen

In der Prüfung CLF-C02 müssen Sie regelmäßig ein kurzes Geschäftsszenario dem passenden AWS-Vorteil aus dem Whitepaper *Overview of Amazon Web Services* zuordnen:

| AWS-Cloud-Vorteil | Konkrete betriebliche Bedeutung | Auswirkung auf die Händlerentscheidung |
|---|---|---|
| **1. Fixkosten gegen variable Kosten tauschen** | Vorab-Serverkäufe (**CapEx**) durch nutzungsabhängige Abrechnung (**OpEx**) ersetzen | Das Hardware-Angebot durch eine Schätzung für alle beibehaltenen und abgerechneten Ressourcen im November und Februar ersetzen |
| **2. Von enormen Skaleneffekten profitieren** | AWS verteilt Einkaufs- und Betriebskosten auf sehr viele Kunden | Die angebotenen AWS-Tarife und Supportbedarfe mit den eigenen Kosten des Händlers vergleichen |
| **3. Kapazität nicht länger schätzen** | Rechenleistung laufend an den Bedarf anpassen, statt für eine einzelne Spitze zu kaufen | Prüfen, ob zusätzliche Kapazität den Checkout im November stabilisiert und ob Abbau im Februar Leerlaufkosten vermeidet |
| **4. Geschwindigkeit und Agilität steigern** | Test- und Produktionsumgebungen in Minuten bereitstellen statt Wochen auf Bestellungen zu warten | Am selben Nachmittag einen Staging-Shop starten und gescheiterte Experimente günstig löschen |
| **5. Kein Geld mehr für Betrieb und Wartung eigener Rechenzentren ausgeben** | Rack-Einbau, Verkabelung, Strom, Kühlung und Festplattentausch an AWS abgeben | Ingenieure verbessern die Checkout-Rate statt Hardware zu pflegen |
| **6. In Minuten global werden** | Workloads per Klick in AWS-Regionen weltweit bereitstellen, ohne Auslandsflächen zu mieten | Internationale Kunden mit niedriger Latenz bedienen und Daten in den gewählten Regionen halten |

Beachten Sie eine feine Unterscheidung aus der Prüfung: **enorme Skaleneffekte** erklären, warum AWS niedrigere Stückpreise anbieten kann, während **Right-Sizing** (ungenutzte Server abschalten oder überdimensionierte Instanzen verkleinern) Ihre eigene Kostendisziplin ist.

## Hochverfügbarkeit, Elastizität, Skalierbarkeit und Agilität unterscheiden

Diese vier Cloud-Begriffe klingen ähnlich, beantworten aber völlig unterschiedliche Architekturfragen:

| Eigenschaft | Kernfrage | Wie AWS-Architekturen sie umsetzen |
|---|---|---|
| **Hochverfügbarkeit** | Bleibt der Shop erreichbar, wenn ein Server oder Rechenzentrum ausfällt? | Mehrere Instanzen über **zwei oder mehr Availability Zones** hinter einem Load Balancer plus Multi-AZ-Datenbank-Standby |
| **Skalierbarkeit** | Kann die Architektur für größere Lasten wachsen? | Ressourcen nach oben oder in die Breite vergrößern (auch manuell), wenn das Geschäft wächst |
| **Elastizität** | Wächst UND schrumpft die Kapazität **automatisch** mit der aktuellen Nachfrage? | **Amazon EC2 Auto Scaling** fügt für November-Spitzen Instanzen hinzu und baut sie im Januar wieder ab |
| **Agilität** | Wie schnell können Teams neue Ideen testen, starten oder verwerfen? | Self-Service auf Abruf, verwaltete Dienste und reproduzierbare Infrastructure as Code |

Jedes elastische System ist skalierbar, aber ein System, das einmal pro Jahr von Hand vergrößert wird, ist skalierbar ohne elastisch zu sein. Ebenso ist eine einzelne EC2-Instanz in einer Availability Zone **nicht** hochverfügbar, nur weil sie in AWS läuft.

## Elastizität belegen, ohne sie mit globaler Reichweite zu verwechseln

Der Händler kann die November-Annahme testbar machen. Angenommen, ein normaler Werktag verarbeitet 1.200 Checkout-Anfragen pro Minute, und zwei Web-Instanzen halten die Antwortzeit im 95. Perzentil unter 450 Millisekunden. Eine Kampagnenprognose erhöht den Bedarf für drei Stunden auf 4.800 Anfragen pro Minute. Das Engineering-Team kann mit einem Lasttest und einer kontrollierten Scale-out-Übung prüfen, ob der Dienst Kapazität hinzufügt, bevor das Antwortzeit-Ziel verfehlt wird, und sie danach wieder abbaut. Der vierfache Anstieg ist ein Szenariowert, keine Garantie, dass immer viermal so viele Instanzen genügen. CPU, Arbeitsspeicher, Datenbankverbindungen und Cache-Trefferquote können vor der Web-Schicht zum Engpass werden.

Erfassen Sie die Anfangs- und Endzahl der Instanzen, die Zeit vom Nachfragesignal bis zur gesunden Kapazität, die fehlgeschlagenen Checkout-Versuche und die Latenz im 95. Perzentil. Ein Test kann beispielsweise ein Skalieren von zwei auf sechs gesunde Instanzen binnen acht Minuten akzeptieren, während fehlgeschlagene Checkouts unter 0,2 % bleiben. Das sind selbst definierte Serviceziele des Händlers, keine AWS-Standardwerte. Wenn die CPU steigt, aber der Verbindungspool der Datenbank bereits erschöpft ist, können zusätzliche Web-Instanzen den Vorfall verschlimmern. Das Team sollte jede Schicht prüfen und einen Abbruchauslöser definieren, etwa das Pausieren des Lasttests bei zu vielen Zahlungsfehlern.

Dieselbe Evidenz trennt die sechs Vorteile sauber. Variable Kosten bedeuten, dass die Rechnung den tatsächlich bereitgestellten Ressourcen folgt, während Skaleneffekte die Einkaufs- und Betriebsskalierung auf Anbieterseite beschreiben. Keine Kapazitätsschätzung mehr bedeutet, dass das Team gemessene Kapazität auf Basis von Daten bereitstellt. Geschwindigkeit und Agilität zeigen sich, wenn ein Entwickler einen temporären Test-Stack anlegt und danach wieder löscht. Der Verzicht auf eigenen Rechenzentrumsbetrieb nimmt dem Händler Hardwarewartung ab, nicht aber die Verantwortung für den Anwendungsbetrieb. Globale Reichweite bedeutet, dass das Team für eine geschäftliche Anforderung eine andere Region wählen kann; sie bedeutet nicht, dass ein Dienst oder Daten dort automatisch erscheinen.

Portabilität erfordert ebenfalls einen geschäftsspezifischen Test. Der Händler sollte Abhängigkeiten inventarisieren, bevor er einen Umzug als umkehrbar betrachtet: Datenbankerweiterungen, Betriebssystempakete, Freigabelisten von Zahlungsanbietern, DNS-TTLs und Backups beeinflussen den Rückkehrplan. Ein Container-Image oder Infrastructure as Code macht Bereitstellungen wiederholbarer, garantiert aber nicht, dass Datenformate oder Funktionen verwalteter Dienste anderswo unverändert arbeiten. Ein kleiner Nicht-Produktions-Workload ist als Portabilitätstest besser geeignet als eine Checkout-Umstellung. Vergleichen Sie Bereitstellungsschritte, Wiederherstellungszeit und Datenexport mit dem aktuellen Runbook und halten Sie fest, welche Abhängigkeiten einen schnellen Wechsel blockieren.

## Vorteile in messbare Kennzahlen für das erste Jahr übersetzen

```text
AWS-Vorschlag für den Händler (eine Region, 2 Availability Zones):
- Basis-Webschicht:   2 EC2-Instanzen (1 pro AZ) hinter Elastic Load Balancing
- November-Spitze:    Auto Scaling bis zu 8 Instanzen -> Skalierung zurück auf 2 im Januar
- Datenbank:          Verwaltetes RDS Multi-AZ mit automatischem Standby-Failover
- Messbare KPIs:      Monatskosten pro Bestellung | Checkout-Ausfallminuten | Zeit für Staging-Aufbau | Hardware-Stunden = 0
```

Prüfen Sie verfügbare Ausfalldomänen in einer gewählten Region mit einer kurzen CLI-Abfrage:

```bash
aws ec2 describe-availability-zones --region eu-west-1 --query "AvailabilityZones[].ZoneName"
```

:::predict Prüfen Sie vor dem Aufdecken: Ein Startup behauptet, weil es seinen einzelnen Webserver zu AWS verschoben hat, sei die Anwendung automatisch hochverfügbar und die Daten würden automatisch global repliziert. Welche zwei Missverständnisse liegen vor?
**1. Hochverfügbarkeit erfordert ein Design über mehrere Availability Zones** (eine einzelne EC2-Instanz in einer AZ bleibt ein Single Point of Failure). **2. „In Minuten global werden“ ist eine Option, keine automatische Replikation**; Ihre Daten bleiben strikt in der gewählten **AWS-Region**, solange Sie keine regionsübergreifende Replikation konfigurieren.
:::

:::warning Typische Prüfungsfallen bei Cloud-Konzepten
- **Skaleneffekte mit Right-Sizing verwechseln**: AWS kann Stückkosten durch Skalierung senken. Verschwendung reduzieren Sie, indem Sie Auslastung prüfen und ungenutzte Kapazität freigegeben abschalten.
- **Elastizität mit Hochverfügbarkeit verwechseln**: Elastizität reagiert automatisch auf Laständerungen; Hochverfügbarkeit übersteht Hardware- oder AZ-Ausfälle.
- **Annehmen, die Cloud sei automatisch günstiger**: Wenn für Spitzenlast dimensionierte Instanzen das ganze Jahr rund um die Uhr laufen, kann das teurer sein als eigene Hardware.
:::

:::exam-lens CLF-C02 Domain 1 (clf-1.1) Prüfpunkte
- Ordnen Sie Geschäftshinweise direkt allen **sechs AWS-Vorteilen** zu: variable Kosten (CapEx -> OpEx), enorme Skaleneffekte, keine Kapazitätsschätzung, Geschwindigkeit und Agilität, kein Rechenzentrumsbetrieb und in Minuten global werden.
- Trennen Sie **Hochverfügbarkeit** (übersteht Ausfälle über mehrere AZs), **Elastizität** (automatisches Skalieren mit der Last), **Skalierbarkeit** (Fähigkeit zu wachsen) und **Agilität** (schnelles, günstiges Experimentieren).
- Merken Sie sich: Kundendaten verlassen die gewählte **AWS-Region** niemals automatisch.
:::
