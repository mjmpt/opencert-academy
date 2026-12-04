---
id: aplus-l-1-5.1
exam: aplus
lang: de
title: "Die Fehlerbehebungsmethodik: sieben Schritte vom Ticket bis zur dokumentierten Lösung"
summary: "Wie Sie den Fehlerbehebungsprozess nach CompTIA Schritt für Schritt anwenden: Problem eingrenzen, Theorie aufstellen und testen, Lösung planen und umsetzen, volle Funktionalität prüfen und dokumentieren, veranschaulicht an einem realen Ticket."
---

## Szenario

Am Montag um 09:10 Uhr geht ein Ticket ein: „Buchhaltung kann nicht drucken, dringend, Monatsabschluss.“ Der erste Techniker vor Ort startete den Drucker neu, tauschte den Toner aus und installierte den Treiber auf einem PC neu, doch nichts änderte sich, und nun zeigt der Drucker eine neue Fehlermeldung zu einer nicht unterstützten Kartusche. Eine strukturierte Methode hätte die tatsächliche Ursache schneller und ohne neue Probleme gefunden. Diese Lektion geht die Methode anhand dieses Tickets durch.

## Was Sie wissen müssen

### Warum eine Methodik wichtig ist

Ohne Methode greifen Techniker reflexartig zu Lösungen, die früher einmal geholfen haben. Das kostet Zeit, kann neue Fehler erzeugen und hinterlässt keine Dokumentation darüber, was versucht wurde. Ein wiederholbarer Prozess erleichtert zudem die Übergabe eines Tickets an Kollegen oder die Eskalation. Die A+-Methodik umfasst sieben Schritte, und Sie sollten bei jedem Schritt Unternehmensrichtlinien, Verfahren und Auswirkungen auf den Geschäftsbetrieb berücksichtigen.

### Schritt 1: Problem identifizieren

- **Informationen sammeln** beim Benutzer, aus der Ticket-Historie und aus Protokollen.
- **Benutzer befragen**: Was genau passiert, wann hat es begonnen, sind andere betroffen, was hat sich geändert?
- **Symptome erfassen** und bei mehreren Symptomen eines nach dem anderen bearbeiten.
- **Änderungen ermitteln**: Updates, neue Hardware, umgestellte Geräte, neue Konten.
- **Problem reproduzieren**, sofern möglich.
- **Daten sichern**, bevor Sie Änderungen vornehmen, falls Daten gefährdet sind.
- **Nach Umgebungs- oder Infrastrukturänderungen fragen**: Elektroarbeiten, Netzwerkänderungen, Büroumzüge.

### Schritt 2: Theorie einer wahrscheinlichen Ursache aufstellen

Hinterfragen Sie das Offensichtliche: Ist das Gerät eingesteckt, eingeschaltet, verbunden, angemeldet? Ziehen Sie mehrere mögliche Ursachen in Betracht. Recherchieren Sie in Herstellerdokumentation, Wissensdatenbanken und Protokollen. Nähern Sie sich dem Problem von oben nach unten (zuerst Anwendung) oder von unten nach oben (zuerst physikalische Schicht) oder indem Sie das System halbieren und jeden Teil testen.

### Schritt 3: Theorie testen, um die Ursache zu bestimmen

Bestätigt der Test die Theorie, legen Sie die nächsten Schritte zur Behebung fest. Falls nicht, stellen Sie eine neue Theorie auf oder **eskalieren** Sie mit Ihren bisherigen Prüfergebnissen an das zuständige Team (Netzwerk, Hersteller, erfahrener Techniker).

### Schritt 4: Aktionsplan aufstellen und mögliche Auswirkungen ermitteln

Planen Sie die Behebung einschließlich der Auswirkungen auf Benutzer und Systeme. Änderungen in Produktivsystemen erfordern unter Umständen eine Genehmigung im **Change Management**, ein Wartungsfenster und einen Rückfallplan (Rollback).

### Schritt 5: Lösung umsetzen oder eskalieren

Führen Sie die Änderung durch oder eskalieren Sie, wenn sie Ihre Befugnisse oder Kenntnisse übersteigt.

### Schritt 6: Volle Systemfunktionalität verifizieren

Prüfen Sie, ob das ursprüngliche Problem behoben ist und nichts anderes beeinträchtigt wurde. Ergreifen Sie gegebenenfalls **Vorbeugungsmaßnahmen**, damit der Fehler nicht erneut auftritt.

### Schritt 7: Erkenntnisse, Maßnahmen und Ergebnisse dokumentieren

Halten Sie Symptome, Ursache, durchgeführte Schritte, Lösung und Ergebnis im Ticketsystem fest. Gute Notizen helfen dem nächsten Techniker und speisen die Wissensdatenbank.

### Die Schritte im Überblick

| Schritt | Schlüsselfrage | Ergebnis |
|---|---|---|
| 1 Identifizieren | Was passiert und was hat sich geändert? | Klare Problembeschreibung |
| 2 Theorie | Was könnte die Ursache sein? | Liste wahrscheinlicher Ursachen |
| 3 Testen | Ist das die Ursache? | Bestätigte Ursache oder Eskalation |
| 4 Planen | Wie beheben wir es sicher? | Plan mit Auswirkung und Rückfalloption |
| 5 Umsetzen | Änderung vornehmen oder eskalieren | Durchgeführte Änderung |
| 6 Verifizieren | Funktioniert jetzt alles? | Bestätigte Lösung, Vorbeugung |
| 7 Dokumentieren | Was haben wir gelernt? | Ticketnotizen, Wissensartikel |

### Eskalationspfade

Jedes Support-Team sollte wissen, wohin ein Ticket gehört, das es nicht selbst lösen kann: das Netzwerkteam für Switch- und VLAN-Änderungen, das Serverteam für Verzeichnis- und Dateidienste, der Hersteller für Hardware-Garantiefälle und das Sicherheitsteam bei Verdacht auf Kompromittierung. Eskalieren Sie frühzeitig, wenn die geschäftlichen Auswirkungen hoch sind oder die Lösung Berechtigungen erfordert, über die Sie nicht verfügen.

## So funktioniert es in der Praxis

Wenden Sie die Methode auf den Drucker der Buchhaltung an:

```text
1 Identifizieren
  - Frage: „Kann überhaupt jemand in der Buchhaltung drucken? Seit wann?“ -> niemand seit 08:30 Uhr
  - Andere Abteilungen drucken problemlos auf ihren eigenen Druckern
  - Was hat sich geändert? Die Haustechnik hat den Drucker am Freitag an eine neue Wanddose gestellt
  - Reproduzieren: Testseite von einem PC drucken -> Auftrag bleibt mit „Fehler“ in der Warteschlange

2 Theorie
  - Neue Wanddose liegt in einem anderen VLAN -> Drucker hat eine neue IP-Adresse erhalten
  - Clients verweisen noch auf die alte IP

3 Testen
  - Bedienfeld des Druckers zeigt 10.2.40.57 (alte Reservierung war 10.2.20.25)
  - Ping auf 10.2.20.25 schlägt fehl; Ping auf 10.2.40.57 ist erfolgreich -> Theorie bestätigt

4 Planen
  - Switch-Port der Wanddose ins Drucker-VLAN verschieben (erfordert Änderung durch Netzwerkteam)
  - Auswirkung: zwei Minuten Druckerausfall, keine Auswirkung auf andere; Rückfallplan: Port zurücksetzen
  - In der Zwischenzeit Originaltoner wieder einsetzen (der neue gehört zu einem falschen Modell)

5 Umsetzen
  - Netzwerkteam ändert das VLAN des Ports; Drucker erhält seine Reservierung 10.2.20.25

6 Verifizieren
  - Testseiten von drei PCs; Monatsabschlussbericht wird gedruckt
  - Vorbeugung: Punkt „VLAN bei umgestellten Geräten prüfen“ in die Umzugs-Checkliste der Haustechnik aufnehmen

7 Dokumentieren
  - Ticketnotizen: Ursache, Lösung, falscher Toner zurückgegeben, Checkliste aktualisiert
```

Nützliche Informationsquellen während der Arbeit sind die eigene Statusseite des Geräts, die **Ereignisanzeige** unter Windows (`eventvwr.msc`), die Ticket-Historie desselben Geräts und die Wissensdatenbank des Herstellers.

### Kommunikation während der Fehlerbehebung

Halten Sie die Benutzer in jeder Phase auf dem Laufenden, besonders bei hohen geschäftlichen Auswirkungen wie einem Monatsabschluss. Geben Sie eine realistische Zeitschätzung ab, erklären Sie eventuelle Übergangslösungen (etwa am Vormittag auf dem Drucker einer anderen Abteilung zu drucken) und holen Sie vor dem Schließen des Tickets die Bestätigung des Benutzers ein. Eine kurze Nachricht wie „Ursache gefunden, Lösung wird umgesetzt, voraussichtlich 15 Minuten“ reduziert Rückfragen und schafft Vertrauen.

## Häufige Fehler

- **Schritt 1 überspringen.** Sofortiges Reparieren ohne Frage nach Änderungen führt zu planlosem Teiletausch.
- **Mehrere Dinge gleichzeitig ändern.** Sie erkennen dann nicht, welche Änderung geholfen oder welches neue Problem sie ausgelöst hat.
- **Daten vorher nicht sichern.** Manche Maßnahmen, etwa eine Neuinstallation des Betriebssystems, zerstören Daten.
- **Verifizierung vergessen** mit dem Benutzer und auf mehr als einem Gerät.
- **Schlechte Dokumentation.** „Drucker repariert“ hilft beim nächsten Mal niemandem.
- **Ohne Informationen eskalieren.** Geben Sie stets weiter, was Sie geprüft haben und welche Ergebnisse vorlagen.

## Prüfungsschwerpunkt

- Bringen Sie die sieben Schritte der Fehlerbehebung in die richtige Reihenfolge und wissen Sie, was zu jedem Schritt gehört.
- Wenden Sie die Methode auf ein Szenario an: Benutzer befragen, Änderungen ermitteln, Theorien testen, eskalieren.
- Denken Sie an Datensicherung, Richtlinien und Auswirkungen, vollständige Funktionsprüfung und Dokumentation.

## Zusammenfassung

- Identifizieren, Theorie aufstellen, testen, planen, umsetzen, verifizieren, dokumentieren.
- Fragen Sie nach Änderungen und versuchen Sie, das Problem zu reproduzieren.
- Testen Sie jeweils eine Theorie; eskalieren Sie mit Belegen, wenn Sie nicht weiterkommen.
- Planen Sie Änderungen unter Berücksichtigung von Auswirkungen und Rückfalloption.
- Verifizieren Sie die Lösung mit dem Benutzer und dokumentieren Sie sie für die Wiederverwendung.
