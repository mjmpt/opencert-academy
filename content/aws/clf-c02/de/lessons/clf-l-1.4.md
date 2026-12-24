---
id: clf-l-1.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.4]
lang: de
title: "Cloud-Ökonomie: fixe vs. variable Kosten, Lizenzierung und Right-Sizing"
summary: "Was sich im Budget nach dem Wechsel zu AWS ändert, welche Kosten wegfallen, wie Lizenzentscheidungen die Rechnung beeinflussen und warum Right-Sizing, Automatisierung und verwaltete Dienste Geld sparen."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/how-aws-pricing-works/key-principles.html
    title: "Key principles (How AWS Pricing Works whitepaper)"
    checked: 2026-11-24
    expect: ["three fundamental drivers of cost with aws: compute, storage, and outbound data transfer"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/six-advantages-of-cloud-computing.html
    title: "Six advantages of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["Trade fixed expense for variable expense"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-purchasing-options.html
    title: "Amazon EC2 billing and purchasing options (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Dedicated Hosts"]
  - url: https://docs.aws.amazon.com/pricing-calculator/latest/userguide/what-is-pricing-calculator.html
    title: "What is AWS Pricing Calculator? (AWS Pricing Calculator User Guide)"
    checked: 2026-12-24
    expect: ["cost estimates"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/dedicated-hosts-overview.html
    title: "Amazon EC2 Dedicated Hosts and license eligibility (AWS documentation)"
    checked: 2026-12-24
    expect: ["per-socket, per-core, or per-VM", "subject to your license terms"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Fünfjahres-TCO-Herausforderung durch den CFO
Ein Fertigungsunternehmen legt ein fünfjähriges Hardware-Budget für den eigenen Betrieb neben eine Schätzung aus dem AWS Pricing Calculator. Der CFO vermutet versteckte Posten in der Cloud-Schätzung und fragt, ob bestehende Datenbanklizenzen pro Kern zu AWS umziehen können. Eine belastbare Finanzantwort erfordert einen vollständigen Vergleich der **Total Cost of Ownership (TCO)**, das Verständnis der **drei zentralen Kostentreiber von AWS**, die Wahl zwischen **BYOL** und **License Included** sowie **Right-Sizing** und **Automatisierung**.
:::

## Die drei grundlegenden Kostentreiber von AWS und TCO

Laut dem Whitepaper *How AWS Pricing Works* bestimmen **drei grundlegende Kostentreiber in AWS** fast jede Rechnung: **Rechenleistung (Compute)**, **Speicher (Storage)** und **ausgehende Datenübertragung** (eingehende Datenübertragung aus dem Internet ist in der Regel kostenlos).

Wenn Sie den eigenen Betrieb (**fix / CapEx**) mit AWS (**variabel / OpEx**) vergleichen, stellen Sie die vollständige **Total Cost of Ownership (TCO)** gegenüber, statt eine reine Serverrechnung mit einer vollständigen Cloud-Rechnung zu vergleichen:

| Kostenbestandteil | On-Premises (oft außerhalb des Hardware-Angebots versteckt) | Auf AWS |
|---|---|---|
| **Server und Speicher-Arrays** | Vorab-CapEx-Kauf plus 4-Jahres-Erneuerungszyklen | In nutzungsabhängigen Compute- und Speicherpreisen enthalten |
| **Strom, Kühlung, Rackfläche, physische Sicherheit** | Laufende Energiekosten, Colocation-Miete, Zugangskontrollen | Im Preis der AWS-Infrastruktur enthalten |
| **Hardwarewartung und Personalaufwand** | Wartungsverträge und Teamzeit für physische Geräte | AWS betreibt seine physische Infrastruktur. Der Kunde verantwortet weiterhin den Workload-Betrieb und Support. |
| **OS-/DB-Patching und Backups** | Abhängig von internem Betrieb und Supportverträgen | Auf EC2 verwaltet der Kunde das Gastbetriebssystem. Bei verwalteten Diensten hängt die Grenze vom Produkt ab. Bei einer RDS-Datenbank wählen Sie weiterhin Backup-Aufbewahrung und testen Restores. |
| **Ausgehende Datenübertragung** | Abhängig vom Carrier und Konnektivitätsvertrag | Internet-Egress oder regionsübergreifender Verkehr können je nach Dienst, Pfad und Freikontingent Kosten verursachen. |

## Lizenzstrategien: BYOL vs. License Included und Dedicated Hosts

| Lizenzoption | Funktionsweise | Wann wählen |
|---|---|---|
| **Bring Your Own License (BYOL)** | Berechtigte bestehende Softwarelizenzen in AWS weiterverwenden; **Amazon EC2 Dedicated Hosts** stellen physische Sockel und Kerne für entsprechende Lizenzbedingungen bereit | Bestehende Unternehmenslizenzen mit Cloud-Mobilität oder Dedicated-Host-Klauseln |
| **License Included** | Eine berechtigte Softwarelizenz (wie Windows Server auf bestimmten EC2-AMIs) ist im Dienstpreis enthalten. | Nutzen Sie die enthaltene Lizenz, wenn sie zum Workload passt. Prüfen Sie Abrechnungseinheiten und separat lizenzierte Produkte. |

## Drei betriebliche Hebel für schlanke Cloud-Rechnungen

1. **Right-Sizing**: Messen Sie echte CPU- und Speicherauslastung, statt überdimensionierte lokale Server 1:1 zu kopieren. Nutzen Sie Empfehlungen von **AWS Compute Optimizer** und **AWS Cost Explorer**, um unterausgelastete Instanzen sauber zu verkleinern.
2. **Zeitplanung und Automatisierung**: Stoppen Sie Nicht-Produktions-Instanzen (Dev/Test) automatisch nachts und am Wochenende (was die Laufzeit etwa halbiert) und entfernen Sie temporäre Projektumgebungen mit **AWS CloudFormation** vollständig, bis sie wieder gebraucht werden.
3. **Verwaltete und serverlose Dienste**: Vergleichen Sie sowohl die AWS-Rechnung als auch den eigenen Arbeitsaufwand. Amazon RDS kann Datenbankadministration verringern, während AWS Fargate und AWS Lambda in ihren verwalteten Ausführungsumgebungen keine eigenen Gast-Hosts erfordern. Das Team muss dennoch Wiederherstellung prüfen und beibehaltene Ressourcen berücksichtigen.

```text
5-Jahres-TCO-Zusammenfassung des Herstellers (Planungseinheiten):
- On-Premises gesamt (Hardware + Speicher + Strom/Fläche + Verträge + Hardware-Personal): 1.200
- AWS nach Right-Sizing gesamt (Basis-Compute + nachts gestopptes Dev + Speicher + Egress + RDS): 850
- Kernmaßnahmen: 4-Wochen-Auslastungsprofil, BYOL vs. RDS License Included prüfen, monatliches Compute-Optimizer-Review
```

## Eine Kalkulationsschätzung aus expliziten Annahmen aufbauen

Der CFO muss die Schätzung nachvollziehen können, statt nur eine einzelne Monatssumme zu akzeptieren. Die folgenden Übungssätze sind fiktive Planungswerte für diese Lektion. Sie sind keine AWS-Listenpreise, Angebote oder aktuellen Regionstarife. Eine echte Schätzung sollte im AWS Pricing Calculator die gewählte Region, das Betriebssystem, die Instanzfamilie, die Speicherkonfiguration, Übertragungsziele, den Supportplan und eventuelle Rabatte berücksichtigen.

Angenommen, eine Webschicht betreibt zwei Basisinstanzen 730 Stunden pro Monat und fügt für geplante Spitzen 90 Stunden lang sechs weitere Instanzen hinzu. Für diese Übung gilt ein illustrativer Satz von 0,10 Planungsdollar pro Instanzstunde. Compute beträgt dann (2 × 730 + 6 × 90) × 0,10 = 200 Planungsdollar. Lässt das Team irrtümlich alle acht Instanzen den ganzen Monat laufen, ergibt derselbe fiktive Satz 8 × 730 × 0,10 = 584 Planungsdollar. Die Differenz beträgt 384 Planungsdollar in dieser vereinfachten Compute-Zeile. Sie zeigt, warum Elastizität und Zeitplanung Kosten beeinflussen, lässt aber Instanzfamilien, Betriebssysteme, EBS, Load Balancing, Anfragen, Steuern und Rabatte außen vor.

Addieren Sie nun 2.000 GB-Monate Speicher zu fiktiven 0,02 Planungsdollar pro GB-Monat, also 40 Planungsdollar. Addieren Sie 500 GB ausgehende Datenübertragung zu fiktiven 0,05 Planungsdollar pro GB, also 25 Planungsdollar. Die einfache Zwischensumme beträgt 265 Planungsdollar. Das ist keine vollständige AWS-Rechnung. Das Team muss Datenbankstunden und -speicher, Snapshots, Monitoring, Support und sonstige Nutzung ergänzen. Eingehende Übertragung wird meist nicht berechnet, aber Ziel und Dienst sollten im Calculator geprüft statt pauschal vorausgesetzt werden. Machen Sie jede Annahme sichtbar, damit die Finanzabteilung Mengen getrennt von Preisen hinterfragen kann.

Für einen Fünfjahresvergleich dürfen Sie keinen einzelnen ruhigen Monat mit 60 multiplizieren und das Ergebnis TCO nennen. Modellieren Sie Wachstum, saisonale Spitzen, Zeitpläne außerhalb der Produktion, Datenaufbewahrung und ausgehenden Verkehr. Vergleichen Sie gleichwertige Geschäftskapazität und Verfügbarkeit. On-Premises-Kosten sollten Erneuerungszyklen, Strom, Fläche, Support und Personalstunden enthalten. AWS-Kosten sollten Dienste und verbleibende Betriebsarbeit beim Kunden abbilden. Wenn eine Datenbanklizenz weiterverwendet werden kann, prüfen Sie Anbieterbedingungen und AWS-Host-Anforderungen, bevor Sie Lizenzkosten abziehen. Eine Tabellenkalkulation kann Annahmen festhalten, aber der AWS Pricing Calculator erstellt eine dienstbezogene Schätzung und legt alle Eingaben zur Prüfung offen.

## Kaufverpflichtungen für Rechenleistung am Workload-Risiko ausrichten

Kaufoptionen verändern die Bepreisung berechtigter Compute-Nutzung; sie machen eine Anwendung allein nicht zuverlässiger. On-Demand ist ein sinnvoller Startpunkt, wenn Nutzung unsicher, kurzlebig oder noch im Aufbau ist. Sobald Cost Explorer eine stabile stündliche Nutzung zeigt und die Organisation eine Bindung von einem oder drei Jahren eingehen kann, kommt ein Savings Plan infrage. Ein Compute Savings Plan bietet Flexibilität über berechtigte Compute-Nutzung hinweg, während ein EC2 Instance Savings Plan an eine Instanzfamilie und eine Region gebunden ist. Eine Reserved Instance bindet an eine konsistente EC2-Konfiguration und Laufzeit. Vergleichen Sie Laufzeiten und erwartete Auslastung vor der Entscheidung; kaufen Sie keine Verpflichtung allein wegen eines angezeigten Maximalrabatts.

Spot-Kapazität ist nur geeignet, wenn die Aufgabe Unterbrechungen verkraftet. Ein Render-Batch oder eine wiederholbare Datentransformation kann Fortschritt in Checkpoints sichern, offene Aufgaben neu einreihen und mehrere Kapazitätsoptionen nutzen. Die Checkout-Datenbank einer Praxis oder eine synchrone Kundensitzung darf sich nicht allein auf Spot-Kapazität verlassen. Im Entscheidungsdatensatz sollte stehen, wie ein Worker nach einer Unterbrechung fortsetzt und wie lange eine Warteschlange warten darf. Wenn der Batch seinen Termin nach Wiederholungsversuchen nicht mehr einhält, braucht er einen anderen Kapazitätsplan.

Für den Hersteller belassen Sie die stetige Datenbank und die Basis-Webnachfrage in der Schätzung und vergleichen dann On-Demand mit Verpflichtungsoptionen auf Basis der gemessenen Stundenuntergrenze. Halten Sie die saisonale Aufstockung um sechs Instanzen getrennt, damit sie nicht als ganzjährige Garantienutzung zählt. Falls diese Zusatzkapazität nur für einen unterbrechbaren Hintergrundjob dient, modellieren Sie sie separat als Spot-Kandidat mit Rückfallplan. Aktualisieren Sie die Schätzung bei Änderungen von Instanzfamilie, Region, Lizenzmodell oder Zeitplan. Das hilfreiche Ergebnis ist nicht die kleinste Zahl auf dem Papier, sondern eine belastbare Schätzung, deren Risiken und Annahmen zum tatsächlichen Betrieb passen.

:::predict Prüfen Sie vor dem Aufdecken: Ein Unternehmen besitzt ältere Datenbanklizenzen, die strikt an **physische Server-Sockel und Kerne** gebunden sind. Mit welcher Kaufoption von Amazon EC2 kann es **Bring Your Own License (BYOL)** auf AWS rechtmäßig nutzen?
**Amazon EC2 Dedicated Hosts.** Ein Host gibt Ihrem Konto die ausschließliche Nutzung eines physischen Servers sowie Sichtbarkeit von Sockeln und Kernen. Das kann eine technische Voraussetzung für servergebundenes BYOL erfüllen. Lassen Sie den Lizenzverantwortlichen bestätigen, dass die konkreten Lizenzbedingungen den geplanten Einsatz erlauben.
:::

:::warning Fallstricke der Cloud-Ökonomie
- **Lokale Servergrößen 1:1 kopieren**: Physische Server sind für mehrjährige Spitzen dimensioniert; messen Sie zuerst die echte Last und führen Sie Right-Sizing durch.
- **Ausgehende Datenübertragung vergessen**: Große CAD-Dateien oder Videos ins Internet zu senden ist einer der drei zentralen AWS-Kostentreiber.
- **Hardware-Personalzeit in der TCO ignorieren**: Zwei Ingenieure, die jeweils die halbe Woche Hardware pflegen, entsprechen einer vollen verdeckten Stelle in der On-Premises-Basis.
:::

:::exam-lens CLF-C02 Domain 1 (clf-1.4) Prüfpunkte
- Merken Sie sich die **drei grundlegenden AWS-Kostentreiber**: **Rechenleistung (Compute)**, **Speicher (Storage)** und **ausgehende Datenübertragung** (eingehend ist in der Regel kostenlos).
- Rechnen Sie die vollständige **TCO** (Strom, Kühlung, Fläche, Wartungsverträge, Hardware-Personalstunden), wenn Sie lokales CapEx mit AWS-OpEx vergleichen.
- Ordnen Sie **BYOL** bei physischen Sockel-/Kernlizenzen direkt **Amazon EC2 Dedicated Hosts** zu und grenzen Sie es von **License Included** ab.
- Erkennen Sie **AWS Compute Optimizer**, **Right-Sizing**, nächtliches Abschalten, **CloudFormation**-Abbau und verwaltete Dienste als zentrale Hebel für Kosteneffizienz.
:::
