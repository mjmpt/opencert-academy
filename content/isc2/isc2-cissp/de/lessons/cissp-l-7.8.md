---
id: cissp-l-7.8
exam: isc2-cissp
lang: de
title: "Patch- und Schwachstellenmanagement implementieren und unterstützen"
summary: "Patch- und Schwachstellenmanagement als geplanter, risikobasierter, getesteter und gemessener Prozess: Asset-Inventar, Erkennung, Priorisierung, Testen, Bereitstellung, Verifizierung, Ausnahmen und Kennzahlen."
---

## Szenario

Die IT-Abteilung einer Universität patcht Windows-Desktops jeden Monat problemlos. Doch ein Audit zeigt an anderer Stelle ein anderes Bild: 30 Prozent der Linux-Server liegen mehr als ein Jahr zurück, bei der VPN-Appliance wurde sieben Wochen lang ein kritischer Fix übersehen, Laborinstrumente laufen mit einem Betriebssystem, das der Hersteller nicht mehr unterstützt, und niemand weiß, wer für das Patchen der von Forschungsgruppen erstellten Cloud-Datenbanken verantwortlich ist. Als eine kritische VPN-Schwachstelle weltweit aktiv ausgenutzt wird, fragt der CIO, wie schnell die Universität sicherstellen kann, dass jedes betroffene System behoben ist. Niemand kann darauf antworten. Die Aufgabe besteht darin, das Patchen von einer monatlichen Desktop-Routine in ein unternehmensweites Patch- und Schwachstellenmanagement-Programm zu überführen.

## Was Sie wissen müssen

### Schwachstellenmanagement und Patch-Management

**Schwachstellenmanagement** ist der kontinuierliche Prozess zur Identifizierung, Bewertung, Behandlung und Meldung von Schwachstellen in Systemen und Software. **Patch-Management** ist der Teilprozess, der Software-Updates beschafft, testet, bereitstellt und verifiziert. Nicht jede Schwachstelle hat einen Patch, und nicht jeder Patch behebt eine Sicherheitslücke, aber beide Prozesse greifen ineinander. NIST SP 800-40 Rev. 4 beschreibt Patchen als **präventive Wartung**, die geplant statt als Serie von Notfällen gehandhabt werden sollte.

### Der Zyklus

1. **Asset-Inventar**: Jedes System, seine Software, Version, den Verantwortlichen (Owner) und seine Bedeutung kennen. Patchen kann nicht abdecken, von dessen Existenz niemand weiß.
2. **Erkennung**: Schwachstellen durch Scanner, Herstellerhinweise, Abgleich des Software-Inventars, Threat Intelligence und Fehlerberichte finden.
3. **Priorisierung**: Entscheiden, was zuerst behoben werden muss.
4. **Testen**: Prüfen, ob der Patch wichtige Funktionen nicht beeinträchtigt, im Verhältnis zum Risiko.
5. **Bereitstellung**: Schrittweise ausrollen, wo möglich mithilfe von Automatisierung.
6. **Verifizierung**: Bestätigen, dass der Patch installiert und die Schwachstelle behoben ist, häufig durch einen erneuten Scan.
7. **Berichterstattung und Kennzahlen**: Abdeckung und Zeit bis zur Behebung verfolgen.

### Risikobasierte Priorisierung

Priorisieren Sie anhand des Schweregrads plus Kontext:

- technischer Schweregrad (zum Beispiel ein CVSS-Score);
- **bekannte Ausnutzung**: Wird die Schwachstelle aktiv ausgenutzt? Kataloge bekannter ausgenutzter Schwachstellen helfen hier weiter;
- **Exposition**: mit dem Internet verbunden oder intern;
- **Wichtigkeit des Assets**: Welche Daten und Dienste hängen davon ab;
- bereits vorhandene kompensierende Kontrollen.

Eine aktiv ausgenutzte Lücke auf einer mit dem Internet verbundenen VPN-Appliance hat Vorrang, sogar vor einer höher bewerteten Lücke auf einem isolierten System.

### Wartungsgruppen und Bereitstellungsringe

NIST SP 800-40 empfiehlt, Assets in **Wartungsgruppen** mit ähnlichen Merkmalen und Patching-Ansätzen einzuteilen, etwa verwaltete Desktops, Server, Netzwerkgeräte, Cloud-Dienste und Geräte, die nicht normal gepatcht werden können. Die Bereitstellung nutzt häufig **Ringe**: zuerst eine Pilotgruppe, dann breitere Gruppen, damit Probleme frühzeitig auffallen.

### Notfall-Patching

Einige Schwachstellen erfordern ein Handeln innerhalb von Tagen oder Stunden. Das Programm definiert einen **Notfallprozess**: wer entscheidet, wie das Testen verkürzt wird, welche Change-Genehmigungen gelten und wie kommuniziert wird. Notfall-Patching folgt dem Notfall-Änderungsprozess; es umgeht die Kontrolle nicht vollständig.

### Wenn Sie nicht patchen können

Manche Systeme können nicht schnell oder gar nicht gepatcht werden: medizinische und Laborinstrumente, die für ein bestimmtes Betriebssystem zertifiziert sind, industrielle Steuerungen, End-of-Life-Produkte. Optionen:

- **Mindern (Mitigate)**: Konfigurationen ändern, anfällige Funktionen deaktivieren;
- **Isolieren**: Netzwerksegmentierung, strenge Zugriffskontrollen;
- **Überwachen**: zusätzliche Erkennung rund um das System;
- **Ersetzen**: Ausmusterung planen und Budget dafür einplanen;
- **Akzeptieren**: eine dokumentierte Risikoakzeptanz mit einem Verantwortlichen und einem Ablaufdatum.

### Verantwortlichkeiten

Jedes Asset benötigt einen Verantwortlichen, der für das Patchen zuständig ist, einschließlich Cloud-Ressourcen, die außerhalb der zentralen IT erstellt wurden. Bei Cloud-Diensten entscheidet das Modell der geteilten Verantwortung, wer was patcht: Der Anbieter patcht die Plattform bei verwalteten Diensten, während der Kunde seine eigenen virtuellen Maschinen und Anwendungen patcht.

### Kennzahlen

| Kennzahl | Was sie zeigt |
|---|---|
| Abdeckung: gescannte und verwaltete Assets | Sichtbarkeitslücken |
| Mittlere Zeit bis zur Behebung, nach Schweregrad | Geschwindigkeit |
| Prozentsatz der fristgerecht behobenen Schwachstellen | Einhaltung der Service Levels |
| Anzahl überfälliger kritischer Schwachstellen | Aktuelle Risikoexposition |
| Anzahl aktiver Risikoausnahmen | Akzeptiertes, unbehandeltes Risiko |

### Software von Drittanbietern und Lieferkette

Viele Schwachstellen stecken in Komponenten, die die Organisation nicht selbst geschrieben hat: Bibliotheken in Anwendungen, Firmware in Netzwerkgeräten und von Anbietern installierte Agenten. Eine Software Bill of Materials (SBOM) listet die Komponenten eines Produkts auf und hilft bei der Frage "Sind wir betroffen?", wenn eine neue Lücke in einer beliebten Bibliothek veröffentlicht wird. Verträge mit Anbietern sollten festlegen, wie schnell sie Sicherheitsfixes liefern und wie sie Kunden benachrichtigen.

### Kommunikation mit Systemverantwortlichen

Patch-Programme sind erfolgreich, wenn Verantwortliche ihren Teil verstehen. Veröffentlichen Sie den Zeitplan der Wartungsfenster, erklären Sie, warum sich Fristen je nach Schweregrad unterscheiden, und geben Sie jedem Verantwortlichen eine einfache Übersicht seiner überfälligen Punkte. Eskalieren Sie Punkte, die überfällig bleiben, nach einer festen Regel an die Führungskraft des Verantwortlichen, nicht von Fall zu Fall, damit der Druck fair und vorhersehbar ist.

## So funktioniert es in der Praxis

### Das Programm der Universität

```text
Inventar: Agenten + Cloud-API-Erkennung; jeder Server und jede Cloud-Datenbank
  erhält einen Verantwortlichen (Forschungsgruppenleitung für Forschungssysteme)
Wartungsgruppen: Desktops | Linux-Server | Windows-Server | Netzwerk und VPN |
  Cloud-PaaS (vom Anbieter gepatcht) | Laborinstrumente (nicht patchbar)
Ziele: aktiv ausgenutzt + mit dem Internet verbunden: 72 Std. | kritisch: 14 Tage |
  hoch: 30 Tage | sonstige: nächster Zyklus
Ringe: Pilot mit IT-Personal (Tag 1) -> 10 % (Tag 3) -> alle (Tag 7) für Desktops;
  Test dann Produktion für Server
Notfall: CISO + Change Manager entscheiden; verkürzter Test; Notfall-Change-Datensatz
Laborinstrumente: separates VLAN, Zugriff nur von Instrumenten-PCs, Überwachung,
  Ersatzbudget beantragt; Risikoausnahmen laufen nach 12 Monaten ab
Verifizierung: wöchentliche authentifizierte Nachscans; Dashboard nach Verantwortlichen
```

### Die VPN-Frage beim nächsten Mal beantwortet

Wenn die nächste aktiv ausgenutzte VPN-Lücke auftaucht, listet das Inventar alle betroffenen Appliances in Minuten auf, der Notfallprozess wendet den Fix innerhalb von 48 Stunden an, und ein erneuter Scan bestätigt den Abschluss. Der CIO erhält eine einzige Antwort: alle betroffenen Systeme behoben, verifiziert, zu einem bestimmten Zeitpunkt.

## Häufige Fehler

- **Nur das patchen, was einfach ist.** Desktops werden gepatcht; Server, Netzwerkgeräte und Appliances fallen zurück.
- **Kein Inventar.** Unbekannte Assets bleiben für immer ungepatcht.
- **Nur nach dem Score priorisieren.** Bekannte Ausnutzung und Exposition wiegen schwerer.
- **Verifizierung überspringen.** Fehlgeschlagene Installationen lassen Systeme verwundbar, während Berichte "erledigt" melden.
- **Unpatchbare Systeme als Problem anderer behandeln.** Isolieren, überwachen und Ersatz planen.
- **Change Control für Notfälle umgehen.** Stattdessen einen schnellen, definierten Notfallpfad nutzen.

## Prüfungsschwerpunkt

- Die Schritte des Schwachstellen- und Patch-Managements beschreiben.
- Schwachstellen nach Risiko priorisieren, einschließlich bekannter Ausnutzung und Exposition.
- Testen, schrittweise Bereitstellung und Verifizierung erklären.
- Kompensierende Maßnahmen wählen, wenn Patchen nicht möglich ist.
- Nützliche Kennzahlen für das Programm identifizieren.

## Zusammenfassung

- Schwachstellenmanagement findet und behandelt Schwächen; Patch-Management stellt Fixes bereit.
- Ein genaues Asset-Inventar mit Verantwortlichen steht an erster Stelle.
- Priorisieren Sie nach Schweregrad, aktiver Ausnutzung, Exposition und Asset-Wert.
- Testen Sie im Verhältnis zum Risiko, stellen Sie in Ringen bereit und verifizieren Sie durch erneutes Scannen.
- Unpatchbare Systeme benötigen Isolierung, Überwachung, Ersatzpläne oder eine formale Risikoakzeptanz.
- Messen Sie Abdeckung und Zeit bis zur Behebung, nicht nur die Anzahl der Patches.
