---
id: clf-l-2.4
exam: clf-c02
lang: de
title: "Sicherheitsdienste: Shield, WAF, GuardDuty, Inspector, Security Hub und wo Sie Hilfe finden"
summary: "Welcher AWS-Dienst Angriffe blockiert, welcher Bedrohungen erkennt, welcher Schwachstellen oder sensible Daten findet, wie Netzwerkkontrollen passen und wo Sicherheitsratgeber und Produkte zu finden sind."
---

## Szenario

Ein Online-Ticketanbieter hat eine schlechte Woche. Am Dienstag trifft eine Datenverkehrsflut die Website während eines großen Konzertvorverkaufs. Am Mittwoch zeigen die Protokolle API-Aufrufe aus einem für Angriffe bekannten IP-Bereich, mit einem Zugriffsschlüssel, der eigentlich nur aus dem Büro verwendet werden sollte. Am Donnerstag meldet ein Scan eine veraltete Bibliothek mit bekannter Schwachstelle auf zwei EC2-Instanzen. Am Freitag bittet der CISO die Betriebsleitung um einen Plan: welcher AWS-Dienst jedes Problem löst, wie das Team alle Befunde an einem Ort sieht und wo es beim nächsten Mal Hilfe findet.

## Was Sie wissen müssen

### Schützen, erkennen, finden, reagieren

AWS-Sicherheitsdienste lassen sich in wenige Gruppen einteilen. Wenn Sie zuerst die Gruppe lernen, erkennen Sie die richtige Antwort schneller.

| Gruppe | Frage | Dienste |
|---|---|---|
| **Schützen** | Wie blockieren wir Angriffe, bevor sie die App erreichen? | AWS Shield, AWS WAF, AWS Firewall Manager, Security Groups, Network ACLs |
| **Erkennen** | Geschieht gerade etwas Verdächtiges? | Amazon GuardDuty |
| **Schwachstellen finden** | Was in unserer Umgebung ist verwundbar oder exponiert? | Amazon Inspector, Amazon Macie, AWS Trusted Advisor |
| **Bündeln** | Wo sehen wir alles zusammen? | AWS Security Hub |
| **Untersuchen** | Was hat diesen Befund verursacht? | Amazon Detective |

### AWS Shield

**AWS Shield** schützt vor Distributed-Denial-of-Service-Angriffen (DDoS). **Shield Standard** ist automatisch aktiv und ohne zusätzliche Kosten für alle AWS-Kunden enthalten. Es wehrt die häufigsten Angriffe auf Netzwerk- und Transportschicht für Dienste wie Amazon CloudFront und Amazon Route 53 ab. **Shield Advanced** ist ein kostenpflichtiger Dienst mit erweiterter Erkennung und Abwehr, Einblick in Angriffe, Zugang zum AWS Shield Response Team und Kostenschutz gegen Skalierungskosten durch einen Angriff.

### AWS WAF

**AWS WAF** ist eine Web Application Firewall. Sie schreiben Regeln oder nutzen verwaltete Regelgruppen, die HTTP- und HTTPS-Anfragen prüfen und sie zulassen, blockieren oder zählen. Regeln können gängige Angriffe wie SQL-Injection und Cross-Site Scripting stoppen, Anfrageraten begrenzen, schädliche Bots blockieren oder nach Ländern filtern. WAF läuft auf Ressourcen wie Amazon CloudFront-Distributionen, Application Load Balancers und Amazon API Gateway-APIs. Shield stoppt Fluten; WAF filtert Anfragen nach Inhalt.

### Amazon GuardDuty

**Amazon GuardDuty** ist ein Dienst zur Bedrohungserkennung (Threat Detection). Er analysiert Datenquellen wie AWS CloudTrail-Ereignisse, VPC Flow Logs und DNS-Protokolle und nutzt Threat Intelligence sowie Machine Learning, um Befunde auszulösen. Beispiele sind API-Aufrufe von einer bekannten schädlichen IP-Adresse, eine Instanz, die mit einem Kryptowährungs-Mining-Pool kommuniziert, oder Anmeldeinformationen, die von einem ungewöhnlichen Standort genutzt werden. Sie aktivieren ihn pro Region, ohne Agenten für die Kerndatenquellen zu installieren.

### Amazon Inspector

**Amazon Inspector** ist ein automatisierter Dienst für das Schwachstellenmanagement. Er scannt Amazon EC2-Instanzen, Container-Images in Amazon ECR und AWS Lambda-Funktionen auf bekannte Softwareschwachstellen und unbeabsichtigte Netzwerkexposition und bewertet jeden Befund. Er scannt erneut, sobald neue Schwachstellen veröffentlicht werden.

### Amazon Macie und Amazon Detective

- **Amazon Macie** entdeckt sensible Daten wie personenbezogene Informationen in Amazon S3 und meldet Buckets, die öffentlich oder unverschlüsselt sind.
- **Amazon Detective** hilft bei der Ursachenanalyse eines Befunds, indem es einen Graphen verwandter Aktivitäten erstellt.

### AWS Security Hub

**AWS Security Hub** bietet eine Übersicht über Ihre Sicherheitslage über Konten hinweg. Es sammelt Befunde aus GuardDuty, Inspector, Macie und Partnertools an einem Ort und führt automatisierte Prüfungen gegen Sicherheitsstandards und bewährte Verfahren durch. Dort sieht die Betriebsleitung alle vier Tage der schlechten Woche zusammen.

### Kontrollen auf Netzwerkebene

- **Security Groups** sind zustandsbehaftete (stateful) Firewalls auf Instanzen und Netzwerkschnittstellen, die nur Erlauben-Regeln kennen.
- **Network ACLs** sind zustandslose (stateless) Regeln auf Subnetzen mit Erlauben- und Verweigern-Regeln.
- **AWS Firewall Manager** wendet WAF-Regeln, Shield-Advanced-Schutzmaßnahmen und Security-Group-Richtlinien über viele Konten einer Organisation hinweg an.

### Wo Sie Sicherheitshilfe finden

- **AWS Trusted Advisor** prüft Ihre Umgebung und empfiehlt Änderungen, um Geld zu sparen, Verfügbarkeit und Leistung zu verbessern oder Sicherheitslücken zu schließen, etwa offene Ports oder einen Root-Benutzer ohne MFA. Alle Prüfungen erfordern Business Support+ oder höher; Basic erhält eine Grundauswahl.
- **AWS Marketplace** listet Sicherheitsprodukte von Drittanbietern wie Firewalls und Endpoint Protection auf, die Sie kaufen und auf AWS bereitstellen können.
- **AWS-Dokumentation**, das **AWS Knowledge Center**, das **AWS Security Center** und der **AWS Security Blog** bieten offizielle Anleitungen und Beispiele.

## So funktioniert es in der Praxis

Die Betriebsleitung fasst den Plan als eine Tabelle aus Problemen und Kontrollen zusammen, gefolgt von den Einrichtungsschritten.

```text
Problem                         Dienst              Maßnahme
Dienstag: Datenverkehrsflut     Shield Standard     bereits aktiv, automatisch
                                Shield Advanced     für Verkaufstage prüfen
                                AWS WAF             ratenbasierte Regel auf CloudFront
Mittwoch: Aufrufe böser IPs     GuardDuty           in allen genutzten Regions aktivieren
                                IAM                 Schlüssel rotieren, auf Rolle wechseln
Donnerstag: Verwundbare Bibl.   Inspector           EC2- und ECR-Scanning aktivieren
                                Systems Manager     im nächsten Wartungsfenster patchen
Freitag: Eine Gesamtansicht     Security Hub        aktivieren, GuardDuty & Inspector anbinden
```

### Erkennung einschalten

Über die CLI aktiviert das Team GuardDuty in der Hauptregion:

```text
aws guardduty create-detector --enable --region eu-west-1
```

Befunde erscheinen in der GuardDuty-Konsole mit Schweregrad, betroffener Ressource und empfohlener Maßnahme. Security Hub zeigt sie anschließend zusammen mit den Inspector-Befunden an.

### Eine ratenbasierte Regel in AWS WAF

Das Team fügt der Web ACL auf der CloudFront-Distribution eine ratenbasierte Regel hinzu: Jede einzelne IP-Adresse, die mehr als eine festgelegte Anzahl von Anfragen in einem Fünf-Minuten-Fenster sendet, wird blockiert. Echte Fans verteilen sich auf viele Adressen und kommen durch, während eine einzelne laute Quelle blockiert wird.

### Auf den GuardDuty-Befund reagieren

Der Zugriffsschlüssel aus dem Befund wird sofort deaktiviert, und in CloudTrail wird jeder damit getätigte Aufruf geprüft. Das Skript, das den Schlüssel verwendet hat, wechselt auf eine IAM-Rolle, sodass kein langfristiger Schlüssel mehr gestohlen werden kann.

## Häufige Fehler

- **WAF für einen volumetrischen DDoS wählen.** Shield wehrt DDoS ab; WAF filtert Anfragen nach Inhalt und Rate. Sie arbeiten zusammen.
- **GuardDuty mit Inspector verwechseln.** GuardDuty erkennt aktive Bedrohungen anhand von Protokollen. Inspector findet Softwareschwachstellen und Exposition.
- **Denken, Shield Standard koste extra.** Es ist automatisch und für alle Kunden enthalten. Shield Advanced ist die kostenpflichtige Stufe.
- **Macie für Schwachstellen nutzen.** Macie findet sensible Daten in S3; Inspector findet Schwachstellen.
- **Einen Dienst nur in einer Region einschalten.** GuardDuty und Security Hub sind regional; aktivieren Sie sie dort, wo Sie Workloads betreiben.

## Prüfungsschwerpunkt

- Ordnen Sie eine Bedrohung dem richtigen Dienst zu: DDoS zu Shield, Anfragefilterung zu WAF, Bedrohungserkennung zu GuardDuty, Schwachstellen zu Inspector.
- Kennen Sie den Unterschied zwischen Shield Standard und Shield Advanced.
- Erkennen Sie Security Hub als zentrale Ansicht für Befunde und Prüfungen der Sicherheitslage.
- Identifizieren Sie Quellen für Sicherheitsinformationen: Trusted Advisor, Knowledge Center, Security Center, Dokumentation, Marketplace.
- Ordnen Sie Security Groups und Network ACLs als Kontrollen auf Netzwerkebene ein.

## Zusammenfassung

- Shield schützt vor DDoS; Standard ist kostenlos und automatisch, Advanced ergänzt Reaktionshilfe und Kostenschutz.
- WAF filtert Webanfragen mit Regeln auf CloudFront, Load Balancers und API Gateway.
- GuardDuty erkennt Bedrohungen aus Protokollen; Inspector findet Schwachstellen; Macie findet sensible Daten.
- Security Hub bündelt Befunde und prüft die Sicherheitslage gegen Standards.
- Trusted Advisor, AWS-Dokumentation und Marketplace sind die wichtigsten Anlaufstellen für Sicherheitshilfe und Produkte.
