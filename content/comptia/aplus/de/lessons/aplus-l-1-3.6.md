---
id: aplus-l-1-3.6
exam: aplus
lang: de
title: "Multifunktionsdrucker: Bereitstellung, Treiber, Freigabe und sichere Einstellungen"
summary: "Wie Sie Drucker und Multifunktionsgeräte über USB, Ethernet und WLAN installieren und freigeben, Treiber auswählen, Scan- und Druckeinstellungen konfigurieren sowie das Drucken mit Authentifizierung und Protokollierung absichern."
---

## Szenario

Eine Arztpraxis least einen neuen Multifunktionsdrucker (MFP) für den Empfangsbereich. Er druckt, kopiert, scannt an E-Mail und in einen freigegebenen Ordner und faxt Überweisungen. Die Praxismanagerin möchte, dass alle Mitarbeitenden von ihren PCs aus drucken können, Patientendokumente erst dann im Ausgabefach landen, wenn die richtige Person sie abholt, und Scans direkt im Ordner für Patientenakten gespeichert werden. Der alte Drucker war ein USB-Gerät an einem einzelnen PC, der eingeschaltet bleiben musste, damit andere drucken konnten.

## Was Sie wissen müssen

### Anschlussmöglichkeiten

- **USB**: direkt an einen Computer angeschlossen. Einfach, aber die Freigabe hängt von diesem PC ab.
- **Ethernet**: Der Drucker erhält eine IP-Adresse und bedient alle Clients. Ideal für Büros.
- **WLAN**: praktisch; kann sich mit dem Büro-WLAN verbinden oder **Wi-Fi Direct** für Gäste bereitstellen.
- **Bluetooth** und **NFC**: für mobiles Drucken bei einigen Modellen.
- **Cloud-Druck**: Dienste wie **Universal Print** reihen Druckaufträge in der Cloud ein, sodass Clients weder einen direkten Netzwerkpfad noch einen lokalen Druckserver benötigen.

Geben Sie Netzwerkdruckern eine **statische Adresse** oder eine **DHCP-Reservierung**, damit Clients den Drucker nicht verlieren, wenn sich seine Adresse ändert.

### Treiber und Drucksprachen

Der **Treiber** übersetzt Anwendungsausgaben in eine Sprache, die der Drucker versteht, meist **PCL** oder **PostScript**. Windows unterstützt bei vielen modernen Druckern außerdem treiberloses Drucken über IPP-basierte Protokolle. Nutzen Sie 64-Bit-Treiber für 64-Bit-Windows und bevorzugen Sie den Universaltreiber des Herstellers oder den integrierten Klassentreiber des Betriebssystems, um die Treiberverwaltung einfach zu halten.

### Freigabemodelle

- **Direktes IP-Drucken**: Jeder Client verbindet sich direkt mit der IP-Adresse des Druckers.
- **Druckserver**: Ein Windows-Server gibt den Drucker frei; Clients verbinden sich mit `\\printserver\Reception-MFP`. Zentrale Treiberverwaltung, Warteschlangen und Berechtigungen.
- **Cloud-Druck**: Der Drucker oder ein Connector registriert sich beim Cloud-Dienst; Benutzer drucken von überall aus, wo sie angemeldet sind.

### Geräteeinstellungen

Häufig konfigurierte Einstellungen: standardmäßiger **Duplexdruck** (beidseitig), Papierformate und **Fachzuweisungen**, **Ausrichtung**, Qualitäts- und Farbstandards (zum Beispiel standardmäßig Schwarz-Weiß zur Kostensenkung), **Sortierung (Collation)** sowie **Scan-Profile** (Ziel, Dateityp, Auflösung).

### Scan-Ziele

- **Scan-to-Email**: Der MFP sendet E-Mails über einen **SMTP**-Server. Erfordert Servername, Port (häufig 587 mit TLS) und Authentifizierung.
- **Scan-to-Folder**: Der MFP schreibt auf eine **SMB**-Freigabe mit einem Dienstkonto, das ausschließlich Schreibrechte für diesen Ordner besitzt.
- **Scan-to-Cloud**: Hersteller-Apps oder Connectoren zu Cloud-Speichern.

### Drucker absichern

Drucker verarbeiten sensible Dokumente und sind Netzwerkgeräte mit eigener Firmware.

| Maßnahme | Zweck |
|---|---|
| Standard-Admin-Passwort ändern, Firmware aktualisieren | Übernahme verhindern |
| Benutzerauthentifizierung (Ausweis, PIN) | Nachvollziehen, wer gedruckt hat |
| Sicheres (zurückgehaltenes) Drucken / Pull-Printing | Auftrag wird erst gedruckt, wenn die Person am Gerät steht |
| Audit-Protokolle | Nutzung und Dokumentenzugriffe nachverfolgen |
| Ungenutzte Protokolle deaktivieren (Telnet, FTP, SNMPv1) | Angriffsfläche verringern |
| Lokalen Speicher verschlüsseln, am Leasingende löschen | Gespeicherte Abbilder schützen |

### Mobiles Drucken und Gästedruck

Mitarbeitende mit Smartphones und Tablets müssen unter Umständen ebenfalls drucken. Die meisten modernen Drucker unterstützen **AirPrint** für Apple-Geräte und **Mopria** für Android, die beide Drucker im lokalen Netzwerk ohne Herstellertreiber finden. Die Erkennung nutzt Multicast (Bonjour/mDNS), das standardmäßig keine VLAN-Grenzen überschreitet; ein Drucker in einem anderen VLAN als die WLAN-Clients erscheint daher ohne mDNS-Gateway oder manuelle Adresse nicht. Für Besucher ermöglicht **Wi-Fi Direct** die direkte Verbindung zwischen Smartphone und Drucker ohne Beitritt zum Büronetzwerk; sichern Sie diese Funktion mit einer PIN ab oder deaktivieren Sie sie, falls Gäste nicht drucken sollen. Cloud-Druckdienste lösen dies anders: Benutzer drucken von überall in eine Cloud-Warteschlange und geben den Auftrag am Gerät per Ausweis oder PIN frei.

### Überwachung und Kostenkontrolle

Drucker melden Tonerstände, Seitenzahlen und Fehler über ihre Webseite sowie per **SNMP** an Überwachungstools. Richten Sie Benachrichtigungen für niedrigen Tonerstand und Papierstaus ein, damit der Helpdesk Verbrauchsmaterial ersetzen kann, bevor es Benutzern auffällt. Kontingente sowie Standardeinstellungen wie Duplex und Graustufen senken die Kosten, und eine benutzerbezogene Abrechnung zeigt, welche Abteilungen am meisten drucken.

## So funktioniert es in der Praxis

MFP bereitstellen:

```text
1. Unbox, remove tape, install toner, load paper; connect Ethernet
2. On the front panel, note the DHCP address; create a reservation 10.1.0.25
3. Browse to https://10.1.0.25, change admin password, update firmware
4. Disable Telnet, FTP, SNMPv1; set SNMPv3 if monitored
5. Configure SMTP: smtp.provider.example, port 587, TLS, service account
6. Configure scan to folder: \\fs01\scans\patients, account with write-only rights
7. Enable secure print with PIN release; set duplex and grayscale defaults
8. On the print server: add printer, port 10.1.0.25, install universal driver,
   share as "Reception-MFP", give Staff group print permission
9. Deploy to PCs through group policy or the cloud print service
10. Test: print, secure release, copy, scan to email, scan to folder, fax
```

Auf einem Client prüfen und den Drucker hinzufügen:

```text
PS> Add-Printer -ConnectionName "\\printserver01\Reception-MFP"
PS> Get-Printer | Select Name, DriverName, PortName
```

### Wartung und Leasingende

Notieren Sie Seriennummer, IP-Adresse, Treiberversion und das Enddatum des Leasingvertrags. Löschen Sie vor der Rückgabe eines geleasten MFPs dessen internen Speicher mithilfe der sicheren Löschfunktion des Herstellers und dokumentieren Sie dies im Ticket, da das Gerät Abbilder gescannter Patientendokumente enthalten kann.

Bitten Sie nach der Bereitstellung zwei oder drei Mitarbeitende, jede Funktion von ihren eigenen PCs und Smartphones aus zu testen, und legen Sie die Testergebnisse beim Geräteeintrag ab, damit die nächste Technikerin oder der nächste Techniker weiß, was am ersten Tag funktioniert hat.

## Häufige Fehler

- **Drucker ohne Reservierung auf DHCP belassen.** Clients verlieren die Verbindung nach einem Lease-Wechsel.
- **Ein Domänen-Admin-Konto für Scan-to-Folder verwenden.** Nutzen Sie ein dediziertes Konto mit Schreibzugriff auf genau eine Freigabe.
- **Unpassende Treiber.** Ein 32-Bit-Treiber lässt sich unter 64-Bit-Windows nicht laden; modellspezifische Treiber für jedes einzelne Gerät erschweren Updates.
- **Standardpasswörter und offene Protokolle.** Drucker sind häufige Einfallstore für Angreifer.
- **Die Festplatte am Leasingende vergessen.** Kopien sensibler Dokumente können sonst das Gebäude verlassen.

## Prüfungsschwerpunkt

- Drucker über USB, Ethernet und drahtlos installieren und verbinden sowie über einen Druckserver oder Cloud-Druck freigeben.
- Treiber auswählen und aktualisieren (PCL, PostScript, 64-Bit).
- Geräteeinstellungen konfigurieren: Duplex, Fächer, Qualität, Ausrichtung, Scan-Ziele.
- Drucker absichern: Authentifizierung, sichere Freigabe, Audit-Protokolle, Firmware und Protokolle.

## Zusammenfassung

- Netzwerkdrucker benötigen eine feste Adresse und einen verwalteten Treiber.
- Druckserver und Cloud-Druck zentralisieren Warteschlangen und Berechtigungen.
- Scan-to-Email nutzt SMTP; Scan-to-Folder nutzt SMB mit einem eingeschränkten Konto.
- Sicheres Drucken und Authentifizierung schützen vertrauliche Dokumente.
- Löschen Sie den internen Speicher, bevor Sie ein geleastes Gerät zurückgeben.
