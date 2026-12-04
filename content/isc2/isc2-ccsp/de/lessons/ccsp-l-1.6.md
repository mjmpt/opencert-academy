---
id: ccsp-l-1.6
exam: isc2-ccsp
lang: de
title: "KI und maschinelles Lernen in der Cloud-Sicherheit"
summary: "Wie KI und ML in der Cloud-Sicherheit eingesetzt werden: Bedrohungserkennung und -analyse, Validierung von Datenquellen, SOAR-Automatisierung, ethische Bedenken und neue regulatorische Anforderungen, mit dem NIST AI Risk Management Framework als Referenz."
---

## Szenario

Das Security Operations Center einer Privatkundenbank erhält täglich 40.000 Alarme aus seinen Cloud-Umgebungen. Der Anbieter seiner neuen Cloud-Sicherheitsplattform verspricht „KI, die jeden Angriff automatisch erkennt“. Der CISO ist interessiert, aber vorsichtig: Wie zuverlässig ist die KI, aus welchen Daten lernt sie, darf sie eigenständig Maßnahmen ergreifen und was erwarten Regulierungsbehörden beim Einsatz von KI in Sicherheitsentscheidungen? Der Cloud-Sicherheitsmanager muss empfehlen, wie KI verantwortungsvoll im Sicherheitsbetrieb eingeführt werden kann.

## Was Sie wissen müssen

### KI und ML für Bedrohungserkennung und -analyse

Maschinelles Lernen unterstützt Sicherheitsteams durch:

- **Anomalieerkennung**: Erlernen des normalen Verhaltens (Anmeldungen, API-Aufrufe, Datenzugriffe) und Melden von Abweichungen, etwa wenn ein Benutzer deutlich mehr Daten herunterlädt als üblich.
- **Klassifizierung**: Bewertung von Alarmen oder Dateien als wahrscheinlich bösartig oder unbedenklich.
- **Korrelation und Zusammenfassung**: Gruppierung zusammengehöriger Alarme zu Vorfällen und Erstellung lesbarer Zusammenfassungen.
- **Assistenten für natürliche Sprache**: Unterstützung von Analysten beim Schreiben von Abfragen, Erklären von Protokollen und Entwerfen von Berichten.

ML reduziert Rauschen und beschleunigt die Analyse, erzeugt jedoch **False Positives** und **False Negatives**, benötigt gute Daten und kann von Angreifern getäuscht werden, die seine Funktionsweise kennen (Adversarial Behavior).

### Validierung und Überprüfung von Datenquellen

KI ist nur so gut wie ihre Eingaben. Prüfen Sie, ob Protokollquellen vollständig, zeitnah und genau sind; stellen Sie sicher, dass Trainingsdaten die Umgebung abbilden; schützen Sie Datenpipelines vor Manipulation (ein Angreifer, der gefälschte Ereignisse einschleust, kann die Erkennung vergiften); und überprüfen Sie Ausgaben regelmäßig anhand verifizierter Referenzdaten (Ground Truth). Für das Training verwendete Daten müssen zudem Datenschutz- und Aufbewahrungsregeln einhalten.

### SOAR

**Security Orchestration, Automation and Response (SOAR)**-Tools führen Playbooks aus: Alarme mit Kontext anreichern, Tickets eröffnen, eine VM isolieren, ein Konto deaktivieren, eine IP-Adresse sperren. In Kombination mit KI kann SOAR schneller sichten und handeln. Gestalten Sie Automatisierung mit **Human-in-the-Loop**-Kontrollen für folgenreiche Aktionen, klarer Rücksetzbarkeit (Rollback), Protokollierung jeder automatisierten Aktion sowie Tests der Playbooks.

### Ethische Bedenken

KI in der Sicherheit wirft ethische Fragen auf: **Verzerrungen (Bias)** (etwa wenn bestimmte Benutzergruppen häufiger markiert werden), **Transparenz** (können Analysten erklären, warum die KI etwas markiert hat), **Datenschutz** (Überwachung des Mitarbeiterverhaltens), **Rechenschaftspflicht** (wer für eine automatisierte Fehlentscheidung verantwortlich ist) und **Verhältnismäßigkeit** (rechtfertigt das Risiko die Überwachung).

### Regulatorische Anforderungen

KI-Vorschriften und Leitlinien entstehen weltweit; Beispiele sind die risikobasierten Pflichten des EU AI Act sowie branchenspezifische Leitlinien von Finanz- und Datenschutzaufsichtsbehörden. Gängige Erwartungen sind: Risikobewertung von KI-Systemen, Dokumentation, menschliche Aufsicht, Data Governance, Transparenz gegenüber betroffenen Personen sowie die Sicherheit der KI-Systeme selbst. Das **NIST AI Risk Management Framework** gliedert KI-Risikoarbeit in die Funktionen **Govern, Map, Measure und Manage** und dient als weit verbreitete Referenz.

### Absicherung der KI-Systeme selbst

KI-Anwendungen in der Cloud bringen neue Risiken mit sich, die in den **OWASP Top 10 for LLM Applications** aufgeführt sind, etwa Prompt Injection, Offenlegung sensibler Informationen, Schwachstellen in der Lieferkette, Daten- und Modellvergiftung sowie übermäßige Handlungsbefugnisse (Excessive Agency). Fachkräfte für Cloud-Sicherheit müssen diese Systeme sowohl absichern als auch KI für die Sicherheit nutzen.

### Einordnung von KI im Sicherheitsprogramm

Betrachten Sie KI-Fähigkeiten als Werkzeuge innerhalb des bestehenden Sicherheitsprogramms, nicht als separates Programm. Ordnen Sie jeden KI-Einsatz einem Prozess zu (Erkennung, Triage, Untersuchung, Reaktion, Berichterstattung), legen Sie fest, wer verantwortlich ist, wie die Qualität gemessen wird und wie das System sicher ausfällt. Behalten Sie die klassischen Kontrollen bei: Protokollierung, Least Privilege, Change Management für Playbooks und Vorfallsnachbesprechung. Ein KI-Tool, das die Triage beschleunigt, seine Ausgaben aber nicht erklären kann, ist für Alarme mit geringem Risiko unter Umständen akzeptabel, während bei risikoreichen Entscheidungen weiterhin menschliche Analysten das letzte Wort behalten. Überprüfen Sie diese Entscheidung, wenn Tools reifen und Regulierungsbehörden genauere Vorgaben veröffentlichen.

### Überlegungen zu gegnerischem Verhalten

Angreifer passen sich an die Erkennung an. Sie agieren unter Umständen langsam, um innerhalb gelernter Baselines zu bleiben, ahmen normales Administratorenverhalten nach oder versuchen, Telemetriedaten zu vergiften. Kombinieren Sie KI-Erkennung daher mit regelbasierter Erkennung bekannter Angriffstechniken, Täuschung (Honey Tokens) und menschlichem Threat Hunting.

## So funktioniert es in der Praxis

Die Empfehlung des Managers für die Bank:

1. **Pilotbetrieb** der KI-Erkennungsfunktionen im Beratungsmodus für 60 Tage: Die KI bewertet und gruppiert Alarme, Analysten entscheiden weiterhin selbst. Gemessen werden Präzision (Anteil der von der KI gemeldeten Vorfälle, die echt sind) und Trefferquote (Recall) bei bekannten Vorfällen.
2. **Datenvalidierung**: Inventarisierung der Protokollquellen je Cloud-Konto, Alarmierung bei Ausfall einer Quelle sowie Schutz der Protokoll-Pipeline durch reinen Schreibzugriff für Quellen und Integritätsprüfungen.
3. **SOAR-Playbooks**: automatische Anreicherung und Ticketerstellung für alle Alarme; automatische Isolierung nur bei Malware-Funden mit hoher Sicherheit auf Nicht-Produktions-VMs; menschliche Genehmigung für die Isolierung in der Produktion und die Deaktivierung von Konten.
4. **Governance**: ein Eintrag im KI-Nutzungsregister für das SOC-Tool, eine Risikobewertung nach den Funktionen des NIST AI RMF, eine Datenschutz-Folgenabschätzung für die Verhaltensanalyse von Mitarbeitenden sowie eine vierteljährliche Überprüfung von False Positives nach Benutzergruppen zur Erkennung von Bias.
5. **Absicherung der KI**: Der Analysten-Assistent hat nur Lesezugriff auf Protokolle, seine Prompts und Ausgaben werden protokolliert, und an das Modell gesendete Daten schließen personenbezogene Kundendaten aus.

Nach dem Pilotbetrieb bearbeiten Analysten 35 Prozent weniger doppelte Alarme, und zwei Playbooks wechseln nach dokumentierter Freigabe in den automatischen Modus.

### Leistungsmessung von KI

Verfolgen Sie die Kennzahlen, auf die es ankommt: Präzision und Recall bei gekennzeichneten Vorfällen, mittlere Triage-Zeit vorher und nachher, Anzahl automatisierter Aktionen, die von Analysten rückgängig gemacht wurden, sowie Feedback der Analysten zu Zusammenfassungen. Besprechen Sie diese monatlich mit dem Anbieter und behalten Sie sich das Recht vor, Funktionen abzuschalten.

## Häufige Fehler

- **KI-Ausgaben blind vertrauen.** Modelle machen Fehler. Behalten Sie bei folgenreichen Entscheidungen Menschen im Loop.
- **Ungeprüfte Datenquellen.** Fehlende oder vergiftete Protokolle führen zu falschen Erkennungen. Überwachen Sie Zustand und Integrität der Quellen.
- **Automatisierung ohne Rollback.** Eine falsche automatische Sperre kann einen Ausfall verursachen. Gestalten Sie Playbooks umkehrbar.
- **Datenschutz bei Verhaltensanalysen ignorieren.** Mitarbeiterüberwachung erfordert Rechtsgrundlage und Verhältnismäßigkeit.
- **Keine Dokumentation des KI-Einsatzes.** Regulierungsbehörden und Auditoren fragen danach. Führen Sie ein Register und eine Risikobewertung.
- **Absicherung der KI-Tools vergessen.** Assistenten mit weitreichendem Zugriff werden zu einem neuen Angriffsweg.

- **Modelle ohne Erlaubnis auf Daten trainieren.** Die Nutzung von Kunden- oder Mitarbeiterdaten für das KI-Training kann gegen Datenschutzregeln verstoßen. Prüfen Sie Zweck und Rechtsgrundlage.

## Prüfungsschwerpunkt

- Erklären, wie KI und ML die Bedrohungserkennung und -analyse in der Cloud unterstützen und wo ihre Grenzen liegen.
- Datenquellen, die von KI genutzt werden, validieren und verifizieren.
- SOAR mit angemessener menschlicher Aufsicht einsetzen.
- Ethische Bedenken und regulatorische Erwartungen an KI benennen, einschließlich des NIST AI RMF.

## Zusammenfassung

- KI hilft beim Erkennen, Korrelieren und Zusammenfassen von Bedrohungen, produziert aber Fehler.
- Verlässliche, geschützte Datenquellen sind eine Grundvoraussetzung.
- SOAR automatisiert Reaktionen; behalten Sie bei folgenreichen Aktionen die Kontrolle beim Menschen.
- Adressieren Sie Bias, Transparenz, Datenschutz und Rechenschaftspflicht.
- Steuern Sie den KI-Einsatz über Risikorahmenwerke und sichern Sie KI-Systeme selbst ab.
- Betrachten Sie KI-Werkzeuge als Teil des bestehenden Sicherheitsprogramms, gemessen, verantwortet und sicher im Fehlerfall.
