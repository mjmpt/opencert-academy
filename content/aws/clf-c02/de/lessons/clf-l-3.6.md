---
id: clf-l-3.6
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.6]
lang: de
title: "Speicher auf AWS: S3-Speicherklassen, EBS, EFS, FSx und Backups"
summary: "Objekt-, Block- und Dateispeicher, wie S3-Speicherklassen und Lebenszyklusregeln Kosten gegen Zugriffsgeschwindigkeit abwägen, und die hybriden Speicher- und Backup-Optionen."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Understanding and managing Amazon S3 storage classes (AWS documentation)"
    checked: 2026-11-24
    expect: ["S3 Standard", "S3 Intelligent-Tiering", "S3 Glacier Deep Archive", "S3 One Zone-IA"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
    title: "Managing the lifecycle of objects (AWS documentation)"
    checked: 2026-11-24
    expect: ["lifecycle"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/what-is-ebs.html
    title: "What is Amazon EBS? (AWS documentation)"
    checked: 2026-11-24
    expect: ["block storage"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes (AWS documentation)"
    checked: 2026-12-23
    expect: ["synchronously replicates", "standby replica"]
  - url: https://docs.aws.amazon.com/efs/latest/ug/whatisefs.html
    title: "What is Amazon Elastic File System? (AWS documentation)"
    checked: 2026-11-24
    expect: ["file system"]
  - url: https://docs.aws.amazon.com/fsx/latest/WindowsGuide/what-is.html
    title: "What is Amazon FSx for Windows File Server? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Windows File Server"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html
    title: "What is AWS Backup? (AWS documentation)"
    checked: 2026-11-24
    expect: ["centralize"]
  - url: https://docs.aws.amazon.com/filegateway/latest/files3/what-is-file-s3.html
    title: "What is Amazon S3 File Gateway? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Storage Gateway"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-versioning.html
    title: "get-bucket-versioning (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Returns the versioning state of a bucket"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html
    title: "get-bucket-lifecycle-configuration (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Returns the lifecycle configuration information set on the bucket"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Auflösung des Serverraums und 10-Jahres-Aufbewahrungsplan einer Kanzlei
Eine Anwaltskanzlei löst ihren Serverraum auf und benötigt vier Speichermuster plus zentrale Backups: (1) gescannte Verträge, die 30 Tage lang häufig, in den Monaten 2 bis 12 selten geöffnet und 10 Jahre archiviert werden, (2) persistenten Festplattenspeicher mit niedriger Latenz für eine Dokumentendatenbank auf EC2, (3) geteilte Windows-Laufwerke mit Erhalt der Active-Directory-SMB-Berechtigungen und (4) lokales Caching in Zweigstellen über langsame WAN-Leitungen. Die passende Zuordnung von Objekt-, Block-, Datei-, Hybrid- und Backup-Diensten hält den Speicher langlebig und wirtschaftlich.
:::

## Objekt-, Block- und Dateispeicher auf AWS

| Speicherkategorie | AWS-Dienst | Protokoll / Anbindung | Persistenz und Multi-AZ-Bereich | Einsatz in der Kanzlei |
|---|---|---|---|---|
| **Objekt** | **Amazon S3** | HTTPS-API (flache Buckets + Objektschlüssel) | Sehr hohe Haltbarkeit über mehrere AZs (außer One-Zone-Klassen) | Gescannte Verträge, Backups, Data Lakes, statische Websites |
| **Block (persistent)** | **Amazon EBS** | Ein Single-AZ-Volume wird an EC2 in derselben AZ angehängt | Bleibt beim Stoppen/Starten von EC2 erhalten. Snapshots können in eine andere Region kopiert werden. | Datenträger der EC2-Dokumentendatenbank (`gp3` SSD) |
| **Block (flüchtig)** | **EC2 Instance Store** | Physisch am Host befestigtes NVMe/SSD | **Temporär**: Daten gehen beim Stoppen oder Beenden verloren | Nur Scratch-Speicher und wegwerfbare Caches |
| **Datei (Linux NFS)** | **Amazon EFS** | Serverloses elastisches **NFS**-Dateisystem | Gleichzeitig von vielen Linux-Instanzen über mehrere AZs gemountet | Geteilte Linux-Web- oder App-Inhalte |
| **Datei (Windows / spezialisiert)** | **Amazon FSx** | **FSx for Windows File Server (SMB + AD)**, FSx for Lustre (HPC), NetApp ONTAP, OpenZFS | Verwaltete Multi-AZ-Dateisysteme | Geteilte Windows-Laufwerke mit nativen AD-NTFS-Rechten |
| **Hybrider Cache** | **AWS Storage Gateway** | **Amazon S3 File Gateway** stellt S3-Buckets als lokale SMB-/NFS-Freigaben mit Cache bereit | Verbindet lokale Büros mit S3 | Zweigstellen über langsame Leitungen |
| **Zentrales Backup** | **AWS Backup** | Einheitliche Tag-gesteuerte **Backup-Pläne** und Vaults für EBS, EFS, FSx, RDS, DynamoDB und S3 | Automatisierte Wiederherstellungspunkte über Regionen und Konten | Tägliche Sicherungsrichtlinie über Tag `backup=daily` |

Unterscheiden Sie bei Failover-Bewertungen Single-AZ-EBS von [Amazon EBS Multi-AZ Volumes](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html). Unterstützte `gp3`- und `io2`-Multi-AZ-Volumes replizieren synchron auf ein Standby in einer zweiten Availability Zone derselben Region. Das Standby bedient bis zum Failover keine Lese- oder Schreibvorgänge. Für Anwendungen, bei denen viele Linux-Clients über Zonen hinweg gleichzeitig auf dieselben Dateien zugreifen, prüfen Sie regionales Amazon EFS als gemeinsames Dateisystem.

## Die richtige Amazon-S3-Speicherklasse wählen

| S3-Speicherklasse | Zugriffsmuster | Abrufgeschwindigkeit | Wichtiger Prüfungsunterschied |
|---|---|---|---|
| **S3 Standard** | Häufig abgerufene aktive Daten | Millisekunden (keine Abrufgebühr) | Standard für aktuelle Scans (Tage 0 bis 30) |
| **S3 Intelligent-Tiering** | **Unbekannte oder wechselnde** Zugriffsmuster | Millisekunden (automatischer Wechsel) | Kleine Überwachungsgebühr; keine Abrufgebühr; optimiert Kosten automatisch |
| **S3 Standard-IA** | Seltener Zugriff, sofortiger Bedarf | Millisekunden (Gebühr pro abgerufenes GB) | Multi-AZ für seltene Zugriffe (Tage 30 bis 365) |
| **S3 One Zone-IA** | Seltene, **reproduzierbare** Daten | Millisekunden | Nur in **einer AZ** gespeichert (günstiger, Verlust bei AZ-Ausfall) |
| **S3 Express One Zone** | Heiße Daten mit ultraniedriger Latenz in einer AZ | Einstellige Millisekunden | Schnellste S3-Speicherklasse |
| **S3 Glacier Instant Retrieval** | Archiv ca. 1×/Quartal, **sofortiger** Bedarf | Millisekunden | Archivpreis mit sofortigem Abruf |
| **S3 Glacier Flexible Retrieval** | Selten gelesene Archive | **Minuten bis Stunden** | Ausgewogenes günstiges Archiv |
| **S3 Glacier Deep Archive** | Langfristige 7- bis 10-Jahres-Compliance | **Stunden** (üblicherweise 12 Stunden Standard) | **Günstigste S3-Speicherklasse** |

## Vertragsalterung mit S3-Lifecycle-Regeln automatisieren

**S3 Lifecycle**-Regeln wechseln Speicherklassen oder machen Objekte anhand von Filter und Objektalter für den Ablauf fällig. Dieses Trainingsbeispiel definiert Übergangszeiten für das Präfix `scans/`. Stimmen Sie Startevent der Aufbewahrung und Freigaberegeln mit dem Aktenverantwortlichen ab, bevor Sie ein Ablaufdatum hinzufügen. Für verpflichtenden Löschschutz prüfen Sie Versionsaufbewahrung oder Legal Hold mit [S3 Object Lock](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html).

```json
{
  "Rules": [
    {
      "ID": "contracts-storage-tiers",
      "Filter": { "Prefix": "scans/" },
      "Status": "Enabled",
      "Transitions": [
        { "Days": 30,  "StorageClass": "STANDARD_IA" },
        { "Days": 365, "StorageClass": "DEEP_ARCHIVE" }
      ]
    }
  ]
}
```

```bash
aws s3api get-bucket-versioning \
  --bucket oca-training-archive-example \
  --query '{Status:Status}' \
  --region eu-west-1 \
  --output json
```

## Speicherkontrollen lesen, ohne den Bucket zu verändern

Das Ticket für Rechtsakten fordert Belege, dass Versionierung und Lebenszyklusregeln konfiguriert sind; eine Prüfung beginnt aber immer mit reinen Leseanfragen. Die folgende zweistufige lokale Übung nutzt AWS-CLI-v2-Lesebefehle. Bucket-Name und Ausgaben sind simulierte Trainingsfixtures, kein echter Kunden-Bucket. Der erste Aufruf prüft, ob die Versionierung aktiviert ist. Der zweite liest nur ID, Status, Präfix und Übergangsdetails der Lifecycle-Regel, damit das Team sie mit dem Aufbewahrungsticket abgleichen kann.

```oca-lab
{
  "id": "clf-l-3-6-s3-retention-readonly-terminal",
  "type": "terminal",
  "title": "Nachweise zu Versionierung und Lifecycle inspizieren",
  "prompt": "Prüfen Sie den Versionierungsstatus des Trainingsarchiv-Buckets und danach seinen Lifecycle-Übergang. Schreiben, löschen oder ändern Sie keine Bucket-Konfiguration.",
  "trademark": "Illustratives lokales AWS-CLI-Fixture basierend auf der AWS-CLI-Dokumentation. Amazon Web Services und AWS sind Marken von Amazon.com, Inc. oder seinen verbundenen Unternehmen. OpenCert Academy ist nicht mit Amazon Web Services verbunden und wird nicht von AWS unterstützt.",
  "promptText": "aws-cloudshell$",
  "hostTitle": "AWS CloudShell schreibgeschützte Speicherprüfung",
  "envBadge": "Simuliertes lokales Fixture",
  "welcome": "Trainingsarchiv-Fixture. Bucket: oca-training-archive-example. Diese Simulation sendet keine AWS-Anfrage und verändert keinen Bucket-Status.",
  "helpText": "Meilenstein 1 liest die Versionierung. Meilenstein 2 liest die Lifecycle-Regeln. Eine Übergangsregel beweist noch kein erfolgreiches Backup oder Restore.",
  "tasks": [
    {
      "id": "read-versioning-state",
      "prompt": "Meilenstein 1: Rufen Sie den Versionierungs-Status für genau den Trainings-Bucket ab.",
      "hint": "aws s3api get-bucket-versioning --bucket oca-training-archive-example --query '{Status:Status}' --region eu-west-1 --output json",
      "accept": [
        "^aws s3api get-bucket-versioning --bucket oca-training-archive-example --query '\\{Status:Status\\}' --region eu-west-1 --output json$"
      ],
      "output": "{\n  \"Status\": \"Enabled\"\n}",
      "success": "Die Versionierung ist in der simulierten Antwort aktiviert. Das kann ältere Objektversionen nach einem Überschreiben erhalten, beweist aber weder einen getesteten Restore noch ein separates Backup.",
      "diagnostics": [
        {
          "match": "^aws s3api put-bucket-versioning",
          "why": "Dieses Ticket fordert reine Lesebelege. Ändern Sie die Versionierungskonfiguration des Buckets nicht."
        },
        {
          "match": "^aws s3api get-bucket-versioning",
          "why": "Behalten Sie den exakten Trainings-Bucket, die Status-Projektion und die Region aus dem Hinweis bei."
        },
        {
          "match": "^aws s3api get-bucket-lifecycle-configuration",
          "why": "Die Versionierung ist der aktive erste Meilenstein. Lesen Sie zuerst deren Status, bevor Sie die Lifecycle-Regel inspizieren."
        }
      ]
    },
    {
      "id": "read-lifecycle-rule",
      "prompt": "Meilenstein 2: Listen Sie nach der Versionierungsprüfung ID, Status, Präfix und Übergang der konfigurierten Lifecycle-Regel desselben Buckets auf.",
      "hint": "aws s3api get-bucket-lifecycle-configuration --bucket oca-training-archive-example --query 'Rules[].{Id:ID,State:Status,Prefix:Filter.Prefix,Transitions:Transitions}' --region eu-west-1 --output json",
      "accept": [
        "^aws s3api get-bucket-lifecycle-configuration --bucket oca-training-archive-example --query 'Rules\\[\\]\\.\\{Id:ID,State:Status,Prefix:Filter\\.Prefix,Transitions:Transitions\\}' --region eu-west-1 --output json$"
      ],
      "output": "[\n  {\n    \"Id\": \"archive-compliance-logs\",\n    \"State\": \"Enabled\",\n    \"Prefix\": \"logs/\",\n    \"Transitions\": [\n      {\n        \"Days\": 90,\n        \"StorageClass\": \"GLACIER\"\n      }\n    ]\n  }\n]",
      "success": "Die simulierte Regel gilt für das Präfix logs/ und verschiebt passende Objekte nach 90 Tagen. Bestätigen Sie vor jeder Änderung, dass Präfix und Frist zur genehmigten Aufbewahrungsrichtlinie passen.",
      "diagnostics": [
        {
          "match": "^aws s3api get-bucket-versioning",
          "why": "Die Versionierungsabfrage ist bereits abgeschlossen. Fahren Sie mit der Lifecycle-Abfrage desselben Trainings-Buckets fort."
        },
        {
          "match": "^aws s3api put-bucket-lifecycle-configuration",
          "why": "Diese Übung ist eine Inspektion, keine Konfigurationsänderung. Nutzen Sie die get-Operation zum Lesen der aktuellen Regel."
        },
        {
          "match": "^aws s3api get-bucket-lifecycle-configuration",
          "why": "Behalten Sie den exakten Bucket, die Präfix-Projektion und das Ausgabeformat bei, damit die Regel gegen das Ticket geprüft werden kann."
        }
      ]
    }
  ]
}
```

Ein aktivierter Übergang nach `GLACIER` ist nicht dasselbe wie ein abgeschlossener Backup-Job. Lifecycle verwaltet Speicherklassenübergänge und Objekt-Ablauf. AWS Backup verwaltet Backup-Pläne und Wiederherstellungspunkte für unterstützte Dienste. Versionierung kann frühere Objektversionen beim Überschreiben erhalten, doch Administratoren müssen weiterhin Aufbewahrungsfristen, Rechte und Lifecycle-Aktionen abstimmen. Eine Restore-Übung sollte einen freigegebenen Wiederherstellungspunkt in eine isolierte Umgebung zurückspielen, Objekt und Zugriffsrechte prüfen und die Dauer festhalten. Testen Sie niemals durch Überschreiben des produktiven Vertrags-Buckets.

Ordnen Sie die rechtliche Anforderung der passenden Klasse und Abruferwartung zu, bevor Sie den Preis optimieren. Häufig geöffnete Scans starten in S3 Standard. Bei unsicherem Zugriffsmuster kommt S3 Intelligent-Tiering mit eigenen Überwachungs- und Archivoptionen infrage. Ein Dokument, das in Sekunden benötigt wird, gehört nicht in eine Klasse mit Minuten- oder Stundenwiederherstellung. One Zone-IA eignet sich nur für reproduzierbare Daten, bei denen das Einzel-AZ-Risiko tragbar ist, nicht für die einzige Kopie eines unterschriebenen Vertrags.

Auch das Lifecycle-Beispiel bedarf einer Richtlinienprüfung. Das Fixture verschiebt Objekte unter `logs/` nach 90 Tagen; es bildet keine zehnjährige Vertragsaufbewahrung ab. Eine produktive Regel muss das richtige Präfix oder Tag und den freigegebenen Zeitplan treffen. Prüfen Sie vor Aktivierung des Ablaufs Legal Holds und Fristen mit dem Aktenverantwortlichen. Kontrollieren Sie in versionierten Buckets das Zusammenspiel aus aktuellem und nicht-aktuellem Versionsablauf. Dokumentieren Sie Freigeber, Übergangszeitpunkte und die geplante Restore-Stichprobe.

Passen Sie zuletzt die Speicherschnittstelle an die Nutzung durch die Clients an. EBS ist an Compute angebundener Blockspeicher für Datenbanken, kein geteiltes Windows-Laufwerk. EFS liefert gemeinsames NFS für Linux-Clients. FSx for Windows File Server bietet SMB und Active-Directory-Integration für Windows-ACLs und gewohnte Freigaben. S3 ist eine Objekt-API, kein standardmäßig eingehängtes POSIX-Dateisystem. Storage Gateway kann S3-gestützte Dateien für Zweigstellen cachen, wobei WAN-Ausfälle und Cache-Größe zu testen sind. AWS Backup bündelt unterstützte Backup-Pläne; Dienstabdeckung, Aufbewahrung, Vault-Kontrollen und Restore-Rechte bleiben dennoch prüfpflichtig.

:::predict Prüfen Sie vor dem Aufdecken: Ein Team benötigt ein gemeinsames Dateisystem, das gleichzeitig von 15 **Windows**-EC2-Instanzen über **SMB** mit **Active-Directory-Berechtigungen** gemountet wird, UND eine S3-Speicherklasse für Daten mit **völlig unvorhersehbarem** Zugriffsmuster. Nennen Sie beide exakten AWS-Dienste.
**1. Amazon FSx for Windows File Server** (verwaltete SMB-Dateifreigaben mit nativer Active-Directory-Integration; **Amazon EFS** ist nur für Linux NFS). **2. Amazon S3 Intelligent-Tiering** (verschiebt Objekte automatisch zwischen Zugriffsebenen, wenn sich das Zugriffsmuster ändert).
:::

:::warning Typische Prüfungsfallen bei AWS-Speicher
- **Persistente Daten auf EC2 Instance Store speichern**: Instance Store ist flüchtig und geht beim Stoppen oder Beenden verloren; nutzen Sie **Amazon EBS** für persistente Blockdatenträger.
- **EFS für Windows-SMB-Freigaben wählen**: EFS spricht NFS für Linux; nutzen Sie **Amazon FSx for Windows File Server** für Windows-SMB/AD-Freigaben.
- **Unersetzliche Daten in S3 One Zone-IA ablegen**: One Zone-IA liegt in nur einer Availability Zone; nutzen Sie es nur für leicht reproduzierbare Daten (z. B. Vorschaubilder).
- **Millisekunden-Lesezugriff von Glacier Deep Archive erwarten**: Deep Archive braucht Stunden zur Wiederherstellung; wählen Sie **S3 Glacier Instant Retrieval** für sofortigen Archivzugriff.
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.6) Prüfpunkte
- Unterscheiden Sie S3-Objektspeicher, persistenten EBS-Blockspeicher, temporären EC2 Instance Store sowie gemeinsame Dateisysteme wie Amazon EFS und Amazon FSx for Windows File Server.
- Beherrschen Sie die **S3-Speicherklassen**: **Intelligent-Tiering** (unbekannt/wechselnd), **One Zone-IA** (reproduzierbar), **Glacier Instant** (Archiv in ms), **Glacier Flexible** (Minuten bis Stunden) und **Glacier Deep Archive** (günstigste Klasse, Stunden).
- Kennen Sie **S3 Lifecycle** (Übergänge + Ablauf), **AWS Storage Gateway / S3 File Gateway** (hybrider lokaler Cache zu S3) und **AWS Backup** (zentralisierte Backup-Pläne über Dienste hinweg).
:::
