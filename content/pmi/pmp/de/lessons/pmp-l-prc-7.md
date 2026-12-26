---
id: pmp-l-prc-7
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-7]
lang: de
title: "Qualität planen und optimieren: Anforderungen und Prozesse"
summary: "Erheben Sie Qualitätsanforderungen, planen Sie Qualitätsprozesse und Werkzeuge und setzen Sie den Qualitätsplan um."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["180 questions", "4 hours", "People 33%", "Process 41%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "PMP exam update and domain weights (PMI)"
    checked: 2026-12-12
    expect: ["Business Environment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Projektszenario
Ein Medizingeräteanbieter führt ein Berichts-Dashboard ein, das von Laborgeräten gespeist wird. Krankenhäuser achten vor allem auf Kennzeichnungen zur Ergebnisgenauigkeit und auf Prüfspuren. Aufsichtsbehörden achten auf Kalibrierungsnachweise und Änderungshistorie. Ärztliches Personal achtet auf die Durchlaufzeit von der Probe bis zum lesbaren Bericht. Das erste Release besteht die Funktionstests, doch zwei Krankenhäuser lehnen es ab: Kennzeichnungen nutzen das falsche Farbschema, und die Prüfspur kann nicht rekonstruieren, wer ein Ergebnis geändert hat. Die Qualitätsleitung muss Anforderungen je Stakeholder erheben, passende Prozesse und Werkzeuge planen und den Plan als laufendes System umsetzen statt als Testphase ganz am Ende.
:::

## Qualitätsanforderungen und zweckmäßige Prozesse

### Qualitätsanforderungen stammen getrennt von jedem Stakeholder

**Qualitätsanforderungen stammen getrennt von jedem Stakeholder**: Qualitätsanforderungen beschreiben die Merkmale, die ein Liefergegenstand erfüllen muss, und die Standards, denen er genügen muss. Sie werden getrennt je Stakeholdergruppe erhoben, weil jede Gruppe andere Eigenschaften bewertet. Krankenhäuser verlangen Genauigkeitskennzeichnungen in ihrem Farbschema und vollständige Prüfspuren. Aufsichtsbehörden verlangen Kalibrierungsrückverfolgbarkeit und kontrollierte Änderungsprotokolle. Ärztliches Personal verlangt Durchlaufzeiten innerhalb definierter Minuten. Ein einziges gemischtes Zufriedenheitsziel hätte jede Ablehnungsursache übersehen, weil jede Anforderung bei einer anderen verantwortlichen Stelle liegt. Jeder Eintrag hält Quelle, geltenden Standard, Kennzahl und Abnahmepunkt fest.

Beurteilen Sie erhobene Anforderungen danach, ob jede eine Stakeholder-Quelle, gegebenenfalls einen Standard und ein messbares Kriterium trägt.

### Qualität wird in Prozesse geplant, nicht am Ende hineingetestet

**Qualität wird in Prozesse geplant, nicht am Ende hineingetestet**: Qualitätsplanung wählt Prozesse und Werkzeuge, die Fehler verhindern oder effizient erkennen: Entwurfsprüfungen für Farbschemata, automatisierte Prüfung der Prüfspur, Kalibrierungs-Gates vor dem Release und Stichprobenregeln für die Durchlaufzeit. Beide Dashboard-Fehler waren früh im Prozess erkennbar: das Farbschema in der Entwurfsprüfung und die Rekonstruktion der Prüfspur während der Umsetzung, zu einem Bruchteil der Kosten einer Krankenhausablehnung. Die Prozessauswahl wägt Fehlerkosten je Phase ab: Prävention kostet Analysezeit, Prüfung kostet Laufzeit, Fehler kosten Vertrauen und Vertragsstrafen.

Beurteilen Sie den Qualitätsplan danach, ob jede wichtige Anforderung vor Ende der Umsetzung einem Präventions- oder Prüfprozess zugeordnet ist.

### Werkzeuge und Techniken passen zur Fehlerart

**Werkzeuge und Techniken passen zur Fehlerart**: Qualitätswerkzeuge werden passend zum jeweiligen Fehlerbild gewählt. Fehlersammellisten zählen Farbfehler je Klinik. Ursache-Wirkungs-Analysen strukturieren, warum die Prüfspur nicht rekonstruierbar war. Regelkarten verfolgen Schwankungen der Durchlaufzeit nach Stunde. Flussdiagramme machen den Änderungsweg sichtbar, sodass ein fehlender Protokollschritt sofort auffällt. Die Qualitätsleitung vermeidet Modewerkzeuge und hält je Wahl den Grund fest: dieses Werkzeug für diese Anforderung mit diesem Nachweis an diesem Gate. Eine Regelkarte, die Schwankungen in einer Geräteschicht zeigt, löst eine Personalprüfung aus und führt zu operativer Verbesserung.

Beurteilen Sie die Werkzeugwahl danach, ob jedes Werkzeug eine Fehlerart und die unterstützte Entscheidung benennt.

### Die Umsetzung erzeugt Nachweise an Gates

**Die Umsetzung erzeugt Nachweise an Gates**: Umsetzung bedeutet, die geplanten Prozesse auszuführen und an jedem Gate Nachweise zu erzeugen: abgeschlossene Prüfprotokolle, Rekonstruktionstests der Prüfspur und an Releaseversionen gekoppelte Kalibrierungsfreigaben. Laufende Qualitätsprüfungen während der Entwicklung erkennen Drift früh, und regulatorische Prüfungen gleicht das Team gegen die geplanten Normklauseln ab. Die Nachlieferung besteht die Abnahme, weil Nachweise für Farbschema und Prüfspur direkt mit dem Build geliefert werden statt als Versprechen. Fragt ein Krankenhaus Monate später nach einer Ergebnisänderung, antwortet die Prüfspur in Minuten.

Beurteilen Sie die Umsetzung danach, ob Gate-Nachweise je Anforderung datiert und mit der freigegebenen Releaseversion verknüpft vorliegen.


## Qualität einbauen statt spät prüfen

Planen Sie die Qualität für das Dashboard über Stakeholder-Anforderungen, Prozesswahl, Werkzeuge und Gate-Nachweise.

1. Erheben Sie Qualitätsanforderungen je Stakeholdergruppe mit Quelle, Standard, Kennzahl und Abnahmepunkt.
2. Ordnen Sie jede Anforderung Präventions- und Prüfprozessen unter Berücksichtigung der Fehlerkosten je Phase zu.
3. Wählen Sie Werkzeuge je Fehlerart und halten Sie die Entscheidung fest, die jedes Ergebnis stützen muss.
4. Verankern Sie Gate-Nachweise im Releaseprozess: geschlossene Reviews, Rekonstruktionstests und Kalibrierungsfreigaben.
5. Führen Sie Farbschema-Prüfung und Rekonstruktionstest am aktuellen Build durch und protokollieren Sie Befunde.
6. Liefern Sie das Release mit versionsgebundenem Nachweispaket zur Abnahme an die Krankenhäuser aus.

```text
Qualitätsplan: Gate-Nachweise (Auszug)
Kennzeichnungskonvention: Designprüfung unterschrieben, 2 Farbfehler vor Baubeginn behoben
Auditpfad: Rekonstruktionstest 40 von 40 Änderungen rückverfolgt, Nachweise mit Release 2.1 verknüpft
Kalibrierung: Gate-Protokoll je Instrument, Release bis zum Abschluss blockiert
Durchlaufzeit: Regelkarte nach Stunde, Abweichung auf Nachtbesetzung zurückgeführt
Abnahme: Krankenhäuser nehmen das Release mit Nachweispaket an
```

Die Gate-Nachweise zeigen Qualität in der Entwicklung statt Behauptungen danach. Die Entwurfsprüfung fand das Farbschema früh, als die Korrektur Stunden statt einer Ablehnung kostete. Der Rekonstruktionstest belegt die Prüfanforderung mit einer Zahl statt einer Meinung. Die Verknüpfung mit Release 2.1 erlaubt später eine präzise Antwort auf jede Rückfrage.

| Anforderung | Prozess | Gate-Nachweis |
|---|---|---|
| Farbschema | Entwurfsprüfung | Unterzeichnetes Review, Fehler geschlossen |
| Prüfspur | Rekonstruktionstest | 40 von 40 nachvollzogen |
| Kalibrierung | Release-Gate | Freigabe je Gerät |

## Praktische Stolpersteine in der Umsetzung

- **Qualität als Abschlusstest.** Im Entwurf erkennbare Fehler werden zu teuren Krankenhausablehnungen.
- **Gemischte Qualitätsziele.** Ein pauschales Zufriedenheitsziel verdeckt genau die Kriterien, die bei der Abnahme scheitern.
- **Werkzeuge nach Mode.** Diagramme ohne Fehlerart oder Entscheidung enden in Aktenordnern.
- **Nachweise später versprechen.** Gate-Aussagen ohne datierte Verknüpfung zur Build-Version brechen bei der ersten Prüfung.
- **Reviews ohne Abschluss.** Notierte und ignorierte Befunde machen Qualitäts-Gates zu Theater.

:::predict Ein Team entdeckt in der letzten Benutzerabnahme kurz vor dem Start Dutzende kritischer Fehler und verschiebt den Start um drei Wochen. Welcher Qualitätswandel verhindert eine Wiederholung?
Wechseln Sie von **später Prüfung** zu **eingebauter Prävention**: klare Akzeptanzkriterien, automatisierte Unit- und Integrationstests, Peer-Reviews, Continuous-Integration-Gates und laufende Qualitätsaudits.
:::

:::warning Güteklasse (Grade) ist nicht Qualität (Quality)
Eine niedrige **Güteklasse** (einfacher Funktionsumfang für budgetbewusste Nutzende) ist völlig akzeptabel, wenn sie vorab vereinbart wurde; niedrige **Qualität** (Fehler, Abstürze, verfehlte Anforderungen) ist auf keiner Stufe akzeptabel.
:::

### Qualität in iterative Releases einbetten

Halten Sie in agilen und hybriden Projekten die **Definition of Done** in jedem Sprint ausdrücklich und unverhandelbar fest. Automatisierte Regressionstests, Peer-Reviews, Sicherheitsscans und Barrierefreiheitstests fangen Fehler ab, solange Korrekturen günstig sind.

### Die beiden Ablehnungsbefunde in Release-Gates überführen

Die Qualitätsleitung übersetzt die Ablehnungsgründe zuerst in unabhängig prüfbare Anforderungen. Die Farbanforderung benennt das genehmigte Farbschema, die Bedeutung jedes Zustands und barrierefreie oder gedruckte Darstellungen. Die Prüfanforderung legt fest, welche Änderungen samt Identität, Zeitstempel und Vorwert gespeichert werden und wer den Verlauf abrufen darf. Kalibrierungs- und Änderungshistorienpflichten der Aufsichtsbehörden bleiben getrennte Anforderungen mit nachvollziehbaren Quellen.

Erstellen Sie eine Spur von jeder Anforderung zu Prozess, Test, Verantwortung und Release-Nachweis. Eine Entwurfsprüfung kontrolliert die Farbzuordnung, bevor die Oberfläche gebaut wird. Ein Testkonto nimmt eine kontrollierte Änderung vor und prüft, ob der Prüfdatensatz Handelnden, Zeitpunkt, alten Wert, neuen Wert und die nach Spezifikation geforderte Begründung rekonstruieren kann. Kalibrierungsprüfungen verwenden den aktuellen Nachweis je Instrument und blockieren das Release, wenn ein Pflichtnachweis fehlt oder veraltet ist. Die Durchlaufzeit wird vom vereinbarten Probenereignis bis zum lesbaren Bericht gemessen, wobei Zeitquelle und Ausschlüsse vorab feststehen. Nutzen zwei Krankenhäuser unterschiedliche Konventionen, klärt die Qualitätsleitung die Anforderung mit den Stakeholdern statt örtlich zu raten.

Die vorliegenden Zahlen (40 von 40 Änderungen für Release 2.1 nachvollzogen sowie Kalibrierungsnachweis je Gerät) stützen die Abnahme nur, wenn die Testfälle alle geforderten Änderungswege abdecken und exakt an dieses Release gebunden sind. Eine bestandene Zahl ohne Testfälle, Umgebung, Ausschlüsse und Fehlerentscheidung ist schwacher Nachweis. Ebenso braucht „zwei Farbfehler behoben“ einen geschlossenen Reviewdatensatz und einen Nachtest jedes betroffenen Zustands. Die Qualitätsleitung bewahrt bestandene und fehlgeschlagene Ergebnisse, Prüfperson, Datum, Build-Kennung und jede genehmigte Abweichung auf, damit eine andereprüfende Person die Entscheidung reproduzieren kann.

Vor der Neuauslieferung läuft die vereinbarte Abnahmesuite mit Klinikvertretungen oder deren bevollmächtigten Vertretern. Fehlt eine Pflichtzuordnung, ist eine Änderung nicht rekonstruierbar oder fehlt ein Kalibrierungsnachweis, schlägt das Release-Gate fehl. Eine Durchlaufkarte kann Schwankungen in der Nachtschicht zeigen, hebt aber keinen vertraglichen Einzelgrenzwert auf. Ist die Nachtschicht die Ursache, folgen eine Personal- oder Prozessmaßnahme und eine Wiederholungsmessung nach der Änderung. Nach dem Release werden Fehler und Durchlaufzeiten nach Instrument, Standort und Schicht ausgewertet; Prozessänderungen laufen nur über die freigegebene Änderungssteuerung.

:::exam-lens Was der ECO vom Juli 2026 prüft
- Qualitätsanforderungen je Stakeholder mit Standards und messbaren Kriterien erheben.
- Präventions- und Prüfprozesse passend zu Fehlerkosten je Phase planen.
- Werkzeuge je Fehlerart wählen und an eine konkrete Entscheidung koppeln.
- Mit datierten Gate-Nachweisen gekoppelt an die freigegebene Releaseversion umsetzen.
:::
