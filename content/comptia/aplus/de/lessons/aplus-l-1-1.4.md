---
id: aplus-l-1-1.4
exam: aplus
lang: de
title: "Mobile Konnektivität und App-Support: Mobilfunk, Hotspots, Synchronisation und MDM"
summary: "Wie Smartphones und Tablets sich mit Mobilfunk- und WLAN-Netzen verbinden, Verbindungen teilen, E-Mails und Daten synchronisieren und über Mobile Device Management verwaltet werden."
---

## Szenario

Ein Logistikunternehmen gibt neue Smartphones an 40 Fahrerinnen und Fahrer aus. Jedes Smartphone benötigt Unternehmens-E-Mail, eine Routen-App, ein VPN zum Dispositionssystem und die Möglichkeit, seine Datenverbindung mit einem robusten Tablet im Lkw zu teilen. Zwei Fahrer melden, dass E-Mails auf dem Betriebshof funktionieren, unterwegs jedoch nicht, und einer sagt, sein Smartphone zeige „Nur SOS“ an. Das IT-Team möchte ein verlorenes Smartphone außerdem aus der Ferne löschen können. Diese Lektion behandelt die Konnektivitäts- und Verwaltungseinstellungen hinter all diesen Anforderungen.

## Was Sie wissen müssen

### Grundlagen des Mobilfunks

Smartphones verbinden sich über eine **SIM** mit Mobilfunknetzen, entweder als physische Karte oder als auf das Gerät heruntergeladenes **eSIM**-Profil. Folgende Generationen begegnen Ihnen in der Praxis:

- **4G LTE**: die weit verbreitete Basis für Daten und Voice over LTE (VoLTE).
- **5G**: höhere Geschwindigkeiten und geringere Latenz. Abdeckung und Geschwindigkeit variieren stark je nach Frequenzband und Standort.

Wichtige Einstellungen und Begriffe:

- **Mobile Daten** ein oder aus sowie Berechtigungen für mobile Daten pro App.
- **Datenroaming**: Nutzung des Netzes eines anderen Anbieters, oft im Ausland, mit zusätzlichen Kosten. Standardmäßig meist deaktiviert.
- **Flugmodus**: schaltet alle Funkmodule aus; WLAN und Bluetooth können anschließend einzeln wieder aktiviert werden.
- **APN (Access Point Name)**: Anbietereinstellungen, die dem Smartphone mitteilen, wie es das Datennetz erreicht. Falsche APN-Einstellungen führen dazu, dass Telefonie funktioniert, Daten aber nicht.
- **„Nur SOS“ oder „Kein Netz“**: Das Smartphone erreicht Notrufdienste, hat aber keine Verbindung zum Mobilfunkanbieter. Prüfen Sie SIM, Vertragsstatus und Netzabdeckung.

### Verbindung teilen: Hotspot und Tethering

Ein Smartphone kann seine mobilen Daten teilen:

- **Mobiler Hotspot**: Das Smartphone arbeitet als WLAN-Zugangspunkt. Vergeben Sie ein starkes WPA2- oder WPA3-Passwort.
- **USB-Tethering**: Datenverbindung über das Ladekabel teilen; lädt gleichzeitig das Smartphone.
- **Bluetooth-Tethering**: langsamer, verbraucht aber weniger Akku.

Mobilfunkanbieter begrenzen bei manchen Tarifen das Hotspot-Datenvolumen oder sperren Tethering, was sich wie „Hotspot verbindet, aber kein Internet“ äußert.

### WLAN und Standortdienste

Smartphones bevorzugen bekannte WLAN-Netzwerke. Benutzer können Netzwerke entfernen, ein Netzwerk als getaktete Verbindung festlegen und WLAN-Anrufe aktivieren. **Standortdienste** nutzen GPS, WLAN und Mobilfunkmasten; Routen-Apps benötigen die Standortberechtigung „Beim Verwenden der App“ oder „Immer“.

### Synchronisation

Mobilgeräte synchronisieren E-Mails, Kontakte und Kalender mit Diensten wie Microsoft Exchange Online, Google Workspace oder iCloud. Zu den Protokollen gehören **Exchange ActiveSync** und **IMAP/SMTP** für E-Mails sowie die Cloud-Synchronisation der Hersteller. Die Synchronisation erfordert ein funktionierendes Konto, korrekte Servereinstellungen, Netzwerkzugriff und ausreichend Speicherplatz. Wenn E-Mails im WLAN funktionieren, über Mobilfunk jedoch nicht, prüfen Sie die App-spezifischen Berechtigungen für mobile Daten und einen möglichen Datensparmodus.

### Mobile Device Management (MDM)

Unternehmen verwalten Smartphones mit **MDM**- oder **Unified-Endpoint-Management-Werkzeugen (UEM)** wie Microsoft Intune. MDM kann:

- Geräte registrieren (firmeneigen oder Bring Your Own Device).
- WLAN-, VPN- und E-Mail-Profile verteilen sowie erforderliche Apps installieren.
- Einen Sperrcode, Verschlüsselung und eine Mindestversion des Betriebssystems erzwingen.
- Ein verlorenes Gerät aus der Ferne sperren oder löschen; auf privaten Geräten entfernt eine **selektive Löschung (Selective Wipe)** ausschließlich Unternehmensdaten.
- **App-Schutzrichtlinien** anwenden, die das Kopieren von Unternehmensdaten in private Apps verhindern.

**Firmeneigene Geräte** ermöglichen volle Kontrolle. **BYOD** nutzt eine leichtere Verwaltung, häufig mit Arbeitsprofilen unter Android oder verwalteten Apps unter iOS und iPadOS.

### Vergleich: Verbindungsfreigabe

| Methode | Geschwindigkeit | Akkuverbrauch | Geeignet für |
|---|---|---|---|
| WLAN-Hotspot | Hoch | Hoch | Mehrere Geräte, Tablets, Laptops |
| USB-Tethering | Hoch | Lädt das Smartphone | Einen Laptop am Schreibtisch oder im Fahrzeug |
| Bluetooth-Tethering | Niedrig | Niedrig | Geringes Datenvolumen, Akkusparen |

### Mobile Apps und Berechtigungen

Geschäftliche Apps benötigen die richtigen Berechtigungen, um zu funktionieren. Moderne mobile Betriebssysteme bitten Benutzer um Freigabe für Kamera, Mikrofon, Standort, Kontakte, Benachrichtigungen und Dateien, und Benutzer können diese Entscheidungen später in den Einstellungen ändern. Eine Scanner-App ohne Kameraberechtigung schlägt stillschweigend fehl, und eine Routen-App mit der Standorteinstellung „Nie“ kann keine Lieferung verfolgen. Auf verwalteten Geräten kann MDM Apps unbemerkt aus dem App-Store des Herstellers installieren, über App-Konfigurationseinstellungen einrichten und Apps aus unbekannten Quellen blockieren. Auch Updates sind wichtig: Eine veraltete App kann die Synchronisation einstellen, wenn der Backend-Dienst seine API ändert. Meldet ein Benutzer „Die App funktioniert nicht“, umfasst die schnelle Checkliste Netzwerkzugriff (WLAN oder mobile Daten für die App erlaubt), Berechtigungen, App-Version, Betriebssystemversion, freien Speicherplatz und ob der Benutzer mit dem richtigen Konto angemeldet ist. Notieren Sie jede Prüfung im Ticket, damit die nächste Technikerin oder der nächste Techniker sie nicht wiederholt.

## So funktioniert es in der Praxis

Einrichtung der Fahrer-Smartphones mit MDM:

```text
1. In der MDM-Konsole eine Gerätegruppe „Fahrer“ anlegen
2. Konfigurationsprofile hinzufügen:
   - WLAN: Betriebshofnetz, WPA2-Enterprise
   - VPN: App-bezogenes VPN für die Dispositions-App
   - E-Mail: Exchange-Konto, verwaltete Mail-App
3. Compliance-Richtlinie hinzufügen: 6-stelliger Passcode, Verschlüsselung ein, Betriebssystem mindestens in einer unterstützten Version
4. Erforderliche Apps zuweisen: Routen-App, Dispositions-App, Authenticator
5. Jedes Smartphone registrieren (Unternehmensregistrierung) und bestätigen, dass es als konform angezeigt wird
6. Testen: E-Mail über mobile Daten, VPN zur Disposition, Hotspot zum Tablet mit WPA2-Passwort
```

Für den Fahrer, bei dem E-Mail nur auf dem Betriebshof funktioniert, liegt die Lösung unter **Einstellungen > Mobile Daten** (iPhone: Einstellungen > Mobilfunk): Für die Mail-App waren mobile Daten deaktiviert. Bei „Nur SOS“ setzen Sie die SIM-Karte neu ein, prüfen das eSIM-Profil und klären mit dem Mobilfunkanbieter, ob der Anschluss aktiv ist.

Unter Android finden Sie den Hotspot unter **Einstellungen > Netzwerk & Internet > Hotspot & Tethering**. Auf dem iPhone heißt der Pfad **Einstellungen > Persönlicher Hotspot**.

## Häufige Fehler

- **Hotspot-Passwörter schwach oder offen lassen.** Jeder in der Nähe kann das Datenvolumen mitnutzen und verbundene Geräte erreichen.
- **Einstellungen für mobile Daten pro App vergessen.** Apps, die nur im WLAN laufen, haben meist gesperrte mobile Daten.
- **Datenroaming standardmäßig aktivieren.** Das kann hohe Kosten verursachen.
- **Vollständiges Löschen auf einem Privatgerät.** Nutzen Sie bei BYOD die selektive Löschung, damit Sie keine privaten Fotos entfernen.
- **Falscher APN nach einem Anbieterwechsel.** Telefonie funktioniert, Daten jedoch nicht.

## Prüfungsschwerpunkt

- Konfigurieren Sie mobile Daten, Roaming, Flugmodus, Hotspot und Tethering.
- Erklären Sie die Synchronisation von E-Mails, Kalendern und Kontakten und beheben Sie häufige Synchronisationsfehler.
- Beschreiben Sie die Aufgaben von MDM: Registrierung, Profile, Compliance, Fernsperre und Fernlöschung.
- Vergleichen Sie die Verwaltung firmeneigener Geräte mit BYOD.
- Konfigurieren Sie Standortdienste und App-Berechtigungen für geschäftliche Apps.

## Zusammenfassung

- SIM oder eSIM verbindet Smartphones mit 4G oder 5G; APN-Einstellungen steuern den Datenzugang.
- Hotspot, USB- und Bluetooth-Tethering teilen mobile Daten mit unterschiedlichen Vor- und Nachteilen.
- Synchronisationsfehler entstehen meist durch Konto-, Netzwerk- oder Berechtigungsprobleme.
- MDM verteilt Profile, erzwingt Richtlinien und kann verlorene Geräte sperren oder löschen.
- Verwenden Sie bei Privatgeräten eine selektive Löschung.
