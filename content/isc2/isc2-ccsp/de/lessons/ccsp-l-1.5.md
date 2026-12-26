---
id: ccsp-l-1.5
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-1.5
lang: de
title: 'Cloud-Dienstanbieter bewerten: Kriterien, Zertifizierungen und Nachweise'
summary: 'Wie Sie einen Cloud-Anbieter vor und während eines Vertrags bewerten: Überprüfung anhand von Kriterien wie ISO/IEC 27001, 27017, 27018
  und SOC-Berichten, CSA STAR und Cloud Controls Matrix sowie Produktzertifizierungen wie Common Criteria und FIPS 140.'
origin: ai-draft
sources:
- url: https://www.iso.org/standard/27001
  title: ISO/IEC 27001 Information security management systems
  checked: 2026-11-24
  expect:
  - '27001'
- url: https://www.iso.org/standard/27017
  title: ISO/IEC 27017:2026, Information security controls based on ISO/IEC 27002 for cloud services
  checked: 2026-11-27
  expect:
  - '27017'
- url: https://cloudsecurityalliance.org/star
  title: CSA Security, Trust, Assurance and Risk (STAR)
  checked: 2026-11-24
  expect:
  - star
- url: https://cloudsecurityalliance.org/research/cloud-controls-matrix
  title: CSA Cloud Controls Matrix
  checked: 2026-11-24
  expect:
  - cloud controls matrix
- url: https://csrc.nist.gov/pubs/fips/140-3/final
  title: FIPS 140-3, Security Requirements for Cryptographic Modules
  checked: 2026-11-24
  expect:
  - cryptographic module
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
Ein Pharmaunternehmen plant den Kauf einer SaaS-Plattform für klinische Studiendaten sowie das Hosting von Analysen bei einem Hyperscaler. Der Einkauf hat drei SaaS-Kandidaten in der Auswahl. In der Vertriebspräsentation jedes Anbieters steht „Sicherheit auf Bankenniveau“ und „vollständig konform“. Der Cloud-Sicherheitsmanager muss die Anbieter anhand belastbarer Nachweise bewerten: Welche Zertifizierungen und Berichte gelten, was decken sie ab, was nicht, und wie prüft das Unternehmen auch nach Vertragsunterzeichnung weiter?
:::

## Was Sie wissen müssen

### Überprüfung anhand von Kriterien

Anbieter sollten anhand definierter Kriterien bewertet werden, nicht anhand von Marketingaussagen. Gängige Kriterien und Nachweise:

| Kriterium oder Bericht | Was wird nachgewiesen | Worauf zu achten ist |
|---|---|---|
| ISO/IEC 27001-Zertifizierung | Ein Informationssicherheits-Managementsystem ist durch eine akkreditierte Stelle zertifiziert | Geltungsbereich (Scope): welche Dienste, Standorte und Prozesse abgedeckt sind |
| ISO/IEC 27017 | Leitfaden für cloud-spezifische Sicherheitskontrollen wird angewendet | Wird meist zusammen mit 27001 geprüft |
| ISO/IEC 27018 | Schutz personenbezogener Daten in Public Clouds in der Rolle des Auftragsverarbeiters | Relevant für den Datenschutz |
| SOC 2 Type II-Bericht | Kontrollen wurden über einen Zeitraum hinweg von einem Prüfer getestet | Berichtszeitraum, Ausnahmen (Exceptions), Complementary User Entity Controls |
| SOC 1-Bericht | Kontrollen mit Relevanz für die Finanzberichterstattung | Erforderlich für Abschlussprüfer |
| SOC 3 | Öffentliche Zusammenfassung eines SOC 2 | Geringere Detailtiefe |
| CSA STAR-Register | Selbstauskunft (Level 1) oder Zertifizierung/Testierung durch Dritte (Level 2) gegen die Cloud Controls Matrix | Level und Datum |
| Branchenspezifische Verfahren | Beispielsweise staatliche Cloud-Freigaben, Gesundheits- oder Zahlungsstandards | Anwendbarkeit auf Ihren Anwendungsfall |

Die **Cloud Controls Matrix (CCM)** ist das Cloud-Kontrollframework der CSA mit Zuordnungen zu anderen Standards; der Fragebogen **CAIQ** ermöglicht es Anbietern, darzulegen, wie sie die Matrix erfüllen.

### System- und Produktzertifizierungen

- **Common Criteria (ISO/IEC 15408)** bewertet Produkte gegen Schutzprofile anhand von Evaluation Assurance Levels.
- **FIPS 140** (aktuell FIPS 140-3) validiert kryptografische Module; regulierte Kunden fordern häufig FIPS-validierte Verschlüsselung und HSMs.

Diese zertifizieren ein Produkt oder Modul, nicht jedoch, wie ein Anbieter es betreibt.

### Nachweisberichte richtig lesen

- Prüfen Sie den **Geltungsbereich (Scope)**: Dienste, Regionen und Zeitraum. Ein Zertifikat für ein Rechenzentrum deckt kein anderes ab.
- Lesen Sie **Ausnahmen (Exceptions)** und Stellungnahmen des Managements in SOC-Berichten.
- Beachten Sie **Complementary User Entity Controls (CUECs)**: Kontrollen, die der Kunde selbst umsetzen muss, damit die Kontrollen des Anbieters greifen.
- Prüfen Sie **Subservice-Organisationen** (die eigenen Dienstleister des Anbieters) und ob diese ausgeklammert (carved out) oder einbezogen sind.
- Bestätigen Sie, dass Berichte **aktuell** sind; ein zwei Jahre alter Bericht ist ein schwacher Nachweis.

### Kontinuierliche Bewertung

Die Bewertung endet nicht mit der Unterschrift: Fordern Sie jährlich aktualisierte Berichte an, beobachten Sie die Vorfallshistorie und Statusseiten des Anbieters, prüfen Sie Änderungen bei Unterauftragnehmern, vereinbaren Sie **Prüfungs- oder Auditrechte (Right to Audit)** und bewerten Sie den Anbieter neu, wenn sich Eigentümer, Standorte oder Dienste ändern.

### Nachweise gewichten

Nicht jeder Nachweis wiegt gleich viel. Prüfungen durch unabhängige Dritte mit Tests über einen Zeitraum hinweg (SOC 2 Type II, ISO/IEC 27001-Zertifizierung durch eine akkreditierte Stelle, STAR Level 2) haben mehr Gewicht als Selbstauskünfte und Fragebögen. Aktuelle Nachweise sind besser als alte. Nachweise, die genau die von Ihnen genutzten Dienste und Regionen abdecken, sind besser als allgemeine Aussagen. Wenn Nachweise für eine kritische Kontrolle schwach sind, gleichen Sie dies aus: vertragliche Zusicherungen, eigene Tests soweit zulässig, zusätzliche von Ihnen kontrollierte Verschlüsselung oder eine ausdrückliche Entscheidung zur Risikoakzeptanz.

### Ausstieg und Konzentrationsrisiko

Die Bewertung umfasst auch den Fall, dass der Anbieter ausfällt oder Sie wechseln müssen. Fragen Sie nach Datenexportformaten, Fristen für die Rückgabe von Daten und Löschzertifikaten, nach der finanziellen Stabilität sowie nach der Abhängigkeit von einem einzelnen Anbieter für viele kritische Dienste (Konzentrationsrisiko). Regulierungsbehörden im Finanzsektor verlangen zunehmend Ausstiegsstrategien für kritische ausgelagerte Dienste; planen Sie diese während der Bewertung, nicht erst in einer Krise.

## So funktioniert es in der Praxis

Die Bewertung der drei SaaS-Anbieter durch den Manager:

| Nachweis | Anbieter A | Anbieter B | Anbieter C |
|---|---|---|---|
| ISO/IEC 27001 (Scope umfasst das Produkt) | Ja | Ja, aber Scope schließt das EU-Rechenzentrum aus | Nein |
| ISO/IEC 27018 | Ja | Nein | Nein |
| SOC 2 Type II, letzte 12 Monate | Ja, 2 geringfügige Ausnahmen | Nur Type I | Selbstauskunft |
| CSA STAR | Level 2 | Level 1 | Keiner |
| FIPS 140-validierte Verschlüsselung | Ja | Keine Angabe | Keine Angabe |
| Unterauftragnehmer offengelegt | Ja | Teilweise | Nein |

Anbieter A kommt weiter. Der Manager liest dessen SOC 2-Ausnahmen (zwei verspätete Zugriffsüberprüfungen, behoben), listet die CUECs auf, die das Unternehmen selbst umsetzen muss (SSO-Durchsetzung, Zugriffsüberprüfungen der eigenen Benutzer, Export der Audit-Protokolle), und nimmt sie in das Kontrollset des Unternehmens auf. Für den Hyperscaler nutzt derselbe Prozess das Compliance-Portal des Anbieters: ISO-Zertifikate mit Geltungsbereichen für die gewählten Regionen, SOC 2-Berichte und STAR-Einträge.

Der Vertrag umfasst die jährliche Bereitstellung von Berichten, die Meldung wesentlicher Änderungen und Vorfälle innerhalb vereinbarter Fristen sowie ein Prüfungsrecht.

### Fragebögen und Nachverfolgung

Standardfragebögen (wie der CAIQ) sparen Zeit, aber Antworten müssen verifiziert werden: Fordern Sie Nachweise für die Kontrollen an, die für Ihr Risiko am wichtigsten sind (Verschlüsselung, Zugriff durch Anbieterpersonal, Protokollierung, Vorfallsreaktion, Datenstandort). Dokumentieren Sie offene Fragen und klären Sie sie vor der Unterschrift; ungelöste Punkte werden zu Vertragsklauseln oder zu akzeptierten Risiken mit einem Verantwortlichen.

:::predict Analysten sehen plötzlich deutlich mehr Warnmeldungen mit hohem Schweregrad, aber ein Cloud-Konto sendet keine Prüfereignisse mehr. Was ist die erste betriebliche Sorge?

Behandeln Sie die fehlenden Telemetriedaten als Sichtbarkeitsstörung. Prüfen Sie Erfassungsweg, Kontoumfang, Zeitstempel und Berechtigungen, bevor Sie dem Warntrend vertrauen. Stellen Sie Quelle oder Weiterleitung wieder her, bewahren Sie verfügbare Protokolle auf und vergleichen Sie den betroffenen Zeitraum mit anderen Nachweisen wie Anbieter-Prüfprotokollen und Änderungsanfragen. Solange die Abdeckung unvollständig ist, sind weniger oder mehr Warnmeldungen kein verlässlicher Messwert. Im Bankszenario sollte die Zustandswarnung zur Protokollquelle unabhängig vom Erkennungsmodell ausgelöst werden. Analysten können dann bestätigte Signale untersuchen, die Lücke dokumentieren und entscheiden, ob eine Reaktion menschlich freigegeben werden muss. Der Betriebsbericht muss ein bestätigtes Ereignis von einer Schlussfolgerung unterscheiden, den Zeitraum mit fehlenden Nachweisen angeben und die für die Wiederherstellung der Abdeckung verantwortliche Person nennen. So kann die Einsatzleitung Unsicherheit genau vermitteln und verhindert, dass ein Dashboard als vollständiger Beleg gilt. Der Betriebsbericht muss ein bestätigtes Ereignis von einer Schlussfolgerung unterscheiden, den Zeitraum mit fehlenden Nachweisen angeben und die für die Wiederherstellung der Abdeckung verantwortliche Person nennen. So kann die Einsatzleitung Unsicherheit genau vermitteln und verhindert, dass ein Dashboard als vollständiger Beleg gilt.
:::

:::warning Häufige Fehler
- **„Konform“ ohne Nachweise akzeptieren.** Fordern Sie Zertifikate, Berichte und Geltungsbereiche an.
- **Den Berichts-Scope ignorieren.** Der von Ihnen genutzte Dienst oder die Region kann ausgeschlossen sein.
- **Ausnahmen und CUECs überspringen.** Sie übersehen Schwachstellen und Ihre eigenen Pflichten.
- **Produkt- und Anbieterzertifizierungen verwechseln.** FIPS oder Common Criteria betreffen Produkte, nicht den Betrieb.
- **Einmalige Bewertung.** Anbieter verändern sich. Bewerten Sie jährlich sowie bei Änderungen neu.
- **Keine Prüfung der Unterauftragnehmer.** Daten fließen möglicherweise an Parteien, die Sie nie bewertet haben.

- **Nur den Hauptanbieter bewerten.** Auch die Unterauftragnehmer des Anbieters verarbeiten Ihre Daten. Prüfen Sie die Liste und deren Nachweise.
- **Kein Verantwortlicher für die Anbieterbeziehung.** Berichte treffen ein und niemand liest sie. Benennen Sie eine verantwortliche Person, die die Nachweise jedes Jahr prüft.
:::

:::exam-lens Prüfungsschwerpunkt
- Geeignete Nachweise auswählen: ISO/IEC 27001, 27017, 27018, SOC 1, 2 und 3, CSA STAR und CCM.
- Nachweisberichte im Hinblick auf Scope, Zeitraum, Ausnahmen, CUECs und Subservice-Organisationen lesen.
- Produktzertifizierungen (Common Criteria, FIPS 140) von Anbieter-Testierungen unterscheiden.
- Kontinuierliche Anbieterbewertung und vertragliche Prüfungsrechte planen.
:::

## Zusammenfassung

- Bewerten Sie Anbieter anhand definierter Kriterien mit unabhängigen Nachweisen.
- ISO-Zertifikate belegen ein zertifiziertes ISMS; SOC 2 Type II zeigt Kontrollen im Betrieb über die Zeit.
- CSA STAR und die CCM bieten cloud-spezifische Nachweise.
- Produktzertifizierungen decken Module und Produkte ab, nicht den Betrieb durch den Anbieter.
- Lesen Sie Geltungsbereiche, Ausnahmen und Kundenpflichten und bewerten Sie regelmäßig neu.
- Gewichten Sie Nachweise nach Unabhängigkeit, Aktualität und Geltungsbereich und planen Sie Ausstiegs- sowie Konzentrationsrisiken bei der Bewertung, nicht in einer Krise.
