---
id: ccsp-l-2.9
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-2.9
lang: de
title: Schutz von KI- und ML-Daten sowie -Modellen
summary: 'Wie Sie Daten und Modelle in KI- und ML-Systemen in der Cloud schützen: Datenschutz für Datensätze und Modelle, Governance für Trainingsdaten,
  Modellsicherheit durch Validierung und Verifizierung, Bedrohungen durch Poisoning und Extraktion sowie Kontrollen für KI-Pipelines.'
origin: ai-draft
sources:
- url: https://www.nist.gov/itl/ai-risk-management-framework
  title: NIST AI Risk Management Framework
  checked: 2026-11-24
  expect:
  - ai risk management framework
- url: https://genai.owasp.org/llm-top-10/
  title: OWASP Top 10 for LLM Applications
  checked: 2026-11-24
  expect:
  - llm
- url: https://csrc.nist.gov/pubs/sp/800/188/final
  title: NIST SP 800-188, De-Identifying Government Data Sets
  checked: 2026-11-24
  expect:
  - de-identif
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Szenario
Ein Krankenversicherer trainiert ein Modell zur Betrugserkennung bei Leistungsanträgen auf fünf Jahren Antragsdaten in einer Cloud-ML-Plattform und passt ein Sprachmodell mithilfe von Transkripten aus dem Kundenservice an, um Mitarbeitende zu unterstützen. Die Datenschutzbeauftragte fragt, ob Kundendaten aus den Modellen extrahiert werden können, das Sicherheitsteam befürchtet Manipulationen der Trainingsdaten, um Betrug unsichtbar zu machen, und Prüfer wollen wissen, wie Modelle vor dem Einsatz validiert werden. Der Cloud-Sicherheitsmanager muss Schutzmaßnahmen für KI-Datensätze und -Modelle entwerfen.
:::

## Was Sie wissen müssen

### Datenschutz für Datensätze

Trainingsdaten enthalten häufig personenbezogene oder vertrauliche Informationen. Kontrollen:

- **Minimierung**: Verwenden Sie nur die für den Zweck des Modells benötigten Felder.
- **De-Identifizierung**: Pseudonymisieren oder entfernen Sie direkte Identifikatoren, verallgemeinern Sie Quasi-Identifikatoren und bewerten Sie das Re-Identifizierungsrisiko (NIST SP 800-188 beschreibt Methoden).
- **Zweck und Rechtsgrundlage**: Die Nutzung von Kundendaten zum Trainieren von Modellen muss mit dem Erhebungszweck und den Datenschutzhinweisen vereinbar sein.
- **Zugriffskontrolle und Trennung**: Trainingsdaten in dedizierten, eingeschränkten Projekten; keine Kopien auf Notebooks oder Laptops.
- **Aufbewahrung**: Trainings-Snapshots nur so lange aufbewahren, wie es für Reproduzierbarkeit und Audit erforderlich ist, danach löschen.

### Modelldatenschutz

Modelle können Trainingsdaten preisgeben:

- **Membership Inference**: Ein Angreifer ermittelt, ob der Datensatz einer Person im Trainingssatz enthalten war.
- **Model Inversion und Extraktion**: Rekonstruktion von Trainingsbeispielen oder Kopieren des Modells durch viele Abfragen.
- **Memorization in Sprachmodellen**: Modelle können sensiblen Text aus den Trainingsdaten in Antworten wiedergeben.

Gegenmaßnahmen umfassen das Entfernen sensibler Daten vor dem Training, datenschutzschonende Verfahren wie Differential Privacy, wo geeignet, Begrenzung der Abfrageraten und der Detailtiefe von Ausgaben, Ausgabefilterung auf sensible Daten sowie Zugriffskontrollen auf Modell-Endpunkten.

### Sicherheit von Datensätzen und Modellen

- **Data Poisoning**: Manipulierte Trainingsdaten verändern das Modellverhalten (etwa sodass bestimmte Betrugsmuster normal wirken). Schützen Sie Daten-Pipelines, verfolgen Sie Data Lineage nach, validieren Sie Datenqualität und Verteilungen und beschränken Sie, wer Trainingsdaten ändern darf.
- **Model Tampering**: Ersetzen oder Verändern von Modelldateien. Speichern Sie Modelle in Registries mit Zugriffskontrolle, Versionierung und Integritätsprüfungen (Hashes, Signaturen).
- **Lieferkette**: Vortrainierte Modelle und Bibliotheken von Drittanbietern können Schwachstellen oder Hintertüren enthalten. Nutzen Sie vertrauenswürdige Quellen, scannen Sie Artefakte und dokumentieren Sie die Herkunft.
- **Validierung und Verifizierung**: Bewerten Sie Modelle auf zurückgehaltenen Testdaten, testen Sie auf Bias und Robustheit, verifizieren Sie vor dem Deployment gegen Anforderungen und überwachen Sie anschließend auf Drift.

Die OWASP Top 10 for LLM Applications führen verwandte Risiken auf, etwa die Offenlegung sensibler Informationen, Data und Model Poisoning sowie Schwächen in der Lieferkette. Das NIST AI RMF strukturiert die Governance dieser Risiken.

### Kontrollen in der KI-Pipeline

| Phase | Kontrollen |
|---|---|
| Datenerhebung | Minimierung, Einwilligungs- und Zweckprüfung, Klassifizierung |
| Datenvorbereitung | De-Identifizierung, Lineage, Qualitäts- und Poisoning-Prüfungen |
| Training | Isolierte Umgebungen, Dienstkonten mit minimalen Rechten, protokollierte Läufe |
| Modell-Registry | Versionierung, Signaturen, Genehmigungs-Workflow |
| Bereitstellung | Zugriffskontrolle an Endpunkten, Ratenbegrenzung, Ausgabefilterung |
| Überwachung | Drift, Missbrauchserkennung, Protokollierung von Ein- und Ausgaben mit Datenschutzkontrollen |

### Governance von KI-Daten

Behandeln Sie KI-Datensätze als gesteuerte Assets mit Eigentümern, Klassifizierungen und Genehmigungen. Verlangen Sie, bevor ein Team einen Datensatz für das Training nutzt, eine kurze Anfrage, die den Zweck, die verwendeten Felder, die Rechtsgrundlage für personenbezogene Daten, die angewendete De-Identifizierung, die Aufbewahrungsfrist der Trainingskopie sowie den Kreis der Zugriffsberechtigten nennt. Dateneigentümer und Datenschutzteam genehmigen dies. Führen Sie ein Register, das Datensätze mit den darauf trainierten Modellen verknüpft, damit Sie bei einem Löschantrag einer betroffenen Person oder bei Feststellung von Bias oder Poisoning wissen, welche Modelle betroffen sind und gegebenenfalls neu trainiert werden müssen. Die Funktionen „Map“ und „Govern“ des NIST AI RMF unterstützen eine solche Bestandsführung und Rechenschaftspflicht.

### KI-Dienste von Drittanbietern

Wenn Daten an einen externen Modellanbieter gesendet werden, prüfen Sie dessen Bedingungen: ob Eingaben für das Training genutzt werden, wo die Daten verarbeitet werden, wie lange sie gespeichert bleiben und wer darauf zugreifen kann. Bevorzugen Sie Enterprise-Angebote mit vertraglichen Zusicherungen, regionaler Verarbeitung und ohne Training auf Kundendaten.

## So funktioniert es in der Praxis

Das Konzept des Managers:

1. **Antragsdaten**: Trainingsextrakte entfernen Namen, Adressen und Policennummern; Mitglieds-IDs werden durch Keyed Pseudonyms ersetzt; Daten werden auf den Monat verallgemeinert. Extrakte liegen in einem eingeschränkten ML-Projekt; Notebooks laufen in verwalteten Workbenches ohne Download-Berechtigung.
2. **Transkripte für den Service-Assistenten**: Ein Vorverarbeitungsjob entfernt Namen, Telefonnummern, Kontonummern und Gesundheitsdetails mithilfe automatisierter Erkennung, gefolgt von einer manuellen Prüfung einer Stichprobe. Das feinabgestimmte Modell wird mit Prompts getestet, die auf die Herausgabe personenbezogener Daten abzielen.
3. **Schutz vor Poisoning**: Trainingsdaten werden aus versionierten, schreibgeschützten Snapshots gelesen; Änderungen an der Feature-Pipeline für Anträge erfordern ein Code-Review; Datenvalidierungsprüfungen vergleichen Verteilungen mit früheren Snapshots und blockieren das Training bei großen unerklärten Abweichungen.
4. **Modell-Registry**: Modelle werden nach der Bewertung signiert; ein Deployment erfolgt ausschließlich aus der Registry; jedes Modell besitzt eine Model Card mit Datenquellen, Verwendungszweck, Bewertungsergebnissen und bekannten Grenzen.
5. **Endpunkte**: Das Betrugsmodell ist ausschließlich intern erreichbar; der Service-Assistent besitzt Ratenbegrenzungen je Benutzer sowie Ausgabefilter für Muster personenbezogener Daten.

Datenvalidierungsprüfung (vereinfacht):

```
Prüfung: claims_training_snapshot_2026_11
- row_count innerhalb von 5 % des vorherigen Snapshots: PASS (1,842,110 vs 1,815,402)
- fraud_label_rate innerhalb von 0,5 Punkten des 12-Monats-Durchschnitts: FAIL (2.1% vs 4.3%)
Aktion: Training blockiert; Data-Engineering-Ticket eröffnet zur Erklärung des Label-Rückgangs
```

Die fehlgeschlagene Prüfung deckt einen Fehler auf, durch den der Import bestätigter Betrugslabels gestoppt worden war, was zu einem schwächeren Modell geführt hätte.

### Rechenschaftspflicht bei KI-Entscheidungen

Wenn Modelle Entscheidungen über Menschen unterstützen (Leistungsanträge, Kreditvergabe, Einstellungen), können Vorschriften Erklärungen, menschliche Überprüfung und Nachweise verlangen. Bewahren Sie die Verknüpfung zwischen jeder Entscheidung, der Modellversion, ihren Eingaben und dem menschlichen Prüfer auf und testen Sie regelmäßig auf unfaire Ergebnisse über Gruppen hinweg.

### Praxisbeispiel: Steuerung eines KI-Service

Eine Abteilung schlägt ein gehostetes Sprachmodell vor, um Supporttickets zusammenzufassen. Vor der Genehmigung dokumentiert die Serviceverantwortung, welche Daten in das Modell eingehen, ob Eingaben oder Ausgaben aufbewahrt werden, wer darauf zugreifen kann und ob der Anbieter sie für weitere Zwecke nutzt. Das Team bewertet die geschäftliche Aufgabe und entscheidet, ob ein kleinerer Datensatz genügt. Namen, Kontonummern und Geheimnisse dürfen nicht allein deshalb übermittelt werden, weil die Oberfläche sie annimmt. Vertragsbedingungen, regionale Verarbeitung, Löschverhalten und Zuständigkeiten bei Vorfällen müssen von den zuständigen Personen geprüft werden. Für den Service sind eine namentlich festgelegte geschäftlich verantwortliche Person, ein technischer Kontakt und ein Meldeweg für unerwartete Ausgaben oder Offenlegungen erforderlich. Die Bewertung sollte repräsentative, aber genehmigte Daten verwenden und bei folgenreichen Entscheidungen eine menschliche Prüfung vorsehen. Zur Überwachung gehören Änderungen an den Anbieterbedingungen und am Modellverhalten. Ein Pilotversuch ist durch Zweck, Nutzende, Dauer und messbare Abbruchkriterien begrenzt, damit aus einem praktischen Versuch kein unkontrollierter Datenweg wird.

:::predict Ein Supportteam entfernt Namen, bevor es Tickettext an einen KI-Service übermittelt, doch Anhänge enthalten Kundennummern. Was muss vor dem Pilotversuch geändert werden?
Die Anhänge ausschließen, bis das Team ihre Felder erfasst und genehmigt hat. Die tatsächliche Anfrage mit synthetischen Tickets testen, die entstehenden Protokolle prüfen und die Aufbewahrungs- und Zugriffsbedingungen des Anbieters kontrollieren. Ein bereinigtes Textfeld sagt nichts darüber aus, welche Dateien es begleiten.
:::

:::warning Häufige Fehler
- **Standardmäßig auf rohen personenbezogenen Daten trainieren.** Modelle können sie sich merken und preisgeben. Minimieren und de-identifizieren Sie zuerst.
- **Keine Lineage.** Manipulierte oder fehlerhafte Daten lassen sich nicht zurückverfolgen. Versionieren Sie Datensätze und erfassen Sie die Lineage.
- **Modelle ohne Integritätskontrollen speichern.** Manipulierte Modelle können bereitgestellt werden. Nutzen Sie signierte Modelle in Registries.
- **Öffentliche Endpunkte ohne Ratenbegrenzung.** Extraktions- und Inferenzangriffe werden leicht möglich. Begrenzen und überwachen Sie Abfragen.
- **Drittanbieter-Modellen blind vertrauen.** Daraus folgen Lieferkettenrisiken. Prüfen Sie Quellen und scannen Sie Artefakte.
- **Validierung nur auf Genauigkeit.** Probleme bei Bias und Robustheit bleiben bestehen. Testen Sie breit.
:::

:::exam-lens Prüfungsschwerpunkt
- Datenschutz von KI-Datensätzen schützen: Minimierung, De-Identifizierung, Zweckbindung.
- Bedrohungen für den Modelldatenschutz erkennen: Membership Inference, Inversion, Extraktion, Memorization.
- Vor Poisoning und Manipulation durch Lineage, Validierung, Registries und Signaturen schützen.
- Kontrollen entlang der KI-Pipeline anwenden sowie Modelle vor der Nutzung validieren und verifizieren.
:::

## Zusammenfassung

- Trainingsdaten erfordern Minimierung, De-Identifizierung und strenge Zugriffskontrolle.
- Modelle können Daten preisgeben; begrenzen Sie, was hineingeht und was herauskommt.
- Lineage und Validierung schützen vor Poisoning.
- Registries mit Signaturen schützen Modelle vor Manipulation.
- Validieren, dokumentieren und überwachen Sie Modelle über ihren gesamten Lebenszyklus.
