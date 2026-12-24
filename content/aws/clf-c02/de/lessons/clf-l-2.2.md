---
id: clf-l-2.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.2]
lang: de
title: "Sicherheit, Governance und Compliance: Artifact, Verschlüsselung, CloudTrail und Config"
summary: "Wo Sie AWS-Compliance-Berichte finden, wie Daten bei Übertragung und Speicherung mit AWS KMS verschlüsselt werden und welche Dienste Aktivitäten, Konfigurationen und Audit-Nachweise aufzeichnen."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
    title: "What is AWS Artifact? (AWS documentation)"
    checked: 2026-11-24
    expect: ["on-demand downloads of aws security and compliance documents"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
    title: "AWS Key Management Service (AWS documentation)"
    checked: 2026-11-24
    expect: ["create and control the keys used to encrypt and sign your data"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What Is AWS CloudTrail? (AWS documentation)"
    checked: 2026-11-24
    expect: ["auditing"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
    title: "What Is AWS Config? (AWS documentation)"
    checked: 2026-11-24
    expect: ["configuration"]
  - url: https://docs.aws.amazon.com/audit-manager/latest/userguide/what-is.html
    title: "What is AWS Audit Manager? (AWS documentation)"
    checked: 2026-11-24
    expect: ["evidence"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/view-cloudtrail-events.html
    title: "Working with CloudTrail event history"
    checked: 2026-12-24
    expect: ["past 90 days", "management events", "data events"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/config-concepts.html
    title: "AWS Config terminology and concepts"
    checked: 2026-12-24
    expect: ["configuration history", "AWS Config rule", "COMPLIANT"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/data-protection.html
    title: "Data protection in AWS KMS"
    checked: 2026-12-24
    expect: ["Encryption at rest", "Encryption in transit"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudtrail/lookup-events.html
    title: "lookup-events (AWS CLI command reference)"
    checked: 2026-12-24
    expect: ["within the last 90 days", "--lookup-attributes", "--region"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/configservice/get-resource-config-history.html
    title: "get-resource-config-history (AWS CLI command reference)"
    checked: 2026-12-24
    expect: ["--resource-type", "--resource-id", "configurationItems"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Checkliste für das jährliche PCI-DSS-Audit
Ein Zahlungsdienstleister muss für sein PCI-DSS-Audit schnell drei Nachweise liefern: (1) einen unabhängigen Beleg, dass die zugrunde liegende AWS-Infrastruktur PCI DSS erfüllt, (2) den Nachweis, dass gespeicherte Kartendaten mit kundengesteuerten Schlüsseln verschlüsselt sind, und (3) eine Zeitleiste, *wer* am 14. des Vormonats einen Port in einer Security Group geöffnet hat sowie *wie* die Security Group vorher und nachher aussah. Jede Frage führt klar zu einem eigenen AWS-Governance-Dienst.
:::

## Compliance-, Verschlüsselungs- und Audit-Dienste den richtigen Fragen zuordnen

| Audit- oder Governance-Frage | AWS-Dienst | Wichtige Prüfungsfakten |
|---|---|---|
| *„Wo lade ich AWS-SOC-, ISO- oder PCI-DSS-Berichte herunter und unterzeichne ein BAA?“* | **AWS Artifact** | **Kostenlose** Self-Service-Downloads von AWS-Sicherheits- und Compliance-Dokumenten sowie Vereinbarungen (belegt nur die **AWS-Seite**) |
| *„Wie erstellen und verwalten wir Schlüssel zur Verschlüsselung von Daten im Ruhezustand in S3, EBS und RDS?“* | **AWS KMS** | Hardwaregestützte Schlüsselverwaltung (**AWS owned**, **AWS managed** oder **Customer managed keys** mit eigenen Richtlinien und Rotation; verlassen KMS nie im Klartext) |
| *„Wer hat den API-Aufruf `AuthorizeSecurityGroupIngress` wann und von welcher IP ausgeführt?“* | **AWS CloudTrail** | Protokolliert API-, Konsolen-, CLI- und SDK-Aktivitäten; **Event History** speichert **90 Tage** kostenlos; für Langzeitaufbewahrung **Organization Trail** nach S3 (oder CloudTrail Lake) anlegen |
| *„Wie sah Security Group `sg-0a1b` vorher und nachher aus, und verstößt sie gegen unsere Regeln?“* | **AWS Config** | Zeichnet den **Konfigurationsverlauf** von Ressourcen auf; **Config Rules** und **Conformance Packs** bewerten fortlaufend die Compliance |
| *„Wie performt die API gerade, und sollte der Bereitschaftsdienst alarmiert werden?“* | **Amazon CloudWatch** | Operative **Metriken, Logs und Alarme** (KEINE API-Audit-Historie) |
| *„Wie sammeln wir laufend Nachweise für PCI DSS oder HIPAA und ordnen sie zu?“* | **AWS Audit Manager** | Automatisierte, laufende Sammlung von Audit-Belegen direkt zugeordnet zu Compliance-Frameworks |
| *„Wie bündeln wir Sicherheitsbefunde über mehrere Konten in einem Dashboard?“* | **AWS Security Hub** | Zentrale Sicherheitsübersicht aus GuardDuty, Inspector, Macie und Standardprüfungen |

Für skalierte Multi-Account-Governance kombinieren Sie diese Dienste mit **AWS Organizations** (**Service Control Policies / SCPs** als maximale Berechtigungsschranken) und **AWS Control Tower** (automatisierte Landing Zone mit vorgefertigten Leitplanken).

## Verschlüsselung bei Übertragung, im Ruhezustand und AWS-KMS-Schlüsseltypen

- **Bei Übertragung**: Erzwingen Sie **TLS** zwischen Clients, Load Balancern, AWS-Endpunkten und internen Datenbanken.
- **Im Ruhezustand**: Amazon S3 verschlüsselt neue Objekte standardmäßig; kombinieren Sie EBS, RDS und S3 mit **AWS KMS** für zentrale Schlüsselverwaltung:
  - **AWS owned keys**: transparent von AWS über Konten hinweg verwaltet (keine Sichtbarkeit und keine Zusatzkosten).
  - **AWS managed keys**: in Ihrem Konto für einen bestimmten AWS-Dienst erstellt (sichtbar und prüfbar, Richtlinie von AWS verwaltet).
  - **Customer managed keys**: volle Kundenkontrolle über **Schlüsselrichtlinien**, Rotationszeitpläne, Aktivierung/Deaktivierung und CloudTrail-Nutzungslogs (ideal als PCI-DSS-Nachweis).

## API-Änderungen bei einer Audit-Untersuchung abfragen

Das Audit benötigt zwei getrennte Aufzeichnungen. CloudTrail zeigt die API-Aktion und den Aufrufer. Der vollständige Ereignisdatensatz kann auch die Quell-IP enthalten. AWS Config zeigt aufgezeichnete Ressourcenkonfigurationen und Ergebnisse zutreffender Regeln. Vergleichen Sie beide Datensätze in derselben Region und demselben Zeitfenster, bevor Sie eine Änderung zuordnen.

:::predict Prüfen Sie vor dem Aufdecken: Ein Prüfer benötigt den aufgezeichneten Verlauf einer EC2-Security-Group über die letzten sechs Monate sowie eine Bewertung, ob EBS-Volumes die Verschlüsselungsregel des Kontos erfüllen. Welcher AWS-Dienst deckt beides ab?
**AWS Config.** Sein Recorder muss die relevanten Ressourcen, die Region und den Zeitraum erfasst haben. Der Konfigurationsverlauf zeigt erfasste Ressourcenzustände, und eine konfigurierte Regel prüft die EBS-Verschlüsselung. Nutzen Sie CloudTrail, wenn der Prüfer den API-Aufrufer identifizieren muss.
:::

:::warning Typische Prüfungsfallen bei Compliance und Audits
- **AWS Artifact als Nachweis für die eigene Anwendungs-Compliance betrachten**: Artifact deckt nur die **von AWS verwaltete Infrastruktur** ab; prüfen Sie auch die *Services in Scope*-Liste des jeweiligen Programms.
- **CloudTrail, Config und CloudWatch verwechseln**: **CloudTrail = Wer hat was getan (API-Audit)**; **Config = Wie sah es aus und Regel-Compliance**; **CloudWatch = Leistungsmetriken, Logs und Alarme**.
- **Für 1-Jahres-Audits nur auf CloudTrail Event History setzen**: Event History speichert nur **90 Tage**; richten Sie einen **Trail** nach S3 für mehrjährige Aufbewahrung ein.
:::

:::exam-lens CLF-C02 Domain 2 (clf-2.2) Prüfpunkte
- Kennen Sie **AWS Artifact** (kostenlose On-Demand-Compliance-Berichte und Vereinbarungen) sowie **AWS Audit Manager** (fortlaufende Framework-Belegsammlung).
- Trennen Sie **CloudTrail** (API-Aktivitätsaudit, 90-Tage-Event-History vs. S3-Trail), **AWS Config** (Konfigurationsverlauf und Compliance-Regeln) und **CloudWatch** (operative Metriken, Logs und Alarme).
- Kennen Sie **AWS KMS** zum Erstellen und Steuern von Schlüsseln (**AWS owned**, **AWS managed**, **Customer managed**) und TLS für die Verschlüsselung bei Übertragung.
:::


## Audit-Nachweise von Konfigurationsbewertung trennen

Ein Prüfer stellt zwei verschiedene Fragen zu Security Group `sg-0a1b`: Wer hat die API aufgerufen, die sie geändert hat, und wie sah die Ressource vorher und nachher aus? CloudTrail ist das Aktivitätsprotokoll. Ein Management-Ereignis kann Zeitpunkt, Akteur, Quelladresse, API-Operation und Anfragedetails zeigen. AWS Config ist der Dienst für Konfigurationsverlauf und Regelbewertung. Seine Ressourcen-Zeitleiste zeigt aufgezeichnete Konfigurationselemente über die Zeit, und eine Config-Regel kann eine Ressource gegenüber einer definierten Prüfung als `COMPLIANT` oder `NON_COMPLIANT` einstufen. Ein Config-Ergebnis identifiziert allein noch nicht den Menschen, der die Änderung vorgenommen hat. Korrelieren Sie Zeit, Ressourcen-ID und Region über beide Belegquellen hinweg.

Die CloudTrail Event History steht ohne Erstellung eines Trails zur Verfügung und zeigt bis zu 90 Tage Management-Ereignisse in einer Region. Sie zeigt keine Datenereignisse wie jeden einzelnen Objekt-Lesezugriff in S3. Eine Sechsmonatsuntersuchung lässt sich nicht allein aus der aktuellen Event-History-Ansicht abschließen. Die Organisation benötigt schon vor dem Vorfall einen Trail oder Event Data Store mit passender Aufbewahrungsdauer und Ereignisauswahl. Protokolle werden nicht rückwirkend für Zeiträume vor Aktivierung der Aufzeichnung gesammelt. Ein CloudTrail-Eintrag zeigt zudem, dass eine API-Anfrage gestellt wurde; er beweist nicht, dass die Ressource danach dauerhaft konform blieb.

Belege aus AWS Config haben eigene Voraussetzungen. Der Recorder muss für den relevanten Ressourcentyp und die Region aktiviert sein. Wurde eine Security Group nicht aufgezeichnet, existiert ihr vollständiger Verlauf eventuell nicht. Der aktuelle Regelstatus und historische Konfigurationselemente beantworten unterschiedliche Fragen: Ein Compliance-Status prüft aktuelle oder geplante Bedingungen, während ein Konfigurationselement den gespeicherten Zustand beschreibt. Der Prüfer sollte Regelname, Ressourcen-ID, Erfassungszeitpunkt, Compliance-Ergebnis und das genaue Konfigurationselement sichern. Ein Regelergebnis belegt die Auswertung dieser Regel, nicht dass jede Kontrolle eines Frameworks erfüllt ist.

Nutzen Sie reine Leseanfragen im freigegebenen Audit-Konto. Begrenzen Sie die Suche bei aktuellen Management-Aktivitäten auf das erwartete Ereignis und die Region und vergleichen Sie den Zeitstempel mit der Config-Zeitleiste. Nutzen Sie für den Ressourcenverlauf Typ und ID; legen Sie keine unbeteiligten Kontokonfigurationen im Ticket ab. Liefert einer der Aufrufe `AccessDenied`, bewahren Sie die Fehlermeldung auf und bitten den Kontoverantwortlichen um eine passend eingegrenzte Rolle. Fordern Sie keine breiten Schreibrechte an, nur um Audit-Nachweise zu lesen.

Verschlüsselung ist eine eigene Kontrolle getrennt von Governance-Nachweisen. TLS schützt Daten während der Kommunikation zwischen Client und Dienst; ein KMS-Schlüssel unterstützt Verschlüsselung im Ruhezustand für integrierte Ressourcen. Das Erstellen eines KMS-Schlüssels wendet ihn nicht automatisch auf jeden S3-Bucket, jedes EBS-Volume oder jede RDS-Datenbank an. Prüfen Sie die tatsächliche Verschlüsselungseinstellung der Ressource sowie Schlüsselrichtlinie oder Dienstberechtigungen. Customer managed keys bieten mehr Kontrolle über Richtlinien und Lebenszyklus, bringen aber auch die betriebliche Verantwortung mit sich, keinen Schlüssel zu deaktivieren oder zu löschen, der aktive Daten schützt.

AWS Artifact beantwortet eine andere Audit-Frage. Es liefert AWS-Compliance-Berichte und Vereinbarungen, damit ein Prüfer die Kontrollen von AWS nachvollziehen und der Kunde Vereinbarungen annehmen kann. Diese Dokumente zertifizieren nicht die Kundenanwendung und beweisen nicht, dass die Kontokonfiguration konform ist. Legen Sie Berichtstitel, Abdeckungszeitraum, enthaltene Dienste und Vereinbarungsstatus dem Nachweispaket bei. Fragt der Prüfer nach Ihrer eigenen Security Group oder Verschlüsselung, nutzen Sie kontointerne Aktivitäts- und Konfigurationsnachweise statt eines Artifact-Berichts als Ersatz.

Ein praktisches Nachweispaket für das Sechsmonatsticket enthält die ursprüngliche Prüfanfrage, Konto und Region, das CloudTrail-Abfrage- oder Archivergebnis, die Config-Ressourcen-Zeitleiste samt Regelbewertung und den Verschlüsselungsbefund für das EBS-Volume. Deckt die CloudTrail-Aufbewahrung das Datum nicht ab, halten Sie diese Einschränkung fest, statt einen Akteur aus dem aktuellen Zustand abzuleiten. War die Config-Aufzeichnung nicht aktiv, dokumentieren Sie die fehlende Historie und legen fest, welche künftige Abdeckung nötig ist. So bleibt der Unterschied zwischen beobachtetem Ereignis, Ressourcenzustand und Richtlinienbewertung klar.

### Nur die für das Ticket benötigten Nachweise lesen

Die folgenden Befehle rufen aktuelle CloudTrail-Management-Aktivität und den aufgezeichneten Config-Verlauf für eine einzelne Security Group ab. Sie ändern keine AWS-Ressourcen. CloudTrail Event History ist auf Management-Ereignisse in einer Region und die letzten 90 Tage beschränkt. Die Config-Verlaufsabfrage begrenzt sich auf eine Ressource und eine kurze Ergebnisseite. Für ein Sechsmonatsaudit muss ein Prüfer einen zuvor konfigurierten Trail oder Event Data Store mit passender Aufbewahrung nutzen und den gewünschten Zeitraum abfragen. Eine Config-Verlaufsantwort ist nur für aufgezeichnete Ressourcentypen und aufbewahrte Konfigurationselemente verfügbar.

```bash
aws cloudtrail lookup-events \
  --lookup-attributes AttributeKey=EventName,AttributeValue=AuthorizeSecurityGroupIngress \
  --start-time 2026-11-14T00:00:00Z --end-time 2026-11-14T23:59:59Z \
  --region eu-west-1 --max-items 20 \
  --query 'Events[].{Time:EventTime,User:Username,Event:EventName,Resources:Resources}' \
  --output table

aws configservice get-resource-config-history \
  --resource-type AWS::EC2::SecurityGroup --resource-id sg-0123456789abcdef0 \
  --region eu-west-1 --max-items 20 \
  --query 'configurationItems[].{CapturedAt:configurationItemCaptureTime,Status:configurationItemStatus}' \
  --output table
```

Das Beispieldatum ist ein fiktives Audit-Fenster. Ersetzen Sie es in einem autorisierten Konto durch den genehmigten Zeitraum und die echte Ressourcen-ID. Ist die Ereignissuche leer, prüfen Sie Region, Ereignisnamen, Zeitraum und das 90-Tage-Limit, bevor Sie folgern, es habe keine Änderung gegeben. Meldet die Config-Abfrage, dass die Ressource nicht aufgezeichnet wurde, behaupten Sie keinen sauberen Verlauf. Fragen Sie den Kontoverantwortlichen, ob der Recorder zu diesem Zeitpunkt `AWS::EC2::SecurityGroup` abdeckte. Bewahren Sie kundenspezifische Kontokennungen in geschütztem Audit-Speicher auf, statt sie auf einer Lernseite zu veröffentlichen.
