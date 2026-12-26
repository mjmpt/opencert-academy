---
id: aplus-l-2-1.9
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.9]
lang: de
title: "Betriebssysteme installieren und aktualisieren"
summary: "So planen und führen Sie Betriebssysteminstallationen und Upgrades durch: Startmethoden, Neuinstallation im Vergleich zum In-Place-Upgrade, Image-Bereitstellung, Partitionierung, Wahl des Dateisystems, Treiber sowie Prüfungen davor und danach."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows/deployment/windows-deployment-scenarios-and-tools
    title: "Windows deployment scenarios and tools (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["deployment"]
  - url: https://learn.microsoft.com/en-us/windows/whats-new/windows-11-requirements
    title: "Windows 11 requirements (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows 11"]
  - url: https://learn.microsoft.com/en-us/windows-hardware/manufacture/desktop/what-is-dism
    title: "What is DISM (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["dism"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Eine Schule muss während der Ferien 40 Labor-PCs von Windows 10 auf Windows 11 umstellen. Zwölf PCs bestehen die Hardwareprüfung nicht, auf acht PCs befinden sich Lehrkraftdaten, die erhalten bleiben müssen, und die übrigen können vollständig gelöscht werden. Außerdem gibt es für die Robotik-AG einen neuen Linux-PC. Sie müssen PC für PC entscheiden, ob ein In-Place-Upgrade, eine Neuinstallation oder ein neues Image sinnvoll ist, wie das jeweilige Installationsmedium gestartet wird und was danach zu prüfen ist.
:::

## Was Sie wissen müssen

### Vor der Installation

- **Hardwarekompatibilität**: Prüfen Sie die Anforderungen des Betriebssystems (für Windows 11: kompatible 64-Bit-CPU auf der Liste unterstützter Prozessoren, 4 GB RAM, 64 GB Speicherplatz, UEFI mit Secure Boot-Fähigkeit, TPM 2.0, kompatible Grafik). Die App **PC Health Check** oder ein Verwaltungstool zeigt die Gründe bei einer fehlgeschlagenen Prüfung an.
- **Anwendungs- und Treiberkompatibilität**: Stellen Sie sicher, dass benötigte Anwendungen und Treiber unter dem neuen Betriebssystem funktionieren.
- **Datensicherung**: Sichern Sie Benutzerdaten und erstellen Sie bei Upgrades nach Möglichkeit ein Abbild.
- **Lizenzierung** und **Aktivierung**.
- **Stromversorgung**: Schließen Sie Laptops an das Netzteil an; Upgrades können fehlschlagen, wenn der Akku leer läuft.

### Installationsarten

| Art | Was passiert | Wann einsetzen |
|---|---|---|
| In-Place-Upgrade | Installiert die neue Version über die alte und behält Apps, Einstellungen und Dateien | Unterstützte Hardware, zu erhaltende Daten, gleiche Architektur |
| Neuinstallation (Clean Install) | Löscht die Partition und installiert das System frisch | Neuanfang, Malware-Bereinigung, Architekturwechsel |
| Image-Bereitstellung | Spielt ein vorbereitetes Standard-Image auf | Viele identische PCs |
| Remote-Netzwerkinstallation | Startet über das Netzwerk (PXE) und installiert von einem Server | Schulungsräume und große Rollouts |
| Wiederherstellungspartition / Zurücksetzen | Installiert über das Wiederherstellungs-Image des Geräts oder „Diesen PC zurücksetzen“ neu | Rückkehr in einen bekannten, funktionierenden Zustand |
| Reparaturinstallation | In-Place-Neuinstallation derselben Version | Beschädigte Systemdateien beheben und Daten behalten |
| Zero-Touch / Provisioning | Das Gerät richtet sich bei der ersten Anmeldung über Cloud-Dienste selbst ein | Neue Unternehmensgeräte |

### Startmethoden

Installationsprogramme können von **USB-Sticks**, über das **Netzwerk (PXE)**, von **internen Wiederherstellungspartitionen**, **externen Laufwerken**, **optischen Medien** oder eingebundenen ISO-Dateien (für Upgrades direkt aus Windows heraus) gestartet werden. Ändern Sie die Startreihenfolge oder nutzen Sie das einmalige Boot-Menü (häufig F12, F11 oder Esc). Verwenden Sie den UEFI-Startmodus mit GPT-Datenträgern.

### Partitionierung und Dateisysteme

- **GPT** ist der moderne Partitionsstil und für den UEFI-Start erforderlich; **MBR** ist veraltet.
- Windows Setup erstellt die EFI-Systempartition, die Microsoft Reserved Partition, die Windows-Partition und eine Wiederherstellungspartition.
- Wählen Sie **NTFS** für Windows, **ext4** oder **XFS** für Linux und **APFS** für macOS.
- Lassen Sie Platz für Wiederherstellungspartitionen und löschen Sie diese nicht, sofern keine andere Wiederherstellungsmethode vorhanden ist.

### Treiber und Updates

Installieren Sie nach der Einrichtung Chipsatz-, Speicher-, Netzwerk- und Grafiktreiber (viele liefert Windows Update) und anschließend alle Betriebssystem-Updates. Integrieren Sie bei der Image-Bereitstellung die Treiber in das Image oder nutzen Sie Treiberpakete des Herstellers. **DISM** wartet Windows-Images und fügt Treiber sowie Updates offline hinzu.

### Überlegungen zu Upgrades

- In-Place-Upgrades behalten Anwendungen bei, übernehmen aber auch bestehende Probleme.
- Architekturwechsel (von 32-Bit auf 64-Bit) erfordern eine Neuinstallation.
- Prüfen Sie den freien Speicherplatz: Funktionsupgrades benötigen mehrere Dutzend Gigabyte freien Platz.
- Rollback: Nach einem Upgrade behält Windows die vorherige Version für eine begrenzte Zeit bei.

### Image-Vorbereitung

Ein Standard-Image wird auf einem Referenz-PC oder einer VM erstellt: Installieren Sie das Betriebssystem, Updates, Standardanwendungen und Einstellungen, **verallgemeinern** Sie das System anschließend mit **Sysprep** (`sysprep /generalize /oobe /shutdown`), wodurch maschinenspezifische Daten wie die Sicherheits-ID (SID) des Computers entfernt werden, und erfassen Sie es in einer WIM-Datei. Jeder bereitgestellte PC erhält beim ersten Start eine eigene Identität. Halten Sie Images schlank und allgemein und verteilen Sie abteilungsspezifische Apps anschließend über das Verwaltungstool, sodass ein einziges Image für alle genügt und nicht bei jeder App-Änderung neu gebaut werden muss. Erstellen oder warten Sie das Image regelmäßig mit DISM, damit neue PCs nicht mit monatelangem Update-Rückstand starten.

### Kompatibilität, Daten und Verteilungsrisiken trennen

Behandeln Sie die Hardwareprüfung als Voraussetzung, nicht als Empfehlung. Dokumentieren Sie bei einem PC, der die Anforderungen von Windows 11 nicht erfüllt, den gemeldeten Grund und verschieben Sie das Upgrade, bis ein unterstützter Ersatz oder ein genehmigter Plan vorliegt. Verlassen Sie sich nicht auf einen undokumentierten Umweg, der dem Gerät den erwarteten Support nehmen könnte. Bestätigen Sie bei einem unterstützten PC mit Benutzerdaten die Sicherung, bevor Sie ein In-Place-Upgrade starten. Prüfen Sie danach, ob sich der Benutzer anmelden und die erforderlichen Anwendungen öffnen kann, und stellen Sie anschließend gemeinsame Ressourcen wieder her oder verbinden Sie sie erneut. Ein erfolgreicher Setup-Bildschirm beweist allein nicht, dass die Arbeitsumgebung bereit ist.

Bei PCs ohne Benutzerdaten kann ein Standardimage Abweichungen zwischen den Geräten im Labor verringern. Bestätigen Sie, dass das Image benötigte Treiber und Updates enthält. Prüfen Sie auf einem Testgerät Aktivierung, Registrierung in der Verwaltung, Richtlinien, Netzwerkzugriff und erforderliche Anwendungen, bevor Sie es auf den übrigen Geräten einsetzen. Ordnen Sie jeden Installationsweg dem Geräteinventar zu, damit niemand versehentlich einen PC löscht, auf dem Lehrerdaten erhalten bleiben müssen.

Gruppieren Sie Geräte bei unterschiedlichen Hardwareständen nach der erforderlichen Entscheidung: unterstütztes In-Place-Upgrade, datenerhaltendes Upgrade, Image-Verteilung oder Aufschub mit Ersatzbeschaffung. Dokumentieren Sie Geräteidentität, gewählte Methode, Ergebnis und offene Maßnahmen. So hat die Schule für die nächste Pause einen klaren Stand und Techniker wiederholen keine Versuche auf bereits als nicht unterstützt bekannten Geräten.

## So funktioniert es in der Praxis

Plan für das Schullabor:

```text
12 PCs bestehen Hardwareprüfung nicht (kein TPM 2.0, alte CPU) -> auf unterstütztem OS bleiben,
                                                                   bis Ersatzbudget genehmigt ist;
                                                                   nach Supportende isolieren
 8 PCs mit Lehrkraftdaten -> Profile auf Dateiserver sichern, In-Place-Upgrade über
                             eingebundene ISO (setup.exe), Apps anschließend prüfen
20 Labor-PCs ohne Daten   -> PXE-Boot, Standard-Image für Windows 11 mit Apps und Treibern anwenden
Linux-PC der Robotik-AG   -> USB-Installer, UEFI-Modus, ext4, Updates aktivieren
```

Aktivieren Sie TPM und Secure Boot zuerst in der Firmware, wenn diese auf unterstützter Hardware lediglich abgeschaltet sind; viele „Fehler“ sind nur deaktivierte Einstellungen.

Führen Sie nach jeder Installation eine Checkliste durch:

```text
- Aktivierungsstatus: Einstellungen > System > Aktivierung
- Geräte-Manager: keine unbekannten Geräte
- Windows Update: vollständig gepatcht
- Domänenbeitritt / MDM-Registrierung; Richtlinien angewendet (gpresult /r)
- BitLocker aktiv; Wiederherstellungsschlüssel hinterlegt
- Benötigte Apps starten; Drucker und Netzlaufwerke verfügbar
- Benutzerdaten wiederherstellen und gemeinsam mit dem Benutzer testen
```

### Umgang mit fehlgeschlagenen Upgrades

Wenn ein Upgrade zurückgesetzt wird, protokolliert Windows die Ursache in den Setup-Protokollen (`C:\$WINDOWS.~BT\Sources\Panther`) und der Updateverlauf zeigt einen Fehlercode an. Häufige Ursachen sind inkompatible Treiber, Sicherheitssoftware, die das Setup blockiert, zu wenig freier Speicherplatz sowie angeschlossene externe Geräte während des Setups. Trennen Sie nicht benötigte Peripheriegeräte, deinstallieren oder aktualisieren Sie problematische Treiber, geben Sie Speicherplatz frei und versuchen Sie es erneut. Schlagen wiederholte Versuche fehl, sichern Sie die Daten und führen Sie eine Neuinstallation durch.

Führen Sie eine Übersicht darüber, welche PCs ein Upgrade erhalten haben, neu bespielt oder zurückgestellt wurden und warum, damit das Ersatzbudget und die verbleibende Arbeit nach den Ferien für die Schulleitung transparent sind.

Teilen Sie diese Liste der Schulleitung zusammen mit den geplanten Austauschterminen für jeden verbleibenden PC mit.

```oca-lab
{
  "id": "aplus-l-2-1-9-school-os-deployment-branch",
  "type": "branch",
  "title": "Installationsweg für die Schul-PCs auswählen",
  "prompt": "Ordnen Sie jede Gerätegruppe nach Hardwareunterstützung und Anforderungen an den Datenerhalt zu.",
  "start": "hardware",
  "nodes": {
    "hardware": {
      "prompt": "Zwölf PCs bestehen die Hardwareprüfung für Windows 11 nicht, weil TPM 2.0 fehlt oder die CPU nicht unterstützt wird. Was sollte die Technikerin oder der Techniker tun?",
      "choices": [
        {
          "label": "Fehlergrund dokumentieren, diese PCs auf einem unterstützten OS zurückstellen und den Austausch planen. Geräte, deren Support bereits beendet ist, gemäß Richtlinie isolieren.",
          "next": "data",
          "verdict": "best",
          "outcome": "Nicht unterstützte Hardware wird erfasst, statt die Installation zu erzwingen",
          "explain": "Die Prüfung weist auf eine Supportlücke hin. Halten Sie die Entscheidung sichtbar fest und nehmen Sie nicht an, dass ein Installationsumweg Support oder künftige Updates sicherstellt."
        },
        {
          "label": "Einen undokumentierten Umweg verwenden, alle zwölf PCs aktualisieren und die Verteilung als erledigt markieren, wenn der Desktop erscheint.",
          "verdict": "avoid",
          "outcome": "Support- und Bereitschaftsrisiken bleiben verborgen",
          "explain": "Ein sichtbarer Desktop belegt weder unterstützte Hardware noch Updateberechtigung oder eine einsatzbereite Benutzerumgebung. Dokumentieren Sie den Fehler und folgen Sie einem genehmigten Ersatzplan."
        }
      ]
    },
    "data": {
      "prompt": "Acht unterstützte PCs enthalten Lehrerdaten. Auf den übrigen unterstützten Labor-PCs liegen keine Benutzerdaten. Welcher Verteilungsplan schützt die Daten und hält das Labor einheitlich?",
      "choices": [
        {
          "label": "Sicherungen bestätigen, für die Lehrer-PCs ein In-Place-Upgrade nutzen und auf den datenfreien Labor-PCs ein geprüftes Standardimage aufspielen. Treiber, Aktivierung, Richtlinien, Apps und Benutzerzugriff prüfen.",
          "verdict": "best",
          "outcome": "Der Datenerhalt bestimmt die Installationsmethode",
          "explain": "Eine geprüfte Sicherung schützt zu erhaltende Daten. Ein Image ist für vergleichbare Geräte ohne Benutzerdaten effizient. Prüfungen nach der Installation bestätigen die Nutzbarkeit und nicht nur, dass Setup beendet wurde."
        },
        {
          "label": "Auf jedem unterstützten PC das Standardimage aufspielen und Lehrerdaten später wiederherstellen, falls jemand deren Fehlen meldet.",
          "verdict": "avoid",
          "outcome": "Bekannte Anforderungen an den Datenerhalt werden ignoriert",
          "explain": "Im Inventar sind PCs mit zu erhaltenden Lehrerdaten bereits gekennzeichnet. Bestätigen Sie Sicherungen und wählen Sie je Gerät die passende Methode, bevor ein Vorgang Daten löschen kann."
        }
      ]
    }
  },
  "trademark": "Illustrative Übung zur Betriebssystemverteilung. Windows ist eine Marke der Microsoft Corporation. OpenCert Academy ist nicht mit Microsoft oder CompTIA verbunden und wird von diesen nicht unterstützt."
}
```

:::warning Häufige Fehler
- **Backups vor einem Upgrade auslassen.** Die meisten Upgrades gelingen, aber nicht alle.
- **Im Legacy-BIOS-Modus installieren** auf UEFI-Hardware; Secure Boot und moderne Funktionen funktionieren dann nicht.
- **Die Wiederherstellungspartition löschen**, um Speicherplatz zu sparen.
- **Treiber im Image vergessen.** Besonders Netzwerktreiber, da der PC sonst keine Updates abrufen kann.
- **PCs, die die Anforderungen nicht erfüllen, per Umgehungslösung aktualisieren.** Sie erhalten unter Umständen keine Updates und werden nicht unterstützt.
:::

:::predict Ein unterstützter Labor-PC macht ein In-Place-Upgrade rückgängig. Die Setup-Protokolle unter `C:\$WINDOWS.~BT\Sources\Panther` nennen einen inkompatiblen Speichertreiber. Die Benutzersicherung ist geprüft. Sollten Sie den PC sofort löschen und das Standardimage aufspielen?
Nicht als ersten Schritt. Erhalten Sie den unterstützten Datenpfad, prüfen Sie den Treiberbefund und aktualisieren oder entfernen Sie den inkompatiblen Treiber gemäß Geräte- und Herstellerhinweisen. Trennen Sie unnötige Peripherie, versuchen Sie das Upgrade erneut und prüfen Sie danach Betriebssystem, Anwendungen und Benutzerdaten. Scheitert es weiter, verwenden Sie den dokumentierten Neuinstallationsweg erst, nachdem Sicherung und Verteilungsweg des Geräts bestätigt sind.
:::

:::exam-lens Prüfungsschwerpunkt
- Wählen Sie zwischen Neuinstallation, In-Place-Upgrade, Image-Bereitstellung, Netzwerkinstallation, Wiederherstellungspartition, Reparaturinstallation und Zero-Touch-Provisioning.
- Wählen Sie Startmethoden, Partitionsstile (GPT/MBR) und Dateisysteme aus.
- Prüfen Sie vor der Installation die Kompatibilität von Hardware, Anwendungen und Treibern sowie Datensicherungen und Lizenzierung.
- Führen Sie die Prüfungen nach der Installation durch.
:::

## Zusammenfassung

- Prüfen Sie zuerst die Anforderungen und erstellen Sie eine Datensicherung.
- In-Place-Upgrades behalten Daten bei; Neuinstallationen beginnen frisch; Images skalieren.
- Starten Sie für modernes Windows im UEFI-Modus mit GPT.
- Installieren Sie Treiber und Updates und prüfen Sie anschließend Aktivierung, Richtlinien und Apps.
- Lesen Sie bei einem Upgrade-Rollback die Setup-Protokolle.
