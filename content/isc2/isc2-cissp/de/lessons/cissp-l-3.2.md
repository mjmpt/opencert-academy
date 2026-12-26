---
id: cissp-l-3.2
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-3.2
lang: de
title: 'Sicherheitsmodelle: Bell-LaPadula, Biba, Clark-Wilson, Brewer-Nash und weitere'
summary: Die formalen Modelle hinter Vertraulichkeits- und Integritätsregeln, verständlich erklärt.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/reference_monitor
  title: Reference monitor (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - reference monitor
- url: https://csrc.nist.gov/glossary/term/trusted_computing_base
  title: Trusted computing base (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - trusted computing base
- url: https://csrc.nist.gov/glossary/term/security_label
  title: Security label (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - label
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
Ein Rüstungsunternehmen entwickelt ein Dokumentenmanagementsystem für ein Programm mit mehreren Geheimhaltungsstufen, und eine Bank baut eine Handelsplattform, auf der Berater keine konkurrierenden Kunden einsehen dürfen. In beiden Projekten verlangt jemand eine formale Begründung dafür, warum die Zugriffsregeln korrekt sind, und nicht nur eine Liste von Berechtigungen. Ein Junior-Ingenieur schlägt vor: „Lassen wir Führungskräfte einfach alles lesen und überallhin schreiben.“ Die Architektin erklärt, dass formale Sicherheitsmodelle dazu dienen, mit präzisen Regeln zu beschreiben, welche Informationsflüsse zulässig sind, und dass jedes Modell eine andere Eigenschaft schützt. Die Aufgabe besteht darin, das passende Modell für die jeweilige Anforderung auszuwählen und zu erkennen, welche Regel diesen Vorschlag stoppen würde.
:::

## Was Sie wissen müssen

### Warum Modelle

Ein Sicherheitsmodell ist eine abstrakte Beschreibung von Regeln, die bei Durchsetzung eine festgelegte Sicherheitseigenschaft gewährleisten. Modelle ermöglichen es Designern, über ein System zu urteilen, ohne jede Codezeile zu prüfen, und sie unterstützen Evaluation und Zertifizierung. Sie sind keine Produkte, sondern leiten das Design von Zugriffskontrolle und Informationsfluss.

### Grundlegende Bausteine

- **Subjekt (Subject)**: eine aktive Entität wie ein Benutzer oder ein Prozess. **Objekt (Object)**: eine passive Ressource wie eine Datei.
- **Reference Monitor**: ein Konzept, das jeden Zugriff von Subjekten auf Objekte vermittelt. Er muss manipulationssicher (tamper-proof), stets aufgerufen (always invoked) und klein genug für eine Verifizierung sein.
- **Security Kernel**: die Hardware, Firmware und Software, die den Reference Monitor implementieren.
- **Trusted Computing Base (TCB)**: alle Komponenten, die für die Durchsetzung der Sicherheitsrichtlinie verantwortlich sind. Eine kleinere TCB lässt sich leichter verifizieren.
- **Security Perimeter**: die Grenze zwischen der TCB und dem übrigen System.
- **State Machine Model**: Das System befindet sich stets in einem sicheren Zustand, und jeder Zustandsübergang hält es sicher. Viele Modelle bauen darauf auf.
- **Lattice Model (Verbandsmodell)**: Sicherheitsstufen bilden eine Halbordnung, und Informationen fließen nur aufwärts, wie bei Klassifizierungsstufen in Kombination mit Kompartimenten.

### Vertraulichkeitsmodelle

**Bell-LaPadula (BLP)** schützt Vertraulichkeit in einer Umgebung mit Mandatory Access Control (MAC).

| Regel | Bedeutung | Merkhilfe |
|---|---|---|
| Simple Security Property | Ein Subjekt darf kein Objekt einer höheren Stufe lesen | No read up |
| Star (*) Security Property | Ein Subjekt darf nicht in eine niedrigere Stufe schreiben | No write down |
| Strong Star Property | Ein Subjekt darf nur auf seiner eigenen Stufe lesen und schreiben | Gleiche Stufe für beides |
| Discretionary Security Property | Zugriff respektiert zusätzlich eine Zugriffsmatrix | Need to know |

BLP verhindert, dass ein Benutzer mit Geheimhaltungsfreigabe geheime Inhalte in eine Datei niedrigerer Stufe kopiert. Über Integrität sagt es nichts aus.

### Integritätsmodelle

**Biba** kehrt die Richtung um, um Integrität zu schützen.

| Regel | Bedeutung |
|---|---|
| Simple Integrity Axiom | No read down: keine weniger vertrauenswürdigen Daten lesen |
| Star Integrity Axiom | No write up: keine stärker vertrauenswürdigen Daten verunreinigen |
| Invocation Property | Ein Subjekt darf keine Subjekte höherer Integrität aufrufen |

**Clark-Wilson** zielt auf kommerzielle Integrität ab. Es nutzt:

- **Constrained Data Items (CDIs)**: Daten unter Integritätskontrolle.
- **Unconstrained Data Items (UDIs)**: noch nicht validierte Eingaben.
- **Transformation Procedures (TPs)**: die einzigen Programme, die CDIs ändern dürfen.
- **Integrity Verification Procedures (IVPs)**: prüfen die Konsistenz von CDIs.
- **Access Triples**: Benutzer, TP und CDI, sodass Benutzer Daten nur über freigegebene Programme erreichen.

Es erzwingt wohlgeformte Transaktionen (well-formed transactions) und Funktionstrennung (Separation of Duties). Einfach gesagt: Niemand bearbeitet die Bücher direkt, sondern nutzt freigegebene Prozeduren, und verschiedene Personen führen Teile eines Prozesses aus.

### Interessenkonflikt- und weitere Modelle

| Modell | Zweck | Grundidee |
|---|---|---|
| Brewer-Nash (Chinese Wall) | Interessenkonflikte verhindern | Der Zugriff hängt davon ab, worauf das Subjekt bereits zugegriffen hat; der Zugriff auf Daten eines Kunden blockiert den Zugriff auf einen Wettbewerber |
| Graham-Denning | Sicheres Erstellen und Löschen von Subjekten und Objekten | Acht primitive Rechte für deren Verwaltung |
| Harrison-Ruzzo-Ullman (HRU) | Untersuchung, wie sich Rechte ändern | Zeigt, dass die Entscheidung über Sicherheit im Allgemeinen schwierig ist |
| Take-Grant | Rechteübertragung über einen Graphen | Modelliert das Nehmen und Gewähren von Rechten zwischen Knoten |
| Non-Interference | Aktionen auf hoher Ebene dürfen nicht beeinflussen, was Benutzer auf niedriger Ebene sehen | Verhindert grundsätzlich verdeckte Kanäle |
| Information Flow Model | Steuert Flüsse über Labels | Grundlage von BLP und Biba |
| Access Matrix | Zeilen sind Subjekte, Spalten sind Objekte, Zellen enthalten Rechte | Implementiert als ACLs (Spalten) oder Capability Lists (Zeilen) |
| Lipner | Kombiniert BLP und Biba für kommerzielle Anforderungen | Integritäts- und Vertraulichkeitsstufen gemeinsam |

### Zugriffskontrollmodelle in der Praxis

| Modell | Wer entscheidet | Eingesetzt in |
|---|---|---|
| Discretionary (DAC) | Eigentümer des Objekts | Gängigen Betriebssystemen und Dateifreigaben |
| Mandatory (MAC) | Systemrichtlinie mit Labels | Behörden- und Hochsicherheitssystemen |
| Role-based (RBAC) | Rollen verknüpft mit Arbeitsfunktionen | Unternehmensanwendungen |
| Attribute-based (ABAC) | Richtlinie über Attribute von Benutzer, Ressource und Umgebung | Cloud, feingranularer Zugriff |
| Rule-based | Feste Regeln, zum Beispiel Firewall-Regeln | Netzwerkgeräten |

### Evaluationskonzepte

Systeme, die beanspruchen, ein Modell durchzusetzen, können evaluiert werden. Assurance-Stufen beschreiben, wie viel Vertrauen darin besteht, dass das Modell korrekt implementiert ist. Dies wird in der nächsten Lektion behandelt.

### Verdeckte Kanäle (Covert Channels)

Ein verdeckter Kanal überträgt Informationen auf einem vom Designer nicht vorgesehenen Weg. Speicherkanäle (Storage Channels) nutzen gemeinsame Ressourcen wie Dateiattribute. Zeitkanäle (Timing Channels) nutzen messbare Zeitunterschiede. Modelle mit Non-Interference zielen darauf ab, diese zu reduzieren.

## So funktioniert es in der Praxis

### Passendes Modell für den Bedarf wählen

| Anforderung | Modell | Begründung |
|---|---|---|
| Verhindern, dass geheime Pläne zu Benutzern niedrigerer Freigabe gelangen | Bell-LaPadula | Verhindert Read up und Write down |
| Sicherstellen, dass Daten geringer Vertrauenswürdigkeit kein kritisches Steuerungssystem korrumpieren | Biba | Verhindert Write up und Read down |
| Bankmitarbeiter können Kontenbücher nur über freigegebene Transaktionen mit Doppelkontrolle ändern | Clark-Wilson | Wohlgeformte Transaktionen und Separation of Duties |
| Berater dürfen keine zwei konkurrierenden Kunden beraten | Brewer-Nash | Dynamische Regeln für Interessenkonflikte |
| Nachweisen, dass ein Prozess hoher Sicherheit keine Informationen an einen niedrigen abfließen lässt | Non-Interference | Isolation des Informationsflusses |

### Prüfung des Vorschlags des Junior-Ingenieurs

„Führungskräfte lesen alles und schreiben überallhin“ verstößt gleich zweifach gegen BLP. Ein Benutzer mit Secret-Freigabe, der Top-Secret liest, begeht einen Read-up-Verstoß, wenn ihm die Freigabe fehlt. Ein Benutzer, der überallhin schreiben darf, kann geheime Daten in einen öffentlichen Ordner kopieren, ein Write-down-Verstoß. Im Sinne von Biba können weitreichende Schreibrechte vertrauenswürdige Daten zerstören. Die Lösung besteht darin, Labels zu definieren und Regeln über Systemrichtlinien durchzusetzen, nicht über Vertrauen.

### Ein kleines BLP-Beispiel

```
Subjekte:   Alice (Secret), Bob (Confidential)
Objekte:    plan.doc (Secret), memo.txt (Confidential), notice.txt (Public)

Alice liest plan.doc        erlaubt    (gleiche Stufe)
Alice liest memo.txt        erlaubt    (Read down)
Alice schreibt notice.txt   verweigert (Write down, Star Property)
Bob liest plan.doc          verweigert (Read up, Simple Security)
Bob schreibt plan.doc       erlaubt im Basis-BLP (Write up), kann aber durch
                            Integritätsanforderungen eingeschränkt sein
```

Die letzte Zeile zeigt, warum Vertraulichkeitsmodelle allein für die Integrität nicht ausreichen und warum Entwürfe mehrere Modelle kombinieren.

### Ablauf bei Brewer-Nash

Ein Berater öffnet zuerst Kunde A (eine Bank). Das System vermerkt, dass er auf Bank A zugegriffen hat. Eine spätere Anfrage für Kunde B, einen direkten Wettbewerber, wird abgelehnt, da dies einen Interessenkonflikt erzeugen würde. Eine Anfrage für einen branchenfremden Einzelhändler wird erlaubt.

:::predict Nachweis: Eine Registraturkraft kann vertrauliche Dateien außerhalb ihrer zugewiesenen Abteilung einsehen. Eine Führungskraft benötigt vorübergehend Zugriff auf einen einzelnen Fall. Welche Richtlinien- und Durchsetzungsprüfungen sollten erfolgen?
Der Registraturkraft den Zugriff außerhalb ihrer zugewiesenen Abteilung entziehen und die vorübergehende Freigabe für die Führungskraft auf den benannten Fall, Zweck und Zeitraum beschränken. Zulässige und abgelehnte Anfragen prüfen, Ablauf oder Widerruf bestätigen und die tatsächlich wirksamen Berechtigungen nach der Änderung einsehen. Ein Ticket allein belegt nicht, dass die Zugriffsgrenze durchgesetzt wird.
:::

### Durchgearbeitetes Beispiel: Die Entscheidung anwenden

Mit der Zugriffsrichtlinie der Organisation und dem passenden Modell beginnen und dann die tatsächlich getroffene Zugriffsentscheidung prüfen. Der weitreichende Zugriff der Registraturkraft deutet darauf hin, dass Berechtigungen möglicherweise nicht dem Arbeitsbedarf entsprechen. Für die vorübergehende Anfrage der Führungskraft müssen Fall, Zweck, Dauer und zuständige Genehmigung feststehen. Bei rollenbasierter Zugriffskontrolle sollte die zugewiesene Rolle nur die üblichen Aufgaben erlauben. Eine Prüfung anhand von Attributen oder Beziehungen kann den Zugriff auf einen Datensatz zusätzlich auf die Abteilung oder den benannten Fall der Führungskraft begrenzen. Ein Referenzmonitor sollte jede Anfrage vermitteln, aktuelle Identitäts- und Ressourcenattribute verwenden und ein Prüfereignis erzeugen. Der Test sollte zulässige und abgelehnte Fälle abdecken: Die Führungskraft kann den genehmigten Fall während des Zeitfensters öffnen, nicht jedoch andere Fälle, und verliert die vorübergehende Berechtigung nach Ablauf. Eine Sicherheitsadministration sollte die tatsächlich wirksame Berechtigung nach der Änderung prüfen, statt sich nur auf ein Ticket zu verlassen, das die Erledigung meldet. Zwischenspeichert die Anwendung Zugriffsentscheidungen, ist zu testen, wie schnell ein Widerruf wirksam wird. Anfrage, Genehmiger, Umfang, Anfangs- und Endzeit sowie Prüfergebnis dokumentieren. So werden Richtlinie, Umsetzung und Nachweise verknüpft, ohne eine dauerhaft geltende Ausnahme zu erteilen.

:::warning Häufige Fehler
- **Richtungen von BLP und Biba verwechseln.** BLP schützt Geheimhaltung (no read up, no write down). Biba schützt Integrität (no read down, no write up).
- **Modelle für Produkte halten.** Sie sind Regelwerke zur Anleitung von Design und Evaluation.
- **DAC einsetzen, wo verbindliche Regeln nötig sind.** Eigentümer können Daten teilen und abfließen lassen.
- **Verdeckte Kanäle vergessen.** Formale Modelle beseitigen nicht alle davon.
- **Annehmen, ein Modell decke alles ab.** Reale Systeme kombinieren mehrere Modelle.
- **Reference Monitor und Security Kernel verwechseln.** Der Kernel implementiert den Monitor.
:::

:::exam-lens Prüfungsschwerpunkt
- Nennen Sie die Regeln von Bell-LaPadula, Biba und Clark-Wilson und ordnen Sie jedes Modell seiner Schutzeigenschaft zu.
- Erkennen Sie Brewer-Nash für Interessenkonflikte sowie Graham-Denning oder Take-Grant für Rechteverwaltung.
- Beschreiben Sie Reference Monitor, Security Kernel und TCB.
- Unterscheiden Sie DAC, MAC, RBAC und ABAC.
- Identifizieren Sie Verstöße gegen ein Modell in einem kurzen Szenario.
:::

## Zusammenfassung

- Sicherheitsmodelle formulieren Regeln zur Durchsetzung von Vertraulichkeit, Integrität oder Konfliktkontrolle.
- BLP: kein Lesen nach oben (no read up), kein Schreiben nach unten (no write down). Biba: kein Lesen nach unten (no read down), kein Schreiben nach oben (no write up).
- Clark-Wilson erzwingt wohlgeformte Transaktionen und Separation of Duties über CDIs, TPs und IVPs.
- Brewer-Nash regelt Interessenkonflikte dynamisch.
- Der Reference Monitor vermittelt jeden Zugriff, und die TCB setzt die Richtlinie durch.
- Reale Systeme kombinieren Modelle und müssen dennoch mit verdeckten Kanälen umgehen.
