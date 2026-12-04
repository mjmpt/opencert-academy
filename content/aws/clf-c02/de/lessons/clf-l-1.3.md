---
id: clf-l-1.3
exam: clf-c02
lang: de
title: "Eine Migration planen: das AWS CAF und die Migrationsstrategien"
summary: "Die Vorteile eines Wechsels zu AWS, die sechs Perspektiven des AWS CAF, die sieben gängigen Migrationsstrategien sowie die Dienste zum Verschieben von Servern, Datenbanken und großen Datenmengen."
---

## Szenario

Eine Krankenhausgruppe betreibt 220 Server in einem alten Rechenzentrum, dessen Vertrag in 18 Monaten ausläuft. Einige Anwendungen sind Herstellerpakete mit Jahreslizenzen. Andere sind selbst entwickelte Java-Anwendungen auf Linux. Ein VMware-Cluster betreibt rund 60 kleine virtuelle Maschinen. Auf einigen Systemen gab es seit Jahren keine Anmeldungen mehr. Der CIO bittet um einen Migrationsplan, der Mitarbeitende, Budget und Risiko abdeckt, nicht nur Server, und möchte jede Anwendung vor der Sitzung des Lenkungsausschusses im nächsten Monat klar einer Kategorie zugeordnet sehen.

## Was Sie wissen müssen

### Warum migrieren

In der Prüfung wird erwartet, dass Sie die Vorteile eines Wechsels zu AWS verstehen, nicht nur die technischen Abläufe. AWS nennt Vorteile der Cloud-Einführung wie geringeres Geschäftsrisiko, verbesserte Leistung bei Umwelt, Sozialem und Unternehmensführung (ESG), höhere Umsätze und gesteigerte betriebliche Effizienz. Im Fall der Krankenhausgruppe ist das Auslaufen des Rechenzentrumsvertrags der Auslöser, doch der geschäftliche Nutzen liegt in schnellerer Bereitstellung neuer Patientendienste, weniger Ausfällen und weniger Personalzeit für Hardware.

### Das AWS Cloud Adoption Framework (AWS CAF)

Das **AWS CAF** ordnet die Empfehlungen von AWS für eine Cloud-Transformation in **sechs Perspektiven**. Jede Perspektive bündelt Fähigkeiten und hat eigene Stakeholder. Eine Migration, die nur die technische Seite plant, gerät meist bei Budget, Kompetenzen oder Governance ins Stocken.

| Perspektive | Stakeholder | Typisches Anliegen |
|---|---|---|
| **Business (Geschäft)** | CEO, CFO, Fachbereichsleitungen | Cloud-Ausgaben mit Geschäftsergebnissen verknüpfen |
| **People (Mitarbeitende)** | Personalabteilung, Teamleitungen, Mitarbeitende | Schulungen, neue Rollen, Kultur und Change Management |
| **Governance** | CIO, Programmmanager, Risikoverantwortliche | Portfolio, Budget, Nutzenverfolgung, Risiko und Compliance |
| **Platform (Plattform)** | Architekten, Ingenieure | Landing Zone, Netzwerk, Umgebungen, Muster |
| **Security (Sicherheit)** | CISO, Sicherheitsteam | Identität, Erkennung, Datenschutz, Reaktion auf Vorfälle |
| **Operations (Betrieb)** | Betriebs- und Support-Teams | Überwachung, Störungsbearbeitung, Patching, Kapazität |

Business, People und Governance bilden die geschäftlichen Fähigkeiten. Platform, Security und Operations bilden die technischen Fähigkeiten. Das CAF beschreibt außerdem Transformationsbereiche (Technologie, Prozess, Organisation und Produkt) sowie eine Reihe von Phasen: Envision, Align, Launch und Scale.

### Die sieben Migrationsstrategien

Die AWS Prescriptive Guidance listet sieben gängige Migrationsstrategien auf, oft als die 7 Rs bezeichnet. Sie wählen pro Anwendung eine Strategie, nachdem Sie Wert, Kosten und Risiko geprüft haben.

| Strategie | Was passiert | Typischer Aufwand |
|---|---|---|
| **Rehost** (Lift and Shift) | Den Server unverändert auf Amazon EC2 verschieben | Gering; schnellster Weg |
| **Relocate** | Eine gesamte VMware-Umgebung ohne Änderungen an den VMs zu VMware Cloud on AWS verschieben | Gering |
| **Replatform** (Lift and Reshape) | Kleine Anpassungen vornehmen, um einen verwalteten Dienst zu nutzen, etwa eine Datenbank auf Amazon RDS | Mittel |
| **Refactor** (Re-Architect) | Die Anwendung neu entwerfen, um Cloud-native Funktionen wie Serverless oder Container zu nutzen | Hoch; größter langfristiger Nutzen |
| **Repurchase** (Drop and Shop) | Die Anwendung durch ein SaaS-Produkt ersetzen | Mittel; Lizenz- und Datenwechsel |
| **Retain** (Revisit) | Sie vorerst dort belassen, wo sie ist, oft wegen einer Abhängigkeit oder einer kürzlichen Investition | Derzeit keiner |
| **Retire** | Sie abschalten, weil sie niemand mehr braucht | Am geringsten; spart sofort Geld |

### Dienste, die Workloads und Daten verschieben

- **AWS Transform MGN** (ehemals AWS Application Migration Service) führt eine kontinuierliche Replikation auf Blockebene von Quellservern zu AWS durch. Sie starten Testinstanzen, prüfen sie und schalten dann um. Es ist der Hauptdienst für Rehost. Ältere Lernmaterialien verwenden den früheren Namen.
- **AWS Database Migration Service (AWS DMS)** verschiebt Datenbanken mit minimaler Ausfallzeit zwischen gleichen oder unterschiedlichen Engines. Die Quelle bleibt während des Umzugs online.
- **AWS DataSync** kopiert Dateidaten über das Netzwerk von lokalem Speicher zu AWS-Speicherdiensten wie Amazon S3 und Amazon EFS.

## So funktioniert es in der Praxis

Die Migrationsleitung führt eine Bestandsaufnahme durch und ordnet die 220 Server in einer Portfolio-Übersicht zu.

```text
Anwendungsportfolio (220 Server)

Kategorie    Anzahl  Beispiele                             Werkzeug
Retire          18   Alte Reporting-Server, keine Logins   keines, Daten vorher archivieren
Retain           6   Laborsystem mit lokalen Geräten       bleibt, Prüfung in Jahr 2
Relocate        60   VMware-Cluster (kleine VMs)           VMware Cloud on AWS
Rehost          92   Eigene Java-Apps auf Linux            AWS Transform MGN
Replatform      24   Selbst verwaltete PostgreSQL-Server   Amazon RDS, AWS DMS
Repurchase      12   Alte E-Mail- und HR-Pakete            SaaS-Produkte
Refactor         8   Terminbuchungs-API                    Serverless-Neudesign, Phase 2

Wellenplan
  Welle 1: Retire (gibt Lizenzen und Rack-Platz frei)
  Welle 2: Rehost und Relocate (hält die Vertragsfrist ein)
  Welle 3: Replatform und Repurchase
  Welle 4: Refactor nach dem Auszug aus dem Rechenzentrum
```

### Umstellung für einen per Rehost migrierten Server

Für jeden Java-Server installiert das Team den Replikationsagenten. AWS Transform MGN kopiert die Festplatten kontinuierlich in einen Staging-Bereich im Zielkonto. Das Team startet eine Testinstanz, prüft die Anwendung und plant eine Umstellung in einem Wartungsfenster. Bei der Umstellung holt die Replikation auf, das Team startet die endgültige Instanz, aktualisiert DNS und lässt den Quellserver für eine Rollback-Frist ausgeschaltet, aber intakt.

### Die menschliche Seite abdecken

Anhand der People-Perspektive planen Personalabteilung und Teamleitungen Schulungen für das Betriebsteam vor Welle 2. Die Governance-Perspektive legt ein Budget pro Welle und eine messbare Nutzenkennzahl fest, etwa eingesparte Stunden beim Patching. Die Security-Perspektive definiert die Kontostruktur und Protokollierung, bevor der erste Server umzieht. Genau das meinte der CIO mit „nicht nur Server“.

## Häufige Fehler

- **Standardmäßig alles per Rehost migrieren.** Rehost ist schnell, aber manche Anwendungen lassen sich besser abschalten oder ersetzen, was mehr Geld spart.
- **Relocate mit Rehost verwechseln.** Relocate verschiebt eine ganze VMware-Umgebung zu VMware Cloud on AWS, ohne die VMs anzufassen. Rehost verschiebt einzelne Server zu EC2.
- **Nur die technischen Perspektiven planen.** Ausgelassene Schulungen und fehlende Budgetverantwortung bremsen Migrationen ebenso oft aus wie technische Probleme.
- **Die Migrationsdienste verwechseln.** Serverreplikation ist AWS Transform MGN. Datenbanken sind AWS DMS. Dateidaten über das Netzwerk sind AWS DataSync.
- **Retain vergessen.** Eine Anwendung vorerst vor Ort zu belassen, ist eine gültige, dokumentierte Entscheidung.

## Prüfungsschwerpunkt

- Nennen Sie die sechs Perspektiven des AWS CAF und unterscheiden Sie geschäftliche von technischen Perspektiven.
- Ordnen Sie eine kurze Beschreibung einer der sieben Migrationsstrategien zu.
- Erkennen Sie die Vorteile der Cloud-Einführung, die AWS nennt, wie geringeres Geschäftsrisiko und bessere betriebliche Effizienz.
- Wählen Sie den richtigen Dienst zum Verschieben von Servern, Datenbanken oder Dateidaten.
- Wissen Sie, dass die People-Perspektive Schulungen, Rollen und Change Management abdeckt.

## Zusammenfassung

- Das AWS CAF gliedert Einführungsempfehlungen in sechs Perspektiven: Business, People, Governance, Platform, Security und Operations.
- Die sieben Strategien sind Rehost, Relocate, Replatform, Refactor, Repurchase, Retain und Retire.
- Jede Anwendung erhält ihre eigene Strategie nach Prüfung von Wert, Aufwand und Risiko.
- AWS Transform MGN verschiebt Server per Rehost mit kontinuierlicher Replikation auf Blockebene; AWS DMS verschiebt Datenbanken mit geringer Ausfallzeit.
- Ein Migrationsplan deckt Mitarbeitende, Budget und Governance ebenso ab wie Server.
