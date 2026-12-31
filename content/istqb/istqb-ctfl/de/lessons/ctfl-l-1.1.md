---
id: ctfl-l-1.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-1.1]
lang: de
title: "Was Testen umfasst: Ziele, Verifikation, Validierung und Debugging"
summary: "Softwaretesten über die Testausführung hinaus definieren, die neun typischen Testziele dem Projektkontext zuordnen, Verifikation von Validierung unterscheiden und Testen von Debugging trennen."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: [Certified Tester Foundation Level (CTFL) v4.0, Fundamentals of Testing, Business Outcomes]
  - url: https://csrc.nist.gov/glossary/term/verification
    title: "Verification (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect: [verification, confirmation]
  - url: https://csrc.nist.gov/glossary/term/validation
    title: "Validation (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect: [validation, confirmation]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Vorfall bei der Rabattaktion im Checkout von Northwind Shop
Zwei Stunden nachdem Northwind Shop ein saisonales Checkout-Update ausgerollt hat, erhält der Support 140 Tickets von Käufern, deren Rabattcode über 15 % verschwindet, sobald sie die Versandgeschwindigkeit ändern. Das Engineering-Team besteht darauf, dass der Code alle automatisierten Assertions in der Pull-Request-Pipeline bestanden hat. Die Product Managerin merkt an, dass niemand die überarbeitete Spezifikation zum Stapeln von Rabatten vor Entwicklungsbeginn geprüft hat. Bevor jemand Produktionscode ändert, braucht das Team eine gemeinsame Sprache dafür, was Tests hätten aufdecken sollen, was Debugging als Nächstes leistet und welche Entscheidung Stakeholder treffen müssen.
:::

## Mehr als Schaltflächen anklicken oder Assertions ausführen

Viele Teams behandeln Softwaretesten als späte Phase, in der die Anwendung ausgeführt und auf Erfolg oder Fehler geprüft wird. Dieses Missverständnis reduziert Testen auf **Testausführung** und lässt Planung, Überwachung, Analyse, Entwurf, Implementierung, Abschluss und Prüfungen ohne Ausführung außen vor, etwa Anforderungsreviews und statische Codeanalyse. In der Terminologie von ISTQB Foundation Level ist Softwaretesten eine koordinierte Menge von Aktivitäten, mit denen Defekte aufgedeckt und die Qualität von Softwarearbeitsergebnissen bewertet werden. Jedes Arbeitsergebnis, das gerade bewertet wird, ob User Story, OpenAPI-Schema, Datenbankmigrationsskript oder bereitgestellter Checkout-Service, heißt **Testobjekt**.

Testen hat zwei breite Formen. **Dynamisches Testen** führt Code in einer Laufzeitumgebung aus, übergibt Eingaben und vergleicht beobachtete Ausgaben mithilfe strukturierter Testverfahren mit erwarteten Ergebnissen. **Statisches Testen** untersucht Arbeitsergebnisse, ohne sie auszuführen: Teams führen strukturierte Reviews von Architekturvorgaben durch oder nutzen statische Analysewerkzeuge für Quellcode, um Fehler zu finden, bevor überhaupt ein Binärprogramm kompiliert wird. Da Testen auch von Risikopriorisierung, Aufwandsschätzung, Planung von Umgebungen und Statuskommunikation abhängt, ist es sowohl eine technische Disziplin als auch eine gesteuerte Aktivität. Werkzeuge beschleunigen Ausführung und Berichterstellung. Testen bleibt jedoch eine intellektuelle Aufgabe, für die Fachkenntnis, analytisches Denken, kritisches Denken und systemisches Denken erforderlich sind.

### Verifikation und Validierung bei echten Releases

Ein weiteres verbreitetes Missverständnis lautet, Testen prüfe nur, ob Software schriftlichen Spezifikationen entspricht. Das ist **Verifikation**. Sie fragt, ob das Testobjekt den festgelegten Anforderungen, Schnittstellenverträgen und Entwurfsregeln entspricht. **Validierung** geht weiter: Sie bewertet, ob die Software die Bedürfnisse von Nutzern und Stakeholdern in ihrer tatsächlichen Betriebsumgebung erfüllt.

Betrachten wir den Checkout-Vorfall bei Northwind Shop. Angenommen, die Spezifikation sagte ausdrücklich, dass bei Auswahl des Expressversands jeder aktive Rabattgutschein gelöscht wird, und die Entwickler setzten diese Regel ohne Programmierfehler genau so um. Die automatisierten Prüfungen waren erfolgreich (**Verifikation erfolgreich**). Echte Käufer brechen ihren Einkauf trotzdem ab, weil das stille Löschen eines Rabatts sie überrascht und den Erwartungen des Marketings widerspricht (**Validierung fehlgeschlagen**). Vor einem Release sind beide Perspektiven wichtig.

| Dimension | Verifikation | Validierung |
|---|---|---|
| Kernfrage | Erfüllt das Testobjekt seine festgelegten Anforderungen? | Löst das Testobjekt die Bedürfnisse der Stakeholder im realen Betrieb? |
| Primäre Nachweise | Entwurfsspezifikationen, API-Schemas, Akzeptanzkriterien, regulatorische Regeln | Nutzerabläufe, produktionsnahe Versuche, Usability-Feedback, Abnahmetests |
| Typischer Fehler | Code missachtet eine festgelegte Regel, etwa ein gültiges Rabattformat abzulehnen | Die Spezifikation selbst ist fehlerhaft oder unvollständig, etwa weil sie den Rabatt beim Versandwechsel löscht |
| Zeitpunkt im Lieferprozess | Reviews und Komponenten- oder Systemprüfungen während der gesamten Lieferung | Frühe Stakeholder-Demos sowie Abnahme- und Betriebsbereitschaftsprüfungen |

:::exam-lens Formulierungen zu Verifikation und Validierung
CTFL-Fragen beschreiben oft ein System, das einer schlecht formulierten Anforderung genau folgt, und fragen dann, welches Ziel verfehlt wurde. Achten Sie auf Wendungen wie „entspricht der Spezifikation“ (Verifikation) und „erfüllt betriebliche Bedürfnisse oder Stakeholdererwartungen“ (Validierung).
:::

## Die neun typischen Testziele zuordnen

Teams testen Software aus bestimmten Gründen und nicht bloß, um bis zum Release beschäftigt zu sein. CTFL v4.0.1 nennt neun typische Testziele, die bestimmen, worauf ein Team in einem Projekt den Schwerpunkt legt:

1. **Arbeitsergebnisse bewerten**, zum Beispiel Anforderungen, User Stories, Architekturdiagramme und Quellcode, bevor die Ausführung beginnt.
2. **Fehler auslösen und Defekte finden**, damit Probleme bei dynamischen Läufen sichtbar werden, bevor Kunden darauf stoßen.
3. **Die erforderliche Abdeckung sicherstellen**, zum Beispiel alle Regeln für Rabattberechtigungen oder ausgewählte Quellcodezweige abdecken.
4. **Das Risiko unzureichender Softwarequalität senken** in wichtigen Abläufen wie Zahlungseinzug oder Steuerberechnung.
5. **Prüfen, ob festgelegte Anforderungen erfüllt wurden**, durch nachvollziehbare Prüfungen anhand funktionaler und nicht funktionaler Spezifikationen.
6. **Die Einhaltung vertraglicher, gesetzlicher und regulatorischer Pflichten prüfen**, etwa PCI DSS für Zahlungsabwicklung oder Barrierefreiheitsstandards.
7. **Stakeholdern Informationen bereitstellen**, damit Produkt, Engineering und Betrieb Releaseentscheidungen auf Grundlage von Nachweisen treffen können.
8. **Vertrauen in die Qualität des Testobjekts schaffen**, wenn Tests wichtige Szenarien zuverlässig ausführen, ohne schwerwiegende Probleme aufzudecken.
9. **Vollständigkeit und Eignung für den Zweck validieren**, damit sich das Produkt im realen Einsatz wie von Stakeholdern erwartet verhält.

**Der Kontext verändert die Priorität** dieser Ziele. Bei einem schnellen Update eines internen Verwaltungsdashboards können die Prüfung der Kernabläufe und schnelles Feedback zum Risiko im Vordergrund stehen. Bei der Migration eines Bankbuchungssystems sind Compliance-Verifikation, nachvollziehbar belegte Abdeckung und das Vertrauen der Stakeholder besonders wichtig. Der gewählte Softwareentwicklungslebenszyklus (SDLC), die Teststufe, das Produktrisikoprofil, die Unternehmensstruktur, Wettbewerbsdruck und Fristen bis zur Markteinführung beeinflussen, welche Ziele das größte Gewicht haben.

:::predict Eine API zur Terminplanung im Gesundheitswesen besteht 98 % der Funktionalitätsprüfungen. Das Rechtsteam verlangt Prüfungsnachweise dafür, dass Einwilligungskennzeichen von Patienten nicht umgangen werden können. Welche zwei Testziele stehen dahinter?
**Die Einhaltung gesetzlicher und regulatorischer Anforderungen prüfen** und **Stakeholdern Informationen bereitstellen**, zusätzlich das Risiko unzureichender Qualität senken. Selbst wenn das funktionale Verhalten gut aussieht, machen regulatorische Vorgaben Compliance-Nachweise zu einer Voraussetzung für das Release.
:::

## Testen von Debugging trennen

In stark ausgelasteten Engineering-Teams sagen Mitarbeitende oft „Ich teste den Fehler“, obwohl sie einen Debugger anhängen und Stackframes schrittweise durchgehen. Testen und Debugging sind verschiedene Aktivitäten mit unterschiedlichen Zielen, Fähigkeiten und häufig auch Verantwortlichen.

Beim **dynamischen Testen** besteht die Aufgabe darin, einen durch einen zugrunde liegenden Defekt verursachten Fehler auszulösen und eindeutige beobachtbare Nachweise festzuhalten: Eingaben, Umgebung sowie erwartetes und tatsächliches Ergebnis. Sobald ein Fehler beobachtet wurde, übernimmt **Debugging** als Entwicklungsaktivität. Dabei wird der Defekt lokalisiert, analysiert und beseitigt. Die typische Abfolge beim dynamischen Debugging umfasst drei Schritte:

1. **Fehler reproduzieren**: die genauen Bedingungen herstellen, unter denen der Rabattcode verschwand.
2. **Diagnose**: Logs, Traces und Codepfade prüfen, um den Defekt einzugrenzen, zum Beispiel einen React-Zustandsreset beim Ändern des Warenkorbzustands durch die Versandoption.
3. **Defekt beheben**: die Implementierung so ändern, dass beim Wechsel der Versandgeschwindigkeit berechtigte Rabattcodes erhalten bleiben.

Wenn **statisches Testen** einen Defekt unmittelbar aufdeckt, etwa eine fehlende Nullprüfung, die ein Linter meldet, oder einen mehrdeutigen Satz in einem Spezifikationsreview, sind **Reproduktion und Diagnose nicht erforderlich**. Der Defekt ist bereits im Arbeitsergebnis sichtbar. Beim Debugging kann man sich daher direkt auf seine Beseitigung konzentrieren.

Nach der Korrektur wird in zwei gezielten Formen weitergetestet. Erstens führt ein **Fehlernachtest** den zuvor fehlgeschlagenen Test erneut aus, möglichst durch dieselbe Person wie beim ursprünglichen Test, um die tatsächliche Behebung zu bestätigen. Zweitens prüft ein **Regressionstest** nicht betroffene Systembereiche wie Steuerberechnung, Einlösung von Geschenkkarten und Bestellbestätigungs-E-Mails. So wird festgestellt, ob die Korrektur an anderer Stelle unbeabsichtigte Nebenwirkungen verursacht hat.

| Aktivität | Typischer Auslöser | Hauptziel | Typisch verantwortlich | Nächster Schritt nach Abschluss |
|---|---|---|---|---|
| Dynamisches Testen | Testfälle oder Charters auf laufender Software | Fehler auslösen und Qualität bewerten | Tester oder Entwickler | Fehler zum Debugging melden oder Release-Status aktualisieren |
| Statisches Testen | Arbeitsergebnis in Review oder Analyse | Defekte direkt finden, ohne Code auszuführen | Reviewer, Entwickler oder statische Werkzeuge | Defekt direkt beseitigen, keine Reproduktion nötig |
| Debugging | Durch dynamisches Testen gemeldeter Fehler oder direkter statischer Fund | Defekt reproduzieren, diagnostizieren und korrigieren | Entwickler | Aktualisierten Build zum Fehlernachtest übergeben |
| Fehlernachtest | Behobener Defekt in einem neuen Build | Prüfen, ob der ursprüngliche Fehler nicht mehr auftritt | Vorzugsweise derselbe Tester, der den Fehler fand | Defekt schließen und Regressionstests starten |
| Regressionstest | Korrektur oder Änderung an beliebiger Stelle im System | Unbeabsichtigte Nebenwirkungen in unveränderten Bereichen finden | Automatisierte Suite oder Tester | Releasebereitschaft oder neue Defekte melden |

:::warning Fehlernachtest nicht mit Debugging gleichsetzen
Ein Entwickler, der eine lokale Korrektur in der IDE schrittweise untersucht, führt Debugging durch und keinen unabhängigen Fehlernachtest. Solange das ursprüngliche Fehlerszenario nicht am integrierten Build erneut ausgeführt wurde und Regressionstests angrenzendes Verhalten abdecken, sollte der Defekt für das Release nicht als behoben markiert werden.
:::

## Interaktives Lab: Checkout-Fehler einordnen

Bearbeiten Sie den folgenden Vorfall bei Northwind Shop, um Testziele, statische und dynamische Befunde, Debugging sowie Prüfungen nach einer Korrektur auseinanderzuhalten.

```oca-lab
{
  "id": "ctfl-l-1-1-triage",
  "type": "branch",
  "title": "Checkout-Rabattfehler: Testen oder Debugging",
  "prompt": "Ein Rabattcode eines Käufers verschwindet bei Northwind Shop immer dann, wenn die Versandgeschwindigkeit geändert wird. Wählen Sie in jedem Schritt die passende Aktion.",
  "trademark": "ISTQB ist eine eingetragene Marke des International Software Testing Qualifications Board. OpenCert Academy ist unabhängig und weder mit ISTQB verbunden noch von ISTQB unterstützt.",
  "start": "s1",
  "nodes": {
    "s1": {
      "prompt": "Supporttickets melden, dass der Rabatt von 15 % verschwindet, wenn von Standard- auf Expressversand gewechselt wird. Der Code bestand die CI-Unit-Tests. Was ist der erste Schritt vom Ticket zur Engineering-Maßnahme?",
      "choices": [
        {"label": "Das Problem zum Testfehler erklären, weil die Unit-Tests bestanden wurden, und direkt einen Hotfix ausrollen", "verdict": "avoid", "outcome": "Überspringt die Diagnose und riskiert weitere Ausfälle", "explain": "Bestandene Unit-Tests senken nur das Risiko. Sie beweisen nicht, dass keine Defekte existieren. Ein ungeprüfter Hotfix ohne Reproduktion und Diagnose kann Steuer- oder Zahlungslogik beschädigen."},
        {"label": "Den Fehler mit den genauen Warenkorbeingaben und dem Versandwechsel reproduzieren und dann die Zustandsänderung beim Debugging diagnostizieren", "next": "s2", "verdict": "best", "outcome": "Klare Grenze zwischen beobachtetem Fehler und Debugging", "explain": "Dynamisches Testen deckt den Fehler auf. Beim Debugging wird er reproduziert, der zugrunde liegende Defekt im Code oder Zustandsmanagement lokalisiert und gezielt behoben."},
        {"label": "Die Rabattanforderung aus der Spezifikation löschen, damit die vorhandenen Tests weiterhin erfolgreich sind", "verdict": "avoid", "outcome": "Opfert Validierung zugunsten von Papierarbeit", "explain": "Anforderungen an fehlerhaftes Verhalten anzupassen, verbirgt ein echtes Stakeholderbedürfnis. Dadurch wird eine Verifikationsprüfung erfolgreich, während die Validierung sicher fehlschlägt."}
      ]
    },
    "s2": {
      "prompt": "Bei der Diagnose finden die Entwickler außerdem einen mehrdeutigen Satz in der PR-Spezifikation: 'recalculate discounts on cart update'. Die Persistenz des Rabatts wird nicht erklärt. Was für ein Befund ist das?",
      "choices": [
        {"label": "Ein dynamischer Laufzeitfehler, der in Staging reproduziert werden muss", "verdict": "avoid", "outcome": "Verwechselt statische Defekte in Arbeitsergebnissen mit dynamischen Fehlern", "explain": "Ein mehrdeutiger Satz in einer Spezifikation ist ein Defekt in einem statischen Arbeitsergebnis. Sie müssen keine Software ausführen oder einen Laufzeitfehler reproduzieren, um ihn zu klären und zu beheben."},
        {"label": "Ein Defekt in einem statischen Arbeitsergebnis, der ohne Reproduktion direkt beseitigt werden kann", "next": "s3", "verdict": "best", "outcome": "Statisches Testen korrekt behandelt", "explain": "Statisches Testen findet Defekte direkt in Dokumenten oder Quellcode. Das Debugging kann die Mehrdeutigkeit daher ohne Reproduktion im laufenden System beseitigen."}
      ]
    },
    "s3": {
      "prompt": "Der Entwickler committet eine Korrektur, die gültige Rabattcodes bei Versandänderungen erhält. Welches Testpaar sollte Northwind vor dem Ausrollen des Patches ausführen?",
      "choices": [
        {"label": "Nur der Entwickler, der die geänderte Zeile lokal in einem Debugger schrittweise untersucht", "verdict": "avoid", "outcome": "Bleibt beim Debugging stehen, ohne unabhängige Bestätigung", "explain": "Die lokale Untersuchung im Debugger bestätigt die Absicht des Entwicklers, nicht die Releasebereitschaft. Sie überspringt sowohl den formalen Fehlernachtest am Build als auch Regressionstests für angrenzende Checkout-Abläufe."},
        {"label": "Fehlernachtest des ursprünglichen Rabattfehlerszenarios, vorzugsweise durch denselben Tester, plus Regressionstests für Steuern, Versandkosten und Geschenkkarten", "verdict": "best", "outcome": "Vollständiger Testzyklus nach der Korrektur", "explain": "Der Fehlernachtest prüft, ob der ursprüngliche Defekt beseitigt wurde. Regressionstests prüfen, ob die Änderung am Warenkorbzustand benachbarte Checkout-Berechnungen beschädigt hat."}
      ]
    }
  }
}
```

## Diese Abgrenzung im eigenen Lieferteam anwenden

Halten Sie vor dem Teststart für einen Sprint oder ein Release die zwei oder drei wichtigsten Testziele ausdrücklich im Testplan oder in den Notizen zum Story-Kickoff fest. Kombinieren Sie dynamische Prüfungen laufender Builds mit statischen Prüfungen von Spezifikationen und Pull Requests. Vereinbaren Sie eine klare Übergabe: Tester und automatisierte Prüfungen liefern reproduzierbare Fehlernachweise, Entwickler debuggen zur Lokalisierung und Beseitigung der Ursache, und Fehlernachtests sowie Regressionstests prüfen den resultierenden Build vor der Releasefreigabe.
