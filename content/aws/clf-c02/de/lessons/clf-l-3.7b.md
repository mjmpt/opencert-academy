---
id: clf-l-3.7b
exam: clf-c02
lang: de
title: "Analysedienste auf AWS: Kinesis, Glue, Athena, Redshift, EMR und Amazon Quick"
summary: "Die Analysekette vom Erfassen von Streaming-Daten über Katalogisieren, Abfragen, Data Warehousing und Dashboards sowie die Wahl zwischen Athena, Redshift, EMR und OpenSearch."
---

## Szenario

Dasselbe Versicherungsunternehmen speichert jahrelange Schadensdaten als CSV- und Parquet-Dateien in Amazon S3. Niemand außerhalb des Entwicklungsteams kann sie abfragen, weshalb Führungskräfte eine Woche auf jeden Bericht warten. Das Telematikteam erfasst außerdem Fahrdaten von Geräten in 40.000 versicherten Fahrzeugen, etwa einen Messwert pro Fahrzeug alle paar Sekunden, und möchte gefährliches Fahrverhalten innerhalb einer Minute erkennen. Das Finanzteam wünscht sich ein monatliches Dashboard der Schadenskosten nach Region. Der Analyseverantwortliche erhält ein Ticket: „Machen Sie die S3-Daten mit SQL abfragbar, verarbeiten Sie die Fahrzeugdaten in Echtzeit und stellen Sie dem Finanzteam ein Dashboard bereit, ohne ein Rechenzentrum zu kaufen.“

## Was Sie wissen müssen

### Die Analysekette

Die meisten Analysedesigns folgen denselben Schritten. Jeder AWS-Dienst deckt ein oder zwei davon ab.

| Schritt | Frage | Dienste |
|---|---|---|
| **Erfassen** | Wie treffen Daten ein, in Batches oder als Stream? | Amazon Kinesis, Amazon Data Firehose, AWS DataSync |
| **Speichern** | Wo liegen die Daten? | Amazon S3 (Data Lake), Amazon Redshift |
| **Katalogisieren und transformieren** | Was steckt in den Daten, und wie bereinigen wir sie? | AWS Glue |
| **Abfragen und verarbeiten** | Wie stellen wir Fragen an die Daten? | Amazon Athena, Amazon Redshift, Amazon EMR, Amazon OpenSearch Service |
| **Visualisieren** | Wie sehen Benutzer die Antworten? | Amazon Quick |

### Amazon Kinesis

**Amazon Kinesis Data Streams** erfasst und verarbeitet große Ströme von Datensätzen in Echtzeit. Produzenten wie die Fahrzeuggeräte schreiben Datensätze in einen Stream. Konsumenten wie eine Lambda-Funktion oder eine Analyseanwendung lesen sie und reagieren innerhalb von Sekunden. **Amazon Data Firehose** (früher Kinesis Data Firehose) lädt Streaming-Daten mit geringem Einrichtungsaufwand in Ziele wie S3, Redshift oder OpenSearch. Nutzen Sie Kinesis, wenn Daten sofort beim Eintreffen verarbeitet werden müssen und nicht erst Stunden später.

### AWS Glue

**AWS Glue** ist ein serverloser Dienst zur Datenintegration. Seine Bestandteile:

- **Crawler** durchsuchen Daten in S3 und anderen Speichern und leiten das Schema ab.
- Der **AWS Glue Data Catalog** speichert Tabellendefinitionen, damit andere Dienste wie Athena und Redshift wissen, was die Dateien enthalten.
- **ETL-Jobs** extrahieren, transformieren und laden Daten, etwa durch Umwandeln von CSV in Parquet oder Zusammenführen zweier Quellen.

Glue ist häufig der erste Schritt, um einen Data Lake nutzbar zu machen.

### Amazon Athena

**Amazon Athena** ist ein serverloser, interaktiver Abfragedienst, der Standard-SQL direkt auf Daten in Amazon S3 ausführt. Es muss nichts geladen werden, und es gibt keine Server zu verwalten. Sie zahlen für die Datenmenge, die jede Abfrage scannt, sodass komprimierte Spaltenformate wie Parquet und partitionierte Daten die Kosten senken. Athena passt zu Ad-hoc-Fragen auf einem Data Lake.

### Amazon Redshift

**Amazon Redshift** ist ein verwaltetes Data Warehouse im Petabyte-Bereich. Es speichert Daten in einem spaltenorientierten Format, das für komplexe analytische Abfragen über große Datensätze optimiert ist, und viele Benutzer können gleichzeitig Berichte ausführen. **Redshift Serverless** macht die Größenplanung von Clustern überflüssig. Wählen Sie Redshift für häufiges, komplexes Reporting auf strukturierten Daten, bei dem es auf Leistung ankommt.

### Amazon EMR und Amazon OpenSearch Service

- **Amazon EMR** betreibt Big-Data-Frameworks wie Apache Spark und Apache Hadoop als verwalteten Dienst für groß angelegte Verarbeitung und die Vorbereitung von Machine Learning.
- **Amazon OpenSearch Service** bietet Such- und Protokollanalysen und wird häufig für Anwendungsprotokolle und Volltextsuche eingesetzt.

### Amazon Quick

**Amazon Quick** (früher Amazon QuickSight) bietet Business-Intelligence-Dashboards und KI-gestützte Analysen. Benutzer verbinden sich mit Quellen wie Athena, Redshift oder S3, erstellen Visualisierungen und teilen Dashboards im Browser. So sieht das Finanzteam die Schadenskosten, ohne SQL zu schreiben.

### Den passenden Abfragedienst wählen

| Bedarf | Wahl | Begründung |
|---|---|---|
| Gelegentliches SQL auf Dateien in S3 | Athena | Serverlos, Abrechnung pro Abfrage, kein Laden nötig |
| Häufige komplexe Berichte auf großen strukturierten Daten | Redshift | Data Warehouse für hohe Analyseleistung |
| Benutzerdefinierte Spark- oder Hadoop-Verarbeitung | EMR | Verwaltete Open-Source-Frameworks |
| Suche und Protokollanalysen | OpenSearch Service | Volltextsuche und Protokoll-Dashboards |
| Innerhalb von Sekunden auf Daten reagieren | Kinesis Data Streams | Echtzeit-Streaming |

## So funktioniert es in der Praxis

Der Analyseverantwortliche zeichnet das Design auf.

```text
Batch-Pfad (Schadensdateien)
  S3-Bucket claims-lake/raw/        CSV und Parquet, 6 Jahre
  Glue Crawler                      erstellt Tabellen im Data Catalog
  Glue ETL-Job (nächtlich)          CSV zu Parquet, partitioniert nach Jahr/Monat
  Athena                            SQL für Analysten und Führungskräfte
  Amazon Quick                      Finanz-Dashboard, täglich aktualisiert

Streaming-Pfad (Fahrzeugtelematik)
  Geräte                            schreiben Messwerte in Kinesis Data Streams
  Lambda-Konsument                  meldet starkes Bremsen innerhalb von Sekunden
  Amazon Data Firehose              liefert alle Messwerte zur Historie nach S3
```

### Erste Abfrage in Athena

Nachdem der Crawler gelaufen ist, erscheint die Tabelle `claims` im Data Catalog. Ein Analyst öffnet die Athena-Konsole und führt aus:

```text
SELECT region, count(*) AS claims, sum(amount) AS total_cost
FROM claims
WHERE year = 2026
GROUP BY region
ORDER BY total_cost DESC;
```

Athena liest nur die Partition 2026, sodass die Abfrage einen kleinen Teil der Daten scannt und wenig kostet. Führungskräfte erhalten nun noch am selben Tag Antworten.

### Warum nicht schon am ersten Tag Redshift

Redshift wäre für intensives, tägliches Reporting durch viele Benutzer hervorragend geeignet. Heute führt das Unternehmen nur einige Dutzend Abfragen pro Tag aus, weshalb das Abrechnungsmodell von Athena pro Abfrage günstiger ist und keine Kapazitätsplanung erfordert. Der Verantwortliche notiert einen Auslöser für eine spätere Neubewertung: Wenn Abfragevolumen oder Komplexität so stark steigen, dass die Leistung leidet, werden die aufbereiteten Daten in Redshift Serverless geladen.

### Das Finanz-Dashboard

In Amazon Quick verbindet sich der Finanzanalyst mit Athena als Datenquelle, wählt die aufbereitete Schadenstabelle aus und erstellt eine Karte der Kosten nach Region sowie eine monatliche Trendlinie. Das Dashboard wird mit den Finanzverantwortlichen geteilt, die es im Browser ansehen, ohne Zugriff auf die Rohdaten zu benötigen.

## Häufige Fehler

- **Redshift für wenige Ad-hoc-Abfragen auf S3-Dateien verwenden.** Athena ist dafür einfacher und günstiger.
- **Athena für Echtzeitwarnungen einsetzen.** Athena fragt gespeicherte Daten ab; Kinesis verarbeitet Streams direkt beim Eintreffen.
- **Den Data Catalog vergessen.** Athena benötigt Tabellendefinitionen, die Glue Crawler erstellen.
- **Jedes Mal rohe CSV-Dateien scannen.** Konvertieren Sie in Parquet und partitionieren Sie die Daten, um Abfragekosten und Laufzeit zu senken.
- **Amazon Quick mit einer Datenbank verwechseln.** Der Dienst visualisiert Daten aus Quellen und ersetzt kein Data Warehouse.

## Prüfungsschwerpunkt

- Eine Anforderung Kinesis, Glue, Athena, Redshift, EMR, OpenSearch Service oder Amazon Quick zuordnen.
- Wissen, dass Athena SQL direkt auf S3-Daten ausführt und pro Abfrage abrechnet.
- Glue als serverlosen ETL- und Data-Catalog-Dienst erkennen.
- Echtzeit-Streaming (Kinesis) von Batch-Analysen (Athena, Redshift) unterscheiden.
- Amazon Quick, früher QuickSight, als Dienst für Business Intelligence und Dashboards identifizieren.

## Zusammenfassung

- Analysen auf AWS folgen den Schritten Erfassen, Speichern, Katalogisieren, Abfragen und Visualisieren.
- Kinesis erfasst und verarbeitet Streaming-Daten in Echtzeit; Firehose liefert Streams in Speicherziele aus.
- Glue durchsucht, katalogisiert und transformiert Daten; Athena fragt S3 mit SQL ab, ohne Daten zu laden.
- Redshift ist das Data Warehouse für anspruchsvolles analytisches Reporting; EMR betreibt Spark und Hadoop.
- Amazon Quick verwandelt Abfrageergebnisse in gemeinsam genutzte Dashboards.
