---
id: ctfl-l-3.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-3.2]
lang: de
title: "Feedback und Reviewprozess: Aktivitäten, Rollen, Reviewarten und Erfolgsfaktoren"
summary: "Setzt frühes Stakeholder-Feedback um, erläutert die fünf allgemeinen Aktivitäten eines Reviewprozesses, unterscheidet sechs zentrale Reviewrollen, vergleicht vier Reviewarten nach Formalität und Zweck und erkennt Erfolgsbedingungen für Reviews."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Static Testing
  - url: https://docs.github.com/en/pull-requests/collaborating-with-pull-requests/reviewing-changes-in-pull-requests/about-pull-request-reviews
    title: "About pull request reviews (GitHub Docs)"
    checked: '2026-12-30'
    expect:
      - pull request
      - review
      - approve
      - request changes
  - url: https://csrc.nist.gov/glossary/term/verification
    title: "Verification glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - verification
      - confirmation
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Eine klinische Warnanzeige wurde ohne Pflegekräfte entworfen
Ein Krankenhaus-Softwareteam entwickelt über drei Sprints eine Anzeige für Medikamentendosierungen auf Basis eines alten Spezifikationsdokuments. Bei der Demo erklären Pflegekräfte, dass wichtige rote Warnhinweise genauso aussehen wie gewöhnliche Bestandsmeldungen und sich im Notfall erst nach vier Klicks schließen lassen. Weil Stakeholder während der Entwürfe von Mock-ups und Prototypen kein Feedback gaben, verliert das Team einen ganzen Releasezyklus für die Überarbeitung der Oberfläche und erneute Tests regulatorischer Abläufe.
:::

## Nutzen von frühem und häufigem Stakeholder-Feedback (FL-3.2.1)

Software ohne regelmäßige Rückmeldungen von Stakeholdern zu entwickeln, führt zu einer vorhersehbaren Kette von Problemen: missverstandene Bedürfnisse, verschwendeter Entwicklungsaufwand, späte Nacharbeit, verpasste Termine, Spannungen im Team und gelegentlich sogar zum Abbruch des Projekts. Frühes und häufiges Feedback schließt die Lücke zwischen Annahmen des Teams und tatsächlichen Anforderungen der Stakeholder.

Prüfen Stakeholder Spezifikationen, Wireframes, User Stories, API-Verträge und lauffähige Inkremente kontinuierlich im SDLC, ergeben sich konkrete Vorteile:

- **Qualitätsprobleme früher erkennen**: Mögliche Fehler, fehlende Randfälle und Bedienungsprobleme fallen auf, solange Artefakte günstig zu ändern sind.
- **Missverständnisse von Anforderungen verhindern**: Mehrdeutige Formulierungen werden im Gespräch geklärt, statt beim Programmieren stillschweigend erraten zu werden.
- **Ändernde Bedürfnisse schneller berücksichtigen**: Bei Änderungen von Vorschriften, Marktprioritäten oder Kundenerwartungen helfen häufige Kontaktpunkte, Anpassungen früh aufzunehmen und umzusetzen.
- **Gemeinsames Produktverständnis schaffen**: Entwickler und Tester verstehen den geschäftlichen Zweck hinter Funktionen, statt Tickets als isolierte Checklisten abzuarbeiten.
- **Auf größten Nutzen und Risiken konzentrieren**: Laufende Rückmeldungen lenken begrenzte Entwicklungskapazität auf Funktionen mit hohem Stakeholder-Nutzen und auf die wichtigsten Risiken.

Feedback wirkt am besten in einem regelmäßigen Takt und nicht als einmalige Freigabe am Projektende. In agilen Umgebungen ergänzen Backlog-Verfeinerung, Sprint-Reviews und kurze Mock-up-Durchgänge formelle Verifikationsreviews für regulierte Ergebnisse.

## Allgemeiner Reviewprozess (FL-3.2.2)

Der Standard **ISO/IEC 20246** beschreibt ein flexibles Reviewmodell mit fünf Aktivitäten. Teams passen die Sorgfalt jeder Aktivität an den Kontext an: Bei einem schnellen Pull-Request-Review bleibt die Planung knapp. Eine Prüfung für sicherheitskritische Systeme führt jeden Schritt formell aus und dokumentiert Abschlusskriterien und Kennzahlen. Große Arbeitsergebnisse werden oft auf mehrere Reviewzyklen verteilt, damit Reviewer konzentriert bleiben.

Die fünf allgemeinen Reviewaktivitäten:

```oca-walkthrough
{
  "id": "ctfl-l-3-2-review-flow",
  "mode": "flow",
  "platform": "ISO/IEC 20246 Review Process",
  "title": "Fünf Aktivitäten des allgemeinen Reviewprozesses",
  "caption": "Jedes Review skaliert diese fünf aufeinanderfolgenden Aktivitäten von einer leichten Teamprüfung bis zur formellen Inspektion.",
  "trademark": "ISTQB ist eine eingetragene Marke des International Software Testing Qualifications Board. OpenCert Academy ist unabhängig, nicht mit ISTQB verbunden und wird nicht von ISTQB unterstützt.",
  "nodes": [
    {"id": "plan", "label": "1. Planung", "sub": "Umfang, Ziele, Abschlusskriterien"},
    {"id": "init", "label": "2. Review einleiten", "sub": "Zugriff, Rollen, Bereitschaft"},
    {"id": "indiv", "label": "3. Individuelles Review", "sub": "Prüfen und Auffälligkeiten erfassen"},
    {"id": "comm", "label": "4. Kommunikation und Analyse", "sub": "Besprechen, einstufen, entscheiden"},
    {"id": "fix", "label": "5. Korrektur und Bericht", "sub": "Artefakt aktualisieren und berichten"}
  ],
  "steps": [
    {"label": "1. Planung", "note": "Reviewumfang, Zweck, Zielarbeitsergebnis, Qualitätsmerkmale, Schwerpunkte, messbare Abschlusskriterien, Referenzstandards, Aufwand und Zeitplan festlegen.", "activeNodes": ["plan"]},
    {"label": "2. Review einleiten", "note": "Vor Arbeitsbeginn die Bereitschaft prüfen. Artefakt und Referenzen verteilen, Zugriffsrechte bestätigen und sicherstellen, dass alle Beteiligten ihre Rolle kennen.", "activeNodes": ["init"]},
    {"label": "3. Individuelles Review", "note": "Jeder Reviewer prüft das Artefakt einzeln mit gewählten Techniken, etwa anhand einer Checkliste oder eines Szenarios, und protokolliert Auffälligkeiten, Empfehlungen und Fragen.", "activeNodes": ["indiv"]},
    {"label": "4. Kommunikation und Analyse", "note": "Da protokollierte Auffälligkeiten nicht automatisch bestätigte Fehler sind, besprechen Beteiligte jeden Punkt, weisen Status und Verantwortliche zu und bewerten Qualität sowie Nachbedarf.", "activeNodes": ["comm"]},
    {"label": "5. Korrektur und Bericht", "note": "Autor oder Eigentümer behebt bestätigte Fehler, aktualisiert deren Status, prüft die Abschlusskriterien und veröffentlicht Ergebnisse sowie Kennzahlen für Stakeholder.", "activeNodes": ["fix"]}
  ]
}
```

Beachten Sie die wichtige Abgrenzung in Schritt 4: **Nicht jede protokollierte Auffälligkeit ist ein echter Fehler.** Ein Reviewer kann wegen fehlendem Kontext eine Frage stellen, eine harmlose Stilpräferenz äußern oder eine Geschäftsregel missverstehen. Kommunikation und Analyse trennen echte Fehler von Fehlalarmen, entscheiden, wer akzeptierte Punkte korrigiert, und klären, ob das Artefakt die Abschlusskriterien erfüllt oder ein Folgereview braucht.

Pull-Request-Abläufe bilden denselben Zyklus in kleinerem Umfang ab. Ein Pull Request mit klarem Umfang und verknüpften Anforderungen entspricht Planung und Einleitung. Zeilenweise Kommentare bilden das individuelle Review ab. Diskussionen mit Änderungswünschen stufen Auffälligkeiten ein. Die Freigabe nach bestandenen Prüfungen und Commits schließt Korrektur und Bericht ab.

:::predict Bei einem individuellen Review einer Zahlungs-API-Spezifikation markieren drei Reviewer unabhängig denselben Absatz als unklar. Sollte der Protokollführer ihn sofort als drei bestätigte Fehler erfassen?
Nein. Beim individuellen Review erfassen Reviewer **Auffälligkeiten, Empfehlungen und Fragen**. Ob eine Auffälligkeit ein echter Fehler ist, wird in **Kommunikation und Analyse** geklärt. Dort werden Duplikate zusammengeführt und ein eindeutiger Status, Verantwortlicher und nächster Schritt festgelegt.
:::

## Zentrale Reviewrollen und Zuständigkeiten (FL-3.2.3)

Klare Zuständigkeiten verhindern doppelte Arbeit und unangenehme Stille in Sitzungen. Der CTFL-v4.0-Lehrplan beschreibt sechs zentrale Rollen:

| Rolle | Hauptaufgaben | Wichtige Abgrenzung |
|---|---|---|
| **Manager** | Entscheidet, was geprüft wird, stellt Zeit und Budget bereit, überwacht den Fortschritt und stimmt Reviews mit Projektprioritäten ab | Verantwortet Ressourcen, nicht die Moderation der Sitzung |
| **Autor** | Erstellt das geprüfte Arbeitsergebnis und korrigiert nach der Analyse akzeptierte Fehler | Darf bei einer formellen Inspektion weder Reviewleiter noch Protokollführer sein |
| **Moderator (Facilitator)** | Führt die Sitzung wirksam, hält die Diskussion beim Thema, verwaltet die Zeit und schafft eine Umgebung, in der alle frei sprechen können | Steuert die Gruppendynamik, ohne die technische Kritik zu dominieren |
| **Protokollführer (Scribe)** | Führt Auffälligkeiten aus den Einzelprüfungen zusammen und dokumentiert Entscheidungen, Maßnahmen und neu entdeckte Punkte | Hält objektive Ergebnisse fest, statt über Korrekturen zu debattieren |
| **Reviewer** | Prüft das Arbeitsergebnis unabhängig und wirkt an der Analyse mit; kann Kollege, Fachexperte, Tester oder anderer Stakeholder sein | Bringt Fach-, Technik- oder Nutzersicht ein |
| **Reviewleiter** | Trägt die operative Gesamtverantwortung, wählt Beteiligte aus und plant Ort und Zeit | Koordiniert Organisation und Durchführung von Anfang bis Ende |

ISO/IEC 20246 beschreibt weitere Rollen. In kleinen Teams kann eine Person bei informellen Reviews mehrere Aufgaben übernehmen. Formelle Inspektionen trennen Zuständigkeiten bewusst. Der Autor ist dabei weder Reviewleiter noch Protokollführer. Das schützt Objektivität und die Genauigkeit von Kennzahlen.

## Vier Reviewarten vergleichen (FL-3.2.4)

Reviews reichen von der informellen Prüfung am Arbeitsplatz bis zur streng dokumentierten Inspektion. Die passende Art hängt von Zielen, SDLC-Modell, Prozessreife, Komplexität und Kritikalität des Artefakts, regulatorischen Pflichten, Auditnachweisen, verfügbaren Ressourcen, Fachrisiko und Organisationskultur ab. Teams prüfen dasselbe Artefakt oft zweimal: informell im frühen Entwurf und formell vor der Freigabe einer Baseline.

| Reviewart | Formalität | Typische Leitung | Hauptziel(e) | Vorbereitung und Ergebnisse |
|---|---|---|---|---|
| **Informelles Review** | Am niedrigsten | Keine erforderlich, etwa Peer- oder Buddy-Prüfung | Auffälligkeiten schnell und kostengünstig finden | Kein festgelegter Prozess, keine verpflichtende schriftliche Ausgabe |
| **Walkthrough** | Niedrig bis mittel | **Autor** | Qualität bewerten, Vertrauen schaffen, Reviewer informieren, Einigkeit erzielen, Ideen sammeln, Autorenkompetenz fördern und Auffälligkeiten finden | Individuelle Vorbereitung optional; Notizen oder Maßnahmen werden oft festgehalten |
| **Technisches Review** | Mittel bis hoch | **Moderator** mit technisch qualifizierten Kollegen | Einigkeit erzielen und technische Probleme entscheiden, außerdem Auffälligkeiten erkennen, Qualität bewerten, Ideen entwickeln und Vertrauen schaffen | Individuelle Vorbereitung üblich; Entscheidungen und Fehlerprotokoll werden dokumentiert |
| **Inspektion** | Am höchsten | Geschulter **Reviewleiter** oder Moderator, **niemals der Autor** | **Maximale Zahl von Auffälligkeiten** finden, Qualität bewerten, Vertrauen schaffen und Kennzahlen zur Verbesserung von SDLC und Reviewprozess sammeln | Alle fünf allgemeinen Aktivitäten vollständig; formelle Ein- und Austrittskriterien, Protokolle und Kennzahlen erforderlich |

Wichtige Unterscheidungen für CTFL v4.0:

- **Walkthroughs werden vom Autor geleitet** und dienen besonders der Information der Beteiligten und der Erklärung des Artefakts.
- **Technische Reviews** werden von technisch qualifizierten Kollegen moderiert, die **Einigkeit über technische Probleme und Entscheidungen** erreichen wollen.
- **Inspektionen** sind am formellsten, erfassen **Kennzahlen zur Prozessverbesserung**, durchlaufen alle allgemeinen Prozessaktivitäten und untersagen dem Autor, Reviewleiter oder Protokollführer zu sein.
- **Informelle Reviews** haben keine verpflichtenden schriftlichen Ergebnisse oder starren Prozessschritte. Sie passen zu schneller Rückmeldung, etwa bei Pair-Programming-Prüfungen oder spontanen Kommentaren zu Entwürfen.

:::warning Reviews dienen nicht zur Bewertung einzelner Mitarbeiter
Werden Fehlerzahlen in Reviews zur individuellen Leistungsbewertung verwendet, werden Autoren defensiv, Reviewer halten Kritik zurück und wichtige Fehler bleiben verborgen. Reviews sollen ausschließlich **das Arbeitsergebnis und den Prozess verbessern**, nicht Mitarbeiter benoten.
:::

## Erfolgsfaktoren für wirksame Reviews (FL-3.2.5)

Eine Checkliste der Aktivitäten allein garantiert noch kein nützliches Review. Erfolgreiche Teams stärken regelmäßig neun Voraussetzungen:

1. **Klare Ziele und messbare Abschlusskriterien**: Vorab festlegen, was erreicht werden soll, etwa keine offenen kritischen Fehler. Mitarbeiterbewertung darf kein Ziel sein.
2. **Passende Reviewart**: Formalität auf Ziele, Artefakt, Risiko, Beteiligte und Organisationskontext abstimmen, statt bei trivialen Änderungen eine aufwendige Inspektion anzusetzen.
3. **Kleine Reviewabschnitte**: Große Spezifikationen und Codeänderungen in überschaubare Teile zerlegen, damit Reviewer sich bei Vorbereitung und Sitzung konzentrieren können.
4. **Umsetzbares Feedback an Autoren und Stakeholder**: Befunde zeitnah zurückmelden, damit Teams daraus lernen und künftige Artefakte verbessern.
5. **Genügend Vorbereitungszeit**: Zeit für individuelles Review im Kalender schützen. Unvorbereitete Sitzungen werden zu langsamen gemeinsamen Vorleserunden.
6. **Aktive Unterstützung durch das Management**: Führungskräfte müssen reale Arbeitszeit für Reviews einplanen und Releases zurückhalten, wenn Abschlusskriterien nicht erfüllt sind.
7. **Unterstützende Organisationskultur**: Reviews als normale Lern- und Verbesserungspraxis verankern, damit Fragen sicher und konstruktiv gestellt werden.
8. **Rollenschulung**: Moderatoren in Gesprächsführung, Protokollführer in klarer Erfassung und Reviewer in strukturierten Lesetechniken schulen.
9. **Kompetente Moderation**: Diskussionen konstruktiv, zeitlich begrenzt und lösungsorientiert halten, ohne in ziellose Entwurfsdebatten abzurutschen.

:::exam-lens Wichtige Stolperfallen in CTFL v4.0 Kapitel 3.2
- **Autorengeführt** gehört zum **Walkthrough**, **Einigkeit über ein technisches Problem unter qualifizierten Kollegen** zum **technischen Review**, und **maximale Fehlererkennung mit Kennzahlen und strenger Rollentrennung** zur **Inspektion**.
- Zuständigkeiten unterscheiden: Der **Manager** entscheidet, was geprüft wird, und weist Ressourcen zu. Der **Reviewleiter** wählt Beteiligte aus und plant die Organisation. Der **Moderator** führt die Sitzung. Der **Protokollführer** erfasst Auffälligkeiten und Entscheidungen.
- Falsche Antwortoptionen behaupten oft, Reviews bewerteten Entwicklerleistung, individuelle Vorbereitung sei bei Walkthroughs verpflichtend oder jede erfasste Auffälligkeit müsse ohne Analyse sofort behoben werden. Alle drei Aussagen sind falsch.
- Die fünf Aktivitäten in der richtigen Reihenfolge merken: **Planung**, **Review einleiten**, **individuelles Review**, **Kommunikation und Analyse**, **Korrektur und Bericht**.
:::
