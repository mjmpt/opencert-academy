---
id: ctfl-l-4.2c
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: de
title: "Zustandsübergangstests: Diagramme, Zustandstabellen und Überdeckungskriterien"
summary: "Modellieren Sie Systemlebenszyklen mit Zuständen, Ereignissen, Bedingungen und Aktionen, übertragen Sie Zustandsdiagramme in Zustandstabellen, die ungültige Übergänge sichtbar machen, und vergleichen Sie die Überdeckung aller Zustände, gültiger Übergänge (0-Switch), aller Übergänge und mehrerer Übergänge."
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
  - url: https://csrc.nist.gov/glossary/term/verification
    title: "Verification glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - verification
      - confirmation
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Eine doppelte Rückerstattung durch einen unzulässigen Zustandsübergang
Ein Onlineshop modelliert Bestellungen mit den Zuständen `Draft`, `Paid`, `Shipped` und `Delivered`. Vor dem Versand ist die Aktion `Cancel` möglich. Während eines mobilen Timeouts tippt ein Kunde zweimal auf **Cancel**, nachdem eine Lagerkraft das Paket als `Shipped` markiert hat. Da die API `Cancel` im Zustand `Shipped` nicht blockiert, erstattet das System den vollständigen Betrag, obwohl das Paket bereits im Zustellfahrzeug liegt. Zustandsübergangstests bilden gültige Pfade und verbotene Sprünge ab, damit Fehler im Lebenszyklus vor der Freigabe auffallen.
:::

## Bausteine von Zustandsmodellen (FL-4.2.4)

Viele Softwarekomponenten verhalten sich abhängig von ihrer **Vorgeschichte** unterschiedlich, nicht nur von der aktuellen Eingabe. Ein identischer Aufruf von `cancel()` ist bei einer Bestellung im Zustand `Paid` erfolgreich und muss bei `Delivered` fehlschlagen. **Zustandsübergangstests** modellieren solche vorgangsabhängigen Verhaltensweisen mit vier Grundbegriffen:

- **Zustand**: Bedingung oder Modus, in dem das System auf Ereignisse wartet, zum Beispiel `Draft`, `Paid`, `Shipped`, `Delivered` oder `Cancelled`.
- **Ereignis**: Äußerer oder interner Auslöser, der einen Übergang starten kann, zum Beispiel `pay`, `ship`, `deliver` oder `cancel`.
- **Schutzbedingung**: Eine boolesche Bedingung in eckigen Klammern (`[guard]`), die wahr sein muss, damit der Übergang stattfindet, zum Beispiel `[payment approved]` oder `[stock reserved]`.
- **Aktion**: Operation während des Übergangs. Sie steht nach einem Schrägstrich (`/action`), zum Beispiel `/charge card` oder `/send receipt`.

Die standardmäßige Schreibweise eines Übergangs verbindet diese Elemente:

```text
event [guard condition] / action
```

Schutzbedingungen und Aktionen sind optional. Lassen Sie sie weg, wenn sie nicht existieren oder für das Testziel keinen Mehrwert bieten. Übergänge werden als **unmittelbare** Änderungen von einem Ausgangszustand in einen Zielzustand modelliert.

### Interaktiver Ablauf eines Bestelllebenszyklus

Verfolgen Sie unten die gültigen Übergänge im Lebenszyklus einer E-Commerce-Bestellung:

```oca-walkthrough
{
  "id": "ctfl-l-4-2c-state-flow",
  "mode": "flow",
  "platform": "Zustandsautomat für den Bestelllebenszyklus",
  "title": "Gültige Zustände und Übergänge einer E-Commerce-Bestellung",
  "caption": "Verfolgen Sie, wie Ereignisse, Schutzbedingungen und Aktionen eine Bestellung von Draft zu Delivered oder Cancelled führen.",
  "trademark": "ISTQB ist eine eingetragene Marke des International Software Testing Qualifications Board. OpenCert Academy ist unabhängig und weder mit ISTQB verbunden noch von ISTQB unterstützt.",
  "nodes": [
    {"id": "draft", "label": "Draft", "sub": "Warenkorb angelegt"},
    {"id": "paid", "label": "Paid", "sub": "Zahlung autorisiert"},
    {"id": "shipped", "label": "Shipped", "sub": "An Versanddienst übergeben"},
    {"id": "delivered", "label": "Delivered", "sub": "Empfang bestätigt"},
    {"id": "cancelled", "label": "Cancelled", "sub": "Bestellung geschlossen"}
  ],
  "steps": [
    {"label": "Draft -> Paid", "note": "Ereignis: submit_payment [card approved] / capture_funds. Die Bestellung wechselt von Draft zu Paid und die Artikelpreise werden fixiert.", "activeNodes": ["draft", "paid"]},
    {"label": "Paid -> Shipped", "note": "Ereignis: dispatch [inventory picked] / notify_carrier. Nach dem Versand ist eine reguläre Stornierung durch den Kunden nicht mehr zulässig.", "activeNodes": ["paid", "shipped"]},
    {"label": "Shipped -> Delivered", "note": "Ereignis: confirm_delivery / close_invoice. Damit ist der Ablauf der Warenlieferung abgeschlossen.", "activeNodes": ["shipped", "delivered"]},
    {"label": "Draft -> Cancelled", "note": "Ereignis: cancel / release_cart. Abgebrochene oder zurückgezogene, unbezahlte Entwürfe enden ordnungsgemäß, ohne dass eine Rückerstattung nötig ist.", "activeNodes": ["draft", "cancelled"]},
    {"label": "Paid -> Cancelled", "note": "Ereignis: cancel [before pickup] / issue_refund. Wird vor dem Versand ausgelöst, wird die Zahlung rückgängig gemacht und der Bestand wieder eingebucht.", "activeNodes": ["paid", "cancelled"]}
  ]
}
```

## Zustandsdiagramme und Zustandstabellen

Ein **Zustandsdiagramm** gibt Beteiligten einen schnellen visuellen Überblick über gültige Pfade. Sein blinder Fleck ist das, was nicht eingezeichnet wird: Verbotene Übergänge können leicht übersehen werden, weil keine Pfeile auf sie zeigen.

Eine **Zustandstabelle** stellt dieselben Informationen tabellarisch dar. Ihre **Zeilen** zeigen aktuelle Zustände, ihre **Spalten** Ereignisse (gegebenenfalls einschließlich Schutzbedingungsvarianten) und ihre **Zellen** Zielzustände und Aktionen. Besonders wichtig: **Leere Zellen zeigen ungültige Übergänge ausdrücklich**, die sicher abgewiesen oder ignoriert werden müssen.

| Aktueller Zustand \ Ereignis | `submit_payment` | `dispatch` | `confirm_delivery` | `cancel` |
|---|---|---|---|---|
| **Draft** | Paid / `capture_funds` | *(ungültig)* | *(ungültig)* | Cancelled / `release_cart` |
| **Paid** | *(ungültig)* | Shipped / `notify_carrier` | *(ungültig)* | Cancelled / `issue_refund` |
| **Shipped** | *(ungültig)* | *(ungültig)* | Delivered / `close_invoice` | *(ungültig)* |
| **Delivered** | *(ungültig)* | *(ungültig)* | *(ungültig)* | *(ungültig)* |
| **Cancelled** | *(ungültig)* | *(ungültig)* | *(ungültig)* | *(ungültig)* |

Die Tabelle macht die Anzahl der möglichen Zustandsübergänge schnell sichtbar:

- **Zustände insgesamt**: `5` (`Draft`, `Paid`, `Shipped`, `Delivered`, `Cancelled`).
- **Gültige Übergänge**: `5` ausgefüllte Zellen (`Draft->Paid`, `Draft->Cancelled`, `Paid->Shipped`, `Paid->Cancelled`, `Shipped->Delivered`).
- **Ungültige Übergänge**: `15` leere Zellen (`5 * 4 = 20` Zellen insgesamt minus `5` gültige Zellen).

Ein Testfall aus einem Zustandsmodell ist normalerweise eine **Ereignisfolge** ab einem Anfangszustand. Bei jedem Schritt werden der resultierende Zustand und Aktionen geprüft. Ein Testfall durchläuft oft mehrere Übergänge, zum Beispiel deckt `Draft -> Paid -> Shipped -> Delivered` in einem Ende-zu-Ende-Ablauf 3 gültige Übergänge ab.

:::warning Pro Testfall nur einen ungültigen Übergang prüfen
Prüfen Sie bei ungültigen Übergängen **nur einen** ungültigen Ereignisversuch pro Testfall. Werden zwei ungültige Versuche verkettet und der erste stürzt ab oder versetzt die Bestellung in einen beschädigten Zustand, ist unklar, ob die zweite Prüfung funktioniert. Isolierte Tests verhindern **Fehlerüberdeckung**, bei der ein Fehler einen anderen verbirgt.
:::

## Überdeckungskriterien im Vergleich

CTFL v4.0 behandelt drei formale Überdeckungskriterien, geordnet vom schwächsten bis zum stärksten:

| Überdeckungskriterium | Überdeckungselemente | Formel | Stärke und typische Verwendung |
|---|---|---|---|
| **Überdeckung aller Zustände** | Jeder verschiedene Zustand | `(States visited / Total states) * 100` | **Am schwächsten**: Alle Zustände können besucht werden, ohne alle gültigen Pfeile auszuführen |
| **Überdeckung gültiger Übergänge** *(0-Switch)* | Jeder einzelne gültige Übergang | `(Valid transitions exercised / Total valid transitions) * 100` | **Am häufigsten verwendet**: Gewährleistet 100% Überdeckung aller Zustände |
| **Überdeckung aller Übergänge** | Jede Zelle der Zustandstabelle (gültig und ungültig) | `((Valid + attempted invalid transitions) / Total table cells) * 100` | **Am stärksten von den drei**: Deckt alle Zustände und gültigen Übergänge ab; Mindestmaß für unternehmenskritische oder sicherheitskritische Software |

### Beispielrechnung für die Bestelltabelle

Ein Team führt **zwei** Testfälle aus, die bei `Draft` beginnen:

- **TC1**: `submit_payment` -> `dispatch` -> `confirm_delivery` (besucht `Draft`, `Paid`, `Shipped`, `Delivered`; deckt 3 gültige Übergänge ab).
- **TC2**: `cancel` (besucht `Draft`, `Cancelled`; deckt den gültigen Übergang `Draft->Cancelled` ab).

Berechnen Sie nun die Kriterien:

1. **Überdeckung aller Zustände**: Besucht werden `{Draft, Paid, Shipped, Delivered, Cancelled}` = `5 / 5 * 100 = 100%`.
2. **Überdeckung gültiger Übergänge (0-Switch)**: `4` von `5` gültigen Übergängen sind abgedeckt. `Paid->Cancelled` fehlt. Überdeckung = `4 / 5 * 100 = 80%`.
3. **Überdeckung aller Übergänge**: `4` gültige plus `0` ungültige = `4 / 20 * 100 = 20%`.

Um **100% Überdeckung gültiger Übergänge** zu erreichen, ergänzen Sie **TC3**: `submit_payment` -> `cancel` (`Draft->Paid->Cancelled`). So wird der fehlende Übergang `Paid->Cancelled` ausgeführt. TC3 bringt die Überdeckung gültiger Übergänge auf `5 / 5 = 100%` und die Überdeckung aller Übergänge auf `5 / 20 = 25%`. Für **100% Überdeckung aller Übergänge** müssen zusätzlich alle 15 leeren Zellen geprüft werden. Üblicherweise wird pro ungültiger Zelle ein isolierter negativer Testfall ausgeführt, der eine Fehlermeldung bestätigt und prüft, dass die Bestellung im vorherigen Zustand bleibt.

:::predict Warum ist die Überdeckung mit 0-Switch (gültige Übergänge) stärker als die Überdeckung aller Zustände?
Für 100% Überdeckung gültiger Übergänge müssen Ihre Tests bei einem verbundenen Modell jeden gültigen Pfeil durchlaufen. Dadurch wird zwangsläufig jeder Zustand mindestens einmal besucht. Umgekehrt gilt das nicht: Wie TC1 und TC2 oben zeigen, wurden alle 5 Zustände besucht, während der wichtige Rückerstattungspfad `Paid->Cancelled` ungeprüft blieb.
:::

### Über 0-Switch hinaus: kurzer Hinweis zu 1-Switch-Folgen

In weiterführender Testliteratur (außerhalb der drei zentralen CTFL-v4.0-Kriterien) bezeichnet **0-Switch** das Testen einzelner gültiger Übergänge (`A -> B`), während **1-Switch** gültige **Paare aufeinanderfolgender Übergänge** (`A -> B -> C`) prüft. Tests von 1-Switch-Folgen finden subtile Fehler durch verbliebene Zustände. So könnte eine Bestellung bei `Draft -> Paid -> Cancelled` scheitern, das Gutscheinmerkmal zu löschen, wenn ein neuer Checkout beginnt. Für die CTFL-v4.0-Prüfung sollten Sie wissen: **Die Überdeckung gültiger Übergänge entspricht der 0-Switch-Überdeckung.** Konzentrieren Sie Ihre Berechnungen auf die drei Kriterien im Lehrplan: alle Zustände, gültige Übergänge und alle Übergänge.

## Praktischer Hinweis: Mehrere Übergänge mit Schutzbedingungen beachten

Teilen sich zwei Übergänge denselben Ausgangszustand und Ereignisnamen, haben aber **einander ausschließende Schutzbedingungen**, zum Beispiel `submit_payment [card valid]` -> `Paid` und `submit_payment [card declined]` -> `PaymentFailed`, behandeln Sie sie im Diagramm und in der Zustandstabelle als **zwei getrennte gültige Übergänge**. Teilen Sie die Spaltenüberschrift auf oder führen Sie jede Schutzbedingung ausdrücklich auf, damit beim Zählen kein Zweig verloren geht.

:::exam-lens Prüfungsmerkmale zu CTFL v4.0 FL-4.2.4
- Merken Sie sich die Standardsyntax: **`event [guard] / action`**.
- **Zustandsdiagramme** lassen ungültige Übergänge visuell aus; **Zustandstabellen** zeigen sie als leere Zellen ausdrücklich.
- Vermeiden Sie **Fehlerüberdeckung** durch **einen ungültigen Übergang pro Testfall**, nicht durch verkettete ungültige Sprünge.
- Merken Sie sich die Hierarchie: **100% Überdeckung aller Übergänge** bedeutet **100% Überdeckung gültiger Übergänge (0-Switch)**, was wiederum **100% Überdeckung aller Zustände** bedeutet.
- Prüfen Sie, ob nach der Mindestanzahl von **Testfällen** gefragt wird (Ereignisfolgen ab dem Anfangszustand) oder nach der Anzahl der **Überdeckungselemente** (Zustände oder Übergänge).
:::
