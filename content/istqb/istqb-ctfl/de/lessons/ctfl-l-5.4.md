---
id: ctfl-l-5.4
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.4, ctfl-5.5]
lang: de
title: "Konfigurationsmanagement für Testware und Defektmanagement"
summary: "Verwenden Sie Baselines, Versionsverwaltung und Rückverfolgbarkeit, um Testware konsistent zu halten. Verfassen Sie vollständige, reproduzierbare Defektberichte und steuern Sie sie in einem klaren Ablauf."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/configuration_management
    title: "NIST CSRC Glossary: Configuration Management"
    checked: '2026-12-30'
    expect: ["configuration management", "control"]
  - url: https://csrc.nist.gov/glossary/term/traceability
    title: "NIST CSRC Glossary: Traceability"
    checked: '2026-12-30'
    expect: ["traceability", "requirements"]
  - url: https://git-scm.com/book/en/v2/Getting-Started-About-Version-Control
    title: "Pro Git: About Version Control"
    checked: '2026-12-30'
    expect: ["version control", "revision"]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Ein Phantomfehler im Laborportal eines Krankenhauses
Ein Integrationstester führt ein Regressionspaket auf Build `v4.2.1-rc3` aus. In PDF-Laborberichten fehlt die Spalte mit Referenzbereichen. Er erstellt ein kurzes Ticket: „PDF defekt, hohe Priorität“, aber ohne Build-ID, Browserversion, Beispielauftragsnummer oder Reproduktionsschritte. Der zugewiesene Entwickler lädt den aktuellen Branch `main` (`v4.2.2-dev`), betrachtet ein anderes Patienten-PDF, sieht die Spalte und markiert das Ticket als „Nicht reproduzierbar“. Zwei Tage später lehnt das Krankenhaus den Release Candidate ab, nachdem Ärzte den fehlenden Bereich auf produktionsnahen Daten melden. Sowohl **Konfigurationsmanagement** als auch **Defektmanagement** versagten.
:::

## Konfigurationsmanagement unterstützt Tests

**Konfigurationsmanagement (CM)** identifiziert, steuert und verfolgt Arbeitsergebnisse während Entwicklung und Test (FL-5.4.1, K2). Kontrollierte Arbeitsergebnisse heißen **Konfigurationselemente**. Dazu gehören Testpläne, Teststrategien, Testbedingungen, Testfälle, Testskripte, Testdatensätze, Testergebnisse, Testprotokolle, Testberichte und die geprüften Softwarekomponenten, oft **Testobjekte** genannt.

Auch komplexe Ressourcen wie eine ganze Staging-Umgebung lassen sich als zusammengesetzte Konfigurationselemente verwalten. CM hält dann Versionen und Beziehungen ihrer Einzelteile fest: Datenbank-Engine, Container-Image-Digest, Betriebssystem-Patchstand, Feature-Flags und Version des simulierten Dienstes.

Wird ein Konfigurationselement geprüft und formal für Tests freigegeben, entsteht eine **Baseline**. Jede spätere Änderung muss dann einen kontrollierten Änderungsprozess durchlaufen, statt still und spontan vorgenommen zu werden. Da CM den Übergang von einer Baseline zur nächsten dokumentiert, kann das Team zu einem früheren Stand **zurückkehren**, um alte Testergebnisse zu reproduzieren, eine Regression zu bestätigen oder ein externes Audit zu bestehen.

Wirksames CM bietet drei Sicherheiten:

- **Eindeutige Identifikation und Versionskontrolle:** Jedes Konfigurationselement einschließlich der Testobjekte erhält eine eindeutige ID und Versionsnummer. Änderungen werden in der Versionsverwaltung verfolgt.
- **Änderungsverfolgung und Beziehungen:** CM dokumentiert, welche Version wann, von wem und warum geändert wurde und wie Artefakte zusammenhängen. So kann etwa Anforderung `REQ-214` dem Testfall `TC-089` zugeordnet sein, der gegen `pdf-renderer:4.2.1-rc3` mit der Fixture `lab-panel-v2.json` läuft. Das sichert **Rückverfolgbarkeit** über den Testprozess.
- **Eindeutige Referenzen in Testware:** Testfälle, Protokolle und Defektberichte verweisen auf exakte IDs und Versionen statt auf vage Bezeichnungen wie „letztes Staging“ oder „die Tabelle, die John letzte Woche geschickt hat“.

In DevOps-Pipelines wird automatisiertes CM direkt in Continuous Integration, Continuous Delivery und Continuous Deployment eingebunden. Git-Commits versionieren Anwendungscode zusammen mit Testskripten, Containerregistries pinnen unveränderliche Image-Digests und Infrastructure-as-Code-Vorlagen erzeugen identische temporäre Testumgebungen.

:::predict Ein Tester aktualisiert ein automatisiertes Regressionsskript für eine neu gestaltete Checkout-Schaltfläche in einem Feature-Branch. Er führt das neue Skript jedoch gegen einen älteren Release-Branch mit altem Layout aus. Alle Tests schlagen fehl. Welche CM-Sicherheit ist nicht gewährleistet?
**Versionsabgleich und eindeutige Referenzierung zwischen Konfigurationselementen.** Testskripte und Testobjekt müssen gemeinsam versioniert oder auf passende Baselines festgelegt werden, damit die richtige Testware-Version gegen den passenden Software-Build läuft.
:::

## Ablauf des Defektmanagements von Fund bis Abschluss

Da das Erkennen von Defekten ein zentrales Testziel ist, braucht das Team einen gemeinsamen **Defektmanagementprozess** (FL-5.5.1, K3). Eine begriffliche Präzisierung in CTFL: Wird eine unerwartete Beobachtung zuerst gemeldet, ist sie zunächst eine **Anomalie**. ISO/IEC/IEEE 29119-3 nennt Defektberichte *Incident Reports*. Bei Triage und Untersuchung zeigt sich, ob ein echter Codefehler oder ein falsch positives Ergebnis aufgrund fehlerhafter Testdaten, eines Umgebungsproblems, eines Missverständnisses oder einer nicht genehmigten Änderungsanforderung vorliegt.

Anomalien können in jeder SDLC-Phase gemeldet werden. Auch Befunde aus statischen Tests wie statischen Analysen oder Reviews sollten einem vergleichbaren Ablauf folgen, damit nichts verloren geht.

Ein Defektmanagementprozess legt mindestens Folgendes fest:

1. **Klassifizierungsregeln** für Schweregrad, Priorität, betroffene Komponente und Ursache.
2. **Lebenszyklus** jedes Berichts von der Entdeckung bis zum Abschluss:
   - **Melden (Neu/Offen):** Anomalie mit genügend reproduzierbaren Details und Nachweisen erfassen.
   - **Analysieren und klassifizieren:** Verhalten reproduzieren, Duplikate und falsch positive Befunde erkennen, Schweregrad und Priorität festlegen und betroffene Anforderungen oder Risiken verknüpfen.
   - **Reaktion entscheiden:** Sofort beheben, später einplanen, als Duplikat markieren, ablehnen (kein Defekt oder erwartetes Verhalten) oder in einen Änderungsantrag umwandeln.
   - **Beheben und bestätigen:** Entwickler korrigieren den Defekt. Tester führen einen Fehlernachtest auf dem korrigierten Build und Regressionstests betroffener Bereiche aus.
   - **Schließen oder wieder öffnen:** Nach bestandenem Fehlernachtest schließen. Bleibt der Fehler bestehen, mit neuen Nachweisen wieder öffnen.

Gute Defektberichte erfüllen drei unterschiedliche Ziele:

- Entwicklern und Ingenieuren präzise Nachweise zur schnellen Diagnose und Korrektur geben.
- Objektive Qualitätsdaten liefern, etwa offene Defekte, Schweregradtrends und Defektdichte.
- Wiederkehrende Muster für **Prozessverbesserung** zeigen, zum Beispiel wiederholte Fehlkonfigurationen als Hinweis auf fehlende CM-Automatisierung oder unklare Anforderungen.

## Vollständiger Defektbericht

Der Vergleich eines unklaren Tickets mit einem vollständigen dynamischen Defektbericht nach CTFL v4.0 zeigt, wie fehlende Angaben die Triage verzögern:

| Feld des Defektberichts | Zweck | Beispiel aus dem Krankenhausportal |
|---|---|---|
| **Eindeutige ID** | Bericht in Tools, Commits und Versionshinweisen eindeutig verfolgen | `DEF-4812` |
| **Titel (Zusammenfassung)** | Kompakte Zeile mit Komponente, Bedingung und Fehler | `PDF lab report omits reference-range column for chemistry panels with >12 analytes` |
| **Datum, Organisation, Autor und Rolle** | Verantwortlichkeit und Auditspur belegen, oft automatisch erfasst | `2026-12-28`, Clinical IT QA, Maya Chen (Integration Tester) |
| **Testobjekt und Umgebung** | Exakte Version des Builds sowie Betriebssystem, Browser, Datenbank, Flags und Hardware | `pdf-renderer:4.2.1-rc3`, `portal-api:4.2.1-rc3`, Chrome 131 unter Windows 11, Staging-Cluster `eu-west-2` |
| **Kontext des Defekts** | Testfall, Testaktivität, SDLC-Phase, Technik, Checkliste oder synthetische Testdaten | Systemintegrationstest, `TC-PDF-014` (BVA >12 Zeilen), synthetische Fixture `chem-panel-15.json` |
| **Beschreibung und Reproduktionsnachweis** | Nummerierte Reproduktionsschritte und Protokolle, Datenbankauszüge, Screenshots oder Aufzeichnungen | 1. Als `clinician_qa` anmelden 2. Auftrag `ORD-9021` öffnen 3. PDF exportieren. Anhänge: `def4812-missing-col.png`, `renderer-err.log` |
| **Erwartetes und tatsächliches Ergebnis** | Zeigt eindeutig, worin der Fehler besteht | **Erwartet:** Referenzbereichsspalte erscheint auf Seite 1 und läuft sauber auf Seite 2 weiter. **Tatsächlich:** Überschrift und Werte fehlen, sobald es mehr als 12 Zeilen gibt. |
| **Schweregrad (Auswirkung)** | Negative Wirkung auf Beteiligte, Betrieb oder Anforderungen | `High` (Ärzte könnten Laborwerte ohne manuelle Prüfung falsch deuten) |
| **Priorität (Dringlichkeit der Behebung)** | Geschäftliche und zeitliche Dringlichkeit | `Urgent / P1` (blockiert den anstehenden Krankenhausstart) |
| **Status** | Aktuelle Phase des Lebenszyklus | `Open`, später etwa `Waiting to be fixed`, `Awaiting confirmation testing`, `Re-opened`, `Closed`, `Deferred`, `Duplicate` oder `Rejected` |
| **Referenzen** | Verknüpfungen zu Testfällen, Anforderungen, Risiken und anderen Defekten | `REQ-LAB-044`, `TC-PDF-014`, `RISK-09` |

:::warning Schweregrad und Priorität nicht verwechseln
**Schweregrad** misst technische oder geschäftliche *Auswirkung*. **Priorität** beschreibt, *wie bald* das Team den Defekt beheben muss. Ein Tippfehler in einer kleinen internen Admin-Fußzeile kann niedrigen Schweregrad und niedrige Priorität haben. Ein Tippfehler im Firmennamen auf einer regulatorischen Startseite kann technisch wenig schwer, aber geschäftlich hoch priorisiert sein. Ein Absturz, der nur in einem veralteten Migrationsskript eines einzelnen Kunden auftritt, kann schwerwiegend sein und trotzdem niedrige Priorität haben.
:::

## Interaktives Szenario: Defektbericht vervollständigen und triagieren

Gehen Sie den Vorfall mit dem Laborportal durch und entscheiden Sie, wie der Bericht ohne Zeitverlust und ohne Verdeckung eines freigabekritischen Defekts weiterbearbeitet wird.

```oca-lab
{
  "id": "ctfl-l-5-4-defect-triage",
  "type": "branch",
  "title": "Vollständigkeit des Defektberichts und Triageablauf",
  "prompt": "Ein Tester hat ein Ticket mit zwei Wörtern ('PDF broken, high priority') eingereicht. Ein Entwickler auf einem neueren Branch antwortete 'Cannot Reproduce'. Führen Sie die Triage korrekt durch.",
  "trademark": "ISTQB ist eine eingetragene Marke des International Software Testing Qualifications Board. OpenCert Academy ist unabhängig und weder mit ISTQB verbunden noch von ISTQB unterstützt.",
  "start": "intake",
  "nodes": {
    "intake": {
      "prompt": "Sie leiten die Triage und sehen das unvollständige Ticket. Was ist der beste nächste Schritt?",
      "choices": [
        {
          "label": "Ticket sofort als Rejected schließen, damit es die Kennzahl offener Bugs nicht verschlechtert",
          "verdict": "avoid",
          "outcome": "Möglicherweise schwerer klinischer Defekt unbemerkt verworfen",
          "explain": "Eine ungeprüfte Anomalie nur für saubere Kennzahlen zu schließen, verschleiert ein echtes Risiko. Fehlende Angaben erfordern zusätzliche Nachweise, keine vorschnelle Ablehnung."
        },
        {
          "label": "Fehlende CM- und Reproduktionsangaben anfordern: genaue Build- und Umgebungs-ID, Testdaten-Fixture, nummerierte Schritte, Soll- und Ist-Ergebnis sowie Protokolle oder Screenshots",
          "next": "retest",
          "verdict": "best",
          "outcome": "Reproduzierbare Nachweise gegen die genaue Baseline gesammelt",
          "explain": "Gute Triage hält Anomalien sichtbar und sammelt eindeutige Versionsreferenzen (`pdf-renderer:4.2.1-rc3`), Testdaten (`chem-panel-15.json`), erwartetes und tatsächliches Verhalten sowie Protokolle. Entwickler können so denselben Fehler reproduzieren."
        },
        {
          "label": "Ticket allen Backend-Entwicklern zugleich zuweisen und ohne Reproduktion auf P0 hochstufen",
          "verdict": "avoid",
          "outcome": "Mehrere Teams ohne verwertbare Details beschäftigt",
          "explain": "Eine Eskalation ohne Build-ID, Schritte und Protokolle verschwendet Entwicklungszeit. Niemand kann prüfen, ob dieselbe fehlerhafte Baseline vorliegt."
        }
      ]
    },
    "retest": {
      "prompt": "Entwickler haben die Baseline `pdf-renderer:4.2.1-rc3` ausgecheckt, den Fehler mit `chem-panel-15.json` reproduziert und eine Korrektur in `4.2.1-rc4` zusammengeführt. Was setzt den Status auf Closed?",
      "choices": [
        {
          "label": "Bericht direkt nach dem Zusammenführen des Pull Requests auf Closed setzen",
          "verdict": "avoid",
          "outcome": "Fehlernachtest und Regression übersprungen",
          "explain": "Das Zusammenführen des Codes bestätigt nicht, dass der Defekt im gebauten Testobjekt behoben wurde. Bis zur Prüfung der Korrektur in der Zielumgebung sollte der Status 'Awaiting confirmation testing' lauten."
        },
        {
          "label": "Status auf 'Awaiting confirmation testing' setzen, `TC-PDF-014` und verwandte PDF-Regressionstests auf `4.2.1-rc4` ausführen und erst nach bestandenen Sollprüfungen schließen",
          "verdict": "best",
          "outcome": "Abschluss mit erhaltener Rückverfolgbarkeit bestätigt",
          "explain": "Der Fehlernachtest auf der exakten korrigierten Baseline weist nach, dass der ursprüngliche Fehler nicht mehr auftritt. Regressionstests sichern angrenzende Layouts ab. Die dokumentierte Build-ID erhält die CM-Rückverfolgbarkeit vor dem Schließen."
        }
      ]
    }
  }
}
```

Der Bericht bleibt auch nach einer Korrektur nützlich, wenn Statuswechsel, betroffene Baseline und Testergebnis nachvollziehbar eingetragen werden. So können andere Beteiligte sehen, was geprüft wurde und auf welcher Version die Entscheidung beruht.

:::exam-lens Was CTFL v4.0 zu Abschnitt 5.4 und 5.5 erwartet
Bei **Konfigurationsmanagement (5.4)** achten Sie auf Begriffe wie **Konfigurationselement**, **Baseline** (genehmigter Stand, nur über Änderungssteuerung veränderbar), **Rückkehr zur Reproduktion** und **Rückverfolgbarkeit**. Bei **Defektmanagement (5.5, K3)** geht es oft darum, fehlende Pflichtangaben im Bericht zu erkennen: Build und Umgebung, Soll-/Ist-Ergebnis, Reproduktionsschritte, Schweregrad gegenüber Priorität, Protokolle oder Referenzen. Oder es wird der nächste Status verlangt. Schließen Sie nie, bevor der Fehlernachtest erfolgreich war. Halten Sie Anomalien bei dynamischen wie statischen Tests im Triageprozess.
:::
