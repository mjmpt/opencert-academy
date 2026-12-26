---
id: aplus-l-2-1.7
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.7]
lang: de
title: "Anwendungen unter Windows installieren und konfigurieren"
summary: "So prüfen Sie Systemanforderungen, wählen Installationsquellen und -methoden, gehen mit 32-Bit- und 64-Bit-Apps, Lizenzierung sowie Berechtigungen um und bewerten die Auswirkungen einer Installation auf Gerät, Netzwerk und Geschäftsbetrieb."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows/deployment/windows-deployment-scenarios-and-tools
    title: "Windows deployment scenarios and tools (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["deployment"]
  - url: https://learn.microsoft.com/en-us/intune/intune-service/fundamentals/what-is-intune
    title: "What is Microsoft Intune (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["intune"]
  - url: https://www.microsoft.com/en-us/licensing/default
    title: "Microsoft Licensing"
    checked: 2026-11-24
    expect: ["licensing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Das Marketingteam benötigt vor einer Produkteinführung nächste Woche eine Videoschnitt-Suite auf sechs Laptops. Auf der Seite des Herstellers stehen die Anforderungen: ein 64-Bit-Betriebssystem, 16 GB RAM, eine GPU mit 4 GB Videospeicher, 50 GB freier Speicherplatz und eine Internetverbindung für die Lizenzaktivierung. Zwei der Laptops haben nur 8 GB RAM, einer besitzt lediglich integrierte Grafik, und das Installationspaket ist ein 12 GB großer Download, den sechs Personen gleichzeitig über dieselbe Büro-Internetleitung laden würden. Sie müssen die Installation so planen, dass sie funktioniert und den Bürobetrieb nicht stört.
:::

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

### Installations- und Verteilungsfehler eingrenzen

Ermitteln Sie bei einem fehlgeschlagenen Installationsvorgang zuerst, in welcher Phase der Fehler auftritt. Wird der Download nicht abgeschlossen, prüfen Sie zuerst den Zugriff auf die Quelle und die Netzwerkkapazität. Startet das Installationsprogramm, meldet aber eine fehlende Komponente, prüfen Sie die Abhängigkeiten. Ein Berechtigungsfehler auf einem verwalteten Gerät gehört in den genehmigten Verteilungs- oder Freigabeprozess für Administratorrechte. Geben Sie dem Benutzer nicht dauerhaft ein Administratorkonto. Bestätigen Sie, dass das Paket vom Hersteller oder dem Verteilungstool der Organisation stammt und die erwartete Signatur trägt.

Prüfen Sie nach einer Verteilung mehr als die Erfolgsmeldung des Tools. Kontrollieren Sie die installierte Version auf dem Zielgerät, starten Sie die Anwendung mit einem Standardbenutzer, öffnen Sie ein typisches Projekt und bestätigen Sie die Lizenzaktivierung. Prüfen Sie im Verwaltungstool den Status jedes Geräts, um zu sehen, welche Laptops fehlgeschlagen sind und warum. Dokumentieren Sie Paketversion, Verteilungsgruppe, Neustartanforderung und Supportverantwortung. Betrifft der Fehler nur ein Gerät, vergleichen Sie vor Änderungen am Paket dessen OS-Version, freien Speicher, RAM, Grafik und ausstehende Updates mit einem erfolgreichen Pilotgerät.

Behandeln Sie den Kompatibilitätsmodus als dokumentierte Ausnahme. Testen Sie den tatsächlichen Geschäftsablauf, notieren Sie die Windows-Einstellung und bestätigen Sie, dass der Anwendungsverantwortliche eingeschränkte Funktionen akzeptiert. Benötigt die Software ein altes Betriebssystem, verwenden Sie eine isolierte VM oder eine genehmigte Remote-Anwendung nur mit gültiger Lizenz und Supportplanung. Aus einer Kompatibilitätslösung darf keine undokumentierte dauerhafte Abhängigkeit werden.

### Deinstallieren und reparieren

Wenn sich eine Anwendung fehlerhaft verhält, versuchen Sie **Reparieren** oder **Ändern** unter **Einstellungen > Apps > Installierte Apps** (oder Programme und Features), bevor Sie neu installieren. Deinstallieren Sie sauber, wenn eine App ausgemustert wird, und entfernen Sie verbleibende Lizenzen sowie Verknüpfungen. Bei verwalteten Apps deinstallieren Sie über das Verwaltungstool, damit sie nicht automatisch wieder installiert wird.

### Netzwerkauswirkung verringern

Große Installer und Updates können die Leitung einer Außenstelle auslasten. Mögliche Maßnahmen sind ein einmaliger Download auf eine lokale Freigabe, die Nutzung von **Übermittlungsoptimierung**, sodass PCs Update-Inhalte untereinander teilen, die Planung von Installationen außerhalb der Geschäftszeiten sowie Bandbreitenbegrenzungen im Verteilungstool. Stimmen Sie große Rollouts mit dem Netzwerkteam ab.

Halten Sie die Pilotergebnisse im Change-Ticket fest, bevor Sie den breiteren Rollout freigeben.

```oca-lab
{
  "id": "aplus-l-2-1-7-app-rollout-branch",
  "type": "branch",
  "title": "Verteilung der Videosoftware planen",
  "prompt": "Nutzen Sie Geräteinventar und Pilotbefunde, um einen unterstützten Verteilungsweg zu wählen.",
  "start": "inventory",
  "nodes": {
    "inventory": {
      "prompt": "Sechs Laptops benötigen die Videosoftware. Drei erfüllen die Anforderungen, bei zwei muss der Arbeitsspeicher erweitert werden und einer hat nur integrierte Grafik. Was sollte die Technikerin oder der Techniker vor der Verteilung tun?",
      "choices": [
        {
          "label": "Die drei geeigneten Geräte im Pilot belassen, für zwei RAM-Aufrüstungen veranlassen und den Laptop mit ungeeigneter Grafik vor der Zuweisung durch ein Leih- oder Ersatzgerät ersetzen.",
          "next": "rollout",
          "verdict": "best",
          "outcome": "Gerätebereitschaft wird vor der Installation geklärt",
          "explain": "Die veröffentlichten Anforderungen passen nicht zu jedem Gerät. Gestaffelte Hardwareänderungen und ein geeignetes Ersatzgerät verhindern fehlgeschlagene Installationen und eine Zuweisung an einen nicht unterstützten Laptop."
        },
        {
          "label": "Das Installationsprogramm gleichzeitig auf alle sechs Laptops verteilen und die Benutzer herausfinden lassen, welche Geräte es ausführen können.",
          "verdict": "avoid",
          "outcome": "Bekannte Anforderungen und Netzwerkauswirkung werden ignoriert",
          "explain": "Das Inventar zeigt bereits Geräte, die Anforderungen nicht erfüllen. Sechs große Downloads können außerdem die Büroleitung belasten. Nutzen Sie einen Pilot und beheben Sie Gerätelücken vor der breiten Verteilung."
        }
      ]
    },
    "rollout": {
      "prompt": "Der Pilot startet und rendert ein Beispielprojekt erfolgreich. Was ist der nächste sichere Schritt für die Verteilung?",
      "choices": [
        {
          "label": "Lizenzzuweisung und Version prüfen, ein signiertes Installationspaket auf der lokalen Freigabe bereitstellen und außerhalb der Stoßzeiten mit Neustartfrist an die genehmigte Gerätegruppe verteilen.",
          "verdict": "best",
          "outcome": "Die breite Verteilung ist kontrolliert und nachvollziehbar",
          "explain": "Ein erfolgreicher Pilot spricht für die Verteilung. Lizenz, Paketintegrität, Zeitpunkt und Neustartplanung bleiben wichtig. Das Verwaltungstool kann erfolgreiche und fehlgeschlagene Geräte melden."
        },
        {
          "label": "Alle Benutzer das Installationsprogramm gleichzeitig während der Arbeitszeit herunterladen lassen und bei einer Nachfrage ein gemeinsames Administratorkennwort verwenden.",
          "verdict": "avoid",
          "outcome": "Bandbreite und Kontrollen für Konten werden geschwächt",
          "explain": "Gleichzeitige Downloads können die Büroleitung auslasten und ein gemeinsames Administratorkennwort verhindert Nachvollziehbarkeit. Verwenden Sie verwaltete Verteilung und genehmigte Rechteerhöhung."
        }
      ]
    }
  },
  "trademark": "Illustrative Übung zur Anwendungsverteilung. Windows ist eine Marke der Microsoft Corporation. OpenCert Academy ist nicht mit Microsoft oder CompTIA verbunden und wird von diesen nicht unterstützt."
}
```

:::warning Häufige Fehler
- **Die Anforderungsprüfung überspringen.** Zu schwache Geräte führen zu langsamen, abstürzenden Apps und neuen Tickets.
- **Benutzenden dauerhafte Administratorrechte geben**, damit sie Software installieren können.
- **Von inoffiziellen Spiegelseiten herunterladen.** Installer können mit Schadsoftware manipuliert sein.
- **Lizenzierung ignorieren.** Nicht lizenzierte Installationen schaffen rechtliche und finanzielle Risiken.
- **Sechs große Downloads gleichzeitig** während der Arbeitszeit über eine kleine Büroleitung starten.
- **Eine 32-Bit-Version installieren, wenn eine 64-Bit-Version benötigt wird** für speicherintensive Aufgaben.
:::

:::predict Eine signierte Anwendung lässt sich auf einem Pilotlaptop installieren, scheitert aber für einen Standardbenutzer, weil das Installationsprogramm in Program Files schreiben muss. Die übrigen Pilotprüfungen waren erfolgreich. Sollten Sie diesen Benutzer dauerhaft zum lokalen Administrator machen?
Nein. Verwenden Sie den genehmigten Freigabeprozess für Administratorrechte oder verteilen Sie die Anwendung mit den erforderlichen Berechtigungen über das Verwaltungstool. Testen Sie anschließend Start, Lizenzaktivierung und die echte Benutzeraufgabe unter einem Standardkonto. Dokumentieren Sie das Verteilungsergebnis und entfernen Sie eine temporäre Rechteerhöhung. Dauerhafte Administratorrechte gehen über den Bedarf dieser Installation hinaus und schwächen die Sicherheitsgrenze des Geräts.
:::

:::exam-lens Prüfungsschwerpunkt
- Prüfen Sie Systemanforderungen: Betriebssystem, 32/64-Bit, CPU, RAM, Speicherplatz, Grafik, Dongles.
- Wählen Sie Installationsquellen und -methoden einschließlich ISO-Einbindung und verwalteter Bereitstellung.
- Berücksichtigen Sie Berechtigungen, Lizenzierung und Sicherheit von Installern.
- Bewerten Sie Auswirkungen auf Gerät, Netzwerk, Betrieb und Geschäft.
:::

## Zusammenfassung

- Prüfen Sie die Anforderungen vor der Installation auf jedem Zielgerät.
- Nutzen Sie vertrauenswürdige, signierte Quellen; binden Sie ISOs ein oder verteilen Sie über Verwaltungstools.
- Vergeben Sie keine Administratorrechte an Endanwendende; nutzen Sie verwaltete Installationen.
- Verfolgen Sie Lizenzen und Zuständigkeiten nach.
- Planen Sie Downloads und Neustarts so, dass Netzwerk- und Betriebsunterbrechungen gering bleiben.
