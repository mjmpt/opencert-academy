---
id: ctfl-l-4.2b
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: de
title: "Testen mit Entscheidungstabellen: vollständige, zusammengefasste, begrenzte und erweiterte Tabellen"
summary: "Modellieren Sie komplexe Geschäftsregeln mit mehreren Bedingungen in Entscheidungstabellen mit begrenzten oder erweiterten Einträgen, entfernen Sie nicht realisierbare Regeln, reduzieren Sie redundante Spalten, berechnen Sie die Überdeckung realisierbarer Regeln und üben Sie mit einem interaktiven Checkout-Regelwerk."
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
  - url: https://csrc.nist.gov/glossary/term/validation
    title: "Validation glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - validation
      - confirmation
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Eine unbemerkte Aktionskollision im Weihnachts-Checkout
Ein E-Commerce-Team erfasst drei getrennte Aktionsregeln: Treuekunden erhalten 10% Rabatt, Bestellungen ab `$100` erhalten kostenlosen Versand und Aktionsartikel dürfen nicht mit Treuerabatten kombiniert werden. Niemand hält alle drei Regeln gemeinsam fest. Am Startwochenende kauft ein Treuekunde Aktions-Elektronik für `$120` und bekommt sowohl den unzulässigen Rabatt als auch kostenlosen Expressversand. Die Marge sinkt, bis die Finanzabteilung die Aktionen stoppt. Entscheidungstabellen übertragen verwickelte Textregeln in eine eindeutige Matrix, die fehlende oder widersprüchliche Kombinationen offenlegt.
:::

## Wann Entscheidungstabellentests einsetzen? (FL-4.2.3)

Äquivalenzklassenbildung und Grenzwertanalyse eignen sich besonders für einzelne Felder und Wertebereiche. Geschäftsanwendungen kombinieren jedoch häufig **mehrere zusammenwirkende Bedingungen**, um Aktionen festzulegen. **Testen mit Entscheidungstabellen** ist ein Black-Box-Verfahren für Anforderungen, bei denen Ergebnisse von Bedingungskombinationen abhängen.

Eine Entscheidungstabelle ordnet die Logik in Zeilen und Spalten:

- **Obere Zeilen (Bedingungen)**: Eingaben, Kennzeichen oder Geschäftsprädikate, die vor einer Aktion ausgewertet werden.
- **Untere Zeilen (Aktionen)**: Ausgaben, Berechnungen, Berechtigungen oder Zustandsaktualisierungen.
- **Spalten (Entscheidungsregeln)**: Jede Spalte beschreibt eine eindeutige Kombination von Bedingungswerten und die Aktionen, die genau dann stattfinden müssen.

Entscheidungstabellen helfen auch bei der **statischen Prüfung** von Anforderungen: Leere Aktionszellen zeigen Auslassungen, doppelte Regeln mit verschiedenen Ergebnissen zeigen Widersprüche und nicht realisierbare Spalten weisen auf unklare Formulierungen hin.

### Standardnotation der CTFL-v4.0-Tabellen

| Abschnitt | Zeichen | Bedeutung |
|---|---|---|
| **Bedingung** | `T` | Bedingung ist wahr oder erfüllt |
| **Bedingung** | `F` | Bedingung ist falsch oder nicht erfüllt |
| **Bedingung** | `-` | **Unerheblich**: Der Wert beeinflusst das Aktionsergebnis nicht |
| **Bedingung** | `N/A` | **Nicht realisierbar**: Die Bedingung kann in dieser Regel logisch nicht gelten oder ist nicht anwendbar |
| **Aktion** | `X` | Aktion soll stattfinden |
| **Aktion** | *(leer)* | Aktion soll **nicht** stattfinden |

Teams können eigene Zeichen wie `Y`/`N` oder `Yes`/`No` verwenden, solange die Legende eindeutig bleibt.

## Entscheidungstabellen mit begrenzten oder erweiterten Einträgen

Je nachdem, ob die Zeilen nur boolesche Kennzeichen oder Kategorien mit mehreren Werten enthalten, gibt es zwei Tabellenformen:

| Merkmal | Tabelle mit begrenzten Einträgen | Tabelle mit erweiterten Einträgen |
|---|---|---|
| **Bedingungswerte** | Nur boolesch (`T`, `F`, dazu `-` oder `N/A`) | Mehrere Werte (Bereiche, Partitionen, Codes wie `Gold`, `Silver`, `Guest`) |
| **Aktionswerte** | Nur boolesch (`X` oder leer) | Mehrere Werte (z. B. Rabatt `0%`, `10%`, `20%` oder Versandstufen `Standard`, `Express`) |
| **Anzahl vollständiger Regeln** | `2^n` bei `n` booleschen Bedingungen | Produkt der Anzahl möglicher Werte (`k1 * k2 * ... * kn`) |
| **Geeignet für** | Binäre Richtlinien, Berechtigungsvoraussetzungen, Zugriffsprüfungen | Preisstufen, Steuerklassen, Versandmatrizen |

Eine Tabelle mit **erweiterten Einträgen** könnte eine Zeile `Order total` mit den Werten `< $50`, `$50 to $99` und `>= $100` enthalten, statt drei boolesche Zeilen anzulegen. Diese Form bleibt kompakt, wenn Eingaben klaren Äquivalenzklassen entsprechen.

## Ausgearbeitetes Beispiel: vollständige und zusammengefasste Entscheidungstabelle

Nehmen wir eine Checkout-Regel mit **drei booleschen Bedingungen** (`n = 3`). Die **vollständige, nicht minimierte Tabelle** hat `2^3 = 8` Spalten:

- **C1**: Ist die Kundin oder der Kunde **Treuekunde**?
- **C2**: Enthält die Bestellung einen **Gefahrgut- oder Sperrgutartikel**?
- **C3**: Liegt der Zwischensummenbetrag bei **`>= $100`**?

Geschäftsregeln:
1. Gefahrgut- oder Sperrgutartikel erhalten **nie** kostenlosen Versand oder Expressvergünstigungen. Versandkosten fallen an; der Treuerabatt von 10% gilt für berechtigte Treuekunden weiterhin.
2. Nicht gefährliche Bestellungen ab **`$100`** erhalten **kostenlosen Versand**.
3. Treuekunden erhalten unabhängig von der Zwischensumme **10% Rabatt**.

### Vollständige Entscheidungstabelle mit begrenzten Einträgen (8 Regeln)

| Bedingung / Aktion | R1 | R2 | R3 | R4 | R5 | R6 | R7 | R8 |
|---|---|---|---|---|---|---|---|---|
| **C1: Treuekunde?** | T | T | T | T | F | F | F | F |
| **C2: Gefahrgut/Sperrgut?** | T | T | F | F | T | T | F | F |
| **C3: Zwischensumme >= $100?** | T | F | T | F | T | F | T | F |
| **A1: 10% Rabatt gewähren** | X | X | X | X | | | | |
| **A2: Kostenlosen Versand gewähren** | | | X | | | | X | |
| **A3: Standardversand berechnen** | X | X | | X | X | X | | X |

Vergleichen Sie die Spalten mit identischen Ergebnissen:

- **R1 und R2** führen beide A1 und A3 aus. C3 ist dafür unerheblich, egal ob `T` oder `F`. Sie lassen sich zu einer Regel mit `C3 = -` zusammenfassen.
- **R5 und R6** führen beide nur A3 aus. Auch hier ist C3 unerheblich. Die Spalten lassen sich mit `C3 = -` zusammenfassen.

### Zusammengefasste (minimierte) Entscheidungstabelle (6 Regeln)

| Bedingung / Aktion | R1+2 | R3 | R4 | R5+6 | R7 | R8 |
|---|---|---|---|---|---|---|
| **C1: Treuekunde?** | T | T | T | F | F | F |
| **C2: Gefahrgut/Sperrgut?** | T | F | F | T | F | F |
| **C3: Zwischensumme >= $100?** | `-` | T | F | `-` | T | F |
| **A1: 10% Rabatt gewähren** | X | X | X | | | |
| **A2: Kostenlosen Versand gewähren** | | X | | | X | |
| **A3: Standardversand berechnen** | X | | X | X | | X |

Durch das Zusammenfassen von Spalten, bei denen eine Bedingung das Ergebnis nicht beeinflusst, sinkt die Testfallanzahl von **8 auf 6**, ohne die logische Vollständigkeit zu verlieren. Formale algebraische Minimierungsalgorithmen gehören nicht zum CTFL-v4.0-Lehrplan. Für die Prüfung genügt es, offensichtliche Paare visuell zusammenzuführen.

### Nicht realisierbare Kombinationen behandeln

Nehmen wir eine Domänenregel zu einer **anderen** Checkout-Funktion hinzu: *„Ein Gastkonto kann keinen Treuekundenstatus haben.“* Wenn C1 `Angemeldeter Benutzer?` und C2 `Aktiver Treuestatus?` lautet, ist `(C1 = F, C2 = T)` **logisch unmöglich**, also eine **nicht realisierbare** Regel.

- Markieren Sie die betreffende Bedingungszelle mit `N/A` oder **löschen Sie die gesamte Spalte**, wenn Sie die ausführbare Testsuite erstellen.
- Nicht realisierbare Spalten **gehören nicht in den Nenner der Überdeckungsberechnung**, da keine gültige Eingabe sie ausführen kann.

:::predict Eine Entscheidungstabelle beginnt mit 4 booleschen Bedingungen (`2^4 = 16` vollständige Spalten). Bei der Analyse erweisen sich 4 Spalten als logisch nicht realisierbar. Wie hoch ist die Überdeckung, wenn die Testsuite 9 verschiedene realisierbare Spalten ausführt?
Im Nenner stehen **nur realisierbare Spalten**: `16-4 = 12`. Die Überdeckung lautet daher `9 / 12 * 100 = 75%`, nicht `9 / 16 = 56.25%`.
:::

## Überdeckung berechnen und exponentielles Wachstum beachten

Überdeckungselemente beim Testen mit Entscheidungstabellen sind die Spalten mit **realisierbaren** Bedingungskombinationen:

```text
Decision Table Coverage (%) = (Exercised feasible columns / Total feasible columns) * 100
```

**100% Überdeckung** bedeutet, dass mindestens ein Testfall jede realisierbare Spalte in der vollständigen Tabelle oder ihrer korrekt zusammengefassten Form ausführt.

Die vollständige Tabelle wächst mit der Zahl boolescher Bedingungen **exponentiell** (`2^n`):

| Boolesche Bedingungen (`n`) | Vollständige Tabellenspalten (`2^n`) | Praktische Gegenmaßnahme |
|---|---|---|
| 3 | 8 | Alle realisierbaren Spalten testen |
| 4 | 16 | Nicht realisierbare Regeln entfernen, irrelevante Bedingungen zusammenfassen |
| 6 | 64 | Stark minimieren und Regeln mit hohem Risiko priorisieren |
| 10 | 1,024 | Unabhängige Teilbereiche aufteilen oder risikobasiert auswählen |

Teilen Sie eine große Tabelle in kleinere, zusammengehörige Tabellen auf, etwa Preisregeln getrennt von Versandregeln. So bleibt die Testpflege realistisch und die Überdeckung aussagekräftig.

## Interaktives Lab: Rabatt- und Versandregeln im Checkout auswerten

Verwenden Sie den Richtlinienauswerter, um zu simulieren, wie kombinierte Geschäftsregeln zu **ALLOW**- oder **DENY**-Entscheidungen führen. Die Auswertung nutzt **deny-overrides**: Eine aktivierte explizite `DENY`-Regel setzt jede passende `ALLOW`-Regel außer Kraft. Ohne passende Regel gilt standardmäßig implizit `DENY`. Aktivieren oder deaktivieren Sie die Kontrollkästchen, bis jede Checkout-Anfrage das erwartete Ergebnis liefert.

```oca-lab
{
  "id": "ctfl-l-4-2b-decision-policy",
  "type": "policy",
  "title": "Auswerter für Checkout-Rabatt- und Versandregeln",
  "prompt": "Konfigurieren Sie die Regeln so, dass Treuekunden Rabatte und kostenlosen Versand für Standardbestellungen erhalten, große Gastbestellungen kostenlosen Versand bekommen und Gefahrgut sowie Treuerabatte für Gäste gesperrt bleiben.",
  "trademark": "ISTQB ist eine eingetragene Marke des International Software Testing Qualifications Board. OpenCert Academy ist unabhängig und weder mit ISTQB verbunden noch von ISTQB unterstützt.",
  "rules": [
    {"id":"r1-member-discount","effect":"ALLOW","subject":"loyalty_member","action":"apply:Discount10","resource":"Cart*","enabled":true},
    {"id":"r2-member-free-ship","effect":"ALLOW","subject":"loyalty_member","action":"ship:FreeStandard","resource":"CartStandard","enabled":false},
    {"id":"r3-guest-large-free-ship","effect":"ALLOW","subject":"guest_over100","action":"ship:FreeStandard","resource":"CartStandard","enabled":false},
    {"id":"r4-block-hazardous-free","effect":"DENY","subject":"*","action":"ship:FreeStandard","resource":"CartHazardous","enabled":false},
    {"id":"r5-legacy-guest-discount","effect":"ALLOW","subject":"guest_over100","action":"apply:Discount10","resource":"Cart*","enabled":true}
  ],
  "requests": [
    {"label":"Treuekunde kauft Standardwarenkorb (10% Rabatt)","subject":"loyalty_member","action":"apply:Discount10","resource":"CartStandard","expect":"ALLOW","explain":"Die aktive Treueregel r1 gewährt den Mitgliederrabatt von 10%."},
    {"label":"Treuekunde bestellt Standardwarenkorb >= $100 (kostenloser Versand)","subject":"loyalty_member","action":"ship:FreeStandard","resource":"CartStandard","expect":"ALLOW","explain":"Aktivieren Sie r2, damit berechtigte Treuebestellungen kostenlosen Standardversand erhalten."},
    {"label":"Gast bestellt Standardwarenkorb >= $100 (kostenloser Versand)","subject":"guest_over100","action":"ship:FreeStandard","resource":"CartStandard","expect":"ALLOW","explain":"Aktivieren Sie r3, um für berechtigte Gastwarenkörbe kostenlosen Standardversand zu gewähren."},
    {"label":"Treuekunde fordert kostenlosen Versand für Gefahrgutwarenkorb an","subject":"loyalty_member","action":"ship:FreeStandard","resource":"CartHazardous","expect":"DENY","explain":"Aktivieren Sie r4, damit die explizite DENY-Regel Versandvorteile für Gefahrgut außer Kraft setzt."},
    {"label":"Gast fordert 10% Treuerabatt für Standardwarenkorb an","subject":"guest_over100","action":"apply:Discount10","resource":"CartStandard","expect":"DENY","explain":"Deaktivieren Sie die falsch konfigurierte alte Regel r5, damit Gäste keine Mitgliederrabatte beanspruchen können."}
  ]
}
```

Beachten Sie, dass eine explizite `DENY`-Regel für Gefahrgutwarenkörbe den kostenlosen Versand zuverlässig blockiert, obwohl eine `ALLOW`-Regel für die Kundengruppe passt. Das entspricht Ausnahmezeilen in zusammengefassten Entscheidungstabellen.

:::warning Regeln mit unterschiedlichen Nebenwirkungen nicht zusammenfassen
Prüfen Sie vor dem Zusammenführen zweier Spalten, ob **jede einzelne Aktionszeile** übereinstimmt. Dazu gehören Protokollierung, Auditmeldungen und Fehlermeldungen. Teilen zwei Spalten zwar den primären Rückgabewert, unterscheiden sich aber bei einer E-Mail-Benachrichtigung, verbirgt ihr Zusammenfassen einen Fehler.
:::

:::exam-lens Stolperstellen bei Entscheidungstabellen für CTFL v4.0 FL-4.2.3
- Eine vollständige Tabelle mit `n` booleschen Bedingungen hat **`2^n`** Spalten. Prüfen Sie die Rechnung, bevor Sie nicht realisierbare Spalten abziehen.
- **Nicht realisierbare Regeln** gehören nicht in den Überdeckungsnenner. Prüfen Sie beim Zusammenfassen, ob eine Regel mit `-` zwei Spalten verbindet und welche Testfälle zu welchen Regeln gehören.
- Unterscheiden Sie **begrenzte Einträge** (`T`/`F`, `X`/leer) von **erweiterten Einträgen** (mehrwertige Partitionen, Bereiche oder benannte Ergebnisse).
- Entscheidungstabellen decken **Lücken und Widersprüche in Anforderungen** besonders gut auf. Sie helfen daher bei statischen Reviews genauso wie beim dynamischen Testentwurf.
:::
