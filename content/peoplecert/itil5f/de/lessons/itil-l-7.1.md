---
id: itil-l-7.1
exam: itil5f
lang: de
title: "ITIL mit DevOps"
summary: "Erklären Sie, wie ITIL und DevOps sich über den Produkt- und Servicelebenszyklus hinweg ergänzen."
---

## Szenario

Eine Softwaregruppe liefert tägliche Builds aus, während der Servicebetrieb weiterhin monatliche Änderungsboards und Papiergenehmigungen betreibt. Bereitstellungen durchlaufen die Entwicklung reibungslos und bleiben dann bei der Serviceeinführung stehen, weil Monitoring, Supportanleitung und Rückfallpläne spät eintreffen. Die beiden Leitungen hören auf zu streiten, welcher Prozess gewinnt. Sie bilden einen Lebenszyklus ab, in dem DevOps Practices ITIL Practices speisen: Pipelines erzeugen Belege, der Betrieb setzt Serviceziele, und Vorfälle fließen als Produktkorrekturen zurück statt als Schuldzuweisung.

## Was Sie wissen müssen

### Ein Lebenszyklus und ergänzende Stärken

ITIL und DevOps ergänzen sich, wenn sie über einen Produkt- und Servicelebenszyklus hinweg angewandt werden. DevOps trägt schnelle Rückmeldung, automatisierte Bau- und Testpipelines, Infrastructure as Code und enge Verantwortung von Produktteams für Ergebnisse bei. ITIL trägt Serviceziele, Governance, Lieferanten- und Risikodisziplin und strukturierte Practices für Vorfälle, Probleme, Änderungen und kontinuierliche Verbesserung bei. Keines ersetzt das andere. DevOps ohne Servicedisziplin liefert schnell in operative Schulden hinein. ITIL ohne DevOps Rückmeldung regiert eine langsame Pipeline, die zu spät lernt.

Wählen Sie Ergänzung statt Ersetzung. Prüfungsoptionen, die eine Wahl zwischen ITIL und DevOps erzwingen, beschreiben in der Regel die Falle und nicht die Antwort.

### Wo die Practices ineinandergreifen

ITIL Practices greifen an konkreten Punkten in DevOps Routinen ein. Änderungsermöglichung konsumiert Pipeline Belege wie automatisierte Tests, Peer Review und Bereitstellungshistorie, statt Unterschriften zu sammeln. Vorfallsmanagement speist Produkt Backlogs mit Daten zu Fehlerursachen, während Problemmanagement wiederkehrende Vorfälle in technische Korrekturen verwandelt. Service Level Ziele setzen Zuverlässigkeitsziele, gegen die Pipelines testen. Prüfungen der kontinuierlichen Verbesserung verbinden Lieferkennzahlen mit Serviceergebnissen, sodass Geschwindigkeit und Stabilität gemeinsam besser werden statt gegeneinander abzuwägen.

Benennen Sie den Ineinandergreifpunkt in einem Szenario: Pipelinebelege in Änderungsentscheidungen, Vorfallsdaten in Backlogposten, Serviceziele in Pipelinetests.

### Geteilte Verantwortung schlägt Übergabemauern

Verantwortung im DevOps Stil bedeutet, dass Produktteams Services mit eingebautem Monitoring, Runbooks und Supportbereitschaft in den Betrieb tragen. Verantwortung für den Service in ITIL bedeutet, dass eine benannte verantwortliche Person Ergebnisse, Erfahrung und kontinuierliche Verbesserung über Lieferanten und Teams hinweg beobachtet. Die Kombination entfernt die Mauer, an der die Entwicklung fertig erklärt und der Betrieb Überraschungen erbt. Bereitschaftsdienste im Rotationsverfahren, schuldarme Prüfungen und gemeinsam besessene Serviceziele machen das geteilte Modell echt. Governance sichert dann Ergebnisse und Risiko ab, ohne die Mauer in Papierform neu zu bauen.

Bevorzugen Sie Optionen mit gemeinsamer Verantwortung, geteilten Zielen und Rückmeldungsschleifen. Lehnen Sie Übergabemodelle ab, in denen jede Seite nur ihre eigene Phase optimiert.

### Automatisierung dient gesteuerten Ergebnissen

Pipeline Automatisierung glänzt bei wiederholbarer Mechanik: bauen, testen, bereitstellen und zurückfallen. ITIL Governance entscheidet, welche Ergebnisse die Automatisierung vor der Bereitstellung beweisen muss und welche Risiken menschliches Urteil brauchen. Automatisierte Belege lassen die Änderungsermöglichung mit Pipelinegeschwindigkeit laufen und halten dabei Prüfqualität. Zuverlässigkeitspraktiken wie Fehlerbudgets verwandeln Serviceziele in Bereitstellungsentscheidungen. Das Paar funktioniert, wenn Automatisierung Belege liefert und Governance Schwellen liefert, statt dass eine Seite die ganze Aufgabe für sich beansprucht.

Paaren Sie jede Automatisierungsbehauptung mit dem gesteuerten Ergebnis, das sie beweist. Geschwindigkeit mit Belegen ist das ergänzende Muster.

Die Überprüfung braucht eine neue Beobachtung und keine Erinnerung an die eben vorgenommene Änderung. Öffnen Sie den Ticketdatensatz für den Bereitstellungsstau der Softwaregruppe erneut und vergleichen Sie den Vorherwert, die vorgenommene Aktion und den Nachherwert in denselben Feldern. Prüfen Sie neben dem unmittelbaren Ergebnis auch die Beständigkeit: Eine Einstellung, die am falschen Ort gespeichert wurde, eine Rolle, die der falschen Gruppe erteilt wurde, oder ein Dokument, das aus dem falschen Service Datensatz verlinkt ist, können einen flüchtigen Blick bestehen und bei der nächsten Prüfung scheitern. Schauen Sie auch seitwärts auf Nachbarn. Wenn sich ein Lieferantendatensatz geändert hat, bestätigen Sie, dass der Datensatz des Servicekonsumenten weiterhin auf den gültigen Vertrag zeigt. Wenn sich eine Wertstromkarte geändert hat, bestätigen Sie, dass verantwortliche Person und aktuelle Schrittzahlen weiterhin zum Teamboard passen. Wenn ein Practice Guide aktualisiert wurde, bestätigen Sie, dass die lokale Verfahrensanweisung auf die neue Version zeigt und nicht auf eine heruntergeladene Kopie, für die niemand mehr verantwortlich ist. Notieren Sie die genaue Quelle, die Sie konsultiert haben, das Datum und das Feld, das den Erfolg belegt hat, sodass eine prüfende Person die Kontrolle wiederholen kann, ohne Sie erneut um eine Anmeldung zu bitten. Diese Gewohnheit verwandelt eine plausible Antwort in Belege, und Belege sind es, die Prüfungsoptionen belohnen, wenn zwei Wahlmöglichkeiten hilfreich klingen, aber nur eine zum angegebenen Ziel, zum Umfang und zur Randbedingung passt.

## So funktioniert es in der Praxis

Verzahnen Sie eine DevOps Pipeline mit ITIL Practices für einen digitalen Service.

1. Definieren Sie Serviceziele und Fehlerbudgets mit der verantwortlichen Person für den Service, bevor die Pipeline Arbeit beginnt.
2. Verdrahten Sie Pipelinebelege (Tests, Prüfungen, Bereitstellungshistorie) in Entscheidungen der Änderungsermöglichung.
3. Leiten Sie Vorfälle und wiederkehrende Fehler mit angehängten Ursachendaten in das Produkt Backlog.
4. Nehmen Sie Monitoring, Runbooks und Rückfalltests in die Definition von fertig für jede Bereitstellung auf.
5. Prüfen Sie Lieferkennzahlen neben Serviceergebnissen in einem Forum für kontinuierliche Verbesserung.
6. Halten Sie eine benannte verantwortliche Person für den Service für Ergebnisse über Bau, Betrieb und Lieferantenteile verantwortlich.

```text
service objectives: availability, response, error budget
pipeline evidence: tests, review, deploy history
change decision: evidence plus risk tier
feedback: incidents and problems into backlog
review: delivery metrics with service outcomes
```

Lesen Sie das Muster erneut: DevOps liefert schnelle, belegte Rückmeldung innerhalb des Lebenszyklus. ITIL liefert Ziele, Governance und Practices, die diese Rückmeldung in vertrauenswürdige Serviceergebnisse verwandeln. Szenarien belohnen die Ineinandergreifpunkte, Belege in Änderungen, Fehler in Backlogs, Ziele in Tests. Szenarien bestrafen Übergabemauern und Prozessrivalität, weil beide das Lernen verlangsamen, während Konsumenten die Verzögerung spüren.

| Fähigkeit | Beitrag von DevOps | Beitrag von ITIL |
|---|---|---|
| Bereitstellungsentscheidungen | Automatisierte Tests und Bereitstellungsbelege | Risikostufen und Änderungsgovernance |
| Zuverlässigkeit | Beobachtbarkeit und schneller Rückfall | Serviceziele und Fehlerbudgets |
| Lernschleifen | Schuldarme Prüfungen und schnelle Rückmeldung | Problemmanagement und kontinuierliche Verbesserung |

## Häufige Fehler

- **ITIL oder DevOps als Gewinner rahmen.** Der Lebenszyklus braucht Rückmeldungsgeschwindigkeit und Servicedisziplin gemeinsam.
- **Papier Änderungsboards gegenüber Pipelinebelegen.** Belegbasierte Entscheidungen sind schneller und prüfbarer.
- **Fertige Bauten über Mauern übergeben.** Verantwortung muss Betriebsfähigkeit ab dem ersten Sprint einschließen.
- **Nur Bereitstellungszahlen messen.** Paaren Sie Lieferkennzahlen mit Serviceergebnissen und Erfahrung.
- **Vorfälle in Tickets sterben lassen.** Wiederkehrende Fehler müssen durch Problemmanagement zu Backlogkorrekturen werden.

## Prüfungsschwerpunkt

- Erklären Sie die Ergänzung: DevOps Rückmeldungsgeschwindigkeit mit ITIL Servicedisziplin.
- Benennen Sie konkrete Ineinandergreifpunkte: Belege in Änderungen, Vorfälle in Backlogs, Ziele in Tests.
- Bevorzugen Sie geteilte Verantwortung und gemeinsame Ziele gegenüber Übergabemauern.
- Paaren Sie Automatisierung mit gesteuerten Ergebnissen und Schwellen.

## Zusammenfassung

- Beginnen Sie bei dem Bereitstellungsstau der Softwaregruppe mit dem angegebenen Ergebnis, benennen Sie die verantwortliche Person und prüfen Sie den Datensatz, der das Ergebnis belegt.
- **Ein Lebenszyklus und ergänzende Stärken**: ITIL und DevOps ergänzen sich, wenn sie über einen Produkt- und Servicelebenszyklus hinweg angewandt werden.
- **Wo die Practices ineinandergreifen**: ITIL Practices greifen an konkreten Punkten in DevOps Routinen ein.
- **Geteilte Verantwortung schlägt Übergabemauern**: Verantwortung im DevOps Stil bedeutet, dass Produktteams Services mit eingebautem Monitoring, Runbooks und Supportbereitschaft in den Betrieb tragen.
- **Automatisierung dient gesteuerten Ergebnissen**: Pipeline Automatisierung glänzt bei wiederholbarer Mechanik: bauen, testen, bereitstellen und zurückfallen.
- Schließen Sie das Ticket erst, wenn eine neue Prüfung zum Ziel passt und die Belege im Datensatz stehen.
