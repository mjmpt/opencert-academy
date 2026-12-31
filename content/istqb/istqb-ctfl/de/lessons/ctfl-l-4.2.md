---
id: ctfl-l-4.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: de
title: "Äquivalenzklassenbildung und Grenzwertanalyse (2-Wert und 3-Wert)"
summary: "Teilen Sie Ein- und Ausgaben in disjunkte Äquivalenzklassen ein, berechnen Sie ÄK- und Each-Choice-Überdeckung und leiten Sie mit ausgearbeiteten Überdeckungsberechnungen Tests für die 2-Wert- und 3-Wert-Grenzwertanalyse ab."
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
  - url: https://docs.python.org/3/library/unittest.html
    title: "unittest unit testing framework (Python Docs)"
    checked: '2026-12-30'
    expect:
      - test case
      - test suite
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Ein Off-by-one-Fehler bei der Mindestbestellsumme für Gutscheine
Ein Checkout im Einzelhandel gewährt auf ganzzahlige Bestellsummen von `$10` bis einschließlich `$50` zehn Prozent Treuerabatt. Bei Bestellungen unter `$10` gibt es keinen Rabatt; über `$50` gilt eine andere Stufe. Eine Entwicklerin schreibt versehentlich `if total < 50:` statt `if total <= 50:`. Ein kurzer Smoke-Test mit `$25` besteht, aber alle Kundinnen und Kunden mit genau `$50` erhalten die falsche Stufe. Die Äquivalenzklassenbildung gruppiert Werte systematisch. Die Grenzwertanalyse konzentriert sich auf die Kanten, an denen Off-by-one-Fehler häufig auftreten.
:::

## Grundlagen der Äquivalenzklassenbildung (FL-4.2.1)

Die **Äquivalenzklassenbildung (ÄK)** teilt Daten in Teilmengen, sogenannte **Äquivalenzklassen**, ein. Dabei wird angenommen, dass das Testobjekt alle Elemente einer Klasse gleich behandelt. Wenn ein Testwert einen Fehler aufdeckt, sollte ein anderer Wert derselben Klasse denselben Fehler ebenfalls zeigen. Ein repräsentativer Wert je Klasse liefert daher breite Überdeckung mit wenig Wiederholung.

Klassen können fast jedes Datenelement beschreiben: Benutzereingaben, Ausgaben, Konfigurationsparameter, interne Zustände, Zeitintervalle oder API-Felder. Sie können sein:

- **Kontinuierlich oder diskret** (Temperaturbereiche gegenüber ganzzahligen Mengen)
- **Geordnet oder ungeordnet** (numerisches Alter gegenüber Zahlungscodes wie `CARD`, `BANK`, `CASH`)
- **Endlich oder unendlich** (gültige HTTP-Statuscodes gegenüber allen Ganzzahlen über `100`)

Für eine gültige Einteilung gelten zwei mathematische Regeln: Klassen müssen **nicht leer** sein und dürfen sich **nicht überschneiden**. Jeder Wert des Bereichs gehört genau einer Klasse an.

### Gültige und ungültige Klassen

- **Gültige Klassen** enthalten Werte, die die Spezifikation akzeptieren und normal verarbeiten soll.
- **Ungültige Klassen** enthalten Werte, die abgewiesen, ignoriert oder über Fehlerpfade behandelt werden sollen. Dazu gehören auch Werte ohne festgelegte Verarbeitung in der Spezifikation. Legen Sie pro Funktion ausdrücklich fest, was gültig und ungültig bedeutet. Eine Organisation kann null bei einer Mengenangabe als ungültig behandeln, während eine andere null als gültige Aktion zum Leeren eines Warenkorbs versteht.

### Durchgearbeitetes Beispiel: ganzzahlige Bestellmenge (1 bis 100)

Eine Lager-API akzeptiert eine ganzzahlige `quantity` zwischen einschließlich `1` und `100`. Mengen von `1` bis `10` erhalten Standardversand, Mengen von `11` bis `100` Großmengenversand. Werte außerhalb von `1..100` werden abgewiesen.

| Klassen-ID | Bereich / Werte | Gültigkeit | Erwartetes Verhalten | Beispielwert |
|---|---|---|---|---|
| **P1** | `< 1` (z. B. `0`, `-5`) | Ungültig | `400 Bad Request` zurückgeben | `0` |
| **P2** | `1` bis `10` | Gültig | Mit Standardversand annehmen | `5` |
| **P3** | `11` bis `100` | Gültig | Mit Großmengenversand annehmen | `42` |
| **P4** | `> 100` (z. B. `101`, `500`) | Ungültig | `400 Bad Request` zurückgeben | `150` |

Halten Sie **ungültige Klassen getrennt**, statt `< 1` und `> 100` zu einer allgemeinen ungültigen Klasse zusammenzufassen. Ein Test nur mit `0` bestätigt nicht, dass die obere Abweisungsprüfung überhaupt existiert.

### ÄK-Überdeckung und Each-Choice-Überdeckung messen

Bei der ÄK ist jede erkannte Klasse, ob gültig oder ungültig, ein **Überdeckungselement**:

```text
EP Coverage (%) = (Number of exercised partitions / Total number of identified partitions) * 100
```

Wenn eine Testsuite die Werte `5` und `42` aus der Tabelle prüft, deckt sie P2 und P3 ab. Die ÄK-Überdeckung beträgt dann `2 / 4 * 100 = 50%`. Für **100% ÄK-Überdeckung** muss mindestens ein Wert aus jeder gültigen und ungültigen Klasse geprüft werden.

Bei mehreren **unabhängigen Parametern**, zum Beispiel `quantity` mit 4 Klassen und `region` mit 3 Klassen, ist **Each-Choice-Überdeckung** das einfachste kombinierte Kriterium. Jede Klasse jedes Parameters muss in mindestens einem Testfall vorkommen. Im Beispiel reichen **4 Testfälle** für 100% Each-Choice-Überdeckung; im vierten Fall wird ein Regionswert wiederholt. Es sind nicht alle `4 * 3 = 12` Paare nötig. Each Choice prüft **keine Parameterkombinationen**. Bei riskanten Wechselwirkungen verwenden Sie Entscheidungstabellen oder paarweise Ansätze.

:::predict Ein Buchungsformular akzeptiert die ganzzahlige Personenzahl von 1 bis einschließlich 6 und die Sitzklasse `Economy`, `Business` oder `First`. Wie viele **mindestens** Testfälle sind für 100% Each-Choice-Überdeckung der gültigen und ungültigen Personenzahlen nötig?
Die Personenzahl hat **3 Klassen**: ungültig niedrig (`< 1`), gültig (`1..6`) und ungültig hoch (`> 6`). Die Sitzklasse hat **3 gültige Klassen** (und eine weitere ungültige Klasse, falls ungültige Codes möglich sind). Ohne ungültige Sitzklasse genügen **3 Testfälle**, die parallel alle drei Klassen je Parameter abdecken, zum Beispiel `(0, Economy)`, `(3, Business)` und `(8, First)`. Vermeiden Sie in der Praxis zwei ungültige Eingaben in einem Testfall, wenn die erste Prüfung die zweite verdecken kann.
:::

## Grenzwertanalyse (FL-4.2.2)

Die **Grenzwertanalyse (GWA)** konzentriert Testdaten an den Rändern von Äquivalenzklassen. Entwickelnde setzen Vergleichsoperatoren häufig falsch (`<` statt `<=`, `>` statt `>=`), machen Off-by-one-Fehler bei Indizes oder lassen Grenzprüfungen ganz aus.

GWA gilt **nur für geordnete Klassen**. Elemente sind geordnet, wenn sie eine sinnvolle Reihenfolge haben und alle dazwischenliegenden Werte ebenfalls zur Klasse gehören. Sie können GWA auf Geldbeträge, Alter, Zeichenfolgenlängen oder Kalenderdaten anwenden, aber **nicht** auf ungeordnete Mengen wie Länderkennungen oder Farben.

### 2-Wert-GWA und 3-Wert-GWA

CTFL v4.0 definiert zwei GWA-Varianten. Sie unterscheiden sich darin, welche Überdeckungselemente pro Grenze zählen:

| Merkmal | 2-Wert-GWA | 3-Wert-GWA |
|---|---|---|
| **Elemente pro Grenze** | **2 Elemente**: Grenzwert und sein **nächster Nachbar** in der angrenzenden Klasse | **3 Elemente**: Grenzwert und **beide** direkten Nachbarn, einer innen und einer außen |
| **Elemente abseits der Grenze?** | Nein, alle liegen genau an einer Klassengrenze | Ja, je Grenze kommt ein innerer Nachbar hinzu |
| **Strenge** | Standard, weniger Tests | Höher, findet Operatoränderungen, die 2-Wert-GWA entgehen |
| **Überdeckungsformel** | `(Exercised 2-value items / Total 2-value items) * 100` | `(Exercised 3-value items / Total 3-value items) * 100` |

### Beispielrechnung: ganzzahliger Bereich `[10, 50]`

Bei einem ganzzahligen Schwellenwert für Aktionscodes sind Werte `< 10` ungültig oder nicht berechtigt. Werte von `10` bis einschließlich `50` sind berechtigt, Werte `> 50` fallen aus der Aktionsstufe. Die untere Grenze der gültigen Klasse ist `10`, die obere `50`.

| Grenzpunkt | Überdeckungselemente der 2-Wert-GWA | Überdeckungselemente der 3-Wert-GWA |
|---|---|---|
| Untere Kante (`10`, angrenzender ungültiger Wert `9`) | `9`, `10` | `9`, `10`, `11` |
| Obere Kante (`50`, angrenzender ungültiger Wert `51`) | `50`, `51` | `49`, `50`, `51` |
| **Gesamte eindeutige Elemente** | **4 Elemente**: `{9, 10, 50, 51}` | **6 Elemente**: `{9, 10, 11, 49, 50, 51}` |

Berechnen wir Beispielwerte für die Überdeckung:

- Eine Testsuite führt `{10, 25, 50}` aus.
  - Bei **2-Wert-GWA** sind `{10, 50}` Überdeckungselemente; `25` liegt nicht an einer Grenze. Überdeckung = `2 / 4 * 100 = 50%`.
  - Bei **3-Wert-GWA** sind `{10, 50}` Elemente; `25` ist weder Grenzwert noch Nachbar. Überdeckung = `2 / 6 * 100 = 33.3%`.
- Eine Testsuite führt `{9, 10, 50, 51}` aus.
  - Bei **2-Wert-GWA**: `4 / 4 * 100 = 100%`.
  - Bei **3-Wert-GWA**: `4 / 6 * 100 = 66.7%`; `11` und `49` fehlen.

### Warum 3-Wert-GWA Fehler findet, die 2-Wert-GWA übersieht

Die Spezifikation lautet: *„Gewähre den Gutschein, wenn `amount <= 10`.“* Eine Entwicklerin programmiert versehentlich `if amount == 10:` statt `if amount <= 10:`.

- **2-Wert-GWA** wählt `10` (Grenzwert von `<= 10`) und `11` (nächster Wert in `> 10`).
  - Eingabe `10`: Rabatt erwartet, Rabatt tatsächlich gewährt (BESTANDEN).
  - Eingabe `11`: Ablehnung erwartet, tatsächlich abgelehnt (BESTANDEN).
  - Der Fehler **entgeht** vollständig.
- **3-Wert-GWA** wählt `9`, `10` und `11`.
  - Eingabe `9`: Rabatt erwartet, tatsächlich **abgelehnt** (FEHLER: sofort erkannt).

Merken Sie sich dieses Szenario: Wenn ein falscher Operator einen Bereichstest in einen Gleichheitstest umwandelt oder um zwei verschiebt, kann 2-Wert-GWA unauffällig bestehen, während 3-Wert-GWA den inneren Nachbarn prüft und den Fehler findet.

:::warning Präzision bei Nachbarwerten beachten
Der „nächste Nachbar“ hängt von der **Schrittweite des Datentyps** ab. Bei ganzzahligen Dollarbeträgen liegt der Wert unter `10` bei `9`. Bei Währung mit zwei Nachkommastellen liegt der Wert unter `10.00` bei `9.99`, nicht bei `9.00`. Prüfen Sie vor der Auswahl der Grenzwerte Datentyp und Präzision der Spezifikation.
:::

## Interaktives Python-Lab: 2-Wert- und 3-Wert-GWA-Mengen erzeugen

Korrigieren Sie `bva_2(low, high)` und `bva_3(low, high)` so, dass sie die genauen Listen der Grenzwert-Überdeckungselemente für die geschlossene ganzzahlige Klasse `[10, 50]` zurückgeben. Klicken Sie im Browser auf **Run & Check**, um den Code zu prüfen.

```oca-lab
{
  "id": "ctfl-l-4-2-bva-lab",
  "type": "code",
  "lang": "python",
  "file": "bva_check.py",
  "title": "2-Wert- und 3-Wert-GWA-Überdeckungselemente erzeugen",
  "prompt": "Korrigieren Sie bva_2 und bva_3 so, dass für den geschlossenen ganzzahligen Bereich [10, 50] die sortierten 2-Wert-Elemente [9, 10, 50, 51] und die 3-Wert-Elemente [9, 10, 11, 49, 50, 51] zurückgegeben werden.",
  "trademark": "ISTQB ist eine eingetragene Marke des International Software Testing Qualifications Board. OpenCert Academy ist unabhängig und weder mit ISTQB verbunden noch von ISTQB unterstützt.",
  "hint": "bva_2 gibt [low-1, low, high, high+1] zurück. bva_3 ergänzt die inneren Nachbarn low+1 und high-1.",
  "starter": "def bva_2(low, high):\n    # TODO: include low-1, low, high, and high+1\n    return [low, high]\n\ndef bva_3(low, high):\n    # TODO: include both neighbors of low and both neighbors of high\n    return [low-1, low, high, high+1]\n\nprint(bva_2(10, 50))\nprint(bva_3(10, 50))\n",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Ersetzen Sie beide TODO-Kommentare und geben Sie die vollständigen Grenzwertlisten zurück."
    }
  ],
  "tests": [
    {
      "name": "Gibt die exakten 2-Wert- und 3-Wert-GWA-Listen aus",
      "expectOutput": "[9, 10, 50, 51]\n[9, 10, 11, 49, 50, 51]",
      "okMsg": "Beide GWA-Mengen für [10, 50] stimmen: 2-Wert mit 4 Elementen und 3-Wert mit 6 Elementen.",
      "failMsg": "Erwartete Ausgabe:\n[9, 10, 50, 51]\n[9, 10, 11, 49, 50, 51]"
    },
    {
      "name": "Berechnet innere Nachbarn dynamisch",
      "mustMatch": "low\\s*\\+\\s*1",
      "failMsg": "Verwenden Sie low+1 und high-1 in bva_3 statt feste Zahlen einzutragen."
    },
    {
      "name": "Keine fest codierte Ausgabeliste",
      "mustNotMatch": "\\[9,\\s*10,\\s*11",
      "failMsg": "Leiten Sie die Listen aus den Parametern low und high ab, statt Literale fest einzutragen."
    }
  ]
}
```

## Gemeinsame Grenzen nicht doppelt zählen

Wenn sich zwei **gültige** ganzzahlige Klassen direkt berühren, zum Beispiel `P1 = 1..10` und `P2 = 11..20`, überschneiden sich ihre Werte bei der 3-Wert-GWA:

- Der Maximalwert von P1 (`10`) erzeugt `{9, 10, 11}`.
- Der Minimalwert von P2 (`11`) erzeugt `{10, 11, 12}`.
- Die **eindeutige** Menge am Übergang lautet `{9, 10, 11, 12}`. Es sind 4 verschiedene Werte, nicht 6.

Entfernen Sie doppelte Grenzwerte immer, bevor Sie den Nenner für eine GWA-Überdeckung berechnen. Jeder Wert im Eingaberaum zählt nur einmal als eigenes Überdeckungselement.

:::exam-lens Schnelle Rechenprüfungen für CTFL v4.0 FL-4.2.1 und FL-4.2.2
- Zählen Sie bei ÄK-Aufgaben **alle gültigen und ungültigen Klassen** und prüfen Sie, ob die genannten Werte derselben Klasse angehören. Duplikate zählen nur einmal.
- Prüfen Sie **geordnet oder ungeordnet**: Bei Farben, Betriebssystemnamen oder Zahlungsarten gilt keine GWA.
- Bei **2-Wert-GWA** und **3-Wert-GWA** prüfen Sie, ob ausdrücklich „2-Wert“ oder „3-Wert“ verlangt wird oder ein Fehler wie `if x == 10` den inneren Nachbarn (`9`) erfordert.
- Prüfen Sie vor der Berechnung die **Präzision** (`1` bei Ganzzahlen, `0.01` bei Cent, `0.1` bei Zehnteln).
:::
