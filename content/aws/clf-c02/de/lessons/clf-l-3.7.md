---
id: clf-l-3.7
exam: clf-c02
lang: de
title: "KI- und Machine-Learning-Dienste auf AWS"
summary: "Vorgefertigte KI-Dienste für Dokumente, Text, Bilder, Sprache und Chat, Amazon SageMaker AI für den Bau eigener Modelle sowie Amazon Bedrock und Amazon Q für generative KI."
---

## Szenario

Ein Versicherungsunternehmen erhält täglich 5.000 Schadensformulare als eingescannte PDFs, und Sachbearbeiter tippen die Felder von Hand in das Schadenssystem ein. Kunden möchten außerhalb der Geschäftszeiten telefonisch einen Schaden melden können. Das Beschwerdeteam liest jede E-Mail, um verärgerte Kunden zu erkennen, und das zweiköpfige Data-Science-Team möchte ein Modell entwickeln, das vorhersagt, welche Schadensmeldungen wahrscheinlich betrügerisch sind. Der Betriebsleiter fragt den Cloud-Architekten, welche AWS-Dienste den jeweiligen Gruppen helfen und welche davon Machine-Learning-Kenntnisse erfordern.

## Was Sie wissen müssen

### Drei Ebenen von KI auf AWS

AWS bietet KI und Machine Learning auf drei Ebenen an. Je mehr Sie selbst entwickeln, desto mehr Kontrolle erhalten Sie und desto mehr Fachwissen ist erforderlich.

| Ebene | Was Sie erhalten | Erforderliche Kenntnisse | Beispiele |
|---|---|---|---|
| **KI-Dienste** | Ein trainiertes Modell hinter einer API für eine gängige Aufgabe | Entwickler rufen eine API auf; keine ML-Kenntnisse nötig | Textract, Comprehend, Rekognition, Lex, Polly, Transcribe, Translate |
| **Dienste für generative KI** | Foundation Models und Assistenten | Prompting, Anwendungsintegration | Amazon Bedrock, Amazon Q |
| **ML-Plattform** | Werkzeuge zum Entwickeln, Trainieren und Bereitstellen eigener Modelle | Data Scientists und ML Engineers | Amazon SageMaker AI |

### Vorgefertigte KI-Dienste

| Dienst | Aufgabe | Versicherungsbeispiel |
|---|---|---|
| **Amazon Textract** | Gedruckten und handgeschriebenen Text, Formulare und Tabellen aus gescannten Dokumenten extrahieren | Felder der Schadensformulare auslesen |
| **Amazon Comprehend** | Natural Language Processing: Entitäten, Schlüsselbegriffe, Stimmung, Sprache | Verärgerte E-Mails anhand negativer Stimmung markieren |
| **Amazon Rekognition** | Bilder und Videos analysieren: Objekte, Szenen, Gesichter, Text, unsichere Inhalte | Prüfen, ob Schadensfotos ein Fahrzeug zeigen |
| **Amazon Lex** | Konversationsschnittstellen (Chatbots) mit Sprache und Text erstellen | Telefonische Schadensmeldung außerhalb der Geschäftszeiten |
| **Amazon Polly** | Text in naturgetreue Sprache umwandeln | Den Schadensstatus am Telefon vorlesen |
| **Amazon Transcribe** | Sprache in Text umwandeln | Aufgezeichnete Anrufe zur Prüfung transkribieren |
| **Amazon Translate** | Text zwischen Sprachen übersetzen | In anderen Sprachen eingereichte Schadensmeldungen übersetzen |
| **Amazon Kendra** | Intelligente Suche über Unternehmensdokumente | Versicherungsbedingungen per Frage durchsuchen |

Diese Dienste werden nutzungsbasiert abgerechnet. Sie senden Daten an die API und erhalten Ergebnisse zurück. Sie wählen keine Server aus und trainieren keine Modelle, obwohl einige Dienste eigene Bezeichnungen oder Vokabulare erlauben.

### Amazon SageMaker AI

**Amazon SageMaker AI** ist ein vollständig verwalteter Dienst zum Entwickeln, Trainieren und Bereitstellen von Machine-Learning-Modellen. Er bietet Notebooks zur Datenaufbereitung, verwaltetes Training auf skalierbarer Rechenleistung, automatisches Modell-Tuning und Endpunkte zur Auslieferung von Vorhersagen. Data Scientists nutzen ihn, wenn kein vorgefertigter Dienst passt, etwa für ein Betrugsmodell, das auf der eigenen Schadenshistorie des Unternehmens trainiert wird. SageMaker AI nimmt die Arbeit für Aufbau und Betrieb der ML-Infrastruktur ab; es ersetzt nicht das Verständnis für Daten und Modell.

### Amazon Bedrock

**Amazon Bedrock** bietet über eine einzige API Zugriff auf **Foundation Models** von Amazon und anderen KI-Unternehmen. Sie können damit Text generieren, zusammenfassen, Fragen beantworten und Agenten erstellen, ohne Infrastruktur zu verwalten. Sie können Modelle mit eigenen Daten anpassen und über Retrieval mit Unternehmenswissen verbinden. Bedrock passt zu Anwendungen mit generativer KI, wie dem Entwerfen von Kundenantworten oder dem Zusammenfassen langer Schadensakten.

### Amazon Q

**Amazon Q** ist der generative KI-Assistent von AWS. **Amazon Q Developer** hilft Entwicklern und IT-Mitarbeitern beim Schreiben, Erklären und Fehlerbeheben von Code sowie beim Verstehen von AWS-Ressourcen. **Amazon Q Business** beantwortet Fragen und erledigt Aufgaben auf Basis eigener Unternehmensdatenquellen unter Berücksichtigung von Zugriffskontrollen.

### Welchen Dienst wählen

| Bedarf | Wahl |
|---|---|
| Eine gängige Aufgabe wie OCR, Übersetzung oder Sprache | Ein KI-Dienst (Textract, Translate, Transcribe) |
| Ein Chatbot oder Voicebot | Amazon Lex |
| Eine Anwendung mit generativer KI auf Basis von Foundation Models | Amazon Bedrock |
| Ein Assistent für Entwickler oder für Unternehmenswissen | Amazon Q |
| Ein benutzerdefiniertes Modell, trainiert auf eigenen Daten | Amazon SageMaker AI |

## So funktioniert es in der Praxis

Der Architekt ordnet den Bedarf jedes Teams einem Dienst zu.

```text
Team              Bedarf                              Dienst
Schadenseingang   5.000 gescannte Formulare pro Tag   Amazon Textract (Formulare und Tabellen)
Callcenter        Telefonische Meldung nach Dienst    Amazon Lex Bot, Amazon Polly Stimme,
                                                      über das Contact Center
Beschwerden       Verärgerte E-Mails finden           Amazon Comprehend Stimmungsanalyse
Data Science      Betrugsvorhersagemodell             Amazon SageMaker AI
Sachbearbeiter    Zusammenfassungen langer Akten      Amazon Bedrock Foundation Model
```

### Der Eingangsablauf

1. Ein eingescanntes PDF landet in einem S3-Bucket.
2. Ein S3-Ereignis startet eine Lambda-Funktion.
3. Die Funktion ruft Textract auf, um das Dokument nach Formularen und Tabellen zu analysieren.
4. Textract liefert Schlüssel-Wert-Paare wie „Policennummer“ und den zugehörigen Wert samt Konfidenzwert zurück.
5. Die Funktion schreibt die Felder in die Schadensdatenbank. Felder mit geringer Konfidenz gehen zur Prüfung an einen Sachbearbeiter.

```text
aws textract analyze-document --document '{"S3Object":{"Bucket":"claims-inbox","Name":"2026/11/claim-48213.pdf"}}' --feature-types FORMS TABLES
```

Sachbearbeiter tippen nicht mehr jedes Feld ab, sondern prüfen nur noch die unsicheren Werte.

### Das Betrugsmodell

Das Data-Science-Team exportiert zwei Jahre gelabelter Schadensfälle nach S3, bereitet Merkmale in einem SageMaker-AI-Notebook auf, trainiert ein Modell auf verwalteter Rechenleistung und stellt es an einem Endpunkt bereit. Das Schadenssystem ruft den Endpunkt ab, um für jede neue Meldung einen Risikowert zu erhalten. Das Modell muss neu trainiert werden, wenn sich Betrugsmuster ändern, was das Team jedes Quartal plant.

### Verantwortungsvoller Einsatz

Der Architekt ergänzt das Design um zwei Regeln. Ein Mensch prüft jeden vom Modell markierten Schadensfall, bevor dieser abgelehnt wird, und das Team überprüft die Modellergebnisse über Kundengruppen hinweg auf unfaire Verzerrungen. AWS dokumentiert Praktiken für verantwortungsvolle KI sowohl für Bedrock als auch für SageMaker AI, und in der Prüfung wird erwartet, dass menschliche Prüfung und Überwachung in Ihrer Verantwortung bleiben.

## Häufige Fehler

- **SageMaker AI für eine Aufgabe wählen, die ein KI-Dienst bereits löst.** Wenn Textract oder Translate passt, nutzen Sie diesen Dienst; es ist kein Training erforderlich.
- **Lex mit Polly und Transcribe verwechseln.** Lex baut das Gespräch auf. Polly spricht Text. Transcribe wandelt Sprache in Text um.
- **Annehmen, Bedrock trainiere Modelle von Grund auf neu.** Der Dienst bietet Zugriff auf bestehende Foundation Models, die Sie anpassen können.
- **Comprehend mit Textract verwechseln.** Textract extrahiert Text aus Dokumenten. Comprehend erkennt Bedeutung im Text.
- **Davon ausgehen, dass KI-Ergebnisse keine Prüfung benötigen.** Behalten Sie bei Entscheidungen mit Auswirkungen auf Kunden einen Menschen im Prozess.

## Prüfungsschwerpunkt

- Eine Geschäftsaufgabe einem vorgefertigten KI-Dienst wie Textract, Comprehend, Rekognition, Lex, Polly, Transcribe oder Translate zuordnen.
- Wissen, dass SageMaker AI zum Entwickeln, Trainieren und Bereitstellen eigener Modelle dient.
- Amazon Bedrock als Dienst für Foundation Models und Anwendungen mit generativer KI erkennen.
- Amazon Q als generativen KI-Assistenten für Entwickler und Geschäftsanwender identifizieren.
- Verstehen, dass KI-Dienste keine ML-Expertise erfordern, SageMaker AI hingegen schon.

## Zusammenfassung

- AWS-KI-Dienste stellen trainierte Modelle über APIs für Dokumente, Text, Bilder, Sprache und Chat bereit.
- Textract liest Dokumente, Comprehend analysiert Text, Rekognition analysiert Bilder und Videos.
- Lex erstellt Chatbots; Polly spricht; Transcribe hört zu; Translate übersetzt.
- SageMaker AI entwickelt, trainiert und stellt eigene Modelle bereit.
- Bedrock bietet Zugriff auf Foundation Models; Amazon Q ist der generative KI-Assistent.
