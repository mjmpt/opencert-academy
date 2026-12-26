---
id: cissp-l-3.5
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-3.5
lang: de
title: Schwachstellen von Sicherheitsarchitekturen und Lösungselementen
summary: Schwachstellen von Client-, Server-, Datenbank-, Kryptografie-, ICS-, Cloud-, verteilten, IoT-, Microservice-, Container-, Serverless-,
  Embedded-, Edge- und virtualisierten Systemen.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/82/r3/final
  title: SP 800-82 Rev. 3, Guide to Operational Technology (OT) Security (NIST)
  checked: 2026-11-23
  expect:
  - operational technology
- url: https://csrc.nist.gov/pubs/sp/800/190/final
  title: SP 800-190, Application Container Security Guide (NIST)
  checked: 2026-11-23
  expect:
  - container
- url: https://csrc.nist.gov/pubs/sp/800/145/final
  title: SP 800-145, The NIST Definition of Cloud Computing (NIST)
  checked: 2026-11-23
  expect:
  - cloud computing
- url: https://csrc.nist.gov/glossary/term/aggregation
  title: Aggregation (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - aggregation
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Szenario
Ein Wasserversorger verbindet sein Steuerungsnetzwerk mit dem Unternehmensnetzwerk, damit Führungskräfte Produktions-Dashboards einsehen können. Ein Cloud-Migrationsprojekt verlagert die Abrechnungsanwendung in Container und eine verwaltete Datenbank. Eine Produktgruppe integriert eine Kamera mit Weboberfläche in ein Endkundenprodukt. Bei einem Design Review merkt ein Prüfer an, dass alle drei Projekte ein gemeinsames Muster aufweisen: Jede Architektur führt Schwachstellen ein, die nicht aus Programmierfehlern stammen, sondern aus der Struktur des Entwurfs. Die Sicherheitsarchitektin muss diese Schwachstellen je nach Architekturtyp identifizieren, reduzieren und entscheiden, was behoben, was kompensiert und was akzeptiert werden soll.
:::

## Was Sie wissen müssen

### Architekturen bewerten, nicht nur Code

Eine Architekturbewertung betrachtet Komponenten, Vertrauensgrenzen, Datenflüsse, Abhängigkeiten und Ausfallmodi, um Schwachstellen zu finden, die unabhängig von der Codequalität bestehen. Zu den Methoden gehören Design Review, Threat Modeling, Architektur-Risikoanalyse, Analyse der Angriffsfläche, Penetrationstests gegen das Design sowie der Abgleich mit Referenzarchitekturen.

### Häufige Schwachstellenmuster

| Muster | Schwachstelle | Gegenmaßnahme |
|---|---|---|
| Single Point of Failure | Ausfall einer Komponente stoppt alles | Redundanz, Failover, getestete Wiederherstellung |
| Übermäßiges Vertrauen zwischen Komponenten | Kompromittierung einer Komponente breitet sich aus | Segmentierung, Authentifizierung zwischen Diensten, Least Privilege |
| Schwache oder fehlende Isolation | Mandanten oder Tiers greifen aufeinander über | Starke Trennung, dedizierte Ressourcen für sensible Workloads |
| Fest kodierte oder geteilte Geheimnisse | Ein einziges Leck öffnet viele Türen | Vault, kurzlebige Zugangsdaten, eigene Identität pro Dienst |
| Unsichere Defaults und exponiertes Management | Admin-Oberfläche von außen erreichbar | Out-of-Band-Verwaltungsnetzwerk, MFA |
| Nicht patchbare oder nicht unterstützte Teile | Dauerhafte Schwachstellen | Ersetzen, isolieren, virtuell patchen |
| Fehlende Protokollierung und Überwachung | Angriffe bleiben unbemerkt | Zentrale Protokollierung, Erkennungsregeln |
| Vertrauen auf Obskurität | Versteckte, aber ungeschützte Schnittstellen | Authentifizierung und Autorisierung an jeder Schnittstelle |

### Unbeabsichtigter Informationsabfluss durch das Design

- **Aggregation**: Das Kombinieren gering sensitiver Einzeldaten legt etwas Sensibles offen, etwa viele öffentliche Datensätze, die zusammen die Gewohnheiten einer Person zeigen.
- **Inferenz**: Das Ableiten geschützter Fakten aus zulässigen Abfrageergebnissen, etwa Statistiken über eine kleine Gruppe.
- **Verdeckte Kanäle (Covert Channels)**: Unbeabsichtigte Pfade für den Informationsfluss über Speicher oder Zeitverhalten.
- Gegenmaßnahmen umfassen Abfragebeschränkungen, Mindestgruppengrößen, Rauschen (Noise), Zugriffskontrollen auf Aggregate und Monitoring.

### Industrielle Steuerungssysteme und Operational Technology

Supervisory Control and Data Acquisition (SCADA), verteilte Steuerungssysteme und speicherprogrammierbare Steuerungen (PLCs) steuern physische Prozesse. Ihre Eigenschaften unterscheiden sich von klassischer IT: lange Lebensdauern, Echtzeitanforderungen, Vorrang der Sicherheit (Safety), proprietäre Protokolle und eingeschränktes Patchen. NIST SP 800-82 behandelt OT-Sicherheit. Typische Schwachstellen sind flache Netzwerke, Fernzugriff ohne starke Authentifizierung sowie Protokolle ohne Authentifizierung. Gegenmaßnahmen sind Netzwerksegmentierung mit einer Demilitarized Zone (DMZ) zwischen IT und OT, unidirektionale Datenflüsse wo möglich, Application Allow-Listing, strikter Fernzugriff mit Multi-Faktor-Authentifizierung sowie ein auf OT-Protokolle abgestimmtes Monitoring. Sicherheitssysteme (Safety Systems) bleiben vom Geschäftsnetzwerk unabhängig.

### Cloud-Architekturen

Die Cloud bringt ein Shared Responsibility Model und neue Schwachstellen mit sich: fehlkonfigurierter Speicher oder fehlkonfigurierte Identitäten, übermäßige Berechtigungen, exponierte Verwaltungskonsolen, unsichere APIs, Probleme bei der Mandantenisolation, schwache Schlüsselverwaltung und mangelnde Sichtbarkeit. NIST SP 800-145 definiert wesentliche Merkmale (On-Demand Self-Service, Broad Network Access, Resource Pooling, Rapid Elasticity, Measured Service), Dienstmodelle (IaaS, PaaS, SaaS) und Bereitstellungsmodelle (Public, Private, Community, Hybrid). Steuern Sie gegen mit identitätszentriertem Zugriff, Guardrails, Konfigurationsscans, Verschlüsselung mit kundenverwalteten Schlüsseln bei Bedarf sowie kontoubergreifender Protokollierung.

### Container und Microservices

NIST SP 800-190 beschreibt Container-Risiken: verwundbare Images, fehlkonfigurierte Runtimes, übermäßige Privilegien, schwache Isolation des gemeinsam genutzten Kernels, unsichere Orchestrator-Einstellungen und eingebettete Geheimnisse. Gegenmaßnahmen umfassen das Scannen und Signieren von Images, minimale Basis-Images, Ausführung als Non-Root, schreibgeschützte Dateisysteme, Netzwerkrichtlinien zwischen Pods, Geheimnisverwaltung sowie eingeschränkten Orchestrator-Zugriff. Serverless bringt zusätzlich Event-Injection- und Funktionsberechtigungsprobleme mit sich.

### Internet of Things und eingebettete Geräte

Häufige Schwachstellen: Standard- oder fest kodierte Zugangsdaten, kein Update-Mechanismus, unauthentifizierte Protokolle, exponierte Debug-Schnittstellen, schwache Kryptografie und unklare Verantwortlichkeiten. Gegenmaßnahmen umfassen eindeutige Zugangsdaten pro Gerät, signierte Updates, Secure Boot, Netzwerksegmentierung, minimierte Dienste und eine zugesagte Support-Dauer des Herstellers.

### Verteilte und mobile Systeme

Verteilte Systeme kämpfen mit Konsistenz-, Vertrauens- und Kommunikationsproblemen. Mobile und Edge-Umgebungen bringen zusätzlich Geräteverlust, nicht vertrauenswürdige Netze und App-Berechtigungen ins Spiel. Nutzen Sie Mobile Device Management, App-Prüfung, starke Authentifizierung und verschlüsselten Speicher.

### Neue Technologiefelder

Pipelines für Machine Learning können unter vergifteten Trainingsdaten, Modelldiebstahl sowie Prompt- oder Eingabemanipulation leiden. High-Performance Computing, Quantenrisiken für heutige Public-Key-Kryptografie und Fehler in Blockchain-Smart-Contracts erscheinen ebenfalls in Prüfungslehrplänen. Die Prüfung erwartet ein Bewusstsein für Risiken und typische Kontrollen, keine tiefen Spezialdetails.

## So funktioniert es in der Praxis

### Überprüfung der Verknüpfung beim Wasserversorger

Feststellungen aus einer Diagrammprüfung:

| Feststellung | Risiko | Behebung |
|---|---|---|
| Direkt gerouteter Pfad vom Unternehmensnetz zu den Steuerungen | Ein kompromittierter Büro-PC kann Steuerungen erreichen | Firewall mit Default Deny, DMZ-Historian, kein direktes Routing |
| Fernzugriff für Lieferanten über gemeinsames Konto ohne MFA | Diebstahl von Zugangsdaten verschafft Steuerungszugriff | Personenbezogene Konten, MFA, Jump Host, Sitzungsaufzeichnung, zeitlich begrenzter Zugriff |
| Engineering-Workstation wird auch für E-Mail genutzt | Schadsoftware erreicht Steuerungslogik | Dedizierte gehärtete Workstation, kein Internet |
| Legacy-Steuerung lässt sich nicht patchen | Bekannte Schwachstellen bleiben offen | Isolation, Allow-Listing an der Grenze, Monitoring |
| Safety Instrumented System teilt sich Netz mit Prozesssteuerung | Ein einziger Fehler beeinträchtigt die Sicherheit | Unabhängiges Netz und eigene Logik für Sicherheitsfunktionen |

### Eine Segmentierungsskizze

```
Internet -- Firewall -- Unternehmens-IT
                           |
                    Firewall (Default Deny)
                           |
                    DMZ: Historian-Replikat, Patch-Server, Jump Host
                           |
                    Firewall (Default Deny, protokollbewusst)
                           |
                    Steuerungsnetz (SCADA-Server, PLCs)
                           |
                    Sicherheitsnetz (getrennt, kein Routing)
```

Daten fließen ausschließlich vom Steuerungsnetz zum DMZ-Historian. Geschäftsbenutzer sehen Dashboards vom Replikat.

### Container-Design-Review

Für die Abrechnungsanwendung: Images in der Pipeline scannen, signieren, mit einem Non-Root-Benutzer und schreibgeschütztem Root-Dateisystem bereitstellen, Netzwerkrichtlinien anwenden, sodass Web-Pods nur App-Pods erreichen, Geheimnisse im Plattform-Vault speichern und einschränken, wer Cluster-Einstellungen ändern darf. Der Zugriff auf die verwaltete Datenbank nutzt private Endpunkte und identitätsbasierte Authentifizierung statt gemeinsamer Passwörter.

### Architekturbefunde vergleichen

Bei einer Entwurfsprüfung sollten das betroffene Betriebsmittel, die überschrittene Grenze, die mögliche Schwachstellenbedingung und die geschäftlichen Folgen festgehalten werden. „Cloudspeicher ist riskant“ ist zu ungenau, um eine Änderung anzuleiten. „Der Bucket für Abrechnungsexporte ist über eine von unabhängigen Diensten verwendete Identität erreichbar“ benennt einen Zugriffsweg, den eine zuständige Person prüfen kann. Unterscheiden Sie inhärente Einschränkungen von Konfigurationsfehlern. Für einen älteren Controller gibt es möglicherweise keinen sicheren Patchpfad. Eine offengelegte Verwaltungskonsole benötigt dagegen eventuell nur einen eingeschränkten Zugangsweg und stärkere Authentifizierung. Die Maßnahmen können verschieden sein. Für beide Befunde braucht es jedoch eine verantwortliche Person, einen Fälligkeitstermin und Nachweise dafür, dass die ausgleichende Kontrolle funktioniert. Bewerten Sie nach wesentlichen Änderungen erneut, denn neue Integrationen können eine Grenze wieder öffnen, die eine frühere Prüfung geschlossen hatte.

:::predict Nachweis: Das Versorgungs-Dashboard überschreitet die Grenze zwischen Unternehmens-IT und einer Steuerungsumgebung. Der Abrechnungsdienst ergänzt Container und eine verwaltete Datenbank. Was sollte die prüfende Person zuerst überprüfen?
Erfassen Sie zuerst die Datenflüsse und Vertrauensgrenzen beider Architekturen, bevor Sie Komponenteneinstellungen als Sicherheitsnachweis akzeptieren. Prüfen Sie beim Versorgungsbetrieb den Pfad zum Historian, die OT-Grenze und die Unabhängigkeit der Sicherheitsfunktionen. Prüfen Sie bei der Abrechnung die Containeridentität, Herkunft der Images, Laufzeitberechtigungen, Datenbankzugriffe und Auditabdeckung. Bewerten Sie jeden Befund nach seinen betrieblichen Auswirkungen und testen Sie die jeweilige Kontrolle an der Grenze.
:::

:::warning Häufige Fehler
- **Annehmen, guter Code beseitige Architekturrisiken.** Fehler im Design bleiben bestehen.
- **OT wie IT behandeln.** Patchen und Scannen können Prozesse stören. Safety geht vor.
- **Dem Cloud-Anbieter für alles vertrauen.** Die Konfiguration durch den Kunden bleibt Ihre Pflicht.
- **Aggregation und Inferenz ignorieren.** Einzelne Elemente wirken harmlos.
- **IoT mit gemeinsamen Standardpasswörtern ausliefern.** Angreifer bauen daraus Botnetze.
- **Verwaltungsebenen übersehen.** Konsolen und Orchestratoren besitzen enorme Macht.
:::

:::exam-lens Prüfungsschwerpunkt
- Identifizieren Sie architektonische Schwachstellen in einem IT-, OT-, Cloud-, Container- oder IoT-Szenario.
- Wählen Sie Gegenmaßnahmen wie Segmentierung, DMZ, starken Fernzugriff, signierte Updates und Image-Scanning.
- Erklären Sie Aggregation, Inferenz und verdeckte Kanäle.
- Kennen Sie die Cloud-Dienst- und Bereitstellungsmodelle sowie das Shared Responsibility Model.
- Wählen Sie kompensierende Kontrollen für Systeme, die nicht gepatcht werden können.
:::

## Zusammenfassung

- Architekturschwächen entstehen aus der Struktur: Vertrauen, Isolation, Defaults, Abhängigkeiten und Sichtbarkeit.
- Segmentierung, Least Privilege und Monitoring begrenzen die Ausbreitung einer Kompromittierung.
- OT benötigt Safety-first-Designs mit strikter Trennung von IT und OT.
- Risiken bei Cloud und Containern konzentrieren sich auf Identität, Konfiguration und gemeinsam genutzte Kernel.
- IoT-Geräte benötigen eindeutige Zugangsdaten und signierte Updates.
- Aggregation und Inferenz legen Informationen offen, selbst wenn einzelne Elemente harmlos erscheinen.
