---
id: aplus-l-2-2.6
exam: aplus
lang: de
title: "Best Practices für die Arbeitsplatzsicherheit"
summary: "So härten Sie eine Arbeitsstation: Verschlüsselung ruhender Daten, starke Passwort- und Kontorichtlinien, Bildschirmsperren, Deaktivieren von AutoRun, Entfernen von Standardkonten, Patching, Endpunktschutz sowie die Gewohnheiten der Endbenutzer, die einen PC sicher halten."
---

## Szenario

Eine gemeinnützige Organisation erhält eine Förderung, die innerhalb von 60 Tagen „Arbeitsplatzsicherheit nach guter Praxis“ voraussetzt. Ihre 25 PCs haben keine Bildschirmsperre, ein geteiltes „office“-Konto auf drei Empfangs-PCs, Passwörter auf Haftnotizen, aktiviertes AutoPlay und mehrere PCs, die seit Monaten keine Updates mehr erhalten haben. Die Geschäftsführung bittet Sie um eine Checkliste, die Sie auf jeden PC anwenden und dem Team erklären können. Diese Lektion erstellt diese Checkliste.

## Was Sie wissen müssen

### Datenschutz

- **Ruhende Daten verschlüsseln**: BitLocker (Windows), FileVault (macOS), Geräteverschlüsselung auf Mobilgeräten. Speichern Sie Wiederherstellungsschlüssel zentral.
- **Sichern** Sie wichtige Daten auf verwaltetem Speicher und nicht nur auf dem lokalen Datenträger.
- Bewahren Sie sensible Dateien nicht in persönlichen Ordnern auf, die nicht gesichert werden.

### Konten und Passwörter

- **Ein Konto pro Person**: keine geteilten Konten, damit Aktionen nachvollziehbar bleiben.
- **Passwort-Best-Practices**: lange Passphrasen (Länge zählt mehr als Komplexität), eindeutig pro Dienst, gespeichert in einem Passwortmanager. Schreiben Sie Passwörter nicht auf Zettel. Verwenden Sie **MFA**, wo immer möglich.
- **Passwortrichtlinien**: Mindestlänge, Blockieren häufiger oder kompromittierter Passwörter, Kontosperrung nach wiederholten Fehlversuchen. Aktuelle Empfehlungen raten von erzwungenen regelmäßigen Passwortwechseln ab, sofern kein Verdacht auf Kompromittierung besteht.
- **Standardpasswörter ändern** auf allen Geräten und Anwendungen.
- **Standardkonten deaktivieren oder umbenennen** (Gastkonto deaktiviert; integriertes Administratorkonto deaktiviert oder umbenannt mit einem starken Passwort, das über ein Werkzeug wie LAPS verwaltet wird).
- **Least Privilege**: Alltagskonten sind Standardbenutzer.
- **Anmeldezeiten einschränken** für Konten, die gegebenenfalls nur während der Bürozeiten arbeiten sollen.
- **Kontoablauf** für Zeitarbeitskräfte und externe Dienstleister festlegen.

### Sitzungssicherheit

- **Bildschirmsperre** nach kurzer Leerlaufzeit (zum Beispiel 5 bis 10 Minuten) und **Sperren beim Verlassen** mit **Win + L**.
- **Bildschirmschoner-Passwort** oder Sperrbildschirm, der beim Aufwecken eine Anmeldung verlangt.
- **Zeitlimits (Timeouts)** für Remote- und Websitzungen.

### Geräteeinstellungen

- **AutoRun/AutoPlay deaktivieren** für Wechselmedien, damit angeschlossene Laufwerke keine Programme automatisch starten können.
- **Ungenutzte Dienste und Ports deaktivieren** (zum Beispiel SMB 1.0, Telnet-Client, nicht benötigte Remotedienste).
- **Firewall aktivieren** für alle Profile.
- **Endpunktschutz** mit Echtzeitschutz.
- **Patch-Management**: Betriebssystem, Browser, Treiber und Anwendungen nach festem Zeitplan aktualisieren.
- **Firmware-Updates** und **Firmware-Passwörter**, wo physischer Zugriff ein Risiko darstellt.
- **USB-Speichergeräte blockieren**, wo die Richtlinie dies verlangt.

### Vergleich: riskante Standardeinstellungen gegenüber gehärteten Einstellungen

| Bereich | Riskanter Standard oder Gewohnheit | Gehärtete Einstellung |
|---|---|---|
| Anmeldung | Geteiltes Konto, Haftnotizen | Individuelle Konten, Passwortmanager, MFA |
| Unbenutzter PC | Bleibt angemeldet und offen | Sperre nach 5 bis 10 Minuten; Win + L |
| Wechselmedien | AutoPlay führt Inhalte aus | AutoPlay aus; USB-Speicher gesteuert |
| Updates | Manuell, unregelmäßig | Automatisch, überwacht |
| Adminrechte | Benutzer sind Administratoren | Standardbenutzer; verwaltete Admin-Passwörter |
| Daten | Unverschlüsselte lokale Dateien | BitLocker; Dateien auf verwaltetem Speicher |

### Physische Sicherheit des Arbeitsplatzes

Zur Härtung gehört auch der Schreibtisch. Nutzen Sie **Kabelschlösser** für Laptops in gemeinsam genutzten Bereichen, **Blickschutzfolien** für Mitarbeitende, die in öffentlichen oder offenen Bereichen mit sensiblen Daten arbeiten, sowie eine **Clean-Desk-Richtlinie**, nach der Unterlagen und Wechselmedien am Ende des Arbeitstages weggeschlossen werden. Richten Sie Bildschirme so aus, dass Besucher nicht mitlesen können. Setzen Sie ein **Firmware-Passwort** auf Geräten an Orten, an denen jemand von USB starten könnte, und deaktivieren Sie in der Firmware das Starten von externen Medien, sofern die Richtlinie dies erlaubt.

### Entfernen, was nicht benötigt wird

Jedes installierte Programm und jeder laufende Dienst ist eine potenzielle Angriffsfläche. Entfernen Sie Testsoftware und alte Hilfsprogramme, die mit dem PC geliefert wurden, deinstallieren Sie unnötige Browser-Symbolleisten und Plug-ins und schalten Sie ungenutzte Windows-Funktionen ab. Ein kleinerer Softwarebestand lässt sich leichter patchen und betreuen und verringert die Zahl der Hersteller, deren Updates Sie verfolgen müssen.

## So funktioniert es in der Praxis

Die Baseline auf die PCs der gemeinnützigen Organisation anwenden:

```text
Richtlinie (Domänen-GPO oder MDM-Profil):
  - Passwort: mindestens 14 Zeichen, Prüfung auf geleakte Passwörter falls verfügbar, Sperrung nach 10 Versuchen
  - Interaktive Anmeldung: Inaktivitätslimit des Computers 600 Sekunden
  - AutoPlay: für alle Laufwerke deaktiviert
  - Windows Update: automatisch, Frist 7 Tage, Neustart außerhalb der Nutzungszeit
  - BitLocker: erforderlich; Schlüssel zentral hinterlegt
  - Defender: Echtzeitschutz ein, Manipulationsschutz ein
  - Lokales Admin-Passwort über LAPS verwaltet; Gastkonto deaktiviert
Empfangs-PCs:
  - Das geteilte „office“-Konto durch persönliche Konten und schnelle Benutzerumschaltung ersetzen
  - Windows Hello PIN für eine zügige Anmeldung anbieten
Mitarbeitende:
  - Passwortmanager einführen; Haftnotizen bei einem Rundgang an den Schreibtischen entfernen
  - 15-minütige Kurzschulung: Win + L, Phishing melden, warum geteilte Konten riskant sind
```

Einstellungen auf einem PC prüfen:

```text
PS> Get-BitLockerVolume | Select MountPoint, ProtectionStatus
PS> Get-MpComputerStatus | Select RealTimeProtectionEnabled, IsTamperProtected
PS> Get-LocalUser | Select Name, Enabled
```

### Fortschritt messen

Eine Förderauflage oder ein Audit erfordert Nachweise. Nutzen Sie die Compliance-Berichte des Verwaltungstools, um den Anteil der verschlüsselten, fristgerecht gepatchten und durch Endpunktschutz abgesicherten PCs zu belegen, und bewahren Sie Screenshots oder Exporte mit Datum auf. Prüfen Sie monatlich nach: Neue PCs und Ausnahmen weichen eine Baseline mit der Zeit auf, wenn niemand nachmisst. Standards wie die **CIS Controls** und CIS Benchmarks bieten eine anerkannte Prüfliste zum Abgleich.

Fassen Sie die Checkliste als einseitiges Dokument zusammen, fügen Sie es dem Förderbericht bei und verwenden Sie es jedes Mal erneut, wenn ein neuer PC in die Organisation aufgenommen wird. Eine Checkliste, die nur im Kopf eines Technikers existiert, verschwindet mit seinem Ausscheiden, und das nächste Audit beginnt dann wieder von vorn.

Überprüfen Sie die Checkliste einmal im Jahr anhand aktueller Empfehlungen wie den CIS Benchmarks für die eingesetzte Windows-Version und aktualisieren Sie sie, wenn die Organisation neue Werkzeuge wie einen neuen Passwortmanager oder ein MDM-Produkt einführt.

Bewahren Sie jede jährliche Fassung auf, damit Änderungen nachvollziehbar bleiben.

## Häufige Fehler

- **Geteilte Konten am Empfang oder an Verkaufstheken.** Nutzen Sie persönliche Konten mit schneller Umschaltung.
- **Lange Bildschirmsperrzeiten „aus Bequemlichkeit“.** Unbeaufsichtigte, angemeldete PCs sind leichte Ziele.
- **Erzwungene Passwortwechsel alle 30 Tage**, die zu vorhersagbaren Mustern führen. Bevorzugen Sie lange Passphrasen plus MFA.
- **Identisches lokales Admin-Passwort auf allen PCs.** Ein einziges Leck öffnet jedes Gerät; verwenden Sie LAPS.
- **Härtung ohne Information der Benutzer.** Erklären Sie Änderungen, sonst suchen sich Benutzer Umgehungswege.

## Prüfungsschwerpunkt

- Wenden Sie Verschlüsselung ruhender Daten und Datensicherungsverfahren an.
- Konfigurieren Sie Passwortrichtlinien, Kontosperrung, MFA, Änderungen an Standardkonten und Least Privilege.
- Konfigurieren Sie Bildschirmsperren, Timeouts sowie AutoRun/AutoPlay-Einstellungen.
- Halten Sie Systeme gepatcht, geschützt und mit deaktivierten unnötigen Diensten.

## Zusammenfassung

- Verschlüsseln Sie jede Arbeitsstation und hinterlegen Sie die Schlüssel.
- Eine Person, ein Konto; Standardbenutzer; MFA.
- Sperren Sie Bildschirme schnell; vermitteln Sie Win + L.
- Deaktivieren Sie AutoPlay und ungenutzte Dienste.
- Patchen Sie nach Zeitplan und messen Sie die Einhaltung.
