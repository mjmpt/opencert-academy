---
id: aplus-l-2-4.3
exam: aplus
lang: de
title: "Methoden zur Datensicherung und Wiederherstellung für Arbeitsstationen"
summary: "Wie vollständige, inkrementelle, differenzielle und synthetische Sicherungen funktionieren, wie die 3-2-1-Regel und die Sicherungsrotation Daten schützen, wie Wiederherstellungen getestet werden und welche Werkzeuge Windows-, macOS- und Cloud-Daten sichern."
---

## Szenario

Ein kleines Architekturbüro verlor die Zeichnungen einer ganzen Woche, als ein Laptop aus einem Auto gestohlen wurde. Der Laptop „hatte Sicherungen“, doch diese lagen auf einer externen Festplatte in derselben Tasche. Zwei Monate später verschlüsselte Ransomware den Dateiserver, und auch die nächtliche Sicherung auf einem NAS wurde verschlüsselt, weil die NAS-Freigabe auf dem Server als Laufwerk eingebunden war. Die Partner fordern ein Sicherungskonzept, das wirklich funktioniert. Sie müssen Sicherungstypen, Speicherorte, Zeitpläne und Tests auswählen.

## Was Sie wissen müssen

### Sicherungstypen

| Typ | Was gesichert wird | Sicherungsgeschwindigkeit | Wiederherstellung |
|---|---|---|---|
| Vollständig (Full) | Alle ausgewählten Daten | Am langsamsten, größter Platzbedarf | Am einfachsten: ein einziger Sicherungssatz |
| Inkrementell | Änderungen seit der letzten Sicherung beliebigen Typs | Am schnellsten, geringster Platzbedarf | Benötigt die letzte Vollsicherung plus jede inkrementelle Sicherung seither |
| Differenziell | Änderungen seit der letzten Vollsicherung | Mittel; wächst jeden Tag | Benötigt die letzte Vollsicherung plus die neueste differenzielle Sicherung |
| Synthetisch vollständig | Eine neue Vollsicherung, die auf dem Sicherungssystem aus der letzten Vollsicherung und den inkrementellen Sicherungen erstellt wird | Schnell für den Client | Einfach, wie eine Vollsicherung |

**Image-basierte** Sicherungen erfassen einen gesamten Datenträger einschließlich Betriebssystem und Anwendungen für eine Bare-Metal-Wiederherstellung. **Dateibasierte** Sicherungen erfassen ausgewählte Dateien und Ordner.

### Die 3-2-1-Regel

Bewahren Sie mindestens **drei Kopien** der Daten auf, auf **zwei unterschiedlichen Medientypen oder Speicherarten**, mit **einer Kopie außerhalb des Standorts (Off-Site)**. Viele Organisationen ergänzen, dass eine Kopie **offline oder unveränderlich (immutable)** sein sollte (für eine festgelegte Zeit nicht änderbar oder löschbar), was vor Ransomware schützt.

### Rotationsschemata

- **Großvater-Vater-Sohn (GFS)**: tägliche (Sohn), wöchentliche (Vater) und monatliche (Großvater) Sicherungen, die unterschiedlich lange aufbewahrt werden.
- **Vor-Ort- und Off-Site-Kopien**: lokal für schnelle Wiederherstellungen, außerhalb des Standorts oder in der Cloud für Katastrophenfälle.
- **Aufbewahrungsfristen**, festgelegt durch geschäftliche und rechtliche Anforderungen.

### Wiederherstellungsziele

- **Recovery Point Objective (RPO)**: Wie viel Datenverlust akzeptabel ist (zum Beispiel höchstens 4 Stunden). Bestimmt die Sicherungshäufigkeit.
- **Recovery Time Objective (RTO)**: Wie schnell ein System wieder arbeitsfähig sein muss. Bestimmt das Sicherungsverfahren und den Wiederherstellungsprozess.

### Werkzeuge für Arbeitsstationen

- **Windows**: **Dateiversionsverlauf** (File History) sichert Benutzerordner auf ein externes Laufwerk oder Netzlaufwerk; **Windows-Sicherung** synchronisiert Ordner und Einstellungen in die Cloud; Systemabbild-Werkzeuge und Agenten von Drittanbietern sichern den gesamten Datenträger.
- **macOS**: **Time Machine** auf ein externes Laufwerk oder einen Netzwerkspeicher.
- **Cloud-Dateisynchronisierung** (OneDrive, Google Drive, iCloud) hält Kopien mit Versionsverlauf in der Cloud bereit, doch Synchronisierung ist keine vollständige Sicherung: Löschungen und Verschlüsselungen können ebenfalls synchronisiert werden, weshalb Versionsverlauf und Aufbewahrung entscheidend sind.
- **Business-Backup-Agenten** sichern PCs zentral mit Berichtsfunktion.

### Wiederherstellungen testen

Eine Sicherung, die noch nie wiederhergestellt wurde, ist eine Hoffnung, kein Plan. Testen Sie regelmäßig: Stellen Sie einzelne Dateien, ganze Ordner und mindestens einmal im Jahr ein komplettes System wieder her. Dokumentieren Sie, wie lange es gedauert hat und ob die Daten vollständig waren.

### Sicherheit der Sicherungen

Sicherungen enthalten alle Daten einer Organisation und benötigen daher denselben Schutz wie die Originale, oder noch mehr. Verschlüsseln Sie Sicherungen im Ruhezustand und bei der Übertragung, schützen Sie die Verschlüsselungsschlüssel getrennt, sichern Sie den Zugriff auf Sicherungskonsolen mit MFA ab und verwenden Sie separate Zugangsdaten für das Sicherungssystem, damit ein kompromittiertes Domänenkonto keine Sicherungen löschen kann. Überwachen Sie Sicherungsaufträge täglich: Ein fehlgeschlagener Auftrag, den wochenlang niemand bemerkt, wird häufig erst bei einer echten Wiederherstellung entdeckt. Viele Sicherungswerkzeuge senden täglich eine Zusammenfassung per E-Mail; legen Sie eine Person fest, die sie liest und für jeden Fehler ein Ticket eröffnet.

## So funktioniert es in der Praxis

Der neue Plan des Büros:

```text
Laptops (12):
  - Dateien im verwalteten Cloud-Speicher (Ordnerumleitung); Versionsverlauf 90 Tage
  - Business-Backup-Agent: tägliche inkrementelle Sicherung in Cloud-Backup-Dienst, 1 Jahr Aufbewahrung
  - BitLocker aktiv (Diebstahlschutz)
Dateiserver:
  - Nächtliche inkrementelle + wöchentliche synthetische Vollsicherung auf das NAS (lokal, schnelle Wiederherstellung)
  - NAS repliziert in unveränderlichen Cloud-Speicher (30-Tage-Sperre) = Off-Site, resistent gegen Ransomware
  - NAS-Freigabe NICHT als Laufwerk auf dem Server eingebunden; Sicherungskonto getrennt von Domänen-Admins
  - Monatliche Vollsicherung auf ein Offline-Laufwerk im Tresor der Partner
Zeitplan und Ziele:
  - RPO 24 Stunden für Laptops, 24 Stunden für Server; RTO 1 Tag für Server
Tests:
  - Monatlich: 5 zufällige Dateien wiederherstellen; vierteljährlich: ein Laptop-Image auf ein Ersatzgerät wiederherstellen;
    jährlich: vollständige Serverwiederherstellung in eine VM; Zeiten im DR-Protokoll festhalten
```

Auf einem Windows-PC gehört bei jedem Besuch am Arbeitsplatz ein kurzer Blick auf den Dateiversionsverlauf oder den Status des Backup-Agenten dazu. Unter macOS zeigt Time Machine das Datum der letzten Sicherung im Menü oder in den Einstellungen an.

### Sicher wiederherstellen nach Ransomware

Stellen Sie vor der Wiederherstellung sicher, dass die Bedrohung entfernt wurde: Setzen Sie betroffene Systeme neu auf oder bereinigen Sie sie und setzen Sie kompromittierte Zugangsdaten zurück, da die wiederhergestellten Daten sonst erneut verschlüsselt werden können. Stellen Sie aus einer Sicherung wieder her, die **vor** Beginn der Infektion erstellt wurde, und prüfen Sie zuerst einige Dateien. Stellen Sie die wichtigsten Daten gemäß Absprache mit der Geschäftsleitung zuerst wieder her.

### Auswählen, was gesichert wird

Nicht alles benötigt denselben Schutz. Geschäftsdaten auf Servern und in Cloud-Diensten brauchen häufige Sicherungen und lange Aufbewahrungsfristen. Benutzer-Laptops benötigen Schutz für Dateien, die noch nicht im verwalteten Cloud-Speicher liegen; die Umleitung von Dokumente und Desktop in den Cloud-Speicher verringert den lokalen Sicherungsbedarf. Betriebssystem und Anwendungen auf Standard-Laptops lassen sich oft schneller über ein Abbild oder ein Verwaltungswerkzeug neu aufsetzen als wiederherstellen, sodass eine dateibasierte Sicherung plus Neuaufbauprozess ausreicht. Server, Fachanwendungsdatenbanken und spezielle Arbeitsstationen (etwa ein PC für ein Laborgerät) benötigen unter Umständen Image-basierte Sicherungen. Halten Sie diese Entscheidungen in einer kurzen Sicherungsrichtlinie mit RPO, RTO und Aufbewahrung je Systemtyp fest und prüfen Sie sie einmal jährlich mit den Fachverantwortlichen.

Bewahren Sie die Richtlinie zusammen mit dem Notfallwiederherstellungsplan (DR-Plan) auf und verlinken Sie sie in der Dokumentation jedes Systems.

## Häufige Fehler

- **Sicherungen zusammen mit dem Original aufbewahren** (dieselbe Tasche, dasselbe Gebäude, dieselbe eingebundene Freigabe).
- **Synchronisierung als Sicherung behandeln.** Gelöschte oder verschlüsselte Dateien werden ebenfalls synchronisiert.
- **Wiederherstellungen nie testen.**
- **Sicherungskonten mit denselben Zugangsdaten wie Domänen-Admins.** Angreifer können Sicherungen löschen.
- **Kein Aufbewahrungsplan**, sodass alte Versionen fehlen, wenn Sie sie brauchen.

## Prüfungsschwerpunkt

- Vergleichen Sie vollständige, inkrementelle, differenzielle und synthetische Sicherungen sowie die Funktionsweise der jeweiligen Wiederherstellung.
- Wenden Sie die 3-2-1-Regel, Vor-Ort- und Off-Site-Speicherung sowie Rotationsschemata wie GFS an.
- Erklären Sie RPO und RTO.
- Wählen Sie Sicherungswerkzeuge für Arbeitsstationen aus und testen Sie Wiederherstellungen.

## Zusammenfassung

- Vollständige, inkrementelle, differenzielle und synthetische Sicherungen wägen Geschwindigkeit gegen Einfachheit der Wiederherstellung ab.
- Befolgen Sie 3-2-1 mit mindestens einer Offline- oder unveränderlichen Kopie.
- RPO bestimmt die Häufigkeit; RTO bestimmt die Wiederherstellungsgeschwindigkeit.
- Synchronisierung ist keine Sicherung; prüfen Sie Versionsverlauf und Aufbewahrung.
- Testen Sie Wiederherstellungen regelmäßig und dokumentieren Sie die Ergebnisse.
