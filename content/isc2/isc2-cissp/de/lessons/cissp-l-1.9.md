---
id: cissp-l-1.9
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-1.9
lang: de
title: 'Risikomanagement: Identifikation, Bewertung, Reaktion, Kontrollen und Überwachung'
summary: Qualitative und quantitative Risikoanalyse, ALE, Risikoreaktionen, Kontrolltypen und Reifegrad sowie die in der Prüfung erwarteten Risikorahmenwerke.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
  title: SP 800-30 Rev. 1, Guide for Conducting Risk Assessments (NIST)
  checked: 2026-11-23
  expect:
  - risk assessment
- url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
  title: SP 800-37 Rev. 2, Risk Management Framework (NIST)
  checked: 2026-11-23
  expect:
  - risk management framework
- url: https://csrc.nist.gov/glossary/term/residual_risk
  title: Residual risk, glossary (NIST CSRC)
  checked: 2026-11-23
  expect:
  - residual risk
- url: https://csrc.nist.gov/glossary/term/risk_register
  title: Risk register, glossary (NIST CSRC)
  checked: 2026-11-23
  expect:
  - risk register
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
Ein regionaler Energieversorger steht kurz davor, seine Kundenabrechnungsplattform zu einem Cloud-Anbieter zu verlagern. Der Projektsponsor will einen Starttermin, der CFO will die finanzielle Risikoexposition kennen, das Compliance-Team sorgt sich um personenbezogene Daten und die Betriebsleitung um Ausfälle. Der Risikoausschuss des Vorstands bittet den Sicherheitsmanager um eine einseitige Übersicht: Was könnte schiefgehen, wie schlimm und wie wahrscheinlich ist es, welche Optionen gibt es, was kostet jede Option und welches Risiko verbleibt. Der Manager muss einen strukturierten Risikoprozess durchführen, statt lediglich eine Liste von Befürchtungen abzugeben.
:::

## Was Sie wissen müssen

### Grundvokabular

| Begriff | Bedeutung |
|---|---|
| Asset | Alles von Wert: Daten, Systeme, Menschen, Reputation |
| Bedrohung (Threat) | Eine potenzielle Schadensursache, etwa eine kriminelle Gruppierung, eine Überschwemmung oder ein Fehler |
| Schwachstelle (Vulnerability) | Eine Schwäche, die eine Bedrohung ausnutzen kann |
| Eintrittswahrscheinlichkeit (Likelihood) | Wie wahrscheinlich es ist, dass eine Bedrohung eine Schwachstelle ausnutzt |
| Auswirkung (Impact) | Das Ausmaß des Schadens, falls das Ereignis eintritt |
| Risiko | Kombination aus Eintrittswahrscheinlichkeit und Auswirkung für ein bestimmtes Asset und eine Bedrohung |
| Kontrolle (Gegenmaßnahme, Schutzmaßnahme) | Eine Maßnahme, die das Risiko reduziert |
| Inhärentes Risiko | Risiko vor Anwendung von Kontrollen |
| Restrisiko (Residual Risk) | Risiko, das nach Anwendung von Kontrollen verbleibt |
| Risikoappetit | Art und Umfang des Risikos, das die Leitung bereit ist einzugehen |
| Risikotoleranz | Die akzeptable Abweichung rund um den Risikoappetit für ein bestimmtes Ziel |
| Exposition | Die Betroffenheit gegenüber einem Verlust durch eine Bedrohung |

Das Risiko erreicht niemals null. Ziel ist es, das Risiko auf ein Niveau zu senken, das die Leitung akzeptiert hat.

### Der Risikomanagementprozess

NIST SP 800-37 und SP 800-30 beschreiben einen Lebenszyklus, der in seiner Struktur zu ISO 31000 passt.

1. **Rahmen festlegen (Frame)**: Umfang, Kontext, Risikoappetit, Annahmen und Methoden definieren.
2. **Identifizieren**: Assets, Bedrohungen und Schwachstellen auflisten.
3. **Bewerten (analysieren und evaluieren)**: Eintrittswahrscheinlichkeit und Auswirkung schätzen, Risiken priorisieren.
4. **Reagieren (behandeln)**: Für jedes Risiko eine Reaktion wählen.
5. **Überwachen und überprüfen**: Änderungen, Wirksamkeit von Kontrollen und neue Risiken verfolgen.

Der Prozess wiederholt sich. Neue Bedrohungen, Systeme und Geschäftspläne verändern das Bild.

### Bewertungsmethoden

- **Qualitativ**: Eintrittswahrscheinlichkeit und Auswirkung als niedrig, mittel und hoch oder auf einer Skala von 1 bis 5 bewerten und in einer Matrix darstellen. Schnell und leicht zu kommunizieren. Subjektiv.
- **Quantitativ**: Geldwerte und Wahrscheinlichkeiten zuweisen und dann den erwarteten Verlust berechnen. Präziser, wenn Daten vorliegen. Erfordert belastbare Eingangsgrößen.
- **Semiquantitativ**: Numerische Punktwerte mit definierten Wertebereichen.

Gängige quantitative Begriffe:

| Begriff | Formel oder Bedeutung |
|---|---|
| Asset Value (AV) | Wert des Assets |
| Exposure Factor (EF) | Prozentsatz des Assets, der bei einem Ereignis verloren geht |
| Single Loss Expectancy (SLE) | AV x EF |
| Annualized Rate of Occurrence (ARO) | Erwartete Anzahl der Ereignisse pro Jahr |
| Annualized Loss Expectancy (ALE) | SLE x ARO |
| Kosten-Nutzen-Regel | Eine Kontrolle ist gerechtfertigt, wenn ALE vorher minus ALE nachher minus jährliche Kontrollkosten positiv ist |

### Risikoreaktionen

| Reaktion | Grundgedanke | Beispiel |
|---|---|---|
| Mindern (Mitigate/Reduce) | Kontrollen anwenden, um Eintrittswahrscheinlichkeit oder Auswirkung zu senken | MFA hinzufügen, patchen, segmentieren |
| Übertragen (Transfer/Share) | Die finanzielle Auswirkung auf eine andere Partei verlagern | Cyberversicherung, Vertragsklauseln, Outsourcing mit Haftung |
| Vermeiden (Avoid) | Die Aktivität einstellen, die das Risiko erzeugt | Ein Projekt abbrechen, keine Kartendaten speichern |
| Akzeptieren (Accept) | Das Risiko innerhalb des Appetits bewusst tragen | Dokumentierte Akzeptanz durch den Risikoeigentümer |
| Ablehnen oder ignorieren | So tun, als gäbe es das Risiko nicht | Keine zulässige Reaktion |

Eine Übertragung verlagert finanzielle Folgen, nicht aber Rechenschaftspflicht oder gesetzliche Pflichten. Eine Versicherung hebt die Pflicht zum Schutz personenbezogener Daten nicht auf.

### Kontrolltypen und -funktionen

Typen nach ihrer Natur: administrativ (Richtlinien, Schulung), technisch (Verschlüsselung, Firewalls) und physisch (Schlösser, Zäune). Funktionen nach ihrem Zweck: präventiv, detektiv, korrektiv, wiederherstellend (Recovery), abschreckend (Deterrent) und kompensierend. Eine kompensierende Kontrolle ersetzt eine Kontrolle, die nicht angewendet werden kann, etwa verstärkte Überwachung bei einem Altsystem.

### Auswahl von Kontrollen

Berücksichtigen Sie Wirksamkeit, Kosten, Auswirkungen auf Betrieb und Nutzende, Wartungsaufwand, Kompatibilität mit bestehenden Kontrollen und regulatorische Anforderungen. Prüfen Sie, ob die Kontrolle tatsächlich die identifizierte Lücke schließt und nicht nur eine Checkliste abhakt. Testen Sie Kontrollen nach der Umsetzung und verfolgen Sie das verbleibende Restrisiko.

### Risiko-Governance

Ein **Risikoregister** erfasst jedes Risiko samt Eigentümer, Bewertung, Reaktion, Fristen und Status. **Risikoeigentümer** sind Geschäftsverantwortliche, die Behandlungsmaßnahmen akzeptieren oder finanzieren. Die Geschäftsleitung genehmigt Restrisiken oberhalb vereinbarter Schwellenwerte. **Key Risk Indicators** liefern Frühwarnsignale, wenn ein Risiko steigt. Risikoberichte gehen regelmäßig an einen Ausschuss.

### Rahmenwerke

NIST SP 800-37 (Risk Management Framework), SP 800-30 (Leitfaden für Risikobewertungen), ISO/IEC 27005, ISO 31000, FAIR für quantitative Analysen und OCTAVE für organisationsgeführte Bewertungen helfen bei der Strukturierung. Die konsequente Anwendung eines Rahmenwerks ist wichtiger als die konkrete Auswahl.

## So funktioniert es in der Praxis

### Bewertung der Abrechnungsmigration

1. Rahmen festlegen: Umfang sind die Abrechnungsplattform und ihre Daten. Risikoappetit: kein Ausfall der Abrechnung von mehr als vier Stunden und keine unbefugte Offenlegung personenbezogener Kundendaten.
2. Identifizieren: Assets sind die Kundendatenbank (800.000 Datensätze) und der Abrechnungsdienst. Bedrohungen sind Ausfall des Anbieters, Fehlkonfiguration und Diebstahl von Zugangsdaten. Schwachstellen umfassen eine schwache Identitätskonfiguration und keinen getesteten Ausstiegsplan.
3. Ein Szenario quantitativ bewerten.

```
Szenario:         Fehlkonfigurierter Speicher legt Kundendaten offen
Asset-Wert:       Kundendatenbank, geschätzte Gesamtkosten einer Verletzung 6.000.000
Exposure Factor:  0,25 (teilweise Offenlegung, basierend auf Speicherumfang)
SLE = 6.000.000 x 0,25 = 1.500.000
ARO = 0,2 (ein Ereignis alle fünf Jahre ohne zusätzliche Kontrollen)
ALE = 1.500.000 x 0,2 = 300.000 pro Jahr

Kontrolle: automatisiertes Konfigurations-Scanning, Policy-as-Code, Zugriffsüberprüfung
Jährliche Kosten: 60.000
Neuer ARO = 0,04
Neuer ALE = 1.500.000 x 0,04 = 60.000
Jährlicher Nutzen = 300.000 - 60.000 = 240.000
Nettowert = 240.000 - 60.000 = 180.000 (Kontrolle ist gerechtfertigt)
```

Die Zahlen sind Beispiele. In der Praxis stammen die Eingangsgrößen aus Verlusthistorien, Betriebsdaten und Expertenschätzungen, und Sie weisen die Unsicherheit aus.

4. Reagieren: Fehlkonfigurationsrisiko mindern, Ausfallschäden teilweise über Vertragsgutschriften und Versicherung übertragen, Speicherung von Zahlungskartendaten durch einen Tokenisierungsdienst vermeiden und ein geringes Restrisiko kurzer Leistungseinbußen akzeptieren.
5. Überwachen: Das Risikoregister verfolgt Eigentümer und Fristen, und ein Key Risk Indicator zählt wöchentlich öffentlich erreichbare Speicherobjekte.

### Einseitige Zusammenfassung für den Vorstand

| Risiko | Bewertung vorher | Reaktion | Bewertung nachher | Eigentümer | Entscheidung |
|---|---|---|---|---|---|
| Offenlegung von Kundendaten | Hoch | Mindern und übertragen | Mittel | CIO | Genehmigt |
| Anbieterausfall über 4 h | Hoch | Mindern (Multi-Zone), übertragen (SLA-Gutschriften) | Mittel | COO | Genehmigt |
| Erschwerter Ausstieg | Mittel | Mindern (Export jährlich getestet) | Niedrig | CFO | Genehmigt |
| Latenz für ländliche Nutzende | Niedrig | Akzeptieren | Niedrig | COO | Akzeptiert |

### Eine Migrationsentscheidung dokumentieren

Der Eintrag im Risikoregister nennt den Abrechnungsdienst, das Ausfallszenario, die betroffenen Kunden und die betrieblichen Folgen. Die Bewertung unterscheidet das inhärente Risiko vom Restrisiko nach Tests des Rücksetzverfahrens, der Besetzung des Wiederherstellungsteams und der Überwachung. Als Nachweise dienen Testergebnisse, Dienstabhängigkeiten und die für jede Maßnahme verantwortliche Person. Überschreitet das Restrisiko die genehmigte Toleranz, wird die Freigabe zurückgestellt, bis weitere Maßnahmen umgesetzt wurden oder die befugte Risikoverantwortungsperson eine formelle Entscheidung getroffen hat. Ein Projektzeitplan belegt nicht, dass das Risiko akzeptabel ist.

:::predict Bei der Migration der Abrechnung drohen erhebliche Folgen durch einen Ausfall. Ein getestetes Rücksetzverfahren und ein besetzter Wiederherstellungsplan verringern jedoch die Wahrscheinlichkeit einer längeren Unterbrechung. Was gehört in die Risikoentscheidung?
Das Ausfallszenario, sein inhärentes Risiko, die Kontrollen und Nachweise dokumentieren und anschließend das Restrisiko neu bewerten. Dieses Restrisiko mit der genehmigten Toleranz vergleichen und eine verantwortliche Person zuweisen. Die Projektsponsorin kann Maßnahmen vorschlagen, die Risikoakzeptanz liegt jedoch bei der festgelegten Risikobefugnis.
:::

:::warning Häufige Fehler
- **Bedrohung und Risiko verwechseln.** Eine Bedrohung ist eine Schadensquelle. Risiko umfasst Eintrittswahrscheinlichkeit und Auswirkung auf ein konkretes Asset.
- **Rechnen ohne Asset-Wert.** Bewertungen müssen mit geschäftlichen Auswirkungen verknüpft sein.
- **Mehr für die Kontrolle ausgeben, als der verhinderte Schaden beträgt.** Vergleichen Sie die ALE-Reduktion mit den Kosten.
- **Akzeptanz als Untätigkeit missverstehen.** Akzeptanz erfordert einen benannten Risikoeigentümer und eine Dokumentation.
- **Glauben, eine Versicherung beseitige das Risiko.** Sie verlagert nur finanzielle Auswirkungen.
- **Nur einmal bewerten.** Risiken ändern sich mit Technologie, Lieferanten und Bedrohungslage.
:::

:::exam-lens Prüfungsschwerpunkt
- Berechnen Sie SLE, ALE und Kosten-Nutzen anhand eines kurzen Szenarios.
- Wählen Sie zwischen Mindern, Übertragen, Vermeiden und Akzeptieren und wissen Sie, wer Risiken akzeptieren darf.
- Unterscheiden Sie inhärentes Risiko, Restrisiko, Risikoappetit und Risikotoleranz.
- Ordnen Sie Kontrolltypen und -funktionen zu, einschließlich kompensierender Kontrollen.
- Folgen Sie dem Zyklus Rahmen festlegen, identifizieren, bewerten, reagieren und überwachen und wissen Sie, dass die Geschäftsleitung Entscheidungen über Restrisiken verantwortet.
:::

## Zusammenfassung

- Risiko ist das Zusammenspiel aus Eintrittswahrscheinlichkeit und Auswirkung auf ein Asset; es lässt sich senken, aber nie vollständig beseitigen.
- Nutzen Sie qualitative, quantitative oder kombinierte Methoden passend zu den verfügbaren Daten.
- ALE und Kosten-Nutzen-Analysen liefern eine rationale Grundlage für Kontrollausgaben.
- Reaktionen sind Mindern, Übertragen, Vermeiden oder Akzeptieren, jeweils mit einem klaren Eigentümer.
- Risikoregister, Indikatoren und regelmäßige Überprüfungen halten die Bewertung aktuell.
- Geschäftsverantwortliche akzeptieren Restrisiken. Die Sicherheit berät.
