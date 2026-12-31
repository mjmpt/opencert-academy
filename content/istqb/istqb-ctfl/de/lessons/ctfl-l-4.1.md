---
id: ctfl-l-4.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.1]
lang: de
title: "Überblick über Testverfahren: Black-Box-, White-Box- und erfahrungsbasierte Kategorien"
summary: "Erfahren Sie, wie systematische Testverfahren Testanalyse und Testentwurf unterstützen, wie sich Black-Box-, White-Box- und erfahrungsbasierte Kategorien unterscheiden und wie Sie für einen Projektkontext die passende Kombination wählen."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Test Analysis
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Black box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - black box testing
      - functional
  - url: https://csrc.nist.gov/glossary/term/white_box_testing
    title: "White box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - white box testing
      - internal
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Eine Hypothekenberechnung mit Raten oder systematisch testen
Ein Fintech-Team führt einen Rechner zur Einschätzung der Hypothekenfinanzierbarkeit ein. Er verarbeitet Einkommen, Bonitätswert, Eigenkapitalquote, Darlehenslaufzeit und Immobilientyp. Alle möglichen Kombinationen numerischer Eingaben zu testen, ist mathematisch unmöglich. Ungezieltes Klicken deckt einige typische Abläufe ab, übersieht aber einen Grenzfall: Ein Veteranendarlehen ohne Eigenkapital trifft auf den maximal zulässigen Schulden-Einkommens-Anteil. Systematische Testverfahren ersetzen blindes Ausprobieren durch eine kompakte, begründbare Menge an Testfällen, die direkt auf messbare Überdeckungselemente bezogen ist.
:::

## Warum systematische Testverfahren nötig sind

Vollständiges Testen ist bei nichttrivialer Software unmöglich. Testverfahren helfen Testenden, zwei zentrale Aufgaben diszipliniert und wiederholbar zu lösen:

- **Testanalyse (was testen?)**: Aus der Testbasis oder dem internen Entwurf testbare **Testbedingungen** ableiten und konkrete **Überdeckungselemente** festlegen.
- **Testentwurf (wie testen?)**: Geeignete **Testdaten** auswählen und daraus eine vergleichsweise kleine, aber ausreichende Menge von **Testfällen** zusammenstellen, die diese Überdeckungselemente prüfen.

Statt fünfzig zufällige Szenarien zu erfinden, die alle dieselbe Regel prüfen und einen anderen Zweig unberührt lassen, reduziert ein strukturiertes Verfahren Wiederholungen. Es liefert außerdem eine klare Kennzahl für den Testfortschritt: die **Überdeckung**, also den Anteil der festgelegten Überdeckungselemente, die eine Testsuite ausgeführt hat.

Der Standard **ISO/IEC/IEEE 29119-4** katalogisiert formale Softwaretestverfahren. Der CTFL-Lehrplan v4.0 gliedert grundlegende Verfahren in drei sich ergänzende Kategorien: **Black-Box**, **White-Box** und **erfahrungsbasiert**. Hinzu kommen kollaborative Ansätze, die Fehler vermeiden sollen, bevor Code geschrieben wird.

## Vergleich der drei Kategorien von Testverfahren (FL-4.1.1)

Jede Kategorie betrachtet das Testobjekt aus einem anderen Blickwinkel, stützt sich auf andere Artefakte und macht andere Fehlerarten sichtbar.

| Merkmal | Black-Box (spezifikationsbasiert) | White-Box (strukturorientiert) | Erfahrungsbasiert |
|---|---|---|---|
| **Primäre Grundlage** | Festgelegtes externes Verhalten (Anforderungen, User Stories, API-Spezifikationen, Modelle) | Interne Struktur und Verarbeitung (Quellcode, Kontrollfluss, Architektur) | Wissen der Testenden, Fachintuition, frühere Fehler und Untersuchungskompetenz |
| **Bezug zur internen Implementierung?** | Nein | Ja | Nicht zwingend; äußere und innere Hinweise können geprüft werden |
| **Wann Tests entworfen werden können** | Sobald Spezifikationen oder Anforderungen vorliegen, also früh im SDLC | Erst wenn interner Entwurf oder Quellcode vorhanden ist | Jederzeit, besonders nützlich bei knapper Zeit oder lückenhafter Dokumentation |
| **Unempfindlichkeit gegenüber Refactoring** | Hoch; Tests bleiben gültig, wenn sich der Code, aber nicht das geforderte Verhalten ändert | Geringer; Änderungen an interner Struktur oder Zweigen erfordern oft Anpassungen | Mittel; hängt von menschlicher Anpassung und dem Lernen aus Fehlern ab |
| **Objektives Überdeckungsmaß?** | Ja (Partitionen, Grenzen, Entscheidungsregeln, Zustände und Übergänge) | Ja (Anweisungen, Zweige, Pfade) | Eingeschränkt (Checklistenpunkte, abgeschlossene Test-Charta, Sitzungsnotizen) |
| **Blinder Fleck** | Nicht implementierte oder undokumentierte Abwehrzweige und toter Code | Auslassungsfehler (Anforderungen, die nicht programmiert wurden) | Stark von einzelnen Fähigkeiten abhängig und schwer identisch zu wiederholen |
| **CTFL-Verfahren v4.0** | Äquivalenzklassenbildung, Grenzwertanalyse, Entscheidungstabellen, Zustandsübergänge | Anweisungstests, Zweigtests | Fehlervorhersage, exploratives Testen, checklistenbasiertes Testen |

### Black-Box-Testverfahren (spezifikationsbasiert)

Black-Box-Verfahren leiten Tests ausschließlich aus dem **festgelegten Verhalten** des Testobjekts ab. Code und interne Architektur werden nicht untersucht. Da die Tests nur von Eingaben, Vorbedingungen und erwarteten äußeren Ergebnissen abhängen, bleiben sie auch dann nützlich, wenn die Implementierung vollständig neu geschrieben wird. Wird beispielsweise ein altes Python-Modul zur Preisberechnung durch einen kompilierten Rust-Dienst ersetzt, bleiben Äquivalenzklassen-, Grenzwert- und Entscheidungstabellentests gültig, solange sich die Preisregeln nicht ändern.

Eine klare Spezifikation genügt für Black-Box-Tests. Teams können sie daher früh im SDLC entwerfen, sogar bevor die Programmierung beginnt. Das unterstützt Shift-Left-Praktiken und testgetriebene Entwicklung.

### White-Box-Testverfahren (strukturorientiert)

White-Box-Verfahren leiten Tests durch Analyse der **internen Struktur und Verarbeitung** des Testobjekts ab. Dazu gehören Kontrollflussgraphen innerhalb von Funktionen, bedingte Zweige, Schleifen und interne Datenflüsse. Weil die interne Struktur bekannt sein muss, können Tests erst entworfen werden, wenn Entwurf oder Implementierung vorliegen.

Die wesentliche Stärke ist die Vollständigkeit bezogen auf das tatsächlich Gebaute. Überdeckungsmessungen können tote Zweige, selten genutzte Ausweichbehandlungen und unausgeführte Fehlerpfade aufdecken, selbst wenn Anforderungen vage oder veraltet sind. Der zugehörige blinde Fleck sind **Auslassungsfehler**: Vergisst eine Entwicklerin, einen geforderten Treuerabatt überhaupt zu implementieren, kann die Zweigüberdeckung des vorhandenen Codes trotzdem 100 Prozent anzeigen. Der fehlende Code kann schließlich nicht gemessen werden.

### Erfahrungsbasierte Testverfahren

Erfahrungsbasierte Verfahren nutzen das **Wissen, die Intuition und die Mustererkennung** erfahrener Testender. Sie berücksichtigen das frühere Verhalten der Anwendung, häufige Programmierfehler in einer Sprache und Ausfallarten ähnlicher Systeme.

Da ihre Wirksamkeit stark von der Erfahrung der Testenden abhängt, sind diese Verfahren weniger wiederholbar als formale Black-Box- oder White-Box-Methoden. Dennoch finden sie regelmäßig subtile, unerwartete Fehler, die formale Modelle übersehen, etwa ungewöhnliche Unicode-Zeichen, Race Conditions durch Doppelklicks, beschädigte Abläufe nach Betätigung der Zurück-Schaltfläche oder missverständliche Fehlermeldungen. Sie **ergänzen** spezifikations- und strukturorientierte Verfahren, ersetzen diese aber nicht.

:::predict Ein Zahlungs-Microservice wird intern umgebaut. Verschachtelte Schleifen werden durch eine Streaming-Bibliothek ersetzt, während der API-Vertrag unverändert bleibt. Welche Kategorie der vorhandenen Tests lässt sich ohne Überarbeitung direkt weiterverwenden?
**Black-Box-Tests** bleiben direkt verwendbar, weil sie sich allein auf festgelegtes äußeres Verhalten und nicht auf die interne Implementierung stützen. White-Box-Tests, die eng an interne Code-Strukturen oder simulierte private Funktionen gekoppelt sind, müssen nach dem Refactoring dagegen häufig angepasst werden. Auch die Überdeckung muss anhand des neuen Kontrollflusses erneut gemessen werden.
:::

## Verfahren im jeweiligen Kontext auswählen und kombinieren

Kein einzelnes Verfahren eignet sich für jedes Risiko oder Artefakt. Erfahrene Testende kombinieren Verfahren abhängig von verfügbaren Informationen, dominierenden Risiken und Lieferphase.

| Projektszenario | Primäre Kategorie | Ergänzende Verfahren | Warum die Kombination passt |
|---|---|---|---|
| Gut dokumentierte Rabattlogik im Checkout | **Black-Box** (Entscheidungstabellen, ÄK, GWA) | **White-Box** (Zweigüberdeckung) und **Fehlervorhersage** | Entscheidungsregeln erfassen Kombinationen, GWA findet Grenzfehler, Zweigüberdeckung zeigt versteckten Abwehrcode, Fehlervorhersage prüft abgelaufene Gutscheine |
| Veraltete Dokumentation und komplexe Verzweigungen in einer alten Utility-Bibliothek | **White-Box** (Anweisungs- und Zweigtests) | **Exploratives Testen** | White-Box-Tests schaffen ein objektives Sicherheitsnetz über echte Codepfade; explorative Tests untersuchen realistische Nutzungsszenarien |
| Neuer Prototyp einer Verbraucheroberfläche, knappe Frist und wenige Spezifikationen | **Erfahrungsbasiert** (explorativ und mit Checklisten) | Leichte **Black-Box-Tests** (ÄK für wichtige Formulare) | Gleichzeitiges Lernen und Testen findet wichtige Bedienungs- und Ablaufprobleme, ohne umfangreiche Spezifikationen abzuwarten |
| Zustandssteuerung eines sicherheitskritischen Medizingeräts | **Black-Box** (Zustandsübergangstests für alle Übergänge) | **White-Box** (strikte Zweig- und Pfadüberdeckung) | Prüft geforderte Zustandsfolgen, sicheres Verhalten bei ungültigen Übergängen und nicht ausgeführte Sicherheitslogik |
| Eingabeprüfung einer stark belasteten REST-API | **Black-Box** (ÄK und dreipunktige GWA) | **Fehlerangriffe** (Injektion, übergroße Nutzdaten) | Systematische Bereichstests prüfen die Vertragstreue, Fehlerangriffe untersuchen die Sicherheitsresilienz |

### Faktoren für die Auswahl von Testverfahren

Berücksichtigen Sie bei der Zeitplanung für die Kategorien in einem realen Projekt diese Faktoren:

- **Art und Kritikalität der Komponente**: Regulatorische, finanzielle und sicherheitskritische Funktionen benötigen sorgfältige Black-Box-Modelle zusammen mit messbaren White-Box-Überdeckungszielen.
- **Qualität und Verfügbarkeit der Testbasis**: Vollständige, eindeutige Spezifikationen stützen Entscheidungstabellen, Zustandsmodelle und GWA. Bei lückenhaften Spezifikationen sind explorative Tests, Checklisten und gemeinsame Workshops geeigneter.
- **Zugriff auf Quellcode und Entwurf**: Geschlossene Anbieter-Binärdateien beschränken Teams auf Black-Box- und erfahrungsbasierte Verfahren. Interner Code ermöglicht White-Box-Überdeckungswerkzeuge.
- **Wissen und Fähigkeiten des Teams**: Formale Modellierung erfordert Schulung. Exploratives Testen hängt von Fachwissen, Neugier und analytischem Geschick ab.
- **SDLC-Phase und Zeitdruck**: Frühe Planung begünstigt Black-Box-Entwurf, Unit-Tests White-Box-Prüfungen. Enge Freigabefristen erfordern risikoorientierte Checklisten und zeitlich begrenzte explorative Test-Charta.
- **Zu erwartende Fehlerarten**: Off-by-one-Fehler sprechen für GWA, komplexe geschäftliche Kombinationen für Entscheidungstabellen, Fehler in Lebenszyklusabläufen für Zustandsübergänge und fehlende Fehlerbehandlung für Zweigüberdeckung und Fehlerangriffe.

:::warning Hohe Überdeckung in einer Kategorie bedeutet kein geringes Risiko
Eine Äquivalenzklassenüberdeckung von 100 Prozent bedeutet, dass jede Eingabeklasse einmal geprüft wurde. Sie sagt nichts über die Genauigkeit an Grenzen, Wechselwirkungen mehrerer Parameter oder verborgene interne Codepfade aus. Umgekehrt garantiert eine Zweigüberdeckung von 100 Prozent nicht, dass keine Anforderungen fehlen. Kombinieren Sie Kategorien bewusst, damit ihre jeweiligen blinden Flecken ausgeglichen werden.
:::

:::exam-lens Zentrale Unterscheidungen für CTFL v4.0 FL-4.1.1
- **Black-Box = spezifikationsbasiert**: Stützt sich auf *festgelegtes Verhalten*, unabhängig von der *internen Implementierung*. Bei unverändertem Verhalten übersteht sie ein Code-Refactoring.
- **White-Box = strukturorientiert**: Stützt sich auf *interne Struktur und Verarbeitung*. Entwurf oder Code müssen zuerst vorliegen. Fehlende Anforderungen (Auslassungsfehler) werden nicht automatisch sichtbar.
- **Erfahrungsbasiert**: Hängt stark von *Wissen und Fähigkeiten der Testenden* ab. Sie **ergänzt** Black-Box- und White-Box-Verfahren und ersetzt nicht den Bedarf an geregelter Überdeckung.
- **Testanalyse und Testentwurf**: Die Testanalyse beantwortet **was testen?** (Testbedingungen). Der Testentwurf beantwortet **wie testen?** (Testfälle, Testdaten, Überdeckungselemente).
:::

## Drei Blickwinkel auf dieselbe Funktion anwenden

Betrachten Sie erneut den Hypothekenrechner aus dem Eingangsfall. Die drei Kategorien ergeben eine kompakte, wertvolle Testsuite statt Hunderter ungezielter Klicks:

1. **Black-Box**: Teilen Sie Einkommen, Bonitätswert und Darlehenslaufzeit in Äquivalenzklassen ein (ÄK). Prüfen Sie exakte Schwellen wie Bonitätswerte 619/620/621 (GWA). Stellen Sie Immobilientypen den Regeln für die Eigenkapitalberechtigung in einer Entscheidungstabelle gegenüber.
2. **White-Box**: Führen Sie während der Unit-Tests Überdeckungswerkzeuge für das Tilgungsmodul aus. Prüfen Sie, ob alle Zweige ausgeführt werden, einschließlich der Behandlung von null Prozent Zinsen und Anpassungen der Treuhandreserve in Schaltjahren.
3. **Erfahrungsbasiert**: Führen Sie eine 45-minütige explorative Sitzung durch. Prüfen Sie das Neuladen des Browsers mitten im Antrag, eingefügte Währungssymbole, internationale Dezimalkommas und veraltete zwischengespeicherte Zinssätze.

Jede Ebene deckt Fehler auf, die die anderen beiden übersehen. So wird begrenzte Testzeit in breites, messbares Vertrauen umgesetzt.
