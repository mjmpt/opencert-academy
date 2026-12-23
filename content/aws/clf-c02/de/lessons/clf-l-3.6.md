---
id: clf-l-3.6
exam: clf-c02
lang: de
title: "Speicher auf AWS: S3-Speicherklassen, EBS, EFS, FSx und Backups"
summary: "Objekt-, Block- und Dateispeicher, wie S3-Speicherklassen und Lifecycle-Regeln Kosten gegen Zugriffsgeschwindigkeit abwägen sowie die Optionen für hybriden Speicher und Backups."
---

## Szenario

Eine Anwaltskanzlei löst ihren Serverraum auf. Sie speichert eingescannte Verträge, die Anwälte im ersten Monat häufig öffnen, danach selten und nach einem Jahr fast nie mehr, aber die Kanzlei muss sie zehn Jahre lang aufbewahren. Ihre Dokumentenmanagement-Anwendung soll auf EC2 laufen und benötigt einen schnellen Datenträger für ihre Datenbank. Windows-Benutzer wünschen sich ein gemeinsames Netzlaufwerk mit denselben Ordnerberechtigungen wie bisher. Zwei Zweigstellen mit langsamen Leitungen benötigen lokalen Zugriff auf aktuelle Dateien. Der IT-Leiter erhält ein Ticket: „Ein Speicherdienst pro Bedarf, ein Kostenplan für die Verträge und ein Backup-Plan, der alles abdeckt.“

## Was Sie wissen müssen

### Drei Arten von Speicher

| Art | Wie Daten gespeichert werden | AWS-Dienste | Zugriff |
|---|---|---|---|
| **Objektspeicher** | Vollständige Objekte mit Metadaten in einem flachen Bucket | **Amazon S3** | HTTP-API, von überall mit Berechtigung |
| **Blockspeicher** | Blöcke fester Größe auf einem Volume, wie bei einer Festplatte | **Amazon EBS**, Instance Store | An eine EC2-Instance angehängt |
| **Dateispeicher** | Dateien und Ordner in einem gemeinsamen Dateisystem | **Amazon EFS**, **Amazon FSx** | Von vielen Servern über NFS oder SMB eingebunden |

### Amazon S3

**Amazon Simple Storage Service (Amazon S3)** speichert Objekte in **Buckets**. Jedes Objekt besitzt einen Schlüssel (seinen Namen), die Daten und Metadaten. S3 skaliert ohne Grenzen, die Sie vorab planen müssten, und ist durch redundante Datenspeicherung auf sehr hohe Haltbarkeit ausgelegt. Der Dienst wird für Backups, Data Lakes, statische Websites, Medien und Anwendungsdateien genutzt. Der Zugriff wird über IAM-Richtlinien, Bucket-Richtlinien und Block-Public-Access-Einstellungen gesteuert.

### S3-Speicherklassen

| Klasse | Am besten geeignet für | Hinweis |
|---|---|---|
| **S3 Standard** | Häufig abgerufene Daten | Keine Abrufgebühr |
| **S3 Intelligent-Tiering** | Unbekannte oder wechselnde Zugriffsmuster | Verschiebt Objekte automatisch zwischen Zugriffsebenen |
| **S3 Standard-IA** | Selten abgerufene Daten, die schnell lesbar sein müssen | Niedrigerer Speicherpreis, Abrufgebühr |
| **S3 One Zone-IA** | Selten abgerufene, neu erstellbare Daten | Speicherung nur in einer Availability Zone |
| **S3 Express One Zone** | Sehr geringe Latenz für häufig genutzte Daten in einer AZ | Hochleistungsklasse |
| **S3 Glacier Instant Retrieval** | Archivdaten, die etwa einmal pro Quartal gelesen und in Millisekunden benötigt werden | Archivpreis, sofortiger Zugriff |
| **S3 Glacier Flexible Retrieval** | Selten gelesene Archive, bei denen Minuten bis Stunden akzeptabel sind | Niedrige Kosten |
| **S3 Glacier Deep Archive** | Langzeitaufbewahrung mit ein bis zwei Zugriffen pro Jahr, Stunden akzeptabel | Niedrigste Kosten |

### S3 Lifecycle

**S3 Lifecycle**-Regeln verschieben Objekte mit zunehmendem Alter in günstigere Klassen (**Transition Actions**) und löschen sie, wenn sie nicht mehr benötigt werden (**Expiration Actions**). Regeln können für einen ganzen Bucket, ein Präfix oder Objekte mit einem Tag gelten. So funktioniert der Vertragsplan, ohne dass jemand Dateien von Hand verschieben muss.

### Amazon EBS und Instance Store

**Amazon Elastic Block Store (Amazon EBS)** stellt Blockspeicher-Volumes für EC2-Instances bereit. Ein Single-AZ-Volume wird an eine EC2-Instance in derselben Availability Zone angehängt. EBS Multi-AZ repliziert unterstützte gp3- und io2-Volumes synchron in eine zweite Zone derselben Region. Die Standby-Replik bedient erst nach dem Failover Lese- und Schreibzugriffe. Es behält seine Daten, wenn die Instance gestoppt wird. **Snapshots** sind zeitpunktbezogene Backups eines Volumes, die von AWS gespeichert werden und die Sie in andere Regionen kopieren können. Volume-Typen unterscheiden sich in Leistung und Preis, von General-Purpose-SSD bis zu Provisioned-IOPS-SSD für anspruchsvolle Datenbanken.

**Instance Store** ist temporärer Speicher, der physisch mit dem Host verbunden ist. Seine Daten gehen verloren, wenn die Instance gestoppt oder beendet wird. Verwenden Sie ihn nur für Caches und temporäre Arbeitsdaten.

### Dateispeicher: Amazon EFS und Amazon FSx

- **Amazon EFS** ist ein serverloses, elastisches Dateisystem für Linux-Workloads über NFS. Viele Instances in verschiedenen Availability Zones können es gleichzeitig einbinden, und es wächst und schrumpft automatisch.
- **Amazon FSx** bietet vollständig verwaltete Dateisysteme auf Basis bekannter Dateisysteme: **FSx for Windows File Server** (SMB, Active-Directory-Integration, Windows-Berechtigungen), **FSx for Lustre** (High-Performance Computing), **FSx for NetApp ONTAP** und **FSx for OpenZFS**.

### Hybrider Speicher: AWS Storage Gateway

**AWS Storage Gateway** ermöglicht lokalen Anwendungen den Zugriff auf Cloud-Speicher. **Amazon S3 File Gateway** stellt S3-Buckets im Büro als NFS- oder SMB-Dateifreigabe bereit, mit einem lokalen Cache für aktuelle Dateien. Andere Gateway-Typen bedienen Volumes und virtuelle Band-Backups.

### Backups: AWS Backup

**AWS Backup** zentralisiert und automatisiert Backups über Dienste wie EBS, EFS, FSx, RDS, DynamoDB und S3 hinweg. Ein **Backup Plan** legt Zeitplan, Aufbewahrung und Kopierregeln fest, und Sie weisen Ressourcen per Tag zu. Backup Vaults bewahren die Wiederherstellungspunkte auf, und Sie können sie in eine andere Region oder ein anderes Konto kopieren.

## So funktioniert es in der Praxis

Der IT-Leiter erstellt den Speicherplan.

```text
Bedarf                        Dienst                          Einstellung
Eingescannte Verträge         Amazon S3 Bucket contracts-prod Lifecycle-Regel unten
Datenbank-Datenträger         Amazon EBS gp3 Volume           Verschlüsselt, tägliche Snapshots
Windows-Netzlaufwerk          FSx for Windows File Server     In das AD der Kanzlei eingebunden,
                                                              Multi-AZ-Bereitstellung
Zweigstellen                  Amazon S3 File Gateway          SMB-Freigabe, lokaler Cache
Backups                       AWS Backup                      Plan nach Tag backup=daily
```

### Die Lifecycle-Regel für Verträge

```text
{
  "Rules": [
    {
      "ID": "contracts-10-years",
      "Filter": { "Prefix": "scans/" },
      "Status": "Enabled",
      "Transitions": [
        { "Days": 30,  "StorageClass": "STANDARD_IA" },
        { "Days": 365, "StorageClass": "DEEP_ARCHIVE" }
      ],
      "Expiration": { "Days": 3650 }
    }
  ]
}
```

```text
aws s3api put-bucket-lifecycle-configuration --bucket contracts-prod --lifecycle-configuration file://lifecycle.json
```

Neue Scans beginnen in S3 Standard, solange Anwälte sie nutzen. Nach 30 Tagen wechseln sie zu Standard-IA und bleiben in Millisekunden lesbar. Nach einem Jahr wechseln sie in Glacier Deep Archive, die günstigste Klasse, in der eine Wiederherstellung Stunden dauert. Nach zehn Jahren laufen sie ab. Die Kanzlei weist die Anwälte darauf hin, dass Verträge, die älter als ein Jahr sind, eine Wiederherstellungsanforderung erfordern.

### Der Backup-Plan

Der AWS-Backup-Plan läuft täglich um 01:00 Uhr, bewahrt tägliche Backups 35 Tage und monatliche Backups sieben Jahre lang auf und kopiert monatliche Wiederherstellungspunkte in eine zweite Region. Jedes EBS-Volume und das FSx-Dateisystem tragen das Tag `backup=daily`, sodass neue Ressourcen automatisch einbezogen werden.

## Häufige Fehler

- **Instance Store für Daten verwenden, die erhalten bleiben sollen.** Die Daten gehen verloren, wenn die Instance gestoppt wird.
- **Erwarten, dass sich ein EBS-Volume an viele Instances oder in einer anderen AZ anhängen lässt.** Nutzen Sie EFS oder FSx für gemeinsame Dateien; nutzen Sie Snapshots, um ein Volume zu verschieben.
- **EFS für Windows-Dateifreigaben wählen.** EFS verwendet NFS für Linux; Windows-SMB-Freigaben nutzen FSx for Windows File Server.
- **Daten in Deep Archive archivieren, die Mitarbeiter in Minuten benötigen.** Wiederherstellungen dauern Stunden; verwenden Sie Glacier Instant Retrieval oder Standard-IA.
- **Die einzige Kopie wichtiger Daten in One Zone-IA ablegen.** Diese Klasse liegt nur in einer AZ; nutzen Sie sie ausschließlich für neu erstellbare Daten.

## Prüfungsschwerpunkt

- Objekt-, Block- und Dateispeicher unterscheiden und S3, EBS sowie EFS oder FSx zuordnen.
- Eine S3-Speicherklasse anhand von Zugriffshäufigkeit und Abrufzeit auswählen.
- Erklären, wie S3-Lifecycle-Regeln Objekte verschieben und ablaufen lassen.
- Wissen, dass Instance Store temporär ist und EBS unabhängig von der Instance bestehen bleibt.
- Storage Gateway für hybriden Zugriff und AWS Backup für zentrale Backup-Verwaltung erkennen.

## Zusammenfassung

- S3 ist Objektspeicher in Buckets; EBS ist Blockspeicher für eine Instance; EFS und FSx sind gemeinsame Dateisysteme.
- S3-Klassen reichen von Standard für häufigen Zugriff bis Glacier Deep Archive für die niedrigsten Kosten.
- Lifecycle-Regeln verschieben und löschen Objekte automatisch nach Alter, Präfix oder Tag.
- FSx for Windows File Server bietet SMB-Freigaben mit Windows-Berechtigungen; EFS bedient Linux über NFS.
- Storage Gateway verbindet lokale Standorte mit Cloud-Speicher; AWS Backup zentralisiert Backup-Pläne.
