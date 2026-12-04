---
id: cc-l-5.2
exam: isc2-cc
lang: de
title: "Sicherheitsbetrieb: Härtung, Patching, Konfigurations- und Änderungsmanagement sowie Protokollierung"
summary: "Die tägliche Arbeit, die Systeme sicher hält: Härtung mit sicheren Baselines, Patch-Management, Konfigurations- und Änderungsmanagement sowie das Erfassen, Schützen und Prüfen von Protokollen, zusammengeführt in einem SIEM."
---

## Szenario

Ein Logistikunternehmen wird über eine VPN-Appliance mit einer bekannten kritischen Schwachstelle von Ransomware getroffen. Der Patch war bereits seit sieben Wochen verfügbar. Bei der Untersuchung stellt das Team fest, dass niemand wusste, welche Firmware auf der Appliance lief, ein Kollege ihre Administratoreinstellungen ohne Ticket geändert hatte und die Protokolle der Appliance nach 24 Stunden überschrieben wurden, sodass die ersten Tage des Angriffs verloren gingen. Die neue Leitung für den Sicherheitsbetrieb wird beauftragt, die Grundlagen in Ordnung zu bringen, damit der nächste Angriff entweder gestoppt oder sichtbar wird.

## Was Sie wissen müssen

### Härtung

**Härtung (Hardening)** verkleinert die **Angriffsfläche** eines Systems, also die Gesamtheit der Wege, über die ein Angreifer eindringen könnte. Typische Schritte:

- **Nicht benötigte Dienste, Ports, Software und Konten** entfernen oder deaktivieren.
- **Standardpasswörter** und Standardeinstellungen ändern.
- **Sichere Konfigurationseinstellungen** anwenden, etwa veraltete Protokolle (SMBv1, TLS 1.0) deaktivieren und Host-Firewalls aktivieren.
- Administrativen Zugriff begrenzen und separate Administratorkonten verwenden.
- Protokollierung und Zeitsynchronisation aktivieren.

Organisationen definieren **sichere Baselines**: dokumentierte Mindestkonfigurationen für jeden Systemtyp. Branchen-Benchmarks und Sicherheitsleitfäden der Hersteller helfen beim Aufbau. Neue Systeme werden auf Grundlage der Baseline bereitgestellt, häufig über Vorlagen oder Images.

### Patch-Management

**Patch-Management** ist der Prozess zum Identifizieren, Beschaffen, Testen, Installieren und Überprüfen von Patches (Updates, die Schwachstellen schließen oder Funktionen ergänzen). Ein typischer Ablauf:

1. **Inventar**: Jedes System und seine Softwareversionen kennen.
2. **Überwachen** von Herstellerhinweisen und Schwachstellen-Feeds.
3. **Bewerten und priorisieren** nach Schweregrad, Erreichbarkeit (Systeme mit Internetzugang zuerst) und bekannter Ausnutzung.
4. **Testen** in einer Nicht-Produktionsumgebung, wo immer möglich.
5. **Ausrollen** in einem geplanten Zeitfenster und in Phasen.
6. **Überprüfen**, ob der Patch installiert wurde, häufig mit einem Schwachstellenscan.
7. **Dokumentieren** und Ausnahmen verwalten.

Kritische Patches für aus dem Internet erreichbare Systeme, insbesondere bei aktiver Ausnutzung, erfordern oft eine **Notfalländerung (Emergency Change)** innerhalb von Tagen oder Stunden. Kann ein Patch nicht eingespielt werden, setzen Sie **kompensierende Kontrollen** ein, etwa Zugriffseinschränkungen, während eine dauerhafte Lösung geplant wird.

### Konfigurationsmanagement

**Konfigurationsmanagement** hält Systeme über ihre gesamte Lebensdauer in einem bekannten, genehmigten Zustand. Es umfasst:

- Eine **Konfigurations-Baseline** für jedes System.
- Eine **Configuration Management Database (CMDB)** oder ein Inventar mit Hardware, Software, Versionen und Verantwortlichen.
- **Drift-Erkennung**: Tools vergleichen die tatsächlichen Einstellungen mit der Baseline und melden Abweichungen.

### Änderungsmanagement

**Änderungsmanagement (Change Management)** steuert, wie Änderungen an Systemen beantragt, bewertet, genehmigt, umgesetzt und überprüft werden, damit Änderungen weder Ausfälle noch Sicherheitslücken verursachen. Typische Schritte:

1. **Antrag** mit Beschreibung, Begründung und Plan.
2. **Auswirkungs- und Risikobewertung**, einschließlich der Sicherheitsauswirkungen.
3. **Genehmigung** durch die zuständige Stelle, bei größeren Änderungen oft durch ein **Change Advisory Board (CAB)**.
4. **Tests** und ein **Rollback-Plan**.
5. **Umsetzung** in einem geplanten Wartungsfenster.
6. **Überprüfung und Dokumentation**, inklusive Aktualisierung der Baseline.

Arten von Änderungen: **Standardänderungen** (vorab genehmigt, geringes Risiko, Routine), **normale Änderungen** (erfordern Bewertung und Genehmigung) und **Notfalländerungen** (dringende Korrekturen mit schneller Genehmigung und anschließender Dokumentation). Nicht autorisierte Änderungen sind selbst Sicherheitsereignisse.

### Protokollierung und Überwachung

**Protokolle (Logs)** zeichnen Ereignisse auf: Anmeldungen, Fehlversuche, Berechtigungsänderungen, Konfigurationsänderungen, Netzwerkverbindungen und Anwendungsfehler. **Log-Management** umfasst Erzeugung, Übertragung, Speicherung, Analyse und Entsorgung von Protokollen. Bewährte Praxis:

- Die relevanten Ereignisse protokollieren (Authentifizierung, Administratoraktionen, Alarme von Sicherheitstools).
- **Zeit synchronisieren** über alle Systeme hinweg (NTP), damit Ereignisse korreliert werden können.
- **Zentralisieren** von Protokollen außerhalb des Quellsystems, damit Angreifer sie nicht einfach löschen können.
- **Integrität schützen** durch Zugriffskontrolle und bei Bedarf einmalig beschreibbaren Speicher.
- **Aufbewahren** von Protokollen über einen ausreichend langen Zeitraum für Untersuchungen und gesetzliche Pflichten.
- **Prüfen** der Protokolle, sowohl automatisiert als auch durch Mitarbeitende.

Ein **SIEM (Security Information and Event Management)** sammelt Protokolle aus vielen Quellen, normalisiert sie, korreliert Ereignisse, löst Alarme aus und unterstützt Untersuchungen. Viele SIEMs ergänzen **SOAR**-Funktionen, um Reaktionsschritte zu automatisieren.

### Weitere tägliche Betriebsaufgaben

- **Schwachstellenscans** nach festem Zeitplan (im Abschnitt Sicherheitstests behandelt).
- Verwaltung von **Endpoint Protection**.
- **Backup**-Prüfungen und Wiederherstellungstests.
- **Kontoüberprüfungen** und Entfernen veralteter Konten.

### Die Überwachung selbst überwachen

Sicherheitstools können unbemerkt ausfallen. Ein Agent sendet keine Protokolle mehr, ein Scanner verliert seine Zugangsdaten oder eine SIEM-Regel funktioniert nach einem Update nicht mehr. Gute Betriebsteams überwachen den Zustand ihrer eigenen Werkzeuge: Alarme, wenn eine Protokollquelle länger als eine Stunde verstummt, ein wöchentlicher Bericht zur Scanner-Abdeckung und eine Prüfung, ob jeder neue Server im SIEM erscheint. Angreifer versuchen oft schon früh, die Protokollierung zu deaktivieren, sodass eine plötzlich verstummende Protokollquelle selbst ein Hinweis auf einen Vorfall sein kann.

## So funktioniert es in der Praxis

Das Programm der Leitung für den Sicherheitsbetrieb:

```text
Inventar: CMDB aller Server, Netzwerkgeräte, Appliances und Firmware-Versionen
Härtung: Baseline je Systemtyp (Windows Server, Linux, Netzwerk-Appliance)
  - Standardwerte geändert, ungenutzte Dienste aus, Admin-Zugriff nur über Jump-Host
  - Wöchentliche Drift-Prüfung; Alarme an den Verantwortlichen
Patching-SLAs
  - Kritisch + aus dem Internet erreichbar oder aktiv ausgenutzt: 72 Stunden (Notfalländerung)
  - Kritisch intern: 14 Tage; Hoch: 30 Tage; übrige: nächster monatlicher Zyklus
  - Überprüfungsscan nach jedem Zyklus; Ausnahmen erfordern kompensierende Kontrolle
Änderungsmanagement
  - Alle Konfigurationsänderungen über Tickets; wöchentliches CAB; Standardänderungen vorab genehmigt
  - Nicht autorisierte Änderung durch Drift-Tool erkannt = Sicherheitsvorfall
Protokollierung
  - Alle Appliances, Server und Identitätssysteme senden Logs an das SIEM
  - NTP auf jedem Gerät; 13 Monate Aufbewahrung; Admins können Logs nicht löschen
  - SIEM-Alarme: VPN-Anmeldungen aus neuen Ländern, Admin-Änderungen außerhalb von Wartungsfenstern
```

### Was sich geändert hätte

Mit dem Inventar wäre die verwundbare VPN-Appliance samt Firmware-Version gelistet gewesen. Der Sicherheitshinweis hätte darauf gepasst, und als aus dem Internet erreichbares Gerät mit bekanntem Exploit wäre sie innerhalb von 72 Stunden gepatcht worden. Ihre Administratoränderung hätte ein Ticket erfordert, und das Drift-Tool hätte die nicht autorisierte Änderung gemeldet. Ihre Protokolle wären über ein Jahr lang im SIEM gespeichert gewesen statt nur 24 Stunden.

### Erste Ergebnisse

Nach zwei Monaten sinkt die Zeit bis zum Patchen kritischer, aus dem Internet erreichbarer Schwachstellen von 49 Tagen auf 3 Tage. Das Drift-Tool entdeckt 12 Server mit veralteten TLS-Einstellungen, die über Standardänderungen behoben werden.

## Häufige Fehler

- **Kein vollständiges Inventar**, sodass bestimmte Systeme nie gepatcht werden.
- **Patchen ohne Überprüfung** der tatsächlichen Installation.
- **Notfalländerungen ohne nachträgliche Dokumentation.**
- **Protokolle nur lokal auf dem Gerät speichern**, wo Angreifer sie löschen können.
- **Protokolle sammeln, die niemand prüft.**

## Prüfungsschwerpunkt

- Härtung und sichere Baselines beschreiben.
- Den Patch-Management-Prozess und die Priorisierung beschreiben.
- Konfigurationsmanagement und Drift-Erkennung erklären.
- Schritte und Arten des Änderungsmanagements beschreiben.
- Bewährte Praktiken im Log-Management und die Rolle eines SIEM erklären.

## Zusammenfassung

- Härtung verkleinert die Angriffsfläche mithilfe sicherer Baselines.
- Patch-Management erfordert Inventar, Priorisierung, Tests, Ausrollen und Überprüfung.
- Konfigurationsmanagement hält Systeme auf einer genehmigten Baseline.
- Änderungsmanagement bewertet, genehmigt und dokumentiert Änderungen.
- Zentrale, zeitsynchronisierte und geschützte Protokolle speisen ein SIEM zur Erkennung und Untersuchung.
