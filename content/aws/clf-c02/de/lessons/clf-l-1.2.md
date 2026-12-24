---
id: clf-l-1.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.2]
lang: de
title: "Gut auf AWS entwerfen: die sechs Säulen des Well-Architected Framework"
summary: "Operational Excellence, Security, Reliability, Performance Efficiency, Cost Optimization und Sustainability, die zugrunde liegenden Designprinzipien und wie eine Well-Architected-Prüfung aus Befunden Verbesserungen macht."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
    title: "AWS Well-Architected Framework (AWS documentation)"
    checked: 2026-11-24
    expect: ["secure, reliable, efficient, cost-effective, and sustainable"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain1.html
    title: "CLF-C02 exam guide, Domain 1: Cloud Concepts"
    checked: 2026-11-24
    expect: ["Well-Architected"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wellarchitected/get-workload.html
    title: "get-workload (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Get an existing workload", "ReviewOwner"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/APIReference/API_ListAnswers.html
    title: "ListAnswers API and error responses (AWS documentation)"
    checked: 2026-12-24
    expect: ["ResourceNotFoundException", "The requested resource was not found"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wellarchitected/list-answers.html
    title: "list-answers (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["List of answers for a particular workload and lens", "PillarId"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Postmortem der Zahnarzt-Buchungsplattform
Eine SaaS-Buchungsplattform für Zahnarztpraxen erlitt in einem Quartal zwei schwere Vorfälle: Ein übermüdeter Ingenieur legte um 02:00 Uhr per manuellem Konsolenklick einen Load Balancer lahm, und ein einzelner Datenbankserver fiel ohne Standby aus, was eine fünfstündige Backup-Wiederherstellung erzwang. Zugleich stieg die monatliche AWS-Rechnung bei gleichbleibendem Traffic um 40 %. Eine Prüfung nach dem **AWS Well-Architected Framework** ordnet jede Lücke den **sechs Säulen** zu und macht bewusste Kompromisse zu priorisierten Maßnahmen.
:::

## Die sechs Säulen des AWS Well-Architected Framework

Das **AWS Well-Architected Framework** unterstützt Teams dabei, **sichere, zuverlässige, effiziente, kostengünstige und nachhaltige** Cloud-Systeme zu bauen. Beherrschen Sie alle sechs Säulen sicher und erkennen Sie, welcher Fehler oder welche Best Practice zu welcher Säule gehört:

| Säule | Schwerpunkt | Typische Designprinzipien und Praktiken | Befund bei der Buchungsplattform |
|---|---|---|---|
| **1. Operational Excellence** | Systeme betreiben und überwachen; Prozesse laufend verbessern | Betrieb als Code, **häufige, kleine, umkehrbare Änderungen**, Runbooks pflegen, aus schuldfreien Nachbesprechungen lernen | Manuelle Konsolenänderung um 02:00 Uhr am produktiven Load Balancer |
| **2. Security** | Daten, Identitäten und Systeme schützen | Starke Identitätsbasis (Least Privilege, MFA), Nachvollziehbarkeit über Logs, Schutz auf allen Ebenen, Verschlüsselung bei Übertragung und Speicherung | Drei Ingenieure teilen sich ein einziges Admin-Login |
| **3. Reliability** | Nach Ausfällen automatisch wiederherstellen und Nachfrage erfüllen | Wiederherstellung testen, **automatische Erholung nach Ausfällen**, horizontale Skalierung über mehrere AZs, keine Kapazitätsschätzung | Einzelne Datenbank ohne Multi-AZ-Standby; Restores nie getestet |
| **4. Performance Efficiency** | Rechenressourcen bei sich ändernden Anforderungen effizient nutzen | Fortschrittliche Technologien zugänglich machen (verwaltet/serverless), in Minuten global werden, passende Ressourcentypen testen | Auswahl optimaler Rechen- und Speicherklassen für niedrige Latenz |
| **5. Cost Optimization** | Unnötige Ausgaben vermeiden und Geschäftswert liefern | Cloud Financial Management umsetzen, Verbrauchsmodell nutzen, Effizienz messen, Right-Sizing und Leerlauf beenden | Dev/Test-Instanzen laufen rund um die Uhr; 40 % Rechnungsanstieg bei flacher Last |
| **6. Sustainability** | Umwelt- und Energieauswirkungen von Cloud-Workloads minimieren | Ressourcenauslastung maximieren, verwaltete/geteilte Dienste nutzen, effiziente Hardware wählen, unnötige Daten/Logs löschen | Roh-Logs unbefristet im heißen Speicher aufbewahren |

## Zentrale Cloud-Designprinzipien über alle Säulen hinweg

- **Für Ausfälle entwerfen**: Gehen Sie davon aus, dass Datenträger, Instanzen und AZs ausfallen, und planen Sie automatisches Failover ein.
- **Komponenten entkoppeln**: Setzen Sie Warteschlangen (wie Amazon SQS) zwischen Schichten ein, damit ein langsamer Worker nicht das Frontend lahmlegt.
- **Elastizität umsetzen und parallel denken**: Skalieren Sie horizontal mit vielen passend dimensionierten Instanzen statt mit einem einzelnen Riesenserver.
- **Automatisieren**: Stellen Sie über Infrastructure as Code und CI/CD-Pipelines bereit, damit jede Änderung reproduzierbar und umkehrbar bleibt.

## Prüfungen mit dem kostenlosen AWS Well-Architected Tool durchführen

Das **AWS Well-Architected Tool** in der AWS Management Console ist **kostenlos** und unterstützt spezialisierte **Lenses** (wie Serverless, SaaS oder Generative AI). Eine Prüfung ist ein konstruktives Architekturgespräch und kein Bestehen/Durchfallen-Audit; sie deckt **High-Risk Issues (HRIs)** auf, dokumentiert bewusste Zielkonflikte zwischen Säulen und verfolgt Fortschritte über gespeicherte **Milestones**.

```text
Top 3 Maßnahmen aus dem Well-Architected-Review der Buchungs-App:
1. Reliability:            Multi-AZ-Standby-DB aktivieren + vierteljährliche Restore-Übungen (Zielkonflikt: höhere DB-Kosten akzeptiert)
2. Operational Excellence: Manuelle Konsolenänderungen durch geprüfte Infrastructure-as-Code-Pipelines ersetzen
3. Cost Optimization:      Dev/Test-Umgebungen außerhalb der Geschäftszeiten automatisch stoppen
Nächster Sprint (Security): Geteiltes Admin-Login abschaffen -> individuelle IAM-Identity-Center-Konten + MFA
```

## Die Praxis-Prüfung verifizieren, bevor ein Befund priorisiert wird

Das Well-Architected Tool speichert Prüfantworten für einen benannten Workload. Eine reine Leseprüfung bestätigt, dass das Praxisteam den richtigen Workload betrachtet, und liest anschließend nur die Antwortzusammenfassungen der Säule Reliability. Das folgende Fixture verwendet eine fiktive ID und lokal simulierte Ausgaben. Diese Befehle ändern keinen Workload, passen keine Antwort an, erstellen keinen Milestone und senden keine AWS-Anfrage. Nutzen Sie in einem echten Konto die freigegebene Lese-Identität und prüfen Sie Region und Verantwortlichen, bevor Sie sich auf das Ergebnis stützen.

```oca-lab
{
  "id": "clf-l-1-2-wellarchitected-terminal",
  "type": "terminal",
  "title": "Die Well-Architected-Prüfung der Praxis inspizieren",
  "prompt": "Bestätigen Sie den Workload Dental Booking Platform und den Verantwortlichen in us-east-1. Listen Sie anschließend nur die Antworten der Säule Reliability für die Well-Architected Lens auf.",
  "trademark": "Illustratives lokales AWS-CLI-Fixture basierend auf der AWS-CLI-Dokumentation. Amazon Web Services und AWS sind Marken von Amazon.com, Inc. oder seinen verbundenen Unternehmen. OpenCert Academy ist nicht mit Amazon Web Services verbunden und wird nicht von AWS unterstützt.",
  "promptText": "aws-cloudshell$",
  "hostTitle": "AWS CloudShell Leseprüfung",
  "envBadge": "Simuliertes lokales Fixture",
  "welcome": "Praxis-Schnappschuss. Erwarteter Workload: Dental Booking Platform, Verantwortlicher Clinic Cloud Team, Region us-east-1. Es wird keine AWS-Anfrage gesendet.",
  "helpText": "Aufgabe 1 bestätigt Workload-Name, Verantwortlichen und Region. Aufgabe 2 liest die Reliability-Antworten in der aktuellen Prüfung. Keine der Aufgaben erstellt einen Well-Architected-Milestone oder speichert Änderungen in AWS.",
  "commands": {
    "aws wellarchitected list-answers --region us-west-2 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json": "An error occurred (ResourceNotFoundException) when calling the ListAnswers operation: Workload not found in us-west-2.",
    "aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id security --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"LensAlias\": \"wellarchitected\",\n  \"AnswerSummaries\": [\n    {\n      \"PillarId\": \"security\",\n      \"QuestionId\": \"clinic-access-review-01\",\n      \"QuestionTitle\": \"Review workload access\",\n      \"IsApplicable\": true,\n      \"Risk\": \"MEDIUM\"\n    }\n  ]\n}"
  },
  "tasks": [
    {
      "id": "verify-clinic-workload",
      "prompt": "Aufgabe 1: Identifizieren Sie den Praxis-Workload. Prüfen Sie, ob WorkloadId die Fixture-ID ist, WorkloadName Dental Booking Platform lautet, ReviewOwner Clinic Cloud Team ist und AwsRegions us-east-1 enthält.",
      "hint": "aws wellarchitected get-workload --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --query 'Workload.{WorkloadId:WorkloadId,WorkloadName:WorkloadName,ReviewOwner:ReviewOwner,AwsRegions:AwsRegions,Environment:Environment}' --output json",
      "accept": [
        "^aws wellarchitected get-workload --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --query 'Workload\\.\\{WorkloadId:WorkloadId,WorkloadName:WorkloadName,ReviewOwner:ReviewOwner,AwsRegions:AwsRegions,Environment:Environment\\}' --output json$"
      ],
      "output": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"WorkloadName\": \"Dental Booking Platform\",\n  \"ReviewOwner\": \"Clinic Cloud Team\",\n  \"AwsRegions\": [\n    \"us-east-1\"\n  ],\n  \"Environment\": \"PRODUCTION\"\n}",
      "success": "Workload-Name, Verantwortlicher, ID und Region stimmen mit dem Praxis-Ticket überein. Das bestätigt, welche Prüfung Sie abgefragt haben; es beweist noch nicht, dass die Architektur eine Säulen-Best-Practice erfüllt.",
      "diagnostics": [
        {
          "match": "^aws wellarchitected list-answers",
          "why": "Prüfen Sie zuerst den Workload-Namen und den Verantwortlichen. Inspizieren Sie erst danach die Säulenantworten für genau diese Workload-ID und Region."
        },
        {
          "match": "^aws wellarchitected get-workload",
          "why": "Behalten Sie die exakte Workload-ID, die Region us-east-1 und die Abfragefelder bei, damit Name, Verantwortlicher und Umfang geprüft werden können."
        }
      ]
    },
    {
      "id": "inspect-reliability-answers",
      "prompt": "Aufgabe 2: Listen Sie nach der Identitätsprüfung die Well-Architected-Lens-Antworten dieses Workloads für die Säule Reliability auf und prüfen Sie die zurückgegebenen Risikowerte.",
      "hint": "aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json",
      "accept": [
        "^aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '\\{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries\\[\\]\\.\\{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk\\}\\}' --output json$"
      ],
      "output": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"LensAlias\": \"wellarchitected\",\n  \"AnswerSummaries\": [\n    {\n      \"PillarId\": \"reliability\",\n      \"QuestionId\": \"clinic-recovery-review-01\",\n      \"QuestionTitle\": \"Test recovery procedures\",\n      \"IsApplicable\": true,\n      \"Risk\": \"HIGH\"\n    },\n    {\n      \"PillarId\": \"reliability\",\n      \"QuestionId\": \"clinic-change-review-02\",\n      \"QuestionTitle\": \"Manage change automation\",\n      \"IsApplicable\": true,\n      \"Risk\": \"MEDIUM\"\n    }\n  ]\n}",
      "success": "Die Abfrage ist auf Reliability begrenzt und liefert zwei simulierte Antwortzusammenfassungen. HIGH und MEDIUM sind Prüf-Risikowerte, keine Ausfallwahrscheinlichkeiten, Testergebnisse oder Nachweise für funktionierende Kontrollen. Lesen Sie die eigentliche Antwort und die Belege, bevor Sie eine Priorität festlegen.",
      "diagnostics": [
        {
          "match": "^aws wellarchitected list-answers --region us-west-2",
          "why": "Die Workload-ID gehört zu us-east-1. Eine ResourceNotFoundException in us-west-2 sagt nichts über die erfassten Reliability-Antworten in der richtigen Region aus."
        },
        {
          "match": "^aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id security",
          "why": "Security ist eine andere Säule. Diese Aufgabe fragt nach Reliability-Belegen, verwenden Sie also --pillar-id reliability."
        },
        {
          "match": "^aws wellarchitected list-answers",
          "why": "Behalten Sie die bestätigte Workload-ID, die Region, den offiziellen Lens-Alias wellarchitected, die Säule reliability und die fünf angeforderten Zusammenfassungsfelder bei."
        }
      ]
    }
  ]
}
```

Die beiden Befehle beantworten unterschiedliche Fragen. `get-workload` prüft den Workload-Datensatz einschließlich Name, Prüfungsverantwortlichem und zugeordneten AWS-Regionen. `list-answers` liefert Zusammenfassungen für eine ausgewählte Lens mit `PillarId`, `QuestionTitle`, Anwendbarkeit und einem Risikowert wie `HIGH` oder `MEDIUM`. Die `QuestionId`-Zeichenfolgen in dieser simulierten Ausgabe sind fiktive Praxis-Fixture-IDs, keine offiziellen AWS-Best-Practice-IDs. Eine `HIGH`-Einstufung ist ein Befund zur Untersuchung, keine gemessene Ausfallwahrscheinlichkeit, und eine Antwortzusammenfassung ersetzt keinen Wiederherstellungstest. Für den Datenbankbefund benötigt die Praxis weiterhin eine kontrollierte Restore-Übung, die Wiederherstellungszeit und Beispielbuchungen prüft. Legen Sie vor jeder Produktionsänderung eine Abbruchbedingung und einen getesteten Rückweg fest; der Prüfungsdatensatz ordnet die Arbeit, macht aber keine Architekturänderung automatisch rückgängig.

## Befunde aus sechs Säulen in einen geordneten Änderungsplan überführen

Das Praxisteam sollte nicht jede Prüfantwort als gleich dringliches Projekt behandeln. Es kann Maßnahmen nach Kundenauswirkung, Wahrscheinlichkeit und Aufwand priorisieren und jeweils einen Verantwortlichen sowie einen Nachweis zuordnen. Bei diesem Vorfall steht im ersten Sprint die Zuverlässigkeit im Fokus, weil ein fünfstündiger Datenbank-Restore Buchungen direkt blockiert. Das Team testet einen Restore aus einem aktuellen Backup in einer isolierten Umgebung, misst die Wiederherstellungszeit und bestätigt, dass eine Beispielbuchung samt Prüfprotokoll vorhanden ist. Erst wenn der Ablauf reproduzierbar funktioniert, plant es den Wechsel auf Multi-AZ. Ein Standby verringert die Wirkung eines AZ-Ausfalls, ersetzt aber weder Backups noch Restore-Tests.

Die zweite Priorität ist Operational Excellence. Die Load-Balancer-Änderung aus dem 02:00-Uhr-Vorfall sollte in eine geprüfte Infrastructure-as-Code-Pipeline übergehen. Eine Test- oder Staging-Umgebung validiert die Änderung vor der Produktion, und die Bereitstellung sollte eine bekannte Vorversion unterstützen. Als Nachweis dienen eine erfolgreiche Bereitstellung, eine Rollback-Übung und ein Prüfprotokoll mit Prüfer und Ausführendem. Das verringert manuelle Abweichungen; es beweist jedoch nicht, dass die Anwendung sicher ist oder dass die Datenbank wiederherstellbar bleibt.

Die dritte Priorität untersucht den Rechnungsanstieg von 40 % bei gleichbleibender Last. Cost Explorer hilft, Ausgaben nach Dienst, Konto oder Tag zu gruppieren. Das Team sollte identische Zeiträume vergleichen und ungenutzte Entwicklungsinstanzen, Speicherwachstum sowie unerwartete Datenübertragung prüfen, bevor es Produktionskapazität ändert. Ein mögliches Ziel lautet, mindestens 95 % der Monatskosten nach Verantwortlichem und Dienst zu erklären und eine benannte Entwicklungsumgebung außerhalb ihres freigegebenen Zeitfensters zu stoppen. Das ist eine interne Praxiskontrolle, kein Framework-Schwellenwert.

Security und Sustainability erhalten ebenfalls nachverfolgte Aufgaben, auch wenn sie nicht die erste Produktionsänderung bilden. Für Security ersetzen Sie das geteilte Admin-Login durch persönliche Identitäten, MFA und Least-Privilege-Rollen und prüfen anschließend in CloudTrail, ob unterschiedliche Principals protokolliert werden. Für Sustainability legen Sie eine Aufbewahrungsregel für Roh-Logs fest und prüfen, ob Abfragen nach dem Verschieben oder Ablaufen älterer Kopien weiterhin alle nötigen Daten liefern. Für Performance Efficiency führen Sie einen Lasttest für eine typische Terminsuche durch und vergleichen die gewählte Instanz- oder Dienstkonfiguration mit dem Latenzziel. Wählen Sie keine größere Instanz nur aufgrund der CPU-Last, wenn Datenbankwartezeiten oder eine langsame externe Abhängigkeit die Verzögerung erklären.

Ein praktisches Arbeitsblatt enthält daher sechs Zeilen mit jeweils Risikobeschreibung, Beleg, Verantwortlichem, Termin und Nachtest. Das Tool dokumentiert Antworten und Milestones, während das Team verantwortlich bleibt, die Wirksamkeit einer Maßnahme zu bestätigen. Ein High-Risk-Befund ist ein Anlass für Untersuchung und Priorisierung, kein Beweis für einen aktuellen Ausfall. Ebenso sollte ein akzeptierter Zielkonflikt einen Grund und ein Überprüfungsdatum enthalten. Die Praxis könnte höhere Datenbankkosten für bessere Wiederherstellung akzeptieren und die Entscheidung nach zwei Quartalen gemessener Restore- und Verfügbarkeitswerte erneut prüfen.

:::predict Prüfen Sie vor dem Aufdecken: Ein Team fügt eine Multi-AZ-Standby-Datenbank hinzu, um die Wiederherstellung nach einem Instanz- oder Zonenausfall zu verbessern, und nimmt dabei eine Verdopplung der Kostenschätzung in Kauf. Welche zwei Säulen stehen in bewusstem Zielkonflikt, und welches kostenlose AWS-Konsolentool verfolgt diese Entscheidung und die daraus folgenden Milestones?
**Reliability** (gewonnen) gegen **Cost Optimization** (in Kauf genommen), dokumentiert und verfolgt mit dem kostenlosen **AWS Well-Architected Tool**.
:::

:::warning Typische Prüfungsfallen beim Well-Architected Framework
- **Verschlüsselung oder IAM unter Reliability einordnen**: Identitäten, Logging und Verschlüsselung gehören zu **Security**; Failover, Backups und Wiederherstellung gehören zu **Reliability**.
- **Sustainability vergessen**: Es ist die sechste Säule und erscheint häufig bei Fragen zur Auslastungsmaximierung, zum Löschen veralteter Daten oder zur Wahl energieeffizienter Instanzen.
- **Performance Efficiency mit Cost Optimization verwechseln**: Schnellere oder passendere Rechen- bzw. Serverless-Ressourcen für bessere Latenz sind **Performance Efficiency**; geringere Ausgaben bei gleichem Geschäftsnutzen sind **Cost Optimization**.
:::

:::exam-lens CLF-C02 Domain 1 (clf-1.2) Prüfpunkte
- Merken Sie sich alle **sechs Säulen**: **Operational Excellence**, **Security**, **Reliability**, **Performance Efficiency**, **Cost Optimization** und **Sustainability**.
- Ordnen Sie Praktiken genau zu: Betrieb als Code und kleine umkehrbare Änderungen -> **Operational Excellence**; getestetes Failover und Multi-AZ -> **Reliability**; Least Privilege und Verschlüsselung -> **Security**; Auslastung maximieren und unnötige Daten löschen -> **Sustainability**.
- Wissen Sie, dass das **AWS Well-Architected Tool** **kostenlos** ist, **Lenses** nutzt, High/Medium-Risiken benennt sowie Zielkonflikte und Milestones festhält.
:::
