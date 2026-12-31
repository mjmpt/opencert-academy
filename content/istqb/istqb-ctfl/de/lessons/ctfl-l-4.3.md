---
id: ctfl-l-4.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.3]
lang: de
title: "White-Box-Testen: Anweisungsüberdeckung, Zweigüberdeckung und praktischer Nutzen"
summary: "Erklären Sie Anweisungs- und Zweigtests anhand von Kontrollflussgraphen, zeigen Sie, warum 100% Zweigüberdeckung 100% Anweisungsüberdeckung garantiert und nicht umgekehrt, bewerten Sie Stärken und blinde Flecken von White-Box-Tests und üben Sie vollständige Zweigüberdeckung in Python."
origin: ai-draft
sources:
  - url: https://coverage.readthedocs.io/en/latest/branch.html
    title: "Branch coverage documentation (coverage.py)"
    checked: '2026-12-30'
    expect:
      - branch coverage
      - statement
      - exit
  - url: https://coverage.readthedocs.io/en/latest/
    title: "coverage.py overview documentation"
    checked: '2026-12-30'
    expect:
      - code coverage
      - branch coverage
      - coverage.py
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

:::brief Ein Abrechnungsdashboard zeigt 100% grüne Zeilen, kurz vor einem Steuerausfall
Ein SaaS-Entwicklungsteam verlangt vor dem Zusammenführen von Pull Requests 100% Zeilenüberdeckung in CI. Eine Entwicklerin schreibt eine Hilfsfunktion, die `tax_rate = 0` initialisiert und mit `if is_taxable:` den Steuersatz des Bundesstaats abruft, jedoch ohne `else`-Zweig. Ein Unit-Test setzt `is_taxable = True` und `net_amount = 100`. Damit wird bei 100% Anweisungsüberdeckung jede ausführbare Zeile grün. Als eine steuerbefreite gemeinnützige Organisation eine Bestellung aufgibt, führt der ungeprüfte implizite `False`-Zweig einen nicht behandelten Rundungsfehler in die Produktion.
:::

## Anweisungstests und Anweisungsüberdeckung (FL-4.3.1)

White-Box-Testverfahren, auch strukturorientierte Verfahren genannt, analysieren die **interne Struktur** von Code, statt sich nur auf externe Spezifikationen zu stützen. Im CTFL v4.0 bilden zwei codebasierte Verfahren das Grundlagenwissen: **Anweisungstests** und **Zweigtests**. In sicherheitskritischen und spezialisierten Bereichen gelten strengere Kriterien wie MC/DC oder Überdeckung neuronaler Netze. Diese gehören nicht zum Foundation-Level-Umfang.

Beim **Anweisungstest** sind **ausführbare Anweisungen** im Testobjekt die **Überdeckungselemente**. Deklarationen, Kommentare und Leerzeilen sind keine ausführbaren Anweisungen. Die Überdeckung misst, wie viele davon beim Test mindestens einmal ausgeführt wurden:

```text
Statement Coverage (%) = (Exercised executable statements / Total executable statements) * 100
```

Bei **100% Anweisungsüberdeckung** wurde jede ausführbare Anweisung mindestens einmal ausgeführt. Enthält eine erreichte Zeile einen Syntax- oder Logikfehler, der immer eine Ausnahme auslöst, macht ihre Ausführung den Fehler sichtbar.

### Was 100% Anweisungsüberdeckung trotzdem übersieht

100% Anweisungsüberdeckung ist nützlich, garantiert aber aus zwei wichtigen Gründen keinen fehlerfreien Code:

1. **Datenabhängige Fehler**: Eine Zeile wie `ratio = total / count` kann bei einem Test mit `count = 4` problemlos ausgeführt werden. Die Anweisungsüberdeckung beträgt 100%, aber ein Absturz durch Division durch null bei `count = 0` bleibt verborgen.
2. **Nicht getestete Entscheidungsausgänge**: Fehlt einer `if`-Anweisung ein `else`-Block, führt ein Test mit wahrer Bedingung jede einzelne Zeile der Funktion aus, prüft aber **nie das Verhalten bei falscher Bedingung**.

:::predict Eine Funktion hat drei Zeilen: `fee = 5`, `if amount < 50: fee = fee + 10`, `return fee`. Eine Testausführung übergibt `amount = 20`. Wie hoch ist die Anweisungsüberdeckung?
**100% Anweisungsüberdeckung.** Bei `amount = 20` wird jede ausführbare Zeile ausgeführt. Der implizite False-Pfad für `amount >= 50` wurde jedoch gar nicht durchlaufen. Die Hälfte der bedingten Entscheidungslogik ist damit ungeprüft.
:::

## Zweigtests und Zweigüberdeckung (FL-4.3.2)

Um Entscheidungsausgänge präzise abzubilden, stellen White-Box-Testende Code als **Kontrollflussgraph (CFG)** dar. Knoten stehen für grundlegende Anweisungsblöcke, gerichtete Kanten für mögliche Kontrollübergänge.

Ein **Zweig** ist ein **Kontrollübergang zwischen zwei Knoten** im Kontrollflussgraphen. Es gibt zwei Arten:

- **Unbedingte Zweige**: Der geradlinige Ablauf von einem Block zum nächsten ohne Entscheidung.
- **Bedingte Zweige**: Übergänge, die von einem Entscheidungsausgang abhängen, zum Beispiel:
  - Ausgänge `True` und `False` einer Entscheidung `if ... then` oder `if ... else`
  - Einzelne `case`-Arme und der Standardfall eines `switch`- oder `match`-Blocks
  - Entscheidungen, eine Schleife **zu betreten oder fortzusetzen** beziehungsweise sie **zu verlassen**

Beim **Zweigtest** sind die **Zweige** im Kontrollflussgraphen die **Überdeckungselemente**:

```text
Branch Coverage (%) = (Exercised branches / Total branches) * 100
```

Bei **100% Zweigüberdeckung** wurde jeder unbedingte und bedingte Kontrollübergang mindestens einmal ausgeführt.

### Warum 100% Zweigüberdeckung 100% Anweisungsüberdeckung bedeutet

Prüfungsfragen testen häufig die mathematische **Enthaltenseinsbeziehung** dieser Kennzahlen:

> **100% Zweigüberdeckung garantiert 100% Anweisungsüberdeckung. 100% Anweisungsüberdeckung garantiert NICHT 100% Zweigüberdeckung.**

Das folgt aus der Kontrollflussstruktur. Jede erreichbare ausführbare Anweisung befindet sich in einem Knoten des CFG, der über mindestens einen Zweig erreicht wird. Durchlaufen Tests **jeden Zweig**, betreten sie zwangsläufig **jeden Knoten** und führen damit **jede erreichbare Anweisung** aus. Die Umkehrung gilt nicht: Lässt eine bedingte Anweisung den `else`-Block weg, enthält der leere Zweig keine zusätzliche Anweisung. So kann die Anweisungsüberdeckung 100% erreichen, während die Zweigüberdeckung bei 50% bleibt.

### Beispiel: Anweisungs- und Zweigüberdeckung vergleichen

Betrachten Sie diese kleine Rabattfunktion mit zwei unabhängigen `if`-Anweisungen ohne `else`-Blöcke:

```python
def apply_discount(amount, is_member):
    discount = 0             # S1
    if amount >= 100:        # S2 (decision D1: True -> S3, False -> S4)
        discount = 10        # S3
    if is_member:            # S4 (decision D2: True -> S5, False -> S6)
        discount = discount + 5  # S5
    return discount          # S6
```

Zählen Sie die bedingten Entscheidungsausgänge:
- Entscheidung **D1** (`amount >= 100`): Zweig `D1_T` (zu S3) und Zweig `D1_F` (S3 überspringen, direkt zu S4).
- Entscheidung **D2** (`is_member`): Zweig `D2_T` (zu S5) und Zweig `D2_F` (S5 überspringen, direkt zu S6).
- Bedingte Zweige insgesamt: **4** (`D1_T`, `D1_F`, `D2_T`, `D2_F`).

| Testfalleingaben | Ausgeführte Anweisungen (von 6) | Anweisungsüberdeckung | Ausgeführte Zweige (von 4) | Zweigüberdeckung |
|---|---|---|---|---|
| `TC1: (120, True)` | S1, S2, S3, S4, S5, S6 | **100%** (6/6) | `D1_T`, `D2_T` | **50%** (2/4) |
| `TC2: (80, False)` | S1, S2, S4, S6 | 66.7% (4/6) | `D1_F`, `D2_F` | **50%** (2/4) |
| **TC1 + TC2 kombiniert** | S1 bis S6 | **100%** (6/6) | `D1_T`, `D1_F`, `D2_T`, `D2_F` | **100%** (4/4) |

Die Tabelle zeigt beide Regeln klar:
- **1 Testfall** (`TC1`) reicht für **100% Anweisungsüberdeckung**.
- **2 Testfälle** (`TC1` und `TC2`) sind das **Minimum** für **100% Zweigüberdeckung**.
- Auch bei 100% Zweigüberdeckung bleiben einzelne **Pfadkombinationen**, etwa `(120, False)` und `(80, True)`, ungeprüft. Zweigtests finden daher nicht jeden Fehler, der eine bestimmte Mehrzweigfolge voraussetzt.

### Anweisungs- und Zweigüberdeckung im Überblick

| Dimension | Anweisungsüberdeckung | Zweigüberdeckung |
|---|---|---|
| **Überdeckungselement** | Ausführbare Anweisungen | Kontrollübergänge (bedingt und unbedingt) |
| **Impliziten leeren `else`-Zweig geprüft?** | Nein | Ja |
| **Schließt die andere Kennzahl ein?** | Nein, schwächer | Ja, 100% Zweig bedeutet 100% Anweisung |
| **Erkennt datenabhängige Fehler (z. B. `/ 0`)?** | Nicht garantiert | Nicht garantiert |
| **Garantiert alle Pfadkombinationen?** | Nein | Nein |
| **Typische Werkzeuge** | `coverage.py`, JaCoCo, Istanbul/c8 | `coverage.py --branch`, JaCoCo, Istanbul/c8 |

## Interaktives Python-Lab: 100% Zweigüberdeckung erreichen

Das folgende Skript verfolgt, ob beide bedingten Entscheidungen (`amount >= 100` und `is_member`) sowohl den `True`- als auch den `False`-Zweig durchlaufen. `cases` enthält derzeit nur einen Testfall und deckt **2 von 4 Zweigen (50%)** ab. Ergänzen Sie einen minimalen Testfall, sodass alle **4 Zweige (100%)** ausgeführt werden.

```oca-lab
{
  "id": "ctfl-l-4-3-branch-cov",
  "type": "code",
  "lang": "python",
  "file": "branch_cov.py",
  "title": "Mit minimalen Testeingaben 100% Zweigüberdeckung erreichen",
  "prompt": "Ergänzen Sie die Liste cases um einen Testfall, sodass amount >= 100 und is_member jeweils die True- und False-Zweige durchlaufen. Die Ausgabe soll lauten: 4 100",
  "trademark": "ISTQB ist eine eingetragene Marke des International Software Testing Qualifications Board. OpenCert Academy ist unabhängig und weder mit ISTQB verbunden noch von ISTQB unterstützt.",
  "hint": "Behalten Sie [120, True] bei und ergänzen Sie [80, False] in cases, damit beide bedingten Entscheidungen jeweils die True- und False-Ausgänge durchlaufen.",
  "starter": "def hit_amount(amount):\n    if amount >= 100:\n        return 1\n    return 0\n\ndef hit_member(is_member):\n    if is_member:\n        return 1\n    return 0\n\na_true = 0\na_false = 0\nm_true = 0\nm_false = 0\n# TODO: add a second [amount, is_member] pair for the False outcomes\ncases = [[120, True]]\nfor c in cases:\n    if hit_amount(c[0]) == 1:\n        a_true = 1\n    else:\n        a_false = 1\n    if hit_member(c[1]) == 1:\n        m_true = 1\n    else:\n        m_false = 1\n\ncovered = a_true + a_false + m_true + m_false\nprint(covered, int(covered * 100 / 4))\n",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Entfernen Sie den TODO-Kommentar, nachdem Sie den zweiten Testfall zu cases hinzugefügt haben."
    }
  ],
  "tests": [
    {
      "name": "Erreicht 4 von 4 Zweigen (100%)",
      "expectOutput": "4 100",
      "okMsg": "Alle 4 bedingten Zweige wurden ausgeführt (100% Zweigüberdeckung).",
      "failMsg": "Erwartete Ausgabe '4 100'. Ergänzen Sie einen Testfall mit amount < 100 und is_member False."
    },
    {
      "name": "Verwendet die Funktion hit_member",
      "mustMatch": "hit_member\\(c\\[1\\]\\)",
      "failMsg": "Rufen Sie hit_member(c[1]) auf, statt covered = 4 fest zu codieren."
    }
  ]
}
```

## Weiterer Nutzen und Grenzen von White-Box-Tests (FL-4.3.3)

White-Box-Tests bieten drei technische Vorteile, die Black-Box-Tests allein nicht leisten:

1. **Auch bei schwachen oder veralteten Spezifikationen möglich**: Da White-Box-Verfahren die tatsächliche Implementierung untersuchen, lassen sich Zweige, Schleifen und Fehlerbehandlungen analysieren, auch wenn die Anforderungen dem Code hinterherhinken.
2. **Objektive Überdeckungsmessung**: Reine Black-Box-Tests zeigen nicht, wie viel Quellcode tatsächlich ausgeführt wurde. Überdeckungswerkzeuge melden konkrete nicht ausgeführte Zeilen und Zweige. Das lenkt Tests auf blinde Flecken und erhöht gezielt das Vertrauen.
3. **Statisch als gedanklicher Probelauf anwendbar**: Teams müssen nicht auf ausführbare Builds warten. Pseudocode, Entwurfsdiagramme oder noch nicht kompilierbarer Code lassen sich gedanklich durchspielen. So kommt White-Box-Denken bereits in statischen Prüfungen zum Einsatz.

Der große strukturelle blinde Fleck sind **Auslassungsfehler**. Laut Anforderung soll auf internationale Bestellungen ein Zuschlag von 5% angewendet werden. Vergisst die Entwicklerin, die `if`-Anweisung überhaupt zu schreiben, melden Überdeckungswerkzeuge für die fehlende Funktion dennoch 100% grün. Deshalb gehören White-Box- und Black-Box-Verfahren immer gemeinsam in eine Teststrategie.

:::warning 100% Überdeckung ohne aussagekräftige Assertions ist nur Theater
Ein Test kann jeden Zweig ausführen und damit 100% Zweigüberdeckung erreichen, aber ohne Rückgabewerte, Ausnahmen oder Seiteneffekte zu prüfen, erkennt er keinen Fehler. Nutzen Sie Codeüberdeckung, um **ungeprüfte Bereiche** zu finden. Sie ersetzt keine starken Assertions und risikoorientierten Black-Box-Prüfungen.
:::

:::exam-lens Wichtige Prüfungsmerkmale zu CTFL v4.0, Kapitel 4.3
- **Zweigüberdeckung schließt Anweisungsüberdeckung ein**: 100% Zweig -> 100% Anweisung. 100% Anweisung garantiert **nicht** 100% Zweig.
- Beachten Sie **Auslassungsfehler**: White-Box-Tests untersuchen, was im Code **vorhanden** ist. Vollständig **fehlende Anforderungen** sind schwer zu erkennen.
- Denken Sie an die **statische Anwendung**: White-Box-Denken lässt sich beim Prüfen durch Probeläufe von Pseudocode oder unfertigem Code einsetzen.
- Verfolgen Sie bei CFG-Aufgaben zur Mindestanzahl von Testfällen genau, ob `if`-Blöcke **aufeinanderfolgend** sind (oft reichen zwei Tests: alles wahr und alles falsch) oder **verschachtelt** sind (jeden unterschiedlichen Zweigarm zählen).
:::
