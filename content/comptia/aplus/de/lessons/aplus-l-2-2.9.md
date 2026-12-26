---
id: aplus-l-2-2.9
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-2.9]
lang: de
title: "SOHO-Netzwerke absichern"
summary: "So konfigurieren Sie einen Router und das WLAN für ein kleines Büro oder Homeoffice sicher: Firmware, Administrator-Anmeldedaten, Verschlüsselung, Gastnetzwerke, Firewall- und Porteinstellungen, UPnP, DHCP- und DNS-Auswahl, Inhaltsfilterung und physische Aufstellung."
origin: ai-draft
sources:
  - url: https://www.wi-fi.org/discover-wi-fi/security
    title: "Wi-Fi security, WPA3 (Wi-Fi Alliance)"
    checked: 2026-11-24
    expect: ["wpa3"]
  - url: https://www.nist.gov/itl/smallbusinesscyber
    title: "Small Business Cybersecurity Corner (NIST)"
    checked: 2026-11-24
    expect: ["small business"]
  - url: https://www.rfc-editor.org/rfc/rfc3022
    title: "RFC 3022 Traditional IP Network Address Translator (NAT)"
    checked: 2026-11-24
    expect: ["nat"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Ein familiengeführtes Reisebüro arbeitet aus einem umgebauten Wohnhaus. Der Internetrouter stammt von vor vier Jahren vom Internetanbieter: Das Admin-Passwort steht auf einem Aufkleber, das WLAN-Passwort wurde nie geändert, WPS ist eingeschaltet, die Fernverwaltung ist aktiv und eine Portweiterleitung leitet Datenverkehr an eine alte Webcam weiter. Ein Sicherheitsscan der Versicherung hat den Router beanstandet. Die Geschäftsleitung möchte das Problem heute beheben, ohne teure neue Hardware zu kaufen.
:::

## Was Sie wissen müssen

### Router und Firmware

- **Firmware**: auf die neueste Version aktualisieren; automatische Updates aktivieren, falls angeboten. Router ersetzen, die keine Updates mehr erhalten.
- **Administrator-Anmeldedaten**: Standardbenutzernamen (falls möglich) und Passwort in ein langes, eindeutiges Passwort ändern und in einem Passwortmanager speichern.
- **Fernverwaltung**: Administration über das Internet (WAN-Seite) abschalten. Lokal oder über die gesicherte App des Herstellers mit MFA verwalten.
- **Physische Aufstellung**: den Router an einem sicheren Ort platzieren, nicht in einem öffentlich zugänglichen Bereich, wo jemand die Reset-Taste drücken oder ein Kabel einstecken kann.

### WLAN-Einstellungen

- **Verschlüsselung**: WPA3-Personal oder der Übergangsmodus WPA2/WPA3 mit AES. Niemals WEP oder WPA/TKIP.
- **Passphrase**: lang und eindeutig; ändern, wenn Mitarbeitende ausscheiden.
- **SSID**: den Standardnamen ändern (der oft das Routermodell verrät); das Verstecken der SSID bringt kaum zusätzliche Sicherheit.
- **WPS**: ausschalten.
- **Gastnetzwerk**: separate SSID, Client-Isolation, kein Zugriff auf das Büro-LAN.
- **Sendeleistung**: reduzieren, falls das Signal weit über das Gebäude hinausreicht.

### Firewall und Ports

- Lassen Sie die **Firewall** des Routers aktiviert; sie blockiert dank NAT standardmäßig unaufgeforderten eingehenden Datenverkehr.
- Entfernen Sie nicht benötigte **Portweiterleitungen (Port Forwarding)**; jede Regel exponiert ein internes Gerät im Internet.
- Vermeiden Sie **DMZ-Host**-Einstellungen.
- **UPnP** ermöglicht es Geräten, automatisch Ports zu öffnen; deaktivieren Sie es, sofern kein konkreter Bedarf dokumentiert ist.
- Bevorzugen Sie ein **VPN** für den Fernzugriff auf das Büro.

### Adressierung, DNS und Filterung

- **DHCP**: den Adressbereich auf den tatsächlichen Bedarf begrenzen; **Reservierungen** für Drucker und NAS nutzen.
- **Statische IP-Adressen** für wichtige Geräte außerhalb des DHCP-Bereichs vergeben.
- **DNS**: den Router so einstellen, dass er einen seriösen filternden DNS-Dienst nutzt, um bekannte schädliche Domains zu blockieren.
- **Inhaltsfilterung** und Jugendschutzfunktionen bei Bedarf einsetzen.
- **MAC-Filterung**: leicht zu umgehen, für sich allein schwach.

### Weitere Einstellungen

- Nicht benötigte Dienste deaktivieren: Telnet, SSH vom WAN, FTP, SNMP mit Standard-Community-Strings.
- Protokollierung und, falls verfügbar, Warnmeldungen für neue Geräte einschalten.
- Den Standard-IP-Bereich nur ändern, wenn er zu Konflikten führt; er ist für sich genommen keine Sicherheitskontrolle.

### Kurzübersicht

| Einstellung | Unsicher | Sicher |
|---|---|---|
| Admin-Passwort | Standardwert auf Aufkleber | Lang, eindeutig, im Passwortmanager |
| Firmware | Veraltet | Aktuell, automatisches Update |
| Fernverwaltung | Ein | Aus |
| WLAN-Sicherheit | WPA2-TKIP oder offen | WPA3 oder WPA2/WPA3 mit AES |
| WPS | Ein | Aus |
| UPnP | Ein | Aus, sofern nicht benötigt |
| Portweiterleitungen | Viele, undokumentiert | Keine oder dokumentiert und eingeschränkt |
| Gast-WLAN | Selbes Netzwerk | Getrennt, isoliert |

### Netzwerktrennung in einem kleinen Büro

Auch kleine Büros profitieren von der Trennung des Datenverkehrs. Ein typisches Design nutzt drei Netzwerke: Mitarbeitendengeräte, Gäste und IoT-Geräte wie Kameras, Smart-TVs und Thermostate. Viele SOHO-Router bieten zumindest ein Gastnetzwerk; Small-Business-Router ergänzen VLANs und Firewall-Regeln dazwischen. Erlauben Sie IoT-Geräten nur die Verbindung zu den benötigten Cloud-Diensten und blockieren Sie ihren Zugriff auf das Mitarbeitendennetzwerk. Platzieren Sie den Drucker im Mitarbeitendennetzwerk oder erlauben Sie aus anderen Netzwerken nur Druckports. Eine Trennung begrenzt den Schaden, falls ein Gerät wie eine alte Kamera kompromittiert wird.

### Ein SOHO-Netzwerk überwachen

Prüfen Sie die Liste der verbundenen Geräte im Router einmal im Monat und gehen Sie unbekannten Einträgen nach. Schalten Sie Protokollierung und E-Mail-Warnungen ein, sofern der Router dies unterstützt, und prüfen Sie Hinweise auf Firmware-Updates. Führen Sie ein einfaches Dokument mit Routermodell, Firmware-Version, WLAN-Netzwerken, Reservierungen und dem Datum der letzten Passwortänderung, damit die nächste unterstützende Person den aktuellen Stand schnell überblickt.

## So funktioniert es in der Praxis

```text
1. Router-Konfiguration sichern (falls das Menü dies anbietet)
2. Firmware aktualisieren; neu starten
3. Admin-Passwort ändern; Fernverwaltung (WAN) deaktivieren
4. WLAN: WPA2/WPA3-Übergangsmodus, AES; neue Passphrase; SSID "Agency-Office"
5. WPS und UPnP deaktivieren
6. Portweiterleitung zur alten Webcam löschen; Webcam ersetzen oder ins Gast-/IoT-Netzwerk legen
7. Gastnetzwerk "Agency-Guest" mit Client-Isolation einrichten
8. DNS: filternden DNS-Dienst als Upstream-Resolver eintragen
9. DHCP: Bereich .100 bis .150; Reservierungen für Drucker und NAS
10. Alle Geräte mit der neuen Passphrase neu verbinden; Internet und Drucken testen
11. Versicherung um erneuten Scan bitten; Änderungen in einem kurzen Übergabedokument festhalten
```

Testen Sie von außen, ob auf dem alten weitergeleiteten Port nichts mehr antwortet, zum Beispiel über ein Smartphone im Mobilfunknetz oder über den Scan der Versicherung.

### Wann der Router ersetzt werden sollte

Ersetzen Sie Privatkunden- oder Anbieterrouter, die keine Firmware-Updates mehr erhalten, kein WPA3 unterstützen oder keinen Gastverkehr abtrennen können. Small-Business-Router mit VPN, VLAN-Unterstützung und zentraler Verwaltung kosten mehr, eignen sich aber für Büros mit mehreren Mitarbeitenden und vertraulichen Daten. Muss das Gerät des Internetanbieters bleiben, versetzen Sie es in den **Bridge-Modus** und schalten Sie Ihren eigenen Router dahinter, um doppeltes NAT zu vermeiden.

Geben Sie der Geschäftsleitung eine Kopie des Übergabedokuments und bewahren Sie das Admin-Passwort des Routers im Passwortmanager des Unternehmens auf, nicht auf einem Aufkleber. Planen Sie alle sechs Monate eine Überprüfung ein: Firmware, Portweiterleitungen, verbundene Geräte und WLAN-Passphrase. Eine zehnminütige Prüfung zweimal im Jahr verhindert, dass der Router wieder in den Zustand zurückfällt, den die Versicherung beanstandet hat.

Notieren Sie im Dokument außerdem die Support-Telefonnummer und die Kundennummer des Internetanbieters, da die WAN-Einstellungen des Routers nach einem Zurücksetzen auf Werkseinstellungen manchmal die Unterstützung des Anbieters erfordern.

Bewahren Sie es neben der Router-Dokumentation auf.

:::warning Häufige Fehler
- **Standard-Admin-Passwörter.** Angreifer probieren sie automatisiert aus.
- **Fernverwaltung aktiviert lassen.** Dadurch wird die Administrationsoberfläche im Internet sichtbar.
- **Alte Portweiterleitungen.** Jede ist eine offene Angriffsfläche; prüfen Sie sie regelmäßig.
- **WPS aktiviert lassen.**
- **Sich auf MAC-Filterung oder versteckte SSIDs als Sicherheit verlassen.**
:::

:::exam-lens Prüfungsschwerpunkt
- Einen SOHO-Router absichern: Firmware, Administrator-Anmeldedaten, Fernverwaltung, physische Aufstellung.
- WLAN-Sicherheit konfigurieren: Verschlüsselung, Passphrase, SSID, WPS, Gastnetzwerk.
- Firewall, Portweiterleitung, DMZ, UPnP und Inhaltsfilterung verwalten.
- DHCP-Reservierungen, statische IP-Adressen und DNS-Einstellungen konfigurieren.
:::

## Zusammenfassung

- Aktualisieren Sie zuerst die Firmware und ändern Sie die Standard-Anmeldedaten des Administrators.
- Nutzen Sie WPA3 oder WPA2/WPA3 mit AES; deaktivieren Sie WPS.
- Entfernen Sie Portweiterleitungen und UPnP; nutzen Sie für den Fernzugriff ein VPN.
- Isolieren Sie Gäste und IoT-Geräte.
- Ersetzen Sie Router, die keine Updates mehr erhalten.

## Routeränderung planen und prüfen

Notieren Sie vor Änderungen Modell, Firmware, Netzwerknamen, DHCP-Reservierungen und dokumentierte Weiterleitungen. Stellen Sie sicher, dass der ISP erreichbar ist, falls die Verbindung ausfällt. Sichern Sie eine Konfiguration nur geschützt, da sie Anmeldedaten enthalten kann. Vereinbaren Sie ein kurzes Wartungsfenster und informieren Sie Mitarbeitende über mögliche WLAN-Neuanmeldungen.

Entfernen Sie die alte Webcam-Weiterleitung nach Bestätigung mit der Eigentümerschaft. Deaktivieren Sie Fernverwaltung aus dem Internet, ändern Sie das Admin-Passwort und aktualisieren Sie die Firmware über das unterstützte Verfahren. Richten Sie passende WLAN-Verschlüsselung und eine neue Passphrase ein, deaktivieren Sie WPS und nutzen Sie bei Verfügbarkeit ein getrenntes Gastnetz mit Client-Isolation. Ändern Sie schrittweise und testen Sie nach jedem Abschnitt die erwartete Aufgabe. Prüfen Sie Abhängigkeiten, bevor Sie UPnP oder DHCP ändern.

Prüfen Sie Firmware und WLAN-Sicherheit in der Routerübersicht. Kontrollieren Sie Fernverwaltung und Weiterleitungen. Testen Sie mit einem Gastgerät Internetzugriff und die vorgesehene Isolation sowie mit einem Bürogerät Internet und Druck. Verwenden Sie für externe Prüfungen nur den genehmigten Scan im autorisierten Umfang.

### Worked Example: von der Versicherung gemeldete Webcam

Der Bericht nennt einen exponierten Dienst an der öffentlichen Adresse. In der Weiterleitungsliste steht die alte Webcam; die Eigentümerschaft bestätigt, dass sie ersetzt wurde. Dokumentieren Sie den vorherigen Zustand, entfernen Sie die überholte Weiterleitung und bestätigen Sie, dass Fernverwaltung deaktiviert ist. Nutzen Sie danach den genehmigten erneuten Scan der Versicherung. Bleibt der Befund bestehen, vergleichen Sie Dienst und Adresse mit der aktuellen Routerkonfiguration und wenden Sie sich an ISP oder Security-Kontakt. Richten Sie nicht auf Verdacht eine andere Weiterleitung ein.

Halten Sie Firmware, Netzwerknamen, Routerverantwortung, genehmigten Fernzugriff, Reservierungen und Prüftermin für die Übergabe fest. Planen Sie regelmäßige Kontrolle von Firmware, Geräten, Gastisolation und Weiterleitungen.

:::predict Die alte Webcam-Weiterleitung ist entfernt, der erneute Versicherungs-Scan meldet aber weiter einen exponierten Dienst. Welche Belege vergleichen Sie, bevor Sie eine weitere Routereinstellung ändern?
Vergleichen Sie gemeldete Adresse und Dienst mit aktuellen Weiterleitungen und Fernverwaltung. Bestätigen Sie, dass der Scan die aktuelle öffentliche Adresse des Büros prüft. Bei Abweichungen nutzen Sie autorisierten Support und raten keine neue Regel.
:::
