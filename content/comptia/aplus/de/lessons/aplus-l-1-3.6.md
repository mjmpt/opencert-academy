---
id: aplus-l-1-3.6
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-3.6]
lang: de
title: "Multifunktionsdrucker: Bereitstellung, Treiber, Freigabe und sichere Einstellungen"
summary: "Wie Sie Drucker und Multifunktionsgeräte über USB, Ethernet und WLAN installieren und freigeben, Treiber auswählen, Scan- und Druckeinstellungen konfigurieren sowie das Drucken mit Authentifizierung und Protokollierung absichern."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/universal-print/fundamentals/universal-print-whatis
    title: "What is Universal Print (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["universal print"]
  - url: https://learn.microsoft.com/en-us/windows-hardware/drivers/print/
    title: "Printing (Windows drivers, Microsoft Learn)"
    checked: 2026-11-24
    expect: ["print"]
  - url: https://www.rfc-editor.org/rfc/rfc5321
    title: "RFC 5321 Simple Mail Transfer Protocol"
    checked: 2026-11-24
    expect: ["simple mail transfer protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Eine Arztpraxis least einen neuen Multifunktionsdrucker (MFP) für den Empfangsbereich. Er druckt, kopiert, scannt an E-Mail und in einen freigegebenen Ordner und faxt Überweisungen. Die Praxismanagerin möchte, dass alle Mitarbeitenden von ihren PCs aus drucken können, Patientendokumente erst dann im Ausgabefach landen, wenn die richtige Person sie abholt, und Scans direkt im Ordner für Patientenakten gespeichert werden. Der alte Drucker war ein USB-Gerät an einem einzelnen PC, der eingeschaltet bleiben musste, damit andere drucken konnten.
:::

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
1. Transportsicherungen entfernen, Toner und Papier einlegen, Ethernet anschließen
2. DHCP-Adresse am Bedienfeld ablesen und 10.1.0.25 reservieren
3. https://10.1.0.25 aufrufen, Administratorkennwort ändern und Firmware aktualisieren
4. Telnet, FTP und SNMPv1 deaktivieren. Bei Überwachung SNMPv3 einrichten
5. SMTP mit smtp.provider.example, Port 587, TLS und Dienstkonto einrichten
6. Scanziel \\fs01\scans\patients mit einem Konto mit reinen Schreibrechten einrichten
7. Sicheren Druck mit PIN-Freigabe aktivieren, Duplex und Graustufen voreinstellen
8. Drucker mit Anschluss 10.1.0.25 und Universaltreiber auf dem Druckserver einrichten
   Als "Reception-MFP" freigeben, Gruppe Staff zum Drucken berechtigen
9. Über Gruppenrichtlinie oder Cloud-Druckdienst verteilen
10. Druck, PIN-Freigabe, Kopieren, Scan an E-Mail und Ordner sowie Fax testen
```

Auf einem Client prüfen und den Drucker hinzufügen:

```text
PS> Add-Printer -ConnectionName "\\printserver01\Reception-MFP"
PS> Get-Printer | Select Name, DriverName, PortName
```

### Wartung und Leasingende

Notieren Sie Seriennummer, IP-Adresse, Treiberversion und das Enddatum des Leasingvertrags. Löschen Sie vor der Rückgabe eines geleasten MFPs dessen internen Speicher mithilfe der sicheren Löschfunktion des Herstellers und dokumentieren Sie dies im Ticket, da das Gerät Abbilder gescannter Patientendokumente enthalten kann.

Bitten Sie nach der Bereitstellung zwei oder drei Mitarbeitende, jede Funktion von ihren eigenen PCs und Smartphones aus zu testen, und legen Sie die Testergebnisse beim Geräteeintrag ab, damit die nächste Technikerin oder der nächste Techniker weiß, was am ersten Tag funktioniert hat.

### Fehler beim Scan oder Druck diagnostizieren

Trennen Sie Netzwerkpfad des Druckers, Warteschlange und Zielablauf. Erfassen Sie Client, Warteschlange, Zeitpunkt, genaue Fehlermeldung und ob andere Clients Aufträge senden können. Fallen alle aus, prüfen Sie Geräteadresse und Status. Betrifft es nur einen Client, vergleichen Sie Verbindung, Treiber und Berechtigungen. Ein erfolgreicher Ping beweist weder, dass die Warteschlange Aufträge annimmt, noch dass Fach- und Papiereinstellungen stimmen.

Prüfen Sie für den Scan-in-Ordner-Auftrag der Praxis Zielpfad und Dienstkonto anhand des Status oder Testergebnisses des MFP. Begrenzen Sie das Konto auf den vorgesehenen Ordner und bestätigen Sie, dass Freigabe- und Dateiberechtigungen den nötigen Schreibzugriff erlauben. Beheben Sie einen Authentifizierungsfehler nicht durch Hinterlegen von Domänenadministrator-Zugangsdaten im Gerät. Erreicht der Scan die Freigabe, ist aber im erwarteten Patientenordner nicht sichtbar, vergleichen Sie den konfigurierten Pfad mit dem tatsächlich verwendeten Ordner und erfassen Sie Dateiname und Zeitpunkt. Verfolgen Sie den Dokumentpfad durchgängig.

Erfassen Sie bei Scan-to-E-Mail SMTP-Host, Port, TLS-Einstellung, Authentifizierungsmodus und Gerätefehler. Ein Laptoptest beweist nicht, dass das MFP sich authentifizieren kann. Prüfen Sie, ob der Dienst das Einreichungsverfahren akzeptiert und Geräteuhr sowie Zugangsdaten aktuell sind. Nimmt der Server die Nachricht an, wird sie aber nicht zugestellt, prüfen Sie den Mailstatus statt die Druckernetzwerkkonfiguration zu ändern.

Testen Sie sichere Freigabe mit einer nicht vertraulichen Seite. Bestätigen Sie, dass der Auftrag zurückgehalten wird, der vorgesehene Benutzer ihn freigeben kann und ein anderer Benutzer nicht. Prüfen Sie Warteschlangenkonfiguration und Bedienfeld. Dokumentieren Sie Warteschlange, Benutzer, Ergebnis und Zeitpunkt ohne Patienteninhalte.

:::predict Das MFP meldet `Scan completed`, aber die Datei fehlt auf der Patientenfreigabe. Als Ziel ist `\\fs01\scans\patients\incoming` konfiguriert. Der MFP-Test bestätigt die Authentifizierung; das Testkonto kann in `\\fs01\scans\patients` eine Datei erstellen. Was ist als Nächstes sinnvoll?
Vergleichen Sie den konfigurierten Unterordnerpfad und den effektiven Schreibzugriff auf `incoming` mit dem tatsächlich erwarteten Ziel. Authentifizierung an der Freigabewurzel beweist keinen Zugriff auf einen Unterordner. Verwenden Sie eine harmlose Testdatei und bestätigen Sie deren Ablageort, bevor Sie Berechtigungen breit ändern.
:::

```oca-lab
{
  "id": "aplus-l-1-3-6-mfp-triage",
  "type": "branch",
  "title": "Den fehlenden Scan verfolgen",
  "prompt": "Folgen Sie den Hinweisen vom MFP zum vorgesehenen Ordner, bevor Sie Berechtigungen ändern.",
  "trademark": "Eigenständige Übung zur Fehlerdiagnose. Windows ist eine Marke der Microsoft Corporation. OpenCert Academy ist unabhängig von Microsoft.",
  "start": "submit",
  "nodes": {
    "submit": {
      "prompt": "Ein Testscan meldet Erfolg. Das MFP-Protokoll zeigt erfolgreiche Authentifizierung bei \\\\fs01\\scans\\patients, aber in incoming erscheint keine Datei.",
      "choices": [
        {
          "label": "Prüfen Sie Unterordner und testen Sie dort mit einer harmlosen Datei.",
          "verdict": "best",
          "outcome": "Die Fehlergrenze ist auf den angeforderten Ordner eingegrenzt.",
          "explain": "Authentifizierung an der Freigabe belegt weder, dass das verschachtelte Ziel korrekt ist, noch dass es beschreibbar ist.",
          "next": "result"
        },
        {
          "label": "Tauschen Sie sofort das Netzwerkkabel des MFP aus.",
          "verdict": "avoid",
          "outcome": "Die vorhandenen Hinweise werden dadurch nicht erklärt.",
          "explain": "Das Gerät hat die Freigabe erreicht und sich authentifiziert. Prüfen Sie zuerst Pfad und Schreibvorgang."
        }
      ]
    },
    "result": {
      "prompt": "Eine harmlose Testdatei erscheint in einem benachbarten Ordner statt in incoming.",
      "choices": [
        {
          "label": "Korrigieren Sie das Ziel auf den freigegebenen Ordner und wiederholen Sie den Test.",
          "verdict": "best",
          "outcome": "Der Test prüft nun den vorgesehenen Zustellpfad.",
          "explain": "Prüfen Sie den tatsächlichen Ordner und den Berechtigungsumfang. Lassen Sie anschließend Mitarbeitende bestätigen, dass die Datei am erwarteten Ort sichtbar ist."
        },
        {
          "label": "Geben Sie dem Dienstkonto Vollzugriff auf den gesamten Dateiserver.",
          "verdict": "avoid",
          "outcome": "Die Berechtigungsänderung ist weiter gefasst, als die Hinweise rechtfertigen.",
          "explain": "Ein Pfadfehler rechtfertigt keine Ausweitung der Kontoberechtigungen."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Drucker ohne Reservierung auf DHCP belassen.** Clients verlieren die Verbindung nach einem Lease-Wechsel.
- **Ein Domänen-Admin-Konto für Scan-to-Folder verwenden.** Nutzen Sie ein dediziertes Konto mit Schreibzugriff auf genau eine Freigabe.
- **Unpassende Treiber.** Ein 32-Bit-Treiber lässt sich unter 64-Bit-Windows nicht laden; modellspezifische Treiber für jedes einzelne Gerät erschweren Updates.
- **Standardpasswörter und offene Protokolle.** Drucker sind häufige Einfallstore für Angreifer.
- **Die Festplatte am Leasingende vergessen.** Kopien sensibler Dokumente können sonst das Gebäude verlassen.
:::

:::exam-lens Prüfungsschwerpunkt
- Drucker über USB, Ethernet und drahtlos installieren und verbinden sowie über einen Druckserver oder Cloud-Druck freigeben.
- Treiber auswählen und aktualisieren (PCL, PostScript, 64-Bit).
- Geräteeinstellungen konfigurieren: Duplex, Fächer, Qualität, Ausrichtung, Scan-Ziele.
- Drucker absichern: Authentifizierung, sichere Freigabe, Audit-Protokolle, Firmware und Protokolle.
:::

## Zusammenfassung

- Netzwerkdrucker benötigen eine feste Adresse und einen verwalteten Treiber.
- Druckserver und Cloud-Druck zentralisieren Warteschlangen und Berechtigungen.
- Scan-to-Email nutzt SMTP; Scan-to-Folder nutzt SMB mit einem eingeschränkten Konto.
- Sicheres Drucken und Authentifizierung schützen vertrauliche Dokumente.
- Löschen Sie den internen Speicher, bevor Sie ein geleastes Gerät zurückgeben.
