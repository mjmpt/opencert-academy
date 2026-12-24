---
id: clf-l-2.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.1]
lang: de
title: "Das AWS Shared Responsibility Model: Sicherheit der Cloud, Sicherheit in der Cloud"
summary: "Was AWS absichert, was der Kunde absichert, wie sich die Grenze zwischen Amazon EC2, Amazon RDS, AWS Lambda und Amazon S3 verschiebt und welche Kontrollen geteilt sind."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-risk-and-compliance/shared-responsibility-model.html
    title: "Shared responsibility model (AWS Risk and Compliance whitepaper)"
    checked: 2026-11-24
    expect: ["security of the cloud", "security in the cloud"]
  - url: https://aws.amazon.com/compliance/shared-responsibility-model/
    title: "Shared Responsibility Model (AWS compliance page)"
    checked: 2026-11-24
    expect: ["Security in the Cloud"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/sec-shared-responsibility.html
    title: "The shared responsibility model for security (AWS Well-Architected)"
    checked: 2026-12-24
    expect: ["guest operating system", "database engine", "Customers are responsible for managing their data"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/runtime-management-configure-settings.html
    title: "Managing Lambda runtime updates (AWS Lambda Developer Guide)"
    checked: 2026-12-24
    expect: ["Auto runtime update mode", "publishing updated base images"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_WorkingWithAutomatedBackups.BackupRetention.html
    title: "Backup retention period (Amazon RDS User Guide)"
    checked: 2026-12-24
    expect: ["backup retention period", "can't disable automated backups"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/default-bucket-encryption.html
    title: "Configuring default encryption (Amazon S3 User Guide)"
    checked: 2026-12-24
    expect: ["new objects are automatically encrypted", "AWS Key Management Service"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Auftakt zum Sicherheitsaudit eines Fintech-Startups
Ein externer Prüfer stellt einem Fintech-Startup drei präzise Fragen: *Wer patcht das Linux-Betriebssystem auf Ihren Amazon-EC2-Webservern? Wer patcht die PostgreSQL-Engine auf Amazon RDS? Wer steuert, ob Ihr Amazon-S3-Bucket mit Kontoauszügen öffentlich erreichbar ist?* Die Antwort „AWS kümmert sich um Sicherheit“ fällt sofort durch; jede Antwort folgt direkt aus dem **AWS Shared Responsibility Model**.
:::

## Sicherheit DER Cloud (AWS) gegen Sicherheit IN der Cloud (Kunde)

AWS teilt Cloud-Sicherheit klar in zwei Hälften:
- **AWS verantwortet die Sicherheit DER Cloud**: physischer Schutz und Klimatisierung der Rechenzentren, Hardware (Server, Festplatten, Router), globale Infrastruktur (Regionen, AZs, Edge Locations), Virtualisierungs-Hypervisoren und Softwareebenen verwalteter Dienste.
- **Der Kunde verantwortet die Sicherheit IN der Cloud**: Klassifizierung und Verschlüsselungswahl für Kundendaten, **IAM**-Benutzer, Rollen und MFA, Netzwerk-Firewallregeln (Security Groups und Network ACLs), Gastbetriebssysteme auf EC2, Anwendungscode und Einstellungen für öffentlichen Zugriff.

```oca-walkthrough
{
  "id": "clf-l-2-1-shared-resp-flow",
  "mode": "flow",
  "platform": "AWS Shared Responsibility Model",
  "title": "Wie sich Sicherheit DER Cloud vs. Sicherheit IN der Cloud über AWS-Dienste verschiebt",
  "caption": "Von Amazon EC2 über RDS zu Lambda und S3 übernimmt AWS immer mehr Schichten des Stacks, aber Kundendaten, IAM-Zugriffe und Verschlüsselungswahl bleiben IMMER in der Verantwortung des Kunden.",
  "trademark": "Originales Architekturdiagramm von OpenCert Academy auf Basis der AWS-Dokumentation. Amazon Web Services und AWS sind Marken von Amazon.com, Inc. oder seinen verbundenen Unternehmen. OpenCert Academy ist nicht mit Amazon Web Services verbunden und wird nicht von AWS unterstützt.",
  "nodes": [
    { "id": "ec2", "role": "Infrastruktur (IaaS)", "label": "Amazon EC2" },
    { "id": "rds", "role": "Verwaltete DB", "label": "Amazon RDS" },
    { "id": "lam", "role": "Serverless", "label": "AWS Lambda" },
    { "id": "s3", "role": "Abstrahierter Speicher", "label": "Amazon S3" }
  ],
  "edges": [
    { "from": "ec2", "to": "rds", "label": "AWS übernimmt OS + DB-Engine" },
    { "from": "rds", "to": "lam", "label": "AWS übernimmt Runtime + Skalierung" },
    { "from": "lam", "to": "s3", "label": "AWS übernimmt Speicherschicht" }
  ],
  "steps": [
    {
      "label": "1. Amazon EC2: Der Kunde patcht das Gast-OS und konfiguriert Security Groups",
      "note": "AWS sichert das physische Rechenzentrum, die Host-Hardware und den Hypervisor. Der Kunde patcht das Linux-/Windows-Gast-OS, konfiguriert Security Groups, verwaltet IAM und verschlüsselt Daten.",
      "activeNodes": ["ec2"],
      "states": { "ec2": "Gast-OS = Kunde" },
      "badge": "Höchste Flexibilität, größter Betriebsanteil beim Kunden"
    },
    {
      "label": "2. Amazon RDS: AWS patcht Host-OS und DB-Engine in Ihrem Wartungsfenster",
      "note": "AWS führt Engine-Updates und aktivierte automatisierte Backups durch. Der Kunde prüft Wartungsfenster und Backup-Aufbewahrung, testet Restores und verantwortet Datenbankbenutzer, Security Groups, Verschlüsselung und Daten.",
      "activeNodes": ["ec2", "rds"],
      "activeEdge": "ec2->rds",
      "states": { "rds": "DB-Engine = AWS" },
      "badge": "DB-Firewallregeln, Verschlüsselung und Benutzer bleiben beim Kunden"
    },
    {
      "label": "3. AWS Lambda: AWS wartet die Plattform und verwaltete Runtimes",
      "note": "AWS betreibt die zugrunde liegenden Hosts. Diese Funktion nutzt eine verwaltete Runtime im Auto-Modus. Bei containerbasierten Funktionen erstellt und deployt der Verantwortliche ein aktualisiertes Image neu. Code, Abhängigkeiten, IAM und Daten bleiben Kundenverantwortung.",
      "activeNodes": ["rds", "lam"],
      "activeEdge": "rds->lam",
      "states": { "lam": "Code & IAM = Kunde" },
      "badge": "Keine Server zu patchen, Code und IAM-Rechte bleiben aber bei Ihnen"
    },
    {
      "label": "4. Amazon S3: Der Kunde verantwortet Bucket-Policies, Block Public Access und Daten",
      "note": "AWS betreibt den Speicher und verschlüsselt neue Objekte im Ruhezustand. Der Kunde prüft S3 Block Public Access und Bucket-Policies, wählt benötigte AWS-KMS-Schlüssel aus und klassifiziert die Daten.",
      "activeNodes": ["lam", "s3"],
      "activeEdge": "lam->s3",
      "states": { "s3": "Daten & Zugriff = IMMER Kunde" },
      "badge": "Daten, Zugriff (IAM) und Verschlüsselungswahl gehen NIE an AWS über"
    }
  ]
}
```

## Geerbte, geteilte und kundenspezifische Kontrollen

| Kontrollkategorie | Bedeutung | Konkrete AWS-Prüfungsbeispiele |
|---|---|---|
| **Geerbte Kontrollen** | Kontrollen, die der Kunde zu 100 % von AWS übernimmt (nachgewiesen über **AWS-Artifact**-Berichte) | Zutrittskarten, Sicherheitskräfte, Klimatisierung, physische Vernichtung von Datenträgern |
| **Geteilte Kontrollen** | Sowohl AWS als auch der Kunde wenden die Kontrolle auf ihrer jeweiligen Ebene an | **Patch-Management** (AWS patcht Hosts; Sie patchen das EC2-Gast-OS), **Konfigurationsmanagement**, **Sensibilisierung und Schulung** |
| **Kundenspezifische Kontrollen** | Alleinige Verantwortung des Kunden innerhalb seiner Anwendung und seines Kontos | Datenklassifizierung, S3 Block Public Access, IAM-Policies, Sicherheit des Anwendungscodes |

Prüfen Sie den kontoweiten Schutz vor öffentlichem S3-Zugriff sauber als Audit-Nachweis:

```bash
aws s3control get-public-access-block --account-id 111122223333
```

:::predict Prüfen Sie vor dem Aufdecken: Ein Ingenieur stellt eine **Amazon-EC2**-Instanz mit Ubuntu und eine **Amazon-RDS**-Instanz mit PostgreSQL bereit. Wer ist dafür zuständig, Linux-Sicherheitspatches auf der EC2-Instanz einzuspielen, und wer spielt PostgreSQL-Engine-Patches auf der RDS-Instanz ein?
**1. Der Kunde** patcht das Ubuntu-Gast-OS auf **Amazon EC2** (Sicherheit *in* der Cloud). **2. AWS** spielt PostgreSQL-Engine-Patches auf **Amazon RDS** während des vom Kunden gewählten Wartungsfensters ein (Sicherheit *der* Cloud).
:::

:::warning Typische Prüfungsfallen beim Shared Responsibility Model
- **Annehmen, AWS patche EC2-Gastbetriebssysteme**: AWS endet bei EC2 am Hypervisor; das Patchen des Gast-OS liegt immer beim Kunden.
- **S3-Zugriffseinstellungen als AWS-Pflicht ansehen**: Bucket-Policies und Block Public Access sind reine Kundenkonfiguration.
- **Geteilte Kontrollen vergessen**: **Patch-Management**, **Konfigurationsmanagement** und **Sensibilisierung und Schulung** betreffen immer sowohl AWS als auch den Kunden.
:::

:::exam-lens CLF-C02 Domain 2 (clf-2.1) Prüfpunkte
- Verwenden Sie die exakten Begriffe: **AWS = Sicherheit DER Cloud** (physisch, Hardware, globale Infrastruktur, Hypervisor, verwaltete Dienstschicht); **Kunde = Sicherheit IN der Cloud** (Daten, IAM, Gast-OS, Security Groups/NACLs, Verschlüsselungswahl).
- Kennen Sie die **drei geteilten Kontrollen**: **Patch-Management**, **Konfigurationsmanagement** sowie **Sensibilisierung und Schulung**.
- Merken Sie sich: **Kundendaten**, **IAM-Zugriff** und **Verschlüsselungswahl** bleiben bei jedem AWS-Dienst in Kundenverantwortung.
:::


## Die Verantwortungsgrenze auf vier Dienste anwenden

Bestimmen Sie die Grenze anhand von Workload und Diensttyp. Der Dienstname allein entbindet den Kunden nicht von eigenen Aufgaben.

| Prüfpunkt | AWS-Verantwortung | Kundenverantwortung | Nützlicher Nachweis |
|---|---|---|---|
| Amazon EC2 | Physische Gebäude, Host-Hardware, Netzwerk und Virtualisierung | Linux-/Windows-Gast-Patching, Anwendungspakete, Security-Group-Regeln, IAM-Zugriff und Daten | Aktuelles Patch-Inventar, freigegebener Inbound-Zugriff, zugewiesene Workload-Rolle und Verschlüsselungseinstellung |
| Amazon RDS | Zugrunde liegende Infrastruktur, Host-Betriebssystem und Wartung der verwalteten Datenbank-Engine | Datenbankbenutzer und Rechte, Daten, Netzwerkregeln, Verschlüsselungswahl und Wahl des Wartungsfensters | Engine-Version und Wartungsfenster, Prüfung der Datenbankbenutzer, Security-Group-Umfang und Verschlüsselungsstatus |
| AWS Lambda | Zugrunde liegende Server, Betriebssystem und verwaltete Ausführungsplattform | Funktionscode, Trigger-Konfiguration, Berechtigungen der Ausführungsrolle, Anwendungsdaten und unterstützte Einstellungen | Trigger-Umfang, Rollen-Policy, Code-Release-Datensatz und getestete Ein-/Ausgabe |
| Amazon S3 | Infrastruktur des Speicherdienstes und Haltbarkeitsmechanismen | Datenklassifizierung, Objektzugriff, Bucket-Policy, Block Public Access und Verschlüsselungskonfiguration | Prüfung von Bucket-Policy und öffentlichem Zugriff, Verschlüsselungsstatus und freigegebener Objektzugriff |

Diese Tabelle ist eine Entscheidungshilfe, keine Haftungsübertragung. Bei RDS verwaltet AWS Engine-Plattform und Wartungsprozess, aber der Kunde verwaltet weiterhin Datenbankbenutzer und Inhalte. Ein Wartungsfenster ist eine Terminentscheidung des Kunden, keine Erlaubnis, ein verfügbares Update zu ignorieren. Bei EC2 verwaltet der Kunde das Gastbetriebssystem, obwohl AWS den Hypervisor betreibt. Die Installation eines Monitoring-Agenten oder Pakets verlagert die Gastwartung nicht zu AWS.

Dokumentieren Sie bei Lambda den Runtime-Update-Modus oder den Container-Image-Digest zusammen mit dem Code-Release. „Serverless“ beschreibt bei Lambda die Infrastrukturarbeit, die AWS übernimmt. Es bedeutet nicht, dass Kundencode, Ausführungsrolle, Event-Source-Berechtigungen, Abhängigkeiten oder Ausgabedaten in AWS-Verantwortung übergehen. Eine zu weit gefasste Ausführungsrolle kann dieselben Daten offenlegen, auch wenn der Code auf voll verwalteter Infrastruktur läuft. Bei S3 entscheidet die Infrastruktur-Haltbarkeit nicht darüber, ob ein Kundenobjekt öffentlich sein darf oder wer es lesen darf. Zugriff und Datenklassifizierung bleiben Kundenentscheidungen.

Listen Sie vor dem Fintech-Audit jede Kontrolle nach Ressource und Verantwortlichem auf. Benennen Sie für EC2 das Team für Gast-Patches und den Freigeber für eingehende Security-Group-Regeln. Halten Sie für RDS das Wartungsfenster und den Datenbankadministrator fest, der Berechtigungen prüft. Dokumentieren Sie für Lambda Code- und Ausführungsrollen-Verantwortliche. Benennen Sie für S3 den Datenverantwortlichen und den Prüfer für öffentlichen Zugriff. Eine mit „AWS“ markierte Kontrolle ohne dienstspezifischen Nachweispfad genügt im Audit nicht.

Reine Leseprüfungen stützen dieses Review, haben aber jeweils einen begrenzten Umfang. Die oben gezeigte kontoweite Abfrage für S3 Block Public Access meldet die Kontoeinstellung, nicht jede Bucket-Policy, jeden Access Point oder jede Workload-Identität. Eine erfolgreiche Antwort beweist, dass der Aufrufer diese Einstellung in diesem Moment lesen konnte. Sie belegt nicht, dass jeder Datenpfad privat ist oder kein Benutzer über einen anderen autorisierten Weg zugreifen kann. Notieren Sie Konto und Region, vergleichen Sie ressourcenbezogene Einstellungen und ordnen Sie das Ergebnis dem richtigen Kontrollverantwortlichen zu.

Das Modell umfasst auch geteilte Kontrollen. AWS patcht und wartet seine Infrastruktur; der Kunde aktualisiert Gastsysteme auf EC2. AWS konfiguriert seine Infrastruktur; der Kunde konfiguriert Datenbank und Anwendung. AWS schult seine Beschäftigten; der Kunde schult seine Mitarbeiter. Diese Beispiele zeigen eine geteilte Kategorie mit getrennten Umsetzungsebenen, keine gemeinsam ausgeführte Einzelaktion. Wenn eine Frage nach einer konkreten Aufgabe fragt, bestimmen Sie zuerst Ebene und Dienst.

### Änderungen prüfen, ohne mehr als den Beleg zu behaupten

Für das nächste vierteljährliche Kontrollreview exportiert der Dienstverantwortliche das freigegebene Ressourceninventar und wählt je ein Beispiel pro Dienst. Das Infrastrukturteam zeichnet das EC2-Patchprotokoll ab und bestätigt, dass die Security Group nur den erforderlichen Anwendungszugriff zulässt. Der Datenbankverantwortliche dokumentiert RDS-Engine-Version, Wartungsfenster, Benutzerprüfung und Verschlüsselungswahl. Der Anwendungsverantwortliche vermerkt die eingesetzte Lambda-Version, zulässige Trigger und Aktionen der Ausführungsrolle. Der Datenverantwortliche prüft Bucket-Policy, Block Public Access und eine Stichprobe freigegebener Datenpfade. Jeder Nachweis nennt Konto, Region, Ressourcenkennung, Beobachtungszeitpunkt und Prüfer.

Fehlt ein EC2-Patch, ist der erste Ansprechpartner das Kundenteam für das Gastbetriebssystem. Steht eine RDS-Wartung an, stimmt der Dienstverantwortliche Zeitplan und möglichen Neustart mit dem Datenbankverantwortlichen ab. Besitzt eine Lambda-Rolle eine unerwartete Aktion, prüft der Funktionsverantwortliche Vertrauensstellung und Berechtigungsrichtlinie getrennt. Ist ein S3-Objekt unerwartet erreichbar, prüfen Sie IAM-Policy, Bucket-Policy, Access Point und Block-Public-Access-Einstellungen, statt anzunehmen, die AWS-Speicherinfrastruktur könne Ihre Zielgruppe bestimmen.

Diese Belege helfen dem Prüfer außerdem, einen Betriebsfehler von einer unklaren Kontrollzuständigkeit zu unterscheiden. AWS-Sicherheitsmaßnahmen für Gebäude und Virtualisierung lassen sich über AWS Artifact und Assurance-Unterlagen belegen. Patch-Inventar, IAM-Review, Verschlüsselungskonfiguration und Datenklassifizierung stammen aus den eigenen Konten und Verfahren des Kunden. Ein Bericht für die eine Seite des Modells schließt keine offene Kontrolle auf der anderen Seite. Der verantwortliche Eigentümer sollte jeden Nachweis erst akzeptieren, wenn Zeitraum und Ressourcenbereich genau zur Audit-Frage passen.
