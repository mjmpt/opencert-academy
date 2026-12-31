---
id: ctfl-l-5.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.1]
lang: de
title: "Testplanung, Beiträge zu Iterationen sowie Eingangs- und Ausgangskriterien"
summary: "Strukturieren Sie einen Testplan nach Umfang, Zeitplan, Risiken und Vorgehen. Erklären Sie den Beitrag von Testern zu Release- und Iterationsplanung und unterscheiden Sie Eingangskriterien (Definition of Ready) von Ausgangskriterien (Definition of Done)."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://scrumguides.org/scrum-guide.html
    title: "The Scrum Guide"
    checked: '2026-12-30'
    expect: ["Definition of Done", "Product Backlog", "Increment"]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Streit über Freigabereife bei einem regionalen Verkehrsunternehmen
Ein Pendlerbahnunternehmen plant ein Quartalsupdate seiner Ticket-App mit kontaktlosem Tap-to-Ride und Tageshöchstpreisen sowie Offline-Prüfung von Tickets. Drei Wochen vor dem Umschalttermin erklärt die Entwicklungsleitung den Feature Freeze für abgeschlossen und bittet QA um Freigabe für Produktion. Die Testleitung lehnt ab: Die Validator-Hardware für Staging kam erst vor zwei Tagen, bei drei zentralen API-Stories fehlen vereinbarte Akzeptanzkriterien und die Regression der Offline-Synchronisierung wurde noch nicht ausgeführt. Beide Teams haben hart gearbeitet, aber keinen gemeinsamen Plan festgelegt, der beschreibt, was vor Testbeginn und vor Testende für die Freigabe gelten muss.
:::

## Warum ein Testplan vor der Testausführung entsteht

Ein **Testplan** hält Testziele, verfügbare Ressourcen, Zeitplan, Risiken und den allgemeinen Ansatz für ein Testprojekt oder Release fest. Durch die Planung kommen praktische Fragen früh auf, solange noch Spezialisten eingestellt, Hardware bereitgestellt, Umfang verhandelt oder Meilensteine verschoben werden können.

Nach CTFL v4.0 (Lernziel FL-5.1.1, K2) erfüllt ein Testplan vier Kernzwecke:

1. **Mittel und Zeitplan zur Erreichung der Testziele festhalten.** Statt sich auf mündliche Absprachen zu verlassen, dokumentiert das Team Aktivitäten je Phase, Verantwortliche und Termine für Umgebungen und Daten.
2. **Ausrichtung an Richtlinie und Strategie zeigen.** Eine Teststrategie gilt oft produktübergreifend. Der Projektplan erklärt, wie das Vorhaben sie umsetzt, oder dokumentiert und begründet Abweichungen. Eine Kompatibilitätsmatrix kann etwa entfallen, wenn die App nur eine Kiosk-Hardwareversion unterstützt.
3. **Erwartungen abstimmen.** Produktmanager, Entwickler, Compliance, Betrieb und Anbieter verstehen „getestet“ unterschiedlich. Der Plan übersetzt Ziele in konkrete Ergebnisse, Meilensteine und Berichtsintervalle.
4. **Erreichbarkeit vereinbarter Kriterien prüfen.** Werden Teststufen, Abdeckungsziele und Personal mit Eingangs- und Ausgangskriterien verknüpft, lässt sich prüfen, ob der Zeitplan den Qualitätsanspruch realistisch unterstützt.

Der Planungsprozess kann so wertvoll sein wie das fertige Dokument. In einem Wasserfallprojekt ist es vielleicht ein einzelnes, festgelegtes Dokument nach einer Vorlage im Stil von ISO/IEC/IEEE 29119-3. In einem agilen Team wird kontinuierlich leichter geplant. Teile stehen in einem Wiki, Release-Board oder CI-Pipeline-Setup und ändern sich mit dem Wissensstand. Die notwendige Planung entfällt dadurch nicht.

## Bestandteile eines vollständigen Testplans

Ein Testplan wird dem Kontext angepasst und deckt üblicherweise sieben Bereiche ab. Die Checkliste verhindert Lücken, etwa Budget für Testausführung einzuplanen, aber Anonymisierung der Testdaten oder Auffrischung der Umgebung zu vergessen.

| Planabschnitt | Leitfragen | Beispiel: Ticket-App |
|---|---|---|
| **Testkontext** | Was ist im und außerhalb des Umfangs? Was sind Ziele und Testbasis? | Im Umfang: Tap-to-Ride-Tageshöchstpreis und Offline-QR-Prüfung. Außerhalb: Firmware der Bahnhofsschranken. Testbasis: Tarifvorgabe v3.2 und PCI-DSS-Hinweise. |
| **Annahmen und Einschränkungen** | Was muss gelten und welche Grenzen beschränken die Ausführung? | Staging-Validatoren spiegeln Produktionsfirmware. Sechs Wochen bis zum Herbstfahrplan. |
| **Beteiligte** | Wer arbeitet mit, welche Rollen und Schulungen sind nötig? | QA-Leitung, iOS-/Android-Entwickler, Sicherheitsarchitekt und zwei externe Barrierefreiheitstester mit Screenreader-Schulung. |
| **Kommunikation** | Wie oft, über welche Kanäle und Vorlagen wird Status geteilt? | Tägliche Defekttriage um 09:30 im Chat, CI-Dashboard für Smoke-Läufe, wöchentliche Zusammenfassung an die Betriebsleitung. |
| **Risikoregister** | Welche Produkt- und Projektrisiken bedrohen Qualität, Termin oder Compliance? | Produktrisiko: doppelte Abbuchung nach Mobilfunkausfall. Projektrisiko: verspätete zertifizierte NFC-Testkarten. |
| **Testansatz** | Welche Stufen, Arten, Verfahren, Ergebnisse, Unabhängigkeit, Kriterien, Metriken, Daten und Umgebungen sind nötig? | API-Vertragstests in CI, Äquivalenzklassen und Grenzwertanalyse für Fahrpreisdeckel, unabhängiger Penetrationstest, synthetische Fahrgastprofile. |
| **Budget und Zeitplan** | Welcher Aufwand und welches Budget stehen bereit, wann sind Meilensteine? | 480 Tester-Personenstunden, $14,000 Cloud-Gerätefarm, UAT vom 12. bis 19. Oktober. |

Der Abschnitt **Testansatz** ist der operative Kern. Er verbindet allgemeine Teststrategie (Leitlinien zu Automatisierung, Unabhängigkeit und Werkzeugen) mit den konkreten Release-Risiken. Hier werden auch Abweichungen von Richtlinie oder Strategie samt Genehmigung genannt.

Die sieben Bereiche hängen voneinander ab. Der Umfang bestimmt, welche Testziele verfolgt werden. Risiken beeinflussen, welche Teststufen und Verfahren den größten Nutzen haben. Ressourcen und Zeitplan müssen wiederum zu diesen Verfahren und den vereinbarten Kriterien passen. Fehlt zum Beispiel ein NFC-Testgerät, lässt sich die geplante Prüfung der kontaktlosen Zahlung nicht einfach als erledigt behandeln. Der Plan macht diese Abhängigkeit sichtbar und benennt, wer die Bereitstellung verfolgt und welche Ausweichlösung geprüft wird.

Ein brauchbarer Plan bleibt während des Projekts als gemeinsame Referenz verfügbar. Wenn sich ein Risiko ändert, eine Umgebung später bereitsteht oder sich der Umfang verschiebt, kann das Team die Folgen für Aufwand, Abdeckung und Termin gemeinsam beurteilen. Dadurch wird der Testplan nicht zu einer einmaligen Freigabeübung. Er hilft den Beteiligten, begründete Entscheidungen zu treffen und Abweichungen nachvollziehbar zu dokumentieren. Eine Anpassung des Plans ersetzt dabei nicht die Zustimmung der Personen, die den Umfang, den Termin oder das verbleibende Risiko verantworten.

:::predict Ein Team legt seinen Testplan als kurze, fortlaufend gepflegte Confluence-Seite statt als unterschriebenes 40-seitiges PDF ab. Ist das nach CTFL v4.0 trotzdem ein gültiger Testplan?
Ja. Entscheidend sind Inhalt und Zweck, nicht Dateiformat oder Seitenzahl. Sind Ziele, Umfang, Ansatz, Risiken, Kriterien, Rollen, Kommunikation und Zeitplan enthalten, eignet sich ein leichtgewichtiges gepflegtes Dokument oder ein strukturiertes, mit CI verknüpftes Board für iterative und DevOps-Kontexte.
:::

## Beitrag der Tester zu Release- und Iterationsplanung

In iterativen und agilen SDLCs gibt es zwei Planungshorizonte (FL-5.1.2, K1): **Releaseplanung** blickt über mehrere Iterationen bis zu einem lieferbaren Produktinkrement oder wichtigen Meilenstein. **Iterationsplanung** legt fest, was das Team in einem einzelnen kommenden Sprint oder einer Iteration übernimmt.

Tester sollten nicht erst nach der Planung eine Ticketliste erhalten. So werden Tests zum Engpass und Mehrdeutigkeiten erst nach dem Programmieren sichtbar. Werden Tester früh einbezogen, verlagert sich Fehlervermeidung nach vorne:

- **Bei der Releaseplanung** helfen Tester, das Product Backlog in klare, testbare User Stories und konkrete Akzeptanzkriterien zu überführen. Mit Product Ownern und Architekten machen sie hohe Produkt- und Projektrisiken früh sichtbar, schätzen Testarbeit kommender Backlog-Einträge, definieren den übergreifenden Testansatz und planen über Iterationen reichende Arbeiten wie Performance-Baselines, Sicherheitsprüfungen und regulatorische Freigaben.
- **Bei der Iterationsplanung** prüfen Tester einzelne Stories genauer. Sie analysieren Risiken, hinterfragen untestbare Formulierungen wie „schneller Checkout“ oder „intuitive Fehlermeldungen“, zerlegen Stories in Entwicklungs- und Testaufgaben (Datenaufbau, automatisierte Prüfungen, explorative Charters, Barrierefreiheitsprüfungen), schätzen Aufwand und klären funktionale wie nichtfunktionale Anforderungen vor dem Programmieren.

Bei der Story zum Fahrpreisdeckel fragt der Tester in der Releaseplanung, ob der Tagesdeckel um Mitternacht Ortszeit oder um 03:00 zum Beginn des Verkehrstages zurückgesetzt wird. Die frühe Antwort verhindert eine Architekturänderung drei Sprints später. In der Iterationsplanung entstehen daraus konkrete Aufgaben: Grenzprüfungen für 02:59:59 und 03:00:00, synthetische Tap-Sequenzen über die Zeitumstellung hinweg und Prüfung der Offline-Synchronisierung, wenn zwei Taps in falscher Reihenfolge ankommen.

## Eingangskriterien und Ausgangskriterien: Qualität an beiden Enden sichern

Jede Teststufe und Testaktivität profitiert von klaren **Eingangskriterien** und **Ausgangskriterien** (FL-5.1.3, K2). Eingangskriterien sind Voraussetzungen für einen verantwortbaren Start. Ausgangskriterien legen fest, was erfüllt sein muss, bevor die Aktivität als abgeschlossen gilt.

| Aspekt | Eingangskriterien | Ausgangskriterien |
|---|---|---|
| **Leitfrage** | Können wir diese Aktivität beginnen, ohne Aufwand zu verschwenden? | Liegen genug Nachweise vor, um die Aktivität verantwortbar zu beenden? |
| **Agiles Gegenstück** | **Definition of Ready (DoR)** für Stories vor Entwicklung oder Test | **Definition of Done (DoD)** mit objektiven Qualitätsmaßstäben für ein lieferbares Inkrement |
| **Schwerpunkt** | Bereitstellung von Eingaben, Menschen, Werkzeugen, Daten, Umgebungen und stabilem Basis-Build | Testtiefe, Restrisiko, Defektlage und Vollständigkeit der Ergebnisse |
| **Beispiele** | Testbare, genehmigte Anforderungen; bereitgestellte Umgebung; anonymisierte Testdaten geladen; Smoke-Suite erfolgreich; Testfälle geprüft | Zielabdeckung von Anforderungen oder Code erreicht; keine offenen kritischen Defekte; statische Reviews abgeschlossen; Regression automatisiert und bestanden; alle Defekte erfasst |
| **Folge bei Missachtung** | Häufiger Stillstand, Nacharbeit, höhere Kosten und unvorhersehbarer Verzug | Ungeprüftes Risiko gelangt in nächste Teststufe oder Produktion und verursacht Hotfixes oder Ausfälle |

Ausgangskriterien verwenden oft zwei Arten von Messgrößen:

- **Gründlichkeitsmaße** legen numerische Schwellen fest, etwa Statement- oder Branch Coverage, höchstens zulässige offene Defekte je Schweregrad oder Anteil behobener fehlgeschlagener Testfälle.
- **Binäre Kriterien** definieren eindeutige Ja/Nein-Prüfpunkte: Wurden alle geplanten Fälle ausgeführt, statische Reviews durchgeführt, Anomalien erfasst und automatisierte Regressionstests in CI bestanden?

Eine Feinheit im CTFL-Syllabus: **Zeit- oder Budgetende kann ebenfalls ein gültiges Ausgangskriterium sein.** Tests wegen eines regulatorischen Starttermins oder erschöpfter Finanzierung zu beenden, ist nur dann professionell vertretbar, wenn Beteiligte verbleibende Abdeckungslücken und Defekte prüfen, das Restrisiko verstehen und die Fortsetzung ohne weitere Tests formell akzeptieren.

Kriterien sollten so formuliert sein, dass das Team ihren Status anhand von Nachweisen beurteilen kann. „Die Tests sind ausreichend“ ist schwer einheitlich auszulegen. Ein Ziel für die Anforderungsabdeckung, eine festgelegte Obergrenze für offene Defekte oder der dokumentierte Abschluss aller geplanten Reviews ist konkreter. Auch ein binäres Kriterium braucht einen klaren Bezug: Ein Test gilt erst als ausgeführt, wenn sein Ergebnis festgehalten und ein Fehler bei Bedarf im Defektmanagement erfasst wurde. Kriterien sind außerdem auf die jeweilige Testaktivität zuzuschneiden. Was für einen Systemtest sinnvoll ist, muss nicht unverändert für eine explorative Sitzung oder einen Abnahmetest gelten.

Eingangskriterien schützen den Einsatz von Zeit und Ressourcen, indem sie erkennbare Hindernisse vor dem Start offenlegen. Sie können fehlende Testdaten, eine nicht verfügbare Umgebung, ungeklärte Anforderungen oder einen instabilen Build sichtbar machen. Ausgangskriterien beantworten eine andere Frage: Welche Ergebnisse und offenen Risiken sind am Ende bekannt, und reicht die Evidenz für die nächste Entscheidung? Ein Testteam sollte diese beiden Fragen getrennt halten. Ein stabiler Build kann den Start ermöglichen, beweist aber für sich allein weder ausreichende Abdeckung noch akzeptables Restrisiko.

:::warning Definition of Ready nicht als starre bürokratische Schranke behandeln
In Scrum und ähnlichen iterativen Modellen ist die **Definition of Done** eine formelle Zusage für die Qualität des Inkrements. Die **Definition of Ready** ist eine hilfreiche gemeinsame Checkliste bei der Backlog-Verfeinerung. Wird die Zusammenarbeit an einer dringenden Story verweigert, weil ein Feld fehlt, schaden Eingangskriterien dem Arbeitsfluss. Nutzen Sie sie, um Risiken sichtbar zu machen und Gespräche auszulösen, nicht als Ausrede.
:::

## Eingang und Ausgang am Streit um die Ticket-App anwenden

Ein leichter Release-Testplan, den beide Teams sechs Wochen zuvor vereinbart hätten, hätte drei Sachverhalte sichtbar gemacht:

1. **Eingangskriterien für den Systemtest waren nicht erfüllt.** Ohne Akzeptanzkriterien für drei API-Stories war die Testbasis unvollständig. Die späte NFC-Hardware verletzte eine Umgebungsbedingung. Statt den Test als „im Plan“ darzustellen, hätte das Team sofort ein Projektrisiko gemeldet.
2. **Ausgangskriterien unterscheiden Testabschluss vom Code Freeze.** Ein abgeschlossener Code Freeze erfüllt eine *Eingangsbedingung* für Systemregression, aber keine *Ausgangsbedingung* für Produktionsfreigabe.
3. **Beteiligte entscheiden über das Risiko.** Besteht die Leitung trotz unvollständiger Regression der Offline-Synchronisierung auf dem Termin, dokumentiert die Testleitung die unerfüllten Ausgangskriterien, beziffert das Risiko doppelter Fahrgastabbuchungen und bittet Product Owner und Betriebsleitung, die Freigabe zu verschieben oder das Restrisiko ausdrücklich zu akzeptieren.

:::exam-lens CTFL v4.0 zu 5.1.1 bis 5.1.3
Szenariofragen können prüfen, wo ein Planinhalt hingehört: Abweichungen von der Teststrategie stehen im **Testansatz**, verspätete Lieferantenhardware im **Risikoregister** oder unter **Annahmen und Einschränkungen**. Unterscheiden Sie **Releaseplanung** (längerer Horizont, Product Backlog, gesamter Testansatz) von **Iterationsplanung** (ein Sprint, Testbarkeit der Story, Aufgabenzerlegung) sowie **Definition of Ready** (Eingangskriterium) von **Definition of Done** (Ausgangskriterium). Zeit- oder Budgetende kann Tests vor vollständiger Erfüllung der Ausgangskriterien stoppen, wenn Beteiligte das Risiko prüfen und akzeptieren.
:::
