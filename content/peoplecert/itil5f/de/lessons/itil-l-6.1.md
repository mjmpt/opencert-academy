---
id: itil-l-6.1
exam: itil5f
lang: de
title: "KI und der Produkt- und Servicelebenszyklus"
summary: "Definieren Sie KI, KI Reife, GenAI und agentische KI und erklären Sie, wie KI Lebenszyklusarbeit und Automatisierung unterstützt."
---

## Szenario

Ein Einzelhändler pilotiert einen Support Copiloten, der Vorfälle zusammenfasst, Wissensartikel entwirft und aus früheren Datensätzen wahrscheinliche Ursachen vorschlägt. Frühe Ergebnisse heben die Qualität der ersten Antwort, aber dasselbe Werkzeug schreibt auch selbstsicher falsche Antworten in Tickets, wenn die zugrunde liegenden Datensätze dünn sind. Die verantwortliche Person für den Service erstellt Regeln dafür, wo KI entwerfen darf, wo sie handeln darf und wo eine Person entscheiden muss. Die Lehre ist praktisch: KI unterstützt Aktivitäten im Lebenszyklus an bestimmten Stellen, und der Wert hängt von Datenqualität, Aufsichtsgestaltung und Reife der Nutzung ab und nicht vom Modell allein.

## Was Sie wissen müssen

### Kernbegriffe zu KI in ITIL (Version 5)

Künstliche Intelligenz (artificial intelligence) umfasst Systeme, die Aufgaben ausführen, die sich mit dem Kontext verschieben, etwa ein Ticket zu klassifizieren, ein Versagen vorherzusagen oder einen Datensatz zusammenzufassen. Generative KI (generative AI) erzeugt neue Inhalte wie Entwurfstexte, Code oder Zusammenfassungen aus Mustern in Trainingsdaten. Agentische KI (agentic AI) geht weiter: Agenten planen mehrschrittige Handlungen, rufen Werkzeuge auf und verfolgen ein Ziel mit begrenzter menschlicher Steuerung pro Schritt. KI Reife (AI maturity) beschreibt, wie zuverlässig eine Organisation diese Fähigkeiten nutzt, vom Experimentieren bis zur gesteuerten routinemäßigen Nutzung. Die vier Begriffe zu trennen verhindert, dass Szenarien einem Entwurfs Generator autonome Handlung zurechnen.

Ordnen Sie den Begriff der Fähigkeit in dem Szenario zu. Texte zu entwerfen ist generativ. Werkzeugaufrufe zu einem Ziel hin zu verketten ist agentisch. Zuverlässigkeit der routinemäßigen Nutzung ist Reife.

### Wo KI Aktivitäten im Lebenszyklus unterstützt

KI kann die Entdeckung unterstützen, indem sie Nachfrage clustert und aufkommende Muster in Tickets und Rückmeldungen erkennt. In der Gestaltung kann sie Optionen zusammenfassen und Auswirkungen modellieren. Während Bau und Überführung kann sie Inhalte, Tests und Freigabenotizen für die menschliche Prüfung entwerfen. Im Betrieb kann sie triagieren, Ereignisse korrelieren und Verschlechterungen vorhersagen, bevor Konsumenten sie bemerken. Lieferung und Support gewinnen durch Copiloten, die Kontext für Agentinnen und Agenten zusammenstellen. Jede Unterstützung hält eine benannte Person für die Entscheidung verantwortlich, die Konsumenten, Verträge oder Datensätze betrifft.

Benennen Sie für jede Lebenszyklusaktivität die KI Unterstützung und die verbleibende menschliche Entscheidung. Unterstützungen bereiten Belege und Entwürfe vor. Menschen besitzen Zusagen und Ausnahmen.

### Automatisierung mit Leitplanken und nicht mit Abdankung

KI, die über die Wertschöpfungskette genutzt wird, funktioniert am besten innerhalb gestalteter Leitplanken: genehmigte Datenquellen, Vertrauensschwellen, Prüf Warteschlangen für Ausgaben mit niedrigem Vertrauen und Prüfspuren von Prompts, Quellen und Handlungen. Automatisierung sollte dort beginnen, wo Fehler günstig und umkehrbar sind, etwa Zusammenfassung, und sich dann erweitern, wenn Belege wachsen. Der Einzelhandelsfall schrieb falsche Zusammenfassungen in Datensätze, weil Entwürfe ohne Prüfschwellen in offizielle Tickets gelangten. Leitplanken verwandelt dasselbe Werkzeug von einer Haftung in eine gemessene Unterstützung mit stichprobenartigen Qualitätsprüfungen.

Bevorzugen Sie Optionen, die Automatisierung mit Schwellen, Prüfung und Audit paaren. Lehnen Sie Optionen ab, die menschliche Aufsicht aus Entscheidungen entfernen, die Konsumenten betreffen.

### KI Reife wächst durch gesteuerte routinemäßige Nutzung

Unreife KI Nutzung experimentiert Werkzeug für Werkzeug ohne gemeinsame Datenregeln, ohne Qualitätskennzahlen und ohne verantwortliche Person. Reifende Nutzung standardisiert genehmigte Werkzeuge, schult Mitarbeitende, misst Genauigkeit und gesparte Zeit und führt Fehler zurück in Daten und Promptqualität. Bei höherer Reife sind KI Unterstützungen Teil normaler Wertströme mit verantwortlichen Personen, Kennzahlen und Vorfallswegen, wenn die Unterstützung selbst scheitert. Reife ist daher eine Eigenschaft der Organisation und keine Modellversion. Ein stärkeres Modell zu kaufen überspringt nicht die Governance und Datenarbeit.

Beurteilen Sie Reifebehauptungen an Belegen zu Standards, Kennzahlen und Verantwortung. Ein einzelner Piloterfolg beweist keine reife routinemäßige Nutzung.

Die Überprüfung braucht eine neue Beobachtung und keine Erinnerung an die eben vorgenommene Änderung. Öffnen Sie den Ticketdatensatz für den Einzelhandels Support Copiloten erneut und vergleichen Sie den Vorherwert, die vorgenommene Aktion und den Nachherwert in denselben Feldern. Prüfen Sie neben dem unmittelbaren Ergebnis auch die Beständigkeit: Eine Einstellung, die am falschen Ort gespeichert wurde, eine Rolle, die der falschen Gruppe erteilt wurde, oder ein Dokument, das aus dem falschen Service Datensatz verlinkt ist, können einen flüchtigen Blick bestehen und bei der nächsten Prüfung scheitern. Schauen Sie auch seitwärts auf Nachbarn. Wenn sich ein Lieferantendatensatz geändert hat, bestätigen Sie, dass der Datensatz des Servicekonsumenten weiterhin auf den gültigen Vertrag zeigt. Wenn sich eine Wertstromkarte geändert hat, bestätigen Sie, dass verantwortliche Person und aktuelle Schrittzahlen weiterhin zum Teamboard passen. Wenn ein Practice Guide aktualisiert wurde, bestätigen Sie, dass die lokale Verfahrensanweisung auf die neue Version zeigt und nicht auf eine heruntergeladene Kopie, für die niemand mehr verantwortlich ist. Notieren Sie die genaue Quelle, die Sie konsultiert haben, das Datum und das Feld, das den Erfolg belegt hat, sodass eine prüfende Person die Kontrolle wiederholen kann, ohne Sie erneut um eine Anmeldung zu bitten. Diese Gewohnheit verwandelt eine plausible Antwort in Belege, und Belege sind es, die Prüfungsoptionen belohnen, wenn zwei Wahlmöglichkeiten hilfreich klingen, aber nur eine zum angegebenen Ziel, zum Umfang und zur Randbedingung passt.

## So funktioniert es in der Praxis

Legen Sie Leitplanken für einen Support Copiloten über die Lebenszyklusaktivitäten in einem Einzelhandelsservicebetrieb fest.

1. Bestandsaufnahme, wo der Copilot entwirft, zusammenfasst, klassifiziert oder handelt, Aktivität für Aktivität.
2. Setzen Sie Vertrauensschwellen: Nur umkehrbare Ausgaben mit niedrigem Risiko automatisch akzeptieren, den Rest zur Prüfung einreihen.
3. Verlangen Sie Quellenlinks in jedem Entwurf, sodass Agentinnen und Agenten den Vorschlag schnell prüfen oder verwerfen können.
4. Stichprobenartig geprüfte Ausgaben wöchentlich auf Genauigkeit prüfen und Fehler nach Datenqualitäts Ursachen protokollieren.
5. Erweitern Sie die Automatisierung Schritt für Schritt, wenn stichprobenartige Genauigkeit und gesparte Zeit halten.
6. Geben Sie dem Copiloten eine verantwortliche Person, einen Vorfallsweg und einen von einer benannten Person besessenen Ausschalter für Notfälle.

```text
assist: ticket summary draft (source linked)
auto-accept: low risk, high confidence, reversible
review queue: low confidence or consumer affecting
measure: accuracy sample, minutes saved, error causes
guardrail: owner, audit log, kill switch
```

Das zu merkende Muster lautet Unterstützung, Schwelle, Beleg. KI verdient sich breiteren Umfang durch gemessene Leistung innerhalb von Leitplanken, Aktivität für Aktivität. Dieses Muster schützt auch die Wertschöpfungskette: Betrieb und Support gewinnen Geschwindigkeit durch Zusammenfassung und Triage, während die Verantwortung bei benannten Personen für Entscheidungen bleibt, die Datensätze, Zusagen oder Konsumentenergebnisse ändern.

| Lebenszyklusaktivität | Beispiel einer KI Unterstützung | Verbleibende menschliche Kontrolle |
|---|---|---|
| Entdecken | Nachfrage clustern und aufkommende Fehlermuster erkennen | Wählen, welche Muster zu finanzierter Arbeit werden |
| Gestalten und bauen | Spezifikationen, Tests und Freigabenotizen entwerfen | Inhalte genehmigen, bevor sie offiziell werden |
| Betreiben und unterstützen | Triagieren, Ereignisse korrelieren, Datensätze zusammenfassen | Konsumentenentscheidungen und Ausnahmen besitzen |

## Häufige Fehler

- **Entwürfen Entscheidungen zurechnen.** Generative Ausgaben schlagen vor. Verantwortliche Menschen entscheiden.
- **Vor dem Messen automatisieren.** Ungemessene Automatisierung skaliert Fehler ebenso effizient wie Gewinne.
- **Quellenlinks überspringen.** Nicht prüfbare Entwürfe verlangsamen Agentinnen und Agenten und vergiften Datensätze.
- **Einen Piloten als reife Nutzung bezeichnen.** Reife braucht Standards, Kennzahlen und verantwortliche Personen und keine Vorführungen.
- **Agenten offizielle Datensätze ungeprüft schreiben lassen.** Prüfspuren und Schwellen verhindern stille Korruption.

## Prüfungsschwerpunkt

- Definieren Sie KI, GenAI, agentische KI und KI Reife, ohne ihre Bereiche zu vermischen.
- Platzieren Sie eine KI Unterstützung in der richtigen Lebenszyklusaktivität und benennen Sie die verbleibende menschliche Entscheidung.
- Wählen Sie Leitplanken: Schwellen, Prüf Warteschlangen, Quellenlinks und Prüfspuren.
- Beurteilen Sie Reife an gesteuerter routinemäßiger Nutzung und gemessenen Ergebnissen und nicht an Werkzeugkäufen.

## Zusammenfassung

- Beginnen Sie bei dem Einzelhandels Support Copiloten mit dem angegebenen Ergebnis, benennen Sie die verantwortliche Person und prüfen Sie den Datensatz, der das Ergebnis belegt.
- **Kernbegriffe zu KI in ITIL (Version 5)**: Künstliche Intelligenz umfasst Systeme, die Aufgaben ausführen, die sich mit dem Kontext verschieben, etwa ein Ticket zu klassifizieren, ein Versagen vorherzusagen oder einen Datensatz zusammenzufassen.
- **Wo KI Aktivitäten im Lebenszyklus unterstützt**: KI kann die Entdeckung unterstützen, indem sie Nachfrage clustert und aufkommende Muster in Tickets und Rückmeldungen erkennt.
- **Automatisierung mit Leitplanken und nicht mit Abdankung**: KI, die über die Wertschöpfungskette genutzt wird, funktioniert am besten innerhalb gestalteter Leitplanken: genehmigte Datenquellen, Vertrauensschwellen, Prüf Warteschlangen für Ausgaben mit niedrigem Vertrauen und Prüfspuren von Prompts, Quellen und Handlungen.
- **KI Reife wächst durch gesteuerte routinemäßige Nutzung**: Unreife KI Nutzung experimentiert Werkzeug für Werkzeug ohne gemeinsame Datenregeln, ohne Qualitätskennzahlen und ohne verantwortliche Person.
- Schließen Sie das Ticket erst, wenn eine neue Prüfung zum Ziel passt und die Belege im Datensatz stehen.
