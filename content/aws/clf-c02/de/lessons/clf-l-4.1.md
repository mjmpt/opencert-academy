---
id: clf-l-4.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.1]
lang: de
title: "AWS-Compute-Preise: Verpflichtungen, Unterbrechung, Kapazität und Lizenzierung"
summary: "Wählen Sie ein Kaufmodell anhand von Workload-Stabilität, Unterbrechungstoleranz, Kapazitätsbedarf und Lizenzanforderungen und prüfen Sie die Verpflichtung gegen die reale Nutzung."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-purchasing-options.html
    title: "Amazon EC2 billing and purchasing options (AWS documentation)"
    checked: 2026-12-24
    expect: ["On-Demand Instances", "Spot Instances", "Dedicated Hosts", "Reserved Instances", "Savings Plans", "Capacity Reservations"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/what-is-savings-plans.html
    title: "What are Savings Plans? (AWS documentation)"
    checked: 2026-12-24
    expect: ["one or three year period", "All upfront", "Partial upfront", "No upfront"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/concepts-reserved-instances-application.html
    title: "How billing works with Reserved Instances (AWS documentation)"
    checked: 2026-12-24
    expect: ["pay for the entire term", "upfront, partially upfront, or monthly"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["capacity reservations", "pricing models"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/spot-instance-termination-notices.html
    title: "EC2 Spot Instance interruption notices (AWS documentation)"
    checked: 2026-12-24
    expect: ["two-minute warning", "hibernation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Compute-Verlängerung bei einem Videoanalytik-Anbieter
Ein kleines Videoanalytik-Unternehmen prüft vor der jährlichen Budgetverlängerung vier Rechenkosten: Die Kunden-API läuft rund um die Uhr, die nächtliche Kodierwarteschlange kann an Checkpoints pausieren und fortsetzen, eine Datenbanklizenz ist an physische Sockel gebunden und eine Kundendemo ist in einer konkreten Availability Zone geplant. Die Finanzabteilung wünscht geringere Kosten, aber die Plattformleitung muss belegen, dass die API verfügbar bleibt und der Batch-Job Unterbrechungen toleriert. Die Entscheidung beginnt bei Workload-Belegen, nicht beim höchsten beworbenen Rabatt.
:::

## Kaufoptionen den Workload-Belegen zuordnen

| Option | Verpflichtung und Abrechnungsprinzip | Gutes Einsatzfeld | Zu sammelnde Belege vor der Wahl |
|---|---|---|---|
| **On-Demand Instances** | Keine langfristige Bindung. Abrechnung nach tatsächlicher Nutzung gemäß Dienstregeln. | Neue Workloads, kurze Tests und schwankende Spitzen. | Kurze Basislinie ist unbekannt oder zu wechselhaft für eine Verpflichtung. |
| **Compute Savings Plans** | Verpflichtung auf konstante Stundenausgaben für ein oder drei Jahre. | Stabile Compute-Basis, die zwischen EC2, AWS Fargate und AWS Lambda wechseln darf. | Cost-Explorer-Empfehlungen und konservative Stundenbasis über alle beteiligten Dienste. |
| **EC2 Instance Savings Plans** | Stundenbetrag für eine EC2-Instanzfamilie in einer Region für ein oder drei Jahre. | Vorhersagbare EC2-Familie und Region mit Flexibilität bei Größe, Betriebssystem oder Tenanz. | Stabile Familie und Region mit gemessener Nutzung über der geplanten Verpflichtung. |
| **Reserved Instances** | Bindung an eine passende Konfiguration für ein oder drei Jahre gegen Rabatt. | Bekannte EC2-Konfiguration oder unterstützte Datenbank- und Cache-Dienste mit Reservierungen. | Passende Attribute, Laufzeit, Zahlungsoption und erwartete Nutzung über die gesamte Dauer. |
| **Spot Instances** | Nutzt freie EC2-Kapazität mit variablem Rabatt. AWS kann die Instanz unterbrechen. | Checkpoint-fähige Batch-Arbeit, Builds oder andere unterbrechungstolerante Aufgaben. | Der Job kann Checkpoints speichern, sicher neu starten und mehrere Kapazitätsoptionen nutzen. |
| **Dedicated Hosts** | Zahlung für einen dedizierten physischen Host mit Sichtbarkeit von Host und Sockeln. | Servergebundene Lizenzen pro Sockel, Kern oder VM sowie Isolationsvorgaben. | Lizenzbedingungen, Auslastungsplan des Hosts und Freigabe der größeren Einheit. |
| **Dedicated Instances** | Betrieb auf Single-Tenant-Hardware. | Workloads mit Bedarf an dedizierter Hardware ohne Host-Steuerung. | Eine Richtlinie, die Dedicated Instances ausdrücklich akzeptiert. |
| **On-Demand Capacity Reservations** | Reserviert EC2-Kapazität in einer genannten AZ zu On-Demand-Tarifen. | Ein bekanntes Ereignis, das passende Instanzen in einer bestimmten AZ starten muss. | Instanzattribute, AZ, Zeitfenster und Löschplan nach dem Ereignis. |

Ein Rabatt und eine Kapazitätsgarantie lösen unterschiedliche Probleme. Ein Savings Plan oder eine Reserved Instance senkt die Rechnung für passende berechtigte Nutzung. Eine On-Demand Capacity Reservation wird zu On-Demand-Sätzen abgerechnet und reserviert Kapazität in einer Availability Zone, ohne selbst einen Rabatt zu bieten. Ein Workload kann gleichzeitig einen Savings Plan nutzen und auf einer Kapazitätsreservierung laufen, es bleiben jedoch zwei getrennte Entscheidungen.

## Eine Verpflichtung schätzen, ohne Restkosten zu verbergen

Die letzten 90 Tage der API zeigen werktags ein Minimum nahe 7 USD pro Stunde und eine anhaltende Geschäftszeiten-Spitze nahe 13 USD. Während des Weihnachtsgeschäfts erreicht der Verbrauch kurzzeitig 19 USD. Ein vorgeschlagener Compute Savings Plan über 12 USD pro Stunde könnte einen stabilen Anteil berechtigter Nutzung inklusive eines künftigen Wechsels zu Fargate oder Lambda abdecken. Das bedeutet jedoch nicht, dass jeder Dollar der 12-USD-Verpflichtung jede Stunde ausgenutzt wird. Fällt die berechtigte Nutzung unter die Verpflichtung, wird der ungenutzte Teil nicht als Guthaben auf spätere Stunden übertragen. Steigt die Nutzung darüber, wird der zusätzliche berechtigte Verbrauch zum regulären Tarif abgerechnet.

Eine belastbare Prüfung umfasst mindestens einen vollständigen Betriebszyklus. Markieren Sie wöchentliche und saisonale Spitzen, trennen Sie temporäre Testressourcen ab und scheiden Sie Compute sauber von Speicher, Netzwerk, Lizenzen und Supportkosten. Vergleichen Sie die Stundenverpflichtung sowohl mit einer gewöhnlichen ruhigen Woche als auch mit einer stark ausgelasteten Woche. Ist eine Migration auf einen neuen Dienst wahrscheinlich, bietet ein Compute Savings Plan in der Regel eine breitere Abdeckung über EC2, Fargate und Lambda als ein EC2 Instance Savings Plan. Bleibt die Flotte voraussichtlich in einer festen EC2-Familie und Region, kann der engere EC2 Instance Plan geprüft werden. In beiden Fällen ist ein Plan eine finanzielle Verpflichtung und keine Anweisung, die Ressourcen startet oder laufend hält.

Bestätigen Sie bei Reserved Instances, dass der laufende Workload exakt zu den Reservierungsattributen passt und dass die Organisation den Rabatt voraussichtlich über die gesamte Laufzeit nutzen wird. AWS berechnet die vereinbarte Laufzeit auch dann, wenn eine passende Instanz gestoppt oder nicht vorhanden ist. Eine Reservierung ist kein Schalter, der eine Instanz nach Ablauf automatisch abschaltet; läuft sie ab, arbeitet die Instanz anschließend zum regulären Tarif weiter, bis ein Operator sie ändert oder stoppt. Ein Verlängerungsticket dokumentiert deshalb Ablaufdatum, Verantwortlichen, Ersatzentscheidung und die herangezogenen Cost-Explorer-Belege.

Savings Plans bieten die Zahlungsarten **All Upfront**, **Partial Upfront** und **No Upfront**. Diese legen fest, wann die Verpflichtung bezahlt wird, nicht ob die Stundenverpflichtung optional ist. Bei Reserved Instances hängen die Zahlungsarten vom Angebot ab und können Vorauszahlung oder monatliche Abrechnung umfassen. Vergleichen Sie die Gesamtverpflichtung über die Laufzeit und den Zahlungszeitpunkt, statt „No Upfront“ mit „keine Bindung“ zu verwechseln. Der tatsächliche Rabatt hängt von berechtigter Nutzung, gewähltem Plantyp und Zahlungsart ab. Kopieren Sie keine öffentlichen Maximalrabatte in einen Business Case, ohne den aktuellen Preis für den konkreten Workload zu prüfen.

## Spot als Unterbrechungsrichtlinie behandeln

Die Kodierwarteschlange speichert nach jedem kurzen Segment einen Checkpoint und hält ihr Eingabemanifest außerhalb des Workers. Vor dem Einsatz von Spot prüft der Verantwortliche, ob ein Worker mitten im Segment stoppen, ohne Beschädigung abgeschlossener Ausgaben neu starten und die doppelte Verarbeitung desselben Kundenelements vermeiden kann. Ein Job, der keine Unterbrechung toleriert, gehört nicht auf Spot, nur weil der Preis attraktiv ist. Für eine gemischte Flotte kann das Team kapazitätsoptimierte oder diversifizierte Platzierungsoptionen über einen geeigneten Orchestrierungsdienst nutzen; die Grundentscheidung für Cloud Practitioner bleibt gleich: Verwenden Sie Spot nur bei unterbrechungstoleranten Anwendungen.

Ein risikoarmer Pilot misst über eine Woche abgeschlossene Segmente, Wiederholungsversuche und Wiederanlaufzeit. Erzeugt eine simulierte Unterbrechung fehlende Ausgaben oder doppelte abrechenbare Aufgaben, muss das Checkpoint-Design vor dem größeren Rollout nachgebessert werden. Ein erfolgreicher Pilot zeigt, dass die Warteschlange wieder den erwarteten Elementzähler erreicht und alle fertigen Objekte genau eine geprüfte Prüfsumme besitzen. Der Betriebsverantwortliche richtet zudem einen Unterbrechungsalarm und einen Rückfallpfad für terminkritische Läufe ein.

## Dedizierte Tenanz von Lizenzkontrolle trennen

Der Datenbankanbieter lizenziert die Software nach physischem Sockel. Dedicated Hosts legen Host-Platzierung sowie Sockel- und Kerninformationen offen und können berechtigte servergebundene Lizenzen unterstützen. Das Lizenzteam muss die Vertragsbedingungen und die AWS-License-Manager-Konfiguration vor dem Kauf bestätigen. Dedicated Instances liefern Single-Tenant-Hardware, bieten jedoch nicht dieselbe physische Host- und Sockelkontrolle, die dieser Fall verlangt. Eine falsche Modellwahl kann vermeintliche Compute-Einsparungen zunichtemachen, weil die Lizenz weiter berechnet wird oder Lizenzbedingungen verletzt werden.

Für die jährliche Demo benötigt der Release-Koordinator zwei Tage lang zwanzig passende Instanzen in `eu-west-1a`. Er nutzt eine On-Demand Capacity Reservation nur für die benötigte Form und das Zeitfenster, prüft Status und Attribute vor dem Ereignis und löscht die Reservierung danach. Die Reservierung garantiert weder, dass die Anwendung gesund ist, noch dass Quoten verfügbar sind. Der Abnahmedatensatz umfasst AZ, Instanztyp, Zieldatum, Starttest und Löschbestätigung. Ungenutzte Kapazitätsreservierungen können weiter Kosten verursachen und sind kein kostenloser Bereitschaftspool.

Spot-Unterbrechungsbenachrichtigungen erfolgen nach bestem Aufwand. Stop- und Terminate-Hinweise geben üblicherweise zwei Minuten Vorlauf, während Hibernation sofort bei Bekanntgabe startet. Speichern Sie daher während des gesamten Jobs Checkpoints, damit er selbst bei knapper Warnzeit wieder aufgenommen werden kann.

:::predict Ein Finanzleiter schlägt 40 % Rabatt für eine On-Demand Capacity Reservation über zwanzig Instanzen vor und fragt, ob Dedicated Instances eine Datenbanklizenz pro Sockel erfüllen. Was sollte die Plattformleitung korrigieren?
Eine On-Demand Capacity Reservation reserviert passende Kapazität in einer bestimmten AZ zu On-Demand-Tarifen; sie ist selbst kein Rabatt. Ein Savings Plan kann berechtigte Compute-Kosten separat senken. Dedicated Hosts sind für servergebundene Lizenzen pro Sockel oder Kern zu prüfen, weil sie physische Host-Sichtbarkeit bieten. Dedicated Instances liefern Single-Tenant-Hardware ohne diese Host-Kontrolle.
:::

## Eine Kaufänderung mit wenigen klaren Belegen validieren

Fügen Sie für die API Nutzungsdiagramm, Savings-Plan-Typ, Stundenbetrag, Laufzeit, Zahlungsart und eine Prognose der Restkosten bei. Legen Sie für den Batch den Checkpoint- und Unterbrechungstest bei, für die Datenbank die Lizenzfreigabe samt Host-Schätzung und für die Demo den AZ-Kapazitätstest mit Löschverantwortlichem. So kann die Finanzabteilung Einsparungen und Bindungen prüfen, während der Betrieb die Nutzbarkeit absichert.

Lehnen Sie einen Vorschlag ab, wenn er eine Reservierung als Rabatt rechnet, eine Stundenverpflichtung als Monatsdeckel missversteht, die Laufzeit ignoriert oder einen nicht checkpoint-fähigen Job auf Spot plant. Halten Sie unsichere Workloads auf On-Demand, bis belastbare Messdaten vorliegen. Listen Sie im Änderungsprotokoll auch nicht abgedeckte Kosten wie EBS-Volumes, Datenübertragung, Softwarelizenzen und Support.

:::warning Verpflichtungen deckeln keine Rechnung
Savings Plans und Reserved Instances begrenzen die gesamte AWS-Rechnung nicht. Sie gewähren Abrechnungsvorteile nach ihren Regeln, während Mehrverbrauch und nicht abgedeckte Dienste weiter Kosten verursachen. Eine On-Demand Capacity Reservation kann unabhängig von der Nutzung abgerechnet werden. Prüfen Sie sowohl Nutzungs- als auch Verpflichtungsberichte.
:::

:::exam-lens CLF-C02 Lernziel clf-4.1: Preismodelle vergleichen
Achten Sie im Szenario auf vier Signale: **Stabilität** weist auf eine Verpflichtung hin; **Unterbrechbarkeit** auf Spot; **garantierte Kapazität in einer AZ** auf eine Capacity Reservation; und **servergebundene Lizenzen oder Host-Sichtbarkeit** auf Dedicated Hosts. On-Demand bleibt ohne Laufzeit flexibel. Savings Plans binden stündliche Nutzung für ein oder drei Jahre; Compute Savings Plans umfassen EC2, Fargate und Lambda, EC2 Instance Savings Plans gelten für eine Familie und Region. Reserved Instances binden an eine Konfiguration. Die Zahlungsart ändert nur den Zahlungszeitpunkt.
:::
