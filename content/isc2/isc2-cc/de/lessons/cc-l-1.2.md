---
id: cc-l-1.2
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-1.2]
lang: de
title: 'Risikomanagement: Assets, Bedrohungen, Schwachstellen, Eintrittswahrscheinlichkeit, Auswirkung und Behandlung'
summary: Das Vokabular des Risikos (Asset, Bedrohung, Schwachstelle, Eintrittswahrscheinlichkeit, Auswirkung), wie eine einfache qualitative Risikobewertung funktioniert, die vier Möglichkeiten zur Risikobehandlung und wie Risikoappetit und Risikotoleranz die Auswahl leiten.
sources:
  - url: https://csrc.nist.gov/glossary/term/risk
    title: "Risk (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["risk"]
  - url: https://csrc.nist.gov/glossary/term/risk_assessment
    title: "Risk assessment (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["risk assessment"]
  - url: https://csrc.nist.gov/glossary/term/risk_tolerance
    title: "Risk tolerance (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["risk tolerance"]
  - url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
    title: "SP 800-30 Rev. 1, Guide for Conducting Risk Assessments (NIST)"
    checked: 2026-12-23
    expect: ["risk assessments"]
---

:::brief Ungepatchter Server erzwingt eine dokumentierte Risikoentscheidung
Eine regionale Bäckereikette mit 12 Filialen nimmt Online-Bestellungen über einen Webshop entgegen, der auf einem einzigen gemieteten Server läuft. Der Inhaber verfügt über ein kleines IT-Budget und hat eine lange Liste von Sorgen aus einem aktuellen Branchennewsletter: Ransomware, Kartenbetrug, ein Brand in der Zentrale, ein unzufriedener Mitarbeiter, ein ausfallender Laptop. Die neue IT-Koordinatorin kann nicht alles gleichzeitig beheben. Sie soll für die nächste Geschäftsleitungssitzung eine priorisierte Liste erstellen: Welche Risiken sind am wichtigsten, und was soll bei jedem einzelnen unternommen werden?
:::

## Assets, Bedrohungen, Schwachstellen, Wahrscheinlichkeit und Auswirkung verbinden

### Das Vokabular des Risikos

- **Asset (Schutzgut)**: alles, was für die Organisation von Wert ist. Daten (Kundenbestellungen, Rezepte), Systeme (der Webshop-Server), Personen, Gebäude, Reputation.
- **Bedrohung (Threat)**: alles, was einem Asset Schaden zufügen könnte. Bedrohungsquellen können vorsätzlich (Kriminelle, Innentäter), versehentlich (ein Mitarbeiterfehler), strukturell (Hardwareausfall) oder umweltbedingt (Feuer, Überschwemmung) sein.
- **Schwachstelle (Vulnerability)**: eine Schwäche, die eine Bedrohung ausnutzen könnte. Ein ungepatchter Webserver, ein schwaches Passwort, fehlende Backups, ein Serverraum ohne Feuerlöschanlage.
- **Eintrittswahrscheinlichkeit (Likelihood)**: wie wahrscheinlich es ist, dass eine Bedrohung in einem bestimmten Zeitraum eine Schwachstelle ausnutzt.
- **Auswirkung (Impact)**: wie groß der Schaden ist, wenn es dazu kommt, gemessen in Geld, Ausfallzeit, rechtlichen Strafen oder Reputationsverlust.
- **Risiko (Risk)**: die Kombination aus Eintrittswahrscheinlichkeit und Auswirkung. NIST beschreibt Risiko als Maß dafür, wie stark eine Einheit durch ein potenzielles Ereignis bedroht ist, als Funktion von Auswirkung und Eintrittswahrscheinlichkeit.

Eine Bedrohung ohne passende Schwachstelle oder eine Schwachstelle, die keine Bedrohung erreichen kann, ergibt ein geringes Risiko. Risiko entsteht dort, wo beide auf ein wertvolles Asset treffen.

### Risikobewertung

Eine **Risikobewertung (Risk Assessment)** identifiziert, schätzt und priorisiert Risiken. Ein einfacher Ablauf:

1. **Assets identifizieren** und ihren Wert für das Unternehmen bestimmen.
2. **Bedrohungen und Schwachstellen** für jedes Asset identifizieren.
3. **Eintrittswahrscheinlichkeit und Auswirkung schätzen**, oft auf einer Skala wie niedrig, mittel, hoch.
4. **Risiko bestimmen**, indem beide Werte kombiniert werden, zum Beispiel in einer 3-mal-3- oder 5-mal-5-Matrix.
5. **Priorisieren**, damit die höchsten Risiken zuerst behandelt werden.

Bewertungen können **qualitativ** (Einstufungen wie hoch, mittel, niedrig; schnell und gut für kleine Teams geeignet) oder **quantitativ** sein (Geldbeträge wie der erwartete jährliche Verlust; präziser, erfordert aber gute Daten). Viele Organisationen verwenden eine Mischung aus beiden Verfahren.

### Risikobehandlung

Sobald ein Risiko bewertet wurde, entscheidet die Organisation, wie sie es behandelt. Es gibt vier klassische Optionen:

- **Mindern (Mitigate / Reduce)**: Kontrollen anwenden, um Eintrittswahrscheinlichkeit oder Auswirkung zu senken. Den Server patchen, MFA einführen, eine Feuerlöschanlage installieren.
- **Übertragen (Transfer / Share)**: einen Teil der finanziellen Auswirkung auf eine andere Partei verlagern, meist über eine **Versicherung** oder einen Vertrag. Das Risiko verschwindet dadurch nicht, und Reputationsschäden lassen sich in der Regel nicht übertragen.
- **Vermeiden (Avoid)**: die Aktivität beenden, die das Risiko erzeugt. Beispielsweise keine Kartennummern mehr speichern und stattdessen einen Zahlungsdienstleister nutzen.
- **Akzeptieren (Accept)**: das Risiko bewusst ohne weitere Maßnahmen in Kauf nehmen, weil die Behandlung mehr kostet als der erwartete Verlust oder das Risiko innerhalb der Toleranz liegt. Die Akzeptanz muss eine dokumentierte Entscheidung einer befugten Person sein, keine Nachlässigkeit.

Nach der Behandlung bleibt immer ein gewisses **Restrisiko (Residual Risk)** bestehen. Ziel ist es, dieses in akzeptable Grenzen zu bringen, nicht auf null.

### Risikoappetit und Risikotoleranz

- **Risikoappetit (Risk Appetite)**: das grundsätzliche Ausmaß und die Art von Risiko, die eine Organisation einzugehen oder zu tragen bereit ist, um ihre Ziele zu erreichen. Ein Startup hat möglicherweise einen hohen Risikoappetit, ein Krankenhaus einen niedrigen.
- **Risikotoleranz (Risk Tolerance)**: die akzeptable Abweichung für ein bestimmtes Ziel oder Risiko, etwa „nicht mehr als vier Stunden Webshop-Ausfall pro Quartal“.

Die Unternehmensleitung legt Appetit und Toleranz fest. Sicherheitsmitarbeitende nutzen sie, um zu entscheiden, welche Risiken behandelt werden müssen.

### Risikoregister und laufende Überprüfung

Ein **Risikoregister (Risk Register)** hält jedes Risiko mit Beschreibung, Verantwortlichem, Bewertungen, gewählter Behandlung und Status fest. Da sich Bedrohungen und Geschäftsprozesse weiterentwickeln, wird das Register regelmäßig überprüft und nicht nur einmal ausgefüllt.

### KI-Risiken

Neue KI-Tools fügen dem Register weitere Risiken hinzu: Mitarbeitende, die vertrauliche Rezepte in einen öffentlichen Chatbot einfügen, ein KI-Assistent, der falsche Entscheidungen bei Bestellungen trifft, oder ein Anbieter, der Kundendaten zum Trainieren seiner Modelle nutzt. Sie werden auf dieselbe Weise bewertet: Asset, Bedrohung, Schwachstelle, Eintrittswahrscheinlichkeit, Auswirkung.

### Wer ein Risiko verantwortet

Jedes Risiko im Register benötigt einen **Risikoverantwortlichen (Risk Owner)**: eine Führungskraft mit der Befugnis und dem Budget, über die Behandlung zu entscheiden. Sicherheitsmitarbeitende beraten und messen, aber der geschäftliche Eigentümer des Assets entscheidet. Wenn das Webshop-Risiko der Bäckerei als hoch eingestuft wird, trägt die Leitung des Online-Vertriebs die Verantwortung, nicht die IT-Koordinatorin.

```oca-lab
{
  "id": "cc-l-1-2-risk-treatment",
  "type": "branch",
  "title": "Risikobehandlung für einen exponierten Legacy-Dienst wählen",
  "prompt": "Eine Fachabteilung nutzt einen ungepatchten Berichtsserver mit bekannten Schwachstellen. Bewerten Sie die Handlungsoptionen.",
  "trademark": "Browser-Simulation gemäß dem ISC2 Certified in Cybersecurity (CC) Exam Outline. ISC2 und Certified in Cybersecurity sind Marken von ISC2, Inc. OpenCert Academy steht in keiner Verbindung zu ISC2.",
  "start": "assess",
  "nodes": {
    "assess": {
      "prompt": "Der Hersteller-Patch verzögert sich um 60 Tage. Welche Option senkt die Wahrscheinlichkeit sofort, ohne die Abrechnung zu stoppen?",
      "choices": [
        {
          "label": "Mitigieren durch Netzwerkisolierung, eingeschränkten Zugriff und verstärktes Monitoring",
          "next": "residual",
          "verdict": "best",
          "outcome": "Die Exposition sinkt, während der Betrieb in der Übergangszeit weiterläuft",
          "explain": "Mitigation nutzt kompensierende Kontrollen zur Senkung von Wahrscheinlichkeit oder Auswirkung."
        },
        {
          "label": "Das Risiko formlos ohne Freigabe der Leitung akzeptieren",
          "verdict": "avoid",
          "outcome": "Hohe Risiken bleiben undokumentiert und ungenehmigt bestehen",
          "explain": "Risikoakzeptanz erfordert eine formelle Freigabe durch autorisierte Führungskräfte."
        }
      ]
    },
    "residual": {
      "prompt": "Kompensierende Kontrollen sind aktiv, ein Restrisiko bleibt. Was muss das Team dokumentieren?",
      "choices": [
        {
          "label": "Restrisiko, Verantwortlichen und Überprüfungsdatum für den Patch dokumentieren",
          "verdict": "best",
          "outcome": "Die Leitung behält Restrisiko und Behebungsplan transparent im Blick",
          "explain": "Nach Kontrollen verbleibendes Restrisiko muss formell verfolgt werden."
        },
        {
          "label": "Das Risikoticket wegen der neuen Firewall-Regel dauerhaft schließen",
          "verdict": "avoid",
          "outcome": "Die Sichtbarkeit der ungepatchten Schwachstelle geht verloren",
          "explain": "Kompensierende Kontrollen ersetzen nicht die Überwachung und Behebung."
        }
      ]
    }
  }
}
```

## Risikobehandlungsoptionen und Restrisiko dokumentieren

Die IT-Koordinatorin erstellt ein kurzes Risikoregister für die Geschäftsleitung:

```text
ID  Asset             Bedrohung / Schwachstelle                           W   A   Risiko Behandlung
R1  Webshop-Server    Ransomware über ungepatchtes CMS, kein Offline-Backup H   H   Hoch   Mindern: Patchen, Offline-Backups, MFA
R2  Kartendaten       Betrug; Shop speichert Kartennummern                 M   H   Hoch   Vermeiden: Wechsel zu gehosteter Zahlungsseite
R3  Zentrale          Brand; keine externe Kopie der Buchhaltung           N   H   Mittel Mindern + Übertragen: Cloud-Backup, Versicherung
R4  Rezepte           Datenabfluss durch ausscheidende Mitarbeitende       N   M   Niedrig Mindern: Zugriff nach Need-to-know, Austritts-Checkliste
R5  Filial-Laptops    Hardwareausfall                                      M   N   Niedrig Akzeptieren: Ersatz-Laptop in jeder Region
R6  Bestelldaten      Mitarbeitende fügen Daten in öffentlichen KI-Chatbot M   M   Mittel Mindern: Richtlinie, freigegebenes KI-Tool
Verantwortlicher für jedes Risiko benannt; vierteljährliche Überprüfung
```

### Die Entscheidungen begründen

Die Geschäftsleitung fragt, warum bei Kartendaten „Vermeiden“ statt „Mindern“ gewählt wurde. Die Koordinatorin erklärt, dass die Absicherung gespeicherter Kartennummern nach Branchenstandards teuer wäre, während die Bäckerei bei einer gehosteten Zahlungsseite die Nummern gar nicht erst zu Gesicht bekommt. Das Risiko muss nicht verwaltet werden, weil die Aktivität entfällt. Bei den Laptops kostet ein Ersatzgerät pro Region weniger als jede weitere Kontrolle, sodass die Geschäftsleitung die Akzeptanz unterschreibt.

### Restrisiko

Selbst nach dem Patchen und der Einrichtung von Backups bleibt Ransomware möglich. Die Koordinatorin dokumentiert das Restrisiko als mittel, ergänzt eine Cyberversicherung und plant einen Wiederherstellungstest ein, um sicherzustellen, dass die Backups tatsächlich funktionieren.

### Das Register nachvollziehbar gestalten

Ein Risikoregister ist nur dann nützlich, wenn eine andere Führungskraft versteht, warum eine Bewertung und Behandlung gewählt wurden. Beim Server der Bäckerei werden zuerst Asset und Geschäftsservice erfasst, dann Bedrohung, Schwachstelle, betrachteter Zeitraum und möglicher Schaden. Ergänzen Sie Belege für die Eintrittswahrscheinlichkeit, etwa den Patchhinweis des Herstellers oder das Ergebnis des letzten Wiederherstellungstests. Trennen Sie beobachtete Tatsachen von Schätzungen. Eine hohe Auswirkung sollte eine konkrete Geschäftskonsequenz beschreiben, etwa einen nicht verfügbaren Bestellservice oder offengelegte Kundendaten, statt nur „ernst“ zu lauten.

Die verantwortliche Person dokumentiert anschließend Entscheidung und Restrisiko. Ist Netzisolierung eine vorläufige Maßnahme, solange ein Patch fehlt, halten Sie gesperrte Pfade, genehmigende Person, nächsten Prüftermin und Auslöser für eine frühere Prüfung fest. Ein Wiederherstellungstest prüft, ob die Backup-Kontrolle funktioniert. Eine Versicherung deckt nur bestimmte finanzielle Verluste ab; sie stellt den Dienst nicht wieder her und beseitigt die Schwachstelle nicht. Aktualisieren Sie das Register nach einer wesentlichen Systemänderung, einem fehlgeschlagenen Test, einem neuen Herstellerhinweis oder einer geschäftlichen Änderung, die den Wert des Assets verändert. So wird aus einer Rangliste ein belegter Entscheidungsdatensatz mit nächstem Schritt.

:::predict Ein Unternehmen schließt eine Cyberversicherung gegen Ransomware-Schäden ab. Welche Risikobehandlung ist das, und beseitigt sie die Schwachstelle?
Es handelt sich um Risikotransfer. Ein Teil des finanziellen Schadens wird verlagert, aber die zugrunde liegende Schwachstelle bleibt bestehen.
:::

:::warning Risikoakzeptanz nicht mit Ignorieren gleichsetzen
- **Bedrohung und Schwachstelle verwechseln.** Die Bedrohung ist der Angreifer oder das Ereignis. Die Schwachstelle ist die Schwäche.
- **Glauben, dass Übertragen das Risiko beseitigt.** Eine Versicherung deckt finanzielle Schäden ab, aber keine Reputationsverluste oder Ausfallzeiten.
- **Risiken stillschweigend akzeptieren.** Eine Akzeptanz muss eine dokumentierte Entscheidung einer befugten Person sein.
- **Null Risiko anstreben.** Ein Restrisiko bleibt immer bestehen.
- **Eine Bewertung einmal durchführen und nie aktualisieren.**
:::

:::exam-lens Passende Risikobehandlung zum Risikoappetit wählen
- Asset, Bedrohung, Schwachstelle, Eintrittswahrscheinlichkeit, Auswirkung und Risiko definieren.
- Die Schritte einer Risikobewertung sowie qualitative und quantitative Methoden beschreiben.
- Für ein Szenario zwischen Mindern, Übertragen, Vermeiden und Akzeptieren wählen.
- Risikoappetit, Risikotoleranz und Restrisiko erklären.

Wichtige Erkenntnisse:

- Risiko kombiniert Eintrittswahrscheinlichkeit und Auswirkung einer Bedrohung, die eine Schwachstelle in einem Asset ausnutzt.
- Bewertungen identifizieren, stufen ein und priorisieren Risiken.
- Die Behandlungsoptionen sind Mindern, Übertragen, Vermeiden und Akzeptieren.
- Appetit und Toleranz werden von der Unternehmensleitung festgelegt und bestimmen, welche Risiken Maßnahmen erfordern.
- Restrisiko bleibt bestehen und wird in einem Risikoregister nachverfolgt.
:::
