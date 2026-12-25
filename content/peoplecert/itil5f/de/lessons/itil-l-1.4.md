---
id: itil-l-1.4
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.4]
lang: de
title: "Wert und gemeinsame Wertschöpfung"
summary: "Erklären Sie Wert, seine Bestandteile und wie Anbieter und Konsument gemeinsam Wert schaffen."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Discover how value is co-created", "Value co-creation"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["A shared understanding of how value is defined and delivered", "Measurable performance and informed decision-making"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Monatliches Reporting-Review
Ein Analytics-Team lieferte ein Finanz-Dashboard aus, das jede Zeile der ursprünglichen Spezifikation erfüllte. Drei Monate später exportieren Abteilungsleitungen weiter Rohzahlen in private Tabellen, korrigieren Summen von Hand und mailen dem Finanzvorstand Stunden nach Fristablauf widersprüchliche Zahlen. Die Umsetzung bestand jeden technischen Test, doch die Organisation erhält kaum Wert. Ihre Aufgabe ist zu diagnostizieren, warum Spezifikationstreue keinen Wert erzeugte und wie Anbieter und Konsument Wert im Live-Betrieb gemeinsam schaffen oder zerstören.
:::

## Wert wägt wahrgenommenen Nutzen gegen Kosten und Risiko ab

In ITIL Foundation (Version 5) ist **Wert** der wahrgenommene Nutzen, die Brauchbarkeit und Bedeutung einer Leistung, fortlaufend bewertet im Verhältnis zu **Kosten**, **Risiko**, **Erlebnis** und **Nachhaltigkeit**. Wert wird niemals allein durch einen technischen Output oder Lizenzpreis bewiesen:

| Wertkomponente | Beitrag des Anbieters | Beitrag des Konsumenten | Was Wert zerstört |
|---|---|---|---|
| **Nutzen (Ergebnis)** | Verlässliche Funktionen, exakte Berechnungen, klare Führung | Dashboard direkt für pünktliche Vorstandsentscheidungen nutzen | Korrekte Software, die die Vorstandsvorlage trotzdem verspätet und unglaubwürdig lässt |
| **Kosten** | Entwicklung, Lizenzen, Hosting und laufende Supportkapazität | Lernzeit, Datenerfassung und Pflege neuer Routinen | Günstige Lizenzen, aufgezehrt durch 25 Std./Monat versteckten manuellen Tabellenabgleich |
| **Risiko** | Fehlerkontrolle, Sicherheit, Datenverfügbarkeit, Änderungshinweise | Pünktliche Quelldaten, vereinbarte Freigabechecks, offene Fehlermeldungen | Verspätete oder ungeprüfte Inputs, die abweichende Finanzsummen im Vorstand erzeugen |

## Wert wird im aktiven Gebrauch gemeinsam geschaffen, nicht einseitig geliefert

Früher sprach man davon, die IT „liefere Wert“, als würde ein Anbieter ein fertiges Paket über den Tresen reichen. Modernes Servicemanagement erkennt **gemeinsame Wertschöpfung (Value Co-Creation)**: Wert entsteht nur, wenn **Anbieter** und **Konsument** beide ihre Rollen in der realen Servicenutzung erfüllen.

- Der **Anbieter** liefert stabile Plattformfähigkeiten, transparente Berechnungsregeln, dokumentierte Datendefinitionen und reaktionsschnellen Support in der Abschlusswoche.
- Der **Konsument** liefert saubere, pünktliche Eingabedaten, hält vereinbarte Abläufe ein, nimmt an kurzen Readiness-Checks teil und meldet Abweichungen, statt sie still zu umgehen.

Liefert das Analytics-Team ein makelloses Dashboard, während Regionalleitungen Buchungen verspätet senden und Definitionen nicht abgleichen, bricht der Wert ein. Ebenso bricht der Wert ein, wenn Leitungen makellose Daten pünktlich liefern, aber undurchsichtige Dashboard-Formeln manuelle Doppelprüfungen erzwingen. Beide Seiten wirken am Ergebnis mit.

Beachten Sie, wie Co-Creation Incident- und Verbesserungsreviews verändert. Statt nur zu fragen „hat die IT die Spezifikation erfüllt?“, stellt das monatliche gemeinsame Review drei operative Fragen:
1. **Passten Anbieterfunktionen und Führung zum realen Abschlussablauf?** Prüfen Sie, ob Export-Rundungsregeln und Formelherkunft direkt im Dashboard sichtbar sind statt in technischen Release Notes versteckt zu bleiben.
2. **Trafen Konsumenteneingaben vollständig und fristgerecht ein?** Prüfen Sie, ob Abteilungen den T-2-Annahmeschluss einhielten und gemeinsame Kostenstellencodes statt verspäteter Handkorrekturen nutzten.
3. **Wo brach das Vertrauen zwischen beiden Seiten?** Jede aus dem Dashboard exportierte Privattabelle markiert exakt die Nahtstelle, an der Anbieterklarheit oder Konsumentendisziplin versagte.

## Wert veraltet über die Zeit und wird nicht durch Login-Zahlen bewiesen

Wert ist dynamisch, nicht statisch. Ein Angebot, das beim Start starken Wert stiftete, kann binnen eines Jahres leise an Wert verlieren, sobald sich Geschäftsregeln, Compliance-Vorgaben oder Arbeitsweisen verschieben. Zwei Messfehler verzerren Wertreviews immer wieder:

1. **Business Cases vom Starttag als ewige Fakten behandeln**: Nutzerbedürfnisse wandeln sich, Gesetze ändern sich und Zuverlässigkeit driftet. Wert muss regelmäßig gegen heutige Ergebnisse, Kosten und Risiken geprüft werden, statt sich auf eine zwei Jahre alte Genehmigungsfolie zu verlassen.
2. **Hohe Anmeldezahlen mit hohem Wert gleichsetzen**: Pflichtwerkzeuge im Unternehmen erzeugen hohen Traffic, selbst wenn Nutzende ihnen misstrauen. Steigende Logins neben parallelen Privattabellen signalisieren **erzwungene Nutzung**, keine gesunde Wertschöpfung.
3. **Versteckte Konsumentenarbeit in Kostenrechnungen ausblenden**: Softwarelizenzen und Cloud-Rechnungen stehen sauber auf IT-Belegen, während 25 monatliche Stunden des Abtippens und Nachrechnens in Fachbereichsbudgets verborgen bleiben. Ehrliche Wert-Governance zählt Anbieter- und Konsumentenaufwand zusammen.

```text
Wertdiagnose zur Berichterstattung (gemeinsamer Datensatz von Anbieter und Konsument):
- Zielergebnis:         Ein verlässlicher Monatsbericht, termingerecht bereitgestellt
- Anbieteraktionen:     Berechnungsweg veröffentlichen, Rundung korrigieren, Support zur Abschlusswoche besetzen
- Konsumentenaktionen:  Eingabeschluss T-2 einhalten, private Korrekturtabellen einstellen
- Wertbeleg:            Keine widersprüchlichen Summen und keine parallelen Tabellenberichte in 2 Zyklen
```

### Die Wertlücke im monatlichen Reporting-Review schließen

Um von reiner Spezifikationstreue zu nachgewiesenem Wert zu gelangen, führen Analytics-Service-Owner und Finanzdirektion eine in der Diagnose festgehaltene zweizyklische Neuausrichtung durch:

- **Woche 1 (Transparenz und Rundungskorrektur)**: Der Analytics-Anbieter veröffentlicht eine anklickbare Formelherkunft neben jeder Vorstandskennzahl und behebt die CSV-Export-Rundungsabweichung, die zuvor manuelle Eingriffe auslöste. Jeder KPI zeigt nun Quelltabelle, Aktualisierungszeitstempel und Rundungsregel direkt im Tooltip, sodass Zweifel an Zwischensummen verschwinden.
- **Woche 2 (Eingabedisziplin)**: Finance setzt den T-2-Eingabeschluss bei Regionalleitungen durch und kennzeichnet verspätete Buchungen sichtbar, damit fehlende Quelldaten nie als Dashboard-Fehler gelten. Ein benannter Finanzanalyst prüft vor Beginn der Abschlusswoche Kostenstellen-Zuordnungen auf standardisierte Codes statt Freitext.
- **Kontrollpunkte Monat 1 und Monat 2**: Beide Seiten gleichen die Endsummen der Vorstandsvorlage mit dem offiziellen Hauptbuch ab und bestätigen den Rückbau paralleler Abgleichtabellen. Der Anbieter protokolliert Support-Reaktionszeiten in der Abschlusswoche, während Finance eingesparte manuelle Abgleichstunden erfasst. Erst nach zwei sauberen Abschlüssen in Folge ohne Handabgleich meldet der Owner wiederhergestellten Wert.

### Ähnliche Prüfungsoptionen zu itil-1.4 unterscheiden

Fragen zu Wert und gemeinsamer Wertschöpfung stellen klassische einseitige IT-Auslieferung moderner geteilter Verantwortung gegenüber. Nutzen Sie diese Prüffilter gegen Distraktoren:
- Verwerfen Sie Optionen, die den Auftrag des Anbieters mit der Erfüllung der initialen Funktionsspezifikation beenden; Wert bemisst sich an Konsumentenergebnissen im Live-Betrieb.
- Verwerfen Sie Optionen, die Login-Summen, Seitenaufrufe oder reine Lizenzeinsparungen als isolierten Wertbeweis nennen, ohne manuelle Nacharbeit, Risiko und Erlebnis zu gewichten.
- Bevorzugen Sie Optionen, die **explizite Anbietermaßnahmen** mit **expliziten Konsumentenpflichten** unter einem gemeinsamen Ergebnisziel koppeln.

:::predict Vorher einschätzen: Ein neues Spesentool weist 98 % Mitarbeiter-Login-Quote auf und senkt die Software-Lizenzkosten um 15 %, doch Buchhaltungskräfte verbringen nun monatlich 40 zusätzliche Stunden damit, falsch zugeordnete Belege zu korrigieren, weil die Kategorie-Masken verwirrend sind. Ist der Gesamtwert eindeutig gestiegen?
**Nein.** Geringere Lizenzkosten und Pflicht-Logins sind nur Teilmetriken. Sobald versteckte manuelle Nacharbeit auf Konsumentenseite, verzögerte Freigaben und schlechtes Erlebnis gegen die Lizenzersparnis gewogen werden, ist der Nettowert wahrscheinlich gesunken, bis sowohl Führungshilfe als auch Eingabepraxis verbessert sind.
:::

:::warning Typische Fehlmuster in der Wertbewertung
- **Spezifikationserfüllung mit Wert verwechseln**: Jede angeforderte Funktion pünktlich zu liefern schafft null Wert, solange Konsumenten dem Ergebnis nicht trauen.
- **100 % der Verantwortung beim Anbieter abladen**: Wer Eingabequalität, Fristen und Nutzungsgewohnheiten des Konsumenten ignoriert, zerstört Co-Creation.
- **Arbeitskosten beim Konsumenten verbergen**: Manuelle Tabellenkorrekturen sind echte Organisationskosten, auch wenn sie auf keiner IT-Rechnung stehen.
- **Pflichtnutzungskennzahlen bejubeln**: Kombinieren Sie Nutzungszahlen stets mit Ergebnispünktlichkeit, Fehlerquoten und dem Abbau von Workarounds.
:::

:::exam-lens Prüfpunkte für Lernziel itil-1.4 in ITIL Foundation (Version 5)
- Bewerten Sie **Wert**, indem Sie wahrgenommenen **Nutzen/Ergebnis** gegen **Kosten**, **Risiko** und **Erlebnis** auf Anbieter- wie Konsumentenseite abwägen.
- Erkennen Sie **gemeinsame Wertschöpfung (Value Co-Creation)** explizit: Achten Sie auf aktive Beiträge von Anbieter und Konsument während der realen Nutzung.
- Verwerfen Sie Antworten, die technische Startlieferung oder rohe Anmeldezahlen als alleinigen Nachweis für laufenden Wert betrachten.
:::
