---
id: aplus-l-2-1.5
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.5]
lang: de
title: "Windows-Einstellungen-App: die Seiten für den Technikeralltag"
summary: "So nutzen Sie die Einstellungen-App von Windows 10 und 11 für System, Geräte, Netzwerk, Personalisierung, Apps, Konten, Zeit und Sprache, Spielen, Barrierefreiheit, Datenschutz und Sicherheit sowie Windows Update und wie sie älteren Werkzeugen entspricht."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows/deployment/update/waas-quick-start
    title: "Windows Update quick start (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows update"]
  - url: https://learn.microsoft.com/en-us/windows/security/identity-protection/hello-for-business/
    title: "Windows Hello for Business (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows hello"]
  - url: https://learn.microsoft.com/en-us/windows/whats-new/windows-11-requirements
    title: "Windows 11 requirements (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows 11"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Der neue Windows-11-Laptop einer neu eingestellten Mitarbeiterin hat am ersten Tag mehrere Probleme: Die Uhr geht eine Stunde nach, die Tastatur gibt falsche Zeichen ein, ein großes Update steht aus und fordert während Besprechungen ständig zum Neustart auf, die Kamera funktioniert in der Video-App nicht und die Mitarbeiterin möchte sich per Gesichtserkennung anmelden. Jedes dieser Probleme wird über eine Seite in den Einstellungen gelöst, und wer weiß, wo sich welche Option befindet, spart bei jedem Einsatz am Schreibtisch Zeit.
:::

## Was Sie wissen müssen

### Einstellungen öffnen

Drücken Sie **Win + I** oder klicken Sie mit der rechten Maustaste auf Start und wählen Sie Einstellungen. Das Suchfeld oben findet Einstellungen nach Namen. Viele Seiten sind auch direkt über `ms-settings:`-URIs erreichbar, zum Beispiel `ms-settings:windowsupdate`.

### Kategorien der Einstellungen (Windows 11)

| Kategorie | Wichtige Aufgaben |
|---|---|
| System | Bildschirm, Sound, Benachrichtigungen, Fokus, Strom und Akku, Speicher (Speicheroptimierung), Multitasking, Aktivierung, Remotedesktop, Info |
| Bluetooth und Geräte | Geräte koppeln, Drucker und Scanner, Maus, Touchpad, Stift, Automatische Wiedergabe, USB |
| Netzwerk und Internet | WLAN, Ethernet, VPN, Mobiler Hotspot, Proxy, Flugzeugmodus, Erweiterte Netzwerkeinstellungen (Adapter, Datennutzung, Netzwerk zurücksetzen) |
| Personalisierung | Hintergrund, Farben, Designs, Sperrbildschirm, Start, Taskleiste |
| Apps | Installierte Apps, Standard-Apps, Autostart, Optionale Features |
| Konten | Ihre Infos, E-Mail-Konten, Anmeldeoptionen (PIN, Windows Hello Gesicht und Fingerabdruck, Sicherheitsschlüssel), Familie, Auf Geschäfts- oder Schulkonto zugreifen |
| Zeit und Sprache | Datum und Uhrzeit, Zeitzone, Sprache und Region, Tastaturlayouts |
| Spielen | Spielmodus, Aufzeichnungen |
| Barrierefreiheit | Textgröße, Bildschirmlupe, Farbfilter, Sprachausgabe, Untertitel, Tastatur- und Mausoptionen |
| Datenschutz und Sicherheit | Windows-Sicherheit, Mein Gerät suchen, Geräteverschlüsselung, App-Berechtigungen (Kamera, Mikrofon, Standort) |
| Windows Update | Nach Updates suchen, aussetzen, Nutzungszeit, Updateverlauf, erweiterte Optionen, Windows-Insider-Programm |

Windows 10 gruppiert einige dieser Punkte anders (zum Beispiel enthält **Update und Sicherheit** sowohl Windows Update als auch Windows-Sicherheit), die Einstellungen selbst sind aber identisch vorhanden.

### Einstellungen für Windows Update

- **Nutzungszeit**: Windows vermeidet Neustarts während dieser Stunden.
- **Updates aussetzen**: Updates für einen begrenzten Zeitraum verschieben.
- **Erweiterte Optionen**: Updates für andere Microsoft-Produkte erhalten, über Neustarts benachrichtigen, Übermittlungsoptimierung, optionale Updates (einschließlich einiger Treiberupdates).
- **Updateverlauf**: installierte Updates einsehen und ein problematisches Update deinstallieren.

In Unternehmen wird das Updateverhalten häufig über Richtlinien (Gruppenrichtlinien, Intune) gesteuert, und auf der Seite erscheint der Hinweis „Einige Einstellungen werden von Ihrer Organisation verwaltet“.

### Konten und Anmeldeoptionen

Windows Hello ermöglicht die Anmeldung per **PIN**, **Gesichtserkennung** (erfordert eine IR-Kamera) oder **Fingerabdruck**. Die PIN ist an das jeweilige Gerät gebunden, wodurch sie sicherer ist als die Wiederverwendung eines Passworts. **Auf Geschäfts- oder Schulkonto zugreifen** verbindet das Gerät mit Microsoft Entra ID oder einer Domänenumgebung.

### Datenschutzberechtigungen

Apps benötigen Berechtigungen für den Zugriff auf Kamera, Mikrofon, Standort, Kontakte und andere Daten. Eine Kamera, die in einer App funktioniert, in einer anderen aber nicht, wird oft durch diese Einstellungen blockiert. Manche Laptops besitzen zudem einen physischen Kameraschalter, eine Abdeckung oder eine Funktionstaste, die die Kamera deaktiviert.

### Standard-Apps und optionale Features

**Apps > Standard-Apps** legt fest, welche App den jeweiligen Dateityp und Linktyp öffnet, etwa welcher Browser Weblinks oder welche App PDF-Dateien öffnet. Benutzende ändern dies oft versehentlich bei der Installation von Software. **System > Optionale Features** (in manchen Versionen Apps > Optionale Features) fügt Komponenten wie zusätzliche Schriftarten, Sprachfunktionen, den OpenSSH-Client und -Server sowie ältere Werkzeuge hinzu. **Apps > Autostart** listet Apps auf, die bei der Anmeldung starten, jeweils mit einem Ein-/Ausschalter. Zusammen mit **Installierte Apps** decken diese Seiten die meisten Aufgaben zur Anwendungskonfiguration ohne Öffnen der Systemsteuerung ab.

### Vor dem Zurücksetzen den Zustand dokumentieren

Erfassen Sie vor einem Netzwerkreset, wie der PC verbunden ist, welche VPN-Verbindung benötigt wird und ob die Person den Schlüssel oder die Zugangsinformationen dafür besitzt. Ein Reset ist keine neutrale Diagnose. Bei einem verwalteten Gerät kann ein späterer Richtlinienabgleich zwar Einstellungen erneut bereitstellen, aber er garantiert nicht, dass ein VPN-Client sofort wieder funktioniert. Planen Sie den Vorgang deshalb so, dass die Person nicht ohne Verbindung zur Zentrale bleibt.

Prüfen Sie bei Speicherproblemen zuerst, welche Kategorien den belegten Platz verursachen und welche Daten die Person behalten muss. Löschen Sie keine persönlichen Dateien, nur weil Storage Sense oder eine Empfehlung sie als entbehrlich darstellt. Fragen Sie nach Arbeitsabläufen, die auf lokale Downloads, Synchronisierung oder Offline-Dateien angewiesen sind. Testen Sie nach einer Bereinigung die Anwendung, die den Speicherfehler gemeldet hat, und nicht nur die angezeigte freie Kapazität.

Bei einem Updateproblem helfen Version, Fehlertext, Zeitpunkt und Vergleich mit einem zweiten betroffenen Gerät. Diese Angaben trennen ein einzelnes Anwendungsproblem von einem breiteren Updateproblem. Prüfen Sie außerdem, ob der PC verwaltet wird und welche Wartungsfenster gelten. Ändern Sie nicht gleichzeitig aktive Zeiten, Updatepause und Richtlinienwerte; sonst ist die Ursache für den späteren Neustart schwer zu erkennen. Nach jeder gezielten Änderung prüfen Sie Updateverlauf und ursprüngliche Aufgabe und tragen die Ergebnisse in das Ticket ein.

## So funktioniert es in der Praxis

```text
1. Uhrzeit geht eine Stunde nach
   Einstellungen > Zeit und Sprache > Datum und Uhrzeit: Zeitzone automatisch festlegen EIN
   (oder die richtige Zeitzone auswählen); Jetzt synchronisieren
2. Falsche Tastaturzeichen
   Zeit und Sprache > Sprache und Region > Bevorzugte Sprachen > Sprachoptionen:
   richtiges Tastaturlayout hinzufügen, falsches entfernen
3. Updates starten während Besprechungen neu
   Windows Update > Erweiterte Optionen > Nutzungszeit: 08:00 bis 18:00
   Jetzt installieren und in der Mittagspause neu starten; danach Updateverlauf prüfen
4. Kamera funktioniert in der Video-App nicht
   Datenschutz und Sicherheit > Kamera: Kamerazugriff EIN, Apps den Zugriff auf Ihre Kamera erlauben EIN,
   Video-App EIN; physische Kameraabdeckung prüfen
5. Anmeldung per Gesichtserkennung
   Konten > Anmeldeoptionen > Gesichtserkennung (Windows Hello) > Einrichten
```

### Speicher und Netzwerk zurücksetzen

Zwei Seiten in den Einstellungen lösen viele Tickets. **System > Speicher** zeigt, was Speicherplatz belegt, kann die **Speicheroptimierung** einschalten, die temporäre Dateien und alte Papierkorbelemente automatisch entfernt, und bietet Bereinigungsempfehlungen. **Netzwerk und Internet > Erweiterte Netzwerkeinstellungen > Netzwerk zurücksetzen** entfernt alle Netzwerkadapter, installiert sie neu und setzt Netzwerkkomponenten auf Standardwerte zurück. Das behebt hartnäckige Verbindungsprobleme, entfernt aber auch virtuelle Adapter von VPN-Clients sowie gespeicherte WLAN-Netzwerke. Warnen Sie daher die anwendende Person vorab und beachten Sie, dass der VPN-Client eventuell neu installiert werden muss.

### Einstellungen und zentrale Verwaltung

Auf verwalteten PCs sind einige Seiten ausgegraut und mit dem Hinweis versehen, dass sie von der Organisation verwaltet werden. Das ist gewollt; ändern Sie die Richtlinie im Verwaltungswerkzeug und nicht lokal auf dem Gerät. Wenn Sie eine Einstellung auf einem PC ändern, um ein Problem zu beheben, klären Sie, ob daraus eine Richtlinie werden sollte, damit jeder PC dieselbe Korrektur erhält.

Bestätigen Sie jede Lösung gemeinsam mit der betroffenen Person, bevor Sie den Schreibtisch verlassen, und notieren Sie alle geänderten Einstellungen im Ticket, damit die Checkliste für die Geräteeinrichtung bei der nächsten Neueinstellung aktualisiert werden kann.

:::warning Häufige Fehler
- **In der Systemsteuerung nach Einstellungen suchen, die umgezogen sind.** Nutzen Sie das Suchfeld der Einstellungen.
- **Updates unbegrenzt aussetzen.** Updates laufen nach Ablauf der Pause automatisch wieder an, und lange Pausen lassen PCs ungepatcht.
- **App-Berechtigungen vergessen**, wenn ein Gerät in einer App funktioniert und in einer anderen nicht.
- **Netzwerk zurücksetzen ohne Vorwarnung ausführen.** VPN-Adapter und gespeicherte Netzwerke gehen dabei verloren.
- **Zentral verwaltete Einstellungen lokal ändern.** Die Richtlinie setzt sie wieder zurück.
:::

:::predict Eine Video-App kann die Kamera nicht verwenden. Der Windows-Kamerazugriff ist eingeschaltet, in der integrierten Kamera-App funktioniert die Kamera, aber die betroffene App ist in der Liste der Apps mit Kamerazugriff ausgeschaltet. Sollten Sie zuerst den Kameratreiber neu installieren?
Nein. Hardware und systemweite Berechtigung funktionieren bereits in einer anderen zugelassenen App. Aktivieren Sie den Kamerazugriff für die betroffene App, sofern die Organisationsrichtlinie dies erlaubt, prüfen Sie den physischen Verschluss und testen Sie erneut. Funktioniert es weiterhin nicht, prüfen Sie die in der App ausgewählte Kamera und deren eigene Berechtigungen, bevor Sie den Treiber ändern.
:::

:::exam-lens Prüfungsschwerpunkt
- Navigieren Sie durch die Kategorien der Einstellungen, um System, Geräte, Netzwerk, Personalisierung, Apps, Konten, Zeit und Sprache, Spielen, Barrierefreiheit, Datenschutz und Sicherheit sowie Updates zu konfigurieren.
- Konfigurieren Sie Optionen von Windows Update: Nutzungszeit, Aussetzen, Verlauf, optionale Updates.
- Richten Sie Anmeldeoptionen einschließlich Windows Hello und PIN ein.
- Beheben Sie Probleme mit App-Berechtigungen für Kamera, Mikrofon und Standort.
:::

## Zusammenfassung

- Win + I öffnet die Einstellungen; die Suche findet Seiten schnell.
- Windows Update bietet Nutzungszeit, Aussetzen, Verlauf und Deinstallation.
- Konten > Anmeldeoptionen richtet PIN, Gesichtserkennung und Fingerabdruck ein.
- Datenschutz und Sicherheit steuert den App-Zugriff auf Kamera, Mikrofon und Standort.
- Speicheroptimierung gibt Speicherplatz frei; Netzwerk zurücksetzen löst hartnäckige Netzwerkprobleme mit Nebenwirkungen.
