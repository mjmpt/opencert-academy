---
id: ctfl-l-5.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.3]
lang: de
title: "Testmonitoring, Teststeuerung, Testabschluss, Kennzahlen und Berichte"
summary: "Verknüpfen Sie Monitoringdaten mit Steuerungsmaßnahmen, kennen Sie sieben Kategorien von Testkennzahlen, unterscheiden Sie Fortschritts- und Abschlussberichte und wählen Sie zielgruppengerechte Kommunikationswege."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://docs.gitlab.com/ci/testing/unit_test_reports/
    title: "Unit test reports (GitLab Docs)"
    checked: '2026-12-30'
    expect: ["unit test", "junit", "pipeline", "report"]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Kennzahlen geraten während eines Payroll-Sprints aus dem Takt
Zur Hälfte eines zweiwöchigen Sprints steigt die Ausführungsanzeige automatisierter Tests bei einem Payroll-Plattformteam stetig von 40 % auf 75 %. Die Leitung glaubt, das Release liege gut im Zeitplan. Gleichzeitig zeigt das CI-Dashboard 14 neu gemeldete Defekte hoher Schwere bei Steuerberechnungen, zwei blockierte Testumgebungen und keinen ausgeführten Test für die risikoreichen State-Tax-Skripte. Tester hatten schnelle Standardpfade bevorzugt. Der reine Ausführungsprozentsatz wirkte beruhigend. Eine schlechte Auswahl von Kennzahlen und unzureichende Berichte verschleierten das tatsächliche Release-Risiko bis spät im Sprint.
:::

## Monitoring, Steuerung und Abschluss verbinden

Drei miteinander verbundene Managementaktivitäten halten Tests über ihren Lebenszyklus mit den Projektzielen in Einklang:

- **Testmonitoring** sammelt laufend sachliche Daten zu Fortschritt, Produktqualität, Risiken, Defekten und Ressourceneinsatz. Es vergleicht den tatsächlichen Testverlauf mit dem Testplan und prüft, ob Ausgangskriterien wie Risiko- und Anforderungsabdeckung oder Akzeptanzkriterien erreicht werden.
- **Teststeuerung** reagiert auf Monitoringdaten mit **Steuerungsmaßnahmen**, also konkreten Korrekturen zur wirksamen und effizienten Ausrichtung der Tests. Beispiele: Tests neu priorisieren, wenn ein Risiko zum aktiven Problem wird; Eingangskriterien eines Testobjekts nach wiederholter Nacharbeit neu prüfen; den Zeitplan wegen einer verspäteten Umgebung anpassen; Spezialisten zur Beseitigung eines Engpasses einsetzen oder bei echter Umfangsänderung eine Anpassung der Ausgangskriterien beantragen.
- **Testabschluss** erfolgt am Ende eines Meilensteins, einer Iteration, Teststufe oder eines Projekts. Testware wird gesammelt und archiviert, Defekte werden bearbeitet oder zurückgestellt, Lessons Learned für künftige Releases erfasst, die Tests mit dem ursprünglichen Plan verglichen und ein Abschlussbericht erstellt.

Ohne Monitoring wird Steuerung zum Raten. Ohne Steuerung führt Monitoring zu Diagrammen, auf die niemand reagiert.

## Kennzahlen beim Testen

Für objektives Monitoring erfassen Teams quantitative **Testkennzahlen**, statt sich nur auf Bauchgefühl zu verlassen (FL-5.3.1, K1). CTFL v4.0 nennt sieben zentrale Gruppen, die unterschiedliche Fragen beantworten:

| Kennzahlengruppe | Leitfrage | Beispiele |
|---|---|---|
| **Projektfortschritt** | Kommt die Projektarbeit insgesamt planmäßig voran? | Aufgabenabschluss, Ressourceneinsatz, verbrauchter gegenüber geplantem Aufwand |
| **Testfortschritt** | Wie weit sind geplante Testaktivitäten? | Anteil ausgeführter Testfälle, Anzahl bestanden/fehlgeschlagen/blockiert, Anteil automatisierter Tests |
| **Produktqualität** | Wie gut erfüllt die Software Qualitätsziele? | Verfügbarkeit, mittlere Reaktionszeit, Zuverlässigkeitswerte, mittlere Zeit zwischen Ausfällen |
| **Defekte** | Wie viele Defekte treten auf, wie entwickeln sie sich und wie wirksam ist ihre Erkennung? | Gefundene gegenüber behobenen Defekten, Defektdichte je KLOC oder Story Point, Defekterkennungsrate (DDP), offene Defekte nach Schwere |
| **Risiko** | Wie viel Produktrisiko ist noch nicht behandelt? | Restrisikograd, Zahl ungetesteter Hochrisikobereiche, Anteil geminderter kritischer Risiken |
| **Abdeckung** | Wie gründlich wurden Testbasis oder Code geprüft? | Anforderungs-, User-Story- und Akzeptanzkriterienabdeckung, Statement Coverage, Branch Coverage |
| **Kosten** | Wird das Testbudget wirtschaftlich eingesetzt? | Testgesamtkosten, Kosten je gefundenem Defekt, Qualitätskosten der Organisation für Prävention, Bewertung und interne/externe Fehler |

Ein häufiger Fehler zeigt sich beim Payroll-Team: Vertrauen auf **eine einzelne eindrucksvolle Kennzahl**. 75 % ausgeführte Testfälle sagen wenig aus, wenn sie nur risikoarme Oberflächen abdecken und kein State-Tax-Test lief. Kombinieren Sie Testfortschritts- mit **Risiko-, Defekt- und Abdeckungskennzahlen**. Ebenso belohnt die rohe Anzahl „gefundener Bugs“ triviale Tippfehler und verschleiert durchgerutschte Ausfälle, wenn Schwere und **Defekterkennungsrate** (Anteil vor dem Release erkannter gegenüber erst von Kunden entdeckten Defekten) fehlen.

:::predict Ein Team meldet 92 % Statement Coverage durch automatisierte CI-Unit-Tests. Kunden berichten trotzdem jeden Monat über fehlerhafte Payroll-Abzüge. Welche zwei fehlenden Kennzahlensichten erklären den blinden Fleck?
Erstens könnte die **Anforderungs- und Risikoabdeckung** unvollständig sein, wenn Steuerregeln oder Sonderfälle nie in Spezifikationen und Tests aufgenommen wurden. Zweitens zeigen **Defektkennzahlen** wie Defekterkennungsrate (DDP) und in Produktion entdeckte Defekte, ob Tests wirklich relevante Fehler finden oder nur Codezeilen mit schwachen Assertions ausführen.
:::

## Testfortschritts- und Testabschlussberichte

Berichte übersetzen Kennzahlen in verständliche Darstellungen für Entscheidungen (FL-5.3.2, K2). CTFL v4.0 unterscheidet zwei Hauptarten. In ISO/IEC/IEEE 29119-3 heißen Fortschrittsberichte auch *Teststatusberichte*.

| Merkmal | Testfortschrittsbericht | Testabschlussbericht |
|---|---|---|
| **Zeitpunkt** | Regelmäßig während aktivem Monitoring und aktiver Steuerung, täglich, pro Sprint oder wöchentlich | Einmal beim Testabschluss für Projekt, Release, Teststufe oder Zyklus, möglichst nach Erreichen der Ausgangskriterien |
| **Hauptzweck** | Laufende **Teststeuerung** unterstützen und Abweichungen früh melden, damit Zeitplan, Personal, Umfang oder Pläne angepasst werden können | Abgeschlossene Testarbeit zusammenfassen, Qualität gegenüber ursprünglichen Zielen und Ausgangskriterien bewerten und künftige Zyklen informieren |
| **Datenquellen** | Aktuelle Tracking-Tools, CI-Dashboards, Defekttracker, tägliche Umgebungsprotokolle | Zusammengefasste Fortschrittsberichte, abschließender Defektbestand, Abdeckungsstände, Retrospektivnotizen |
| **Kerninhalt** | Berichtszeitraum; Fortschritt gegenüber Plan und Abweichungen; aktuelle Hindernisse und Umgehungen; Kennzahlen; neue oder veränderte Risiken; Tests für den nächsten Zeitraum | Zusammenfassung für Führungskräfte; Qualitäts- und Testbewertung gegen Plan, Ziele und Ausgangskriterien; Abweichungen bei Zeitplan, Dauer und Aufwand; Hindernisse und Umgehungen; konsolidierte Kennzahlen; nicht geminderte Risiken und offene Defekte; **Lessons Learned** |
| **Form und Häufigkeit** | Häufig, im agilen Team oft leichtgewichtig oder informell; für Führungskräfte knapp formatiert | Formelles Schema, einmal pro Meilenstein erstellt und für Audit sowie historische Schätzungen archiviert |

Beide Berichte enthalten Kennzahlen, Hindernisse und Abweichungen. Prüfungsfragen zielen oft auf die **eindeutigen Unterschiede**. Nur der **Fortschrittsbericht** blickt auf Tests im *nächsten Berichtszeitraum*, um unmittelbare Steuerungsmaßnahmen zu ermöglichen. Nur der **Abschlussbericht** bewertet das Erreichen der Ausgangskriterien über den gesamten Zyklus, führt nicht geminderte Risiken und offene Defekte auf und erfasst **Lessons Learned** zur Verbesserung späterer Schätzungen und Abläufe.

## Statuskommunikation auf die Zielgruppe abstimmen

Auch ein korrekter Bericht hilft nicht, wenn Format oder Häufigkeit unpassend sind oder Fachsprache die Leser überfordert (FL-5.3.3, K2). Teams nutzen fünf Hauptkanäle:

1. **Mündliche Kommunikation:** Stand-ups, kurze Abstimmungen am Arbeitsplatz und Sprint Reviews. Schnell und interaktiv, aber Entscheidungen sollten anschließend festgehalten werden.
2. **Dashboards:** Live-Ansichten von CI/CD-Pipelines, JUnit-Berichte, Kanban-Boards und Sprint-Burndown-Diagramme. Sie zeigen laufend den Status und plötzliche Regressionen, sofern alle die Farben richtig interpretieren.
3. **Elektronische Kanäle:** Chat, Sofortnachrichten und E-Mail-Zusammenfassungen. Sie eignen sich für asynchrone Schichtübergaben und schnelle Eskalationen, können aber ohne Auswahl unübersichtlich werden.
4. **Online-Dokumentation:** Gemeinsame Wikis, versionierte Testzusammenfassungen und Release-Reife-Seiten als zentrale Verknüpfung von Defekten, Risikoentscheidungen und Testnachweisen.
5. **Formelle Testberichte:** Strukturierte Fortschritts- und Abschlussdokumente nach ISO/IEC/IEEE 29119-3 oder Vorlagen regulierter Bereiche wie Gesundheitswesen, Finanzen und Automobilindustrie.

Kanal und Detailgrad richten sich nach **Bedarf der Zielgruppe**, Teststrategie der Organisation, regulatorischen Pflichten und Teamstruktur:

- **Teammitglieder (Entwickler und andere Tester)** profitieren von Live-CI-Dashboards, kurzen mündlichen Updates und direkten Links zu fehlgeschlagenen Testprotokollen, damit sie Ursachen schnell beheben.
- **Product Owner und Fachbeteiligte** interessieren sich für Funktionsbereitschaft, offene benutzerrelevante Defekte, verbleibende Produktrisiken und bestandene Akzeptanzkriterien, nicht für rohe Stacktraces oder Unit-Test-Zahlen.
- **Führungskräfte und Release-Gremien** benötigen knappe Trends: Freigabestatus gegenüber Ausgangskriterien, Kosten- und Terminabweichungen, kritische Restrisiken und Compliance-Nachweise.
- **Verteilte Teams über Zeitzonen hinweg** brauchen häufiger schriftliche elektronische Zusammenfassungen, strukturierte Online-Dokumentation und formelle Berichte. Informelle Gespräche erreichen Kollegen in anderen Zeitzonen nicht.

:::warning Kennzahlen als Diagnose verwenden, nicht als Strafe
Wer Boni oder Leistungsbeurteilungen direkt an Defektzahlen oder Testtempo bindet, verzerrt Verhalten: Entwickler melden Defekte seltener offen, Tester blähen einfache Abläufe auf, um mehr bestandene Tests zu zählen. Behandeln Sie Kennzahlen als Entscheidungsgrundlage zur Risikominderung und Verbesserung der Lieferung.
:::

## Den Payroll-Sprintbericht neu formulieren

Ein ehrlicher Zwischenbericht ersetzt die irreführende Überschrift „75 % ausgeführt“ durch konkrete Erkenntnisse:

- **Status gegenüber Plan:** Gemessen an der Testanzahl sind 75 % ausgeführt. Bei risikoreichen Bereichen liegt das Team **hinter dem Plan**, da State-Tax-Skripte wegen zweier blockierter Umgebungen zu 0 % ausgeführt wurden.
- **Wichtige Kennzahlen:** 14 neue Defekte hoher Schwere bei Steuerberechnungen sind offen; mittlere Behebungsdauer 36 Stunden; Anforderungsabdeckung der zentralen Steuerberechnungen 22 %.
- **Hindernisse und Umgehungen:** Nächtliche Synchronisierungsjobs der Staging-Datenbank sind fehlgeschlagen. DevOps stellt bis 13:00 einen Snapshot wieder her, während Tester lokal zustandslose Berechnungsprüfungen ausführen.
- **Neue oder veränderte Risiken:** Verspätete Tests der State-Tax-Regeln erhöhen das Risiko falscher Quartalsabzüge. Nötig sind eine sofortige Wiederherstellung der Umgebung und eine neue Testpriorisierung.
- **Nächster Zeitraum und Steuerungsmaßnahme:** Risikoarme UI-Prüfungen pausieren, zwei Tester nach Wiederherstellung der Staging-Umgebung für State-Tax-Prüfungen einsetzen und die Freigabereife 48 Stunden vor dem Umschalttermin neu bewerten.

Dieser halbe Seitenbericht liefert der Leitung die nötigen Belege für eine Steuerungsmaßnahme, bevor der Freigabetag erreicht ist.

Kennzahlen sind nur dann hilfreich, wenn ihre Definition und ihr Bezugszeitraum klar sind. Ein Anstieg der offenen Defekte kann beispielsweise auf mehr gefundene Fehler, eine langsamere Behebung oder beides zurückgehen. Vergleichen Sie deshalb nicht nur einzelne Werte. Prüfen Sie, wie sie erhoben wurden und welche Entscheidung sie unterstützen sollen. Eine gut gewählte Darstellung macht Abweichungen sichtbar, ohne aus einer Kennzahl allein eine unbelegte Ursache abzuleiten.

:::exam-lens Wichtige Unterscheidungen in Abschnitt 5.3
CTFL v4.0 stellt gern **Testmonitoring** (Informationen sammeln) der **Teststeuerung** (Korrekturmaßnahmen anweisen) gegenüber. Beschreibt eine Antwort eine geänderte Testreihenfolge, zusätzliches Personal oder geänderte Ausgangskriterien, handelt es sich um Steuerung. Bei Berichten unterscheiden Sie **Tests im nächsten Zeitraum** (Fortschrittsbericht) von **Lessons Learned und Bewertung der Ausgangskriterien** (Abschlussbericht). Bei Kommunikation zählen Zielgruppe, passende Formalität und Kennzahlendetail sowie die geografische Verteilung des Teams.
:::
