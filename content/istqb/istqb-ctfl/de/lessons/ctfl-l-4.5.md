---
id: ctfl-l-4.5
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.5]
lang: de
title: "Kollaborative Testansätze: User Stories, Akzeptanzkriterien und ATDD"
summary: "Wechseln Sie von der Fehlererkennung zur Fehlervermeidung, indem Sie User Stories gemeinsam verfassen (3Cs und INVEST), szenario- und regelorientierte Akzeptanzkriterien unterscheiden und vor der Programmierung positive, negative und nichtfunktionale ATDD-Testfälle ableiten."
origin: ai-draft
sources:
  - url: https://agilemanifesto.org/
    title: "Manifesto for Agile Software Development"
    checked: '2026-12-30'
    expect:
      - working software
      - customer collaboration
  - url: https://scrumguides.org/scrum-guide.html
    title: "The Scrum Guide"
    checked: '2026-12-30'
    expect:
      - Product Backlog
      - Definition of Done
      - Scrum Team
  - url: https://csrc.nist.gov/glossary/term/traceability
    title: "Traceability glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - traceability
      - requirements
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Drei Rollen entdecken zwei verschiedene Bedeutungen von „sofortige Rückerstattung“
Eine Product Ownerin fordert „sofortige Rückerstattungen für stornierte Bestellungen“. Entwickler verstehen darunter einen asynchronen Refund-Webhook innerhalb von fünf Minuten. Tester erwarten, dass das Geld synchron zurückerstattet wird, bevor der Ladeindikator verschwindet. Der Kundendienst geht davon aus, dass auch Teilrückerstattungen möglich sind. Tests erst nach der Programmierung zu schreiben, führt sicher zu Nacharbeit. Wenn Fachbereich, Entwicklung und Test vor der Umsetzung zusammenarbeiten, klären sie die Regeln früh und machen aus gemeinsamen Beispielen direkt ausführbare Tests.
:::

## Fehler durch Zusammenarbeit vermeiden

Black-Box-, White-Box- und erfahrungsbasierte Verfahren konzentrieren sich hauptsächlich auf **Fehlererkennung**, sobald eine Spezifikation oder ein Build vorliegt. **Kollaborative Testansätze** setzen zusätzlich auf **Fehlervermeidung**. Wenn Fachvertreter, Entwickler und Tester früh Anforderungen klären und konkrete Beispiele gemeinsam formulieren, beseitigt das Team Mehrdeutigkeiten, bevor fehlerhafter Code entsteht.

Dieser Wechsel baut auf agilen Prinzipien wie **Zusammenarbeit mit dem Kunden** und gemeinsamer Verantwortung im **Scrum Team** und **Product Backlog** auf.

## User Stories gemeinsam verfassen (FL-4.5.1)

Eine **User Story** beschreibt einen abgegrenzten Teil einer Funktion, der für einen Benutzer oder Käufer eines Systems wertvoll ist. Die verbreitete Vorlage hält **wer**, **was** und **warum** fest:

> „Als [Rolle] möchte ich [Ziel/Funktion], damit [geschäftlicher Nutzen für die Rolle].“

Beispiel: „Als wiederkehrender Kunde möchte ich eine noch nicht versandte Bestellung selbst stornieren, damit ich Bestellfehler ohne Warten auf den Support korrigieren kann.“

### Die 3Cs jeder User Story

Ron Jeffries’ **3Cs** erinnern daran, dass ein schriftliches Ticket nie die gesamte Anforderung darstellt:

| C | Bedeutung | Praktisches Artefakt oder Vorgehen |
|---|---|---|
| **Card** | Das kompakte Medium, das die Story beschreibt | Karteikarte, Haftnotiz oder Product-Backlog-Eintrag in einem Tracker |
| **Conversation** | Fortlaufender Dialog darüber, wie die Software tatsächlich verwendet wird | Backlog-Verfeinerung, Beispielzuordnung, Brainstorming oder Mindmapping, mündlich oder dokumentiert |
| **Confirmation** | Konkrete Bedingungen, die die Vollständigkeit der Story belegen | **Akzeptanzkriterien** für Validierung und Abnahmetests |

Beim gemeinsamen Verfassen von Stories kommen oft **Brainstorming** und **Mindmapping** zum Einsatz. Die **drei Perspektiven** der „Three Amigos“ (Fachbereich, Entwicklung und Test) schaffen ein gemeinsames Verständnis: Der Fachbereich erklärt den Wert, Entwickler bewerten Machbarkeit und Randbedingungen, Tester decken fehlende negative Pfade und Lücken bei der Testbarkeit auf.

### INVEST-Qualitätskriterien

Gute User Stories erfüllen das Akronym **INVEST** von Bill Wake:

| Buchstabe | Eigenschaft | Praktische Prüfung bei der Verfeinerung |
|---|---|---|
| **I** | **Independent** (unabhängig) | Kann die Story umgesetzt und veröffentlicht werden, ohne auf eine noch nicht begonnene andere Story zu warten? |
| **N** | **Negotiable** (verhandelbar) | Beschreibt sie das Ergebnis, ohne UI- oder Code-Details vorzeitig festzulegen? |
| **V** | **Valuable** (wertvoll) | Liefert sie einem Endbenutzer oder Käufer einen klaren Nutzen? |
| **E** | **Estimable** (abschätzbar) | Versteht das Team den Umfang ausreichend, um den Aufwand einzuschätzen? |
| **S** | **Small** (klein) | Ist sie klein genug, um in einer Iteration abgeschlossen zu werden? |
| **T** | **Testable** (testbar) | Können Beteiligte klar erklären, woran bestanden und nicht bestanden erkannt wird? |

Das Warnsignal in **Testable** ist wichtig: Können Beteiligte nicht erklären, wie eine Story getestet werden soll, ist sie meist **unklar**, hat **keinen greifbaren Nutzen** oder die Beteiligten brauchen Unterstützung, um konkrete Prüfungen zu formulieren.

:::predict Ein Product-Backlog-Eintrag lautet: „Datenbank-Caching für bessere Skalierbarkeit aufrüsten.“ Welche INVEST-Merkmale sind am schwächsten?
Es fehlen **Valuable** (kein benannter Nutzen für Rolle oder Geschäft) und **Testable** („bessere Skalierbarkeit“ hat keinen messbaren Grenzwert für Erfolg oder Misserfolg). Auch **Small** und **Estimable** können scheitern, solange kein konkretes Latenz- oder Durchsatzziel festgelegt ist.
:::

## Formate für Akzeptanzkriterien (FL-4.5.2)

**Akzeptanzkriterien** legen die Bedingungen fest, die eine Implementierung der User Story erfüllen muss, damit Beteiligte sie akzeptieren. Aus Testsicht sind sie die **Testbedingungen**, die aus der Phase **Conversation** abgeleitet werden.

Akzeptanzkriterien erfüllen fünf konkrete Zwecke:

1. **Umfang festlegen:** Sie klären, was zur Story gehört und was in ein späteres Ticket kommt.
2. **Konsens schaffen:** Fachbereich, Entwicklung und Test richten sich an einem eindeutigen Ziel aus.
3. **Positive und negative Szenarien abdecken:** Neben typischen Abläufen werden Fehlerbehandlung und Ablehnungsregeln erfasst.
4. **Abnahmetests ermöglichen:** Sie bilden die direkte Grundlage für Abnahmetests der Story und ATDD.
5. **Planung und Schätzung verbessern:** Verborgener Aufwand wird vor der Sprintzusage sichtbar.

### Szenarioorientierte und regelorientierte Formate

Teams dokumentieren Akzeptanzkriterien meist in einem von zwei verbreiteten Stilen. Jedes klare und eindeutige eigene Format ist ebenfalls geeignet:

| Format | Aufbau | Geeignet für | Beispiel: Bestellung selbst stornieren |
|---|---|---|---|
| **Szenarioorientiert** (zum Beispiel Given/When/Then aus BDD) | `Given` [Vorbedingung/Kontext], `When` [Aktion/Ereignis], `Then` [erwartetes Ergebnis] | Benutzerabläufe, zustandsabhängiges Verhalten, ausführbare BDD-Automatisierung | **Given** eine bezahlte und noch nicht versandte Bestellung, **When** der Kunde `Cancel order` auswählt, **Then** wechselt der Status zu `Cancelled` und eine vollständige Rückerstattung wird vorgemerkt |
| **Regelorientiert** (Aufzählung oder Ein-/Ausgabetabelle) | Prüfregeln als Liste oder kompakte Matrix für Bedingungen und Ergebnisse | Validierungsregeln, Geschäftsformeln, Parametertabellen und Regeln für mehrere Felder | Nur Bestellungen im Status `Draft` oder `Paid` sind stornierbar. Bei `Shipped` oder `Delivered` erscheint ein Hinweis auf Rücksendungen. |

Teams kombinieren häufig beide Formate: eine kurze regelorientierte Liste für Richtlinien und zwei oder drei Given/When/Then-Szenarien für wichtige Abläufe von Anfang bis Ende.

## Acceptance Test-Driven Development (ATDD) (FL-4.5.3)

**ATDD** ist eine kollaborative **Test-First-Praxis**. Beteiligte mit unterschiedlichen Perspektiven (Kunden/Fachbereich, Entwickler und Tester) erstellen Akzeptanztestfälle **vor der Implementierung der User Story**.

### Der ATDD-Ablauf

1. **Spezifikationsworkshop:** Fachbereich, Entwicklung und Test analysieren die Story gemeinsam und verfassen oder überarbeiten Akzeptanzkriterien. Fehlende Regeln, Widersprüche und unklare Formulierungen werden direkt geklärt.
2. **Testfälle erstellen (Beispiele):** Das gesamte Team oder ein Tester macht aus den Kriterien konkrete **Testfälle**. Sie heißen oft **Beispiele**, weil Beispiel und Test in ATDD dasselbe Artefakt sind. EP, BVA, Entscheidungstabellen, Zustandsübergänge und Error Guessing helfen bei der Auswahl aussagekräftiger Werte.
3. **Testfälle sinnvoll ordnen:**
   - Zuerst kommen **positive** Testfälle für das normale Verhalten ohne Fehler.
   - Danach **negative** Testfälle für Ablehnungen, ungültige Zustände, Berechtigungen und Grenzfehler.
   - Bei Bedarf folgen **nichtfunktionale** Qualitätsprüfungen, etwa zu Reaktionszeit, Barrierefreiheit oder Usability.
4. **Umfang knapp und ohne Wiederholungen halten:** Tests sind in natürlicher Sprache mit Vorbedingungen, Eingaben und Nachbedingungen für alle verständlich. Jede Eigenschaft der Story wird abgedeckt. Kein Test geht über den Story-Umfang hinaus und keine zwei Tests prüfen dieselbe Eigenschaft redundant.
5. **Implementieren und automatisieren:** In Formaten für Testautomatisierung wie Gherkin/Cucumber oder tabellarischen Spezifikationen entwickeln Programmierer Produktivcode und Automatisierungslogik gemeinsam. Akzeptanztests werden zu **ausführbaren Anforderungen** und halten Geschäftsregeln und Software rückverfolgbar miteinander verbunden.

### Durchgearbeitetes ATDD-Beispiel: Gutscheincode im Onlinehandel

**User Story:** „Als angemeldeter Kunde möchte ich beim Checkout einen prozentualen Aktionscode anwenden, damit ich einen berechtigten Rabatt auf meinen Warenkorb-Zwischensaldo erhalte.“

**Regelorientierte Akzeptanzkriterien:**
- Gültige aktive Codes reduzieren den Warenwert ohne Versandkosten, wenn der Warenkorb mindestens `$50.00` beträgt.
- Abgelaufene Codes und Warenkörbe unter `$50.00` werden mit verständlicher Begründung abgelehnt. Die Summen bleiben unverändert.
- Pro Bestellung kann nur ein Aktionscode verwendet werden.
- Die Validierung antwortet bei normaler Last innerhalb von 500 ms.

**Abgeleitete ATDD-Testfälle (positiv, negativ, nichtfunktional):**

| ID | Typ | Technik | Given (Vorbedingung) | When (Eingabe/Aktion) | Then (Nachbedingung/Erwartung) |
|---|---|---|---|---|---|
| **AT-1** | Positiv | EP (gültig) | Angemeldeter Benutzer, Zwischensaldo `$100.00`, aktiver Code `SAVE10` mit 10 % | Wendet `SAVE10` an | Rabatt von `$10.00` erscheint, Zwischensaldo wird `$90.00`, Versand bleibt unverändert |
| **AT-2** | Positiver Grenzfall | BVA mit 2 Werten | Angemeldeter Benutzer, Zwischensaldo genau `$50.00`, aktiver Code `SAVE10` | Wendet `SAVE10` an | Rabatt von `$5.00` erscheint, Zwischensaldo wird `$45.00` |
| **AT-3** | Negativ | BVA mit 2 Werten | Angemeldeter Benutzer, Zwischensaldo `$49.99`, aktiver Code `SAVE10` | Wendet `SAVE10` an | Ablehnung mit Mindestumsatzhinweis, Gesamtsumme bleibt `$49.99` |
| **AT-4** | Negativ | EP (ungültig) | Angemeldeter Benutzer, Zwischensaldo `$100.00`, abgelaufener Code `OLD20` | Wendet `OLD20` an | Ablehnung mit Hinweis auf abgelaufenen Code, Rabatt bleibt `$0.00` |
| **AT-5** | Negativ | Regel / Error Guessing | Angemeldeter Benutzer, Warenkorb über `$100.00` mit bereits angewendetem `SAVE10` | Versucht zweiten Code `BONUS5` anzuwenden | Ablehnung oder Nachfrage zum Ersetzen; Rabatte werden nie gestapelt |
| **AT-6** | Nichtfunktional | Performanceprüfung | Angemeldeter Benutzer, Warenkorb über `$100.00`, aktiver Code `SAVE10` | Sendet Aktionscode | Rabattantwort wird innerhalb von `500 ms` angezeigt |

Das Beispiel erfüllt die ATDD-Regeln: Beteiligte verstehen jede Zeile, die Black-Box-Präzision von `$50.00` gegenüber `$49.99` verhindert Grenzfehler vor der Programmierung, und kein Test wiederholt eine andere Regel. Keiner überschreitet den Story-Umfang. Erstattungen von Geschenkkarten gehören beispielsweise in eine andere Story.

:::warning ATDD-Workshops nicht zu überladenen UI-Klickskripten machen
Formulieren Sie Abnahmetests anhand des Geschäftsverhaltens (Vorbedingungen, Eingaben, erwartete Nachbedingungen), nicht anhand fragiler CSS-Selektoren oder Pixelkoordinaten. Werden ausführbare Anforderungen an das UI-Layout gekoppelt, entsteht bei jeder verschobenen Schaltfläche unnötiger Wartungsaufwand.
:::

:::exam-lens Prüfungsfallen zu CTFL v4.0, Kapitel 4.5
- **Fehlervermeidung und Fehlererkennung:** Kollaborative Ansätze verhindern Fehler durch gemeinsames Verständnis. Rein erkennungsgestützte Verfahren setzen später an.
- **3Cs:** **Card**, **Conversation**, **Confirmation**. Akzeptanzkriterien sind die **Confirmation**.
- **INVEST:** **Independent, Negotiable, Valuable, Estimable, Small, Testable**.
- **Formate von Akzeptanzkriterien:** szenarioorientiert (`Given/When/Then`) gegenüber regelorientiert (Aufzählung oder Ein-/Ausgabezuordnung in einer Tabelle).
- **Reihenfolge und Sorgfalt bei ATDD:** zuerst Spezifikationsworkshop, dann **positive**, **negative** und **nichtfunktionale** Tests. Keine Duplikate und keine Tests außerhalb der Story.
:::
