---
id: ccsp-l-3.3
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-3.3
lang: de
title: Analyse von Risiken für Cloud-Infrastruktur und -Plattformen
summary: 'Wie Cloud-Infrastrukturrisiken bewertet werden: Risikoidentifikation und -analyse, cloudspezifische Schwachstellen, Bedrohungen und
  Angriffe wie Fehlkonfigurationen, Kontoübernahmen und unsichere APIs sowie Strategien zur Risikobehandlung.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
  title: NIST SP 800-30 Rev. 1, Guide for Conducting Risk Assessments
  checked: 2026-11-24
  expect:
  - risk assessment
- url: https://attack.mitre.org/matrices/enterprise/cloud/
  title: MITRE ATT&CK Cloud Matrix
  checked: 2026-11-24
  expect:
  - cloud
- url: https://www.first.org/cvss/
  title: FIRST CVSS
  checked: 2026-11-24
  expect:
  - common vulnerability scoring system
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
Der Risikoausschuss eines Online-Händlers verlangt vor der Hauptsaison eine Risikobewertung der Cloud-Plattform. Die vorherige Bewertung war eine Tabelle allgemeiner Risiken aus einer Vorlage. Der neue CISO wünscht eine Bewertung, die genau die cloudspezifischen Bedrohungen identifiziert, die für dieses Unternehmen relevant sind, deren Eintrittswahrscheinlichkeit und Auswirkung abschätzt sowie Maßnahmen mit Verantwortlichen und Kosten empfiehlt. Die Cloud-Security-Leitung muss diese Bewertung durchführen.
:::

## Was Sie wissen müssen

### Schritte der Risikobewertung

NIST SP 800-30 beschreibt die Risikobewertung: Vorbereiten (Geltungsbereich, Annahmen, Quellen), Durchführen (Identifizieren von Bedrohungsquellen und -ereignissen, Identifizieren von Schwachstellen und begünstigenden Bedingungen, Bestimmen der Eintrittswahrscheinlichkeit, Bestimmen der Auswirkung, Bestimmen des Risikos), Ergebnisse kommunizieren und die Bewertung fortlaufend pflegen.

- **Risikoidentifikation**: Auflisten von Assets (Daten, Dienste, Identitäten), Bedrohungen (wer oder was Schaden verursachen könnte) und Schwachstellen (Schwächen, die ausgenutzt werden könnten).
- **Risikoanalyse**: Schätzen von Eintrittswahrscheinlichkeit und Auswirkung, **qualitativ** (hoch, mittel, niedrig) oder **quantitativ** (Single Loss Expectancy, Annualized Rate of Occurrence, Annualized Loss Expectancy: ALE = SLE x ARO).

### Cloud-Schwachstellen, Bedrohungen und Angriffe

| Kategorie | Beispiele | Typischer Angriff |
|---|---|---|
| Fehlkonfiguration | Öffentlicher Speicher, offene Security Groups, deaktivierte Protokollierung | Datenoffenlegung, unbefugter Zugriff |
| Identitätsschwächen | Keine MFA, überprivilegierte Rollen, langlebige Schlüssel | Kontoübernahme, Rechteausweitung |
| Unsichere Schnittstellen und APIs | Schwache Authentifizierung, fehlende Rate-Limits | Data Scraping, Missbrauch |
| Unzureichende Sichtbarkeit | Fehlende Protokolle oder Alarme | Unentdecktes Eindringen |
| Probleme geteilter Technologien | Hypervisor- oder CPU-Schwachstellen | Mandantenübergreifende Angriffe (selten) |
| Lieferkette | Kompromittierte Images, Bibliotheken, SaaS-Integrationen | Schadcode in Deployments |
| Insider-Bedrohungen | Missbrauch durch Kunden- oder Provider-Personal | Datendiebstahl |
| Denial of Service | Volumetrische oder Anwendungsfluten; auch Kostenerschöpfung | Ausfall, finanzieller Verlust |
| Ressourcenmissbrauch | Krypto-Mining in kompromittierten Konten | Unerwartete Kosten |

Die MITRE ATT&CK Cloud Matrix dokumentiert reale Angreifertechniken gegen Cloud-Plattformen (zum Beispiel gültige Konten, Modifizieren von Cloud-Compute-Infrastruktur, Daten aus Cloud-Speicher) und eignet sich gut für szenariobasierte Analysen. **CVSS**-Werte helfen bei der Bewertung der technischen Schwachstellenschwere, aber das tatsächliche Risiko hängt auch von Exposition und geschäftlicher Auswirkung ab.

### Strategien zur Risikobehandlung

- **Vermeiden (Avoid)**: die riskante Aktivität einstellen (keine Kartennummern speichern).
- **Mindern (Mitigate/Reduce)**: Kontrollen hinzufügen, um Eintrittswahrscheinlichkeit oder Auswirkung zu senken.
- **Übertragen oder Teilen (Transfer/Share)**: finanzielle Auswirkungen auf eine andere Partei verlagern (Versicherung, Verträge mit Providern).
- **Akzeptieren (Accept)**: das Risiko innerhalb der Risikobereitschaft bewusst akzeptieren, dokumentiert durch eine befugte verantwortliche Person.

Die Wahl hängt von der Risikobereitschaft, den Kosten der Kontrollen und dem Restrisiko ab. Jede Maßnahme hat eine verantwortliche Person und ein Fälligkeitsdatum, und akzeptierte Risiken werden überprüft.

### Bedrohungsmodellierung der Cloud-Landschaft

Eine strukturierte Methode zur Risikoidentifikation ist die Modellierung von Angriffen auf die Umgebung. Beginnen Sie bei dem, was Angreifer wollen (Kundendaten, Zahlungsflüsse, Rechenleistung für Mining, Betriebsunterbrechung), und listen Sie auf, wie sie dorthin gelangen könnten: Phishing gegen einen Administrator, Finden eines geleakten API-Schlüssels, Ausnutzen einer öffentlichen Anwendung, Missbrauch einer SaaS-Integration oder Kompromittierung einer CI-Pipeline. Halten Sie für jeden Pfad fest, welche Kontrollen ihn stoppen oder erkennen würden und wie hoch Ihr Vertrauen in deren Wirksamkeit ist. Techniken aus MITRE ATT&CK liefern eine Checkliste realer Methoden. Dieser Ansatz liefert unternehmensspezifische Risiken und deckt Single Points of Failure auf, etwa eine einzelne Administratorgruppe, die die gesamte Protokollierung deaktivieren kann.

### Kommunikation von Risiken

Risikoausschüsse entscheiden über Budget und Prioritäten. Stellen Sie jedes Top-Risiko mit einem kurzen Szenario, seiner Bewertung, der vorgeschlagenen Behandlung, den Kosten, dem Restrisiko und der verantwortlichen Person vor. Verwenden Sie über die Zeit hinweg dieselbe Skala, damit Mitglieder erkennen, ob das Risiko sinkt.

## So funktioniert es in der Praxis

Die Bewertung der Leitung für den Händler (Auszug):

| Risiko | Wahrscheinlichkeit | Auswirkung | Bewertung | Behandlung | Verantwortlich |
|---|---|---|---|---|---|
| Gestohlene Admin-Zugangsdaten gegen Management-Ebene genutzt | Mittel | Sehr hoch | Hoch | Mindern: Phishing-resistente MFA, JIT-Admin, Alarmierung | CISO |
| Öffentliche Exposition von Kundenexporten im Object Storage | Mittel | Hoch | Hoch | Mindern: öffentlichen Zugriff per Richtlinie blockieren, Posture Monitoring | Cloud-Plattform-Leitung |
| DDoS während der Hauptsaison | Mittel | Hoch | Hoch | Mindern und übertragen: Provider-DDoS-Schutz, CDN, Cyberversicherung | Leitung E-Commerce |
| Kompromittiertes Drittanbieter-JavaScript beim Checkout | Niedrig | Sehr hoch | Mittel | Mindern: Subresource Integrity, Content Security Policy, Lieferantenprüfung | Web-Leitung |
| Regionaler Provider-Ausfall | Niedrig | Hoch | Mittel | Mindern: Multi-Region für Checkout; akzeptieren für Analytics | CTO |
| Krypto-Mining über geleakten API-Schlüssel | Mittel | Mittel | Mittel | Mindern: keine langlebigen Schlüssel, Budget-Anomalie-Alarme | Plattform-Leitung |

Quantitatives Beispiel für das Risiko der Speicherexposition:

```
SLE (Kosten pro Vorfall: Benachrichtigung, Bußgelder, Reaktion) = 400,000 EUR
ARO (geschätzte Vorfälle pro Jahr ohne neue Kontrollen) = 0.3
ALE = 400,000 x 0.3 = 120,000 EUR pro Jahr
Kosten der Kontrollen (Richtlinie, Monitoring-Tool, Personalzeit) = 35,000 EUR pro Jahr
ALE nach Kontrollen (ARO 0.03) = 12,000 EUR -> Nettonutzen etwa 73,000 EUR pro Jahr
```

Der Ausschuss genehmigt die Minderungsmaßnahmen, schließt eine zusätzliche Cyberversicherung für DDoS-bedingte Verluste ab und akzeptiert Single-Region-Analytics mit einem Überprüfungsdatum.

### Die Bewertung aktuell halten

Cloud-Umgebungen ändern sich wöchentlich. Aktualisieren Sie das Risikoregister bei größeren Architekturänderungen, neuen Diensten, neuen Bedrohungen (wie einer neu ausgenutzten Schwachstellenklasse) oder Vorfällen, und überprüfen Sie es mindestens vierteljährlich. Verknüpfen Sie Risiken mit den Kontrollen und dem Monitoring, die sie überwachen, damit der Ausschuss sieht, ob das Risiko steigt oder sinkt.

### Praxisbeispiel: Risikoentscheidung

Ein Cloud-Risikoeintrag sollte ein plausibles Ereignis im Zusammenhang mit einem bestimmten Wirtschaftsgut und Geschäftsprozess beschreiben. Eine zu weit gefasste Rolle könnte beispielsweise einem regulären Bedienerkonto erlauben, eine Speicherregelung in der Produktionsumgebung zu ändern. Die Bewertung hält die gefährdeten Daten, vorhandene Schutzmaßnahmen, die Begründung der Eintrittswahrscheinlichkeit sowie betriebliche oder regulatorische Auswirkungen fest. Bestätigte Tatsachen müssen von Annahmen unterschieden werden. Ein Schweregrad aus einer technischen Quelle kann in die Analyse einfließen, bestimmt für sich allein aber nicht das Geschäftsrisiko der Organisation. Der Risikoverantwortliche vergleicht Maßnahmenoptionen, schätzt das verbleibende Risiko ein und holt, wenn eine Risikoakzeptanz angemessen ist, die Zustimmung einer entsprechend befugten Person ein. Für Maßnahmen müssen eine Frist und ein Messwert festgelegt werden, anhand dessen sich feststellen lässt, ob die Gefährdung zurückgegangen ist. Nach Architekturänderungen, Vorfällen oder wesentlichen Änderungen beim Anbieter wird das Register erneut geprüft. So wird die Bewertung zu einer Entscheidungsgrundlage für Finanzierung und Rechenschaftspflicht statt zu einer statischen Sammlung allgemeiner Bedrohungen.

:::predict Eine Speicherverwaltungskraft kann eine Zugriffsregel für die Produktionsumgebung ändern, obwohl die Rolle nur Inventarzugriff benötigt. Welches Risiko gehört ins Register?
Erfassen Sie die Möglichkeit, dass eine unbefugte Änderung der Regel Kundendaten offenlegt. Benennen Sie den betroffenen Geschäftsprozess, die geltenden Genehmigungskontrollen, die plausiblen Auswirkungen und die verantwortliche Person. Prüfen Sie eine enger gefasste Rolle anhand des Inventarablaufs, bewerten Sie anschließend die Gefährdung erneut und dokumentieren Sie, wer ein verbleibendes Risiko genehmigen darf.
:::

```oca-lab
{
  "id": "ccsp-3-3-review",
  "type": "branch",
  "title": "Zu weitreichende Speicherberechtigungen behandeln",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Eine Inventarrolle kann eine Speicherregel in der Produktionsumgebung bearbeiten. Welche Maßnahme verringert diese Gefährdung unmittelbar?",
      "choices": [
        {
          "label": "Prüfen Sie eine Rolle mit Lesezugriff anhand der erforderlichen Inventaraufgaben.",
          "verdict": "best",
          "outcome": "Die nicht benötigte Berechtigung zum Ändern kann entfernt werden.",
          "explain": "Ein erfolgreicher Inventartest stützt die Einschränkung des Zugriffs, während die Aufgabe weiterhin ausgeführt werden kann.",
          "next": "second"
        },
        {
          "label": "Erhöhen Sie den Risikowert und belassen Sie die Berechtigung.",
          "verdict": "avoid",
          "outcome": "Die Regel kann weiterhin geändert werden.",
          "explain": "Ein Wert dokumentiert eine Bewertung, ändert aber nicht die erteilte Zugriffsberechtigung."
        }
      ]
    },
    "second": {
      "prompt": "Nach der Rollenänderung erlaubt eine Support-Ausnahme weiterhin für begrenzte Zeit Bearbeitungen. Wer sollte entscheiden, ob das verbleibende Risiko tragbar ist?",
      "choices": [
        {
          "label": "Lassen Sie die technische Fachkraft, die den Antrag gestellt hat, den dauerhaften Zugriff genehmigen.",
          "verdict": "avoid",
          "outcome": "Der vorübergehende Umfang und die Rechenschaftspflicht gehen verloren.",
          "explain": "Wer eine Ausnahme beantragt, erhält dadurch nicht die Befugnis, das Risiko zu akzeptieren."
        },
        {
          "label": "Legen Sie Umfang, Ablaufzeitpunkt und Kontrollnachweise der befugten Risikoverantwortlichen vor.",
          "verdict": "best",
          "outcome": "Eine klar begrenzte Entscheidung kann dokumentiert werden.",
          "explain": "Die verantwortliche Person benötigt Angaben zu den verbleibenden Auswirkungen und zur Dauer, um die Ausnahme beurteilen zu können."
        }
      ]
    }
  },
  "prompt": "Eine Speicherverwaltungskraft kann eine Zugriffsregel für die Produktionsumgebung ändern, obwohl die Rolle nur Inventarzugriff benötigt. Welches Risiko gehört ins Register?"
}
```

:::warning Häufige Fehler
- **Allgemeine Risikolisten.** Sie verfehlen, was für das Unternehmen zählt. Stützen Sie Risiken auf reale Assets und Bedrohungen.
- **Management-Ebene und Identitäten ignorieren.** Sie sind die häufigsten Angriffspfade. Bewerten Sie diese zuerst.
- **CVSS als einziges Maß.** Schweregrad ist nicht gleich Risiko. Beziehen Sie Exposition und geschäftliche Auswirkung ein.
- **Risiko ohne befugte verantwortliche Person akzeptieren.** Niemand übernimmt Rechenschaft. Dokumentieren Sie, wer akzeptiert hat und warum.
- **Keine Überprüfung.** Das Register veraltet. Überprüfen Sie es regelmäßig und nach Änderungen.
- **Versicherung als Ersatz für Kontrollen betrachten.** Eine Versicherung deckt Geld ab, nicht Reputation oder Daten. Kombinieren Sie sie mit Risikominderung.
:::

:::exam-lens Prüfungsschwerpunkt
- Durchführen von Risikoidentifikation und -analyse, qualitativ und quantitativ (SLE, ARO, ALE).
- Erkennen cloudspezifischer Schwachstellen, Bedrohungen und Angriffe.
- Auswählen der Risikobehandlung: Vermeiden, Mindern, Übertragen oder Teilen, Akzeptieren.
- Pflegen des Risikoregisters mit Verantwortlichen und regelmäßigen Überprüfungen.
:::

## Zusammenfassung

- Die Risikobewertung identifiziert Assets, Bedrohungen und Schwachstellen und schätzt anschließend Wahrscheinlichkeit und Auswirkung.
- Cloud-Risiken konzentrieren sich auf Fehlkonfigurationen, Identitäten, APIs, Sichtbarkeit und Lieferkette.
- ALE = SLE x ARO unterstützt Kosten-Nutzen-Entscheidungen.
- Behandeln Sie Risiken durch Vermeidung, Minderung, Übertragung oder Akzeptanz.
- Halten Sie die Bewertung aktuell, während sich die Cloud-Landschaft verändert.
