---
id: ctfl-l-1.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-1.2]
lang: de
title: "Warum Testen sich auszahlt: Qualitätssicherung, Qualitätskontrolle und Grundursachen"
summary: "Erklären, wie Testen über das Finden von Bugs hinaus zum Projekterfolg beiträgt, Testen von Qualitätssicherung trennen und Fehlhandlungen, Fehlerzustände und Fehlerwirkungen bis zur Grundursachenanalyse verfolgen."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/quality_assurance
    title: "Quality Assurance (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect: [quality assurance, requirements]
  - url: https://csrc.nist.gov/glossary/term/defect
    title: "Defect (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect: [defect]
  - url: https://csrc.nist.gov/glossary/term/root_cause_analysis
    title: "Root Cause Analysis (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect: [root cause analysis]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Vorfall mit Doppelbelastungen bei HarborPay
Um 22:10 UTC sendet ein Mobile-Banking-Partner nach Zeitüberschreitungen wiederholt Überweisungsanfragen an die Auszahlungs-API von HarborPay. Auf den Kontoauszügen einiger Kunden erscheinen doppelte Abbuchungen, obwohl Unit-Tests bestanden wurden und ein Engineering Manager darauf besteht, „QA habe den Prozess letztes Quartal freigegeben“. Bei der anschließenden Vorfallanalyse verwenden Beteiligte die Begriffe „Fehlhandlung“, „Fehlerzustand“, „Fehlerwirkung“ und „Grundursache“ unscharf als Synonyme. Dadurch wird die Entscheidung erschwert, ob Code korrigiert, CI-Prüfungen angepasst oder Teamvorgaben repariert werden müssen.
:::

## Wie Testen zum Projekterfolg beiträgt

Organisationen investieren in Tests, weil sie eine zentrale Form der **Qualitätskontrolle** darstellen. Sie helfen, die Lieferung an vereinbartem Umfang, Zeitplan, Qualitätsniveau und Budget auszurichten. Der Nutzen von Testen ist nicht auf eine eigene QA-Abteilung beschränkt: Entwickler, Produktanalysten, Architekten und Support Engineers tragen ebenfalls dazu bei, wenn sie Testkenntnisse einsetzen, um Probleme früh zu finden.

ISTQB hebt vier konkrete Beiträge von Tests zum Projekterfolg hervor:

- **Defekte kostengünstig erkennen**: Defekte vor der Bereitstellung zu finden kostet weit weniger als Produktionsausfälle zu untersuchen, Erstattungen abzuwickeln oder beschädigtes Vertrauen wiederherzustellen. Testen beseitigt Defekte nicht selbst, das übernimmt Debugging. Durch frühes Aufdecken verbessert Testen jedoch indirekt die Produktqualität.
- **Qualität im SDLC direkt bewerten**: Testergebnisse messen den tatsächlichen Zustand eines Arbeitsergebnisses an Entscheidungspunkten wie Sprint-Reviews, dem Ende des Systemtests oder der Produktionsfreigabe. Manager stützen Releaseentscheidungen auf diese objektiven Messungen statt auf Vermutungen.
- **Nutzer indirekt vertreten**: Die meisten Projekte können keine statistisch repräsentative Gruppe von Endnutzern in jedem Sprint dauerhaft einbinden. Erfahrene Tester schließen diese Lücke, indem sie Abläufe, Fehlerzustände, Randfälle und Usability-Erwartungen während der Entwicklung aus Kundensicht bewerten.
- **Vertragliche, gesetzliche und regulatorische Konformität**: In regulierten Bereichen wie Bankwesen, Luftfahrt, Gesundheitswesen und Zahlungsverkehr sind dokumentierte Tests oft erforderlich, um Serviceverträge, gesetzliche Sicherheitsvorgaben oder externe Prüfungen zu erfüllen.

Ohne diese vier Beiträge würde HarborPay Lücken bei der Idempotenz erst entdecken, nachdem Kundengeld zweimal bewegt wurde. Eine günstige technische Prüfung würde dann zu einem teuren Compliance-Vorfall.

## Testen von Qualitätssicherung (QA) trennen

Berufsbezeichnungen wie „QA Engineer“ verwischen einen wichtigen Unterschied, der in der CTFL-Prüfung regelmäßig vorkommt. **Testen** und **Qualitätssicherung (QA)** wirken zusammen, zielen aber auf unterschiedliche Ebenen der Lieferung und beruhen auf unterschiedlichen Ansätzen.

**Testen** ist eine **produktorientierte, korrigierende** Form der **Qualitätskontrolle (QC)**. Es untersucht ein bestimmtes Arbeitsergebnis, etwa Anforderungen, Code, APIs oder Builds, um Defekte zu erkennen und zu messen, wie gut dieses Artefakt die angestrebten Qualitätsniveaus erreicht. Neben Testen gibt es weitere Formen der Qualitätskontrolle, etwa formale Methoden wie Model Checking und mathematische Korrektheitsbeweise, Simulationen und Prototyping.

**Qualitätssicherung (QA)** ist eine **prozessorientierte, präventive** Disziplin. Sie konzentriert sich darauf, Entwicklungs-, Liefer- und Testprozesse zu entwerfen, umzusetzen, zu messen und zu verbessern. QA geht davon aus, dass ein gut gestalteter und konsequent ausgeführter Prozess Software höherer Qualität und mit weniger wiederkehrenden Defekten hervorbringt. QA gilt ausdrücklich für **Entwicklungsprozesse und Testprozesse** und ist Aufgabe **aller Beteiligten**, nicht nur des Testteams.

Beide Disziplinen nutzen Testergebnisse, aber auf unterschiedliche Weise:

- Beim **Testen (QC)** zeigen Testergebnisse konkrete zu behebende Defekte und ob der aktuelle Build vereinbarte Kriterien erfüllt.
- In der **QA** dienen dieselben Testergebnisse als Rückmeldung zur Wirksamkeit von Entwicklungs- und Testprozessen. Sie können zum Beispiel zeigen, warum Lücken in Anforderungen immer wieder bis zum Integrationstest gelangen.

| Merkmal | Testen (Qualitätskontrolle) | Qualitätssicherung (QA) |
|---|---|---|
| Hauptfokus | Das **Produkt**: Software, Spezifikationen, APIs, Builds | Der **Prozess**: Arbeitsabläufe, Standards, Reviews, CI-Regeln |
| Ausrichtung | Korrigierend: erkennt Defekte in Artefakten | Präventiv: verringert das Entstehen künftiger Defekte |
| Umfang | Einzelne Testobjekte und Releases | Gesamter Entwicklungs- und Testlebenszyklus |
| Verantwortung | Alle, die Testaufgaben ausführen: Tester, Entwickler, Nutzer | Alle Projekt- und Organisationsbeteiligten |
| Verwendung der Testergebnisse | Entdeckte Defekte beheben und Releaseentscheidungen unterstützen | Entwicklungs- und Testprozesse bewerten und verbessern |
| Beispiel bei HarborPay | Gleichzeitige Wiederholungsversuche gegen `/v2/payouts` testen | Idempotenzschlüssel in jeder API-Entwurfsvorlage und PR-Checkliste verlangen |

:::exam-lens QC und QA in Multiple-Choice-Fragen
Wenn eine Frage **Audits zur Einhaltung von Codierstandards, verbesserte Sprint-Review-Checklisten oder angepasste CI-Branchingregeln** nennt, wählen Sie **Qualitätssicherung (prozessorientiert, präventiv)**. Geht es um **Testfälle ausführen, eine User Story auf Defekte prüfen oder einen Patch verifizieren**, wählen Sie **Testen beziehungsweise Qualitätskontrolle (produktorientiert, korrigierend)**.
:::

## Die Kette aus Fehlhandlung, Fehlerzustand, Fehlerwirkung und Grundursache verfolgen

Bei einer Vorfallanalyse ist Genauigkeit wichtig, denn wer nur ein Symptom behebt, lässt den Auslöser bestehen. CTFL v4.0.1 unterscheidet vier Glieder dieser Qualitätskette:

1. **Fehlhandlung (menschlicher Irrtum)**: Eine menschliche Handlung, die ein falsches Ergebnis hervorbringt. Gründe sind enge Fristen, Müdigkeit, fehlendes Fachwissen, komplexe Wechselwirkungen, unzureichende Werkzeuge oder unklare Dokumentation.
2. **Fehlerzustand (Defekt oder Bug)**: Eine Unvollkommenheit in einem Arbeitsergebnis, das seine Anforderungen oder Spezifikationen nicht erfüllt. Fehlerzustände stecken in Anforderungsdokumenten, Architekturdiagrammen, Quellcode, Testskripten, Infrastrukturmanifesten oder Build-Dateien. Ein unentdeckter früher Fehlerzustand in einer Anforderung setzt sich oft in Entwurf, Code und nachgelagerten Testskripten fort.
3. **Fehlerwirkung**: Ein Ereignis, bei dem ein laufendes System eine erforderliche Funktion nicht innerhalb der festgelegten Grenzen ausführt oder etwas tut, was es nicht tun sollte. **Die Ausführung eines Fehlerzustands führt nicht zwingend sofort zu einer Fehlerwirkung.** Manche Fehlerzustände lösen bei jedem Lauf Fehlerwirkungen aus, andere nur bei seltenen Zeitabläufen, Parallelität oder Datenkombinationen. Manche bleiben für immer verborgen, wenn der fehlerhafte Zweig nie ausgeführt wird.
4. **Grundursache**: Der grundlegende Grund für ein Problem, etwa eine Bedingung oder Prozesslücke, die die Fehlhandlung ausgelöst hat. Teams finden Grundursachen durch **Grundursachenanalyse (RCA)**, nachdem sie eine Häufung von Fehlerzuständen oder eine Fehlerwirkung erkannt haben. Wird die Grundursache angegangen, verhindert oder verringert das ganze Klassen ähnlicher späterer Fehlerwirkungen.

### Umweltbedingungen als Fehlerursache

Nicht jede Fehlerwirkung beginnt mit einer Fehlhandlung im Quellcode. **Umweltbedingungen** können unabhängig davon Fehlerwirkungen auslösen: kosmische Strahlung oder starke elektromagnetische Felder können Bits im Speicher eingebetteter Firmware kippen, eine defekte Festplatte kann zwischengespeicherte Seiten beschädigen oder thermisches Drosseln einen Echtzeitcontroller ausbremsen. Bei unerwartetem Verhalten in hardwarenahen oder verteilten Systemen sollten Sie Umweltauslöser nicht vorschnell ausschließen.

### HarborPays doppelte Abbuchung von Anfang bis Ende verfolgen

Ordnet man den Vorfall bei HarborPay den vier Gliedern zu, wird aus einer vagen Schuldzuweisung eine konkrete technische und prozessuale Maßnahme:

| Glied | Beispiel bei HarborPay | Maßnahme |
|---|---|---|
| **Grundursache** | Die API-Entwurfscheckliste verlangte keine Idempotenz für zustandsändernde Endpunkte; die knappe Einführungsfrist verhinderte teamübergreifende Entwurfsreviews | API-Entwurfsvorlage aktualisieren und Peer-Freigabe vor Programmierbeginn verlangen (**QA**) |
| **Fehlhandlung** | Unter Zeitdruck nahm der Entwickler an, Mobile Clients würden zeitüberschrittene POST-Anfragen nie wiederholen | Kritische Zahlungsendpunkte gemeinsam bearbeiten und überhastete alleinige Übergaben verringern |
| **Fehlerzustand** | `POST /v2/payouts` schreibt bei jedem Aufruf einen neuen Ledger-Eintrag, ohne einen Idempotenzschlüssel zu prüfen | Idempotenzschlüssel speichern und Duplikatprüfung im Handler ergänzen (**Debugging**) |
| **Fehlerwirkung** | Bei instabiler Mobilfunkverbindung wiederholt der Client nach 5 s eine Zeitüberschreitung und belastet das Kundenkonto zweimal | Korrektur mit einem parallelen Wiederholungstest bestätigen und Live-Warnungen zu Doppelüberweisungen überwachen (**Testen / QC**) |

:::predict Ein Entwickler committet versehentlich einen fest codierten API-Timeout von 200 ms für Staging in eine Produktionskonfigurationsdatei. Niemand bemerkt es, bis der Traffic am Black Friday Latenzspitzen und kaskadierende Checkout-Fehler verursacht. Ordnen Sie den Programmierfehler, den falschen Konfigurationswert und die für Kunden sichtbaren Checkout-Probleme ein.
- **Programmierversehen (menschliche Handlung):** Fehlhandlung.
- **Falscher Wert von 200 ms in der Konfigurationsdatei:** Fehlerzustand. Ein Fehlerzustand kann in einer Konfigurationsdatei und nicht nur im Anwendungscode liegen.
- **Checkout-Zeitüberschreitungen für Kunden bei Spitzenlast:** Fehlerwirkung. Bei ruhigem Traffic blieb der Fehlerzustand verborgen und löste erst eine Fehlerwirkung aus, als die Antwortlatenz 200 ms überschritt.
:::

:::warning Symptome statt Grundursachen behandeln
Den Timeout eines Zahlungsendpunkts lediglich von 5 s auf 30 s anzuheben, verdeckt HarborPays Symptom bei mäßiger Verlangsamung. Der fehlende Idempotenzdefekt und die Lücke in der API-Entwurfscheckliste bleiben bestehen. Sobald ein echter Netzwerkausfall 30 s überschreitet, tritt die doppelte Abbuchung wieder auf.
:::

## QC, QA und RCA in der Praxis zusammenführen

Leistungsfähige Teams behandeln jeden schwerwiegenden Fehlerzustand und Vorfall als doppelte Rückmeldung. Erstens schließen **Testen und Debugging** die unmittelbare Produktlücke: Fehlerwirkungen reproduzieren, Fehlerzustände korrigieren, einen Fehlernachtest ausführen und Regressionstests erweitern. Bei HarborPay kommen automatisierte Tests paralleler Wiederholungen in CI hinzu. Zweitens schließen **QA und Grundursachenanalyse** die Prozesslücke: Das Team fragt, warum der Fehlerzustand entstand und warum frühere Reviews oder Tests ihn übersehen haben. Danach passt es Vorlagen, Checklisten für gemeinsame Reviews oder automatisierte statische Prüfungen an, damit künftig jeder vom Team entwickelte Dienst diesen Schutz automatisch erhält.

Merken Sie sich diese einfache Prüfung für die Klausur: **Menschen begehen Fehlhandlungen, Fehlhandlungen verursachen Fehlerzustände in Arbeitsergebnissen, die Ausführung von Fehlerzuständen oder starke Umwelteinflüsse können Fehlerwirkungen auslösen, und eine Grundursachenanalyse beseitigt den grundlegenden Auslöser dieser Fehlhandlungen.** Produktorientierte Prüfungen finden, was heute kaputt ist. Prozessorientierte QA verringert die Wahrscheinlichkeit, dass sich dieselbe Fehlhandlung im nächsten Quartal wiederholt.
