---
id: itil-l-3.3
exam: itil5f
lang: de
title: "Aktivitäten zu Beschaffung und Bau"
summary: "Erklären Sie die Beschaffung und den Bau von Angeboten, einschließlich der Entscheidungen für Eigenbau, Kauf und Partner."
---

## Szenario

Eine Logistikgruppe muss Routenplanungs Werkzeuge in allen Depots ersetzen. Ein Anbieter bietet ein Standardprodukt mit schwachen lokalen Regeln an, ein internes Team schlägt einen Eigenbau vor, und ein regionaler Partner schlägt vor, seine Plattform für drei Depots anzupassen. Die Finanzabteilung sieht drei Preise, der Betrieb sieht drei Risikoprofile, und der Sponsor möchte eine Entscheidungsregel, die Ergebnis Passung, Gesamtkosten, Geschwindigkeit, Fähigkeiten und Ausstiegskosten abwägt, bevor jemand unterschreibt. Die Lebenszyklusphase ist Beschaffung und Bau, und der Datensatz muss die Wahl beweisen.

## Was Sie wissen müssen

### Beschaffen oder bauen ist eine Wertentscheidung

Die Aktivitäten Beschaffung und Bau (acquire and build) schaffen oder beschaffen die Angebotselemente, die für das Ergebnis nötig sind: Software, Geräte, Lieferantenservices, Konfiguration, Daten und Dokumentation. Die Entscheidung vergleicht Passung zum Ergebnis, Gesamtkosten über die Nutzungsdauer, Zeit bis zum Wert, Risiko, benötigte Fähigkeiten und Fähigkeit zum späteren Ausstieg oder Wechsel. Der Lizenzpreis allein führt in die Irre, weil Support, Integration, Schulung und Ersatzkosten oft dominieren. Prüfungsszenarien verbergen diese Kosten vor den Augen der sorgfältigen Leserin beziehungsweise des sorgfältigen Lesers.

Lesen Sie jede Erwähnung von Kosten als Teil der Entscheidung. Schulung, Integration und Ausstiegsbedingungen gehören neben den Schlagpreis in die Vergleichstabelle.

### Konfiguration schützt die Standardpassung

Beim Kauf eines Standardprodukts passt Konfiguration Einstellungen, Arbeitsabläufe und Daten an lokale Bedürfnisse an, ohne den Kern neu zu schreiben. Übermäßige Anpassung kann Upgrade Pfade und den Wert des Lieferantensupports zerstören. Der Gestaltungsdatensatz sollte nennen, welche lokalen Regeln wirklich zählen, welche Gewohnheiten sich ändern können und wo das Produkt standard bleiben muss. Diese Disziplin hält Beschaffungsentscheidungen über die Flotte hinweg wirtschaftlich.

Bevorzugen Sie Konfiguration für lokale Abweichungen, sofern keine gesetzliche oder ergebniskritische Regel tiefere Änderungen verlangt. Optionen, die alles anpassen, zeigen in der Regel Kosten- und Supportrisiken an.

### Bauergebnisse müssen die Bereitschaft für die Überführung beweisen

Bauarbeit erzeugt mehr als einen konfigurierten Service. Sie erzeugt Testbelege, Monitoring hooks, Verfahren für Bereitstellung und Rückfall sowie Betriebsdokumentation, auf die sich die Überführung stützen wird. Wenn Bauteams diese Artefakte als Papierkram behandeln, erbt die Überführung ein unbewährtes Angebot und entdeckt Lücken im Livebetrieb. Die Aktivitäten Beschaffung und Bau tragen daher ausdrückliche Austrittskriterien, die mit der Überführung geteilt werden, sodass Bereitschaft durch Artefakte nachgewiesen wird statt in einer Besprechung behauptet zu werden.

Beurteilen Sie die Vollständigkeit des Baus an Artefakten der Überführung: getesteter Rückfall, Dashboards, Runbooks und Supportbereitschaft und nicht nur Featurechecklisten.

### Bauarbeit braucht Betriebsfähigkeit von Anfang an

Bauen umfasst Programmierung, Konfiguration, Testen, Dokumentation, Schulungsmaterial und Betriebsbereitschaft. Betriebsfähigkeit (operability) bedeutet, dass Monitoring, Supportverfahren, Zugangskontrolle, Sicherung und bekannte Fehlerbehandlung vor der Überführung existieren. Ein Bau, der nicht unterstützt werden kann, wird zu einem Vorfallsgenerator mit einem Einführungsdatum. Lebenszyklusdenken beurteilt Bauergebnisse daher an der Betriebslast, die sie erzeugen, und nicht nur an der Vollständigkeit der Features.

Fragen Sie, was das Supportteam bei der Übergabe erhält. Runbooks, Kennzahlen und geschulte Mitarbeitende sind Lieferergebnisse des Baus und keine nachträglichen Gedanken der Überführung.

Die Überprüfung braucht eine neue Beobachtung und keine Erinnerung an die eben vorgenommene Änderung. Öffnen Sie den Ticketdatensatz für die Beschaffungsentscheidung zur Routenplanung erneut und vergleichen Sie den Vorherwert, die vorgenommene Aktion und den Nachherwert in denselben Feldern. Prüfen Sie neben dem unmittelbaren Ergebnis auch die Beständigkeit: Eine Einstellung, die am falschen Ort gespeichert wurde, eine Rolle, die der falschen Gruppe erteilt wurde, oder ein Dokument, das aus dem falschen Service Datensatz verlinkt ist, können einen flüchtigen Blick bestehen und bei der nächsten Prüfung scheitern. Schauen Sie auch seitwärts auf Nachbarn. Wenn sich ein Lieferantendatensatz geändert hat, bestätigen Sie, dass der Datensatz des Servicekonsumenten weiterhin auf den gültigen Vertrag zeigt. Wenn sich eine Wertstromkarte geändert hat, bestätigen Sie, dass verantwortliche Person und aktuelle Schrittzahlen weiterhin zum Teamboard passen. Wenn ein Practice Guide aktualisiert wurde, bestätigen Sie, dass die lokale Verfahrensanweisung auf die neue Version zeigt und nicht auf eine heruntergeladene Kopie, für die niemand mehr verantwortlich ist. Notieren Sie die genaue Quelle, die Sie konsultiert haben, das Datum und das Feld, das den Erfolg belegt hat, sodass eine prüfende Person die Kontrolle wiederholen kann, ohne Sie erneut um eine Anmeldung zu bitten. Diese Gewohnheit verwandelt eine plausible Antwort in Belege, und Belege sind es, die Prüfungsoptionen belohnen, wenn zwei Wahlmöglichkeiten hilfreich klingen, aber nur eine zum angegebenen Ziel, zum Umfang und zur Randbedingung passt.

## So funktioniert es in der Praxis

Vergleichen Sie die drei Routenplanungsoptionen mit einem Entscheidungsdatensatz, dem sowohl Finanzabteilung als auch Betrieb vertrauen.

1. Bewerten Sie jede Option anhand der Ergebnisregeln, einschließlich Depotunterschieden und gesetzlicher Fahrgrenzen.
2. Summieren Sie die Kosten über die erwartete Dauer: Lizenz oder Bau, Integration, Schulung, Support und Ausstieg.
3. Prüfen Sie die Anpassungstiefe gegen die Folgen für Upgrade und Support beim Standardprodukt.
4. Bewerten Sie die intern und von Partnern benötigten Fähigkeiten, mit bepreisten Handlungen zu Einstellung oder Schulung.
5. Testen Sie die führende Option in einem Depot pilotartig und messen Sie Ergebnis, Erfahrung und Supportlast.
6. Unterschreiben Sie erst, nachdem Überführungsbereitschaft, Betriebsfähigkeit und Ausstiegsbedingungen in demselben Datensatz stehen.

```text
options: standard product, custom build, partner platform
cost span: licence/build, integration, training, support, exit
fit test: local rules, legal limits, depot variation
operability: monitoring, run books, trained support
decision proof: pilot outcome and support load
```

Der Datensatz ersetzt Preissuche durch Lebenszyklusurteil. Die günstigste Lizenz kann verlieren, sobald Integrations und Ausstiegskosten eintreten. Die Partneroption erhält eine faire Anhörung, weil Anpassungstiefe und Supportbedingungen ausdrücklich sind. Der Betrieb vertraut den Pilotbelegen mehr als den Vorführungen der Anbieter.

| Wahl | Stärke | Zu bepreisender versteckter Preis |
|---|---|---|
| Standard beschaffen | Geschwindigkeit und Lieferantensupport | Passungslücken und Ausstiegsbedingungen |
| Eigenbau erstellen | Genaue Regelpassung | Fähigkeiten, Support, langfristige Pflege |
| Partneranpassung | Lokale Expertise | Abhängigkeit und Änderungsrechte |

## Häufige Fehler

- **Nur den Lizenzpreis vergleichen.** Die Gesamtkosten über die Dauer entscheiden den Wert und nicht die erste Rechnung.
- **Ein Standardprodukt zu Tode anpassen.** Upgrades und Support brechen unter tiefen Änderungen zusammen.
- **Bau nur als Programmierung behandeln.** Ergebnisse der Betriebsfähigkeit verhindern Überraschungen bei der Überführung.
- **Den Pilottest überspringen.** Die Depotrealität deckt Passungsprobleme auf, die Verkaufsunterlagen verbergen.
- **Ausstiegskosten ignorieren.** Festlegungsbedingungen prägen jede künftige Verhandlung und Ersetzung.

## Prüfungsschwerpunkt

- Vergleichen Sie Optionen für Eigenbau, Kauf und Partner nach Passung, Gesamtkosten, Risiko, Geschwindigkeit und Ausstieg.
- Bepreisen Sie Integration, Schulung, Support und Ausstieg neben dem Schlagpreis.
- Schützen Sie den Wert von Standardprodukten durch Konfigurationsdisziplin.
- Verlangen Sie Belege für Betriebsfähigkeit vor der Genehmigung der Überführung.

## Zusammenfassung

- Beginnen Sie bei der Beschaffungsentscheidung zur Routenplanung mit dem angegebenen Ergebnis, benennen Sie die verantwortliche Person und prüfen Sie den Datensatz, der das Ergebnis belegt.
- **Beschaffen oder bauen ist eine Wertentscheidung**: Die Aktivitäten Beschaffung und Bau schaffen oder beschaffen die Angebotselemente, die für das Ergebnis nötig sind: Software, Geräte, Lieferantenservices, Konfiguration, Daten und Dokumentation.
- **Konfiguration schützt die Standardpassung**: Beim Kauf eines Standardprodukts passt Konfiguration Einstellungen, Arbeitsabläufe und Daten an lokale Bedürfnisse an, ohne den Kern neu zu schreiben.
- **Bauergebnisse müssen die Bereitschaft für die Überführung beweisen**: Bauarbeit erzeugt mehr als einen konfigurierten Service.
- **Bauarbeit braucht Betriebsfähigkeit von Anfang an**: Bauen umfasst Programmierung, Konfiguration, Testen, Dokumentation, Schulungsmaterial und Betriebsbereitschaft.
- Schließen Sie das Ticket erst, wenn eine neue Prüfung zum Ziel passt und die Belege im Datensatz stehen.
