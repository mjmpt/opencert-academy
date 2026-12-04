---
id: clf-l-3.4
exam: clf-c02
lang: de
title: "Datenbanken auf AWS: RDS, Aurora, DynamoDB und spezialisierte Engines"
summary: "Selbst verwaltete im Vergleich zu verwalteten Datenbanken, relational im Vergleich zu NoSQL, welche spezialisierte Engine zu Caching, Graphen oder Dokumenten passt und wie AWS DMS eine Datenbank mit geringer Ausfallzeit migriert."
---

## Szenario

Ein Reisebuchungsunternehmen betreibt Oracle auf zwei Servern im eigenen Rechenzentrum. Das Datenbankteam verbringt jedes Quartal zwei Tage mit Patching und Backup-Prüfungen, und eine defekte Festplatte verursachte im letzten Jahr einen sechsstündigen Ausfall. Die neue mobile App benötigt einen Warenkorbspeicher, der bei jeder Größenordnung in wenigen Millisekunden antwortet, auch bei Flash Sales. Das Betrugspräventionsteam möchte Netzwerke verknüpfter Konten aufspüren, die Karten, Geräte und Adressen teilen. Der Datenverantwortliche erhält ein Ticket: „Schlagen Sie für jeden Bedarf eine Datenbank vor sowie einen Weg, Oracle mit weniger als einer Stunde Ausfallzeit umzuziehen.“

## Was Sie wissen müssen

### Selbst verwaltet oder verwaltet

Sie können eine Datenbank auf AWS auf zwei Arten betreiben.

| Ansatz | Sie verwalten | AWS verwaltet | Wann wählen |
|---|---|---|---|
| **Datenbank auf Amazon EC2** | Engine-Installation, Patching, Backups, Replikation, Failover, Betriebssystem | Hardware, Hypervisor | Ungewöhnliche Engine oder Version, Zugriff auf Betriebssystemebene erforderlich |
| **Verwalteter Datenbankdienst** | Schema, Daten, Benutzer, Tuning, selbst gewählte Einstellungen | Bereitstellung, Patching, Backups, Failover, Hardware | Die meisten Workloads, um Routinearbeit zu beseitigen |

Die vierteljährlichen Patch- und Backup-Wochenenden sind genau die Art von Arbeit, die ein verwalteter Dienst übernimmt.

### Relationale Datenbanken: Amazon RDS

Eine **relationale Datenbank** speichert Daten in Tabellen mit Zeilen und Spalten, erzwingt Beziehungen und wird mit SQL abgefragt. **Amazon Relational Database Service (Amazon RDS)** betreibt relationale Engines als verwalteten Dienst. Zu den unterstützten Engines gehören MySQL, PostgreSQL, MariaDB, Oracle, Microsoft SQL Server und IBM Db2. RDS übernimmt:

- **Automatisierte Backups** mit Point-in-Time-Wiederherstellung sowie manuelle Snapshots.
- **Patching** innerhalb eines von Ihnen gewählten Wartungsfensters.
- **Multi-AZ-Bereitstellungen**: ein Standby in einer anderen Availability Zone mit automatischem Failover.
- **Read Replicas**: Kopien, die Lesezugriffe bedienen und die primäre Datenbank entlasten.

### Amazon Aurora

**Amazon Aurora** ist eine von AWS für die Cloud entwickelte relationale Datenbank-Engine, die mit **MySQL** und **PostgreSQL** kompatibel ist. Ihre Speicherschicht ist über mehrere Availability Zones verteilt und wächst automatisch. **Aurora Serverless** passt die Kapazität dem Bedarf an. Wählen Sie Aurora, wenn Sie MySQL- oder PostgreSQL-Kompatibilität mit höherer Leistung und Verfügbarkeit als bei einer Standard-Engine auf RDS wünschen.

### NoSQL: Amazon DynamoDB

**NoSQL**-Datenbanken speichern Daten in flexiblen Formaten wie Schlüssel-Wert-Paaren oder Dokumenten und skalieren horizontal. **Amazon DynamoDB** ist eine **Serverless-NoSQL**-Datenbank für Schlüssel-Wert- und Dokumentdaten. Sie erstellen eine Tabelle und wählen einen Primärschlüssel; es gibt keine Server oder Instance-Größen. Der Dienst liefert Antwortzeiten im einstelligen Millisekundenbereich bei jeder Skalierung. Die **On-demand**-Kapazität rechnet pro Anfrage ab, und **Global Tables** replizieren Daten über Regionen hinweg. Der Warenkorb passt zu DynamoDB.

### Spezialisierte Datenbanken

| Bedarf | Dienst | Hinweise |
|---|---|---|
| In-Memory-Cache, Sitzungsspeicher | **Amazon ElastiCache** | Valkey, Redis OSS oder Memcached; Lesezugriffe im Mikrosekundenbereich vor einer Datenbank |
| Dauerhafte In-Memory-Datenbank | **Amazon MemoryDB** | Kompatibel mit Valkey und Redis OSS, mit Dauerhaftigkeit |
| Graphbeziehungen | **Amazon Neptune** | Betrugsringe, soziale Netzwerke, Empfehlungsgraphen |
| JSON-Dokumente mit MongoDB-Kompatibilität | **Amazon DocumentDB** | Dokument-Workloads mit MongoDB-Treibern |
| Data Warehouse für Analysen | **Amazon Redshift** | Große analytische Abfragen, behandelt in der Lektion zu Analysen |

### Relational oder NoSQL

| Frage | Relational (RDS, Aurora) | NoSQL (DynamoDB) |
|---|---|---|
| Datenstruktur | Festes Schema, verknüpfte Tabellen | Flexible Elemente, schlüsselbasierter Zugriff |
| Abfragen | Komplexe Joins und Ad-hoc-SQL | Bekannte Zugriffsmuster über Schlüssel |
| Skalierung | Überwiegend vertikal, ergänzt durch Read Replicas | Horizontal, praktisch unbegrenzt |
| Typische Verwendung | Bestellungen, Buchhaltung, ERP | Warenkörbe, Sitzungen, Benutzerprofile, Spielstände |

### Datenbanken migrieren: AWS DMS

**AWS Database Migration Service (AWS DMS)** überträgt Daten von einer Quelldatenbank zu einem Ziel auf AWS. Die Quelle bleibt während des Umzugs nutzbar, und DMS kann laufende Änderungen bis zur Umstellung weiter replizieren, was die Ausfallzeit kurz hält. Der Dienst unterstützt **homogene** Migrationen (Oracle zu Oracle) und **heterogene** Migrationen (Oracle zu Aurora PostgreSQL). Bei heterogenen Umzügen konvertieren das **AWS Schema Conversion Tool** und DMS Schema Conversion das Schema und die Codeobjekte.

## So funktioniert es in der Praxis

Der Datenverantwortliche verfasst den Vorschlag.

```text
Bedarf                        Dienst                        Begründung
Buchungsdatenbank (Oracle)    Amazon RDS for Oracle,        Gleiche Engine, Patching und
                              Multi-AZ                      Backups verwaltet, Standby in 2. AZ
Warenkorb                     Amazon DynamoDB, On-Demand    Millisekunden bei jeder Skalierung,
                                                            keine Server, Abrechnung pro Anfrage
Sitzungs- und Such-Cache      Amazon ElastiCache (Valkey)   Lesezugriffe im Mikrosekundenbereich für häufige Daten
Betrugsringe                  Amazon Neptune                Graphabfragen über gemeinsame
                                                            Karten, Geräte und Adressen
Migration                     AWS DMS, vollständiges Laden  Quelle bleibt aktiv, Umstellung in
                              plus laufende Replikation     einem kurzen Wartungsfenster
```

### Der Oracle-Umstellungsplan

1. Erstellen Sie die RDS-for-Oracle-Instance mit Multi-AZ, einer Backup-Aufbewahrungsfrist und einem Wartungsfenster außerhalb der Buchungsspitzenzeiten.
2. Erstellen Sie eine DMS Replication Instance, Quell- und Ziel-Endpunkte sowie einen Task mit **Full Load und Change Data Capture**.
3. Lassen Sie die vollständige Datenübertragung durchlaufen, während Buchungen weiter auf den alten Servern stattfinden. DMS übernimmt anschließend laufende Änderungen.
4. Stoppen Sie im Wartungsfenster Schreibvorgänge auf der Quelle, lassen Sie DMS die letzten Änderungen anwenden, stellen Sie die Anwendung auf den RDS-Endpunkt um und testen Sie.
5. Belassen Sie die alten Server eine Woche lang im Nur-Lese-Modus als Rückfalloption.

### Einstellungen, die weiterhin beim Team liegen

```text
aws rds create-db-instance --db-instance-identifier bookings-prod --engine oracle-se2 --db-instance-class db.m6i.xlarge --allocated-storage 500 --multi-az --backup-retention-period 14 --storage-encrypted --master-username admin --manage-master-user-password
```

Der Befehl zeigt, worüber Sie bei einem verwalteten Dienst weiterhin selbst entscheiden: Engine, Größe, Speicher, Multi-AZ, Backup-Aufbewahrung und Verschlüsselung. Das Master-Passwort wird in AWS Secrets Manager statt in der Befehlszeile gespeichert.

## Häufige Fehler

- **Eine Datenbank auf EC2 betreiben, um Geld zu sparen, ohne die Arbeitszeit des Teams einzurechnen.** Patching, Backups und Failover bedeuten echten Aufwand; RDS übernimmt diese Aufgaben.
- **Multi-AZ mit Read Replicas verwechseln.** Multi-AZ dient der Verfügbarkeit mit automatischem Failover. Read Replicas dienen der Skalierung von Lesezugriffen.
- **DynamoDB für komplexe Joins und Ad-hoc-Berichte wählen.** NoSQL passt zu bekannten Zugriffsmustern; relationale Datenbanken passen zu komplexen Abfragen.
- **Annehmen, Aurora sei ein eigener SQL-Dialekt.** Aurora ist kompatibel mit MySQL und PostgreSQL.
- **ElastiCache als führendes Datensystem behandeln.** Es handelt sich um einen Cache; die maßgeblichen Daten gehören in eine Datenbank.

## Prüfungsschwerpunkt

- Den Unterschied zwischen einer Datenbank auf EC2 und einem verwalteten Datenbankdienst erklären.
- RDS oder Aurora für relationale Anforderungen und DynamoDB für Serverless-NoSQL-Anforderungen auswählen.
- Spezialisierte Anforderungen ElastiCache, MemoryDB, Neptune und DocumentDB zuordnen.
- Wissen, was Multi-AZ und Read Replicas jeweils bereitstellen.
- AWS DMS für Datenbankmigrationen mit minimaler Ausfallzeit, auch zwischen verschiedenen Engines, erkennen.

## Zusammenfassung

- Verwaltete Datenbanken nehmen Ihrem Team Bereitstellung, Patching, Backups und Failover ab.
- RDS betreibt MySQL, PostgreSQL, MariaDB, Oracle, SQL Server und Db2; Aurora ist die MySQL- und PostgreSQL-kompatible Engine von AWS.
- DynamoDB ist Serverless-NoSQL mit Leistung im einstelligen Millisekundenbereich bei jeder Skalierung.
- ElastiCache übernimmt Caching, Neptune verarbeitet Graphen, DocumentDB verwaltet MongoDB-kompatible Dokumente.
- AWS DMS migriert Datenbanken, während die Quelle weiterläuft.
