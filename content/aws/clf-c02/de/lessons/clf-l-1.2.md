---
id: clf-l-1.2
exam: clf-c02
lang: de
title: "Gutes Design auf AWS: die sechs Säulen des Well-Architected Framework"
summary: "Betriebliche Exzellenz, Sicherheit, Zuverlässigkeit, Leistungseffizienz, Kostenoptimierung und Nachhaltigkeit, die dahinterstehenden Designprinzipien und wie ein Well-Architected Review Befunde in Verbesserungen umsetzt."
---

## Szenario

Ein Softwareunternehmen verkauft eine Buchungs-App an Zahnarztpraxen. Im letzten Quartal gab es zwei Ausfälle. Der erste entstand durch eine manuelle Änderung an einem Load Balancer um 2 Uhr morgens durch einen übermüdeten Entwickler. Der zweite entstand durch den einzigen Datenbankserver, der ohne Standby ausfiel, sodass die Wiederherstellung aus dem Backup fünf Stunden dauerte. Im selben Quartal stieg die monatliche AWS-Rechnung um 40 Prozent, obwohl der Datenverkehr gleich blieb. Der CTO eröffnet ein Ticket: „Überprüfen Sie den Buchungs-Workload anhand des AWS Well-Architected Framework, listen Sie die Befunde nach Säulen auf und schlagen Sie die drei Maßnahmen mit dem größten Nutzen vor.“

## Was Sie wissen müssen

### Was das Framework ist

Das **AWS Well-Architected Framework** ist eine Sammlung von Designprinzipien, Fragen und bewährten Verfahren zum Aufbau und Betrieb von Workloads in der Cloud. AWS beschreibt sein Ziel darin, Ihnen beim Aufbau sicherer, zuverlässiger, effizienter, kostengünstiger und nachhaltiger Systeme zu helfen. Das Framework ist in **sechs Säulen** gegliedert. Ein Review ist ein Gespräch über Abwägungen zwischen den Säulen, kein Audit mit Bestanden oder Nicht bestanden. Eine zweite Availability Zone erhöht zum Beispiel die Zuverlässigkeit und erhöht zugleich die Kosten, und das Team entscheidet, ob sich diese Abwägung lohnt.

### Die sechs Säulen

| Säule | Fokus | Typische Praktiken |
|---|---|---|
| **Betriebliche Exzellenz (Operational Excellence)** | Systeme betreiben, überwachen und Prozesse verbessern | Kleine, häufige, rückgängig machbare Änderungen vornehmen. Deployments automatisieren. Nachbesprechungen nach Vorfällen durchführen |
| **Sicherheit (Security)** | Daten, Systeme und Ressourcen schützen | Prinzip der geringsten Rechte, Nachvollziehbarkeit durch Protokolle, Verschlüsselung, Sicherheit auf jeder Ebene |
| **Zuverlässigkeit (Reliability)** | Von Ausfällen erholen und Nachfrage decken | Automatische Wiederherstellung, horizontale Skalierung, getestete Backups und Failover |
| **Leistungseffizienz (Performance Efficiency)** | Ressourcen bei wechselnder Nachfrage effizient nutzen | Richtigen Ressourcentyp wählen, verwaltete und serverlose Dienste nutzen, neue Optionen testen |
| **Kostenoptimierung (Cost Optimization)** | Unnötige Kosten vermeiden | Nur für genutzte Ressourcen zahlen, Ausgaben messen, Right-Sizing, ungenutzte Ressourcen abschalten |
| **Nachhaltigkeit (Sustainability)** | Umweltauswirkungen reduzieren | Auslastung erhöhen, effiziente Hardware und verwaltete Dienste wählen, nur benötigte Daten aufbewahren |

### Betriebliche Exzellenz

Bei dieser Säule geht es darum, wie Sie den Workload im Tagesgeschäft betreiben. Änderungen sollten über Code und Pipelines erfolgen statt über manuelle Klicks. Jede Änderung sollte klein sein, damit sie leicht rückgängig gemacht werden kann. Teams dokumentieren Runbooks, beobachten Metriken und führen nach Vorfällen konstruktive Nachbesprechungen ohne Schuldzuweisungen durch, damit derselbe Fehler nicht noch einmal passiert. Die Änderung am Load Balancer um 2 Uhr morgens ist ein klassischer Befund für betriebliche Exzellenz.

### Sicherheit

Die Säule Sicherheit fragt danach, wie Sie Identitäten, Daten und Infrastruktur schützen. Zentrale Ideen sind eine starke Identitätsgrundlage mit geringsten Rechten, Nachvollziehbarkeit durch Protokollierung, Sicherheit auf jeder Ebene (Netzwerk, Instanz, Anwendung, Daten), Verschlüsselung bei der Übertragung und im Ruhezustand sowie Vorbereitung auf Sicherheitsvorfälle. Sicherheit ist außerdem der Bereich, in dem das Modell der geteilten Verantwortung auf das Design trifft: AWS sichert die Infrastruktur ab, Sie sichern ab, was Sie darauf aufbauen.

### Zuverlässigkeit

Zuverlässigkeit bedeutet, dass der Workload das tut, was er soll, wann er es soll, und sich erholt, wenn etwas ausfällt. Zu den Praktiken gehören der Betrieb über mehrere Availability Zones, der automatische Austausch defekter Komponenten, horizontale Skalierung statt eines einzelnen großen Servers sowie das Testen von Wiederherstellungsverfahren, bevor Sie sie brauchen. Der einzelne Datenbankserver ist ein Befund für Zuverlässigkeit.

### Leistungseffizienz

Diese Säule fragt, ob Sie die richtigen Ressourcen für die Aufgabe einsetzen und dies weiter prüfen, wenn sich Anforderungen und Dienste ändern. Serverlose und verwaltete Dienste machen das manuelle Tuning von Servern oft ganz überflüssig. Der Einsatz von Regions und Edge Locations nahe bei den Nutzern verringert die Latenz. Das Testen eines neuen Instanztyps ist in der Cloud günstig, daher sollten Teams dies nutzen.

### Kostenoptimierung

Kostenoptimierung bedeutet, nur für das zu zahlen, was Wert liefert. Zu den Praktiken zählen das Messen der Kosten pro Workload, Right-Sizing, die Wahl des richtigen Preismodells, das Stoppen ungenutzter Ressourcen und die Zuordnung von Kosten zu Verantwortlichen. Eine Rechnung, die bei gleichbleibendem Datenverkehr um 40 Prozent wächst, verweist direkt auf diese Säule.

### Nachhaltigkeit

Nachhaltigkeit ist die neueste Säule. Sie konzentriert sich auf die Umweltauswirkungen des Workloads: Auslastung maximieren, damit weniger Server dieselbe Arbeit leisten, verwaltete Dienste mit gemeinsam genutzter Infrastruktur einsetzen, effiziente Hardware wählen und nicht mehr benötigte Daten löschen. Viele Nachhaltigkeitspraktiken sparen zugleich Geld.

### Designprinzipien, die in der Prüfung vorkommen

- **Für Ausfälle planen (Design for failure)**: Gehen Sie davon aus, dass jede Komponente ausfallen kann, und planen Sie eine automatische Wiederherstellung.
- **Komponenten entkoppeln (Decouple components)**: Eine Warteschlange zwischen Web-Ebene und Auftragsverarbeitung sorgt dafür, dass ein langsamer Prozessor nicht die gesamte Website lahmlegt.
- **Elastizität umsetzen (Implement elasticity)**: Skalieren Sie mit der Nachfrage hoch und herunter, statt für die Spitzenlast zu dimensionieren.
- **Parallel denken (Think parallel)**: Viele kleine Instanzen sind oft besser als eine große.
- **Automatisieren (Automate)**: Nutzen Sie Infrastructure as Code und Pipelines, damit Umgebungen reproduzierbar sind.

### Das AWS Well-Architected Tool

Das **AWS Well-Architected Tool** in der Konsole ist kostenlos nutzbar. Sie definieren einen Workload, beantworten die Fragen zu jeder Säule, und das Tool listet Risiken mit hohem und mittlerem Risiko samt Links zu Verbesserungshinweisen auf. **Lenses** ergänzen Fragen für bestimmte Workload-Typen, etwa Serverless oder SaaS.

## So funktioniert es in der Praxis

Das Team führt ein Review im Well-Architected Tool durch und fasst das Ergebnis zusammen.

```text
Workload: booking-app (Produktion, eu-west-1)
Review-Datum: Wartungsfenster 14

Säule                    Befund                                         Risiko
Betriebliche Exzellenz   Manuelle Konsolenänderungen in Produktion      Hoch
Zuverlässigkeit          Einzelne Datenbankinstanz, kein Standby        Hoch
Zuverlässigkeit          Wiederherstellung aus Backup nie getestet      Mittel
Kostenoptimierung        Dev- und Testinstanzen laufen rund um die Uhr  Hoch
Kostenoptimierung        Instanzen auf Spitzenlast des Vorjahres bemessen Mittel
Sicherheit               Gemeinsamer Admin-Benutzer für drei Entwickler Hoch
Nachhaltigkeit           Alte Protokolldateien dauerhaft im Hot Storage Mittel

Die drei wichtigsten Maßnahmen
  1. Datenbank: Multi-AZ-Standby aktivieren           (Zuverlässigkeit)
  2. Änderungen: nur noch über Vorlagen bereitstellen (Betriebliche Exzellenz)
  3. Dev und Test nachts automatisch stoppen          (Kostenoptimierung)
```

### Warum genau diese drei

Der CTO hat nach dem größten Nutzen gefragt. Das Multi-AZ-Standby beseitigt die Ursache des fünfstündigen Ausfalls. Vorlagenbasierte Änderungen beseitigen die Ursache des Ausfalls um 2 Uhr morgens und machen jede Änderung überprüfbar. Das Stoppen von Dev und Test außerhalb der Bürozeiten senkt den Großteil des Kostenanstiegs in einem Schritt. Der gemeinsame Admin-Benutzer stellt ebenfalls ein hohes Risiko dar, daher plant die Sicherheitsleitung ihn mit individuellen Identitäten und MFA für den nächsten Sprint ein.

### Abwägungen, die das Team dokumentiert

Die Standby-Datenbank verdoppelt die Datenbankkosten in etwa, was gegen die Kostenoptimierung arbeitet. Das Team akzeptiert dies, weil Ausfallzeiten die Praxen mehr kosten. Es hält dies im Review fest, damit die Abwägung eine bewusste Entscheidung ist und kein Versehen. Nach den Maßnahmen führt das Team das Review erneut durch und speichert es als Meilenstein im Tool, um den Fortschritt zu zeigen.

## Häufige Fehler

- **Verschlüsselung und geringste Rechte der Zuverlässigkeit zuordnen.** Sie gehören zur Sicherheit. Zuverlässigkeit betrifft die Erholung von Ausfällen und das Deckung der Nachfrage.
- **Nachhaltigkeit vergessen.** Sie ist die sechste Säule und wird in Aufzählungen am leichtesten übersehen.
- **Das Review als Audit behandeln.** Es ist ein strukturiertes Gespräch, das zu einem Verbesserungsplan führt, und das Tool selbst ist kostenlos.
- **Leistungseffizienz mit Kostenoptimierung verwechseln.** Die Wahl des richtigen Instanztyps für Geschwindigkeit ist Leistung. Für dasselbe Ergebnis weniger zu zahlen ist Kostenoptimierung.
- **Alles auf einmal beheben wollen.** Das Framework sieht vor, dass Sie hohe Risiken priorisieren und bestimmte Abwägungen akzeptieren.

## Prüfungsschwerpunkt

- Nennen Sie die sechs Säulen und ordnen Sie eine Praxis oder einen Befund der richtigen Säule zu.
- Erkennen Sie Designprinzipien wie Design for failure, Entkopplung, Elastizität und paralleles Denken.
- Wissen Sie, dass das Well-Architected Tool ein kostenloser Konsolendienst zum Durchführen von Reviews ist.
- Verstehen Sie, dass Säulen im Konflikt stehen können und das Review Abwägungen dokumentiert.
- Identifizieren Sie Nachhaltigkeitspraktiken wie höhere Auslastung und die Nutzung verwalteter Dienste.

## Zusammenfassung

- Das Well-Architected Framework hat sechs Säulen: Betriebliche Exzellenz, Sicherheit, Zuverlässigkeit, Leistungseffizienz, Kostenoptimierung und Nachhaltigkeit.
- Jede Säule umfasst Designprinzipien und Fragen; ein Review deckt hohe und mittlere Risiken auf.
- Manuelle, riskante Änderungen sind Themen der betrieblichen Exzellenz; Single Points of Failure sind Themen der Zuverlässigkeit.
- Ungenutzte oder überdimensionierte Ressourcen sind Kostenprobleme und häufig auch Nachhaltigkeitsprobleme.
- Das kostenlose Well-Architected Tool dokumentiert Reviews, Risiken, Verbesserungspläne und Meilensteine.
