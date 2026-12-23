---
id: clf-l-3.3
exam: clf-c02
lang: de
title: "Compute auf AWS: EC2, Container, Lambda, Auto Scaling und Load Balancer"
summary: "EC2-Instance-Familien, wann Container oder Serverless geeignet sind, wie Auto Scaling und Elastic Load Balancing zusammenwirken und welche einfacheren Plattformoptionen es gibt."
---

## Szenario

Ein Medienunternehmen betreibt drei Workloads auf veralteten Servern. Ein Web-Frontend verzeichnet jeden Tag zur Mittagszeit das Dreifache an Datenverkehr und fällt nachts auf nahezu null ab. Ein nächtlicher Video-Transcoding-Job benötigt rund zwei Stunden lang leistungsstarke CPUs. Ein kleines Stück Code passt die Größe jedes Bildes an, das Redakteure hochladen, einige hundert Mal am Tag. Die Server stehen zum Austausch an, und der Architekt erhält ein Ticket: „Wählen Sie die richtige AWS-Compute-Option für jeden Workload und sorgen Sie dafür, dass das Web-Frontend einen Serverausfall übersteht, ohne dass jemand benachrichtigt werden muss.“

## Was Sie wissen müssen

### Amazon EC2

**Amazon Elastic Compute Cloud (Amazon EC2)** stellt virtuelle Server bereit, die als **Instances** bezeichnet werden. Sie wählen ein **Amazon Machine Image (AMI)** mit dem Betriebssystem, einen **Instance-Typ** mit CPU und Arbeitsspeicher, Speicher, ein Netzwerk und eine Security Group. Sie verwalten das Betriebssystem und alles darauf. EC2 eignet sich für Workloads, die volle Kontrolle, ein bestimmtes Betriebssystem oder Software erfordern, die einen Server voraussetzt.

### Instance-Familien

Instance-Typen sind nach ihren Stärken in Familien gruppiert.

| Familie | Stärke | Typische Workloads |
|---|---|---|
| **General purpose** | Ausgewogenes Verhältnis von CPU, Arbeitsspeicher und Netzwerk | Webserver, kleine Datenbanken, Entwicklung |
| **Compute optimized** | Hohe CPU-Leistung | Batch-Verarbeitung, Video-Encoding, Spieleserver, wissenschaftliche Modellierung |
| **Memory optimized** | Großer Arbeitsspeicher für im Speicher gehaltene Datensätze | In-Memory-Datenbanken, Echtzeit-Big-Data-Analysen |
| **Storage optimized** | Hohe, schnelle lokale Datenträger-I/O | Data Warehouses, Protokollverarbeitung, große transaktionale Datenbanken |
| **Accelerated computing** | GPUs oder andere Hardwarebeschleuniger | Machine Learning, Grafik-Rendering, Videoverarbeitung |

Der Transcoding-Job passt zu einer Compute-optimized-Instance. Das Web-Frontend passt zu General purpose.

### Container

Ein Container verpackt eine Anwendung zusammen mit ihren Bibliotheken, sodass sie überall gleich läuft. AWS bietet dafür:

- **Amazon Elastic Container Service (Amazon ECS)**: der AWS-eigene Dienst zur Container-Orchestrierung.
- **Amazon Elastic Kubernetes Service (Amazon EKS)**: verwaltetes Kubernetes für Teams, die bereits Kubernetes nutzen oder dessen Ökosystem einsetzen möchten.
- **AWS Fargate**: eine Serverless-Compute-Engine für Container auf ECS und EKS. Sie definieren CPU und Arbeitsspeicher für jeden Task und verwalten die zugrunde liegenden EC2-Instances nicht.
- **Amazon Elastic Container Registry (Amazon ECR)**: speichert Container-Images.

Mit ECS oder EKS können Sie Container auf selbst verwalteten EC2-Instances betreiben oder auf Fargate, wobei AWS die Server verwaltet.

### Serverless Compute: AWS Lambda

**AWS Lambda** führt Ihren Code aus, ohne dass Sie Server bereitstellen oder verwalten müssen. Eine Funktion startet, wenn ein Ereignis eintrifft, etwa ein Datei-Upload in S3, ein API-Aufruf oder ein Zeitplan. Lambda skaliert, indem mehr Kopien parallel ausgeführt werden, und Sie zahlen für die Anzahl der Anfragen sowie die genutzte Rechenzeit. Bei bedarfsgesteuerten Lambda Event Functions beträgt die maximale Ausführungszeit 30 Minuten pro Aufruf. Bei Lambda Managed Instances sind für asynchrone Aufrufe und geeignete Event Source Mappings bis zu 90 Minuten möglich. Ausgenommen sind Mappings für Amazon MQ und Amazon DocumentDB. Für synchrone Aufrufe gelten maximal 30 Minuten. Der Code zur Bildgrößenanpassung ist ein klassischer Lambda-Anwendungsfall: Er läuft einige hundert Mal am Tag und wird in dieser On-Demand-Konfiguration nach Anfragen und Ausführungszeit abgerechnet.

### Vergleich der Compute-Optionen

| Option | Sie verwalten | Skalierung | Am besten geeignet für |
|---|---|---|---|
| **EC2** | Betriebssystem, Patches, Laufzeitumgebung, Anwendung | Auto Scaling Groups | Volle Kontrolle, lang laufende Server |
| **ECS oder EKS auf EC2** | Instances und Container | Cluster- und Service-Skalierung | Container mit Kontrolle über die Hosts |
| **Fargate** | Nur Container | Pro Task | Container ohne Serververwaltung |
| **Lambda** | Nur Code | Automatisch, pro Anfrage | Kurze, ereignisgesteuerte Aufgaben |

### Amazon EC2 Auto Scaling

Eine **Auto Scaling Group** hält eine festgelegte Anzahl fehlerfreier Instances am Laufen. Sie legen eine minimale, eine maximale und eine gewünschte Kapazität fest. Wenn eine Instance eine Zustandsprüfung nicht besteht, ersetzt die Gruppe sie. **Scaling Policies** fügen Instances hinzu oder entfernen sie wieder, etwa um die durchschnittliche CPU-Auslastung nahe 50 Prozent zu halten. Ein **Launch Template** gibt der Gruppe vor, welches AMI, welchen Instance-Typ und welche Security Group sie verwenden soll.

### Elastic Load Balancing

**Elastic Load Balancing (ELB)** verteilt eingehenden Datenverkehr auf fehlerfreie Ziele in mehreren Availability Zones.

| Load Balancer | Schicht | Verwendung |
|---|---|---|
| **Application Load Balancer** | HTTP und HTTPS (Layer 7) | Webanwendungen; Routing nach Pfad oder Hostname |
| **Network Load Balancer** | TCP und UDP (Layer 4) | Sehr hohe Leistung, statische IP-Adressen, Nicht-HTTP-Protokolle |
| **Gateway Load Balancer** | Netzwerkverkehr an Appliances | Firewalls und Inspektions-Tools von Drittanbietern |

Auto Scaling und ELB arbeiten als Paar zusammen: Die Gruppe fügt Instances hinzu und ersetzt ausgefallene, und der Load Balancer leitet Datenverkehr nur an die fehlerfreien weiter.

### Einfachere Plattformoptionen

- **AWS Elastic Beanstalk**: Sie laden Anwendungscode hoch, und der Dienst stellt Instances, Load Balancer und Auto Scaling für Sie bereit und verwaltet sie. Sie können die zugrunde liegenden Ressourcen weiterhin einsehen und ändern.
- **Amazon Lightsail**: einfache virtuelle Server mit einem festen monatlichen Paket für kleine Websites und einfache Anwendungen.
- **AWS Batch**: führt Batch-Computing-Jobs in jeder Größenordnung aus und verwaltet die Rechenleistung für Sie.

## So funktioniert es in der Praxis

Der Architekt erstellt den Compute-Plan.

```text
Workload            Wahl                                   Begründung
Web-Frontend        EC2 General purpose in einer Auto      Mittagsspitze, muss einen
                    Scaling Group, Min 2, Max 10,          Instance- oder AZ-Ausfall
                    hinter einem Application Load Balancer überstehen
Video-Transcoding   EC2 Compute optimized, per Zeitplan    Zwei Stunden hohe CPU-Last pro Nacht
                    gestartet, nach dem Job beendet
Bildskalierung      AWS Lambda ausgelöst durch S3-Upload   Kurz, ereignisgesteuert, meiste Zeit inaktiv
```

### Aufbau der Web-Ebene

1. Erstellen Sie ein Launch Template mit dem Web-AMI, einem General-purpose-Instance-Typ und der Web-Security-Group.
2. Erstellen Sie eine Auto Scaling Group über zwei Availability Zones mit Minimum 2, gewünschter Kapazität 2 und Maximum 10.
3. Fügen Sie eine Target Tracking Policy hinzu: durchschnittliche CPU-Auslastung bei 50 Prozent halten.
4. Erstellen Sie einen Application Load Balancer in Public Subnets und verknüpfen Sie die Target Group der Gruppe.

```text
aws autoscaling create-auto-scaling-group --auto-scaling-group-name web-asg --launch-template LaunchTemplateName=web-lt --min-size 2 --max-size 10 --desired-capacity 2 --vpc-zone-identifier "subnet-0aa1,subnet-0bb2" --target-group-arns arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/web-tg/0123456789abcdef
```

Zur Mittagszeit steigt die CPU-Auslastung, die Richtlinie fügt Instances hinzu, und der Load Balancer sendet Datenverkehr an jede neue Instance, sobald sie die Zustandsprüfungen besteht. Nachts schrumpft die Gruppe wieder auf zwei Instances. Fällt eine Instance aus, ersetzt die Gruppe sie, und niemand wird alarmiert.

### Die Bildfunktion

Die Lambda-Funktion ist über eine S3-Ereignisbenachrichtigung mit dem Upload-Bucket verbunden. Jeder Upload führt die Funktion einmal aus. Es gibt keinen Server zu patchen, und die monatlichen Kosten beschränken sich auf einige hundert kurze Aufrufe.

## Häufige Fehler

- **Kurzen, ereignisgesteuerten Code auf einer dauerhaft laufenden EC2-Instance ausführen.** AWS verwaltet die Server. Für aktivierte Provisioned Concurrency fallen separate Kosten an.
- **Eine zweistündige Videotranscodierung in einen einzigen Aufruf packen.** Nutzen Sie EC2, Fargate, AWS Batch oder teilen Sie die Arbeit auf.
- **Auto Scaling mit Load Balancing verwechseln.** Auto Scaling ändert die Anzahl der Instances. ELB verteilt den Datenverkehr auf sie.
- **Fargate für einen eigenen Container-Orchestrator halten.** Fargate ist die Serverless-Compute-Engine für ECS und EKS.
- **Alle Instances in einer einzigen Availability Zone platzieren.** Verteilen Sie die Auto Scaling Group für hohe Verfügbarkeit auf mindestens zwei AZs.

## Prüfungsschwerpunkt

- Einen Workload einer passenden EC2-Instance-Familie zuordnen.
- Zwischen EC2, Containern auf ECS oder EKS, Fargate und Lambda für eine beschriebene Anforderung wählen.
- Erklären, wie Auto Scaling Groups Elastizität bieten und ausgefallene Instances ersetzen.
- Beschreiben, was Elastic Load Balancing leistet und wann ein Application Load Balancer oder Network Load Balancer eingesetzt wird.
- Elastic Beanstalk und Lightsail als einfachere Möglichkeiten zum Ausführen von Anwendungen erkennen.

## Zusammenfassung

- EC2 bietet virtuelle Server in Familien: General purpose, Compute, Memory, Storage und Accelerated.
- ECS und EKS betreiben Container; Fargate führt sie ohne Serververwaltung aus.
- Lambda führt ereignisgesteuerten Code aus. Prüfen Sie die Zeitgrenze für die verwendete Aufrufart.
- Auto Scaling passt die Instance-Anzahl an und ersetzt fehlerhafte Instances; ELB verteilt Datenverkehr auf fehlerfreie Ziele.
- Elastic Beanstalk und Lightsail vereinfachen den Betrieb einer Anwendung, wenn keine volle Kontrolle erforderlich ist.
