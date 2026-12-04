---
id: aplus-l-2-2.10
exam: aplus
lang: de
title: "Browser-Installation und Sicherheitseinstellungen"
summary: "So installieren Sie Browser aus vertrauenswürdigen Quellen, überprüfen Downloads, verwalten Erweiterungen und Plug-ins, nutzen Passwortmanager, sichern Verbindungen und Zertifikate ab und konfigurieren Pop-up-Blocker, Datenschutzeinstellungen, das Löschen von Daten, privates Surfen, Synchronisierung sowie Proxy-Einstellungen."
---

## Szenario

Der Browser einer Mitarbeiterin hat drei Symbolleisten, eine Suchmaschine, die sie nicht ausgewählt hat, ständige Pop-ups und eine Warnung auf der Gehaltsabrechnungsseite des Unternehmens mit dem Hinweis „Ihre Verbindung ist nicht privat“. Außerdem speichert sie alle ihre Passwörter in einer Textdatei auf dem Desktop. Sie müssen den Browser bereinigen, die Zertifikatswarnung erklären, eine sichere Passwortspeicherung einrichten und Einstellungen anwenden, die verhindern, dass dies erneut geschieht.

## Was Sie wissen müssen

### Browser sicher installieren

- Laden Sie Installationsdateien nur von der **offiziellen Website des Herstellers** oder aus dem App Store des Betriebssystems herunter.
- Überprüfen Sie das Installationsprogramm: Windows zeigt die **digitale Signatur** in den Dateieigenschaften an; Hersteller veröffentlichen oft **Hashes** (SHA-256), die Sie mit `Get-FileHash` vergleichen können.
- In Organisationen sollten Browser über Verwaltungswerkzeuge bereitgestellt werden, damit Versionen und Einstellungen kontrolliert bleiben.

### Erweiterungen und Plug-ins

Erweiterungen ergänzen Funktionen, können aber Webseiten auslesen und verändern, einschließlich Seiten mit Passwörtern und Bankdaten. Installieren Sie Erweiterungen nur aus dem **offiziellen Store** des Browsers, prüfen Sie Herausgeber und Berechtigungen, entfernen Sie nicht verwendete Erweiterungen und erlauben Sie per Richtlinie ausschließlich freigegebene Erweiterungen. Schädliche oder übernommene Erweiterungen sind eine häufige Ursache für Weiterleitungen und Pop-ups. Alte Plug-in-Technologien wie Flash sind verschwunden; moderne Browser benötigen sie nicht.

### Passwortmanager

**Integrierte Passwortmanager** von Browsern sowie eigenständige Passwortmanager-Apps speichern eindeutige Passwörter sicher, füllen sie nur auf der passenden Website aus (was vor Phishing schützt) und können starke Passwörter generieren. Schützen Sie den Manager mit einem starken Master-Passwort und MFA. Speichern Sie Passwörter niemals in Textdateien oder Tabellenkalkulationen.

### Sichere Verbindungen und Zertifikate

**HTTPS** nutzt TLS, um den Datenverkehr zu verschlüsseln und die Identität des Servers anhand eines **Zertifikats** zu überprüfen, das von einer vertrauenswürdigen Zertifizierungsstelle ausgestellt wurde. Browser zeigen ein Schloss- oder Website-Informationssymbol an. Warnungen erscheinen, wenn:

- Das Zertifikat abgelaufen ist.
- Der Name nicht zur Website passt.
- Das Zertifikat selbstsigniert ist oder von einer nicht vertrauenswürdigen Stelle stammt.
- Etwas den Datenverkehr abfängt (ein On-Path-Angriff oder ein Captive Portal).

Klicken Sie bei Websites, auf denen Anmeldedaten eingegeben werden, Zertifikatswarnungen nicht einfach weg. Melden Sie diese der IT. In Unternehmen verwenden interne Websites manchmal Zertifikate einer **internen Zertifizierungsstelle (CA)**, der Firmengeräte vertrauen.

### Wichtige Einstellungen

| Einstellung | Zweck |
|---|---|
| Pop-up-Blocker | Blockiert unerwünschte Fenster; Ausnahmen für vertrauenswürdige Geschäftswebsites erlauben |
| Browserdaten löschen | Entfernt Cache, Cookies und Verlauf; behebt manche Website-Fehler |
| Cache leeren | Erzwingt das Laden aktueller Seitenkopien |
| Privates / Inkognito-Surfen | Speichert nach dem Schließen keinen Verlauf und keine Cookies; verbirgt Aktivitäten nicht vor dem Netzwerk oder dem Arbeitgeber |
| Synchronisierung | Synchronisiert Lesezeichen, Passwörter und Einstellungen geräteübergreifend über ein angemeldetes Profil |
| Werbeblocker und Tracking-Schutz | Reduzieren Werbung und Tracking-Skripte |
| Proxy-Einstellungen | Leiten den Datenverkehr über einen Unternehmensproxy |
| Sicheres DNS (DNS over HTTPS) | Verschlüsselt DNS-Abfragen |
| Safe Browsing / SmartScreen | Warnt vor bekannten bösartigen Websites und Downloads |
| Standardsuchmaschine und Startseite | Werden häufig durch Adware verändert; auf die freigegebene Einstellung zurücksetzen |

### Profile

Browser unterstützen getrennte **Profile** für die berufliche und private Nutzung, sodass Cookies, Passwörter und Erweiterungen voneinander getrennt bleiben. Eine Unternehmensrichtlinie kann die Anmeldung an einem Arbeitsprofil vorschreiben.

### Browser in einem Unternehmen verwalten

In Organisationen werden Browser zentral statt einzeln konfiguriert. Gruppenrichtlinien und MDM können Startseite und Suchmaschine festlegen, Erweiterungen zwangsinstallieren oder blockieren, SmartScreen oder Safe Browsing aktivieren, die Anmeldung an einem Arbeitsprofil vorschreiben, das Speichern und Synchronisieren von Passwörtern steuern sowie den Proxy einrichten. Browser-Updates sollten automatisch erfolgen, da Browser zu den am häufigsten angegriffenen Anwendungen auf einem PC gehören. Halten Sie die Anzahl unterstützter Browser klein, meist einen Hauptbrowser und eine Ausweichlösung, damit Richtlinien und Tests überschaubar bleiben. Wenn eine geschäftliche Webanwendung eine veraltete Browserfunktion benötigt, dokumentieren Sie dies als Risiko und bitten Sie den Anbieter um eine moderne Version, statt für alle eine unsichere Browserkonfiguration beizubehalten.

### Cookies und Website-Daten

Cookies speichern Anmeldesitzungen und Einstellungen. Das Löschen meldet Nutzende von Websites ab und kann Anmeldeschleifen sowie veraltete Seiteninhalte beheben. Drittanbieter-Cookies werden für das seitenübergreifende Tracking genutzt und zunehmend standardmäßig blockiert. Wenn Sie Probleme bei einer einzelnen Website beheben, löschen Sie nur deren Daten statt aller Browserdaten.

## So funktioniert es in der Praxis

```text
1. Unbekannte Erweiterungen entfernen: Browser-Menü > Erweiterungen > die drei Symbolleisten entfernen
2. Browser-Einstellungen auf Standard zurücksetzen (stellt Suchmaschine, Startseite und Startseiten-Tabs wieder her)
3. Zugehörige Programme unter Einstellungen > Apps deinstallieren; vollständigen Defender-Scan ausführen
4. Zertifikatswarnung auf der Gehaltsabrechnungsseite:
   - Zertifikat anzeigen: ausgestellt auf "payroll-portal.example", Seite ist "payroll.example.com" -> Namensabweichung
   - Nicht fortfahren; an die IT-Sicherheit melden; korrekte URL über den Intranet-Link prüfen
   - Ergebnis: Nutzende hatten eine täuschend ähnliche Phishing-Domain als Lesezeichen gespeichert -> Lesezeichen löschen, Passwörter zurücksetzen
5. Passwortmanager: Unternehmens-Passwortmanager aktivieren, aus dem Browser importieren,
   Textdatei auf dem Desktop sicher löschen, MFA für den Manager einschalten
6. Einstellungen: Pop-up-Blocker ein, SmartScreen ein, Tracking-Schutz ausgewogen,
   Erweiterungen per Richtlinie auf die freigegebene Liste beschränkt
```

Hash einer heruntergeladenen Browser-Installationsdatei überprüfen:

```text
PS> Get-FileHash .\BrowserSetup.exe -Algorithm SHA256
Algorithm Hash
SHA256    3A7F...C91D
```

Vergleichen Sie diesen Wert mit dem Hash auf der Website des Herstellers.

### Fehlerbehebung bei Browsern

Bei langsamen oder fehlerhaften Browsern: Browser aktualisieren, Erweiterungen einzeln deaktivieren, Cache und Cookies für die betroffene Website löschen, ein neues Profil testen und die Einstellungen zurücksetzen. Funktioniert eine Website in einem privaten Fenster, aber nicht im normalen Fenster, ist meist eine Erweiterung oder ein gespeichertes Cookie die Ursache. Funktioniert keine Website, prüfen Sie die Proxy-Einstellung und das Netzwerk.

Dokumentieren Sie im Ticket, was Sie entfernt und geändert haben, damit dieselbe Bereinigung wiederholt werden kann, falls das Problem erneut auftritt.

Fragen Sie eine Woche später bei der betroffenen Person nach, um sicherzustellen, dass keine Pop-ups zurückgekehrt sind.

## Häufige Fehler

- **Zertifikatswarnungen auf Anmeldeseiten wegklicken.**
- **Erweiterungen aus unbekannten Quellen installieren.**
- **Passwörter in Dateien speichern** oder mehrfach verwenden.
- **Glauben, dass privates Surfen Aktivitäten** vor dem Arbeitgeber oder dem Netzwerk verbirgt.
- **Den Pop-up-Blocker für eine einzige Website komplett abschalten**, statt eine Ausnahme hinzuzufügen.

## Prüfungsschwerpunkt

- Browser aus vertrauenswürdigen Quellen installieren sowie Signaturen und Hashes überprüfen.
- Erweiterungen und Plug-ins verwalten und Passwortmanager einsetzen.
- Sichere Verbindungen, Zertifikate und Warnmeldungen verstehen.
- Pop-up-Blocker, das Löschen von Daten, privates Surfen, Synchronisierung, Werbeblocker, Proxy und sicheres DNS konfigurieren.

## Zusammenfassung

- Installieren Sie Browser und Erweiterungen ausschließlich aus offiziellen Quellen.
- Nutzen Sie einen Passwortmanager mit MFA und niemals Textdateien.
- Zertifikatswarnungen auf Seiten mit Anmeldedaten bedeuten: anhalten und melden.
- Setzen Sie von Adware übernommene Browser zurück und entfernen Sie unbekannte Erweiterungen.
- Privates Surfen ist keine Anonymität.
