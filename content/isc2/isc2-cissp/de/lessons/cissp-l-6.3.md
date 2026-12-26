---
id: cissp-l-6.3
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-6.3
lang: de
title: Sicherheitsprozessdaten erfassen
summary: 'Welche technischen und administrativen Daten zeigen, ob Sicherheitsprozesse funktionieren: Kontoverwaltung, Managementprüfungen und
  -freigaben, KPIs und KRIs, Backup-Verifizierung, Schulung und Awareness sowie Daten zu Disaster Recovery und Business Continuity.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/55/v1/final
  title: SP 800-55 Vol. 1, Measurement Guide for Information Security (NIST)
  checked: 2026-11-25
  expect:
  - measurement
- url: https://csrc.nist.gov/glossary/term/key_risk_indicator
  title: Key risk indicator (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - risk indicator
- url: https://csrc.nist.gov/pubs/sp/800/137/final
  title: SP 800-137, Information Security Continuous Monitoring (NIST)
  checked: 2026-11-25
  expect:
  - continuous monitoring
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
Ein neuer CISO bei einem Logistikkonzern übernimmt einen monatlichen Sicherheitsbericht mit 40 Seiten. Darin stehen die Anzahl blockierter E-Mails, die Anzahl der Firewall-Regeln und die Anzahl der Antivirus-Updates. Der Vorsitzende des Prüfungsausschusses stellt drei Fragen, die der Bericht nicht beantworten kann: "Werden ausscheidende Mitarbeitende rechtzeitig entfernt? Könnten wir unsere Systeme wiederherstellen, wenn heute Nacht Ransomware zuschlagen würde? Fallen Mitarbeitende seltener auf Phishing herein als im Vorjahr?" Der CISO beschließt, das Berichtswesen rund um **Prozessdaten** der Sicherheit neu aufzubauen: Nachweise dafür, dass Kontrollen funktionieren, die planmäßig erhoben und in Kennzahlen umgewandelt werden, auf deren Basis Führungskräfte handeln können.
:::

## Was Sie wissen müssen

### Warum Prozessdaten

Technische Tests zeigen Schwachstellen zu einem bestimmten Zeitpunkt. Prozessdaten zeigen, ob die Routinen laufen, die eine Organisation sicher halten: Konten werden überprüft, Backups werden getestet, Personen werden geschult, Pläne werden geübt. NIST SP 800-55 beschreibt, wie Sicherheitskennzahlen aufgebaut werden, und NIST SP 800-137 beschreibt **Information Security Continuous Monitoring** (kontinuierliche Überwachung der Informationssicherheit), wodurch diese Daten fortlaufend fließen, statt nur einmal pro Jahr erhoben zu werden.

### Messgrößen, Metriken und Indikatoren

- Eine **Messgröße (Measure)** ist ein Rohwert: 37 Austritte im letzten Monat; 35 innerhalb eines Tages deaktiviert.
- Eine **Metrik (Metric)** verbindet Messgrößen zu einer aussagekräftigen Größe: 95 Prozent der Austritte innerhalb eines Tages deaktiviert.
- Ein **Key Performance Indicator (KPI)** verfolgt, wie gut ein Prozess im Vergleich zu einem Zielwert abschneidet.
- Ein **Key Risk Indicator (KRI)** signalisiert, dass das Risiko steigt, idealerweise bevor ein Schaden eintritt, etwa eine wachsende Zahl kritischer Schwachstellen nach Ablauf ihrer Behebungsfrist.

Gute Indikatoren sind an Ziele geknüpft, haben einen Zielwert oder Schwellenwert, haben einen Verantwortlichen, werden jedes Mal auf die gleiche Weise erhoben und führen zu Entscheidungen.

### Daten zur Kontoverwaltung

Zu erhebende Daten: Zeit vom Austritt bis zur Kontodeaktivierung, Anzahl verwaister Konten, Ergebnisse von Zugriffsüberprüfungen (wie viele Berechtigungen entzogen wurden), Anzahl privilegierter Konten und deren Entwicklung sowie Dienstkonten ohne Verantwortlichen. Diese Daten zeigen, ob Identitätsprozesse funktionieren.

### Managementprüfung und -freigabe

Viele Kontrollen hängen davon ab, dass eine Person etwas freigibt: Änderungsanträge, Zugriffsanfragen, Ausnahmen, Risikoakzeptanzen. Prozessdaten zeigen, ob Freigaben vor der Maßnahme und durch die richtige Person erfolgen und ob Managementprüfungen (wie vierteljährliche Sicherheitsprüfungen oder Richtlinienprüfungen) stattgefunden und zu Entscheidungen geführt haben.

### Daten zur Backup-Verifizierung

Ein Backup, das noch nie wiederhergestellt wurde, ist eine Hoffnung, keine Kontrolle. Erheben Sie: Erfolgsquoten von Backup-Jobs, Datum und Ergebnis der letzten **Testwiederherstellung (Test Restore)** für jedes kritische System, erreichte Wiederherstellungszeiten im Vergleich zum Recovery Time Objective (RTO) sowie die Frage, ob Offline- oder unveränderliche (immutable) Kopien existieren und getestet werden.

### Daten zu Schulung und Awareness

Erheben Sie Abschlussquoten für Pflichtschulungen nach Abteilung, Ergebnisse von Phishing-Simulationen (Klickrate und noch nützlicher: Melderate), Zeit bis zur Meldung verdächtiger Nachrichten sowie rollenbasierte Schulungen für Administratoren und Entwickler. Die Abschlussquote allein zeigt Teilnahme, nicht Verhalten; kombinieren Sie sie daher mit Verhaltensindikatoren.

### Daten zu Disaster Recovery und Business Continuity

Erheben Sie: Daten und Ergebnisse von DR-Tests und BC-Übungen, erreichte Wiederherstellungszeiten im Vergleich zu den Recovery Time Objectives (RTO), Datenverlust im Vergleich zu den Recovery Point Objectives (RPO), Anzahl offener Maßnahmen aus Übungen und wie aktuell jeder Plan ist (Datum der letzten Prüfung, verifizierte Kontakte).

### Technische versus administrative Daten

| Datentyp | Beispiele | Typische Quelle |
|---|---|---|
| Technisch | Patch-Latenz, Alter von Schwachstellen, Backup-Job-Ergebnisse, Protokollabdeckung | Werkzeuge: Scanner, Backup-Software, SIEM |
| Administrativ | Schulungsabschlüsse, Prüfungsfreigaben, Ausnahmegenehmigungen, Übungsberichte | Workflow-Systeme, HR, GRC-Tools, Sitzungsprotokolle |

Beides ist erforderlich: Werkzeuge zeigen, was die Systeme tun, Aufzeichnungen zeigen, was Menschen tun.

### Datenqualität und -integrität

Indikatoren sind nur so gut wie die dahinterliegenden Daten. Prozessdaten sollten nach Möglichkeit aus führenden Quellsystemen (Systems of Record) stammen und nicht aus Tabellenkalkulationen, die Personen vor einer Besprechung von Hand ausfüllen. Jeder Indikator benötigt eine schriftliche Definition: was gezählt wird, aus welcher Quelle, über welchen Zeitraum und mit welchen Ausschlüssen. Ändert sich die Definition, vermerken Sie dies im Bericht, damit ein plötzlicher Sprung nicht mit einer echten Veränderung verwechselt wird. Schützen Sie die Daten ebenfalls: Protokolle und Aufzeichnungen, die als Nachweise dienen, sollten dort gespeichert werden, wo die gemessenen Personen sie nicht bearbeiten können.

### Von Daten zu Entscheidungen

Jeder Indikator sollte die Frage "Na und?" beantworten. Verfehlt ein Indikator sein Ziel, nennt der Bericht die Ursache, die Maßnahme und den Verantwortlichen. Bleibt ein Indikator über lange Zeit grün, prüfen Sie, ob das Ziel angehoben oder durch einen aussagekräftigeren Indikator ersetzt werden sollte. Eine kurze Liste von Indikatoren, die Entscheidungen steuern, ist wertvoller als eine lange Liste, die nur Seiten füllt.

### Kontinuierliche Überwachung in der Praxis

NIST beschreibt Continuous Monitoring als das Aufrechterhalten eines fortlaufenden Überblicks über Sicherheit, Schwachstellen und Bedrohungen zur Unterstützung von Risikoentscheidungen. In der Praxis bedeutet dies, die Erhebung nach Möglichkeit zu automatisieren, für jede Messgröße eine Frequenz danach festzulegen, wie schnell sie sich ändern kann, und die Ergebnisse in festen Sitzungen zu prüfen, in denen jemand die Befugnis zum Handeln hat.

## So funktioniert es in der Praxis

### Das neue Dashboard des Prüfungsausschusses

```text
Indikator                                         Typ   Zielwert    Dieses Quartal Trend
Austritte binnen 1 Arbeitstag deaktiviert        KPI   >= 98%      91%            steigend
Verwaiste Konten bei monatlichem Abgleich         KRI   0           6              fallend
Kritische Schwachstellen über 15-Tage-Frist       KRI   <= 5        12             steigend (schlecht)
Kritische Systeme mit erfolgreicher               KPI   100%        80%            unverändert
  Testwiederherstellung in letzten 90 Tagen
Schlechteste Wiederherstellungszeit vs. RTO (4 h) KPI   <= 4 h      7 h            n/a
Melderate bei Phishing-Simulationen               KPI   >= 60%      48%            steigend
Abschlussquote Pflichtschulungen                  KPI   >= 95%      97%            unverändert
Offene DR-Übungsmaßnahmen älter als 60 Tage       KRI   0           3              fallend
```

Jeder rote Eintrag hat einen Verantwortlichen und ein Datum. Der 40-seitige Bericht wird auf diese eine Seite plus kurze Anhänge reduziert.

### Wie die Daten erhoben werden

- Die Identitätsplattform exportiert jeden Monat automatisch Austritts- und Abgleichsdaten.
- Das Schwachstellenmanagement-Tool berechnet täglich das Alter über dem Zielwert.
- Das Backup-Team führt geplante Testwiederherstellungen durch und protokolliert Ergebnis und Dauer.
- Die Awareness-Plattform liefert Schulungs- und Phishing-Daten.
- Der DR-Koordinator erfasst Übungsergebnisse und Maßnahmen im GRC-Tool.

### Eine Dashboard-Zeile in eine Entscheidung umwandeln

Der Identitätsexport führt für das Quartal 44 ausgeschiedene Beschäftigte auf. Laut Kontenplattform wurden 39 innerhalb eines Arbeitstags deaktiviert, fünf weitere erst später. Bevor die Analystin einen Prozentwert meldet, bestätigt sie, dass beide Systeme dasselbe Austrittsdatum verwenden, Dienstkonten einheitlich ausgeschlossen sind und der Bericht dasselbe Quartal abdeckt. Das Ergebnis lautet: 39 von 44 innerhalb des Zielzeitraums, also etwa 89 Prozent. Dieser Wert liegt unter dem angegebenen Ziel von 98 Prozent. Deshalb prüft die verantwortliche Person die fünf verspäteten Fälle auf eine gemeinsame Ursache. Bei drei Tickets fehlte nach der HR-Meldung noch die Genehmigung einer Führungskraft, zwei enthielten veraltete Identitätsdaten. Das Dashboard sollte die Zielverfehlung und eine Korrekturmaßnahme mit verantwortlicher Person und Fälligkeit zeigen. Es sollte den Ablauf nicht als erfolgreich kennzeichnen, nur weil die meisten Konten rechtzeitig bearbeitet wurden. Im nächsten Quartal kann der Ausschuss anhand derselben Definition und Quellsysteme erkennen, ob sich das Ergebnis durch die Anpassung des Genehmigungswegs und die Datenkorrektur verändert hat.

:::predict Der vierteljährliche Identitätsexport zeigt, dass 39 von 44 ausgeschiedenen Beschäftigten innerhalb eines Arbeitstags deaktiviert wurden. Das Ziel beträgt 98 Prozent. Was sollte der CISO berichten und anfordern?
Das nach der festgelegten Definition ermittelte Ergebnis von etwa 89 Prozent als Unterschreitung des Ziels melden. Die fünf verspäteten Fälle prüfen, ihre Ursachen feststellen und Korrekturmaßnahmen samt verantwortlicher Person zuweisen. Nenner, Zeitfenster und Quelldefinition sichtbar lassen, damit spätere Berichte vergleichbar sind.
:::

```oca-lab
{
  "id": "cissp-63-process-measures-branch",
  "type": "branch",
  "title": "Eine Kennzahl für einen Sicherheitsprozess auswerten",
  "start": "source",
  "nodes": {
    "source": {
      "prompt": "Der vierteljährliche Identitätsbericht weist 39 von 44 innerhalb eines Arbeitstags deaktivierte ausgeschiedene Beschäftigte aus. Das Ziel beträgt 98 Prozent. Der Quellenauszug und die Austrittsdaten beziehen sich auf dasselbe Quartal. Was sollte der CISO darstellen?",
      "choices": [
        {
          "label": "Das gemessene Ergebnis als Unterschreitung des Ziels melden, anschließend die fünf verspäteten Fälle prüfen und einer verantwortlichen Person die Korrekturarbeiten zuweisen.",
          "verdict": "best",
          "outcome": "Das Dashboard zeigt die Kontrolllücke und eine nachverfolgbare Reaktion.",
          "explain": "Die gemessene Quote beträgt etwa 89 Prozent und liegt damit unter dem festgelegten Schwellenwert. Die Prüfung der verspäteten Fälle kann Prozessursachen aufdecken. Eine verantwortliche Person macht die Nachverfolgung umsetzbar.",
          "next": "followup"
        },
        {
          "label": "Die Kennzahl als erfüllt markieren, weil die meisten Konten rechtzeitig deaktiviert wurden, und den Nenner weglassen.",
          "verdict": "avoid",
          "outcome": "Zielverfehlung und Geltungsbereich der Messung bleiben verborgen.",
          "explain": "Ein Ergebnis unter dem veröffentlichten Ziel bleibt eine Zielverfehlung. Ohne Nenner können Lesende außerdem weder die Grundgesamtheit beurteilen noch Zeiträume vergleichen."
        }
      ]
    },
    "followup": {
      "prompt": "Die Prüfung ergibt drei Verzögerungen wegen ausstehender Genehmigung durch Führungskräfte und zwei veraltete HR-Datensätze. Was sollte als nächster Schritt im Bericht stehen?",
      "choices": [
        {
          "label": "Die Kennzahl durch abgeschlossene Schulungen ersetzen, weil die Identitätsquote ungünstig aussieht.",
          "verdict": "avoid",
          "outcome": "Das ursprüngliche Risiko im Berechtigungslebenszyklus wird nicht mehr sichtbar.",
          "explain": "Ein Themenwechsel behebt die festgestellten Verzögerungen nicht. Die Kennzahl einheitlich definiert lassen und die Genehmigungs- und Datenprobleme bis zu ihrer Behebung nachverfolgen."
        },
        {
          "label": "Verantwortliche Personen und Fälligkeiten für den Genehmigungsweg und die Datenkorrektur festlegen. Im nächsten Quartal mit derselben Definition neu berechnen.",
          "verdict": "best",
          "outcome": "Der Ausschuss kann beurteilen, ob die Korrekturarbeiten das Ergebnis verändern.",
          "explain": "Konkrete Maßnahmen gehen beide Ursachen an. Dieselben Quellen, derselbe Zeitraum und dieselbe Nennerdefinition erhalten einen aussagekräftigen Trend."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Aktivitätszahlen berichten.** Blockierte E-Mails und die Anzahl von Regeln sagen wenig über die Wirksamkeit von Kontrollen aus.
- **Backups ohne Wiederherstellungen zählen.** Nur Testwiederherstellungen zeigen die Wiederherstellbarkeit.
- **Sich allein auf Schulungsabschlüsse verlassen.** Messen Sie Verhalten, etwa Melderaten.
- **Indikatoren ohne Zielwerte oder Verantwortliche.** Zahlen, für die niemand verantwortlich ist, ändern nichts.
- **Die Datenerhebung jedes Quartal ändern.** Trends werden dadurch bedeutungslos.
- **Nur einmal im Jahr erheben.** Kontinuierliche Überwachung erkennt Abweichungen frühzeitig.
:::

:::exam-lens Prüfungsschwerpunkt
- Prozessdaten für Kontoverwaltung, Freigaben, Backups, Schulung und DR/BC identifizieren.
- KPIs von KRIs unterscheiden und jeweils Beispiele nennen.
- Erklären, warum die Backup-Verifizierung Testwiederherstellungen erfordert.
- Prozessdaten mit kontinuierlicher Überwachung und Managemententscheidungen verknüpfen.
:::

## Zusammenfassung

- Prozessdaten zeigen, ob Sicherheitsroutinen tatsächlich laufen.
- KPIs verfolgen die Leistung im Vergleich zu Zielen; KRIs warnen vor steigendem Risiko.
- Kontoverwaltung, Freigaben, Backups, Schulung und DR/BC liefern jeweils zentrale Nachweise.
- Testwiederherstellungen, nicht Backup-Job-Protokolle, belegen die Wiederherstellbarkeit.
- Kombinieren Sie technische Daten aus Werkzeugen mit administrativen Daten aus Aufzeichnungen.
- Berichten Sie wenige Indikatoren mit Zielwerten, Verantwortlichen und Trends.
