---
id: clf-l-3.8
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.8]
lang: de
title: "Weitere prüfungsrelevante Dienste: Messaging, Geschäftsanwendungen, Entwicklertools, Endbenutzer-Computing und IoT"
summary: "SQS, SNS und EventBridge zur Entkopplung, Amazon Connect und Amazon SES für Geschäftsanforderungen, CodeBuild, CodePipeline und X-Ray für Entwickler, WorkSpaces, Amplify und AWS IoT Core."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon workspaces secure browser", "aws codebuild, aws codepipeline, and aws x-ray", "Amazon Simple Queue Service", "Amazon Simple Notification Service", "Amazon EventBridge"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-daemon-timeline.html
    title: "X-Ray SDK and Daemon Support timeline (AWS documentation)"
    checked: 2026-12-24
    expect: ["Maintenance mode", "security issues only", "OpenTelemetry"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/welcome.html
    title: "What is Amazon Simple Queue Service? (AWS documentation)"
    checked: 2026-12-24
    expect: ["queue"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/welcome.html
    title: "What is Amazon SNS? (AWS documentation)"
    checked: 2026-12-24
    expect: ["publish"]
  - url: https://docs.aws.amazon.com/connect/latest/adminguide/what-is-amazon-connect.html
    title: "What is Amazon Connect? (AWS documentation)"
    checked: 2026-12-24
    expect: ["contact center"]
  - url: https://docs.aws.amazon.com/ses/latest/dg/Welcome.html
    title: "What is Amazon SES? (AWS documentation)"
    checked: 2026-12-24
    expect: ["email"]
  - url: https://docs.aws.amazon.com/workspaces/latest/adminguide/amazon-workspaces.html
    title: "What is WorkSpaces? (AWS documentation)"
    checked: 2026-12-24
    expect: ["virtual"]
  - url: https://docs.aws.amazon.com/amplify/latest/userguide/welcome.html
    title: "What is AWS Amplify Hosting? (AWS documentation)"
    checked: 2026-12-24
    expect: ["builds, hosts, and scales your web app"]
  - url: https://docs.aws.amazon.com/iot/latest/developerguide/what-is-aws-iot.html
    title: "What is AWS IoT? (AWS documentation)"
    checked: 2026-12-24
    expect: ["devices"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-resources-required-process-messages.html
    title: "Resources required to process Amazon SQS messages (AWS documentation)"
    checked: 2026-12-24
    expect: ["ApproximateNumberOfMessagesVisible", "approximate"]
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
    title: "What is Amazon EventBridge? (AWS documentation)"
    checked: 2026-12-24
    expect: ["event bus", "events"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/FIFO-queues-exactly-once-processing.html
    title: "Amazon SQS FIFO send deduplication (AWS documentation)"
    checked: 2026-12-24
    expect: ["5-minute deduplication interval"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
    title: "Amazon SQS visibility timeout (AWS documentation)"
    checked: 2026-12-24
    expect: ["message becomes visible again"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_GetQueueAttributes.html
    title: "Amazon SQS GetQueueAttributes (AWS documentation)"
    checked: 2026-12-24
    expect: ["at least 1 minute after the producers stop sending messages"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Sprint-Paket einer E-Commerce-Plattform
Ein E-Commerce-Unternehmen bringt fünf praktische Anforderungen in einen Sprint: die abstürzende Checkout-API von einem langsamen Lager-Backend entkoppeln, eine alte Telefonanlage durch ein Cloud-Contact-Center ersetzen, große Mengen Bestellbestätigungen per E-Mail senden, externen Dienstleistern sichere virtuelle Windows-Desktops ohne Laptop-Versand bereitstellen und CI/CD-Releases automatisieren sowie langsame Checkout-Aufrufe verfolgen. Jede Anforderung führt direkt zu einem verwalteten AWS-Dienst.
:::

## Verteilte Anwendungen mit SQS, SNS und EventBridge entkoppeln

Stark gekoppelte APIs fallen gemeinsam aus: Wird das Lager-Backend langsam, läuft der Checkout in Timeouts und verliert Bestellungen. Entkopplung über verwaltete Nachrichtenpuffer unterbricht diese Fehlerkette:

```oca-walkthrough
{
  "id": "clf-l-3-8-decoupling-flow",
  "mode": "flow",
  "platform": "AWS Application Integration (SQS & SNS)",
  "title": "Checkout-Bestellungen mit Amazon SQS entkoppeln und Versandmeldungen über Amazon SNS verteilen",
  "caption": "Amazon SQS puffert Bestellnachrichten, damit ein langsames Lager den Checkout nie blockiert, während Amazon SNS ein Versandereignis gleichzeitig an mehrere Abonnenten sendet.",
  "trademark": "Originales Architekturdiagramm von OpenCert Academy auf Basis der AWS-Dokumentation. Amazon Web Services und AWS sind Marken von Amazon.com, Inc. oder seinen verbundenen Unternehmen. OpenCert Academy ist nicht mit Amazon Web Services verbunden und wird nicht von AWS unterstützt.",
  "nodes": [
    { "id": "ord", "role": "Produzent", "label": "Checkout Order API" },
    { "id": "sqs", "role": "Pull-Warteschlange", "label": "Amazon SQS" },
    { "id": "wh", "role": "Konsument", "label": "Lager-Worker" },
    { "id": "sns", "role": "Pub/Sub Fan-Out", "label": "Amazon SNS Topic" },
    { "id": "sub", "role": "Abonnenten", "label": "SES Kunde + Analytik" }
  ],
  "edges": [
    { "from": "ord", "to": "sqs", "label": "send-message" },
    { "from": "sqs", "to": "wh", "label": "in eigenem Tempo abrufen" },
    { "from": "wh", "to": "sns", "label": "versandt veröffentlichen" },
    { "from": "sns", "to": "sub", "label": "Push Fan-Out" }
  ],
  "steps": [
    {
      "label": "1. Bestellungen asynchron puffern (Amazon SQS)",
      "note": "Der Checkout legt jede Bestellung in Amazon SQS ab und bestätigt den Eingang. FIFO ordnet Nachrichten in einer Gruppe und dedupliiziert Sendevorgänge im konfigurierten Intervall. Konsumenten sollten Bestellwirkungen dennoch idempotent halten.",
      "activeNodes": ["ord", "sqs"],
      "activeEdge": "ord->sqs",
      "states": { "sqs": "Bestellungen sicher gepuffert" },
      "badge": "Stockt das Lager, warten Bestellungen sicher in SQS statt den Checkout abzustürzen"
    },
    {
      "label": "2. In nachhaltigem Tempo abrufen und verarbeiten (Lager-Worker)",
      "note": "Lager-Worker fragen SQS ab, verarbeiten Bestellungen in ihrem eigenen Tempo und löschen jede abgeschlossene Nachricht. Selbst bei Blitzverkäufen geht keine Bestellung verloren.",
      "activeNodes": ["sqs", "wh"],
      "activeEdge": "sqs->wh",
      "states": { "wh": "Ruft ab & löscht Msg" },
      "badge": "SQS = Pull-Warteschlange; SNS = Push-Pub/Sub"
    },
    {
      "label": "3. Versandereignisse an mehrere Konsumenten verteilen (Amazon SNS)",
      "note": "Nach dem Versand veröffentlicht das Lager einmal in ein Amazon-SNS-Topic, das gleichzeitig an einen Amazon-SES-E-Mail-Flow und eine Analytik-Warteschlange ausliefert, ohne Lagercode zu ändern.",
      "activeNodes": ["wh", "sns", "sub"],
      "activeEdge": "sns->sub",
      "states": { "sns": "1 Publish -> N Ziele" },
      "badge": "Nutzen Sie Amazon EventBridge beim Routing strukturierter Ereignisse nach Regeln"
    }
  ]
}
```

## Vollständige Dienstübersicht für CLF-C02-Aufgabe 3.8

| Kategorie | AWS-Dienst | Kernaufgabe und Prüfungsschlüsselwörter |
|---|---|---|
| **Messaging und Integration** | **Amazon SQS** | Verwaltete **Warteschlange** (Pull-Entkopplung; **Standard**- vs. **FIFO**-Queues) |
| **Messaging und Integration** | **Amazon SNS** | **Publish/Subscribe**-Push-Fan-Out an Topics (SMS, E-Mail, HTTP, Lambda, SQS) |
| **Messaging und Integration** | **Amazon EventBridge** | Serverloser **Event Bus**, der AWS-, eigene und **SaaS-Partner-Events** per Regeln zuordnet |
| **Geschäftsanwendungen** | **Amazon Connect** | Nutzungsabhängiges Cloud-**Contact-Center** (Sprache & Chat; integriert mit Amazon Lex) |
| **Geschäftsanwendungen** | **Amazon SES** | Versand und Empfang großer Mengen transaktionaler und Marketing-**E-Mails** |
| **Entwickler CI/CD & Tracing** | **AWS CodeBuild** | Serverloser Build- und Test-Runner (kompiliert Code und führt Unit-Tests aus) |
| **Entwickler CI/CD & Tracing** | **AWS CodePipeline** | Orchestriert Release-Phasen Ende zu Ende (Quelle -> Build -> Test -> Deploy) |
| **Entwickler CI/CD & Tracing** | **AWS CodeDeploy** | Automatisiert Deployments auf EC2, On-Premises, Lambda und ECS |
| **Entwickler CI/CD & Tracing** | **AWS X-Ray** | Verteiltes **Request-Tracing**, um langsame oder fehlerhafte Microservice-Aufrufe zu finden |
| **Endbenutzer-Computing** | **Amazon WorkSpaces** | Verwaltete virtuelle Windows- oder Linux-Desktops. Datenübertragung hängt von Kontrollen und Speicherorten ab. |
| **Endbenutzer-Computing** | **Amazon WorkSpaces Secure Browser** | Verwalteter sicherer Browser für interne Web-/SaaS-Apps von nicht verwalteten Geräten |
| **Web, Mobil und IoT** | **AWS Amplify** | Werkzeuge zum Erstellen von Full-Stack-Web-Apps und zum Hosten ihrer Web-Frontends |
| **Web, Mobil und IoT** | **AWS AppSync** | Verwaltete serverlose **GraphQL**-APIs |
| **Web, Mobil und IoT** | **AWS IoT Core** | Verbindet Millionen **IoT-Geräte** sicher mit AWS-Diensten |

Für Bestellung A-1042 kann der Checkout-Produzent mit SQS `SendMessage` ein kleines Arbeitselement einreihen. Der Lager-Konsument verarbeitet es separat. Die folgende Leseprüfung liefert ein Rückstau-Signal, ohne Nachrichten zu senden oder abzurufen.

:::predict Prüfen Sie vor dem Aufdecken: Entwickler müssen nachvollziehen, **welcher Microservice-Schritt** 80 % der Checkout-Latenz verursacht, UND Zahlungsfehler-Ereignisse eines externen SaaS-Anbieters über Musterregeln an eine AWS-Lambda-Funktion routen. Nennen Sie beide exakten AWS-Dienste.
**1. AWS X-Ray** (verteiltes Tracing und Service-Maps zur Diagnose langsamer Anfragen). **2. Amazon EventBridge** (serverloser Event Bus für AWS-, eigene und SaaS-Partner-Events per Regeln).
:::

:::warning Typische Verwechslungen bei Integration und Entwicklertools
- **SNS nutzen, wenn ein langsamer Konsument gepufferten Pull-Speicher braucht**: SNS pusht sofort; **SQS** speichert Nachrichten sicher, bis der Konsument sie abruft.
- **CodeBuild, CodePipeline und X-Ray verwechseln**: **CodeBuild** baut und testet; **CodePipeline** orchestriert Release-Phasen; **X-Ray** verfolgt laufende verteilte Anfragen.
- **Volles WorkSpaces wählen, wenn Dienstleister nur interne Web-Apps brauchen**: **Amazon WorkSpaces Secure Browser** liefert einen verwalteten Browser ohne komplette Desktop-VMs.
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.8) Prüfpunkte
- Trennen Sie **SQS** (Pull-Queue, Standard/FIFO), **SNS** (Pub/Sub-Push-Fan-Out) und **EventBridge** (regelbasierter Event Bus inklusive SaaS-Events).
- Ordnen Sie schnell zu: **Connect** (Cloud-Contact-Center), **SES** (E-Mail), **CodeBuild** (Build/Test), **CodePipeline** (CI/CD-Orchestrierer), **CodeDeploy** (Deploy), **X-Ray** (verteiltes Tracing), **WorkSpaces / WorkSpaces Secure Browser** (virtuelle Desktops / sicherer Browser), **Amplify** (Web-Hosting), **AppSync** (GraphQL) und **IoT Core** (vernetzte Geräte).
:::


## Zustand einer Warteschlange prüfen, ohne eine Nachricht zu entnehmen

Ein Checkout-Team beobachtet verzögerte Lager-Updates und möchte wissen, ob sich die Warteschlange füllt. Der Operator kann SQS-Queue-Attribute abfragen, ohne `ReceiveMessage` aufzurufen, sodass keine Nachricht vorübergehend unsichtbar wird und kein Konsument gestört wird. URL und Werte sind fiktive Trainingsdaten.

```bash
# Nur ungefähre Zähler prüfen. Dies empfängt oder löscht keine Nachrichten.
aws sqs get-queue-attributes \
  --region us-east-1 \
  --queue-url https://sqs.us-east-1.amazonaws.com/111122223333/orders-training \
  --attribute-names ApproximateNumberOfMessages ApproximateNumberOfMessagesNotVisible ApproximateNumberOfMessagesDelayed
```

```json
{
  "Attributes": {
    "ApproximateNumberOfMessages": "42",
    "ApproximateNumberOfMessagesNotVisible": "8",
    "ApproximateNumberOfMessagesDelayed": "3"
  }
}
```

Die FIFO-Sende-Deduplizierung gilt für berechtigte wiederholte Sendungen innerhalb eines Fünf-Minuten-Intervalls. Empfängt ein Worker eine Bestellung und löscht die Nachricht nicht vor Ablauf des Visibility Timeout, kann er sie erneut erhalten. Nutzen Sie die Bestell-ID, um die Geschäftsoperation idempotent zu halten. AWS weist außerdem darauf hin, dass die ungefähren Zähler nach dem Stoppen der Produzenten mindestens eine Minute für Konsistenz benötigen können.

Der sichtbare Zähler nennt Nachrichten, die zum Abruf bereitliegen; der nicht sichtbare Zähler schätzt gerade verarbeitete Nachrichten; der verzögerte Zähler zeigt Nachrichten, die wegen einer Verzögerung noch nicht verfügbar sind. Diese Werte sind wegen der verteilten Architektur von SQS ausdrücklich Näherungswerte. Sie taugen für Rückstau-Trends, nicht als exakte Buchführung über 42 eindeutige Bestellungen. Der falsche Weg besteht darin, `receive-message` nur „zum Nachschauen“ aufzurufen, da dies die Sichtbarkeit verändert und produktive Worker stören kann.

Bleibt der Zähler über mehrere Prüfungen hoch, untersuchen Sie Gesundheit und Durchsatz der Konsumenten sowie Dead-Letter-Queue und Redrive-Policy. Eine leere Dead-Letter-Queue beweist nicht, dass alle Bestellungen abgeschlossen wurden. Behalten Sie Queue-Typ und Liefergarantien im Blick: Standard-Queues optimieren Durchsatz (mögliche Duplikate oder Umsortierung); FIFO-Queues unterstützen Reihenfolge in Message Groups und Deduplizierung, verlangen aber weiterhin idempotente Anwendungslogik.

## Den Integrationsdienst anhand des Kommunikationsmusters wählen

| Anforderung | Dienst | Beispielbeleg und Grenze |
|---|---|---|
| Arbeit puffern, bis ein Konsument sie abarbeitet | **Amazon SQS** | Ein Produzent sendet an eine Queue; ein Worker fragt ab. Entkoppelt Produzenten- und Konsumenten-Tempo. |
| Eine Benachrichtigung an viele Abonnenten pushen | **Amazon SNS** | Ein Publisher sendet an ein Topic, und SNS verteilt an Abonnenten. Keine dauerhafte Pull-Queue für Worker-Rückstau. |
| Ereignisse von AWS-Diensten und Apps nach Muster routen | **Amazon EventBridge** | Ein Event Bus prüft Ereignisattribute und leitet Treffer an Ziele weiter. Keine geordnete FIFO-Bestell-Queue. |
| Eingehende und ausgehende Contact-Center-Gespräche bearbeiten | **Amazon Connect** | Verwaltete Contact-Center-Flows, Agenten und Kanäle. Keine E-Mail-Infrastruktur. |
| Anwendungs-E-Mails versenden | **Amazon SES** | Versand- und Empfangsdienst für E-Mail. Identitäts- und Senderegeln müssen vor Produktion erfüllt sein. |
| Eine Web- oder Mobil-App erstellen, hosten und bereitstellen | **AWS Amplify** | Verwaltete Frontend- und App-Werkzeuge. Kein allgemeiner Message Broker. |
| Build- und Release-Schritte automatisieren | **AWS CodeBuild / AWS CodePipeline** | CodeBuild führt Build- und Testbefehle aus; CodePipeline orchestriert den Release-Ablauf. |
| Anfragen über eine verteilte Anwendung verfolgen | **AWS X-Ray** | Der Tracing-Dienst empfängt und zeigt Traces. Für neue Instrumentierung folgen Sie der OpenTelemetry-Empfehlung von AWS statt alter X-Ray-SDKs oder Daemon. |
| Verwaltete virtuelle Desktops bereitstellen | **Amazon WorkSpaces** | Liefert Desktops aus der Cloud. Konto-, Identitäts-, Netzwerk- und Lebenszyklusregeln gelten weiter. |
| IoT-Geräte verbinden und verwalten | **AWS IoT Core** | Gerätekonnektivität und Messaging für IoT. Kein Contact Center oder E-Mail-Dienst. |

Für den Checkout-Pfad legt die API eine Bestellnachricht in SQS ab und antwortet sofort ohne synchrones Warten auf den Lager-Worker. Dieser verarbeitet die Queue in eigenem Tempo und kann bei Abschluss ein Ereignis an SNS senden, falls mehrere unabhängige Abonnenten informiert werden müssen. EventBridge passt, wenn Ereignisse anhand von Mustern an unterschiedliche Ziele geroutet werden.

Der Abnahmetest für den Bestellpfad nutzt eine fiktive Bestell-ID: Er bestätigt die Quittung des Produzenten, prüft Abschlussdatensatz und Folgezustand und testet negativ, dass eine Bestellung bei ausgefallenem Worker in der Queue bleibt und unpassende EventBridge-Ereignisse kein fremdes Ziel auslösen.

:::predict Die richtige Dienstfamilie wählen
Ein Checkout-Dienst muss Bestellungen für einen zeitweise offline befindlichen Worker puffern, eine Abschlussmeldung an drei unabhängige Abonnenten senden und AWS-Dienstereignisse nach Muster routen. Welche drei Dienste passen zu diesen getrennten Anforderungen?
Nutzen Sie Amazon SQS für die dauerhafte Arbeits-Queue mit Konsumenten-Polling, Amazon SNS für Topic-basiertes Fan-Out und Amazon EventBridge für Mustererkennung und Routing von Ereignissen. Eine einzelne Queue ist kein Fan-Out-Topic, und EventBridge ist keine geordnete Transaktions-Queue.
:::

:::warning Queue-Attribute beweisen keinen exakten Lieferzustand
SQS-Zähler sind Näherungswerte. Sie dienen als Betriebssignal für Trends, nicht als verbindliche Abrechnung abgeschlossener Geschäftsvorgänge. Konsumieren Sie keine Nachrichten zur Inspektion, schließen Sie aus einer leeren Queue nicht auf Vollständigkeit und ersetzen Sie Idempotenz im Konsumenten nicht durch Queue-Semantik.
:::

:::exam-lens CLF-C02 Lernziel clf-3.8: Dienstfamilien erkennen
SQS puffert Arbeit, SNS veröffentlicht an mehrere Abonnenten und EventBridge ordnet Ereignisse per Muster zu. Connect unterstützt Contact Center; SES unterstützt E-Mail. CodeBuild und CodePipeline stützen Build und Auslieferung; X-Ray hilft beim Tracing. WorkSpaces liefert virtuelle Desktops, Amplify unterstützt Entwicklung und Hosting, und AWS IoT Core verbindet IoT-Geräte. Wählen Sie nach dem Kommunikationsbedarf und prüfen Sie positive und negative Ergebnisse ohne Preisgabe echter Produktionsdaten.
:::


### Den aktuellen Instrumentierungspfad von X-Ray prüfen

AWS X-Ray bleibt der Tracing-Dienst, aber seine älteren X-Ray-SDKs und der Daemon wechselten am 25. Februar 2026 in den Wartungsmodus. Laut aktuellem AWS-Zeitplan erhalten diese Altkomponenten nur noch Sicherheitsupdates und keine neuen Funktionen; ein Enddatum wird nicht genannt. AWS empfiehlt OpenTelemetry-Lösungen für neue Instrumentierung und den Versand von Traces an X-Ray. Trennen Sie beide Aussagen: X-Ray als Ziel für Traces zu wählen bedeutet nicht, eine neue Anwendung mit dem alten SDK und Daemon zu starten. Ein Änderungsticket für einen neuen Dienst sollte den OpenTelemetry-Pfad, das Trace-Ziel und den Verantwortlichen für die Service-Maps benennen.
