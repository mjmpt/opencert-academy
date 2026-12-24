---
id: clf-l-3.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.1]
lang: de
title: "Wege für Bereitstellung und Betrieb auf AWS: Konsole, CLI, SDKs, CloudFormation und Konnektivität"
summary: "Wie Menschen und Programme AWS ansprechen, warum Infrastructure as Code einmalige Klicks schlägt, die Bereitstellungsmodelle Cloud, Hybrid und On-Premises sowie die Optionen für die Standortanbindung an AWS."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/Welcome.html
    title: "What is CloudFormation? (AWS documentation)"
    checked: 2026-11-24
    expect: ["you create a template that describes all the aws resources that you want"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli-chap-welcome.html
    title: "What is the AWS CLI? (AWS documentation)"
    checked: 2026-11-24
    expect: ["command line"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/types-of-cloud-computing.html
    title: "Types of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["hybrid deployment", "private cloud"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/Welcome.html
    title: "What is AWS Direct Connect? (AWS documentation)"
    checked: 2026-11-24
    expect: ["dedicated"]
  - url: https://docs.aws.amazon.com/vpn/latest/s2svpn/VPC_VPN.html
    title: "What is AWS Site-to-Site VPN? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Site-to-Site VPN"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-subnet.html
    title: "AWS::EC2::Subnet resource reference and IPv4 subnet sample"
    checked: 2026-12-23
    expect: ["subnet with an ipv4 cidr", "vpcid", "availabilityzone"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-vpc.html
    title: "AWS::EC2::VPC resource reference"
    checked: 2026-12-23
    expect: ["aws::ec2::vpc", "cidrblock"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudformation/deploy.html
    title: "AWS CLI command reference: cloudformation deploy"
    checked: 2026-12-23
    expect: ["change set", "--no-execute-changeset"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/cloudshell/latest/userguide/working-with-aws-cloudshell.html
    title: "AWS CloudShell concepts (AWS documentation)"
    checked: 2026-12-24
    expect: ["Working in AWS Regions", "AWS_REGION", "persistent storage"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instances.html
    title: "describe-instances (AWS CLI v2 command reference)"
    checked: 2026-12-24
    expect: ["--filters", "--query", "--region"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/cfn-lint.html
    title: "Validate templates with cfn-lint (AWS documentation)"
    checked: 2026-12-24
    expect: ["resource provider schemas", "before you send a template"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Sprint-Prioritäten: reproduzierbare Umgebungen und Lageranbindung
Ein Logistikunternehmen hat seine erste AWS-Umgebung von Hand in der Konsole aufgebaut; sechs Monate später weiß niemand mehr, warum ein drittes Subnetz existiert, und der Neuaufbau der Testumgebung dauerte zwei Wochen. Gleichzeitig benötigen die Lager eine stabile private Verbindung zum AWS-Lagersystem, weil Ausfälle des öffentlichen Internets die Kommissionierung zu Spitzenzeiten stören. Beide Tickets erfordern **Infrastructure as Code (AWS CloudFormation)** sowie eine klare Wahl zwischen **AWS Site-to-Site VPN** und **AWS Direct Connect**.
:::

## Möglichkeiten zur Interaktion mit AWS-APIs

Konsole, CLI und SDKs senden authentifizierte Anfragen an AWS-APIs. Die Autorisierung hängt vom aktiven Principal und der API-Aktion ab. Ein Konsolenablauf kann mehrere APIs im Auftrag des Operators aufrufen. CloudFormation kann beim Bearbeiten von Stack-Ressourcen zudem eine konfigurierte Dienstrolle nutzen.

| Zugriffswerkzeug | Schnittstelle | Beste Nutzung |
|---|---|---|
| **AWS Management Console** | Browser-GUI (plus **AWS Console Mobile App** für Bereitschaftsprüfungen) | Lernen, Erkunden, Dashboards, einmalige visuelle Kontrollen |
| **AWS CLI** und **AWS CloudShell** | Befehlszeile (`aws ...`); **CloudShell** läuft vorauthentifiziert im Browser ohne lokale Einrichtung | Wiederholbare Admin-Skripte und schnelle Terminal-Aufgaben |
| **AWS SDKs** | Sprachbibliotheken (Python, Java, JS, Go, .NET) | AWS-Dienste direkt aus dem Anwendungscode heraus aufrufen |
| **AWS CloudFormation** und **AWS CDK** | Deklarative YAML-/JSON-**Templates**, bereitgestellt als **Stacks** (mit **Change Sets** zur Vorschau); **CDK** erzeugt Templates in gängigen Programmiersprachen | Wiederholbare, versionierte **Infrastructure as Code (IaC)** für Test und Produktion |

Nutzen Sie die Konsole für **einmalige Vorgänge**, und verwenden Sie CLI-Skripte, **AWS Systems Manager** oder **CloudFormation** für **wiederholbare Prozesse**, damit Umgebungen identisch und prüfbar bleiben.

## Identität und eingegrenztes Inventar in AWS CloudShell lesen

AWS CloudShell ist eine browserbasierte Shell, die aus der angemeldeten AWS Management Console gestartet wird. Sie reicht die Konsolen-Sitzungsdaten an die AWS CLI weiter, sodass keine langlebigen Schlüssel ins Terminal kopiert werden müssen. Die CloudShell-Umgebung ist regionsabhängig: Das Auswählen einer Region startet eine Shell in dieser Region, und die Umgebungsvariable `AWS_REGION` setzt den CLI-Standardwert. Ein `--region`-Parameter überschreibt diesen Standard für den jeweiligen Befehl. Der Konsolenwähler und ein expliziter CLI-Parameter sind verwandte Kontextkontrollen, aber kein Beweis dafür, dass die aktive Rolle auf das vorgesehene Konto zugreifen darf.

Die Anfrage ist bewusst schreibgeschützt. Prüfen Sie zuerst mit STS Konto und Principal; das erwartete Fixture ist Konto `111122223333` und die angenommene Rolle `TrainingReadOnly`. Weicht einer der Werte ab, stoppen Sie sofort. Probieren Sie kein anderes Profil, keine andere Region und keine andere Rolle, um eine Übereinstimmung zu erzwingen. Erst nach bestandener Identitätsprüfung rufen Sie EC2 `describe-instances` mit expliziter Region `eu-west-1` und Tag-Filter `Environment=training` auf. JMESPath filtert die Ausgabe auf Instanz-ID, Zustand und Availability Zone. Das einzige Ergebnis im lokalen Fixture ist in `eu-west-1a` gestoppt. Gestoppt heißt nicht kostenlos: Angehängte EBS-Volumes und andere beibehaltene Ressourcen können weiter Kosten verursachen, während die Rechenkosten einer normalen gestoppten Instanz in der Regel entfallen. Die Abfrage belegt nur die zurückgegebenen Felder.

Eine häufige unsichere Abkürzung besteht darin, nach einer leeren Antwort den Filter zu entfernen. Im Fixture liefert das Ändern des Tags auf `production` absichtlich `[]`; die richtige Reaktion lautet, das Fehlen passender Trainingsdatensätze zu melden, nicht die Abfrage auszuweiten. Eine falsche Region liefert ebenfalls keinen passenden Eintrag. Das Umgebungsabzeichen kennzeichnet dies als lokale Simulation. Sie baut keine AWS-Verbindung auf und beweist nicht die Berechtigungen eines echten Benutzers. Nutzen Sie in einem realen Trainingskonto eine freigegebene Lese-Rolle und die vorgeschriebene Kontogrenze.

Der Home-Speicher von CloudShell ist regionsspezifisch und begrenzt; dasselbe Verzeichnis folgt nicht in eine andere Region. Temporäre Orte werden am Sitzungsende bereinigt. Speichern Sie benötigte Dateien im unterstützten Home-Verzeichnis, behandeln Sie temporäre Dateien nicht als dauerhafte Belege und legen Sie niemals Zugangsdaten in Ausgaben ab. Die Verfügbarkeit von CloudShell ersetzt auch keine Kontozugriffskontrolle. AWS autorisiert jeden API-Aufruf anhand des aktuellen Principals und seiner Richtlinien. Ein erfolgreicher Identitätsaufruf beweist nicht, dass der spätere EC2-Aufruf erlaubt ist. Wird die Inventarabfrage verweigert, bewahren Sie den Fehler auf und bitten den Sandbox-Verantwortlichen um Prüfung der Rolle.

Die Übung spiegelt das Prüfungsziel zur Schnittstellenwahl wider: Die Konsole eignet sich für visuelle Erkundung, CloudShell für eine interaktive CLI ohne lokale Installation, eine lokale CLI für Skripte, SDKs für Anwendungscode und CloudFormation für deklaratives, wiederholbares Ressourcenmanagement.

```oca-lab
{
  "id": "clf-l-3-1-awscli-terminal",
  "type": "terminal",
  "title": "Ein schreibgeschütztes Trainingskonto in AWS CloudShell inspizieren",
  "prompt": "Bestätigen Sie zuerst Trainingskonto und Rolle. Inspizieren Sie erst danach Instanzen mit dem Tag training in eu-west-1. Stoppen Sie bei unerwarteter Identität.",
  "trademark": "Illustratives lokales AWS-CLI-Fixture basierend auf der AWS-Dokumentation. Amazon Web Services und AWS sind Marken von Amazon.com, Inc. oder seinen verbundenen Unternehmen. OpenCert Academy ist nicht mit Amazon Web Services verbunden und wird nicht von AWS unterstützt.",
  "promptText": "cloudshell$",
  "hostTitle": "AWS CloudShell Leseprüfung",
  "envBadge": "Lokales AWS-CLI-Fixture",
  "welcome": "Trainings-Sandbox: erwartetes Konto 111122223333 und Rolle TrainingReadOnly. Das Fixture läuft lokal und sendet keine AWS-Anfragen.",
  "helpText": "Aufgabe 1 ist die Identität. Aufgabe 2 ist das Inventar und liefert seine Fixture-Ausgabe erst nach exakt passendem eingegrenzten Befehl. Der Befehl mit dem Tag production ist eine optionale Negativprüfung, keine Pflichtaufgabe.",
  "commands": {
    "aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=production' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json": "[]",
    "aws ec2 describe-instances --region eu-west-2 --filters 'Name=tag:Environment,Values=training' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json": "[]"
  },
  "tasks": [
    {
      "id": "identity",
      "prompt": "Aufgabe 1: Führen Sie die exakte Identitätsabfrage aus. Bestätigen Sie Konto 111122223333 und assumed-role/TrainingReadOnly/ im ARN. Stoppen Sie, falls eine Prüfung fehlschlägt.",
      "hint": "aws sts get-caller-identity --query '{Account:Account,Arn:Arn}' --output json",
      "accept": [
        "^aws sts get-caller-identity --query '\\{Account:Account,Arn:Arn\\}' --output json$"
      ],
      "output": "{\n  \"Account\": \"111122223333\",\n  \"Arn\": \"arn:aws:sts::111122223333:assumed-role/TrainingReadOnly/student\"\n}",
      "success": "Die Identität stimmt mit Trainingskonto und Lese-Rolle überein. Die Inventaraufgabe ist nun freigegeben.",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-instances",
          "why": "Führen Sie zuerst die STS-Identitätsprüfung aus, bevor Sie EC2-Inventardaten anfordern."
        },
        {
          "match": "^aws sts get-caller-identity",
          "why": "Behalten Sie die exakte Abfrage für Account und Arn sowie die JSON-Ausgabe bei, damit beide Identitätsfelder geprüft werden können."
        }
      ]
    },
    {
      "id": "inventory",
      "prompt": "Aufgabe 2: Listen Sie nach bestätigter Identität nur Instanzen mit dem Tag training in eu-west-1 auf und geben Sie die drei geforderten Felder zurück.",
      "hint": "aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=training' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json",
      "accept": [
        "^aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=training' --query 'Reservations\\[\\]\\.Instances\\[\\]\\.\\{InstanceId:InstanceId,State:State\\.Name,AZ:Placement\\.AvailabilityZone\\}' --output json$"
      ],
      "output": "[\n  {\n    \"InstanceId\": \"i-0123456789abcdef0\",\n    \"State\": \"stopped\",\n    \"AZ\": \"eu-west-1a\"\n  }\n]",
      "success": "Die exakt eingegrenzte Abfrage lieferte eine gestoppte Trainingsinstanz in eu-west-1a. Describe-Operationen lesen den Zustand; sie starten oder ändern keine Instanz.",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-instances --region eu-west-2",
          "why": "Dieses Ticket ist auf eu-west-1 begrenzt. Die leere Antwort aus eu-west-2 ist eine bewusste Negativprüfung, kein Aufgabenabschluss."
        },
        {
          "match": "^aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=production'",
          "why": "Diese optionale Negativprüfung für das Tag production liefert eine leere Liste. Sie ist für die Trainingsinventar-Aufgabe nicht erforderlich."
        },
        {
          "match": "^aws ec2 describe-instances",
          "why": "Behalten Sie die exakte Region, den Filter Environment=training, die Drei-Feld-Abfrage und die JSON-Ausgabe aus dem Hinweis bei."
        }
      ]
    }
  ]
}
```

## Interaktives Labor: ein deklaratives CloudFormation-YAML-Template vervollständigen

Diese Übung passt das offizielle [CloudFormation-IPv4-Subnetzbeispiel](https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-subnet.html#aws-resource-ec2-subnet--examples) an. Hier verwaltet das Netzwerkteam beide Ressourcen in einer Datei und nutzt einen anderen Adressbereich sowie eine andere Availability Zone.

Vervollständigen Sie `network.yaml`, indem Sie `AppSubnetA` mit der logischen ID `Vpc` verknüpfen und `10.20.1.0/24` innerhalb von `10.20.0.0/16` wählen. Lassen Sie die Subnetzeigenschaften unter `AppSubnetA` eingerückt. `eu-west-1a` legt dieses Subnetz in einer Availability Zone in `eu-west-1` an. Diese Seite prüft die Werte lokal und sendet keine Bereitstellungsanfragen.

```oca-lab
{
  "id": "clf-l-3-1-cfn-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "network.yaml",
  "title": "Eine CloudFormation-VPC und ein Subnetz vervollständigen und validieren",
  "prompt": "Vervollständigen Sie network.yaml, sodass Resources eine Vpc-Ressource und eine AppSubnetA-Ressource enthält. Das Subnetz muss Type AWS::EC2::Subnet, einen Block Properties, VpcId: !Ref Vpc, CidrBlock 10.20.1.0/24 und AvailabilityZone eu-west-1a verwenden. Nutzen Sie keine Kommentare als Ersatz für YAML-Eigenschaften.",
  "trademark": "Simulierte AWS-CloudFormation-Infrastructure-as-Code-Übung. Amazon Web Services und AWS sind Marken von Amazon.com, Inc. oder seinen verbundenen Unternehmen. OpenCert Academy ist nicht mit Amazon Web Services verbunden und wird nicht von AWS unterstützt.",
  "starter": "AWSTemplateFormatVersion: \"2010-09-09\"\nDescription: Repeatable inventory network\nResources:\n  Vpc:\n    Type: AWS::EC2::VPC\n    Properties:\n      CidrBlock: 10.20.0.0/16\n  AppSubnetA:\n    Type: AWS::EC2::Subnet\n    Properties:\n      VpcId: TODO\n      CidrBlock: TODO\n      AvailabilityZone: TODO\n",
  "hint": "Verwenden Sie unter Resources > AppSubnetA Type: AWS::EC2::Subnet und rücken Sie Properties mit VpcId: !Ref Vpc, CidrBlock: 10.20.1.0/24 und AvailabilityZone: eu-west-1a ein.",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Ersetzen Sie jeden Platzhalter im eigentlichen YAML-Mapping."
    }
  ],
  "tests": [
    {
      "name": "Deklariert AppSubnetA als EC2-Subnetz unter Resources",
      "mustMatch": "^Resources:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  Vpc:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::VPC[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*10\\.20\\.0\\.0/16[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  AppSubnetA:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::Subnet[ \\t]*$",
      "okMsg": "AppSubnetA ist ein echtes Ressourcen-Mapping mit dem geforderten Ressourcentyp.",
      "failMsg": "Legen Sie AppSubnetA unter Resources an und setzen Sie Type auf AWS::EC2::Subnet."
    },
    {
      "name": "Deklariert Vpc als EC2-VPC mit dem geforderten CIDR",
      "mustMatch": "^Resources:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  Vpc:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::VPC[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*10\\.20\\.0\\.0/16[ \\t]*$",
      "okMsg": "Die deklarierte Vpc-Ressource hat Typ und Elternbereich wie erwartet.",
      "failMsg": "Deklarieren Sie Vpc unter Resources als AWS::EC2::VPC mit CidrBlock 10.20.0.0/16, bevor Sie darauf verweisen."
    },
    {
      "name": "Platziert die Pflichteigenschaften in Properties von AppSubnetA",
      "mustMatch": "^  AppSubnetA:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::Subnet[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      VpcId:[ \\t]*!Ref[ \\t]+Vpc[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*(?:10\\.20\\.1\\.0/24|\"10\\.20\\.1\\.0/24\"|'10\\.20\\.1\\.0/24')[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      AvailabilityZone:[ \\t]*(?:eu-west-1a|\"eu-west-1a\"|'eu-west-1a')[ \\t]*$",
      "okMsg": "Alle drei Werte sind unter dem Properties-Mapping des Subnetzes verschachtelt.",
      "failMsg": "Lassen Sie alle drei Werte eingerückt unter AppSubnetA > Properties in der geforderten Struktur."
    },
    {
      "name": "Verweist auf die deklarierte VPC statt eine physische ID zu kopieren",
      "mustMatch": "^      VpcId:\\s*!Ref\\s+Vpc\\s*$",
      "okMsg": "!Ref verbindet das Subnetz mit der logischen VPC-ID und deklariert eine Abhängigkeit.",
      "failMsg": "Verwenden Sie VpcId: !Ref Vpc im echten Properties-Mapping."
    },
    {
      "name": "Verwendet das geforderte Subnetz-CIDR innerhalb des VPC-Bereichs",
      "mustMatch": "^      CidrBlock:\\s*[\\\"\\']?10\\.20\\.1\\.0/24[\\\"\\']?\\s*$",
      "okMsg": "10.20.1.0/24 liegt innerhalb des deklarierten VPC-Bereichs 10.20.0.0/16.",
      "failMsg": "Setzen Sie die echte Eigenschaft CidrBlock auf 10.20.1.0/24."
    },
    {
      "name": "Legt das Beispiel-Subnetz auf eu-west-1a fest",
      "mustMatch": "^      AvailabilityZone:\\s*[\\\"\\']?eu-west-1a[\\\"\\']?\\s*$",
      "okMsg": "Das Trainingsbeispiel wird explizit in eu-west-1a platziert.",
      "failMsg": "Setzen Sie die echte Eigenschaft AvailabilityZone auf eu-west-1a."
    }
  ]
}
```

### Lokale Validierung und geprüfte Referenz

Vor dem Hochladen eines Templates erkennt ein lokaler Linter Schemafehler, die ein Texteditor übersieht. Die offizielle Anleitung zu `cfn-lint` beschreibt Prüfungen gegen CloudFormation-Ressourcenschemas und weitere Regeln und betont, dass lokale Validierung keine Bereitstellung ist. In der Sandbox dieser Lektion akzeptiert `cfn-lint` 1.64.0 die folgende gültige Referenz mit einem einzelnen Hinweis W3010: Das Trainingsbeispiel nennt `eu-west-1a` explizit, um die AZ-Eigenschaft zu zeigen, während ein Produktions-Template oft ein AZ-unabhängiges Design bevorzugt. Der Hinweis ist für dieses feste Beispiel erwartet und kein Syntaxfehler.

```yaml
AWSTemplateFormatVersion: "2010-09-09"
Description: Repeatable inventory network
Resources:
  Vpc:
    Type: AWS::EC2::VPC
    Properties:
      CidrBlock: 10.20.0.0/16
  AppSubnetA:
    Type: AWS::EC2::Subnet
    Properties:
      VpcId: !Ref Vpc
      CidrBlock: 10.20.1.0/24
      AvailabilityZone: eu-west-1a
```

Ein syntaktisch gültiges YAML-Dokument kann dennoch ein ungültiges CloudFormation-Template sein. `VpcId` gehört in `AppSubnetA.Properties`; die VPC-Referenz muss die logische ID exakt nennen; und das Subnetz-CIDR muss ohne Überschneidung in das VPC-CIDR passen. Ein Kommentar mit `#` ist keine Eigenschaft, und eine falsch eingerückte Zeile gehört nicht zur Subnetz-Ressource. Das Labor prüft diese strukturellen Beziehungen statt bloß nach Wörtern zu suchen. Die Referenz enthält weder Routing-Tabelle noch Internet Gateway oder öffentliche Route und beschreibt daher nur die Adresszuweisung.

Prüfen Sie nach der lokalen Validierung die geplante Auswirkung mit einem Change Set. Ein erfolgreicher Lauf von `cfn-lint` prüft weder Kontorechte noch Quoten, reale Dienstverfügbarkeit oder die Sicherheit beim Ersetzen einer bestehenden Ressource. Prüfen Sie Zielkonto, Region, Stack-Namen sowie geplante Ergänzungen, Ersetzungen und Löschungen. Betrifft eine Ersetzung ein genutztes Subnetz, stoppen Sie und planen eine Migration. Schlägt die Bereitstellung fehl, lesen Sie die Stack-Events und behalten das Template als Wahrheitsquelle.

## Template validieren und anschließend ein Change Set vor dem Anwenden prüfen

Passen Sie in einem autorisierten AWS-Testkonto das [AWS-CLI-Beispiel für deploy](https://docs.aws.amazon.com/cli/latest/reference/cloudformation/deploy.html) an, um den Inventar-Stack in der Vorschau zu prüfen. Die Option `--no-execute-changeset` erstellt ein Change Set und stoppt vor dem Anwenden. Das gemeldete Change Set lässt sich auf der Registerkarte Change sets des Stacks prüfen. Kontrollieren Sie zuerst Konto, Region und Stack-Namen. Ein Change Set für einen vorhandenen Stack kann neben Ergänzungen auch Ersetzungen oder Löschungen enthalten.

```bash
aws cloudformation deploy --template-file network.yaml \
  --stack-name inventory-test --region eu-west-1 --no-execute-changeset
```

Der Stack bündelt zusammengehörige Ressourcen. `Vpc` und `AppSubnetA` sind logische IDs im Template. `!Ref Vpc` wird im Zielkonto zur realen VPC-ID aufgelöst. Sie können das Template in einem anderen Konto wiederverwenden, ohne eine physische VPC-ID zu kopieren. CloudFormation erkennt anhand der Referenz, dass die VPC vor dem Subnetz erstellt werden muss.

Prüfen Sie im Change Set die vorgesehene VPC und das Subnetz. Meldet die Vorschau das Ersetzen eines bestehenden Subnetzes, prüfen Sie dessen Nutzung und vereinbaren ein Migrationsfenster. Selbst bei korrektem Change Set kann eine Bereitstellung wegen Quoten oder Rechten scheitern. Folgen Sie den Stack-Events zur Fehlerursache. Dokumentieren Sie manuelle Notfalländerungen und gleichen Sie das Template anschließend wieder ab.

## Bereitstellungsmodelle und hybride Verbindungsoptionen

Trennen Sie **Bereitstellungsmodelle** (**Cloud**, **Hybrid**, **On-Premises / Private Cloud**) klar von **Servicemodellen** (IaaS, PaaS, SaaS):
- **Cloud**: Alle Anwendungskomponenten laufen nativ in AWS.
- **Hybrid**: Verbindet bestehende lokale Systeme (wie Lager) mit Workloads in AWS.
- **On-Premises (Private Cloud)**: Ressourcen im eigenen Rechenzentrum mit Virtualisierung und Verwaltungswerkzeugen.

| Hybride Konnektivitätsoption | Pfad und Verschlüsselung | Bereitstellungstempo | Bestes Szenario |
|---|---|---|---|
| **AWS Site-to-Site VPN** | Verschlüsselter **IPsec**-Tunnel über das öffentliche Internet (Standardaufbau) | Hängt von der Bereitschaft des Kunden-Gateways ab | Schnelle Standortanbindung, geringere Kosten oder **Backup-Pfad** für Direct Connect |
| **AWS Direct Connect** | Dedizierte Verbindung zu einem AWS-Direct-Connect-Standort mit separaten Verschlüsselungsoptionen | Hängt von der Leitungsbereitstellung ab | Konstante, planbare Bandbreite und Latenz für starken Lager- oder Rechenzentrumsverkehr |
| **AWS Client VPN** | Verwaltetes VPN für einzelne Laptops | Schnell | Remote-Mitarbeitende mit sicherem Zugriff auf private VPC-Ressourcen |

Das Logistikteam kann zuerst eine **Site-to-Site VPN** testen, sofern das vorhandene Lager-Gateway sie unterstützt. Eine VPN benötigt weiterhin eine zugrunde liegende Netzverbindung. Fällt die einzige ISP-Leitung des Lagers aus, fällt auch die VPN darüber aus. Prüfen Sie für mehr Ausfallsicherheit sowohl die letzte Meile und Hardware als auch die AWS-Seite. Für einzelne Remote-Mitarbeitende ist **AWS Client VPN** passender als das Verbinden eines ganzen Lagernetzwerks.

Bestimmen Sie vor der Bestellung von **Direct Connect** den Übergabepunkt, die geeignete Leitung, das Konto und die erreichbaren Netzwerke. Planen Sie die bestehende VPN als Backup-Pfad ein. Sobald beide Pfade laufen, testen Sie das Failover in einem geplanten Wartungsfenster und prüfen Sie beide Verkehrsrichtungen. Eine bestandene Router-Prüfung reicht nicht, wenn der Rückverkehr eine andere Route nimmt oder eine Firewall den Anwendungsport blockiert.

:::predict Prüfen Sie vor dem Aufdecken: Ein Lager benötigt **binnen 48 Stunden** eine private Verbindung zu AWS und in sechs Monaten garantierte Bandbreite außerhalb des öffentlichen Internets. Welcher Pfad sollte diese Woche live gehen, und welcher für in sechs Monaten bestellt werden?
Setzen Sie diese Woche **AWS Site-to-Site VPN** um (verschlüsseltes IPsec über das Internet ist schnell eingerichtet) und bestellen Sie **AWS Direct Connect** für in sechs Monaten (erfordert die Bereitstellung einer dedizierten privaten Leitung), wobei die VPN als Backup-Pfad bleibt.
:::

:::warning Typische Fallen bei Bereitstellung und Konnektivität
- **Annehmen, AWS Direct Connect verschlüssele standardmäßig**: Direct Connect ist eine dedizierte private Leitung außerhalb des öffentlichen Internets, nicht automatisch verschlüsselt; nutzen Sie bei Bedarf VPN oder MACsec darüber.
- **Bereitstellungsmodelle mit Servicemodellen vermischen**: Cloud, Hybrid und On-Premises sind **Bereitstellungsmodelle**; IaaS, PaaS und SaaS sind **Servicemodelle**.
- **Ressourcenaufbewahrung beim Löschen eines Stacks übersehen**: Prüfen Sie jede `DeletionPolicy` und dienstspezifische Regeln, bevor Sie Löschen als Aufräumplan nutzen.
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.1) Prüfpunkte
- Ordnen Sie Zugriffsmethoden zu: **Console** (visuell einmalig), **CLI/CloudShell** (Terminal-Skripte), **SDKs** (Anwendungscode), **CloudFormation/CDK** (wiederholbare IaC-Templates, Stacks, Change Sets).
- Trennen Sie die drei **Bereitstellungsmodelle**: **Cloud**, **Hybrid** und **On-Premises (Private Cloud)**.
- Vergleichen Sie **AWS Site-to-Site VPN** (schnelles IPsec über Internet), **AWS Direct Connect** (dedizierte private Leitung, konstante Latenz, längere Vorlaufzeit) und **AWS Client VPN** (einzelne Remote-Laptops).
:::
