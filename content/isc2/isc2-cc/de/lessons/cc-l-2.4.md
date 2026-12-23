---
id: cc-l-2.4
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-2.4
lang: de
title: 'Wirksamkeit der Cybersicherheit messen: Metriken, KPIs und Berichterstattung'
summary: 'Wie Sie erkennen, ob Sicherheitskontrollen wirken: nützliche Metriken auswählen, den Unterschied zwischen Messwerten, KPIs und KRIs verstehen, Datenquellen nutzen, Zielwerte und Baselines setzen und Ergebnisse in Geschäftssprache an die Leitung berichten.'
sources:
- url: https://csrc.nist.gov/glossary/term/metrics
  title: Metrics (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - metrics
- url: https://csrc.nist.gov/pubs/sp/800/55/v1/final
  title: SP 800-55 Vol. 1, Measurement Guide for Information Security (NIST)
  checked: 2026-11-24
  expect:
  - measurement
---

:::brief Vorstand verlangt Sicherheitsmetriken, die Risikominderung belegen
Das Sicherheitsteam eines Softwareunternehmens schickt dem Vorstand jeden Monat einen Bericht mit 40 Zahlen: Firewall-Blockierungen, Antivirus-Erkennungen, gescannte E-Mails. Die Vorstandsvorsitzende sagt: „Ich lese das jeden Monat und weiß immer noch nicht, ob wir sicherer werden.“ Kurz darauf wird eine Schwachstelle ausgenutzt, die seit 200 Tagen offen war. Der Sicherheitsmanager erhält den Auftrag, den Bericht so umzugestalten, dass er auf einer Seite zeigt, ob Kontrollen funktionieren und wo Risiken steigen.
:::

## Aussagekräftige KPIs, KRIs und Betriebsmetriken auswählen

### Warum gemessen wird

Ausgaben und Aufwand für Sicherheit sind nur sinnvoll, wenn sie Risiken senken. Messungen beantworten Fragen wie:

- Sind unsere Kontrollen wie geplant **umgesetzt**?
- Sind sie **wirksam**, reduzieren sie also tatsächlich Vorfälle oder Angriffsflächen?
- Sind wir **effizient**, setzen wir Zeit und Geld also dort ein, wo sie am meisten nutzen?
- Steigt oder sinkt unser **Risiko**?

NIST beschreibt Sicherheitsmessungen als Mittel, um Entscheidungen zu unterstützen, Leistungen zu verbessern und Rechenschaft abzulegen. Zahlen, die keine Entscheidung stützen, sind bloßes Rauschen.

### Messwerte, Metriken, KPIs und KRIs

- Ein **Messwert (Measure)** ist ein Rohwert: 412 Laptops, 37 offene kritische Schwachstellen.
- Eine **Metrik (Metric)** setzt Messwerte in einen Kontext, oft als Verhältnis oder Trend: 96 % der Laptops sind verschlüsselt; 82 % der kritischen Schwachstellen wurden diesen Monat innerhalb von 15 Tagen behoben.
- Ein **Key Performance Indicator (KPI)** zeigt, wie gut ein Prozess oder eine Kontrolle im Vergleich zu einem Ziel abschneidet. Beispiel: „Durchschnittliche Zeit bis zum Patchen kritischer Schwachstellen: Ziel 15 Tage, Ist 11 Tage.“
- Ein **Key Risk Indicator (KRI)** ist ein Frühwarnsignal für steigende Risiken. Beispiel: „Anzahl der aus dem Internet erreichbaren Systeme mit kritischen Schwachstellen, die älter als 30 Tage sind.“

KPIs betrachten die Leistung, KRIs die Risikoexposition. Ein guter Bericht enthält beides.

### Arten von Sicherheitsmetriken

NIST unterteilt Messwerte in drei Gruppen:

- **Umsetzungsmesswerte (Implementation Measures)**: Ist die Kontrolle vorhanden? Anteil der Systeme mit Endpunktschutz, Anteil der Mitarbeitenden mit abgeschlossener Schulung.
- **Wirksamkeits- und Effizienzmesswerte (Effectiveness and Efficiency Measures)**: Funktioniert die Kontrolle und zu welchen Kosten? Phishing-Melderate, Anteil der Vorfälle, die von internen Werkzeugen statt von Kunden entdeckt wurden, Zeit bis zur Erkennung.
- **Auswirkungsmesswerte (Impact Measures)**: Welche geschäftliche Auswirkung entsteht? Ausfallstunden durch Sicherheitsvorfälle, Kosten von Vorfällen, vermiedene Bußgelder.

Der Reifegrad ist entscheidend. Eine Organisation, die ihre Systeme noch nicht vollständig inventarisieren kann, sollte mit Umsetzungsmesswerten beginnen, bevor sie Auswirkungsmesswerte einführt.

### Merkmale guter Metriken

Gute Metriken werden oft mit **SMART** beschrieben: spezifisch, messbar, erreichbar (oder handlungsorientiert), relevant und terminiert. Weitere wichtige Eigenschaften:

- **Konsistent**: jedes Mal auf dieselbe Weise erhoben, damit Trends aussagekräftig sind.
- **Kostengünstig zu erheben**, idealerweise automatisiert aus Werkzeugen.
- **Mit klarer Zuständigkeit**: jemand ist für die Kennzahl und für Maßnahmen verantwortlich.
- **Mit einem Ziel oder Risiko verknüpft**: wenn sich der Wert bewegt, weiß jemand, was zu tun ist.

### Häufige Datenquellen

- Schwachstellenscanner (offene Befunde, Alter, Schweregrad).
- Endpunktverwaltung (Verschlüsselung, Patch-Stand, Schutzstatus).
- Identitätssysteme (MFA-Abdeckung, privilegierte Konten, veraltete Konten).
- SIEM und Vorfalltickets (Zeit bis zur Erkennung, Zeit bis zur Reaktion, Anzahl der Vorfälle).
- Schulungs- und Phishing-Simulationsplattformen.
- Audit- und Bewertungsergebnisse (bestandene Kontrollen, offene Feststellungen).

### Häufige operative Metriken

- **Mean Time to Detect (MTTD)** und **Mean Time to Respond / Recover (MTTR)** bei Sicherheitsvorfällen.
- **Patch-Latenz**: Zeit von der Veröffentlichung eines Patches bis zur Installation, nach Schweregrad.
- **Abdeckung (Coverage)**: Anteil der Systeme mit einer bestimmten Kontrolle, etwa MFA oder Backup.
- **Alter von Schwachstellen**: wie lange kritische Befunde offen bleiben.
- **Ausnahmen (Exceptions)**: Anzahl genehmigter Risikoausnahmen und ob deren Prüfdatum überschritten ist.

### Baselines, Zielwerte und Trends

Eine Metrik braucht eine **Baseline** (wo stehen wir jetzt) und einen **Zielwert (Target)** (wo wollen wir hin, oft durch Richtlinien oder Risikotoleranz festgelegt). Trends über mehrere Monate sind aussagekräftiger als ein Einzelwert. Ein einzelner schlechter Monat kann Zufall sein; drei schlechte Monate bilden ein Muster.

### Berichterstattung

Unterschiedliche Zielgruppen benötigen unterschiedliche Ansichten:

- **Vorstand und Geschäftsleitung**: wenige KRIs und KPIs mit Bezug zum Geschäftsrisiko, mit Trends und kurzer Erläuterung. „Das Risiko für Kundendaten sinkt, weil die MFA-Abdeckung von 70 % auf 98 % gestiegen ist.“
- **Führungskräfte**: Metriken für ihren Verantwortungsbereich mit Zielwerten und Zuständigen.
- **Technische Teams**: detaillierte Listen zum Handeln, zum Beispiel welche Server noch Patches benötigen.

Dashboards nutzen oft Ampelfarben (Rot, Gelb, Grün) anhand von Schwellenwerten, wobei hinter jeder Farbe eine klare Regel stehen muss.

### Metriken zur Verbesserung nutzen, nicht zur Bestrafung

Metriken wirken am besten, wenn Teams sie nutzen, um Probleme zu finden und zu lösen. Wird eine Abteilung für eine niedrige Phishing-Melderate bestraft, hört sie womöglich ganz auf zu melden. Stellen Sie Metriken als gemeinsame Ziele dar, besprechen Sie die Ursachen schwacher Werte und vereinbaren Sie Maßnahmen mit den Verantwortlichen.

## Berichte für Leitungsebene und Technik passend zuschneiden

Der neue einseitige Bericht des Sicherheitsmanagers:

```text
Sicherheitsbericht für den Vorstand, Oktober
KRIs (Risikoexposition)
  Kritische Schwachstellen im Internet > 30 Tage alt   3     (Ziel 0)      Trend fallend
  Admin-Konten ohne MFA                                0     (Ziel 0)      stabil
  Genehmigte Risikoausnahmen über Prüfdatum            2     (Ziel 0)      neu
KPIs (Kontrollleistung)
  Kritische Patches innerhalb von 15 Tagen installiert 91 %  (Ziel 95 %)   Trend steigend
  Laptops mit Festplattenverschlüsselung               99 %  (Ziel 100 %)
  Phishing-Melderate                                   52 %  (Ziel 50 %)   Trend steigend
  Durchschnittliche Zeit bis zur Vorfallerkennung      3,2 h (Ziel < 4 h)
Vorfälle: 1 mittel (gephishtes Konto, in 40 Min eingedämmt)
Erforderliche Entscheidung: Budget für zweiten Schwachstellen-Ingenieur freigeben
Detailmetriken: Anhang für Führungskräfte
```

### Was der Vorstand nun erkennt

Die Vorsitzende sieht, dass sich das Patching verbessert, das Ziel aber noch nicht erreicht ist, und dass alte kritische Schwachstellen auf Systemen im Internet das größte Risiko bilden, genau wie beim letzten Vorfall. Der Antrag auf eine zusätzliche Fachkraft ist direkt mit diesem KRI verknüpft, sodass die Entscheidung leichtfällt.

### Verzicht auf reine Eitelkeitsmetriken

Die Kennzahl „Firewall-Blockierungen pro Monat“ wird gestrichen. Sie schwankte mit dem allgemeinen Hintergrundrauschen im Internet, und keine einzige Entscheidung hing jemals davon ab. Die Detaildaten bleiben für das Netzwerkteam verfügbar, das sie zur Feinabstimmung nutzt.

:::predict Was misst Patch-Wirksamkeit besser: Gesamtzahl installierter Patches oder Anteil kritischer Lücken innerhalb des SLA?
Der Anteil kritischer Lücken innerhalb des SLA ist aussagekräftiger, weil er echte Risikominderung statt bloßer Aktivität misst.
:::

:::warning Aussagelose Kennzahlen vermeiden, die offene Risiken verdecken
- **Das berichten, was leicht zu zählen ist**, statt das, was Risiko oder Wirksamkeit zeigt.
- **Keine Zielwerte oder Baselines festlegen**, sodass Zahlen keine Aussagekraft haben.
- **Zu viele Metriken** für die Geschäftsleitung präsentieren.
- **Zahlen sammeln, auf die niemand reagiert.**
- **Die Messmethode ändern**, ohne dies zu vermerken, wodurch der Trend unbrauchbar wird.
:::

:::exam-lens Metriken wählen, die Kontrollen mit Geschäftszielen verknüpfen
- Messwerte, Metriken, KPIs und KRIs voneinander unterscheiden.
- Umsetzungs-, Wirksamkeits- und Auswirkungsmesswerte erkennen.
- Merkmale guter Metriken sowie die Bedeutung von Baselines und Zielwerten beschreiben.
- Geeignete Metriken und Berichtsformen für unterschiedliche Zielgruppen auswählen.

Wichtige Erkenntnisse:

- Messungen zeigen, ob Kontrollen vorhanden, wirksam und wirtschaftlich sind.
- KPIs verfolgen die Leistung; KRIs warnen vor steigenden Risiken.
- Gute Metriken sind spezifisch, konsistent, eindeutig zugeordnet und mit Entscheidungen verknüpft.
- Baselines, Zielwerte und Trends verleihen Zahlen Bedeutung.
- Berichten Sie wenige geschäftsrelevante Kennzahlen an die Leitung und Details an technische Teams.
:::
