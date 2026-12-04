---
id: clf-l-3.1
exam: clf-c02
lang: de
title: "Wege zur Bereitstellung und zum Betrieb auf AWS: Konsole, CLI, SDKs, CloudFormation und Konnektivität"
summary: "Wie Menschen und Programme AWS erreichen, warum Infrastructure as Code einmalige Klicks schlägt, die Bereitstellungsmodelle Cloud, Hybrid und On-Premises sowie die Optionen zur Standortanbindung an AWS."
---

## Szenario

Ein Logistikunternehmen hat seine erste AWS-Umgebung durch Klicken in der Konsole aufgebaut. Sechs Monate später kann niemand sagen, warum ein drittes Subnetz existiert, und der Wiederaufbau der Testumgebung nach einem Fehler dauerte zwei Wochen. Die Lagerhäuser benötigen außerdem eine private, stabile Verbindung zu AWS für das Bestandssystem, das heute über das öffentliche Internet läuft und zu Stoßzeiten ausfällt. Die Teamleitung erhält im selben Sprint zwei Tickets: „Umgebungen reproduzierbar machen“ und „Entscheiden, wie die Lagerhäuser mit AWS verbunden werden“.

## Was Sie wissen müssen

### Wege zum Zugriff auf AWS

Jeder Weg zur Arbeit mit AWS endet am selben Punkt: Aufrufe der AWS-APIs. Die Werkzeuge unterscheiden sich darin, wer sie nutzt und wie reproduzierbar das Ergebnis ist.

| Methode | Was es ist | Am besten geeignet für |
|---|---|---|
| **AWS Management Console** | Weboberfläche im Browser | Lernen, einmalige Aufgaben, Dashboards, visuelle Prüfungen |
| **AWS Console Mobile Application** | Smartphone-App | Prüfen von Alarmen und Ressourcen unterwegs |
| **AWS CLI** | Befehlszeilenwerkzeug für Windows, macOS und Linux | Skripte und wiederholbare Befehle aus einem Terminal |
| **AWS CloudShell** | Browserbasierte Shell mit bereits angemeldeter CLI | Schnelle Befehle ohne lokale Installation |
| **AWS SDKs** | Bibliotheken für Python, Java, JavaScript, .NET, Go und weitere | Anwendungen, die AWS aus dem Code aufrufen |
| **Infrastructure as Code** | Vorlagen oder Code, die Ressourcen beschreiben | Reproduzierbare Umgebungen unter Versionskontrolle |

### Einmalige Vorgänge oder wiederholbare Prozesse

Die Prüfung verlangt, dass Sie diese unterscheiden. Eine einmalige Aufgabe, etwa eine Rechnung anzusehen oder einen Alarm zu prüfen, passt zur Konsole. Alles, was Sie wiederholen, wie den Aufbau einer Umgebung oder das Patchen von 50 Servern, sollte geskriptet oder als Code beschrieben werden. Wiederholbare Prozesse verringern menschliche Fehler, machen Änderungen überprüfbar und erlauben einen schnellen Wiederaufbau.

### Infrastructure as Code mit AWS CloudFormation

Mit **AWS CloudFormation** erstellen Sie eine **Vorlage (Template)** in YAML oder JSON, die alle gewünschten AWS-Ressourcen beschreibt. CloudFormation erstellt sie als **Stack** in der richtigen Reihenfolge und löst Abhängigkeiten selbst auf. Das Aktualisieren der Vorlage und des Stacks ändert die Ressourcen; das Löschen des Stacks entfernt sie. Dieselbe Vorlage baut Test und Produktion identisch auf, und Änderungen durchlaufen ein Code-Review. **Change Sets** zeigen vor der Anwendung, was ein Update verändert. Mit dem **AWS Cloud Development Kit (AWS CDK)** schreiben Entwickler dieselbe Infrastruktur in einer Programmiersprache, die CloudFormation-Vorlagen erzeugt.

### Bereitstellungsmodelle

Das AWS-Übersichts-Whitepaper beschreibt drei Cloud-Bereitstellungsmodelle:

| Modell | Was es bedeutet | Beispiel |
|---|---|---|
| **Cloud** | Alle Teile der Anwendung laufen in der Cloud | Eine neue Startup-App, die vollständig auf AWS-Diensten basiert |
| **Hybrid** | Cloud-Ressourcen, die mit bestehenden On-Premises-Systemen verbunden sind | Lagerhäuser vor Ort, Bestands-App auf AWS |
| **On-Premises (Private Cloud)** | Ressourcen im eigenen Rechenzentrum mit Virtualisierungs- und Verwaltungswerkzeugen | Eine Private Cloud für eine Aufsichtsbehörde, die Public Cloud untersagt |

Hybrid ist das häufigste Modell für etablierte Unternehmen, weil kaum jemand alles auf einmal umzieht. Verwechseln Sie diese nicht mit den Dienstmodellen IaaS, PaaS und SaaS, die beschreiben, wie viel der Anbieter verwaltet.

### Verbindungsoptionen

| Option | Was es ist | Wann Sie sie wählen |
|---|---|---|
| **AWS Site-to-Site VPN** | Verschlüsselte IPsec-Tunnel über das Internet zwischen Ihrem Netzwerk und AWS | Schnell eingerichtet, geringere Kosten, Leistung hängt vom Internet ab |
| **AWS Direct Connect** | Eine dedizierte private Netzwerkverbindung von Ihrem Standort oder einer Colocation-Einrichtung zu AWS | Konstante Bandbreite und Latenz, große Datenmengen, Verkehr abseits des öffentlichen Internets |
| **AWS Client VPN** | Ein verwaltetes VPN für einzelne Benutzer auf Laptops | Mitarbeitende im Homeoffice oder unterwegs, die private Ressourcen benötigen |

Viele Unternehmen kombinieren sie: Direct Connect als Hauptverbindung und Site-to-Site VPN als Ausfallsicherung. Direct Connect benötigt länger für die Einrichtung, weil eine physische Leitung bereitgestellt werden muss.

## So funktioniert es in der Praxis

Die Teamleitung löst das erste Ticket mit einer CloudFormation-Vorlage für das Netzwerk. Eine gekürzte Fassung:

```text
AWSTemplateFormatVersion: "2010-09-09"
Description: Test network for the inventory app
Parameters:
  EnvName:
    Type: String
Resources:
  Vpc:
    Type: AWS::EC2::VPC
    Properties:
      CidrBlock: 10.20.0.0/16
      Tags:
        - Key: env
          Value: !Ref EnvName
  AppSubnetA:
    Type: AWS::EC2::Subnet
    Properties:
      VpcId: !Ref Vpc
      CidrBlock: 10.20.1.0/24
      AvailabilityZone: eu-west-1a
```

Jedes Subnetz existiert nun aus einem dokumentierten Grund. Die Bereitstellung erfolgt mit einem Befehl:

```text
aws cloudformation deploy --template-file network.yaml --stack-name inventory-test --parameter-overrides EnvName=test
```

Derselbe Befehl mit anderem Stack-Namen und Parameter baut eine zweite, identische Umgebung auf. Aus zwei Wochen Wiederaufbau werden wenige Minuten.

### Wahl der Lagerhausverbindung

```text
Anforderung                          VPN        Direct Connect
In zwei Wochen produktiv             ja         nein (Vorlaufzeit der Leitung)
Konstante Latenz zu Stoßzeiten       nein       ja
Verkehr abseits des öffentl. Intern. nein       ja
Kosten                               niedriger  höher
```

Die Entscheidung: Sofort mit Site-to-Site VPN starten, damit die Lagerhäuser umgehend profitieren, Direct Connect für das Hauptlager bestellen und das VPN nach Inbetriebnahme der Leitung als Backup behalten.

### Betrieb wiederholbar halten

Das Team verlagert zudem Routineaufgaben aus der Konsole. Das Patching läuft nach Zeitplan über AWS Systems Manager, und das Änderungsprotokoll ist der Verlauf der Vorlagen in Git.

## Häufige Fehler

- **Produktion von Hand in der Konsole aufbauen.** Das funktioniert einmal, aber niemand kann es identisch nachbauen. Nutzen Sie CloudFormation für alles, was Sie erneut brauchen.
- **Bereitstellungsmodelle und Dienstmodelle verwechseln.** Cloud, Hybrid und On-Premises sind Bereitstellungsmodelle. IaaS, PaaS und SaaS sind Dienstmodelle.
- **Denken, Direct Connect sei standardmäßig verschlüsselt.** Es ist privat und dediziert; Teams ergänzen Verschlüsselung, etwa ein VPN darüber, wenn sie benötigt wird.
- **Direct Connect wählen, wenn die Frist nächste Woche ist.** Es erfordert eine physische Leitung; VPN ist schneller bereitgestellt.
- **Vergessen, dass Konsole, CLI und SDKs dieselben APIs aufrufen.** Berechtigungen gelten unabhängig vom Werkzeug auf dieselbe Weise.

## Prüfungsschwerpunkt

- Wählen Sie Konsole, CLI, SDK oder Infrastructure as Code passend zu einer beschriebenen Aufgabe.
- Unterscheiden Sie einmalige Vorgänge von wiederholbaren Prozessen und bevorzugen Sie Automatisierung für Letztere.
- Identifizieren Sie die Bereitstellungsmodelle Cloud, Hybrid und On-Premises.
- Vergleichen Sie Site-to-Site VPN, Direct Connect und Client VPN nach Bereitstellungszeit, Konstanz und Anwendungsfall.
- Erkennen Sie CloudFormation-Vorlagen und Stacks als AWS-Dienst für Infrastructure as Code.

## Zusammenfassung

- Konsole, CLI, CloudShell und SDKs rufen alle dieselben AWS-APIs auf.
- Wiederholbare Aufgaben gehören in Skripte oder Infrastructure as Code, nicht in manuelle Klicks.
- CloudFormation erstellt Stacks aus Vorlagen; das Löschen des Stacks entfernt die Ressourcen.
- Cloud, Hybrid und On-Premises sind die drei Bereitstellungsmodelle; Hybrid ist bei etablierten Unternehmen üblich.
- Site-to-Site VPN ist schnell und nutzt das Internet; Direct Connect ist eine dedizierte private Verbindung.
