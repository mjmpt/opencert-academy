---
id: clf-l-3.7
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.7]
lang: de
title: "KI- und Machine-Learning-Dienste auf AWS"
summary: "Fertige KI-Dienste für Dokumente, Text, Bilder, Sprache und Chat, Amazon SageMaker AI für eigene Modelle sowie Amazon Bedrock und Amazon Q für generative KI."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon sagemaker ai, amazon lex"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
    title: "What is Amazon SageMaker AI? (AWS documentation)"
    checked: 2026-12-24
    expect: ["SageMaker AI", "Build, train, and deploy ML and foundation models"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
    title: "What is Amazon Bedrock? (AWS documentation)"
    checked: 2026-12-24
    expect: ["foundation models"]
  - url: https://docs.aws.amazon.com/lexv2/latest/dg/what-is.html
    title: "What is Amazon Lex V2? (AWS documentation)"
    checked: 2026-12-24
    expect: ["conversational interfaces"]
  - url: https://docs.aws.amazon.com/decision-guides/latest/decision-guides/bedrock-or-sagemaker.html
    title: "Amazon Bedrock or Amazon SageMaker AI? (AWS Decision Guide)"
    checked: 2026-12-24
    expect: ["Amazon Bedrock", "Amazon SageMaker AI"]
  - url: https://docs.aws.amazon.com/textract/latest/dg/sync.html
    title: "Process single-page documents synchronously with Amazon Textract (AWS documentation)"
    checked: 2026-12-24
    expect: ["single-page documents", "JPEG, PNG, PDF, and TIFF"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief KI-Automatisierungsstrategie für Versicherungsansprüche
Ein Versicherer verarbeitet täglich 5.000 gescannte PDF-Schadensformulare von Hand, möchte telefonische Schadensmeldungen nach Geschäftsschluss ermöglichen, Kundenbeschwerden nach emotionaler Stimmung sortieren, Aktenzusammenfassungen für Sachbearbeiter liefern und zwei Data Scientists ein eigenes Betrugserkennungsmodell bauen lassen. Die richtige Schicht zwischen **fertigen AWS-KI-APIs**, **generativer KI (Bedrock / Q)** und **Amazon SageMaker AI** vermeidet den Aufbau eigener ML-Infrastruktur, wenn eine schlüsselfertige API das Problem bereits löst.
:::

## Drei Stufen von KI und Machine Learning auf AWS

| KI-Stufe | Zielgruppe | Infrastruktur- und ML-Kenntnisse | AWS-Dienste |
|---|---|---|---|
| **1. Fertige KI-Dienste** | Anwendungsentwickler mit verwalteter API | **Keine ML-Expertise**; Abrechnung pro API-Aufruf | **Textract, Comprehend, Rekognition, Lex, Polly, Transcribe, Translate, Kendra** |
| **2. Generative KI-Dienste** | Entwickler, IT-Admins und Fachabteilungen | Prompting, RAG, API-Integration (keine GPU-Cluster-Verwaltung) | **Amazon Bedrock** (Foundation-Model-API), **Amazon Q** (KI-Assistent für Entwicklung und Business) |
| **3. Eigene ML-Plattform** | Data Scientists und ML-Ingenieure | Eigene Modelle mit eigenen Daten erstellen, trainieren, abstimmen und bereitstellen | **Amazon SageMaker AI** |

## Schnelle Zuordnung der CLF-C02-KI-Dienste

| Geschäftsanforderung | Exakter AWS-Dienst | Unterscheidungsmerkmal in einem Satz |
|---|---|---|
| Gedruckten oder handschriftlichen Text, **Formulare und Tabellen** aus gescannten PDFs extrahieren | **Amazon Textract** | Geht über einfaches OCR hinaus und liefert strukturierte Schlüssel-Wert-Felder |
| **Stimmung (Sentiment)**, Schlüsselbegriffe, Entitäten oder Sprache in Text analysieren | **Amazon Comprehend** | Natural Language Processing (NLP) für Bedeutung und Sortierung verärgerter E-Mails |
| **Bilder und Videos** analysieren (Objekte, Szenen, Gesichter, ungeeignete Inhalte) | **Amazon Rekognition** | Computer-Vision-Prüfung (z. B. Fotos von Fahrzeugschäden prüfen) |
| **Konversationelle Chatbots** bauen (Sprache und Text) | **Amazon Lex** | Dieselbe Sprach-Engine wie Alexa; integriert mit Amazon Connect |
| **Text in natürliche Sprache** umwandeln | **Amazon Polly** | Liest Schadensstatus am Telefon vor |
| **Aufgenommene Sprache in Text** umwandeln | **Amazon Transcribe** | Macht Callcenter-Audio zu durchsuchbaren Transkripten |
| Text zwischen Sprachen übersetzen | **Amazon Translate** | Schnelle neuronale maschinelle Übersetzung |
| **Unternehmensweite Dokumentensuche** in natürlicher Sprache | **Amazon Kendra** | Intelligente Suche über interne Richtlinien- und Policenarchive |
| Generative KI-Apps über **Foundation Models** per einheitlicher API erstellen | **Amazon Bedrock** | Serverloser Zugriff auf Foundation Models von Amazon und Drittanbietern, RAG-Wissensdatenbanken und Agenten |
| Fertiger **KI-Assistent** für Code oder Unternehmenswissen | **Amazon Q** | **Q Developer** (Code und AWS-Fehlerdiagnose) sowie **Q Business** (zugriffskontrollierte Unternehmens-Fragen) |
| **Eigene ML-Modelle** erstellen, trainieren, abstimmen und bereitstellen | **Amazon SageMaker AI** | Verwaltete Notebooks, Trainingsjobs, Tuning und Inferenz-Endpunkte (z. B. eigenes Betrugsscoring) |

## Schadensannahme mit verantwortungsvoller KI-Aufsicht automatisieren

```bash
# Formulare und Tabellen aus einer synthetischen, einseitigen Meldung im Trainings-Bucket extrahieren.
aws textract analyze-document \
  --region eu-west-1 \
  --document '{"S3Object":{"Bucket":"oca-training-claims-example","Name":"sample/claim-48213.pdf"}}' \
  --feature-types FORMS TABLES \
  --query '{Pages:DocumentMetadata.Pages,BlockTypes:Blocks[].BlockType}' \
  --output json
```

Bestätigen Sie, dass die Ausgabe eine Seite meldet und die passenden Textract-Blocktypen für erwartete Formularfelder und Tabellen enthält. Dieser Befehl löst bei Ausführung gegen AWS eine kostenpflichtige Analyse aus. Nutzen Sie ein freigegebenes Trainingskonto und ein synthetisches einseitiges Dokument in derselben Region. Mehrseitige Dokumente nutzen den asynchronen Ablauf. Leiten Sie fehlende oder unsichere Felder an Mitarbeitende weiter und behandeln Sie extrahierte Werte als Entwurf. Beim eigenen Betrugsmodell in **SageMaker AI** prüfen menschliche Sachbearbeiter jede Markierung vor einer Entscheidung. Vergleichen Sie Modellfehler über repräsentative Gruppen als Teil der Freigabeprüfung.

:::predict Prüfen Sie vor dem Aufdecken: Ein Kundenservice-Architekt muss (1) aufgezeichnete Telefongespräche in Texttranskripte umwandeln, (2) verärgerte Kunden-E-Mails erkennen und (3) einen generativen KI-Assistenten bauen, der lange Schadensakten mithilfe von Foundation Models ohne GPU-Verwaltung zusammenfasst. Nennen Sie alle drei exakten AWS-Dienste.
**1. Amazon Transcribe** (Sprache zu Text), **2. Amazon Comprehend** (Stimmungs-/NLP-Analyse) und **3. Amazon Bedrock** (serverlose Foundation-Model-API für Zusammenfassungen und generative KI-Anwendungen).
:::

:::warning Typische Verwechslungen bei KI und ML in der Prüfung
- **SageMaker AI wählen, obwohl eine fertige KI-API existiert**: Trainieren Sie kein eigenes OCR- oder Übersetzungsmodell, wenn **Textract** oder **Translate** sofort funktioniert.
- **Lex, Polly und Transcribe verwechseln**: **Lex** = Chatbot; **Polly** = Text zu Sprache (spricht); **Transcribe** = Sprache zu Text (hört zu).
- **Textract mit Comprehend verwechseln**: **Textract** extrahiert Text, Formulare und Tabellen aus Dokumenten; **Comprehend** erkennt *Bedeutung und Stimmung* in Text.
- **Annehmen, Bedrock trainiere Foundation Models von Grund auf**: Bedrock bietet vortrainierte **Foundation Models** per API, die Sie anpassen oder mit Unternehmensdaten unterlegen können.
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.7 KI/ML) Prüfpunkte
- Ordnen Sie alle fertigen APIs sofort zu: **Textract** (Dokumente/Formulare), **Comprehend** (NLP/Stimmung), **Rekognition** (Bild/Video), **Lex** (Chatbots), **Polly** (Text zu Sprache), **Transcribe** (Sprache zu Text), **Translate** (Übersetzung) und **Kendra** (intelligente Unternehmenssuche).
- Unterscheiden Sie **Amazon Bedrock** (serverlose API für **Foundation Models**), **Amazon Q** (KI-Assistent für Entwicklung und Business) und **Amazon SageMaker AI** (eigene ML-Modelle bauen/trainieren/bereitstellen).
:::


## Eine KI-Anfrage prüfen, bevor ein Dienst gewählt wird

Das Schadensteam beantragt einen Assistenten, der Policen zusammenfasst und zeigt, welche Aktenabschnitte menschliche Prüfung brauchen. Das gewünschte Produkt benötigt ein bestehendes Foundation Model, Zugriff auf freigegebene Unternehmensdokumente und Steuerungsmöglichkeiten für Antworten. Es erfordert keine neue Modellarchitektur. Amazon Bedrock ist hierfür der erste Kandidat, weil es verwalteten Zugriff auf Foundation Models und Werkzeuge für generative KI-Anwendungen bietet. Das Team muss dennoch Modell, Datenquelle, Zugriffe und Schutzmaßnahmen konfigurieren. „Verwaltet“ bedeutet nicht, dass jede Antwort fehlerfrei ist oder sensible Schadensdaten ohne Richtlinienprüfung gesendet werden dürfen.

Ein anderes Ticket bittet das Data-Science-Team, Betrug aus historischen Schadensdaten, strukturierten Attributen und freigegebenen Labels vorherzusagen. Amazon SageMaker AI deckt den breiteren Entwicklungsweg ab: Datenvorbereitung, Training, Tuning, Bewertung und Bereitstellung. Das Team vergleicht Kandidaten auf einem Testdatensatz und beobachtet die Leistung über relevante Schadenskategorien. Ein Trainingsjob in SageMaker AI bestimmt nicht die Ablehnungsrichtlinie des Versicherers. Für belastende Entscheidungen bleibt ein menschlicher Prüfer verantwortlich.

AWS bietet zudem die breitere Plattform **Amazon SageMaker**, die Daten-, Analytik- und KI-Funktionen umfasst. Der Prüfungsname **Amazon SageMaker AI** bezeichnet den Dienst für Modellentwicklung und -bereitstellung. Beschreiben Sie die gesamte SageMaker-Plattform nicht nur als Trainings-Notebook und nutzen Sie den Oberbegriff nicht, um Bedrock und SageMaker AI gleichzusetzen. Amazon Bedrock zielt auf Anwendungen und Agenten mit Foundation Models; SageMaker AI dient benutzerdefinierter KI, prädiktivem und klassischem Machine Learning mit größerer Entwicklungskontrolle. Beide Dienste lassen sich kombinieren, wenn ein in SageMaker AI erstelltes Modell über einen generativen Anwendungspfad bereitgestellt wird, das ist jedoch eine bewusste Designwahl.

### Vorgeschlagenen KI-Umfang annehmen, zurückstellen oder ablehnen

Legen Sie für den Assistenten-Piloten einen Akzeptanzdatensatz fest, bevor Schadensdokumente angebunden werden. Nutzen Sie eine kleine freigegebene Stichprobe ohne personenbezogene Daten, prüfen Sie Quellenverweise je Antwort und testen Sie Fragen ohne Antwort im freigegebenen Korpus. Akzeptieren Sie den Pilot nur, wenn der Assistent keine unbelegten Policenklauseln erfindet, Zugriffe innerhalb der erlaubten Rolle bleiben und Prüfer generierte Vorschläge vom Quelltext unterscheiden können. Gibt eine Antwort sicher eine Entscheidung ohne Beleg aus, pausieren Sie den Rollout und korrigieren Abruf, Prompt oder Prüfprozess.

Führen Sie für das eigene Betrugsmodell ein separates Validierungsticket. Dokumentieren Sie den versionierten Trainingsdatensatz, das Aufteilungsdatum, die erwartete Fehlalarmrate und den Schwellenwert für manuelle Prüfung. Vergleichen Sie ein Basismodell mit dem neuen Modell auf zurückgehaltenen Daten. Eine erfolgreiche Lösung verbessert die vereinbarte Kennzahl ohne große unerklärte Benachteiligung einer Kundengruppe. Tritt der Gewinn nur auf Trainingsdaten auf oder hat ein Segment deutlich mehr Fehlalarme, lehnen Sie die Freigabe ab und prüfen Daten und Bewertung. In der Prüfung Cloud Practitioner wählen Sie die richtige Dienstkategorie und Aufsichtsgrenze, keinen bestimmten Algorithmus.

:::warning Auch verwaltete KI braucht eine verantwortliche Entscheidungsperson
Amazon Bedrock kann Infrastrukturaufwand für Foundation-Model-Anwendungen senken, und Amazon SageMaker AI verwaltet Modellentwicklungsinfrastruktur. Kein Dienst ersetzt die unternehmenseigene Prüfung von Datenrechten, Zugriff, Genauigkeit, Bias, Datenschutz und folgenreichen Entscheidungen. Behandeln Sie generierte Texte bis zur Freigabe durch eine verantwortliche Person als Unterstützung.
:::

:::exam-lens Dienstwahl für das Lernziel clf-3.7
Nutzen Sie fertige Dienste wie Textract, Comprehend, Rekognition, Lex, Polly, Transcribe, Translate und Kendra, wenn die gewünschte Fähigkeit bereits als verwaltete API vorliegt. Nutzen Sie Amazon Bedrock für generative KI-Anwendungen mit Foundation Models. Nutzen Sie Amazon SageMaker AI zum Erstellen, Trainieren, Abstimmen oder Bereitstellen eigener Modelle. Beachten Sie, dass SageMaker die breitere Plattform und SageMaker AI der benannte KI-Dienst ist. Wählen Sie den einfachsten passenden Dienst und behalten Sie menschliche Aufsicht für folgenreiche Entscheidungen.
:::
