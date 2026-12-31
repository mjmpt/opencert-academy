---
id: ctfl-l-1.4
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-1.4]
lang: de
title: "Testprozessaktivitäten, Testware, Nachverfolgbarkeit und zentrale Testrollen"
summary: "Die sieben Testaktivitäten verbinden, den Testprozess an den Projektkontext anpassen, Testware organisieren, bidirektionale Nachverfolgbarkeit pflegen und Testmanagement von Testrollen unterscheiden."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/traceability
    title: "Traceability (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect: [traceability, requirements]
  - url: https://csrc.nist.gov/glossary/term/configuration_management
    title: "Configuration Management (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect: [configuration management, control]
  - url: https://docs.python.org/3/library/unittest.html
    title: "unittest: Unit testing framework (Python Documentation)"
    checked: '2026-12-30'
    expect: [test fixture, test case, test suite, test runner]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Start eines Abonnementangebots in mehreren Regionen bei CloudNote
CloudNote führt gestaffelte Unternehmensabrechnung in Nordamerika und der EU ein. Vier Squads arbeiten gleichzeitig daran: Abrechnungs-Backend, Admin-Web-UI, SSO-Identität und PDF-Rechnungserstellung. Während des Releasezyklus wird eine Steuerbefreiungsregel in Jira geändert. Niemand kann sagen, welche automatisierten Tests diese Regel abdecken, welche Staging-Fixtures noch gültig sind oder ob Testleitung oder Senior SDET die Exit-Kriterien und das Restrisiko aktualisieren muss. Ein wiederholbarer Testprozess mit klarer Testware und Nachverfolgbarkeit macht aus diesem Chaos eine planbare Releaseausführung.
:::

## Die sieben zentralen Testaktivitäten

Testen unterscheidet sich je nach Domäne und Lebenszyklus. Ausgereifte Testprozesse ordnen die Arbeit dennoch meist **sieben Hauptgruppen von Testaktivitäten** zu. Diagramme zeigen sie oft nacheinander. In der Praxis laufen sie **iterativ und parallel**: Testüberwachung und -steuerung finden vom Start bis zum Abschluss laufend statt, während Analyse und Entwurf kommender Stories parallel zur Ausführung aktueller Builds stattfinden.

1. **Testplanung**: Ziele festlegen, einen für den Projektkontext passenden Ansatz wählen, Ressourcen und Termine zuweisen sowie Ein- und Austrittskriterien innerhalb der Projektbeschränkungen bestimmen.
2. **Testüberwachung und Teststeuerung**: Die *Überwachung* vergleicht den tatsächlichen Fortschritt kontinuierlich mit dem Plan, etwa gefundene Defekte, erreichte Abdeckung und Hindernisse der Umgebung. Die *Steuerung* ergreift bei Abweichungen Korrekturmaßnahmen, etwa riskante Funktionen neu zu priorisieren, Tester umzuverteilen oder eine verspätete Testumgebung zu eskalieren.
3. **Testanalyse**: Die **Testbasis** aus Anforderungen, User Stories, API-Spezifikationen und Risikoregistern untersuchen, testbare Funktionen erkennen, Unklarheiten oder Anomalien darin finden, **Testbedingungen** („was testen“) definieren und die Testbarkeit bewerten. Dabei kommen oft strukturierte Testverfahren zum Einsatz.
4. **Testentwurf**: Testbedingungen zu Testfällen auf hoher Ebene und Testcharters („wie testen“) ausarbeiten, erforderliche **Testdaten** bestimmen, **Testumgebung**, Infrastruktur und Werkzeuge entwerfen und **Abdeckungselemente** festlegen.
5. **Testimplementierung**: Konkrete **Testware** zur Ausführung erstellen oder beschaffen: detaillierte manuelle oder automatisierte Testskripte, logisch geordnete Testsuites mit Ausführungsplan, vorbereitete Testdaten, verifizierte Umgebungen und unterstützende Fixtures oder Stubs.
6. **Testausführung**: Testsuites manuell oder über automatisierte CI-Runner am Testobjekt ausführen, tatsächliche mit erwarteten Ergebnissen vergleichen, Resultate protokollieren, Anomalien untersuchen, etwa flüchtige Netzwerk-Timeouts gegenüber echten Produktdefekten, bestätigte Defekte melden und den Ausführungsfortschritt verfolgen.
7. **Testabschluss**: An Meilensteinen wie Release, Sprintende oder Projektabschluss Testware zur Wiederverwendung archivieren, freigegebene Assets an Wartungsteams übergeben, offene Defekte als Änderungsanträge oder Backlog-Einträge erfassen, Erkenntnisse für Verbesserungen festhalten und einen **Testabschlussbericht** veröffentlichen.

### Interaktiver Ablauf: CTFL-Testprozess

Gehen Sie die sieben Aktivitäten durch und sehen Sie, wie Planung, laufende Überwachung und Steuerung, technische Aufgaben sowie Abschluss im Releasezyklus zusammenhängen.

```oca-walkthrough
{
  "id": "ctfl-l-1-4-process-flow",
  "mode": "flow",
  "title": "Testprozessaktivitäten nach CTFL v4.0.1",
  "caption": "Iterativer Ablauf aus Testplanung, laufender Überwachung und Steuerung, Analyse, Entwurf, Implementierung, Ausführung und Abschluss.",
  "trademark": "Schematische Darstellung gemäß der Terminologie von ISTQB CTFL Syllabus v4.0.1. OpenCert Academy ist unabhängig und weder mit ISTQB verbunden noch von ISTQB unterstützt.",
  "nodes": [
    {"id": "plan", "label": "1. Testplanung", "sub": "Ziele, Umfang, Ansatz"},
    {"id": "mon", "label": "2. Überwachung und Steuerung", "sub": "Fortschritt verfolgen, Plan anpassen"},
    {"id": "an", "label": "3. Testanalyse", "sub": "Was testen (Bedingungen)"},
    {"id": "des", "label": "4. Testentwurf", "sub": "Wie testen (Fälle, Daten)"},
    {"id": "imp", "label": "5. Testimplementierung", "sub": "Suites, Fixtures, Umgebungen erstellen"},
    {"id": "exe", "label": "6. Testausführung", "sub": "Tests ausführen, Defekte protokollieren"},
    {"id": "comp", "label": "7. Testabschluss", "sub": "Berichten, archivieren, verbessern"}
  ],
  "steps": [
    {"label": "Releaseumfang planen", "note": "CloudNotes Testziele, Risikoprioritäten, Zeitplan, Ein- und Austrittskriterien sowie Teamrollen vor Testbeginn festlegen.", "activeNodes": ["plan"]},
    {"label": "Kontinuierlich überwachen und steuern", "note": "Den Testfortschritt während des gesamten Lebenszyklus mit dem Plan abgleichen und bei Änderungen von Risiken oder Hindernissen Steuerungsmaßnahmen auslösen.", "activeNodes": ["mon"]},
    {"label": "Testbasis analysieren", "note": "Abrechnungsstories, Umsatzsteuerspezifikationen und OpenAPI-Schemas prüfen, um Unklarheiten früh zu finden und priorisierte Testbedingungen abzuleiten.", "activeNodes": ["an", "mon"]},
    {"label": "Fälle und Daten entwerfen", "note": "Testbedingungen in Testfälle, explorative Charters, Abdeckungselemente, Testdatendefinitionen und Umgebungsanforderungen umsetzen.", "activeNodes": ["des", "mon"]},
    {"label": "Ausführbare Testware implementieren", "note": "Automatisierte Skripte, manuelle Verfahren, Fixtures, Mocks und geordnete Testsuites für eine zuverlässige Ausführung erstellen.", "activeNodes": ["imp", "mon"]},
    {"label": "Ausführen und Ergebnisse erfassen", "note": "Geplante Suites in CI und Staging ausführen, tatsächliche mit erwarteten Ergebnissen vergleichen, Anomalien analysieren und reproduzierbare Defektberichte anlegen.", "activeNodes": ["exe", "mon"]},
    {"label": "Abschließen und Erkenntnisse sichern", "note": "Abschlussbericht veröffentlichen, offene Defekte schließen oder zurückstellen, wiederverwendbare Regressionstests archivieren und Erkenntnisse in den nächsten Zyklus übernehmen.", "activeNodes": ["comp"]}
  ]
}
```

## Testprozess an den Projektkontext anpassen

Testen findet nicht im luftleeren Raum statt. Form, Formalität, Reihenfolge und Dokumentationsaufwand der sieben Aktivitäten hängen von **Kontextfaktoren** ab:

- **Stakeholder**: Geschäftsleitung, Product Owner, Compliance-Beauftragte und Endnutzer haben verschiedene Bedürfnisse und Risikobereitschaft.
- **Teammitglieder**: Teamgröße, Fähigkeiten, Domänenwissen und verfügbare Werkzeuge beeinflussen, was automatisiert und was manuell untersucht wird.
- **Geschäftsdomäne**: Sicherheitskritische Avionik oder Bankbücher benötigen strengere Nachweise und Nachverfolgbarkeit als eine interne Veranstaltungsplanungsseite.
- **Technische Faktoren**: Systemarchitektur, Drittanbieter-APIs, Softwaretypen und verfügbare CI/CD-Pipelines prägen Testumgebungen und Ausführungsgeschwindigkeit.
- **Projektbeschränkungen**: Umfang, Budget, Zeitplan und Releasekadenz bestimmen, welche Aktivitäten parallel laufen oder verkürzt werden.
- **Organisationsfaktoren**: Unternehmensstruktur, Governance-Regeln, regulatorische Pflichten und gewählter SDLC, etwa sequenziell, Agile oder DevOps.

Beim EU-Steuerrelease von CloudNote werden die Testplanung und Testbedingungen in einem zweiwöchigen Scrum-Sprint leichtgewichtig während der Sprintplanung behandelt und direkt in Jira-Tickets dokumentiert. Das jährliche SOC-2-Audit verlangt dagegen formelle Abschlussberichte und archivierte Ausführungsprotokolle.

## Testware nach Aktivität organisieren

Jede Testaktivität erzeugt greifbare Arbeitsergebnisse, die gemeinsam **Testware** heißen. Wird Testware versioniert und unter Konfigurationsmanagement gestellt, laufen keine veralteten Skripte gegen aktualisierte Builds.

| Testaktivität | Typische erzeugte Testware | Beispiel für CloudNote-Abrechnung |
|---|---|---|
| **Testplanung** | Testplan, Testzeitplan, Risikoregister, Ein- und Austrittskriterien | EU-Abrechnungstestplan mit Umsatzsteuerrisikomatrix und Go-/No-Go-Schwellen |
| **Testüberwachung und -steuerung** | Fortschrittsberichte, Anweisungen, Risikoinformationen | Wöchentlicher Burn-up blockierter SSO-Tests mit Umverteilungsanweisung |
| **Testanalyse** | Priorisierte Testbedingungen, Defektberichte zur Testbasis | Liste der Umsatzsteuerbefreiungen und Ticket zu fehlender Rundungsspezifikation |
| **Testentwurf** | Testfälle, Charters, Abdeckungselemente, Anforderungen an Daten und Umgebung | Grenzfälle für Rechnungen über 0 EUR, 99.99 EUR und mit EU-Reverse-Charge |
| **Testimplementierung** | Testverfahren, automatisierte Skripte, Testsuites, Daten, Ausführungsplan, Umgebungsobjekte wie Stubs, Treiber und Fixtures | Python-`unittest`-Suites mit Stripe-Webhook-Mocks und vorbereiteten Mandanten-Fixtures |
| **Testausführung** | Testprotokolle, Defektberichte | CI-JUnit-Protokolle und Defektbericht zu doppelter PDF-Steuerzeile |
| **Testabschluss** | Abschlussbericht, Verbesserungsmaßnahmen, dokumentierte Erkenntnisse, Änderungsanträge | Releasezusammenfassung mit 94 % Risikoabdeckung und zurückgestelltem Legacy-Exportdefekt |

:::exam-lens Testanalyse, Testentwurf und Testimplementierung
Merken Sie sich für CTFL-Fragen diese kurze Zuordnung:
- **Analyse** = *was testen* (Testbedingungen aus der Testbasis ableiten).
- **Entwurf** = *wie testen* (Testfälle, Charters, Abdeckungselemente und Daten- oder Umgebungsdefinitionen).
- **Implementierung** = *aufbauen und zusammenstellen* (Skripte, Suites, Ausführungsplan, gefüllte Daten sowie konfigurierte Fixtures und Umgebungen).
:::

## Bidirektionale Nachverfolgbarkeit zwischen Testbasis und Testware

Wenn sich eine Regel zur Steuerbefreiung bei CloudNote während des Sprints ändert, muss das Team sofort erkennen können, was davon betroffen ist. **Nachverfolgbarkeit** schafft explizite Verknüpfungen zwischen Elementen der **Testbasis** wie Anforderungen, Stories, Risiken und Vorschriften und daraus entstehender **Testware** wie Testbedingungen, Testfällen, automatisierten Skripten und Ausführungsergebnissen.

**Genaue bidirektionale Nachverfolgbarkeit** bietet fünf praktische Vorteile:

- **Abdeckung prüfen**: Verknüpfungen von Testfällen zu Anforderungen bestätigen, dass jede wichtige Regel passenden Tests zugeordnet ist.
- **Restrisiko bewerten**: Verknüpfungen von Testergebnissen zu Risiken zeigen, welches Risiko vor dem Start noch nicht gemindert ist.
- **Änderungsauswirkungen analysieren**: Bei Anforderungsänderungen zeigen Vorwärtsverknüpfungen sofort betroffene Testfälle, Fixtures und Skripte, die aktualisiert werden müssen.
- **Audits und IT-Governance unterstützen**: Externe Auditoren können unabhängig prüfen, ob vorgeschriebene Kontrollen tatsächlich getestet wurden und bestanden haben.
- **Stakeholderberichte verständlicher machen**: Fortschritts- und Abschlussberichte lassen sich besser lesen, wenn sie den Status direkt Geschäftsmerkmalen oder Anforderungen zuordnen statt undurchsichtige Skriptzahlen zu nennen.

:::predict Ein Product Owner ändert zwei Tage vor dem Code-Freeze die Kündigungsrichtlinie für Abonnements. Das Team fragt, welche vorhandenen automatisierten Tests aktualisiert werden müssen und ob eine Anforderung für Kunden dadurch Abdeckung verliert. Welche Praxis beantwortet beides sofort?
**Bidirektionale Nachverfolgbarkeit** zwischen der Testbasis, also der Kündigungsanforderung, und der Testware, also Testbedingungen, Testfällen, automatisierten Skripten und Testergebnissen. Ohne Vorwärts- und Rückwärtsverknüpfungen müssen Entwickler raten, welche Skripte betroffen sind, und riskieren veraltete Assertions im Release.
:::

## Testmanagementrolle und Testrolle

CTFL v4.0.1 konzentriert sich auf **zwei zentrale Rollen**, ohne ein starres Unternehmensschema für Berufsbezeichnungen vorzugeben. Die tatsächliche Aufgabenverteilung hängt von Kontext, Teamgröße und Fähigkeiten ab.

| Zentrale Rolle | Hauptfokus | Primäre Testaktivitäten | Mögliche Besetzung |
|---|---|---|---|
| **Testmanagementrolle** | Gesamtverantwortung für Testprozess und Team sowie Leitung des Testens | Testplanung, Testüberwachung, Teststeuerung, Testabschluss | Testmanager, Teamleitung, Entwicklungsleitung, gemeinsam verantwortliches Scrum-Team oder teamübergreifende Testleitung |
| **Testrolle** | Gesamtverantwortung für den technischen Aspekt des Testens | Testanalyse, Testentwurf, Testimplementierung, Testausführung | QA Engineer, Testanalyst, SDET, Softwareentwickler oder Business Analyst |

**Verschiedene Personen können die Rollen zu verschiedenen Zeiten übernehmen**. In kleinen Teams kann **eine Person beide Rollen gleichzeitig ausfüllen**. In einem Agile-Squad bei CloudNote arbeiten Entwickler und Tester täglich an der Testrolle zusammen, teilen die Sprintüberwachung in Stand-ups und verlassen sich für teamübergreifende Release-Governance auf einen Testmanager außerhalb des Squads.

:::warning Rollenbezeichnungen bilden keine Silos
Wenn man annimmt, nur Personen mit „Test Manager“ im Titel dürften planen oder Tests abschließen, bleiben Agile-Teams ohne Führung. CTFL definiert Rollen anhand von **Aktivitäten und Verantwortlichkeiten**, nicht anhand von HR-Titeln oder Teamgröße.
:::

Wenn die sieben Aktivitäten sichtbar bleiben, Testware versioniert ist, Nachverfolgbarkeitsverknüpfungen aktuell sind und beide Rollen klar zugewiesen wurden, bringen plötzliche Anforderungsänderungen mitten im Sprint die Releasefreigabe nicht aus dem Takt.
