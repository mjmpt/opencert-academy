---
id: aplus-l-2-2.2
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-2.2]
lang: de
title: "Drahtlose Sicherheitsprotokolle und Authentifizierungsmethoden"
summary: "Wie sich WPA2 und WPA3 vergleichen, worin der Unterschied zwischen Personal-Modus (Pre-Shared Key) und Enterprise-Modus (802.1X mit RADIUS) liegt und wie RADIUS, TACACS+, Kerberos und MFA in der Netzwerkauthentifizierung zusammenspielen."
origin: ai-draft
sources:
  - url: https://www.wi-fi.org/discover-wi-fi/security
    title: "Wi-Fi security, WPA3 (Wi-Fi Alliance)"
    checked: 2026-11-24
    expect: ["wpa3"]
  - url: https://www.rfc-editor.org/rfc/rfc2865
    title: "RFC 2865 Remote Authentication Dial In User Service (RADIUS)"
    checked: 2026-11-24
    expect: ["radius"]
  - url: https://www.rfc-editor.org/rfc/rfc4120
    title: "RFC 4120 The Kerberos Network Authentication Service (V5)"
    checked: 2026-11-24
    expect: ["kerberos"]
  - url: https://csrc.nist.gov/pubs/sp/800/153/final
    title: "NIST SP 800-153 Guidelines for Securing Wireless Local Area Networks"
    checked: 2026-11-24
    expect: ["wireless"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Das WLAN einer Anwaltskanzlei nutzt ein einziges Passwort, das vor fünf Jahren festgelegt wurde und jedem ehemaligen Mitarbeiter, Praktikanten und Besucher bekannt ist. Der Laptop eines Partners verband sich zudem automatisch mit einem Café-Netzwerk, das genauso hieß wie das Kanzlei-WLAN. Der geschäftsführende Partner möchte ein WLAN, dem nur aktuelle Mitarbeitende beitreten können und bei dem der Zugriff sofort endet, sobald jemand ausscheidet. Sie müssen Optionen für die WLAN-Sicherheit und die dahinterliegenden Authentifizierungssysteme vergleichen.
:::

## Was Sie wissen müssen

### WLAN-Verschlüsselungsprotokolle

| Protokoll | Verschlüsselung | Status |
|---|---|---|
| WEP | RC4 | Gebrochen; niemals verwenden |
| WPA | TKIP | Veraltet; nicht verwenden |
| WPA2 | AES (CCMP) | Weit verbreitet; sicher mit starker Passphrase oder 802.1X |
| WPA3 | AES (GCMP/CCMP) mit SAE | Aktueller Standard; stärkerer Schutz |

**Verbesserungen bei WPA3**:

- **SAE (Simultaneous Authentication of Equals)** ersetzt den WPA2-Pre-Shared-Key-Handshake im Personal-Modus. Es widersteht Offline-Passwortrateangriffen auf mitgeschnittene Handshakes und bietet Forward Secrecy.
- **Protected Management Frames** sind vorgeschrieben, was bestimmte Deauthentifizierungsangriffe stoppt.
- **WPA3-Enterprise** bietet einen optionalen 192-Bit-Sicherheitsmodus für sensible Umgebungen.
- **Wi-Fi Enhanced Open** (OWE) verschlüsselt offene Netze wie Gäste-Hotspots ohne Passwort.

Der **WPA2/WPA3-Übergangsmodus** ermöglicht es älteren Geräten, sich per WPA2 zu verbinden, während neuere Geräte WPA3 nutzen.

### Personal-Modus im Vergleich zum Enterprise-Modus

- **Personal (PSK oder SAE)**: Alle nutzen dieselbe Passphrase. Einfach einzurichten, aber Sie können niemandem einzeln den Zugriff entziehen, ohne das Passwort für alle zu ändern.
- **Enterprise (802.1X)**: Jeder Benutzer und jedes Gerät authentifiziert sich individuell mit Zugangsdaten oder Zertifikaten. Der Access Point leitet die Authentifizierung an einen **RADIUS**-Server weiter, der den Benutzer im Verzeichnis prüft. Wird ein Benutzer aus dem Verzeichnis entfernt, entfällt sofort sein WLAN-Zugriff.

**802.1X** kennt drei Rollen: den **Supplicant** (Client-Gerät), den **Authenticator** (Access Point oder Switch) und den **Authentication Server** (RADIUS). Es steuert auch kabelgebundene Switch-Ports.

### Authentifizierungssysteme

- **RADIUS**: ein AAA-Protokoll für WLAN-, VPN- und Netzwerkgeräte-Anmeldungen. Verwendet UDP; verschlüsselt nur das Passwort in der Anfrage.
- **TACACS+**: ein AAA-Protokoll hauptsächlich für Administrator-Anmeldungen an Netzwerkgeräten. Verwendet TCP, verschlüsselt die gesamte Nutzlast und trennt Authentifizierung, Autorisierung und Accounting, was eine Autorisierung pro Befehl erlaubt.
- **Kerberos**: die ticketbasierte Authentifizierung von Active Directory. Benutzer erhalten bei der Anmeldung ein Ticket-Granting-Ticket und anschließend Servicetickets für Ressourcen, sodass Passwörter nicht über das Netzwerk gesendet werden. Erfordert synchronisierte Uhren.
- **MFA** lässt sich über den RADIUS-Server oder Identity Provider bei VPN- und WLAN-Anmeldungen ergänzen.

### Vergleich

| System | Transport | Typischer Einsatz | Verschlüsselung |
|---|---|---|---|
| RADIUS | UDP | WLAN 802.1X, VPN | Nur Passwort |
| TACACS+ | TCP | Administratorzugriff auf Netzwerkgeräte | Gesamte Nutzlast |
| Kerberos | UDP/TCP 88 | Domänenanmeldung und Dienste | Tickets |

### Weitere WLAN-Härtung

- Schalten Sie **WPS** aus.
- Verwenden Sie für jedes PSK-Netzwerk eine starke, eindeutige Passphrase und ändern Sie diese, wenn Mitarbeitende ausscheiden.
- Trennen Sie das Gäste-WLAN mit Client-Isolation ab.
- Konfigurieren Sie Clients so, dass sie das Zertifikat des RADIUS-Servers prüfen, damit sie keine Zugangsdaten an gefälschte Access Points senden.
- Deaktivieren Sie auf Firmengeräten das automatische Verbinden mit offenen oder nicht vertrauenswürdigen Netzen.

### Captive Portals und Gastzugriff

Hotels, Cafés und viele Büros nutzen ein **Captive Portal** für Gäste: Das Gerät verbindet sich mit dem WLAN, und die erste Webanfrage wird auf eine Seite umgeleitet, auf der der Gast Nutzungsbedingungen akzeptiert, einen Code eingibt oder sich anmeldet. Captive Portals steuern, wer das Netz wie lange nutzt, verschlüsseln den Datenverkehr aber nicht von sich aus; kombinieren Sie sie mit WPA3 oder Enhanced Open. Unternehmens-Gästenetze geben häufig Tagescodes am Empfang aus oder nutzen Sponsorenkonten, die ein Mitarbeiter freigibt.

### MAC-Filterung und versteckte SSIDs

**MAC-Adressfilterung** lässt nur gelistete Geräteadressen beitreten, und das **Verbergen der SSID** verhindert, dass der Netzwerkname in Auswahllisten erscheint. Beides bietet keine echte Sicherheit: MAC-Adressen lassen sich ablesen und kopieren, und versteckte SSIDs bleiben für Analysewerkzeuge in Probe-Anfragen sichtbar. Sie verursachen Verwaltungsaufwand, ohne einen entschlossenen Angreifer aufzuhalten. Setzen Sie stattdessen auf starke Verschlüsselung und individuelle Authentifizierung.

### Wichtige WLAN-Angriffe

Ein **Evil Twin** ist ein gefälschter Access Point, der den Namen eines echten Netzes kopiert, um Zugangsdaten oder Datenverkehr abzugreifen; Zertifikatsprüfung und VPNs schützen Benutzer. Ein **Deauthentifizierungsangriff** zwingt Clients zur Trennung der Verbindung, manchmal um sie zu einem Evil Twin zu lenken; Protected Management Frames in WPA3 blockieren dies. **Rogue Access Points** sind unautorisierte Access Points, die ans Netzwerk angeschlossen werden, oft von Mitarbeitenden für besseren Empfang; Wireless Controller können sie erkennen.

## So funktioniert es in der Praxis

Das neue Konzept für die Anwaltskanzlei:

```text
SSID „Firm-Staff“:  WPA3-Enterprise (WPA2/WPA3-Übergangsmodus, bis Altgeräte ausgemustert sind)
                    802.1X mit RADIUS (NPS oder Cloud-RADIUS), prüft Verzeichnisgruppe
                    „WiFi-Staff“; zertifikatbasiert für Firmen-Laptops
SSID „Firm-Guest“:  WPA3-Personal oder Enhanced Open, Client-Isolation, nur Internet,
                    Passphrase monatlich rotiert, am Empfang ausgehängt
Router/APs:         WPS aus, Firmware aktuell, Verwaltung in einem separaten VLAN
Laptops (MDM):      WLAN-Profil mit Prüfung des Serverzertifikats; automatisches Verbinden
                    für unbekannte offene Netze aus
```

Scheidet ein Mitarbeiter aus, entzieht das Deaktivieren des Kontos den WLAN-Zugriff sofort. RADIUS-Protokolle zeigen, wer sich wann und mit welchem Gerät verbunden hat.

Unter Windows den Sicherheitstyp der aktuellen Verbindung prüfen:

```text
C:\> netsh wlan show interfaces
    Authentication         : WPA3-Enterprise
    Cipher                 : GCMP-256
```

Testen Sie das neue Konzept vor der Umstellung aller Nutzer: Verbinden Sie einen Mitarbeiter-Laptop, ein Smartphone und ein Gastgerät, prüfen Sie die RADIUS-Protokolle, deaktivieren Sie ein Testkonto und bestätigen Sie, dass der WLAN-Zugriff endet. Stellen Sie die Mitarbeitenden danach gruppenweise um und schalten Sie das alte Netz mit geteiltem Passwort zu einem vorab angekündigten Stichtag ab.

Tragen Sie das Ablaufdatum des RADIUS-Serverzertifikats in den Teamkalender ein. Ein abgelaufenes Zertifikat hindert alle Enterprise-WLAN-Clients gleichzeitig am Verbinden, meist an einem Montagmorgen, und die Behebung gelingt deutlich schneller, wenn die Erneuerungsschritte bereits schriftlich vorliegen.

### Durchgearbeitetes Beispiel: Mitarbeitende auf individuelle WLAN-Authentifizierung umstellen

Das gemeinsame WLAN-Passwort war früheren Mitarbeitenden bekannt. Erfassen Sie vor der Änderung die Dienstgeräte und bestätigen Sie, welche WPA3-Enterprise- oder Übergangskonfiguration sie unterstützen. Planen Sie ein getrenntes Gastnetz mit Client-Isolation und ausschließlich Internetzugriff. Versteckte SSIDs und MAC-Filter ersetzen weder Verschlüsselung noch individuelle Authentifizierung. Das neue Konzept soll Mitarbeitenden Zugriff über den Verzeichnis- und 802.1X/RADIUS-Pfad geben und den Zugang für einzelne Personen entziehbar machen.

Testen Sie die Änderung mit einem verwalteten Laptop und einem Testkonto. Bestätigen Sie, dass der Client das RADIUS-Serverzertifikat prüft, bevor er Zugangsdaten sendet. Prüfen Sie den RADIUS-Eintrag für Testbenutzer, Uhrzeit und Gerät. Deaktivieren Sie anschließend das Testkonto und bestätigen Sie, dass eine neue Verbindung abgelehnt wird. Testen Sie auch das Gastgerät: Es soll Internet erreichen, aber nicht das Büronetz. Erfassen Sie den von `netsh wlan show interfaces` angezeigten Authentifizierungstyp und Cipher und vergleichen Sie ihn mit dem freigegebenen Design. Eine erfolgreiche Verbindung allein belegt nicht, dass die vorgesehene Authentifizierung verwendet wurde.

Planen Sie den Übergang für ältere Clients, statt gemischte Einstellungen dauerhaft bestehen zu lassen. Kündigen Sie den Stichtag an, stellen Sie Mitarbeitende gruppenweise um und lassen Sie das alte Netz mit geteiltem Passwort nur während des genehmigten Übergangszeitraums aktiv. Schalten Sie es danach ab und bestätigen Sie die Enterprise-Konfiguration des Mitarbeiter-SSID. Kann ein älteres Gerät keine Verbindung herstellen, ermitteln Sie Eigentümer und Supportbedarf. Wählen Sie anschließend ein genehmigtes Ersatzgerät oder eine befristete Ausnahme mit Prüftermin. Schwächen Sie das Mitarbeiternetz nicht für alle, um ein nicht dokumentiertes Gerät zu unterstützen.

Erfassen Sie die Zertifikatserneuerung als betriebliche Abhängigkeit. Notieren Sie Verantwortlichen und Ablaufdatum des RADIUS-Serverzertifikats und bewahren Sie genehmigte Erneuerungsschritte beim Netzwerknachweis auf. Fallen mehrere Clients gleichzeitig aus, vergleichen Sie Zeitpunkt und RADIUS-Protokolle, bevor Sie einzelne Laptop-Einstellungen ändern. So lässt sich ein gemeinsames Authentifizierungsproblem von einem einzelnen Clientprofil unterscheiden.

Bewahren Sie Testergebnisse mit dem Änderungsnachweis auf, einschließlich geprüftem Clientprofil und Authentifizierungsmodus. Fehlt das erwartete RADIUS-Ereignis, pausieren Sie den breiten Rollout und weisen Sie die Untersuchung zu, bevor weitere Clients geändert werden. Ein klar begrenzter Pilot erleichtert den Vergleich und hält den Umfang einer fehlerhaften Konfiguration klein.

:::predict Ein Mitarbeiter-Laptop verbindet sich mit dem Büro-SSID, aber die Verbindungsdetails zeigen WPA2-Personal statt der genehmigten WPA3-Enterprise-Konfiguration. Was sollten Sie prüfen, bevor Sie den Rollout als erfolgreich einstufen?
Prüfen Sie das zugewiesene WLAN-Profil und den RADIUS-Authentifizierungsdatensatz. Bestätigen Sie außerdem die genehmigte Zertifikatsprüfung und den Enterprise-Authentifizierungspfad. Die Verbindung mit dem SSID allein belegt nicht den vorgesehenen Sicherheitsmodus.
:::

:::warning Häufige Fehler
- **WEP oder WPA/TKIP noch aktiviert lassen** für ein Altgerät. Ersetzen Sie das Gerät.
- **Geteilte Passphrase für Mitarbeitende.** Nutzen Sie 802.1X, damit der Zugriff dem Konto folgt.
- **Clients prüfen das RADIUS-Zertifikat nicht.** Sie können von Rogue Access Points getäuscht werden.
- **Zeitabweichung**, die Kerberos-Anmeldungen scheitern lässt.
- **WPS eingeschaltet lassen.** Die PIN-Methode lässt sich per Brute-Force knacken.
:::

:::exam-lens Prüfungsschwerpunkt
- Vergleichen Sie WEP, WPA, WPA2 und WPA3 einschließlich TKIP, AES und SAE.
- Wählen Sie je nach Szenario zwischen Personal- und Enterprise-Modus.
- Erklären Sie RADIUS, TACACS+, Kerberos und die Rollen bei 802.1X.
- Wenden Sie MFA und weitere Härtungsmaßnahmen auf drahtlose Netze und Netzwerkzugriffe an.
:::

## Zusammenfassung

- Nutzen Sie WPA3 oder den WPA2/WPA3-Übergangsmodus mit AES; verwenden Sie niemals WEP oder TKIP.
- Der Enterprise-Modus (802.1X + RADIUS) bindet WLAN an individuelle Konten.
- TACACS+ dient dem Admin-Zugriff auf Geräte, RADIUS dem Netzwerkzugriff und Kerberos der Domänenanmeldung.
- Prüfen Sie Serverzertifikate und deaktivieren Sie WPS.
- Trennen und isolieren Sie Gästenetze.
