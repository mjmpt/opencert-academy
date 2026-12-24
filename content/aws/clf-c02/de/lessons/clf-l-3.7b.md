---
id: clf-l-3.7b
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.7]
lang: de
title: "Analytikdienste auf AWS: Kinesis, Glue, Athena, Redshift, EMR und AWS Quick"
summary: "Die Analytikkette von der Erfassung von Streamingdaten über Katalogisierung, Abfragen und Data Warehousing bis zu Dashboards sowie die Wahl zwischen Athena, Redshift, EMR und OpenSearch."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon athena, amazon kinesis, aws glue, amazon quick", "Amazon Quick"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/what-is.html
    title: "What is Amazon Athena? (AWS documentation)"
    checked: 2026-12-24
    expect: ["SQL", "Amazon S3"]
  - url: https://docs.aws.amazon.com/glue/latest/dg/what-is-glue.html
    title: "What is AWS Glue? (AWS documentation)"
    checked: 2026-12-24
    expect: ["ETL"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
    title: "What is Amazon Kinesis Data Streams? (AWS documentation)"
    checked: 2026-12-24
    expect: ["real time"]
  - url: https://docs.aws.amazon.com/quick/latest/userguide/what-is.html
    title: "What is AWS Quick? (AWS documentation)"
    checked: 2026-12-24
    expect: ["AWS Quick Sight", "business intelligence", "QuickSight APIs"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/athena/get-query-execution.html
    title: "get-query-execution (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["query-execution-id"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Datenlake und Telemetrie-Pipeline einer Versicherung
Die Versicherung hält sechs Jahre CSV- und Parquet-Schadensdaten in Amazon S3, die Fachbereiche nicht ohne einwöchiges Warten auf Entwickler abfragen können. Zugleich senden 40.000 versicherte Fahrzeuge alle paar Sekunden Fahrtelemetrie mit Bedarf an Sicherheitswarnungen unter einer Minute, und das Controlling braucht ein monatliches regionales Kostendashboard. Die fünfstufige AWS-Analytikkette löst sowohl Echtzeit-Streaming als auch serverloses SQL-Reporting sauber.
:::

## Wie die AWS-Analytikkette von Rohereignissen zu Dashboards fließt

```oca-walkthrough
{
  "id": "clf-l-3-7b-analytics-flow",
  "mode": "flow",
  "platform": "AWS Serverless Analytics & Streaming Pipeline",
  "title": "Von Echtzeit-Fahrzeugtelemetrie und S3-Data-Lakes zu SQL-Abfragen und Dashboards in AWS Quick Sight",
  "caption": "Kinesis und Data Firehose speisen Echtzeit-Datenströme nach S3 ein, AWS Glue katalogisiert und wandelt CSV in Parquet um, Amazon Athena führt serverloses SQL auf S3 aus und AWS Quick Sight rendert Dashboards.",
  "trademark": "Originales Architekturdiagramm von OpenCert Academy auf Basis der AWS-Dokumentation. Amazon Web Services und AWS sind Marken von Amazon.com, Inc. oder seinen verbundenen Unternehmen. OpenCert Academy ist nicht mit Amazon Web Services verbunden und wird nicht von AWS unterstützt.",
  "nodes": [
    { "id": "kin", "role": "Echtzeit-Stream", "label": "Kinesis & Data Firehose" },
    { "id": "s3", "role": "Data Lake", "label": "Amazon S3" },
    { "id": "glue", "role": "Katalog & ETL", "label": "AWS Glue" },
    { "id": "ath", "role": "Serverloses SQL", "label": "Amazon Athena" },
    { "id": "qs", "role": "BI-Dashboards", "label": "AWS Quick Sight" }
  ],
  "edges": [
    { "from": "kin", "to": "s3", "label": "Stream liefern" },
    { "from": "s3", "to": "glue", "label": "katalogisieren & Parquet" },
    { "from": "glue", "to": "ath", "label": "Data-Catalog-Tabellen" },
    { "from": "ath", "to": "qs", "label": "visuelle Berichte" }
  ],
  "steps": [
    {
      "label": "1. Echtzeit-Streams erfassen und reagieren (Kinesis + Data Firehose)",
      "note": "Amazon Kinesis Data Streams nimmt Live-Werte von 40.000 Fahrzeugen auf, damit Lambda starkes Bremsen in Sekunden meldet, während Amazon Data Firehose Rohdaten fortlaufend in Amazon S3 ablegt.",
      "activeNodes": ["kin", "s3"],
      "activeEdge": "kin->s3",
      "states": { "kin": "Warnung unter 1 Min.", "s3": "Rohdaten gespeichert" },
      "badge": "Nutzen Sie Kinesis, wenn Daten beim Eintreffen in Echtzeit verarbeitet werden müssen"
    },
    {
      "label": "2. Schemas erkennen und in Parquet umwandeln (AWS Glue)",
      "note": "Serverlose AWS Glue Crawler leiten Schemas in den Glue Data Catalog ab, und nächtliche Glue-ETL-Jobs verwandeln große CSV-Dateien in komprimierte, partitionierte Parquet-Dateien.",
      "activeNodes": ["s3", "glue"],
      "activeEdge": "s3->glue",
      "states": { "glue": "CSV -> Partitioniertes Parquet" },
      "badge": "Parquet + Partitionierung senken spätere SQL-Scankosten erheblich"
    },
    {
      "label": "3. SQL pro Abfrage direkt auf S3 ausführen (Amazon Athena)",
      "note": "Amazon Athena führt Standard-SQL über den Glue Data Catalog direkt gegen S3 aus, ohne Server zu verwalten oder Daten zu laden, und rechnet streng nach gescannten TB ab.",
      "activeNodes": ["glue", "ath"],
      "activeEdge": "glue->ath",
      "states": { "ath": "SQL pro Abfrage" },
      "badge": "Wechseln Sie zu Amazon Redshift, wenn starkes paralleles BI-Warehousing Cluster rechtfertigt"
    },
    {
      "label": "4. Browser-BI-Dashboards teilen (AWS Quick Sight)",
      "note": "AWS Quick Sight verbindet sich direkt mit Athena, Redshift oder S3, sodass Finanzteams regionale Kostenkarten ohne SQL oder Rohbucket-Zugriff prüfen können.",
      "activeNodes": ["ath", "qs"],
      "activeEdge": "ath->qs",
      "states": { "qs": "Finanz-Dashboard aktiv" },
      "badge": "Antworten visualisieren, ohne Rohdaten in Tabellenkalkulationen zu kopieren"
    }
  ]
}
```

## Zwischen AWS-Analytik- und Abfragediensten wählen

| Analytik-Anforderung | AWS-Dienst | Wichtigstes Prüfungsmerkmal |
|---|---|---|
| **Echtzeit-Streaming-Aufnahme und -Verarbeitung** | **Amazon Kinesis Data Streams** / **Amazon Data Firehose** | Warnungen unter einer Sekunde (Kinesis) und verwaltete Auslieferung nach S3/Redshift/OpenSearch (Firehose) |
| **Serverloses ETL und Metadaten-Data-Catalog** | **AWS Glue** | Crawler leiten Schemas in den **Data Catalog** ab; serverloses **ETL** wandelt CSV -> Parquet um |
| **Ad-hoc-Serverloses-SQL direkt auf S3** | **Amazon Athena** | Keine Server, kein Datenladen; **Abrechnung pro Abfrage (gescannte Daten)** |
| **Spaltenorientiertes Data Warehouse im Petabyte-Bereich** | **Amazon Redshift** (und Redshift Serverless) | Komplexe analytische SQL-Berichte mit hoher Parallelität auf großen strukturierten Tabellen |
| **Verwaltetes Apache Spark / Hadoop Big Data** | **Amazon EMR** | Open-Source-Frameworks für Big Data (Spark, Hadoop, Hive) |
| **Volltextsuche und Anwendungslog-Analytik** | **Amazon OpenSearch Service** | Suchmaschinen und interaktive Dashboards für Betriebslogs |
| **Business-Intelligence-(BI)-Dashboards** | **AWS Quick Sight** | Serverlose Browser-Dashboards und KI-gestützte BI-Analysen |

```sql
-- Serverlose Amazon-Athena-Abfrage, die nur die Parquet-Partition 2026 in S3 liest
SELECT region, count(*) AS claims, sum(amount) AS total_cost
FROM claims
WHERE year = 2026
GROUP BY region
ORDER BY total_cost DESC;
```

:::predict Prüfen Sie vor dem Aufdecken: Ein Analyst muss zehn Ad-hoc-SQL-Abfragen pro Woche auf Parquet-Dateien in Amazon S3 ohne Serververwaltung ausführen, während ein anderes Team täglich parallele BI-Berichte über 50 TB strukturierter Warehouse-Tabellen fährt. Ordnen Sie beide Teams dem richtigen AWS-Dienst zu.
**1. Amazon Athena** für gelegentliches serverloses SQL mit Abrechnung pro Abfrage direkt auf S3. **2. Amazon Redshift** für intensives, hochparalleles strukturiertes Data Warehousing.
:::

:::warning Typische Prüfungsfallen bei Analytik
- **Amazon Athena für Echtzeit-Telemetrie-Warnungen unter einer Sekunde nutzen**: Athena fragt gespeicherte S3-Objekte ab; nutzen Sie **Amazon Kinesis Data Streams** für Echtzeit-Streaming-Ereignisse.
- **AWS Quick mit einer Datenbank verwechseln**: **AWS Quick Sight** ist ein **BI-Visualisierungs- und Dashboard-Dienst** auf Basis von Athena, Redshift oder S3.
- **Glue ETL und Parquet-Konvertierung überspringen**: Das Scannen unkomprimierter CSV-Dateien in Athena erhöht sowohl Latenz als auch Kosten pro gescanntem TB.
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.7 Analytik) Prüfpunkte
- Ordnen Sie alle sieben Dienste sauber zu: **Kinesis / Firehose** (Echtzeit-Streaming), **AWS Glue** (serverloses ETL + Data Catalog), **Athena** (serverloses SQL auf S3, Abrechnung pro Scan), **Redshift** (spaltenorientiertes Petabyte-Warehouse), **EMR** (verwaltetes Spark/Hadoop), **OpenSearch Service** (Suche und Log-Analytik) sowie **AWS Quick Sight** (BI-Dashboards innerhalb von AWS Quick).
:::


## Eine Athena-Ausführung prüfen, ohne eine Abfrage zu starten

Ein Finanzanalyst meldet, dass ein monatlicher Athena-Bericht 18 GiB statt der erwarteten 2 GiB gescannt hat. Der Operator sollte die Ausführungsmetadaten der abgeschlossenen Abfrage prüfen, bevor eine Tabelle geändert oder SQL erneut gestartet wird. Die Abfrage-ID ist ein fiktives Beispiel aus einem Trainingsdatensatz. `get-query-execution` liest diese gespeicherte Ausführung; es führt kein neues SQL aus, liest keine Ergebniszeilen und verändert keine Tabelle. Konto, Region, Workgroup-Rechte und ID entscheiden weiterhin darüber, welche Ausführungen sichtbar sind.

```bash
# Metadaten einer bereits abgeschlossenen Trainingsabfrage lesen. Dies führt kein SQL aus.
aws athena get-query-execution \
  --region us-east-1 \
  --query-execution-id 11111111-2222-3333-4444-555555555555 \
  --query 'QueryExecution.{State:Status.State,ScannedBytes:Statistics.DataScannedInBytes,OutputLocation:ResultConfiguration.OutputLocation,WorkGroup:WorkGroup}' \
  --output json
```

Ein Trainingsfixture kann `SUCCEEDED`, `19327352832` gescannte Bytes (18 GiB) und einen Ausgabepfad unter einem fiktiven Präfix `s3://training-results/` liefern. Der Operator vergleicht die gescannten Bytes, nicht nur die Laufzeit, mit der erwarteten Partition und Zeitspanne im Ticket. Zeigt das Ergebnis 2 GiB und war erfolgreich, prüfen Sie, ob eine andere Abfrage oder Workgroup die unerwartete Rechnung erzeugt hat. Zeigt die gespeicherte Abfrage 18 GiB, kontrollieren Sie Partitionen, Filter und Dateiformate vor einem neuen Lauf. Dieser Befehl liest nur Metadaten; er berechnet keine erneute Athena-Abfrage.

## Verantwortlichkeiten in der Analytikkette klar trennen

Kinesis Data Streams nimmt Streaming-Datensätze auf, die eine Anwendung beim Eintreffen verarbeiten kann. Amazon Data Firehose ist ein verwalteter Lieferpfad, der Datenströme puffert und an unterstützte Ziele ausliefert. Beide Optionen ergänzen sich, sind aber keine synonymen Namen für denselben Vorgang. Für die Telemetrie wählen Sie Stream-Verarbeitung bei schneller Reaktionspflicht und einen Lieferdienst für das geordnete Ablegen in einem S3-Data-Lake. Eine nächtliche Athena-Abfrage auf abgelegten Objekten ist keine Echtzeitreaktion.

AWS Glue liefert Datenintegration und Katalogisierung. Ein Crawler leitet ein Schema ab und aktualisiert Katalogmetadaten; ein ETL-Job transformiert Daten. Ein Crawler repariert fehlerhafte Quelldaten nicht automatisch und garantiert kein effizientes Partitionslayout. Athena führt SQL auf unterstützten Quellen (meist S3) aus und rechnet nach gescannten Daten ab. Redshift dient wiederkehrenden analytischen Warehouse-Workloads mit hoher Parallelität. EMR führt verwaltete Big-Data-Frameworks wie Spark aus. OpenSearch Service unterstützt Suche und operative Log-Analysen. Der Dateneigentümer dokumentiert Quelle der Wahrheit, Ausgabeort und Leserechte.

Der Business-Intelligence-Dienst heißt **AWS Quick Sight** und ist Teil der breiteren Plattform **AWS Quick**. AWS Quick ist das Dachprodukt für Funktionen, die heute über reines Dashboarding hinausgehen. Quick Sight bleibt die Analytik- und Visualisierungsfunktion: Es verbindet Datenquellen, unterstützt Analysen und Dashboards und behält den etablierten Namensraum `quicksight` in bestehenden APIs und Integrationen. Ein Ticket für ein regionales Finanz-Dashboard verweist auf AWS Quick Sight; eine Anfrage nach der breiteren Plattform AWS Quick darf nicht auf „nur ein Dashboard-Dienst“ verkürzt werden.

Eine sichere Abnahmeprüfung für den Dashboard-Piloten bestätigt, dass der Bericht Konto, Monat, Währung und Kostendimension korrekt anzeigt und die Datenquelle dem vorgesehenen Athena- oder Warehouse-Datensatz entspricht. Schlägt die Prüfung fehl, weil Regionen zusammengefasst oder ein veraltetes Zeitfenster geladen wurden, ist die Grafik trotz sauberer Darstellung fachlich falsch. Sichern Sie Berichtsname, Filtereinstellungen, Quelle und Aktualisierungszeitstempel für die Reproduzierbarkeit.

:::predict Ein monatliches Dashboard ist langsam, und der Ingenieur soll belegen, ob eine frühere Athena-Abfrage abgeschlossen wurde und wie viele Quelldaten sie gescannt hat. Welcher Befehl ist eine reine Leseprüfung, und welche Operation verursacht tatsächlich Scan-Kosten?
Nutzen Sie `aws athena get-query-execution` mit der bekannten Ausführungs-ID, um gespeicherten Status und Scan-Statistik zu prüfen. Es führt kein SQL aus. Das Absenden oder erneute Ausführen einer Abfrage verarbeitet Daten und kann Athena-Abfragekosten verursachen. Zeigen die Metadaten einen großen Scan, prüfen Sie zuerst Partitionen und Filter.
:::

:::warning Metadatenprüfung nicht mit einem Abfragetest verwechseln
Ein erfolgreicher Aufruf von `get-query-execution` beweist, dass der Aufrufer diesen Ausführungsdatensatz lesen darf. Er führt kein SQL erneut aus, prüft nicht den aktuellen Tabelleninhalt und beweist nicht, dass ein neuer Bericht dieselbe Datenmenge scannt. Notieren Sie Workgroup und Ausführungs-ID und prüfen Sie den gespeicherten Status vor einer eigenen Testabfrage.
:::

:::exam-lens Analytik-Erkennung für das Lernziel clf-3.7
Kinesis Data Streams unterstützt Echtzeit-Aufnahme und -Verarbeitung von Datenströmen. Data Firehose liefert Streaming-Datensätze an unterstützte Ziele. Glue katalogisiert und transformiert. Athena ist serverloses SQL meist auf S3. Redshift ist ein Data Warehouse, EMR führt Big-Data-Frameworks aus und OpenSearch unterstützt Suche und operative Analysen. AWS Quick ist die breite Plattform, während AWS Quick Sight deren BI- und Dashboard-Funktion ist. Ein Metadaten-Lesen mit Athena `GetQueryExecution` prüft eine bestehende Ausführung und führt kein SQL aus.
:::
