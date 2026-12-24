---
id: clf-l-3.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.3]
lang: de
title: "Compute auf AWS: EC2, Container, Lambda, Auto Scaling und Load Balancer"
summary: "EC2-Instanzfamilien, wann Container oder Serverless passen, wie Auto Scaling und Elastic Load Balancing zusammenarbeiten und welche einfacheren Plattformoptionen es gibt."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/ec2/latest/instancetypes/instance-types.html
    title: "Amazon EC2 instance types (AWS documentation)"
    checked: 2026-11-24
    expect: ["General purpose", "Compute optimized", "Memory optimized", "Storage optimized", "Accelerated computing"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/welcome.html
    title: "What is AWS Lambda? (AWS documentation)"
    checked: 2026-11-24
    expect: ["without provisioning or managing servers"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-timeout.html
    title: "Configure Lambda Event Function timeout (AWS documentation)"
    checked: 2026-12-23
    expect: ["1,800 seconds (30 minutes)", "5,400 seconds (90 minutes)"]
  - url: https://aws.amazon.com/lambda/pricing/
    title: "AWS Lambda pricing (AWS documentation)"
    checked: 2026-12-23
    expect: ["Provisioned Concurrency Pricing"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/with-s3.html
    title: "Process Amazon S3 event notifications with Lambda (AWS documentation)"
    checked: 2026-12-23
    expect: ["Amazon S3 invokes your function asynchronously"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS (AWS documentation)"
    checked: 2026-11-24
    expect: ["Fargate"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/what-is-amazon-ec2-auto-scaling.html
    title: "What is Amazon EC2 Auto Scaling? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Auto Scaling group"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/what-is-load-balancing.html
    title: "What is Elastic Load Balancing? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Application Load Balancer", "Network Load Balancer"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html
    title: "Health checks for Application Load Balancer target groups (AWS documentation)"
    checked: 2026-12-23
    expect: ["fails open"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/autoscaling/describe-auto-scaling-groups.html
    title: "Inspect an Auto Scaling group (AWS CLI v2)"
    checked: 2026-12-24
    expect: ["--auto-scaling-group-names", "LifecycleState", "DesiredCapacity"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html
    title: "Inspect Application Load Balancer target health (AWS CLI v2)"
    checked: 2026-12-24
    expect: ["--target-group-arn", "Target.ResponseCodeMismatch"]
  - url: https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/Welcome.html
    title: "What is AWS Elastic Beanstalk? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Elastic Beanstalk"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/autoscaling-load-balancer.html
    title: "Use Elastic Load Balancing with an Auto Scaling group (AWS documentation)"
    checked: 2026-12-24
    expect: ["automatically deregistered", "health checks"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/getting-started-elastic-load-balancing.html
    title: "Prepare to attach Elastic Load Balancing (AWS documentation)"
    checked: 2026-12-24
    expect: ["same AWS account, VPC, and Region", "takes care of registering"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Modernisierung der Rechenleistung einer Medienplattform
Ein Medienunternehmen ersetzt veraltete Server mit drei sehr unterschiedlichen Workloads: ein Web-Frontend, dessen Verkehr sich mittags verdreifacht und nachts nahe null liegt, ein zweistündiger nächtlicher CPU-intensiver Videotranscodierungs-Batch und ein kurzes Skript, das einige hundert Mal täglich hochgeladene Bilder verkleinert. Die passende Zuordnung zu **Amazon EC2**-Familien, **Auto Scaling + Elastic Load Balancing**, **Containern/Fargate** oder **AWS Lambda** beendet nächtliche Alarme und Leerlaufkosten.
:::

## Wie Elastic Load Balancing, EC2 Auto Scaling und Lambda zusammenspielen

```oca-walkthrough
{
  "id": "clf-l-3-3-compute-flow",
  "mode": "flow",
  "platform": "AWS Elastic & Serverless Compute",
  "title": "Application Load Balancer mit EC2 Auto Scaling und ereignisgesteuertem AWS Lambda verbinden",
  "caption": "Illustratives Medienportal. Ein Application Load Balancer prüft Web-Ziele, eine Auto Scaling Group hält die Kapazität und S3-Uploads lösen eine Lambda Event Function aus.",
  "trademark": "Originales Architekturdiagramm von OpenCert Academy auf Basis der AWS-Dokumentation. Amazon Web Services und AWS sind Marken von Amazon.com, Inc. oder seinen verbundenen Unternehmen. OpenCert Academy ist nicht mit Amazon Web Services verbunden und wird nicht von AWS unterstützt.",
  "nodes": [
    { "id": "alb", "role": "Layer 7 HTTP/HTTPS", "label": "Application Load Balancer" },
    { "id": "asg", "role": "Min 2 / Max 10", "label": "EC2 Auto Scaling (Multi-AZ)" },
    { "id": "s3", "role": "Ereignis-Trigger", "label": "S3-Upload-Bucket" },
    { "id": "lam", "role": "On-Demand Event Function", "label": "AWS Lambda Resize" }
  ],
  "edges": [
    { "from": "alb", "to": "asg", "label": "registrierte Ziele" },
    { "from": "asg", "to": "s3", "label": "Redaktion lädt Bild hoch" },
    { "from": "s3", "to": "lam", "label": "Ereignis-Aufruf" }
  ],
  "steps": [
    {
      "label": "1. HTTP-Verkehr auf gesunde Ziele verteilen (Elastic Load Balancing)",
      "note": "Ein Application Load Balancer kann HTTP-Anfragen nach Host oder Pfad routen. Normalerweise sendet er an gesunde Ziele. Fallen alle registrierten Ziele einer Zielgruppe in den aktiven Zonen durch Health Checks, kann der Load Balancer fail-open arbeiten.",
      "activeNodes": ["alb"],
      "states": { "alb": "Health Checks aktiv" },
      "badge": "ELB verteilt Verkehr; Auto Scaling ändert die Instanzanzahl"
    },
    {
      "label": "2. Mittags hochskalieren und Ausfälle selbst heilen (EC2 Auto Scaling)",
      "note": "Die Gruppe startet aus einem Template über zwei Availability Zones. In diesem Beispiel hat sie Minimum 2, Maximum 10 und ein separat konfiguriertes CPU-Ziel von 50 Prozent. Gruppen-Health-Checks können ungesunde Instanzen ersetzen.",
      "activeNodes": ["alb", "asg"],
      "activeEdge": "alb->asg",
      "states": { "asg": "2 -> 8 -> 2 Instanzen" },
      "badge": "Prüfen Sie, dass ein Ersatz gesund wird"
    },
    {
      "label": "3. Ein Bild nach einem S3-Upload verkleinern (AWS Lambda)",
      "note": "Die Upload-Benachrichtigung ruft die On-Demand Lambda Event Function auf. Ihr maximales Timeout beträgt 30 Minuten. Dieses Design nutzt On-Demand-Abrechnung nach Anfragen und Rechenzeit; der Bildjob braucht weit weniger als das Maximum.",
      "activeNodes": ["s3", "lam"],
      "activeEdge": "s3->lam",
      "states": { "lam": "Zahlung pro Anfrage & ms" },
      "badge": "Die zweistündige Transcodierung läuft als separater Batch-Job"
    }
  ]
}
```

## Die richtige EC2-Instanzfamilie wählen

| EC2-Instanzfamilie | Hardwarestärke | Klassische CLF-C02-Workloads |
|---|---|---|
| **General purpose** | Ausgewogenes Verhältnis aus CPU, Speicher und Netzwerk | Webserver, kleine Datenbanken, Dev/Test |
| **Compute optimized** | Leistungsstarke CPUs | Batch-Verarbeitung, **Videotranscodierung**, Gameserver, wissenschaftliche Modelle |
| **Memory optimized** | Sehr hohes RAM-zu-CPU-Verhältnis | In-Memory-Datenbanken, Echtzeit-Big-Data-Analysen |
| **Storage optimized** | Hohe sequenzielle Lese-/Schreib-IOPS auf lokalem NVMe/SSD | Data Warehouses, Log-Verarbeitung, lokale Transaktionsdatenbanken |
| **Accelerated computing** | Hardware-**GPUs** / spezialisierte Beschleuniger | ML-Training und -Inferenz, 3D-Grafikrendering |

## Container, Serverless und verwaltete Plattformoptionen

| Dienst | Aufgabe | Wer verwaltet die zugrunde liegenden Server? |
|---|---|---|
| **Amazon ECS** | Nativer Container-Orchestrierer von AWS | Kunde (auf EC2) ODER AWS (auf **Fargate**) |
| **Amazon EKS** | Verwaltete **Kubernetes**-Steuerungsebene | Kunde (auf EC2) ODER AWS (auf **Fargate**) |
| **AWS Fargate** | **Serverless Compute Engine** für Container auf ECS und EKS (KEIN eigener Orchestrierer) | **AWS** (Sie definieren nur CPU/RAM je Aufgabe) |
| **Amazon ECR** | Verwaltete private Container-Image-Registry | **AWS** |
| **AWS Lambda** | Ereignisgesteuerte Serverless-Funktionen. On-Demand Event Functions laufen bis zu 30 Minuten pro Aufruf. | AWS verwaltet die On-Demand-Recheninfrastruktur |
| **AWS Elastic Beanstalk** | Verwaltetes PaaS: Code hochladen und AWS stellt EC2, ELB und Auto Scaling automatisch bereit, wobei Ressourcen einsehbar bleiben | AWS automatisiert die Orchestrierung; Ressourcen bleiben sichtbar |
| **Amazon Lightsail** | Planbare virtuelle Server im monatlichen Festpreispaket | Einfache Websites und kleine Anwendungen |
| **AWS Batch** | Dynamisch verwaltete Batch-Planung im großen Maßstab | AWS stellt Rechenleistung je Batch-Job bereit und skaliert sie |

## Webkapazität und Zielzustand getrennt prüfen

Die Sandbox des Medienteams enthält bereits die Auto Scaling Group `web-asg`. Nutzen Sie das bestätigte Trainingskonto und `eu-west-1` für beide Leseabfragen. Der erste Befehl zeigt Kapazität, Lebenszykluszustände und zugeordnete Zielgruppen. Der zweite prüft anhand des ARNs, ob der Load Balancer jede Instanz verwenden darf.

```bash
aws autoscaling describe-auto-scaling-groups \
  --region eu-west-1 --auto-scaling-group-names web-asg \
  --query 'AutoScalingGroups[0].{Desired:DesiredCapacity,Min:MinSize,Max:MaxSize,Instances:Instances[].{Id:InstanceId,Lifecycle:LifecycleState},TargetGroups:TargetGroupARNs}' \
  --output json

aws elbv2 describe-target-health \
  --region eu-west-1 \
  --target-group-arn arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/web-tg/0123456789abcdef \
  --query 'TargetHealthDescriptions[].{Id:Target.Id,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

Das Ticket erwartet gewünschte Kapazität 2, Minimum 2 und Maximum 10. Angenommen, die erste Abfrage zeigt zwei Instanzen in `InService`, die zweite jedoch eine `healthy` ohne Grund und eine `unhealthy` mit `Target.ResponseCodeMismatch`. Dann schlägt die Bereitschaftsprüfung fehl. Prüfen Sie Health-Check-Pfad und HTTP-Antwort der Anwendung vor der Freigabe. Ein leeres Ergebnis der ersten Abfrage erfordert zuerst die Prüfung von Konto, Region und Namen. Fallen alle Ziele aus, kann der Load Balancer fail-open reagieren; prüfen Sie die Benutzererfahrung daher separat.

Mit aktivierten ELB Health Checks kann Auto Scaling neben EC2-Prüfungen auch die Gesundheit des Load Balancers auswerten. Die Sandbox nutzt eine Karenzzeit (Grace Period) von 600 Sekunden für den Anwendungsstart. Wählen Sie diesen Wert nach beobachteter Startzeit. Während der Karenzzeit leitet der Load Balancer keinen Verkehr an ein Ziel weiter, das seine ersten Prüfungen noch nicht bestanden hat. Das CPU-Ziel aus dem Walkthrough erfordert eine separate Target-Tracking-Policy.

## Das Funktions-Timeout für den Bild-Workload festlegen

Die [AWS-Lambda-Timeout-Dokumentation](https://docs.aws.amazon.com/lambda/latest/dg/configuration-timeout.html) begrenzt einen On-Demand-Event-Function-Aufruf auf 1.800 Sekunden. Konfiguriertes Timeout und Maximum sind verschieden. Wählen Sie das Timeout nach Tests mit typischen und maximalen Dateien und prüfen Sie nach dem Rollout Fehler- und Dauermetriken. Ein synchroner Aufrufer kann ein kürzeres eigenes Antwort-Timeout besitzen. Dieses Bildszenario nutzt asynchrone S3-Benachrichtigungen, damit der Uploader nicht auf das verkleinerte Bild warten muss.

AWS dokumentiert bis zu 90 Minuten für asynchrone Aufrufe und geeignete Event Source Mappings auf Lambda Managed Instances. Ausgenommen sind Amazon-MQ- und Amazon-DocumentDB-Mappings, und synchrone Aufrufe bleiben bei maximal 30 Minuten. Die zweistündige Transcodierung überschreitet beide Grenzen. Ein verwalteter Batch-Job passt hierfür besser und hält lange Läufe vom Web- und Bildpfad getrennt.

Die Bildfunktion nutzt reguläres On-Demand-Compute. Anfragenanzahl und Laufzeit bestimmen die Kosten. Provisioned Concurrency wird separat berechnet, solange sie aktiviert ist. Weitere Ressourcen wie S3 verursachen unabhängig von der Aufrufzahl Kosten. Betrachten Sie beim Vergleich mit dem alten Server immer die gesamte Pipeline.

Schreiben Sie verkleinerte Bilder in einen eigenen Ziel-Bucket. Schreibt die Funktion zurück in denselben Bucket und passt der Auslösefilter, kann die Ausgabe eine neue Ausführung auslösen. Der [AWS-Leitfaden zu S3-Benachrichtigungen](https://docs.aws.amazon.com/lambda/latest/dg/with-s3.html) beschreibt dieses Risiko und das Filtern auf ein Eingabepräfix.

## Die Compute-Wahl mit einer kleinen Abnahmeprüfung belegen

Beim Web-Frontend ist der Application Load Balancer der Einstiegspunkt für Anfragen, und die Auto Scaling Group verwaltet die EC2-Kapazität. Die Gruppe kann Instanzen über beide ausgewählten Availability Zones hinweg starten und registrieren, eine Instanz nach einem fehlgeschlagenen Health Check ersetzen und die Kapazität zwischen Minimum und Maximum anpassen. Der ALB erzeugt von sich aus keine EC2-Kapazität; die Auto Scaling Group routet keine HTTP-Anfragen nach Host oder Pfad. Das Launch Template liefert die Instanzkonfiguration, während die Zielgruppe festhält, wohin der Listener Anfragen weiterleitet. Halten Sie diese Zuständigkeiten im Ticket sauber getrennt.

Prüfen Sie vor einer Bereitstellung in der Sandbox, dass Zielgruppe und Auto Scaling Group dasselbe Konto, dieselbe VPC und dieselbe Region nutzen. Stellen Sie sicher, dass der Listener auf die Zielgruppe verweist und die Security Group der Instanz die Listener- und Health-Check-Ports vom Load Balancer zulässt. Ein gesunder EC2-Status ist nicht dasselbe wie ein gesundes Anwendungsziel. Dokumentieren Sie Registrierung und Target Health, sobald die Instanz `InService` erreicht; bleibt das Ziel ungesund, prüfen Sie zuerst Anwendungsstart und Health-Check-Pfad, bevor Sie Netzwerkzugriffe erweitern. Das aktuelle Beispiel nutzt eine Karenzzeit (Grace Period) von 600 Sekunden für die Startphase. Das ist ein Szenariowert und keine universelle Empfehlung.

Die gewünschte Anzahl von zwei im Beispiel ist eine Anfangskapazität und keine automatische CPU-Skalierungsrichtlinie. Das Minimum verhindert ein Herunterskalieren unter die definierte Basislinie; das Maximum begrenzt das Wachstum. Für die Mittagsspitze muss der Verantwortliche eine separate Skalierungsrichtlinie mit passendem Signal und Abklingverhalten konfigurieren und testen. Ohne Richtlinie skaliert ein Maximum von zehn die Gruppe niemals von selbst auf acht. Prüfen Sie bei steigender Mittagslast sowohl die Instanzanzahl als auch die gesunden Ziele. Bestätigen Sie nachts, dass das Herunterskalieren nicht die gesamte aktive Kapazität entfernt. Der Alarm für gesunde Hosts am Load Balancer erkennt den Ausfall von Zielen; eine Anwendungsprüfung zeigt, ob Benutzer die Aktion abschließen können.

Die zweistündige Videokonvertierung ist ein Batch-Workload mit klar definiertem Start- und Abschlussdatensatz. Ein einzelner regulärer On-Demand-Lambda-Aufruf kann nicht zwei Stunden laufen: Sein maximales konfiguriertes Timeout beträgt 1.800 Sekunden bzw. 30 Minuten. Nach der dokumentierten Ausnahme erlauben AWS Lambda Managed Instances asynchrone Aufrufe und geeignete Event Source Mappings bis 5.400 Sekunden bzw. 90 Minuten; Amazon-MQ- und Amazon-DocumentDB-Mappings sind ausgenommen, und ein synchroner Aufrufer kann bereits früher abbrechen. Auch 90 Minuten liegen unter dem zweistündigen Job. AWS Batch passt konzeptionell besser für geplante, CPU-intensive Jobs, weil es die Planung von Batch-Rechenleistung übernimmt, statt eine Ereignisfunktion offenzuhalten. Eine Container-Aufgabe ist sinnvoll, wenn die Anwendung bereits verpackt ist und eine eigene Laufzeitumgebung braucht, macht einen langen Job aber nicht automatisch serverlos.

Für einige hundert Bild-Uploads, die über den Tag verteilt eintreffen, kann ein S3-Ereignis Lambda bei Bedarf aufrufen. Die Anwendung benötigt keinen dauerhaft abfragenden EC2-Server. Halten Sie Quell-Uploads getrennt von verkleinerten Ausgaben oder nutzen Sie einen Präfixfilter, damit eigene Schreibvorgänge der Funktion keinen weiteren Aufruf auslösen. Bemessen Sie das Timeout anhand realistisch großer Dateien und langsamer Lesevorgänge, nicht nur anhand eines Durchschnittswerts. Ein Funktions-Timeout beendet den Aufruf, während ein vorgeschalteter synchroner Dienst ein kürzeres Antwort-Timeout besitzen kann. Trifft ein Ereignis während eines vorübergehenden Fehlers ein, sorgen idempotente Ausgabenamen sowie passende Wiederholungs- und Fehlerbehandlungen dafür, dass ein erneuter Versuch keine verwirrenden Duplikate erzeugt.

Der Operator kann die Konfiguration vor einer Änderungsfreigabe mit schreibgeschützten `describe`-Befehlen prüfen. Inspizieren Sie für eine bestehende Gruppe gewünschte, minimale und maximale Kapazität, angehängte Zielgruppen und Instanzzustände. Prüfen Sie für eine ALB-Zielgruppe Target Health und Grundcodes. Inspizieren Sie für die Bildfunktion Timeout und Arbeitsspeicher und vergleichen Sie beide mit Dauer- und Fehlermetriken. Eine grüne Konfigurationsprüfung beweist noch keinen erfolgreichen Upload; nutzen Sie daher ein einzelnes harmloses Testbild und prüfen Sie das erzeugte Objekt genau einmal. Halten Sie den Nachweis für die zweistündige Transcodierung strikt getrennt vom ereignisgesteuerten Bildtest.

In der Prüfung geht es um Verantwortung und Passung, nicht um das Betreiben einer Produktionsflotte. EC2 bietet Kontrolle über die virtuelle Maschine und erfordert die Verwaltung von Gastbetriebssystem und Anwendung durch den Kunden. Container verpacken eine Anwendung; ECS oder EKS orchestrieren Tasks oder Pods. Fargate liefert serverlose Container-Rechenleistung, keine Orchestrierung. Lambda führt Code als Reaktion auf Ereignisse ohne eigene Serververwaltung aus. Elastic Beanstalk automatisiert typische Plattform-Deployments und lässt zugrunde liegende AWS-Ressourcen sichtbar. Lightsail bietet einfache virtuelle Serverpakete. AWS Batch plant Batch-Arbeit. Wählen Sie stets die einfachste Option, die zu Laufzeit, Ereignismuster, Kontrollbedarf und Leerlaufzeit des Workloads passt.

:::predict Prüfen Sie vor dem Aufdecken: Ein Team möchte containerisierte Microservices mit **Amazon ECS** betreiben, ohne zugrunde liegende EC2-Hostinstanzen bereitzustellen, zu patchen oder zu dimensionieren. Welche AWS-Compute-Engine sollte es mit ECS kombinieren?
**AWS Fargate.** Fargate ist die **serverlose Compute-Engine** für Container auf **Amazon ECS** oder **Amazon EKS**: Sie legen CPU und Speicher pro Aufgabe fest, und AWS verwaltet die gesamte Host-Infrastruktur darunter.
:::

:::warning Typische Compute-Prüfungsfallen
- **Die zweistündige Transcodierung in einen einzelnen Event-Function-Aufruf packen**: Nutzen Sie einen Batch-Job oder teilen Sie die Arbeit in kürzere, fortsetzbare Einheiten.
- **Auto Scaling mit Elastic Load Balancing verwechseln**: **Auto Scaling** fügt Instanzen hinzu, entfernt oder ersetzt sie; **ELB** verteilt den Verkehr auf gesunde Instanzen.
- **Fargate als Orchestrierer bezeichnen**: **ECS** und **EKS** orchestrieren Container; **Fargate** ist die serverlose Compute-Engine darunter ohne EC2-Hosts.
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.3) Prüfpunkte
- Ordnen Sie alle **fünf EC2-Familien** zu: General purpose, Compute optimized, Memory optimized, Storage optimized und Accelerated computing (GPUs).
- Unterscheiden Sie **ECS** (Container-Orchestrierung), **EKS** (verwaltetes Kubernetes), **Fargate** (serverlose Container-Rechenleistung), **ECR** (Image-Registry) und **Lambda** (ereignisgesteuerte Funktionen).
- Trennen Sie **Application Load Balancer** (L7 HTTP/HTTPS), **Network Load Balancer** (L4 TCP/UDP, statische IPs) und **Gateway Load Balancer** (Inspektions-Appliances Dritter) sowie **Elastic Beanstalk**, **Lightsail** und **AWS Batch**.
:::
