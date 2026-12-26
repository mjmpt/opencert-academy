---
id: aplus-l-2-2.7
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-2.7]
lang: de
title: "Mobile und eingebettete Geräte absichern"
summary: "So schützen Sie Smartphones, Tablets und IoT-Geräte: Bildschirmsperren und Biometrie, Verschlüsselung, Fernortung und Fernlöschung, Betriebssystem- und App-Updates, MDM-Richtlinien für Firmen- und BYOD-Geräte sowie die Grenzen der Sicherheit bei eingebetteten Systemen und IoT."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/124/r2/final
    title: "NIST SP 800-124 Rev. 2 Guidelines for Managing the Security of Mobile Devices"
    checked: 2026-11-24
    expect: ["mobile devices"]
  - url: https://source.android.com/docs/security/features/encryption
    title: "Android encryption (Android Open Source Project)"
    checked: 2026-11-24
    expect: ["encryption"]
  - url: https://learn.microsoft.com/en-us/intune/intune-service/fundamentals/what-is-intune
    title: "What is Microsoft Intune (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["intune"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Eine Vertriebsleiterin lässt ihr Smartphone im Taxi liegen. Darauf befinden sich geschäftliche E-Mails, die CRM-App, Kundenkontakte und gespeicherte WLAN-Zugangsdaten. In derselben Woche installiert das Haustechnik-Team intelligente Thermostate und IP-Kameras, die „einfach nur das Büro-WLAN-Passwort“ brauchen sollen. Die Sicherheitsleitung fragt den Helpdesk, was für das verlorene Smartphone sofort getan werden kann und welche Regeln künftig für Mobiltelefone und smarte Geräte gelten sollen.
:::

## Was Sie wissen müssen

### Bildschirmsperren und Authentifizierung

Jedes mobile Gerät sollte eine Sperre erfordern. Die Optionen in der Praxis reichen von der schwächsten bis zur stärksten Methode: **Wischen** (kein Schutz), **Muster**, **PIN**, **Passwort**, **Biometrie** (Fingerabdruck, Gesichtserkennung), jeweils abgesichert durch eine PIN oder ein Passwort. Stellen Sie eine kurze **automatische Sperrzeit** ein und begrenzen Sie Fehlversuche; viele Geräte können **Daten nach einer festgelegten Anzahl fehlgeschlagener Versuche löschen**.

### Verschlüsselung

Moderne iOS- und Android-Geräte verschlüsseln den Speicher standardmäßig, sobald ein Sperrcode eingerichtet ist. Ohne Sperrcode sind die Verschlüsselungsschlüssel nicht ausreichend geschützt. Externer Speicher wie SD-Karten muss unter Umständen separat verschlüsselt werden.

### Orten, Sperren und Löschen

- **Ortungs-Apps** (Wo ist? bzw. Find My auf Apple-Geräten, Mein Gerät finden bzw. Find Hub oder Find My Device auf Android) zeigen das Gerät auf einer Karte an, spielen einen Ton ab, sperren es und zeigen eine Nachricht an.
- **Fernlöschung (Remote Wipe)** löscht das Gerät. Mit MDM setzt ein **vollständiges Löschen (Full Wipe)** ein Firmengerät zurück; ein **selektives Löschen (Selective Wipe / Retire)** entfernt nur geschäftliche Apps und Daten von einem privaten Gerät.
- **Aktivierungssperre (Activation Lock)** verknüpft das Gerät mit dem Konto des Eigentümers, sodass ein Dieb es nicht zurücksetzen und weiterverwenden kann.

### Updates

Installieren Sie **Betriebssystem-Updates** und **App-Updates** zeitnah. Geräte, die keine Updates mehr erhalten, sollten ersetzt werden. MDM-Compliance-Regeln können den Zugriff auf Unternehmensdaten von veralteten Geräten blockieren.

### Mobile Device Management (MDM)

MDM- oder UEM-Werkzeuge setzen Folgendes durch:

- Sperrcoderegeln, Verschlüsselung und automatische Sperre.
- Mindestversionen des Betriebssystems sowie das Blockieren von Geräten mit Jailbreak oder Root-Zugriff (Jailbreaking bzw. Rooting hebt Betriebssystem-Schutzmechanismen auf).
- App-Verwaltung: erforderliche Apps, blockierte Apps, verwaltete App Stores.
- **App-Schutzrichtlinien**: Kopieren und Einfügen aus Unternehmens-Apps in private Apps blockieren, App-PINs verlangen.
- VPN-, WLAN- und E-Mail-Profile.
- Fernsperre und Fernlöschung sowie Standortbestimmung für Firmengeräte (unter Berücksichtigung des Datenschutzes).

### Firmengeräte im Vergleich zu BYOD

| Bereich | Firmengerät (Corporate-owned) | Bring Your Own Device (BYOD) |
|---|---|---|
| Eigentum | Unternehmen | Mitarbeitende |
| Verwaltung | Vollständige Geräteverwaltung | Nur Arbeitsprofil oder verwaltete Apps |
| Löschen | Vollständiges Löschen zulässig | Selektives Löschen der Unternehmensdaten |
| Datenschutz | Unternehmen sieht Geräteinventar | Private Apps und Daten bleiben privat |
| Richtlinie | Nutzungsrichtlinie für Firmengeräte | Richtlinie zur akzeptablen Nutzung und Einwilligungserklärung |

### Weitere mobile Sicherheitskontrollen

- **Antiviren-/Anti-Malware-Apps** unter Android, sofern die Richtlinie dies vorschreibt; iOS verlässt sich auf Plattform-Kontrollmechanismen.
- **Firewalls** und **VPN-Apps** für nicht vertrauenswürdige Netzwerke.
- **Bluetooth und NFC deaktivieren**, wenn sie nicht benötigt werden; automatisches Verbinden mit offenen WLANs ausschalten.
- **Datensicherungen (Backups)** von Unternehmensdaten in verwaltetem Cloud-Speicher.
- **Sicherheitsanforderungen an Profile**: Zertifikate und Einstellungen ausschließlich über MDM bereitstellen.

### Eingebettete Geräte und IoT

Intelligente Thermostate, Kameras, Fernseher, Türsteuerungen und Drucker nutzen eingebettete Software, die oft schwer zu aktualisieren ist und häufig mit schwachen Standardeinstellungen ausgeliefert wird. Kontrollmaßnahmen:

- Standardpasswörter ändern und Firmware aktualisieren.
- IoT-Geräte in ein **separates Netzwerk oder VLAN** legen, niemals in das Mitarbeitendennetzwerk.
- Ihren Internetzugang bis auf das blockieren, was der Dienst des Herstellers benötigt.
- Bei Herstellern mit einer klaren Sicherheitsupdate-Richtlinie einkaufen.
- Jedes Gerät mit verantwortlicher Person und Support-Enddatum inventarisieren.

### Zu erkennende mobile Bedrohungen

Mobile Nutzende sind eigenen Angriffen ausgesetzt: **Smishing**-Links in SMS-Nachrichten, gefälschte Apps, die bekannte Marken nachahmen, bösartige QR-Codes, gefälschte WLAN-Hotspots und **SIM-Swapping**, bei dem ein Angreifer den Mobilfunkanbieter dazu bringt, die Rufnummer des Opfers auf eine neue SIM-Karte zu übertragen, und anschließend dessen SMS-Codes empfängt. Zu den Schutzmaßnahmen gehören Installationen ausschließlich aus offiziellen App Stores, Authenticator-Apps oder Passkeys anstelle von SMS-Codes, eine Konto-PIN beim Mobilfunkanbieter, VPNs in öffentlichen WLANs sowie das schnelle Melden verdächtiger Nachrichten. MDM-Threat-Defense-Apps können zudem riskante Konfigurationen und bekannte schädliche Apps erkennen und an das Compliance-System melden.

## So funktioniert es in der Praxis

**Das verlorene Smartphone (Firmengerät, in MDM registriert):**

```text
1. Benutzende melden Verlust; Helpdesk verifiziert Identität über einen bekannten Kanal
2. MDM-Konsole: Gerät orten (zuletzt vor 12 Minuten gesehen, in Bewegung)
3. Fernsperre mit Nachricht "Lost phone, call +44 ... reward"; Lost Mode aktivieren
4. Anmeldesitzungen für E-Mail und CRM widerrufen; Passwort der Person zurücksetzen
5. Falls nach 24 Stunden nicht wiedergefunden (oder gemäß Richtlinie sofort): Full Wipe
6. Zertifikate des Geräts entfernen; ggf. bekannte gemeinsame WLAN-PSK ändern
7. Ersatzgerät ausgeben; registrieren; Daten aus verwaltetem Backup wiederherstellen
8. IMEI und Seriennummer im Incident-Ticket festhalten; bei Bedarf dem Mobilfunkanbieter melden
```

**Die intelligenten Thermostate und Kameras:**

```text
- IoT-SSID auf VLAN 60 mit WPA3/WPA2 und eigener Passphrase erstellen
- Firewall: VLAN 60 nur zur Hersteller-Cloud erlauben; Zugriff auf Mitarbeitenden-VLANs blockieren
- Standard-Admin-Passwörter ändern; Firmware aktualisieren; Modelle und Support-Enddaten erfassen
```

### Richtlinien, die Nutzende kennen müssen

Mobile Sicherheit hängt vom Verhalten der Nutzenden ab: verlorene Geräte sofort melden, auf Firmengeräten keinen Jailbreak und kein Rooting durchführen, Apps nur aus freigegebenen Stores installieren, ein angemeldetes Gerät nicht an andere Personen weitergeben und das Gerät aktuell halten. Nehmen Sie diese Punkte in eine kurze Richtlinie zur akzeptablen Nutzung auf, die Nutzende bei der Registrierung unterschreiben.

Prüfen Sie den MDM-Compliance-Bericht wöchentlich. Er führt Geräte auf, die veraltet sind, keinen Sperrcode haben, gerootet bzw. gejailbreakt sind oder sich kürzlich nicht gemeldet haben. Jedes davon bedeutet entweder eine Erinnerung an die nutzende Person oder eine Sperrung des Geräts bis zur Behebung. Geräte, die sich seit Wochen nicht gemeldet haben, sind möglicherweise verloren gegangen, ohne dass jemand es gemeldet hat.

:::warning Häufige Fehler
- **Geräte ohne Sperrcode.** Verschlüsselungsschlüssel sind dann nur unzureichend geschützt.
- **Vollständiges Löschen auf einem privaten Gerät.** Verwenden Sie bei BYOD das selektive Löschen.
- **Tagelanges Warten vor Maßnahmen bei einem verlorenen Gerät.** Sperren und widerrufen Sie den Zugriff sofort.
- **IoT-Geräte im Mitarbeitenden-WLAN.** Isolieren Sie sie in einem eigenen Netzwerk.
- **Zulassen von Geräten mit Jailbreak oder Root-Zugriff.** Blockieren Sie diese über Compliance-Regeln.
:::

:::exam-lens Prüfungsschwerpunkt
- Bildschirmsperren, Biometrie, Begrenzung von Fehlversuchen und Verschlüsselung auf mobilen Geräten konfigurieren.
- Ortungs-Apps, Fernsperre, Fernlöschung und Aktivierungssperre einsetzen.
- MDM-Richtlinien anwenden, einschließlich der Unterschiede zwischen Firmengeräten und BYOD.
- Eingebettete und IoT-Geräte durch Updates, Segmentierung und Inventarisierung absichern.
:::

## Zusammenfassung

- Schreiben Sie einen Sperrcode und Biometrie vor; die Verschlüsselung hängt davon ab.
- Sperren, orten und löschen Sie verlorene Geräte schnell über MDM.
- Firmengeräte erhalten eine vollständige Verwaltung; BYOD erhält Arbeitsprofile und selektives Löschen.
- Halten Sie Betriebssystem und Apps aktuell; blockieren Sie Geräte mit Jailbreak.
- Isolieren Sie IoT-Geräte und ändern Sie deren Standardeinstellungen.

## Reaktion auf mobile Geräte und laufende Kontrollen

Bei einem verlorenen Gerät erfassen Sie Zeitpunkt, Ort, Eigentümerschaft, letzte bekannte Verbindung und vorhandene Verwaltungsfunktionen. Sperren oder orten Sie es über den genehmigten MDM-Prozess. Prüfen Sie, ob geschäftliche Daten verschlüsselt und geschützt sind, und lassen Sie bei Bedarf Unternehmensdaten selektiv entfernen. Eine vollständige Fernlöschung kann persönliche Daten auf BYOD-Geräten vernichten. Stimmen Sie die Maßnahme mit Richtlinie und Eigentümer ab und dokumentieren Sie sie.

Testen Sie Richtlinien an einer repräsentativen Gerätegruppe, bevor Sie sie breit ausrollen. Prüfen Sie Updates, Verschlüsselung, Bildschirmsperre, App-Zugriff und Meldestatus. Ein MDM-Befehl beweist nicht, dass das Gerät ihn erhalten oder umgesetzt hat. Erfassen Sie Ausnahmen und nicht erreichbare Geräte und legen Sie Nachverfolgung fest.

### Worked Example: verlorenes Verkaufstelefon

Eine Vertriebsmitarbeiterin meldet ein verlorenes, verwaltetes Smartphone. Prüfen Sie den letzten Kontakt, Gerätestatus und ob Unternehmensdaten in einem verwalteten Arbeitsprofil liegen. Sperren und orten Sie das Gerät nach Richtlinie. Bestätigen Sie, welche Daten durch selektives Entfernen gelöscht werden und welche privaten Fotos bei einer vollständigen Löschung betroffen wären. Fordern Richtlinie oder Risikolage einen vollständigen Wipe, informieren Sie die Eigentümerin und dokumentieren Sie Freigabe und Ergebnis. Ändern Sie betroffene Zugangsdaten nach dem vorgesehenen Verfahren.

:::predict Ein verlorenes Telefon ist privat, hat ein verwaltetes Arbeitsprofil und enthält persönliche Fotos. Welche Belege sollten entscheiden, ob Support eine vollständige Löschung oder das selektive Entfernen von Unternehmensdaten anfordert?
Prüfen Sie MDM-Status und Richtlinie, Verschlüsselung und Schutz der Unternehmensdaten, letzte Verbindung sowie Umfang der verwalteten Daten. Berücksichtigen Sie die Auswirkungen auf persönliche Daten und holen Sie die vorgeschriebene Freigabe ein.
:::
