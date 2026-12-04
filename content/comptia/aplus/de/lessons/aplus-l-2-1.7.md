---
id: aplus-l-2-1.7
exam: aplus
lang: de
title: "Anwendungen unter Windows installieren und konfigurieren"
summary: "So prüfen Sie Systemanforderungen, wählen Installationsquellen und -methoden, gehen mit 32-Bit- und 64-Bit-Apps, Lizenzierung sowie Berechtigungen um und bewerten die Auswirkungen einer Installation auf Gerät, Netzwerk und Geschäftsbetrieb."
---

## Szenario

Das Marketingteam benötigt vor einer Produkteinführung nächste Woche eine Videoschnitt-Suite auf sechs Laptops. Auf der Seite des Herstellers stehen die Anforderungen: ein 64-Bit-Betriebssystem, 16 GB RAM, eine GPU mit 4 GB Videospeicher, 50 GB freier Speicherplatz und eine Internetverbindung für die Lizenzaktivierung. Zwei der Laptops haben nur 8 GB RAM, einer besitzt lediglich integrierte Grafik, und das Installationspaket ist ein 12 GB großer Download, den sechs Personen gleichzeitig über dieselbe Büro-Internetleitung laden würden. Sie müssen die Installation so planen, dass sie funktioniert und den Bürobetrieb nicht stört.

## Was Sie wissen müssen

### Systemanforderungen

Vergleichen Sie vor der Installation die Anforderungen der Anwendung mit jedem Gerät:

- **Betriebssystemversion und Architektur**: 32-Bit-Apps (x86) laufen auf 64-Bit-Windows über eine Kompatibilitätsschicht; 64-Bit-Apps (x64) benötigen ein 64-Bit-Windows. ARM-basierte Windows-Geräte führen ARM64-Apps nativ aus und emulieren viele x64-Apps.
- **CPU**, **RAM** und **Speicherplatz** (sowohl Installationsgröße als auch Arbeitsbereich).
- **Grafik**: dedizierte GPU, Videospeicher und Treiberversion für Design- und Videoanwendungen.
- **Externe Hardware-Token** oder Dongles für manche lizenzierte Software.
- **Abhängigkeiten**: Laufzeitumgebungen wie .NET oder Visual C++ Redistributables.

Prüfen Sie Gerätedaten unter **Einstellungen > System > Info**, auf der Registerkarte Leistung des Task-Managers oder mit `msinfo32`.

### Installationsquellen

- **Microsoft Store**: verwaltet, bei vielen Apps in einer Sandbox isoliert, aktualisiert automatisch.
- **Hersteller-Installer**: `.exe`- oder `.msi`-Downloads von der Website des Herstellers. Prüfen Sie digitale Signaturen und laden Sie nur aus offiziellen Quellen herunter.
- **Physische Datenträger oder ISO-Dateien**: Hängen Sie eine ISO-Datei per Doppelklick im Datei-Explorer ein.
- **Netzwerkfreigaben** und **Softwareverteilungstools**: MDM/UEM, Configuration Manager oder Paketmanager wie `winget`.

### Installationsmethoden

- **Interaktive Installation**: Installer ausführen und den Eingabeaufforderungen folgen.
- **Unbeaufsichtigte Installation (Silent Install)**: Befehlszeilenparameter (zum Beispiel `msiexec /i app.msi /qn`) für die Automatisierung.
- **Verwaltete Bereitstellung**: Apps im Verwaltungstool Geräte- oder Benutzergruppen zuweisen; der Agent installiert sie, meldet den Erfolg und übernimmt Updates.

### Berechtigungen und Sicherheit

Die meisten Desktop-Installer benötigen **Administratorrechte**. Standardbenutzende können keine Software installieren, die in Programme oder den Systembereich der Registrierung schreibt, was das System schützt. Nutzen Sie Genehmigungsabläufe durch Administratoren, verwaltete Bereitstellung oder den Store, statt Benutzenden dauerhaft Administratorrechte zu geben. Prüfen Sie, ob der Installer vom Hersteller signiert ist; unsignierte oder unerwartete Herausgeber sind ein Warnsignal.

### Lizenzierung

Anwendungen nutzen unterschiedliche Lizenzmodelle: **pro Benutzer**, **pro Gerät**, **Concurrent** (eine festgelegte Anzahl gleichzeitiger Nutzungen), **Abonnement** sowie **Open-Source**-Lizenzen mit eigenen Bedingungen. Verfolgen Sie Lizenzen und Aktivierungen nach und entfernen Sie Lizenzen, wenn Mitarbeitende ausscheiden oder Geräte ausgemustert werden.

### Auswirkungen berücksichtigen

| Bereich | Fragen, die Sie klären sollten |
|---|---|
| Gerät | Sinkt die Leistung? Genug Speicherplatz? Konflikte mit vorhandenen Apps oder Treibern? |
| Netzwerk | Wie groß ist der Download? Laufen Updates zu Stoßzeiten? |
| Betrieb | Erfordert die Installation einen Neustart oder Ausfallzeit? |
| Geschäft | Ist die Software genehmigt, lizenziert und unterstützt? Wer ist zuständig? |
| Sicherheit | Ist die Quelle vertrauenswürdig? Welche Berechtigungen und Datenzugriffe verlangt sie? |

### Kompatibilitätsoptionen für Anwendungen

Ältere Anwendungen schlagen auf neueren Windows-Versionen manchmal fehl. Prüfen Sie zuerst die aktuelle Version des Herstellers. Wenn keine existiert, klicken Sie mit der rechten Maustaste auf das Programm und nutzen Sie **Eigenschaften > Kompatibilität**, um es im Kompatibilitätsmodus für eine ältere Windows-Version oder als Administrator auszuführen, wobei Letzteres nur der letzte Ausweg sein sollte. Für Anwendungen, die ein altes Betriebssystem erfordern, kommen eine VM, eine auf einem Server bereitgestellte Remote-Anwendung oder ein Ersatzprodukt infrage. Dokumentieren Sie den Workaround in der Wissensdatenbank, damit die nächste Fachkraft die Recherche nicht wiederholen muss, und nehmen Sie die Anwendung in die Risikoliste für die nächste Erneuerungswelle auf.

### Vor der breiten Verteilung testen

Installieren Sie neue Anwendungen und größere Updates zuerst auf einer kleinen Pilotgruppe: ein oder zwei Personen aus dem Team, das die Software am intensivsten nutzt. Bitten Sie sie, einige Tage lang ihre echten täglichen Aufgaben auszuführen und Probleme zu melden. Ein kurzer Pilot deckt fehlende Abhängigkeiten, geänderte Dateizuordnungen und Add-In-Konflikte auf, bevor alle betroffen sind.

## So funktioniert es in der Praxis

```text
1. Alle sechs Laptops inventarisieren:
   PS> Get-CimInstance Win32_ComputerSystem | Select Name, TotalPhysicalMemory
   PS> Get-CimInstance Win32_VideoController | Select Name, AdapterRAM
   -> 3 erfüllen die Anforderungen; 2 brauchen ein RAM-Upgrade; 1 hat nur integrierte Grafik
2. Change anlegen: RAM für zwei Laptops bestellen; Gerät für den dritten ersetzen oder Leihgerät stellen
3. Installer einmalig auf den Dateiserver laden; Hashwert und Signatur prüfen
4. Über das Verwaltungstool an die Gerätegruppe "Marketing-Video" verteilen,
   außerhalb der Geschäftszeiten, mit Neustart-Frist
5. Lizenzen im Herstellerportal den benannten Personen zuweisen
6. Zuerst auf einem Laptop testen: öffnen, Beispielprojekt rendern, GPU-Auslastung im Task-Manager prüfen
7. Dokumentieren: Version, Lizenzanzahl, Verantwortliche (Marketingleitung), Supportkontakt
```

Für eine Einzelinstallation mit `winget`:

```text
PS> winget search "video editor"
PS> winget install --id Vendor.VideoSuite --scope machine
```

### Deinstallieren und reparieren

Wenn sich eine Anwendung fehlerhaft verhält, versuchen Sie **Reparieren** oder **Ändern** unter **Einstellungen > Apps > Installierte Apps** (oder Programme und Features), bevor Sie neu installieren. Deinstallieren Sie sauber, wenn eine App ausgemustert wird, und entfernen Sie verbleibende Lizenzen sowie Verknüpfungen. Bei verwalteten Apps deinstallieren Sie über das Verwaltungstool, damit sie nicht automatisch wieder installiert wird.

### Netzwerkauswirkung verringern

Große Installer und Updates können die Leitung einer Außenstelle auslasten. Mögliche Maßnahmen sind ein einmaliger Download auf eine lokale Freigabe, die Nutzung von **Übermittlungsoptimierung**, sodass PCs Update-Inhalte untereinander teilen, die Planung von Installationen außerhalb der Geschäftszeiten sowie Bandbreitenbegrenzungen im Verteilungstool. Stimmen Sie große Rollouts mit dem Netzwerkteam ab.

Halten Sie die Pilotergebnisse im Change-Ticket fest, bevor Sie den breiteren Rollout freigeben.

## Häufige Fehler

- **Die Anforderungsprüfung überspringen.** Zu schwache Geräte führen zu langsamen, abstürzenden Apps und neuen Tickets.
- **Benutzenden dauerhafte Administratorrechte geben**, damit sie Software installieren können.
- **Von inoffiziellen Spiegelseiten herunterladen.** Installer können mit Schadsoftware manipuliert sein.
- **Lizenzierung ignorieren.** Nicht lizenzierte Installationen schaffen rechtliche und finanzielle Risiken.
- **Sechs große Downloads gleichzeitig** während der Arbeitszeit über eine kleine Büroleitung starten.
- **Eine 32-Bit-Version installieren, wenn eine 64-Bit-Version benötigt wird** für speicherintensive Aufgaben.

## Prüfungsschwerpunkt

- Prüfen Sie Systemanforderungen: Betriebssystem, 32/64-Bit, CPU, RAM, Speicherplatz, Grafik, Dongles.
- Wählen Sie Installationsquellen und -methoden einschließlich ISO-Einbindung und verwalteter Bereitstellung.
- Berücksichtigen Sie Berechtigungen, Lizenzierung und Sicherheit von Installern.
- Bewerten Sie Auswirkungen auf Gerät, Netzwerk, Betrieb und Geschäft.

## Zusammenfassung

- Prüfen Sie die Anforderungen vor der Installation auf jedem Zielgerät.
- Nutzen Sie vertrauenswürdige, signierte Quellen; binden Sie ISOs ein oder verteilen Sie über Verwaltungstools.
- Vergeben Sie keine Administratorrechte an Endanwendende; nutzen Sie verwaltete Installationen.
- Verfolgen Sie Lizenzen und Zuständigkeiten nach.
- Planen Sie Downloads und Neustarts so, dass Netzwerk- und Betriebsunterbrechungen gering bleiben.
