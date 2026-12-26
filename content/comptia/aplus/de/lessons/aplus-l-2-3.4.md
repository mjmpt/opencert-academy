---
id: aplus-l-2-3.4
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-3.4]
lang: de
title: "Sicherheitsprobleme bei mobilen Betriebssystemen und Apps beheben"
summary: "So erkennen und beheben Sie Sicherheitsprobleme auf Smartphones und Tablets: Apps aus inoffiziellen Quellen, gerootete oder gejailbreakte Geräte, hoher Datenverbrauch, unerwartete Berechtigungen, gefälschte Sicherheitswarnungen, abgeflossene persönliche Daten sowie Geräte, die gegen die MDM-Compliance verstoßen."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/124/r2/final
    title: "NIST SP 800-124 Rev. 2 Guidelines for Managing the Security of Mobile Devices"
    checked: 2026-11-24
    expect: ["mobile devices"]
  - url: https://learn.microsoft.com/en-us/intune/intune-service/fundamentals/what-is-intune
    title: "What is Microsoft Intune (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["intune"]
  - url: https://source.android.com/docs/security/features/encryption
    title: "Android encryption (Android Open Source Project)"
    checked: 2026-11-24
    expect: ["encryption"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Das MDM-Dashboard markiert zwei Geräte als nicht konform: ein Android-Smartphone wird als „rooted“ gemeldet und ein iPhone läuft mit einem veralteten Betriebssystem. Eine dritte Mitarbeiterin berichtet, ihr Smartphone habe in einer Woche 8 GB mobile Daten verbraucht, obwohl sie es „kaum nutzt“, und eine vierte erhielt ein Pop-up mit der Meldung, ihr Telefon sei infiziert und sie müsse eine Bereinigungs-App installieren. Jeder Fall erfordert eine sicherheitsorientierte Reaktion und nicht nur eine Leistungsoptimierung.
:::

## Was Sie wissen müssen

### Sicherheitsrisiken auf mobilen Geräten

| Risiko | Beschreibung | Gefahr |
|---|---|---|
| App-Spoofing | Gefälschte Apps, die echte Markennamen und Symbole nachahmen | Diebstahl von Zugangsdaten, Schadsoftware |
| Apps aus inoffiziellen Quellen (Sideloading, APK-Dateien) | Umgehen die Prüfungen des App Stores | Schadsoftware, Spyware |
| Rooting (Android) / Jailbreaking (iOS) | Aufheben von Betriebssystem-Beschränkungen | Bricht das Sicherheitsmodell; Schadsoftware erhält vollen Zugriff |
| Übermäßige Berechtigungen | Apps fordern Zugriff auf SMS, Kontakte, Bedienungshilfen oder Geräteadmin-Rechte an, die sie nicht benötigen | Datendiebstahl, Kontoübernahme |
| Entwicklermodus / USB-Debugging aktiviert | Ermöglicht verbundenen Computern die Steuerung des Geräts | Datenzugriff bei Verlust oder Anschluss an nicht vertrauenswürdige PCs |
| Veraltetes Betriebssystem | Fehlende Sicherheitsupdates | Ausnutzung bekannter Sicherheitslücken |
| Bluetooth oder NFC dauerhaft offen | Unerwartetes Koppeln oder Datenaustausch | Offenlegung von Daten |

### Symptome

- **Hoher Netzwerkdatenverbrauch** ohne erkennbaren Grund.
- **Träge Reaktion** und **schnelle Akkuentladung** durch Hintergrundaktivität.
- **Eingeschränktes oder kein Internet** durch schädliche VPN- oder Proxy-Einstellungen.
- **Unerwartetes App-Verhalten**, Apps, die nicht selbst installiert wurden, oder neue Geräteadmin-Apps.
- **Gefälschte Sicherheitswarnungen**, die zu App-Installationen drängen.
- **Abgeflossene persönliche Dateien oder Daten**, unerwartete Kontoaktivitäten, unbekannte Anmeldewarnungen.
- **Hohe CPU-Last oder Hitzeentwicklung** durch Krypto-Mining- oder Werbebetrugs-Apps.

### Untersuchung und Behebung

1. **Daten- und Akkuverbrauch nach App** in den Einstellungen prüfen, um den Verursacher zu finden.
2. **Installierte Apps** und **Geräteadmin-Apps** prüfen (Android: Einstellungen > Sicherheit > Geräteadministrator-Apps); unbekannte entfernen.
3. **App-Berechtigungen** überprüfen und nicht benötigte entziehen.
4. **VPN und Profile** prüfen (iOS: Einstellungen > Allgemein > VPN und Geräteverwaltung) auf unbekannte Konfigurationsprofile.
5. **Betriebssystem und Apps aktualisieren**.
6. Eine mobile **Threat-Defense-** oder Anti-Malware-App ausführen, sofern die Richtlinie eine vorsieht.
7. **Passwörter zurücksetzen** für Konten, die auf dem Gerät genutzt wurden, falls Daten abgeflossen sein könnten.
8. **Auf Werkseinstellungen zurücksetzen** und aus einem sauberen Backup wiederherstellen, falls das Gerät gerootet, gejailbreakt oder kompromittiert ist. Auf Firmengeräten über das MDM löschen.

### MDM-Compliance

Compliance-Richtlinien blockieren den Zugriff auf Unternehmensressourcen, wenn ein Gerät gerootet oder gejailbreakt ist, veraltet ist, keinen Sperrcode hat oder eine Bedrohung erkannt wurde. Die Lösung besteht darin, das Gerät wieder in einen konformen Zustand zu versetzen (aktualisieren, Root entfernen, Sperrcode setzen) oder es zu ersetzen. Erstellen Sie keine Ausnahmen für gerootete Geräte.

### App-Berechtigungen regelmäßig prüfen

Sowohl Android als auch iOS bieten Datenschutz-Dashboards, die anzeigen, welche Apps kürzlich auf Kamera, Mikrofon, Standort und andere sensible Berechtigungen zugegriffen haben. Eine gemeinsame Durchsicht dieser Liste während eines Tickets deckt oft Apps auf, die mehr Zugriffsrechte haben, als sie benötigen. Android erlaubt zudem Berechtigungen wie „Nur dieses Mal“ oder „Nur während der Nutzung der App“, und beide Systeme können Berechtigungen automatisch entziehen, wenn eine App monatelang nicht genutzt wurde. Vermitteln Sie Nutzenden, Berechtigungen abzulehnen, die nicht zum Zweck der App passen, etwa eine Taschenlampen-App, die Kontakte und SMS verlangt.

## So funktioniert es in der Praxis

```text
Gerootetes Android (Firmengerät):
  - MDM: Jailbreak/Root erkannt -> Zugriff auf E-Mail und CRM automatisch blockiert
  - Rücksprache mit nutzender Person: Gerät wurde gerootet, um ein modifiziertes Spiel zu installieren
  - Full Wipe über MDM; bei Bedarf offizielle Firmware neu flashen; neu registrieren; Hinweis auf Richtlinie

Veraltetes iPhone-OS:
  - Compliance: OS unter Mindestversion; Einstellungen > Allgemein > Softwareupdate -> aktualisieren
  - Falls Gerät keine unterstützte Version mehr erhält: ersetzen

8 GB Daten in einer Woche:
  - Einstellungen > Mobilfunk: "Flashlight Pro" verbrauchte 7,4 GB
  - App über eine Werbeanzeige installiert, hat Berechtigungen für Kontakte und SMS
  - Deinstallieren; Berechtigungen entziehen; Threat-Defense-Scan ausführen; Kontopasswörter ändern;
    App beim Store melden

Gefälschte Warnung "Telefon infiziert":
  - Pop-up stammte von einer Website, nicht vom Betriebssystem
  - Tab schließen; Websitedaten löschen; Benachrichtigungen dieser Website blockieren; App nicht installieren
```

### Private Geräte (BYOD)

Auf BYOD-Geräten verwaltet das Unternehmen nur seine eigenen Apps und Daten. Ist ein privates Gerät kompromittiert, ist der richtige Schritt meist ein **selektives Löschen (Selective Wipe)** der Unternehmensdaten und das Blockieren des Zugriffs, bis die nutzende Person das Gerät bereinigt hat. Geben Sie Hinweise zur Bereinigung des privaten Geräts, respektieren Sie aber, dass Gerät und persönliche Daten der Person gehören.

### Wiederholungsfälle verhindern

Richtlinien, die Installationen aus unbekannten Quellen blockieren, Mindestversionen des Betriebssystems vorschreiben und unter Android Threat-Defense-Apps verlangen, verhindern die meisten dieser Fälle im Voraus. Kurze Schulungen für Außendienstmitarbeitende zu gefälschten Apps, Berechtigungsabfragen und gefälschten Warnungen helfen ebenfalls. Erfassen Sie wiederholte Vorfälle pro Person und bieten Sie eine gezielte Nachschulung an, wenn dieselbe Person zweimal betroffen ist.

Dokumentieren Sie jeden Fall im Ticketsystem mit App-Namen, Installationsweg und den abgerufenen Berechtigungen oder Daten. Taucht dieselbe schädliche App auf mehreren Geräten auf, melden Sie sie dem App Store und dem Sicherheitsteam, das sie im MDM für alle blockieren kann. Eine kurze Warnung an die Belegschaft mit einem Screenshot der gefälschten App oder Warnmeldung hilft anderen, sie zu erkennen.

Prüfen Sie Sperrlisten für Apps und Compliance-Regeln vierteljährlich, damit sie mit neuen Bedrohungen Schritt halten.

Halten Sie die betroffene Person durchgehend auf dem Laufenden und bestätigen Sie gemeinsam, wenn das Gerät wieder sauber und einsatzbereit ist.

:::warning Häufige Fehler
- **Eine Ausnahme für ein gerootetes Gerät gewähren**, „nur dieses eine Mal“.
- **Hohen Datenverbrauch als reines Abrechnungsproblem behandeln**, ohne zu prüfen, welche App ihn verursacht hat.
- **Die in der gefälschten Warnung vorgeschlagene „Cleaner“-App installieren.**
- **Nach einem möglichen Datenabfluss das Zurücksetzen der Passwörter vergessen.**
- **Ein privates Gerät vollständig löschen**, obwohl ein selektives Löschen angebracht war.
:::

:::exam-lens Prüfungsschwerpunkt
- Sicherheitsrisiken erkennen: gefälschte Apps (Spoofing), Sideloading, Rooting und Jailbreaking, übermäßige Berechtigungen, Entwicklermodus, veraltetes Betriebssystem.
- Symptome erkennen: hoher Datenverbrauch, Trägheit, eingeschränktes Internet, unerwartete Apps, gefälschte Warnungen, abgeflossene Daten.
- Maßnahmen anwenden: Apps entfernen, Berechtigungen entziehen, Profile prüfen, aktualisieren, scannen, Passwörter zurücksetzen, Werkseinstellungen oder MDM-Löschung.
:::

## Zusammenfassung

- Gerootete und gejailbreakte Geräte brechen das Sicherheitsmodell; löschen und neu registrieren.
- Prüfen Sie Daten- und Akkuverbrauch nach App, um schädliche Apps zu finden.
- Gefälschte Sicherheitswarnungen stammen von Websites; installieren Sie die vorgeschlagene App nicht.
- Nutzen Sie MDM-Compliance, um riskante Geräte automatisch zu blockieren.
- Selektives Löschen für BYOD; vollständiges Löschen für Firmengeräte.

## Diagnosebeispiel: unerklärlich hoher mobiler Datenverbrauch

Eine Person meldet ungewöhnlich hohen Datenverbrauch und sieht eine bildschirmfüllende Warnung, das Telefon sei infiziert. Behandeln Sie die Warnung als nicht vertrauenswürdigen Inhalt. Installieren Sie weder das vorgeschlagene Bereinigungsprogramm noch rufen Sie eine angezeigte Nummer an. Fragen Sie, ob die Warnung im Browser oder in einer verwalteten Sicherheits-App erschien. Lassen Sie die Person die Seite schließen, ohne Links zu öffnen. Notieren Sie App- oder Seitennamen und Zeitpunkt. So wird aus einer Schreckmeldung kein Installationsvorgang.

Prüfen Sie danach gemeinsam den Daten- und Akkuverbrauch je App. Hier verursacht eine unbekannte Taschenlampen-App den größten Teil des Datenverbrauchs und fordert Zugriff auf Kontakte und SMS an, was nicht zu ihrem Zweck passt. Die App stammt aus einer Werbeanzeige statt aus dem genehmigten Kanal der Organisation. Das sind relevante Hinweise, beweisen aber nicht, welche Informationen übertragen wurden. Sichern Sie App-Name, Installationsquelle, Berechtigungsliste und Nutzungsdaten für die Sicherheitsstelle. Folgen Sie dem Organisationsprozess, um die App zu entfernen und das Gerät zu prüfen. Entziehen Sie unnötige Berechtigungen, bewerten Sie eine mögliche Gefährdung der auf dem Telefon verwendeten Konten und setzen Sie Zugangsdaten von einem vertrauenswürdigen Gerät aus zurück, falls das Einsatzteam dazu rät.

Prüfen Sie anschließend den Verwaltungsstatus. Bei einem Firmengerät nutzen Sie den autorisierten Verwaltungsprozess zur Eindämmung oder Löschung, wenn erforderlich. Bei einem privaten Gerät besprechen Sie mit der Besitzerin oder dem Besitzer die selektive Entfernung von Firmendaten und die Sperre des Zugriffs und folgen der BYOD-Richtlinie. Ein vollständiges Zurücksetzen kann private Informationen löschen. Klären Sie daher Umfang und Sicherungsbedarf, bevor jemand damit beginnt. Prüfen Sie nach der Behebung den Compliance-Status und bestätigen Sie, dass die Person auf genehmigte Arbeitsressourcen zugreifen kann. Eine wiederhergestellte Verbindung beweist nicht, dass die ursprüngliche App oder ihr Zugriff vollständig aufgeklärt wurde.

:::predict Welche Belege rechtfertigen es, die Taschenlampen-App als verdächtig zu behandeln, und was beweisen sie nicht?
Belege: Die App stammt aus einer Werbeanzeige, verbrauchte den größten Teil des gemeldeten mobilen Datenvolumens und forderte Kontakte- und SMS-Zugriff an, der nicht zu ihrem Zweck passt. Das rechtfertigt eine Prüfung und Entfernung nach Richtlinie, beweist aber weder, welche Daten das Gerät verlassen haben, noch eine konkrete Bedrohung.
:::
