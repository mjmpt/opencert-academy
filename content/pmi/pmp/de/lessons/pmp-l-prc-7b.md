---
id: pmp-l-prc-7b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-7]
lang: de
title: "Qualität planen und optimieren: Kosten, Compliance und Verbesserung"
summary: "Steuern Sie die Qualitätskosten, sichern Sie regulatorische Compliance und treiben Sie kontinuierliche Verbesserung aus Prüfungen voran."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%", "Business Environment 26%"]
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
Ein Jahr nach dem Neustart des Dashboards prüft die Qualitätsleitung das Kostenbuch. Präventionsreviews und Prüfaufwand kosten jährlich 50000. Interne Fehler vor dem Release kosten 45000 an Nacharbeit. Externe Fehler bei Krankenhäusern kosten 60000 an Support, Gutschriften und einer Vertragsstrafe. Zudem stellt ein Behördenaudit fest, dass Kalibrierungsnachweise vollständig sind, die Änderungshistorie aber in E-Mail-Verläufen statt im kontrollierten System liegt. Die Leitung muss die Qualitätskosten optimieren, die Ablagelücke schließen und Reviews in gezielte Verbesserungen verwandeln.
:::

## Qualitätskosten, Compliance und Verbesserung

### Qualitätskosten machen Optimierung zu einer Rechenaufgabe

**Qualitätskosten machen Optimierung zu einer Rechenaufgabe**: Qualitätskosten (Cost of Quality, COQ) summieren Prävention, Prüfung (Appraisal), interne Fehlerkosten und externe Fehlerkosten. Im Dashboard-Kostenbuch stehen 20000 Prävention, 30000 Prüfung, 45000 interne Fehler und 60000 externe Fehler, zusammen 155000 jährlich. Externe Fehler dominieren mit 39 Prozent und zeigen Unterinvestition in Prävention und Prüfung. Eine Umschichtung von 15000 in Entwurfsreviews und automatisierte Rekonstruktionstests kann interne und externe Fehlerkosten stärker senken als die Mehrausgabe kostet. Die Optimierungsregel ist marginal: Investieren Sie die nächste Einheit dort, wo sie die Gesamtkosten am stärksten senkt, und stoppen Sie, sobald weitere Prävention teurer ist als der vermiedene Fehler.

Beurteilen Sie Qualitätskosten danach, ob alle vier Kategorien summiert sind und die nächste Ausgabe der marginalen Senkung folgt.

### Nachhaltigkeit gehört in das Bild der Qualitätskosten

**Nachhaltigkeit gehört in das Bild der Qualitätskosten**: Qualitätskosten umfassen Abfall und Nacharbeit jenseits reiner Rechnungen. Abgelehnte Releases binden ärztliche Zeit, wiederholte Geräteläufe verbrauchen Reagenzien, und Notfall-Patches tragen Betriebsrisiken. Deshalb vermerken die Reviews neben Geld auch vermiedene Wiederholungsläufe, eingesparte Energie aus Neubuilds und zurückgewonnene Klinikstunden. So werden Präventionsmaßnahmen ehrlich bewertet, und automatisierte Prüfungen erhalten Vorrang vor wiederholten manuellen Zyklen.

Beurteilen Sie die Nachhaltigkeitsintegration danach, ob vermiedener Abfall und Zeit neben Geldbeträgen im Qualitätsbuch stehen.

### Regulatorische Compliance braucht kontrollierte Nachweise statt E-Mails

**Regulatorische Compliance braucht kontrollierte Nachweise statt E-Mails**: Compliance scheitert still, wenn Nachweise an unkontrollierten Orten liegen. Die Kalibrierungsnachweise waren inhaltlich vollständig, doch die Änderungshistorie steckte in E-Mail-Verläufen, auf die sich kein Prüfer verlassen kann. Die systemische Lösung lautet: kontrollierten Ablageort je Nachweistyp festlegen, Verläufe migrieren, Bearbeitungsrechte begrenzen und eine Ablageprüfung in das Release-Gate einbauen. Im regulierten Bereich ist das Protokoll Teil des Produkts.

Beurteilen Sie Compliance danach, ob Prüfende kontrollierte Aufzeichnungen direkt abrufen können statt E-Mail-Exporte anzufordern.

### Kontinuierliche Verbesserung entsteht aus Review-Nachweisen

**Kontinuierliche Verbesserung entsteht aus Review-Nachweisen**: Laufende Qualitätsprüfungen erzeugen Verbesserung, wenn Befunde zu verantworteten Änderungen mit erwarteter Kostenwirkung werden. Im Dashboard entstehen drei Maßnahmen: automatisierte Farbschema-Prüfungen in der Build-Pipeline, eine Ablageprüfung für Kalibrierungen am Release-Gate und Personalhinweise auf Basis der Regelkarten. Jede Maßnahme nennt die Zielkategorie im Kostenbuch, und einmal jährlich werden Werkzeuge gestrichen, die ihre Kosten nicht mehr einspielen.

Beurteilen Sie Verbesserungen danach, ob Review-Befunde zu verantworteten Änderungen für eine benannte Kostenkategorie werden.


## Prävention gegen Fehlerkosten abwägen

Optimieren Sie die Qualitätskosten des Dashboards, schließen Sie die Ablagelücke und überführen Sie Reviews in Verbesserungen.

1. Summieren Sie die Qualitätskosten nach Kategorie und identifizieren Sie die dominierende Fehlerkostenart.
2. Verlagern Sie Mittel in Prävention und Prüfung, wo die erwartete Fehlersenkung den Mehraufwand übersteigt.
3. Ergänzen Sie Nacharbeitsabfall, Wiederholungsläufe und Klinikstunden neben den Geldwerten im Qualitätsbuch.
4. Überführen Sie die Änderungshistorie in das kontrollierte System mit Zugriffsrechten und Gate-Prüfung.
5. Wandeln Sie Review-Befunde in verantwortete Verbesserungen mit Zielkategorie um.
6. Messen Sie das Kostenbuch im nächsten Quartal erneut und streichen Sie unwirtschaftliche Aktivitäten.

```text
Qualitätskostenbuch (Auszug, jährlich)
Prävention 20000, Bewertung 30000, interner Fehler 45000, externer Fehler 60000
Gesamt 155000, externer Fehler 39 Prozent des Gesamtwerts
Entscheidung: 15000 zusätzliche Prävention, automatisches Kennzeichen und Rekonstruktionsprüfungen
Nachhaltigkeit: vermiedene Wiederholungsläufe und Klinikstunden je Release protokolliert
Compliance: Änderungshistorie migriert, Prüfablage des Gates aktiv
```

Das Kostenbuch macht die Optimierung arithmetisch statt rhetorisch. Externe Fehler von 60000 gegen 50000 für Prävention und Prüfung belegen, dass Fehler derzeit teuer eingekauft werden. Die Umschichtung von 15000 wird im nächsten Quartal am selben Kostenbuch geprüft. Die Migration der Änderungshistorie schließt den Auditbefund an der Ursache.

| Kategorie | Kosten | Optimierungssignal |
|---|---|---|
| Prävention plus Prüfung | 50000 | Unterfinanziert gegenüber Fehlern |
| Interne Fehler | 45000 | Nacharbeit weiterhin hoch |
| Externe Fehler | 60000 | Dominant, zuerst angreifen |

## Wo Projektpläne scheitern

- **Über Qualität ohne Kostenbuch streiten.** Anekdoten schützen Lieblingsmaßnahmen, während der Hauptkostenblock verborgen bleibt.
- **Überall mehr Prävention.** Ausgaben jenseits des Grenznutzens steigern die Gesamtkosten.
- **Compliance per E-Mail.** Richtiger Inhalt an unkontrollierten Orten scheitert im Audit.
- **Reviews ohne Umsetzung.** Nur protokollierte Befunde sind Verbesserungstheater.
- **Abfallkosten ignorieren.** Nacharbeitsstunden und Wiederholungsläufe gehören in die Qualitätsökonomie.

:::predict Die Finanzabteilung fragt, warum das Projekt vor dem Start extra Zeit für automatisierte Tests, Peer-Reviews und KI-Bias-Prüfungen einplant. Wie begründet Cost of Quality (COQ) das?
Präventions- und Prüfkosten (Kosten der Konformität) sind deutlich geringer als interne und externe **Fehlerkosten** (Nacharbeit, Ausfälle, Bußgelder, Kundenabwanderung und Reputationsschäden), die entstehen, wenn Fehler durchschlüpfen.
:::

:::warning Compliance neben Produktfehlern prüfen
Ein Liefergegenstand kann jeden Funktionstest bestehen und trotzdem Barrierefreiheits-, Datenschutz- oder Nachhaltigkeitsvorgaben verfehlen. Nehmen Sie Compliance-Kriterien ausdrücklich in Qualitätschecklisten und Audits auf.
:::

### Präventionsbudgets am Risiko ausrichten

Passen Sie Qualitätsinvestitionen verhältnismäßig an die Fehlerkosten an. Ein sicherheitskritisches Medizingerät oder reguliertes Hauptbuch verlangt strenge Prüfung, Rückverfolgbarkeit und unabhängige Audits; ein interner Wegwerf-Prototyp darf leichtere Prüfungen nutzen, ohne Sicherheits- oder Datenschutzgrenzen zu verletzen.

### Die Auditlücke schließen und die Qualitätsinvestition testen

Die Qualitätsleitung verantwortet Kostenbuch und Korrekturmaßnahmen. Die Releasesteuerung verantwortet die neue Ablageprüfung im kontrollierten System, und die zuständige Person für Kalibrierungsunterlagen überführt die E-Mail-Historie dorthin. Vor dem nächsten Release-Gate muss jeder Eintrag zur Änderungshistorie mit dem passenden Kalibrierungsdatensatz verknüpft sein, während Zugriffsrechte unprotokollierte Änderungen verhindern. Prüfende sollen eine Stichprobe aus dem kontrollierten Ablageort auswählen und ohne E-Mail-Export durch ein Teammitglied nachvollziehen können. Damit wird der Mangel im Nachweissystem behoben statt nur zu wiederholen, dass die Kalibrierungsunterlagen inhaltlich vollständig waren.

Das Kostenbuch dient als Basislinie: 20,000 Prävention, 30,000 Prüfung, 45,000 interne Fehler und 60,000 externe Fehler (zusammen 155,000 jährlich). Die Leitung darf 15,000 in Entwurfsreviews und automatisierte Rekonstruktionsprüfungen umschichten, sollte eine Einsparung aber erst nach beobachteten Ergebnissen beanspruchen. Die Automatisierungsverantwortung hält fest, welche Dashboard-Releases die Prüfungen erhalten; die Qualitätsleitung erfasst entkommene Fehler, Nacharbeit, Krankenhaus-Support und Gutschriften sowie Abfall aus Wiederholungsläufen nach denselben Kategoriendefinitionen. Bei der nächsten Quartalsprüfung vergleichen Sie alle vier Kategorien mit dieser Basislinie und prüfen, ob die Summe aus internen und externen Fehlerkosten um mehr als die zusätzlichen 15,000 gesunken ist. Übersteigt die gemessene Senkung die Ausgabe nicht, überarbeiten Sie die Maßnahme, statt sie wegen der früheren Genehmigung beizubehalten. Review-Befunde werden als Aktionen mit Verantwortung, Fälligkeitsdatum, Zielkategorie und nächstem Messdatum festgehalten. Der Abschlussnachweis besteht daher aus einem kontrollierten Prüfpfad, den freigegebenen Prüfungen und einem vergleichbaren Kostenbuch, nicht aus einer allgemeinen Behauptung, die Qualität sei gestiegen.

:::exam-lens Was der ECO vom Juli 2026 prüft
- Alle vier Qualitätskostenkategorien summieren und marginal optimieren.
- Abfall, Nacharbeit und Klinikzeit samt Nachhaltigkeitswirkung in Qualitätskosten einrechnen.
- Compliance-Nachweise in kontrollierten Systemen für direkte Prüferstichproben halten.
- Review-Befunde in verantwortete Verbesserungen für benannte Kostenkategorien überführen und nachmessen.
:::
