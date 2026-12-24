---
id: clf-l-3.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.4]
lang: de
title: "Datenbanken auf AWS: RDS, Aurora, DynamoDB und spezialisierte Engines"
summary: "Selbst betriebene gegen verwaltete Datenbanken, relational gegen NoSQL, welche spezialisierte Engine zu Caching, Graphen oder Dokumenten passt und wie AWS DMS Datenbanken mit geringer Ausfallzeit verschiebt."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html
    title: "What is Amazon RDS? (AWS documentation)"
    checked: 2026-11-24
    expect: ["relational database", "Db2"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/CHAP_AuroraOverview.html
    title: "What is Amazon Aurora? (AWS documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html
    title: "What is Amazon DynamoDB? (AWS documentation)"
    checked: 2026-11-24
    expect: ["serverless", "NoSQL"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/WhatIs.html
    title: "What is Amazon ElastiCache? (AWS documentation)"
    checked: 2026-11-24
    expect: ["cache", "Valkey"]
  - url: https://docs.aws.amazon.com/neptune/latest/userguide/intro.html
    title: "What Is Amazon Neptune? (AWS documentation)"
    checked: 2026-11-24
    expect: ["graph"]
  - url: https://docs.aws.amazon.com/documentdb/latest/developerguide/what-is.html
    title: "What is Amazon DocumentDB? (AWS documentation)"
    checked: 2026-11-24
    expect: ["MongoDB"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/Welcome.html
    title: "What is AWS Database Migration Service? (AWS documentation)"
    checked: 2026-11-24
    expect: ["migrate"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZSingleStandby.html
    title: "Multi-AZ DB instance deployments for Amazon RDS (AWS documentation)"
    checked: 2026-12-24
    expect: ["standby DB instance", "can't use a standby replica to serve read traffic"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-instances.html
    title: "describe-db-instances (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Describes provisioned RDS instances", "DBInstanceIdentifier"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Datenbank-Modernisierung einer Reisebuchungsplattform
Eine Reisebuchungsplattform betreibt Oracle auf zwei lokalen Servern, auf denen DBAs jedes Quartal zwei Tage für Patching und Backup-Tests aufwenden; ein defektes Laufwerk verursachte im Vorjahr einen sechsstündigen Ausfall. Zugleich braucht das Mobilteam einen Warenkorb für Blitzverkäufe mit Antwortzeiten im einstelligen Millisekundenbereich auf jeder Skala, und Betrugsanalysten müssen vernetzte Ringe aus geteilten Karten und Geräten abfragen. Die Zuordnung zu **spezialisierten verwalteten AWS-Datenbanken** und **AWS DMS** beendet Patch-Wochenenden und senkt die Umstellungszeit unter eine Stunde.
:::

## Selbst betriebene EC2-Datenbanken gegen verwaltete AWS-Datenbankdienste

Eine Datenbank direkt auf **Amazon EC2** lohnt sich nur, wenn Sie Betriebssystemzugriff oder eine nicht unterstützte Alt-Engine benötigen, weil OS- und Engine-Patching, Backups, Replikation und Failover bei Ihnen bleiben. Eine **verwaltete AWS-Datenbank** lagert Bereitstellung, Hardware, Patching, automatisierte Backups und Multi-AZ-Failover an AWS aus, während Sie sich auf Schemas, Abfragen, Verschlüsselung und Sicherheit konzentrieren.

## Entscheidungsmatrix für spezialisierte AWS-Datenbanken

| Workload / Zugriffsmuster | AWS-Datenbankdienst | Kernfakten für die Prüfung |
|---|---|---|
| **Verwaltetes relationales SQL (6 Engines)** | **Amazon RDS** | Unterstützt **MySQL, PostgreSQL, MariaDB, Oracle, Microsoft SQL Server, IBM Db2**; **Multi-AZ** = Hochverfügbarkeit und automatisches Failover; **Read Replicas** = Leseleistung skalieren |
| **Cloud-natives MySQL / PostgreSQL in großem Maßstab** | **Amazon Aurora** | Für die Cloud entwickelt; kompatibel mit **MySQL** und **PostgreSQL**; verteilter Speicher über mehrere AZs mit automatischem Wachstum; **Aurora Serverless** skaliert Compute automatisch |
| **Serverloses Key-Value / NoSQL auf jeder Skala** | **Amazon DynamoDB** | **Serverloses NoSQL** mit **einstelliger Millisekunden-Latenz** auf jeder Skala; On-Demand-Abrechnung pro Anfrage; **Global Tables** für regionsübergreifende Replikation |
| **In-Memory-Caching im Mikrosekundenbereich** | **Amazon ElastiCache** | Verwaltete Caching-Schicht mit **Valkey**, Redis OSS oder Memcached vor Datenbanken (nicht das führende System) |
| **Dauerhafte In-Memory-Redis/Valkey-DB** | **Amazon MemoryDB** | Kompatibel mit Valkey / Redis OSS und voller Multi-AZ-**Dauerhaftigkeit** |
| **Stark vernetzte Graph-Abfragen** | **Amazon Neptune** | Verwaltete **Graph**-Datenbank für Betrugsringe, soziale Netze und Wissensgraphen |
| **MongoDB-kompatible JSON-Dokumente** | **Amazon DocumentDB** | Verwaltete JSON-Dokumentendatenbank mit Unterstützung für **MongoDB**-Treiber |
| **Analytisches Data Warehouse im Petabyte-Bereich** | **Amazon Redshift** | Spaltenorientiertes OLAP-Data-Warehouse für aufwendige BI-Berichte |

## Ausfallzeiten mit AWS Database Migration Service (AWS DMS) minimieren

**AWS DMS** repliziert Daten aus einer lokalen oder Cloud-Datenbank nach AWS, **während die Quelle online bleibt und weiter Verkehr annimmt** (Full Load plus laufendes Change Data Capture / CDC). DMS unterstützt **homogene** Migrationen (Oracle -> RDS Oracle) und **heterogene** Migrationen (Oracle -> Aurora PostgreSQL, kombiniert mit **AWS Schema Conversion Tool / DMS Schema Conversion** zur Konvertierung von Schemas und Stored Procedures).

```bash
# Geprüfte Konfiguration einer Trainings-DB-Instanz lesen. Dies ist eine reine Leseanfrage.
aws rds describe-db-instances \
  --db-instance-identifier ledger-train \
  --query 'DBInstances[0].{Status:DBInstanceStatus,MultiAZ:MultiAZ,Endpoint:Endpoint.Address,Public:PubliclyAccessible}' \
  --region eu-west-1 \
  --output json
```

```json
{
  "Status": "available",
  "MultiAZ": true,
  "Endpoint": "ledger-train.abcexample.eu-west-1.rds.amazonaws.com",
  "Public": false
}
```

## Ausfallsicherung von Lesekapazität trennen

Die beiden RDS-Funktionen aus der Vorhersage lösen unterschiedliche Probleme. Eine standardmäßige Multi-AZ-DB-Instanz hält ein synchrones Standby in einer anderen Availability Zone für Verfügbarkeit und verwaltetes Failover vor. Dieses Standby ist kein Lese-Endpunkt für Berichtsverkehr. Ein Read Replica nutzt asynchrone Replikation für geeignete Leseabfragen und kann daher leicht hinter dem Writer zurückliegen. Ein RDS Multi-AZ DB Cluster ist ein eigener Bereitstellungstyp mit einem Writer und zwei Reader-Instanzen, die sowohl Leseabfragen bedienen als auch als Failover-Ziele dienen können. Prüfen Sie immer den konkreten Bereitstellungstyp, statt anzunehmen, jede Bezeichnung mit Multi-AZ biete dasselbe Leseverhalten.

Für die Reiseplattform braucht der Buchungs-Writer Transaktionskonsistenz und einen Wiederherstellungsplan; eine unterstützte Multi-AZ-Bereitstellung fängt einen Ausfall einer Availability Zone ab. Der Warenkorb für Blitzverkäufe hat schlüsselbasierte Zugriffe und stark schwankende Nachfrage, weshalb DynamoDB besser passt als ein relationales Design. Die fünffache Berichtslast ist eine andere Frage: Wenn Berichte leichten Replikat-Lag tolerieren und schreibgeschützt sind, kann ein Read Replica den Writer entlasten. Bei Bedarf an absolut frischen bestätigten Werten prüfen Sie zuerst Abfragepläne, Indizes, Verbindungslimits und das Zeitfenster. Ein Replica ist keine kostenlose Konsistenzgarantie und behebt keine schlechte Abfrage, die jede Zeile durchscannt.

Nutzen Sie die CLI-Antwort als Konfigurationsbeleg. Im simulierten Fixture zeigen `Status: available`, `MultiAZ: true` und `Public: false`, dass die Instanz aktuell verfügbar ist, Multi-AZ aktiviert wurde und RDS die Instanz nicht als öffentlich zugänglich markiert. Diese Werte beweisen weder ein tatsächlich erfolgtes Failover noch dessen Wiederherstellungszeit, die Erreichbarkeit durch einen Client oder die Einhaltung von Latenzzielen. Der Bezeichner `ledger-train` und der Endpunkt `abcexample` sind synthetische Fixture-Werte. Verwenden Sie das Beispiel nicht als echten Datenbank-Endpunkt.

Definieren Sie vor der Dienstwahl einen messbaren Akzeptanzplan. Beispielsweise kann das Team eine repräsentative Berichtsabfrage mit fünffacher Normalparallelität ausführen, p95-Latenz und Writer-CPU messen und das Ergebnis vor sowie nach dem Umleiten des Leseverkehrs auf ein freigegebenes Replica vergleichen. Unabhängig davon lässt sich Failover in einer Nicht-Produktionsumgebung testen, inklusive der Zeit bis zur Wiederverbindung und Prüfung einer bekannten Buchungszeile. Dies sind kundenseitige Testkriterien, keine AWS-Standardwerte oder Verfügbarkeitsgarantien. Halten Sie einen Rollback-Plan für Verbindungsänderungen bereit, etwa das Zurückstellen auf den früheren Writer-Endpunkt bei zu hohem Lag oder Fehlerraten.

## Eine Engine-Migration als Änderung planen, nicht als Kopie

AWS DMS kann eine Vollladung durchführen und laufende Änderungen der Quelle erfassen, aber ein laufender Replikationstask allein beweist noch nicht, dass Zielschema oder Anwendung bereit sind. Ein homogener Umzug von Oracle zu RDS Oracle bewahrt mehr Engine-Verhalten. Ein heterogener Umzug von Oracle zu Aurora PostgreSQL erfordert Schemakonvertierung und Anwendungstests; DMS verschiebt Daten, während AWS Schema Conversion Tool bzw. DMS Schema Conversion Schemaobjekte erkennt und umwandelt. Stored Procedures, Datentypen, Sequenzen, SQL-Funktionen und herstellerspezifische Syntax verdienen eine explizite Nachprüfung, da die konvertierte Ausgabe oft manuelle Anpassungen benötigt.

Inventarisieren Sie für eine risikoarme erste Migration Tabellen, ungefähres Datenvolumen, Abhängigkeiten und Wiederherstellungsverantwortliche vor dem Start. Prüfen Sie während der Vollladung Task-Status und Tabellenstatistiken. Sobald CDC aufgeholt hat, vergleichen Sie Zeilenanzahlen repräsentativer Tabellen, führen Anwendungslesevorgänge aus und prüfen, dass Testschreibvorgänge im Ziel erscheinen. Eine Prüfsumme oder Kennzahl schafft zusätzliches Vertrauen, ersetzt aber nicht die Prüfung wichtiger Beziehungen und echter Transaktionspfade. Vereinbaren Sie vor dem Cutover den maximalen Replikations-Lag und ein abschließendes Schreib-Freeze-Fenster mit dem Dienstverantwortlichen.

Besteht das Ziel die Abnahme nicht, stoppen Sie den Cutover und lassen den ursprünglichen Writer maßgeblich. Lassen Sie niemals einen Teil der Clients bereits auf das Ziel schreiben, während andere weiter die Quelle beschreiben. Sobald beide Datenbanken Produktionsschreibvorgänge erhalten haben, kann ein einfacher DNS-Rückwechsel Daten verlieren oder aufspalten. Der Änderungsplan muss beschreiben, wie Schreibvorgänge pausiert, Logs gesichert, die maßgebliche Datenbank bestimmt und zielseitige Änderungen abgeglichen werden. Halten Sie die alte Datenbank nach einem erfolgreichen Cutover nur gemäß freigegebenem Plan im Lesemodus und bauen Sie sie erst nach bestätigten Backups, Monitoring und Abnahme zurück. AWS DMS senkt die Ausfallzeit in geeigneten Fällen; es macht ein Rollback nicht automatisch sicher.

```text
Datenbankzuordnung für die Reisebuchungsplattform:
- Kernbuchungen (Oracle)       -> Amazon RDS for Oracle Multi-AZ (live migriert über AWS DMS)
- Blitzverkaufs-Warenkorb      -> Amazon DynamoDB (On-Demand serverloses NoSQL)
- Sitzungs- und Such-Cache     -> Amazon ElastiCache (Valkey)
- Betrugsring-Erkennung        -> Amazon Neptune (Graphdatenbank)
```

:::predict Prüfen Sie vor dem Aufdecken: Eine Anwendung mit **Amazon RDS** benötigt (1) automatisches Failover bei Ausfall einer Availability Zone und (2) zusätzliche Kapazität für eine 5-fache Spitze bei Leseberichten ohne Überlastung der Primär-DB. Welche zwei getrennten RDS-Funktionen lösen diese Anforderungen?
**1. RDS Multi-AZ** stellt ein synchrones Standby in einer anderen Availability Zone für **Hochverfügbarkeit und automatisches Failover** bereit. **2. RDS Read Replicas** entlasten und skalieren **leseintensiven Verkehr** asynchron.
:::

:::warning Typische Datenbank-Prüfungsfallen
- **RDS Multi-AZ mit Read Replicas verwechseln**: Multi-AZ = Verfügbarkeit/Failover; Read Replicas = Lese-Skalierung.
- **DynamoDB für komplexe Ad-hoc-SQL-Joins wählen**: Komplexe Joins über mehrere Tabellen gehören in relationales **RDS** oder **Aurora**; **DynamoDB** glänzt bei schlüsselbasierten Zugriffen in großem Maßstab.
- **ElastiCache als dauerhafte Primärdatenbank behandeln**: ElastiCache ist ein flüchtiger Cache; wählen Sie **MemoryDB** für dauerhaften Valkey-/Redis-Speicher.
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.4) Prüfpunkte
- Ordnen Sie alle Engines schnell zu: **RDS** (MySQL, PostgreSQL, MariaDB, Oracle, SQL Server, **Db2**), **Aurora** (Cloud-natives MySQL/PostgreSQL), **DynamoDB** (serverloses NoSQL, einstellige ms), **ElastiCache** (Valkey/Redis/Memcached-Cache), **MemoryDB** (dauerhaftes In-Memory), **Neptune** (Graph) und **DocumentDB** (MongoDB-kompatibles JSON).
- Kennen Sie **Multi-AZ** (automatisches Failover) gegen **Read Replicas** (Lese-Skalierung).
- Wählen Sie **AWS DMS** für homogene oder heterogene Datenbankmigrationen mit minimaler Ausfallzeit (mit **Schema Conversion Tool** beim Engine-Wechsel).
:::
