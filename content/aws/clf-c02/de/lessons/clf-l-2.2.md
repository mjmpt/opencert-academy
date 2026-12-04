---
id: clf-l-2.2
exam: clf-c02
lang: de
title: "Sicherheit, Governance und Compliance: Artifact, Verschlüsselung, CloudTrail und Config"
summary: "Wo Sie AWS-Compliance-Berichte finden, wie Daten bei der Übertragung und im Ruhezustand mit AWS KMS verschlüsselt werden und welche Dienste Aktivitäten, Konfigurationen und Prüfnachweise aufzeichnen."
---

## Szenario

Ein Zahlungsdienstleister bereitet sich auf seine jährliche PCI-DSS-Prüfung vor. Der Prüfer sendet eine Liste mit drei Punkten. Erstens: Nachweis, dass AWS selbst PCI DSS für die genutzte Infrastruktur erfüllt. Zweitens: Nachweis, dass gespeicherte Kartendaten verschlüsselt sind und das Unternehmen die Schlüssel kontrolliert. Drittens: ein Protokoll darüber, wer die Security Group vor der Zahlungs-API am 14. des letzten Monats geändert hat und wie die Gruppe vorher und nachher aussah. Die Compliance-Leitung leitet die Liste mit einer Notiz an das Cloud-Team weiter: „Sagen Sie mir, welcher AWS-Dienst mir jede Antwort liefert, und richten Sie es so ein, dass es nächstes Jahr nur einen Nachmittag dauert.“

## Was Sie wissen müssen

### Compliance-Dokumente: AWS Artifact

**AWS Artifact** bietet den bedarfsgerechten Download von AWS-Sicherheits- und Compliance-Dokumenten wie ISO-Zertifizierungen, PCI-DSS-Bestätigungen und SOC-Berichten. Dies sind Berichte unabhängiger Prüfer über die von AWS betriebenen Kontrollen. In Artifact prüfen und akzeptieren Sie außerdem Vereinbarungen mit AWS für Ihr Konto oder Ihre Organisation, etwa ein Business Associate Addendum für Gesundheitsdaten. Der Zugriff erfolgt über die Konsole und ist kostenlos.

Artifact belegt, wofür **AWS** verantwortlich ist. Es beweist nicht, dass Ihre eigene Konfiguration konform ist. Ihre Seite weisen Sie mit eigenen Belegen nach, was erneut dem Modell der geteilten Verantwortung entspricht.

### Compliance-Programme unterscheiden sich je Dienst

AWS nimmt an vielen Compliance-Programmen teil, und jedes Programm listet die einbezogenen Dienste auf. Bevor Sie regulierte Daten in einem Dienst ablegen, prüfen Sie, ob der Dienst für dieses Programm gelistet ist. Ein Dienst, der für allgemeine Daten geeignet ist, gehört in Ihrer Region möglicherweise noch nicht zum Geltungsbereich eines bestimmten Frameworks.

### Verschlüsselung bei der Übertragung und im Ruhezustand

- **Bei der Übertragung (In Transit)**: Daten, die zwischen Clients und AWS-Endpunkten übertragen werden, nutzen TLS. Sie verwenden TLS auch zwischen Ihren eigenen Komponenten, zum Beispiel zwischen der Anwendung und der Datenbank.
- **Im Ruhezustand (At Rest)**: Die meisten AWS-Speicher- und Datenbankdienste können Daten auf Datenträgern verschlüsseln. Viele tun dies inzwischen standardmäßig. Amazon S3 verschlüsselt beispielsweise neue Objekte standardmäßig.

### AWS Key Management Service

Mit **AWS KMS** erstellen und steuern Sie die Schlüssel, die zum Verschlüsseln und Signieren Ihrer Daten verwendet werden. Schlüssel werden durch Hardware-Sicherheitsmodule geschützt und verlassen KMS niemals im Klartext. Andere Dienste wie Amazon S3, Amazon EBS und Amazon RDS rufen KMS auf, um ihre Datenschlüssel zu schützen.

| Schlüsseltyp | Wer verwaltet ihn | Typische Verwendung |
|---|---|---|
| **AWS owned keys** | AWS, kontoübergreifend genutzt | Standardverschlüsselung, bei der Sie den Schlüssel nicht sehen oder verwalten müssen |
| **AWS managed keys** | AWS, in Ihrem Konto, für einen Dienst | Verschlüsselung mit einem Schlüssel, den Sie in Ihrem Konto sehen und prüfen können |
| **Customer managed keys** | Sie | Ihre eigene Schlüsselrichtlinie, Rotationseinstellungen und die Möglichkeit, den Schlüssel zu deaktivieren |

Eine **Schlüsselrichtlinie (Key Policy)** legt fest, wer jeden Schlüssel verwenden und verwalten darf. Für den Prüfer zeigen Customer managed keys, dass das Unternehmen den Zugriff auf die Schlüssel für Kartendaten kontrolliert, und jede Verwendung eines Schlüssels wird in CloudTrail protokolliert.

### Aktivitäten, Konfiguration und Nachweise aufzeichnen

Mehrere Dienste beantworten unterschiedliche Prüfungsfragen. Lernen Sie sie als zusammengehörige Gruppe.

| Dienst | Beantwortet die Frage | Beispiel |
|---|---|---|
| **AWS CloudTrail** | Wer hat was, wann und von wo getan? | Der Aufruf `AuthorizeSecurityGroupIngress` durch Benutzerin dana um 22:41 Uhr |
| **AWS Config** | Wie sah diese Ressource im Zeitverlauf aus, und entspricht sie meinen Regeln? | Die Security Group vorher und nachher sowie eine Regel, die Port 22 als weltweit offen meldet |
| **Amazon CloudWatch** | Wie ist die Leistung, und sollte jemand benachrichtigt werden? | Metriken, Protokolle und Alarme für die Zahlungs-API |
| **AWS Audit Manager** | Wie sammle ich Nachweise und ordne sie einem Framework zu? | Nachweise für PCI-DSS-Kontrollen, die kontinuierlich gesammelt werden |
| **AWS Security Hub** | Wo sind meine Sicherheitsbefunde, und wie stehe ich gegenüber Standards da? | Eine zentrale Ansicht der Befunde über Konten hinweg |

### CloudTrail im Detail

CloudTrail zeichnet API-Aktivitäten in Ihrem Konto auf: Konsolenaktionen, CLI- und SDK-Aufrufe sowie Aufrufe, die AWS-Dienste in Ihrem Auftrag ausführen. Der **Event history**-Bereich in der Konsole zeigt die letzten 90 Tage der Verwaltungsereignisse ohne zusätzliche Kosten an. Für eine längere Aufbewahrung erstellen Sie einen **Trail**, der Protokolldateien in einen S3-Bucket liefert, oder nutzen CloudTrail Lake zum Abfragen von Ereignissen.

### Config im Detail

AWS Config zeichnet die Konfiguration unterstützter Ressourcen auf und führt eine Änderungshistorie. **Config Rules** bewerten Ressourcen anhand gewünschter Einstellungen, etwa „alle EBS-Volumes verschlüsselt“ oder „keine Security Group erlaubt SSH von überall“, und markieren jede Ressource als konform oder nicht konform. **Conformance Packs** bündeln Regeln für ein Framework.

### Governance in großem Maßstab

Größere Unternehmen nutzen zusätzlich **AWS Organizations** mit Service Control Policies, um Aktionen in allen Mitgliedskonten zu unterbinden, sowie **AWS Control Tower**, um eine gesteuerte Multi-Account-Umgebung mit Leitplanken aufzubauen. Diese Dienste werden in den Lektionen zu Zugriff und Abrechnung erneut aufgegriffen.

## So funktioniert es in der Praxis

Das Cloud-Team beantwortet die Liste des Prüfers Punkt für Punkt und automatisiert das nächste Jahr.

```text
Punkt 1: AWS-PCI-DSS-Nachweis
  Konsole: AWS Artifact > Reports > nach "PCI" suchen
  Aktuelle Bestätigung herunterladen, im Prüfungsordner ablegen

Punkt 2: Verschlüsselung gespeicherter Kartendaten
  S3-Bucket card-vault: Standardverschlüsselung SSE-KMS, Customer managed key
  RDS-Datenbank payments: Speicher mit derselben Schlüsselfamilie verschlüsselt
  Key Policy: nur die Rolle payments-app darf entschlüsseln
  Nachweise: Key-Policy-JSON, Config-Rule-Ergebnisse, CloudTrail-Decrypt-Ereignisse

Punkt 3: Änderung der Security Group am 14.
  CloudTrail: Ereignis AuthorizeSecurityGroupIngress, Benutzer, Quell-IP, Zeit
  Config: Konfigurationsverlauf von sg-0a1b2c3d, vorher und nachher
```

### Die Änderung in CloudTrail finden

Über die CLI sucht der Ingenieur das Ereignis nach dem Namen:

```text
aws cloudtrail lookup-events --lookup-attributes AttributeKey=EventName,AttributeValue=AuthorizeSecurityGroupIngress --max-results 20
```

Das Ergebnis zeigt den Benutzer, die Uhrzeit, die Quell-IP und die Anfrageparameter, einschließlich Port und hinzugefügtem CIDR-Bereich.

### Das nächste Jahr einfacher machen

1. Erstellen Sie einen **Organization Trail**, sodass jedes Konto CloudTrail-Protokolle in einen geschützten S3-Bucket mit langer Aufbewahrungsdauer sendet.
2. Aktivieren Sie **AWS Config** in jedem genutzten Konto und jeder Region mit einem Conformance Pack für die Zahlungsumgebung.
3. Richten Sie eine **AWS Audit Manager**-Bewertung mit dem PCI-DSS-Framework ein, damit Nachweise kontinuierlich gesammelt werden.
4. Behalten Sie den Download-Schritt in Artifact im Prüfungs-Runbook bei, da die Bestätigung jedes Jahr erneuert wird.

## Häufige Fehler

- **CloudTrail für die Frage „wie sah es aus“ verwenden.** CloudTrail zeichnet den API-Aufruf auf. Config zeichnet die resultierende Konfiguration und den Compliance-Status auf.
- **Denken, Artifact beweise Ihre eigene Compliance.** Es deckt nur AWS-Kontrollen ab. Ihre eigenen Kontrollen erfordern eigene Nachweise.
- **Sich auf 90 Tage Event history verlassen.** Audits erfordern oft ein Jahr oder mehr; erstellen Sie einen Trail zu S3.
- **Annehmen, jeder Dienst sei in jedem Programm enthalten.** Prüfen Sie die Liste der einbezogenen Dienste für das jeweilige Framework.
- **CloudWatch als Audit-Protokoll betrachten.** CloudWatch dient für Metriken, Protokolle und Alarme; CloudTrail ist das Protokoll der API-Aktionen.

## Prüfungsschwerpunkt

- Wissen Sie, dass AWS Artifact AWS-Compliance-Berichte und Vereinbarungen auf Abruf bereitstellt.
- Unterscheiden Sie CloudTrail (wer hat was getan), Config (Ressourcenzustand und Regeln) und CloudWatch (Leistung und Alarme).
- Beschreiben Sie Verschlüsselung bei der Übertragung und im Ruhezustand sowie die Rolle von AWS KMS bei der Schlüsselverwaltung.
- Erkennen Sie AWS Audit Manager für die kontinuierliche Nachweissammlung mit Zuordnung zu Frameworks.
- Verstehen Sie, dass Compliance-Anforderungen je Dienst und Programm variieren.

## Zusammenfassung

- AWS Artifact ermöglicht kostenlose Downloads von AWS-Prüfberichten und das Akzeptieren von Vereinbarungen.
- AWS KMS erstellt und verwaltet Verschlüsselungsschlüssel; Key Policies steuern deren Nutzung.
- CloudTrail zeichnet API-Aktivitäten auf; Event history umfasst 90 Tage, Trails speichern Protokolle länger.
- AWS Config zeichnet die Konfigurationshistorie auf und prüft sie gegen Regeln.
- Audit Manager sammelt Nachweise für Frameworks; Security Hub fasst Befunde in einer Ansicht zusammen.
