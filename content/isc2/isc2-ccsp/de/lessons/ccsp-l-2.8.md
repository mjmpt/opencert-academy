---
id: ccsp-l-2.8
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-2.8
lang: de
title: Auditierbarkeit, Nachvollziehbarkeit und Rechenschaftspflicht bei Datenereignissen
summary: 'Wie Sie Datenereignisse in der Cloud nachvollziehbar machen: Festlegen von Ereignisquellen und erforderlichen Attributen, Protokollierung,
  Speicherung und Analyse von Ereignissen, Schutz der Protokollintegrität, Chain of Custody und Nichtabstreitbarkeit.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/92/r1/ipd
  title: NIST SP 800-92 Rev. 1 (draft), Cybersecurity Log Management Planning Guide
  checked: 2026-11-24
  expect:
  - log management
- url: https://csrc.nist.gov/glossary/term/chain_of_custody
  title: Chain of custody (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - chain of custody
- url: https://csrc.nist.gov/glossary/term/non_repudiation
  title: Non-repudiation (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - non-repudiation
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Szenario
Eine Vermögensverwaltung erfährt, dass ein ehemaliger Mitarbeiter vor seinem Wechsel zu einem Wettbewerber möglicherweise Kundenportfolios heruntergeladen hat. Die Anwälte des Unternehmens wollen genau wissen, worauf wann, von wo und durch wen zugegriffen wurde, und benötigen Beweismittel, die vor Gericht Bestand haben. Die Cloud-Umgebung verfügt zwar über Protokolle, doch manche Dienste protokollieren nur administrative Änderungen, Datei-Downloads aus der Dokumenten-SaaS werden nicht erfasst, und der Protokollspeicher erlaubt Administratoren das Löschen von Einträgen. Der Cloud-Sicherheitsmanager muss eine Protokollierung entwerfen, die Datenereignisse auditierbar und zurechenbar macht.
:::

## Was Sie wissen müssen

### Ereignisquellen

Datenereignisse entstehen an vielen Stellen einer Cloud-Umgebung:

- **Audit-Protokolle des Cloud-Anbieters**: Aktionen der Management Plane (wer eine Richtlinie geändert oder einen Bucket erstellt hat) und, sofern aktiviert, Aktionen der Data Plane (wer ein Objekt gelesen oder eine Tabelle abgefragt hat).
- **Anwendungsprotokolle**: fachliche Aktionen wie das Anzeigen eines Kundendatensatzes oder das Exportieren eines Berichts.
- **Protokolle des Identitätsanbieters**: Anmeldungen, MFA-Ereignisse, Token-Ausstellungen.
- **SaaS-Audit-Protokolle**: Dateiansichten, Downloads, Änderungen an Freigaben.
- **Netzwerkprotokolle**: Flow-Daten, Firewall- und Proxy-Aufzeichnungen.
- **Endpoint-Protokolle**: Dateioperationen auf verwalteten Geräten.

Entscheiden Sie, welche Quellen für jede Datenklassifizierung relevant sind. Restricted-Daten erfordern in der Regel eine Protokollierung der Datenzugriffe, nicht nur der administrativen Vorgänge.

### Erforderliche Ereignisattribute

Ein Ereignis ist nur dann nützlich, wenn es Wer, Was, Wann, Wo und Wie beantwortet:

| Attribut | Beispiel |
|---|---|
| Identität | Benutzer-ID, Dienstkonto, föderierte Identität, Sitzungs-ID |
| Aktion | Lesen, Herunterladen, Exportieren, Löschen, Teilen, Berechtigungsänderung |
| Objekt | Datensatz, Datei, Datensatzkennungen, Klassifizierung |
| Zeit | Zeitstempel in UTC aus synchronisierten Uhren |
| Quelle | IP-Adresse, Geräte-ID, Geolokalisierung, User-Agent |
| Ergebnis | Erfolg oder Fehlschlag, Fehlercodes |
| Kontext | Anfrage-ID, Anwendung, Genehmigungsreferenz |

Einheitliche Formate und synchronisierte Zeit (NTP) ermöglichen die Korrelation über Quellen hinweg.

### Protokollierung, Speicherung und Analyse

- **Sammeln** Sie Ereignisse zentral (SIEM, Log Analytics) kurz nach ihrem Auftreten.
- **Speichern** Sie sie mit einer Aufbewahrungsdauer, die gesetzlichen und Ermittlungsanforderungen entspricht, bei Audit-Protokollen oft länger als bei Debug-Protokollen.
- **Schützen Sie die Integrität**: Write-Once-Speicher, eingeschränkter Zugriff, separate Konten für Protokolle, Hashing und Signieren von Protokoll-Batches sowie Alarme bei Deaktivierung der Protokollierung.
- **Analysieren** Sie mit Korrelationsregeln, User and Entity Behavior Analytics und Dashboards; prüfen Sie regelmäßig statt erst nach Vorfällen.

Die NIST-Leitlinien zum Log-Management decken die Planung von Protokollquellen, Aufbewahrung, Schutz und Auswertung ab.

### Chain of Custody und Nichtabstreitbarkeit

- **Chain of Custody** (Beweismittelkette) dokumentiert, wer Beweismittel wann, wie und wo gesichert hat, wo sie gespeichert wurden und wer darauf zugegriffen hat, sodass ihre Unversehrtheit nachgewiesen werden kann.
- **Nichtabstreitbarkeit** stellt sicher, dass eine Partei eine Handlung nicht leugnen kann: starke, an Einzelpersonen gebundene Authentifizierung, signierte und mit Zeitstempeln versehene Datensätze sowie geschützte Protokolle machen es schwer zu bestreiten: „Ich habe diese Datei heruntergeladen“.

### Rechenschaftspflicht

Rechenschaftspflicht (Accountability) erfordert individuelle Identitäten (keine gemeinsam genutzten Konten), klare Eigentümerschaft für Systeme und Daten sowie regelmäßige Überprüfung von Protokollen durch eine Person mit Handlungsbefugnis. Protokolle, die niemand prüft, liefern im Nachhinein Beweise, bieten aber keine Abschreckung.

### Protokollierung in SaaS- und Multi-Cloud-Umgebungen

Jeder Anbieter und jeder SaaS-Dienst protokolliert anders: Ereignisnamen, Felder, Auslieferungsverzögerungen und Aufbewahrungsfristen unterscheiden sich, und manche Detailprotokolle setzen eine höhere Abonnementstufe voraus. Erstellen Sie ein Inventar der Protokollquellen je Dienst mit den verfügbaren Ereignissen, der erforderlichen Tarifstufe, der Exportmethode (API, Streaming, Speicherexport), der Verzögerung und der Standardaufbewahrung. Normalisieren Sie Ereignisse im SIEM auf ein gemeinsames Schema, damit eine Abfrage wie „alle Downloads durch Benutzer X“ dienstübergreifend funktioniert. Prüfen Sie nach jedem neuen SaaS-Kauf, ob die benötigten Audit-Ereignisse verfügbar sind und exportiert werden; viele Organisationen stellen erst bei einem Vorfall fest, dass der gekaufte Tarif keine Datei-Downloads aufzeichnet. Planen Sie Kosten für Protokollspeicherung und SIEM-Ingestion als Teil der Dienstkosten ein, da detaillierte Datenzugriffsprotokolle umfangreich sein können.

### Protokolle zielgerichtet prüfen

Legen Sie Prüfroutinen nach Risiko fest: tägliche Prüfung von Alarmen mit hohem Schweregrad, wöchentliche Prüfung privilegierter Zugriffe, monatliche Prüfung von Zugriffen auf Restricted-Datensätze durch Dateneigentümer sowie Prüfung der Aktivitäten ausscheidender Mitarbeitender. Dokumentieren Sie die Prüfungen, da Prüfer nachweisen sehen wollen, dass sie stattfinden.

## So funktioniert es in der Praxis

Das Konzept des Managers:

1. **Quellen**: Datenzugriffsprotokolle aktiviert für Speicher, Datenbanken und das Data Warehouse in Konten mit Restricted-Kundendaten; SaaS-Audit-Protokollierung auf höchster Tarifstufe einschließlich Datei-Ansichts- und Download-Ereignissen; Identitätsanbieter-Protokolle; Endpoint-DLP-Protokolle.
2. **Attribute**: ein Ereignisstandard, der Benutzer, Aktion, Objekt-ID, Klassifizierung, UTC-Zeitstempel, Quell-IP, Geräte-ID und Ergebnis vorschreibt; Anwendungen protokollieren fachliche Aktionen in diesem Format.
3. **Speicherung**: Protokolle fließen in ein zentrales Protokollkonto mit Write-Once-Aufbewahrung von 7 Jahren für Audit-Ereignisse; nur das Sicherheitsteam hat Leserechte; niemand kann vor Ablauf der Frist löschen; Protokoll-Batches werden täglich gehasht und die Hashes signiert.
4. **Analyse**: Korrelationsregeln alarmieren bei Massen-Downloads, Downloads außerhalb der Arbeitszeiten und Zugriffen durch Benutzer mit Kündigungsvermerk aus der Personalabteilung.
5. **Beweismittelhandhabung**: Ein Ermittlungsverfahren exportiert relevante Protokolle samt Hashes, erfasst jeden Bearbeitungsschritt in einem Chain-of-Custody-Formular und legt Exporte in einem eingeschränkten Beweismittel-Bucket ab.

Für den ehemaligen Mitarbeiter weist die Untersuchung 1.240 Downloads von Kundenportfolios an drei Abenden von einem privaten Gerät nach, mit Zeitstempeln, IP-Adressen und einer Anmeldung mit dem MFA-Token des Mitarbeiters; das Beweismittelpaket enthält Hashes und Nachweise der Beweismittelkette.

Ein Eintrag in der Chain of Custody:

```
Beweismittel-ID: INV-2026-031-LOG-02
Beschreibung: SaaS-Download-Ereignisse, Benutzer j.doe, 2026-10-01 bis 2026-10-31 (CSV, 1.240 Zeilen)
Erfasst: 2026-11-18 09:42 UTC durch A. Rossi (Sicherheit), über Admin-Audit-Export
SHA-256: 6f1c...a9e2
Gespeichert: evidence-restricted/INV-2026-031/ (Object Lock, 10 Jahre)
Abgerufen: 2026-11-19 durch externe Rechtsberatung (schreibgeschützter Link, protokolliert)
```

### Datenschutz und Verhältnismäßigkeit

Detaillierte Protokolle über Benutzeraktivitäten sind selbst personenbezogene Daten. Legen Sie die Zwecke der Protokollierung fest (Sicherheit, Compliance, Untersuchung), beschränken Sie den Zugriff auf Protokolle, maskieren Sie nicht benötigte Inhalte, setzen Sie Aufbewahrungsfristen nach Zweck und informieren Sie Mitarbeitende in Richtlinien. So bleibt die Überwachung rechtmäßig und verhältnismäßig, während die Rechenschaftspflicht gewahrt bleibt.

### Praxisbeispiel: Beweismittel handhaben

Eine Administration meldet ein unerwartetes Zugriffsereignis und bittet das Cloudteam, Protokolle zu sichern. Die reagierende Person bestimmt vor der Erfassung den betroffenen Mandanten, Service, Zeitraum und die Protokollquellen. Zeiteinstellungen sind wichtig, weil Identitäts-, Anwendungs- und Anbieterprotokolle unterschiedliche Uhren verwenden können. Originalexporte sind zu sichern, die erfassende Person ist zu dokumentieren und, sofern der genehmigte Prozess dies unterstützt, sind Integritätsprüfwerte zu berechnen. Die Belege werden an einem geschützten Speicherort mit Zugriffsprotokollierung abgelegt. Analysekopien müssen von gesicherten Originalen unterscheidbar sein. Das Team dokumentiert jede Übertragung und den Zugriffsgrund und befolgt anschließend die Aufbewahrungs- und Sperranweisungen. Eine knappe Zeitleiste kann Ereignisse zusammenführen, muss jedoch Verweise auf die zugrunde liegenden Datensätze enthalten, damit eine andere prüfende Person das Ergebnis nachvollziehen kann. Unbeteiligte Kundeninhalte sind nicht zu erfassen, wenn Metadaten oder ein engerer Zeitraum die Frage beantworten. Diese Schritte unterstützen eine zuverlässige Untersuchung und begrenzen zugleich zusätzliche Offenlegung.

:::predict Eine Prüfung zeigt, dass ein Objekt mit einer gemeinsam genutzten Integrationsidentität heruntergeladen wurde. Welche Belege würden die Zuordnung zu einem bestimmten Auftrag stützen?
Das Objekt-Ereignis anhand von Anforderungskennungen und synchronisierten Zeitstempeln mit der Identitätssitzung, dem Aufruf des Auftrags und dem Zeitfenster abgleichen. Originaldatensätze sichern und Lücken dokumentieren. Falls mehrere Aufträge dieselbe Sitzung genutzt haben könnten, die Mehrdeutigkeit angeben und für künftige Ausführungen eindeutige Identitäten zuweisen.
:::

:::warning Häufige Fehler
- **Nur administrative Protokolle.** Lesevorgänge und Downloads bleiben unbemerkt. Aktivieren Sie die Datenzugriffsprotokollierung für sensible Daten.
- **Protokolle ohne Identität oder Quelle.** Ereignisse lassen sich keiner Person zuordnen. Erfassen Sie Benutzer, Gerät und IP.
- **Nicht synchronisierte Uhren.** Zeitachsen werden unzuverlässig. Nutzen Sie synchronisierte Zeit und UTC.
- **Administratoren können Protokolle löschen.** Beweismittel lassen sich vernichten. Nutzen Sie separate Protokollkonten und Write-Once-Aufbewahrung.
- **Keine Nachweise der Beweismittelkette.** Beweismittel werden vor Gericht angefochten. Dokumentieren Sie jeden Handhabungsschritt.
- **Niemand prüft die Protokolle.** Missbrauch bleibt unbemerkt. Alarmieren und prüfen Sie regelmäßig.
:::

:::exam-lens Prüfungsschwerpunkt
- Ereignisquellen und die erforderlichen Attribute (Identität, IP, Geolokalisierung, Zeit, Objekt) definieren.
- Erfassung, Speicherung, Integritätsschutz und Analyse von Protokollen entwerfen.
- Chain of Custody und Nichtabstreitbarkeit für Datenereignisse erklären.
- Rechenschaftspflicht mit Datenschutz und Verhältnismäßigkeit in Einklang bringen.
:::

## Zusammenfassung

- Auditierbarkeit beginnt mit der Wahl der richtigen Ereignisquellen einschließlich Datenzugriffsereignissen.
- Ereignisse müssen beantworten, wer, was, wann, wo und mit welchem Ergebnis gehandelt hat.
- Zentrale, geschützte und ausreichend lange aufbewahrte Protokolle unterstützen Untersuchungen.
- Chain of Custody und Nichtabstreitbarkeit machen Beweismittel glaubwürdig.
- Prüfen Sie Protokolle regelmäßig und halten Sie die Überwachung verhältnismäßig.
