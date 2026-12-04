---
id: clf-l-1.4
exam: clf-c02
lang: de
title: "Cloud-Ökonomie: fixe vs. variable Kosten, Lizenzierung und Right-Sizing"
summary: "Was sich im Budget nach einem Wechsel zu AWS ändert, welche Kosten wegfallen, wie sich Lizenzentscheidungen auf die Rechnung auswirken und warum Right-Sizing, Automatisierung und verwaltete Dienste Geld sparen."
---

## Szenario

Ein Fertigungsunternehmen vergleicht zwei Fünfjahresbudgets. Das On-Premises-Budget enthält eine Server-Erneuerung, ein neues Speicher-Array, Strom, Kühlung, Rack-Fläche und zwei Ingenieure, die die Hälfte ihrer Woche mit Hardware verbringen. Die AWS-Schätzung aus dem Pricing Calculator enthält eine monatliche Position für Compute, Speicher und Datenübertragung. Die CFO bemerkt, dass die AWS-Schätzung günstiger wirkt, vermutet aber, dass Posten fehlen, und fragt sich zudem, ob die vorhandenen Datenbanklizenzen mit umziehen können. Sie fragt die IT-Leitung, welche Zahlen vergleichbar sind, was jede Seite verbirgt und wie sich verhindern lässt, dass die AWS-Rechnung nach dem Umzug weiter wächst.

## Was Sie wissen müssen

### Fixe Kosten und variable Kosten

- **Fixe Kosten (On-Premises)**: Sie kaufen Hardware im Voraus und zahlen dafür, ob Sie sie nutzen oder nicht. Sie dimensionieren für die erwartete Spitzenlast plus Reserve, sodass ein Großteil des Jahres Kapazität ungenutzt bleibt.
- **Variable Kosten (AWS)**: Sie zahlen pro Sekunde, Stunde, Anfrage oder GB für das, was Sie nutzen. Sinkt die Nutzung, sinkt die Rechnung.

Fixe Kosten sind oft **Investitionsausgaben (CapEx)**: Vermögenswerte, die gekauft und über mehrere Jahre abgeschrieben werden. Cloud-Kosten sind üblicherweise **Betriebsausgaben (OpEx)**: Sie werden laufend aus dem Betriebsbudget bezahlt. Dieser Wechsel verändert die Finanzplanung, weil sich die Rechnung nun mit dem Geschäft bewegt.

### Was die AWS-Rechnung antreibt

Das Whitepaper „How AWS Pricing Works“ nennt drei grundlegende Kostentreiber: **Compute**, **Speicher (Storage)** und **ausgehende Datenübertragung (Outbound Data Transfer)**. Eingehende Datenübertragung aus dem Internet wird in der Regel nicht berechnet. Ins Internet gesendete Daten werden pro GB berechnet. Die meisten anderen Gebühren sind Varianten dieser drei, etwa API-Anfragen oder bereitgestellter Durchsatz einer Datenbank.

### Gesamtbetriebskosten (Total Cost of Ownership)

Ein fairer Vergleich betrachtet die **Gesamtbetriebskosten (TCO)**. Vor Ort erscheinen viele Kosten nie auf dem Serverangebot:

| Kostenposition | On-Premises | Auf AWS |
|---|---|---|
| Server- und Speicherhardware | Im Voraus gekauft, alle paar Jahre erneuert | Im Stunden- oder GB-Preis enthalten |
| Rechenzentrumsfläche, Strom, Kühlung | Miet- und Versorgungsrechnungen | Enthalten |
| Physische Sicherheit | Wachpersonal, Ausweise, Kameras | Enthalten (Verantwortung von AWS) |
| Hardware-Wartungsverträge | Jährlich | Nicht erforderlich |
| Personalzeit für Rack-Montage, Verkabelung, Festplattentausch | Real, aber oft versteckt | Verlagert sich auf höherwertige Arbeit |
| Softwarelizenzen | Separat gekauft | Bring your own oder Lizenz enthalten |
| Betriebssystem-Patching, Anwendungsarbeit | Ihr Personal | Auf EC2 weiterhin Ihre Aufgabe; weniger mit verwalteten Diensten |

Personalzeit ist die Position, die am häufigsten vergessen wird. Wenn zwei Ingenieure die Hälfte ihrer Woche mit Hardware verbringen, entspricht das einem Vollzeitgehalt, das die AWS-Schätzung nicht als Einsparung ausweist, sofern es niemand aufschreibt.

### Lizenzierungsstrategien

- **Bring Your Own License (BYOL)**: Sie nutzen bereits erworbene Lizenzen auf AWS, sofern die Lizenzbedingungen dies zulassen. Manche Lizenzen sind an physische Sockel oder Kerne gebunden. **Dedicated Hosts** bieten Ihnen einen physischen Server zur alleinigen Nutzung mit Sichtbarkeit von Sockeln und Kernen, was die Einhaltung dieser Bedingungen unterstützt.
- **Lizenz enthalten (License Included)**: Der Stundenpreis enthält bereits die Lizenz, zum Beispiel für Windows Server auf Amazon EC2 oder bestimmte Datenbank-Engines auf Amazon RDS. Sie müssen keine Lizenzzahlen mehr verfolgen und zahlen nur, solange die Ressource läuft.

Welche Option günstiger ist, hängt von Ihren vorhandenen Lizenzen und deren Bedingungen ab. Die Prüfung erwartet, dass Sie beide Optionen kennen und wissen, warum Dedicated Hosts für BYOL wichtig sind.

### Right-Sizing

**Right-Sizing** bedeutet, Größe und Typ einer Ressource an den tatsächlichen Workload anzupassen. Ein Server mit 8 Prozent durchschnittlicher CPU-Auslastung auf einer großen Instanz verschwendet den Großteil dessen, wofür Sie zahlen. In der Cloud können Sie den Instanztyp mit einem Stopp und Neustart ändern, sodass Right-Sizing eine Routineaufgabe statt eines Hardwareprojekts ist. AWS Compute Optimizer und die Empfehlungen im AWS Cost Explorer zeigen Instanzen an, die größer sind, als es ihre Last erfordert.

### Automatisierung und verwaltete Dienste

- **Automatisierung** spart Geld, indem sie Ressourcen abschaltet, wenn niemand sie nutzt. Entwicklungsumgebungen, die um 19 Uhr gestoppt und um 7 Uhr gestartet werden, laufen etwa die Hälfte der Stunden einer Woche.
- **Infrastructure as Code** mit AWS CloudFormation ermöglicht es, eine gesamte Testumgebung nach einem Projekt zu löschen und später neu aufzubauen, sodass Sie dazwischen nichts bezahlen.
- **Verwaltete Dienste** wie Amazon RDS, Amazon ECS auf AWS Fargate oder AWS Lambda nehmen Ihrem Team Patching, Backups und Serververwaltung ab. Der Stundenpreis kann höher sein als bei einer reinen EC2-Instanz, aber die Gesamtkosten sind nach Berücksichtigung der Personalzeit oft niedriger.

## So funktioniert es in der Praxis

Die IT-Leitung erstellt den Vergleich neu, sodass beide Seiten dieselben Posten zählen.

```text
Fünfjahresvergleich (Planungseinheiten, keine Listenpreise)

On-Premises
  Hardware-Erneuerung (Jahr 1)       400
  Speicher-Array (Jahr 1)            150
  Strom, Kühlung, Fläche (5 Jahre)   250
  Wartungsverträge (5 Jahre)         100
  Personalzeit für Hardware (5 J.)   300
  Gesamt                            1200

AWS (nach Right-Sizing)
  Compute, dauerhafte Workloads      380
  Compute, Dev/Test (nachts aus)      90
  Speicher                           140
  Ausgehende Datenübertragung         60
  Verwaltete Datenbank (Patching)    180
  Gesamt                             850

In keiner Summe enthalten: Personal für Anwendungssupport (auf beiden Seiten gleich)
```

### Schritte, die die AWS-Zahlen realistisch halten

1. **Vor der Dimensionierung messen.** Das Team sammelt vier Wochen lang CPU- und Speicherdaten der aktuellen Server. Die meisten laufen unter 20 Prozent, daher nutzt die AWS-Schätzung kleinere Instanztypen statt einer Eins-zu-eins-Kopie.
2. **Dauerhafte und variable Nutzung trennen.** Die ERP-Server laufen jede Stunde und eignen sich später gut für einen Savings Plan. Testserver erhalten einen Stopp-Zeitplan.
3. **Lizenzierung pro Produkt entscheiden.** Die Datenbanklizenzen gelten pro Kern, daher vergleicht das Team BYOL auf Dedicated Hosts mit License-Included auf Amazon RDS. Die Betriebssystemlizenzen wechseln zu License Included.
4. **Ausgehende Daten einrechnen.** Das Unternehmen sendet täglich Zeichnungen an Zulieferer, daher enthält die Schätzung ausgehende Datenübertragung, die im ersten Entwurf fehlte.
5. **Monatlich prüfen.** Nach dem Umzug werden Cost Explorer und Compute Optimizer jeden Monat geprüft, und jede ungenutzte Ressource hat eine verantwortliche Person, die sie begründet oder entfernt.

## Häufige Fehler

- **Ein Serverangebot mit einer AWS-Schätzung vergleichen.** Vergleichen Sie die Gesamtbetriebskosten: Fläche, Strom, Wartung und Personalzeit gehören auf die On-Premises-Seite.
- **Servergrößen eins zu eins kopieren.** Lokale Server sind für Spitzenlast und Wachstum dimensioniert; messen Sie die echte Nutzung und führen Sie Right-Sizing durch.
- **Ausgehende Datenübertragung vergessen.** Eingehender Datenverkehr ist in der Regel kostenlos; ausgehender Datenverkehr ins Internet ist ein Kostentreiber.
- **Annehmen, dass BYOL immer günstiger ist.** Manche Lizenzen erfordern Dedicated Hosts oder besondere Cloud-Bedingungen; License Included kann einfacher und günstiger sein.
- **Nicht-produktive Umgebungen nachts weiterlaufen lassen.** Zeitpläne und das Löschen ungenutzter Umgebungen gehören zu den einfachsten Einsparungen.

## Prüfungsschwerpunkt

- Erklären Sie den Unterschied zwischen fixen und variablen Kosten sowie den Wechsel von CapEx zu OpEx.
- Identifizieren Sie, welche Kosten nach einer Migration wegfallen oder sich verlagern, einschließlich Rechenzentrums- und Hardware-Personalkosten.
- Kennen Sie die drei wichtigsten Kostentreiber: Compute, Speicher und ausgehende Datenübertragung.
- Erkennen Sie BYOL, License Included und die Rolle von Dedicated Hosts bei sockel- oder kernbasierten Lizenzen.
- Beschreiben Sie, wie Right-Sizing, Automatisierung und verwaltete Dienste Kosten senken.

## Zusammenfassung

- On-Premises verursacht überwiegend fixe Vorabkosten; AWS verursacht variable, nutzungsabhängige Kosten.
- Compute, Speicher und ausgehende Datenübertragung treiben den Großteil einer AWS-Rechnung an.
- Ein fairer Vergleich zählt die Gesamtbetriebskosten einschließlich Personalzeit.
- BYOL und License Included sind beide möglich; Dedicated Hosts unterstützen sockelbasierte Lizenzen.
- Right-Sizing, Zeitpläne, Infrastructure as Code und verwaltete Dienste halten die Rechnung im Einklang mit der tatsächlichen Nutzung.
