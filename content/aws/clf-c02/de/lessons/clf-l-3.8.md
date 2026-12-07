---
id: clf-l-3.8
exam: clf-c02
lang: de
title: "Weitere prüfungsrelevante Dienste: Messaging, Geschäftsanwendungen, Entwickler-Tools, End-User Computing und IoT"
summary: "SQS, SNS und EventBridge zur Entkopplung, Amazon Connect und Amazon SES für Geschäftsanforderungen, CodeBuild, CodePipeline und X-Ray für Entwickler, WorkSpaces, Amplify und AWS IoT Core."
---

## Szenario

Der Bestelldienst eines E-Commerce-Unternehmens stürzt jedes Mal ab, wenn das Lagersystem langsam ist, weil jede Bestellung auf eine Antwort des Lagers wartet, bevor sie dem Kunden bestätigt wird. Der Kundenservice möchte statt seiner alten Telefonanlage ein Cloud-Callcenter. Das Marketing muss Bestellbestätigungen per E-Mail in großem Umfang versenden. Externe Dienstleister in einem anderen Land benötigen einen Windows-Desktop mit den Werkzeugen des Unternehmens, ohne dass ihnen Laptops geschickt werden müssen. Die Entwickler wünschen sich automatisierte Builds und eine Möglichkeit zu sehen, welcher Teil des Checkouts langsam ist. Das Plattformteam erhält alle fünf Anforderungen in einem einzigen Sprint-Planning-Meeting.

## Was Sie wissen müssen

### Anwendungsintegration

Entkopplung bedeutet, dass Komponenten über einen Puffer oder Broker kommunizieren, statt sich gegenseitig direkt aufzurufen. Wenn ein Teil langsamer wird oder ausfällt, arbeiten die anderen weiter.

| Dienst | Muster | Funktionsweise | Beispiel |
|---|---|---|---|
| **Amazon SQS** | **Warteschlange (Queue)** | Ein Produzent sendet Nachrichten an eine Warteschlange; ein Konsument ruft sie ab, wenn er bereit ist, und löscht sie nach der Verarbeitung | Bestellungen warten in einer Warteschlange, bis das Lager sie übernimmt |
| **Amazon SNS** | **Publish und Subscribe** | Ein Herausgeber sendet eine Nachricht an ein Topic; SNS sendet Kopien an jeden Abonnenten (E-Mail, SMS, HTTP, SQS, Lambda) | „Bestellung versandt“ geht gleichzeitig an den Kunden und an die Analyse |
| **Amazon EventBridge** | **Event Bus** | Ereignisse aus AWS-Diensten, Ihren Anwendungen und SaaS-Partnern werden nach Regeln zugeordnet und an Ziele weitergeleitet | Wenn eine Zahlung fehlschlägt, eine Lambda-Funktion starten |

SQS bietet **Standard Queues** mit sehr hohem Durchsatz sowie **FIFO Queues**, die die Reihenfolge einhalten und jede Nachricht genau einmal verarbeiten. Eine Warteschlange bewahrt Nachrichten für eine von Ihnen festgelegte Aufbewahrungsdauer auf, sodass ein langsamer Konsument später aufholt, statt Arbeit zu verlieren.

### Geschäftsanwendungen

- **Amazon Connect** ist ein Cloud-Contact-Center für Sprache und Chat. Sie zahlen für Ihre tatsächliche Nutzung, ohne Telefonhardware. Es kann Amazon Lex Bots für den Self-Service einbinden.
- **Amazon Simple Email Service (Amazon SES)** versendet Transaktions- und Marketing-E-Mails in großem Umfang und kann E-Mails empfangen.

### Entwickler-Tools

| Dienst | Aufgabe |
|---|---|
| **AWS CodeBuild** | Kompiliert Quellcode, führt Tests aus und erzeugt Build-Artefakte, ohne dass Build-Server verwaltet werden müssen |
| **AWS CodePipeline** | Automatisiert den Release-Ablauf von der Quelle über Build und Test bis zur Bereitstellung |
| **AWS CodeDeploy** | Automatisiert Bereitstellungen auf EC2, lokalen Servern, Lambda und ECS |
| **AWS X-Ray** | Verfolgt Anfragen durch eine verteilte Anwendung, um langsame oder fehlerhafte Komponenten zu finden |

### End-User Computing

- **Amazon WorkSpaces** stellt virtuelle Desktops mit Windows oder Linux bereit, auf die Benutzer von nahezu jedem Gerät aus zugreifen. Die Daten bleiben in AWS und nicht auf dem Endgerät.
- Zur WorkSpaces-Familie gehören außerdem Application Streaming, das einzelne Desktop-Anwendungen in einen Browser streamt, sowie **Amazon WorkSpaces Secure Browser**, ein verwalteter Browser für den Zugriff auf interne Websites und SaaS-Anwendungen von nicht verwalteten Geräten aus.

### Frontend, Mobile und IoT

- **AWS Amplify** erstellt, hostet und skaliert Webanwendungen mit einer verwalteten Postgres-Datenbank und Benutzeranmeldung, die mit AWS-Diensten verbunden sind.
- **AWS AppSync** bietet verwaltete GraphQL-APIs für Anwendungen.
- **AWS IoT Core** verbindet Geräte mit der Cloud, ermöglicht das sichere Senden und Empfangen von Nachrichten und leitet ihre Daten an andere AWS-Dienste weiter.

### Kundenunterstützung

Die Aufgabenbeschreibung nennt zudem Customer Enablement, also AWS Support. Dieses Thema wird in der Lektion zu Support behandelt.

### Warum Entkopplung für Zuverlässigkeit wichtig ist

In einem eng gekoppelten Design wartet jeder Aufruf auf die Antwort der nächsten Komponente. Ein langsames Lager führt zu einem langsamen Bestelldienst, und ein abgestürztes Lager bringt den Bestelldienst zum Absturz. Eine Warteschlange unterbricht diese Kette. Der Bestelldienst muss lediglich darauf warten, dass die Warteschlange die Nachricht annimmt, und SQS ist ein verwalteter, hochverfügbarer Dienst, sodass der Bestelldienst auch während eines Lagerausfalls weiterarbeitet. Das ist das Entwurfsprinzip der Komponentenentkopplung aus dem Well-Architected Framework, umgesetzt mit einem verwalteten Dienst statt mit eigenem Code.

### Wie die Entwickler-Tools zusammenwirken

Ein typischer Release-Ablauf beginnt, wenn ein Entwickler Code zusammenführt. CodePipeline erkennt die Änderung im Quell-Repository und startet die Pipeline. CodeBuild kompiliert den Code und führt die Unit-Tests aus. Bestehen die Tests, rollt CodeDeploy oder eine andere Bereitstellungsaktion die neue Version aus, oft zuerst in eine Testumgebung und nach einer Freigabe in die Produktion. X-Ray zeigt anschließend, wie sich die neue Version unter realem Datenverkehr verhält. Jedes Werkzeug übernimmt eine klare Aufgabe, und zusammen ersetzen sie eine manuelle Release-Checkliste.

## So funktioniert es in der Praxis

Das Plattformteam beantwortet die fünf Anforderungen.

```text
Anforderung                    Dienst                    Hinweise
Abstürze des Bestelldienstes   Amazon SQS Queue          Bestelldienst sendet, Lager fragt ab
Bestellbenachrichtigungen      Amazon SNS Topic          Kunden-E-Mail plus Analyse-Queue
Cloud-Callcenter               Amazon Connect            Lex-Bot für „Wo ist meine Bestellung“
Bestellbestätigungs-E-Mails    Amazon SES                Verifizierte Absenderdomain
Desktops für Dienstleister     Amazon WorkSpaces         Windows-Bundle, Image mit Firmentools
Builds und langsamer Checkout  CodePipeline, CodeBuild,  Pipeline bei jedem Merge;
                               AWS X-Ray                 Traces von Checkout-Anfragen
```

### Den Bestelldienst entkoppeln

Bisher rief der Bestelldienst die Lager-API auf und wartete. Jetzt schreibt er eine Nachricht in eine Warteschlange und bestätigt dem Kunden die Bestellung sofort.

```text
aws sqs send-message --queue-url https://sqs.eu-west-1.amazonaws.com/111122223333/orders --message-body '{"order":"A-1042","items":3}'
```

Der Lager-Worker fragt die Warteschlange ab, verarbeitet jede Bestellung und löscht die Nachricht:

```text
aws sqs receive-message --queue-url https://sqs.eu-west-1.amazonaws.com/111122223333/orders --wait-time-seconds 20
```

Wenn das Lager langsam ist, warten die Nachrichten in der Warteschlange. Der Bestelldienst stürzt nicht mehr ab, und keine Bestellung geht verloren.

### Fan-out mit SNS

Wenn eine Bestellung versandt wird, veröffentlicht das Lager eine Nachricht an ein SNS-Topic. Das Topic hat zwei Abonnenten: einen E-Mail-Endpunkt für den Kunden und eine SQS-Warteschlange für Analysen. Eine Veröffentlichung, zwei Zustellungen, und das spätere Hinzufügen eines dritten Abonnenten erfordert keine Codeänderung im Lager.

### Den langsamen Checkout-Schritt finden

Die Entwickler aktivieren X-Ray-Tracing für die Checkout-API und ihre Lambda-Funktionen. Die X-Ray Service Map zeigt, dass 80 Prozent der Checkout-Zeit auf einen Aufruf zur Steuerberechnung entfallen, den das Team daraufhin zwischenspeichert.

## Häufige Fehler

- **SNS verwenden, wenn ein Konsument jede Nachricht in seinem eigenen Tempo verarbeiten muss.** SNS pusht; SQS speichert, bis der Konsument abruft.
- **SQS verwenden, um eine Nachricht an viele Empfänger zu senden.** Nutzen Sie SNS Fan-out an mehrere Warteschlangen oder Endpunkte.
- **EventBridge mit SQS verwechseln.** EventBridge leitet Ereignisse nach Regeln an Ziele weiter; SQS puffert Nachrichten für einen Konsumenten.
- **WorkSpaces wählen, wenn Benutzer nur eine einzelne Anwendung oder einen Browser benötigen.** Application Streaming oder WorkSpaces Secure Browser passen dafür oft besser.
- **Annehmen, X-Ray kompiliere Code.** X-Ray verfolgt Anfragen; CodeBuild erstellt Builds und CodePipeline orchestriert Releases.

## Prüfungsschwerpunkt

- SQS, SNS oder EventBridge für Entkopplung, Fan-out oder Ereignis-Routing auswählen.
- Amazon Connect für Contact Center und Amazon SES für E-Mail erkennen.
- CodeBuild, CodePipeline, CodeDeploy und X-Ray ihren jeweiligen Aufgaben zuordnen.
- WorkSpaces und WorkSpaces Secure Browser für End-User Computing identifizieren.
- AWS Amplify zum Hosten und Skalieren von Webanwendungen mit verwalteter Datenbank und Anmeldung sowie AWS IoT Core zur Geräteanbindung kennen.

## Zusammenfassung

- SQS stellt Nachrichten in Warteschlangen, damit Komponenten im eigenen Tempo arbeiten; SNS sendet eine Nachricht an viele Abonnenten.
- EventBridge leitet Ereignisse aus AWS, Ihren Anwendungen und SaaS-Partnern anhand von Regeln weiter.
- Amazon Connect ist ein Cloud-Contact-Center; Amazon SES versendet E-Mails in großem Umfang.
- CodeBuild kompiliert und testet, CodePipeline automatisiert Releases, X-Ray verfolgt Anfragen.
- WorkSpaces stellt virtuelle Desktops bereit; Amplify erstellt und hostet Webanwendungen; IoT Core verbindet Geräte.
