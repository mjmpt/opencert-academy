---
id: clf-l-2.1
exam: clf-c02
lang: de
title: "Das AWS-Modell der geteilten Verantwortung: Sicherheit der Cloud, Sicherheit in der Cloud"
summary: "Was AWS absichert, was der Kunde absichert, wie sich die Grenze zwischen Amazon EC2, Amazon RDS, AWS Lambda und Amazon S3 verschiebt und welche Kontrollen geteilt sind."
---

## Szenario

Ein Prüfer, der ein Fintech-Startup auditiert, stellt im Auftaktgespräch drei Fragen. Wer patcht das Betriebssystem auf Ihren EC2-Webservern? Wer patcht die Datenbank-Engine hinter Ihrer Amazon-RDS-Instanz? Wer entscheidet, ob der S3-Bucket mit Kundenabrechnungen öffentlich ist? Die Sicherheitsleitung des Startups hat eine Woche Zeit, schriftliche Antworten zu liefern, und der Prüfer hat klargestellt, dass „AWS kümmert sich um Sicherheit“ keine Antwort ist. Die Leitung muss für jeden genutzten Dienst die Grenze zwischen AWS und dem Startup ziehen.

## Was Sie wissen müssen

### Zwei Seiten eines Modells

AWS teilt Sicherheit und Compliance in zwei Bereiche auf:

- **AWS ist für die Sicherheit der Cloud (Security of the Cloud) verantwortlich.** Das umfasst die Infrastruktur, auf der alle AWS-Dienste laufen: die Rechenzentren, die physischen Hosts, das Netzwerk, die Virtualisierungsschicht und die Software, die die verwalteten Teile jedes Dienstes betreibt.
- **Der Kunde ist für die Sicherheit in der Cloud (Security in the Cloud) verantwortlich.** Das umfasst alles, was Sie auf AWS ablegen und wie Sie es konfigurieren: Ihre Daten, Identitäts- und Zugriffseinstellungen, von Ihnen verwaltete Betriebssysteme, Netzwerkregeln, Anwendungscode und Verschlüsselungsentscheidungen.

Das Modell verringert den Aufwand des Kunden, weil AWS die physischen und Infrastruktur-Ebenen übernimmt. Es nimmt dem Kunden die Arbeit jedoch nicht vollständig ab. Ein falsch konfigurierter Bucket ist ein Kundenproblem, auch wenn er auf AWS-Hardware läuft.

### Was AWS abdeckt

- **Physische Sicherheit** der Rechenzentren: Zutrittskontrolle, Wachpersonal, Kameras, Umgebungskontrollen.
- **Hardware und Infrastruktur**: Server, Speichergeräte, Netzwerkausrüstung sowie deren Wartung und Entsorgung.
- **Globale Infrastruktur**: Regions, Availability Zones und Edge Locations.
- **Virtualisierungsschicht**: der Hypervisor, der die Instanzen eines Kunden von denen eines anderen trennt.
- **Software verwalteter Dienste**: zum Beispiel das Patchen der Datenbank-Engine bei Amazon RDS oder der Laufzeitumgebung bei AWS Lambda.

### Was der Kunde abdeckt

- **Kundendaten**: was gespeichert wird, wer sie lesen darf und ob sie verschlüsselt sind.
- **Identitäts- und Zugriffsverwaltung**: Benutzer, Rollen, Richtlinien, MFA.
- **Gastbetriebssysteme** und Software auf von Ihnen verwalteten Instanzen einschließlich Patches.
- **Netzwerk- und Firewall-Konfiguration**: Security Groups, Network ACLs, Routen.
- **Entscheidungen zur clientseitigen und serverseitigen Verschlüsselung** sowie der Schutz des Netzwerkverkehrs.

### Die Grenze verschiebt sich mit dem Dienst

Je mehr AWS verwaltet, desto mehr Schichten übernimmt AWS. Der Anteil des Kunden schrumpft jedoch nie auf null.

| Dienst | AWS übernimmt | Kunde übernimmt |
|---|---|---|
| **Amazon EC2** (Infrastructure as a Service) | Physischer Host, Hypervisor, Netzwerk | Patches des Gastbetriebssystems, installierte Software, Security Groups, IAM, Daten |
| **Amazon RDS** (verwaltete Datenbank) | Host, Betriebssystem, Patching der Datenbank-Engine, automatisierte Backups | Datenbankbenutzer und Berechtigungen, Netzwerkzugriff, Verschlüsselungseinstellungen, Daten |
| **AWS Lambda** (Serverless) | Server, Betriebssystem, Patching der Laufzeitumgebung, Skalierung | Funktionscode, Funktionsberechtigungen, verarbeitete Daten |
| **Amazon S3** (Objektspeicher) | Speicherinfrastruktur, Haltbarkeit | Bucket-Richtlinien, Block Public Access, Verschlüsselungswahl, Daten |

### Geteilte Kontrollen

Einige Kontrollen haben einen Anteil auf beiden Seiten. AWS nennt dies geteilte Kontrollen (Shared Controls):

- **Patch-Management**: AWS patcht die Infrastruktur; Sie patchen Ihre Gastbetriebssysteme und Anwendungen.
- **Konfigurationsmanagement**: AWS konfiguriert seine Infrastrukturgeräte; Sie konfigurieren Ihre Betriebssysteme, Datenbanken und Anwendungen.
- **Sensibilisierung und Schulung**: AWS schult seine Mitarbeitenden; Sie schulen Ihre.

Es gibt außerdem **geerbte Kontrollen (Inherited Controls)**, die der Kunde vollständig von AWS übernimmt, etwa physische und Umgebungskontrollen. Der Kunde prüft keine Türschlösser im Rechenzentrum, sondern stützt sich dafür auf AWS-Compliance-Berichte.

### Immer beim Kunden

Unabhängig vom Dienst bleiben drei Dinge beim Kunden: die **Daten**, wer **Zugriff** darauf hat, und die Entscheidung, sie zu **verschlüsseln**, wenn der Dienst diese Wahl bietet. Das ist der kürzeste Weg, sich das Modell zu merken.

## So funktioniert es in der Praxis

Die Sicherheitsleitung fasst die Antworten für den Prüfer in einer Verantwortlichkeitsmatrix zusammen.

```text
Verantwortlichkeitsmatrix: Abrechnungsplattform

Kontrolle                       EC2-Web-Ebene  RDS-Datenbank  S3-Abrechnungen
Physische Rechenzentrumssich.   AWS            AWS            AWS
Host-Hardware und Hypervisor    AWS            AWS            AWS
Betriebssystem-Patching         Startup        AWS            n/a
Datenbank-Engine-Patching       n/a            AWS            n/a
Wahl des Wartungsfensters       n/a            Startup        n/a
Netzwerkregeln (Security Grps)  Startup        Startup        n/a
Öffentlicher Datenzugriff       Startup        Startup        Startup
Verschlüsselung im Ruhezustand  Startup        Startup        Startup
IAM-Benutzer, Rollen, MFA       Startup        Startup        Startup
Datenklassifizierung            Startup        Startup        Startup
```

### Beantwortung der drei Fragen

1. **EC2-Betriebssystem-Patches**: das Startup. Es verwendet eine automatisierte Patch-Baseline und ein wöchentliches Wartungsfenster und bewahrt den Bericht als Nachweis auf.
2. **RDS-Engine-Patches**: AWS installiert sie innerhalb des vom Startup gewählten Wartungsfensters. Der Anteil des Startups besteht darin, das Fenster zu wählen und die Engine-Version unterstützt zu halten.
3. **S3-Bucket-Zugriff**: das Startup. Block Public Access ist auf Kontoebene aktiviert, und die Bucket-Richtlinie erlaubt Lesezugriffe nur für die Rolle der Abrechnungsanwendung.

### Prüfung der S3-Einstellung

Die S3-Konsole zeigt Block Public Access auf Konto- und Bucket-Ebene. Über die CLI erfasst die Leitung die Kontoeinstellung für den Nachweisordner:

```text
aws s3control get-public-access-block --account-id 111122223333
```

Die Ausgabe zeigt vier Einstellungen, die alle auf true stehen. Sie einzuschalten ist eine Kundenentscheidung, also das Modell der geteilten Verantwortung in einem Befehl.

### AWS-Nachweise für AWS-Kontrollen nutzen

Für die AWS-Seite der Matrix lädt die Leitung die relevanten AWS-Compliance-Berichte aus AWS Artifact herunter und fügt sie bei. Der Prüfer akzeptiert diese für physische und Infrastruktur-Kontrollen, die von AWS geerbt werden.

## Häufige Fehler

- **Denken, AWS patche EC2-Gastbetriebssysteme.** Auf EC2 gehört das Betriebssystem Ihnen. AWS patcht nur den Host und den Hypervisor.
- **Denken, ein verwalteter Dienst verlagere die Datenverantwortung zu AWS.** Daten, Zugriff und Verschlüsselungsentscheidungen bleiben bei jedem Dienst beim Kunden.
- **Öffentlichen S3-Zugriff als AWS-Einstellung betrachten.** Bucket-Richtlinien und Block Public Access sind Kundenkonfiguration.
- **Geteilte Kontrollen vergessen.** Patching, Konfiguration und Schulung haben jeweils einen AWS-Anteil und einen Kundenanteil.
- **Annehmen, die Aufteilung sei bei jedem Dienst gleich.** Sie verschiebt sich: Bei EC2 liegt mehr bei Ihnen als bei RDS, und bei RDS mehr als bei Lambda.

## Prüfungsschwerpunkt

- Ordnen Sie eine Aufgabe AWS oder dem Kunden zu, zum Beispiel physische Sicherheit AWS und Security-Group-Regeln dem Kunden.
- Erklären Sie, wie sich die Verantwortung zwischen EC2, RDS, Lambda und S3 verschiebt.
- Erkennen Sie geteilte Kontrollen wie Patch-Management und Konfigurationsmanagement.
- Wissen Sie, dass Kundendaten, IAM und Verschlüsselungsentscheidungen immer beim Kunden bleiben.
- Verwenden Sie die Begriffe Sicherheit der Cloud und Sicherheit in der Cloud korrekt.

## Zusammenfassung

- AWS sichert die Cloud ab: Rechenzentren, Hardware, Netzwerk, Hypervisor und Software verwalteter Dienste.
- Der Kunde sichert das ab, was er in die Cloud legt: Daten, Identitäten, Konfiguration, Gastbetriebssystem und Code.
- Je stärker ein Dienst verwaltet ist, desto mehr übernimmt AWS, niemals jedoch die Daten oder Zugriffsentscheidungen des Kunden.
- Patch-Management, Konfigurationsmanagement und Schulungen sind geteilte Kontrollen.
- AWS-Compliance-Berichte in AWS Artifact decken die Kontrollen ab, die Kunden von AWS erben.
