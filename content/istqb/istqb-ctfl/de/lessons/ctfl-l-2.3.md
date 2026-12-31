---
id: ctfl-l-2.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.3]
lang: de
title: "Wartungstests: Auslöser, Umfang und Auswirkungsanalyse"
summary: "Erklärt, wann und warum Wartungstests in Produktivsystemen ausgeführt werden, unterscheidet Änderungen, Migrationen und Stilllegungen als Auslöser und nutzt Auswirkungsanalysen zur sicheren Planung von Regressionstests."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Testing Throughout the Software Development Lifecycle
      - Waterfall, Agile, DevOps
  - url: https://dora.dev/capabilities/version-control/
    title: "Version Control (DORA)"
    checked: '2026-12-30'
    expect:
      - version control
      - configuration
      - traceability
  - url: https://dora.dev/capabilities/deployment-automation/
    title: "Deployment Automation (DORA)"
    checked: '2026-12-30'
    expect:
      - deployment automation
      - automated
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Umzug und Stilllegung einer Alt-Datenbank bei MetroTransit
MetroTransit betreibt das Fahrkartensystem an 180 Stationen rund um die Uhr. In den nächsten sechs Monaten stehen drei sehr unterschiedliche Ereignisse an: ein Notfallpatch für ein abgelaufenes TLS-Zertifikat, die Migration der zentralen Fahrgastdatenbank von einem veralteten lokalen Cluster zu einer verwalteten Cloud-Datenbank und die Stilllegung eines zehn Jahre alten Kiosk-Berichtsportals. Dessen historische Datensätze müssen sieben Jahre lesbar bleiben, damit öffentliche Prüfungen möglich sind. Keines dieser Vorhaben ist ein neues Produkt. Werden gezielte Wartungstests ausgelassen, drohen dennoch Ausfälle an den morgendlichen Zugangsschranken.
:::

## Was Wartungstests abdecken und wie sie sich unterscheiden

Nach der Inbetriebnahme verlagert sich die Entwicklungsarbeit von der Erstentwicklung auf die **Wartung** laufender Systeme. Dazu gehören die Fehlerbehebung (korrektiv), die Anpassung an neue Umgebungen oder Vorschriften (adaptiv), Verbesserungen von Leistung oder Wartbarkeit (perfektiv) und die sichere Stilllegung von Diensten am Lebensende. **Wartungstests** bewerten zwei Dinge:

1. **Die Änderungen selbst**: Es wird geprüft, ob ein Patch, Upgrade, Migrationsskript oder Stilllegungsverfahren korrekt funktioniert.
2. **Unveränderte Systemteile**, die unbeabsichtigte Nebenwirkungen erfahren könnten. Das wird mit Regressionstests geprüft.

Anders als bei neuen Systemen stehen Wartungstests oft vor engeren Rahmenbedingungen: unvollständiger oder veralteter Dokumentation, begrenzten Umgebungen mit realistischem Produktionsdatenvolumen, strikten Verfügbarkeitsanforderungen und Kunden, die auf das bestehende Verhalten angewiesen sind. Bei der Entscheidung, **wie viel** getestet wird, müssen deshalb das **Änderungsrisiko**, die **Größe des bestehenden Systems** und der **Umfang der Änderung** gegeneinander abgewogen werden.

## Drei Auslöser für Wartungstests

CTFL v4.0.1 ordnet alle Ereignisse, die Wartungstests auslösen, in **drei Kategorien** ein: **Änderungen**, **Migrationen** und **Stilllegungen**.

### 1. Änderungen

Änderungen umfassen **geplante Erweiterungen** wie funktionsbasierte Releases, **korrektive Änderungen** zur geplanten Fehlerbehebung, **Notfalländerungen** wie dringende Hotfixes für kritische Ausfälle oder aktive Sicherheitslücken sowie **Änderungen der Betriebsumgebung**, etwa Betriebssystem-Sicherheitspatches, Bibliotheksupgrades oder der Austausch von TLS-Zertifikaten.

Der Umfang richtet sich nach der Dringlichkeit. Eine geplante Funktionserweiterung im Quartalsrelease kann vollständige Analyse-, Entwurfs- und Regressionszyklen durchlaufen. Ein Notfall-Hotfix für Zahlungen um 2 Uhr nachts konzentriert sich zunächst auf Reproduktion und Bestätigung der Korrektur sowie auf risikoreiche Smoke- und Regressionstests. Wenn Zeit fehlt, folgt die umfassendere Validierung danach.

### 2. Migrationen

Migrationen verlagern ein System, eine Datenbank oder einen Datenbestand **von einer Betriebsplattform, Umgebung oder Version auf eine andere**. Beispiele sind der Wechsel von MetroTransits Fahrgastdatenbank von Oracle vor Ort zu PostgreSQL in der Cloud, die Umstellung eines Desktopclients auf Linux oder ein Upgrade der Stationsschranken auf eine neue Laufzeitversion.

Migrationstests prüfen **beide** Umgebungen und die Verbindung dazwischen:

- **Betriebstests der neuen Umgebung**, darunter Konfiguration, Konnektivität, Latenz, Zugriffssteuerungen und Failover.
- **Tests der migrierten Software** auf der neuen Plattform, einschließlich funktionaler und nichtfunktionaler Regression.
- **Prüfungen von Datenumwandlung und Integrität**, etwa Zeilenanzahl, Prüfsummen, Zeichenkodierung, Zeitzonenabweichungen, Rundungsregeln, Fremdschlüsselintegrität und Proben eines Rollbacks bei Datenmigration aus Altbeständen.

### 3. Stilllegung

Erreicht eine Anwendung oder Komponente das **Ende ihres Lebenszyklus**, erfordert die Außerbetriebnahme sorgfältige Tests. Es genügt nicht, einfach einen Server auszuschalten. Stilllegungstests prüfen:

- **Datenmigration oder Archivierung**: Historische Datensätze, etwa MetroTransits siebenjährige Prüfprotokolle, werden korrekt in den Archivspeicher übertragen. Sie bleiben abrufbar und lesbar, falls Regulierungsstellen oder Auditoren sie später anfordern.
- **Wiederherstellungs- und Abrufverfahren**: Teams testen tatsächlich, ob archivierte Datensätze wieder abgerufen werden können, statt sich auf vermeintlich funktionierende Sicherungen zu verlassen.
- **Sicherer Parallelbetrieb und Umschaltung**: Während Übergangszeiträumen, in denen alte und neue Systeme parallel laufen, wird geprüft, dass keine Hintergrundaufgaben, Webhooks oder Abrechnungsdatenströme weiter in den stillgelegten Dienst schreiben und keine Integrationen unerwartet abbrechen.

| Wartungsauslöser | Beispiel bei MetroTransit | Hauptfokus der Tests | Verdecktes Risiko beim Auslassen |
|---|---|---|---|
| **Änderung** | Notfall-TLS-Zertifikat oder Sicherheitspatch, geplante Tarifzonenänderung | Geändertes Verhalten und Regression verbundener Abläufe | Hotfix beschädigt Wiederholungen beim Kartentippen oder unbemerkt die API-Authentifizierung |
| **Migration** | Fahrgastdatenbank vom lokalen Cluster in die Cloud verlagern | Betrieb der neuen Plattform, Integrität der Datenumwandlung und Regression | Gekürzte Dezimalbeträge, verschobene Zeitzonen oder langsame Abfragepläne |
| **Stilllegung** | Altes Kiosk-Berichtsportal abschalten | Datenarchivierung, Abruf und Wiederherstellung für Prüfungen, saubere Umschaltung abhängiger Systeme | Unlesbare Compliance-Archive oder abgestürzte nachgelagerte Abrechnungsjobs |

:::exam-lens Wartungsauslöser schnell erkennen
Ordnen Sie den Auslöser anhand des **Verbs** im Szenario zu:
- „Gepatcht, aktualisiert, mit Hotfix versehen, erweitert oder ein Betriebssystem beziehungsweise eine Bibliothek aktualisiert“ bedeutet **Änderung**.
- „Von Plattform A auf Plattform B umgezogen oder Daten in ein neues System konvertiert“ bedeutet **Migration**.
- „Außer Betrieb genommen, eingestellt, abgeschaltet oder eine Anwendung am Lebensende archiviert“ bedeutet **Stilllegung**.
:::

## Auswirkungsanalyse: sicher entscheiden, was getestet wird

Änderungen an laufenden Systemen mit jahrelang gewachsenen Abhängigkeiten machen vollständige Tests von Grund auf selten praktikabel. Nur die geänderten Zeilen zu testen, kann jedoch nachgelagerte Aufrufer beschädigt lassen. Die **Auswirkungsanalyse** bewertet vor der Festlegung von Testumfang und Zeitplan, welche Softwareteile, Daten, Tests und verbundenen Systeme von einer Änderung betroffen sein könnten.

In der Praxis beantwortet die Auswirkungsanalyse vier konkrete Fragen:

1. **Welche Komponenten, APIs, Datenbanken und externen Systeme hängen vom geänderten Arbeitsergebnis ab?** Abhängigkeitsdiagramme, Versionskontrollhistorie und bidirektionale Rückverfolgbarkeit zeigen direkte und indirekte Auswirkungen.
2. **Welche bestehenden Testfälle und Testdaten sind noch gültig, müssen aktualisiert oder können stillgelegt werden?**
3. **Welche neuen Tests müssen das geänderte Verhalten oder das Migrationsskript abdecken?**
4. **Wie groß muss die Regressionssuite sein, damit das verbleibende Risiko vertretbar ist?**

### Wann Auswirkungsanalysen schwierig werden

Auch erfahrene Teams stoßen bei der Analyse alter Systeme auf Probleme. CTFL nennt mehrere typische Hindernisse:

- **Fehlende, veraltete oder ungenaue Spezifikationen und Dokumentation**, wenn implizites Wissen mit früheren Autoren verloren gegangen ist.
- **Schwache oder defekte Rückverfolgbarkeit** zwischen Anforderungen, Codemodulen, Datenbankschemata und Testfällen.
- **Nicht gewartete oder schlecht dokumentierte Testfälle**, denen niemand vertraut oder deren Zweck niemand versteht.
- **Begrenztes Fachwissen oder fehlende Werkzeugunterstützung**, etwa keine Abhängigkeitszuordnung, keine automatisierten Vertragstests oder unübersichtlich gekoppelte Module.
- **Zu wenig Augenmerk auf Wartbarkeit beim ursprünglichen Entwurf**, wodurch selbst kleine Änderungen unvorhersehbare Auswirkungen auf andere Module haben.

:::predict MetroTransit legt sein altes Kiosk-Berichtsportal nächsten Monat still. Eine Führungskraft sagt: „Wir müssen nicht testen, weil wir Software löschen und keine Funktionen hinzufügen.“ Wie antworten Sie anhand der CTFL-Grundsätze für Wartungstests?
**Stilllegung ist ein ausdrücklicher Auslöser für Wartungstests.** Auch beim Abschalten einer Anwendung müssen Teams die korrekte Archivierung oder Migration der Daten testen, die Wiederherstellung und Lesbarkeit der Datensätze während der siebenjährigen Prüfungsfrist prüfen und sicherstellen, dass nachgelagerte Aufgaben und Partnerintegrationen kontrolliert auslaufen oder sauber zum Ersatzdienst wechseln.
:::

:::warning Auch Notfall-Hotfixes brauchen eine Auswirkungsanalyse
Bei einem kritischen Ausfall entsteht Druck, sofort einen Ein-Zeilen-Patch zu veröffentlichen. Selbst eine **fünfminütige Auswirkungsprüfung**, die direkte Aufrufer und Datenbankmigrationen prüft sowie kritische Smoke- und Fehlernachtests ausführt, senkt deutlich das Risiko, dass aus einem Ausfall ein größerer Kaskadenausfall wird.
:::

## Praktische Checkliste vor jeder Wartungsänderung

Bevor MetroTransit ein Änderungs-, Migrations- oder Stilllegungsfenster beginnt, stimmt das Team ein kurzes Bereitschaftsgate ab:

- **Auslöser bestimmen**: Änderung, Migration oder Stilllegung sowie Dringlichkeit, geplant oder Notfall.
- **Auswirkungsanalyse durchführen**: Versionskontrolländerungen, Rückverfolgbarkeitsverknüpfungen und Abhängigkeitskarten verwenden, um geänderte Bereiche und Regressionstestziele festzulegen.
- **Testmittel aktualisieren**: Veraltete Testdaten auffrischen, betroffene Prüfbedingungen anpassen und Tests für neue Migrationsprüfungen oder Archivwiederherstellung ergänzen.
- **Rollback üben und Beobachtbarkeit prüfen**: Automatisierte Bereitstellungspipelines verwenden, damit sich unerwartete Regressionen sauber zurücknehmen lassen.
- **Verbleibendes Risiko dokumentieren**: Stakeholder informieren, wenn Zeitbeschränkungen ein kleineres Notfall-Regressionsfenster erzwingen, und nach Stabilisierung Folgeprüfungen planen.

Wer Änderungen, Migrationen und Stilllegungen mit derselben strukturierten Sorgfalt wie neue Funktionen behandelt und dabei Auswirkungsanalyse und verlässliche Rückverfolgbarkeit nutzt, schützt die Verfügbarkeit, ohne den Betrieb lahmzulegen.
