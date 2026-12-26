---
id: aplus-l-2-1.1
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.1]
lang: de
title: "Windows-Editionen im Vergleich: Home, Pro, Enterprise und Education"
summary: "Was die Editionen von Windows 10 und 11 unterscheidet, welche Funktionen Pro oder Enterprise erfordern (Domänenbeitritt, BitLocker, Gruppenrichtlinien, Remotedesktop-Host, Hyper-V) und wie Sie Upgrades sowie Lizenzierung für Unternehmen planen."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows/whats-new/windows-11-requirements
    title: "Windows 11 requirements (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows 11"]
  - url: https://learn.microsoft.com/en-us/windows/security/operating-system-security/data-protection/bitlocker/
    title: "BitLocker overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["bitlocker"]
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
Ein kleines Versicherungsbüro hat fünf Laptops im Einzelhandel gekauft, um Geld zu sparen. Am Einrichtungstag kann der IT-Dienstleister die Geräte nicht in die Unternehmensdomäne aufnehmen, BitLocker nicht über das gewohnte Menü aktivieren und keine Verbindung per Remotedesktop zu ihnen herstellen. Auf allen fünf Geräten läuft Windows 11 Home. Der Inhaber fragt, warum „Windows gleich Windows“ hier nicht gilt und was die Behebung kosten wird. Diese Lektion erklärt die Editionen und wie Sie die richtige Auswahl treffen.
:::

## Was Sie wissen müssen

### Die wichtigsten Editionen

- **Home**: für Privatanwendende. Enthält den Standard-Desktop, Microsoft Defender, Windows Hello und Geräteverschlüsselung auf unterstützter Hardware. Kein Domänenbeitritt, kein Gruppenrichtlinien-Editor, keine BitLocker-Verwaltung, kann nicht als Remotedesktop-Host dienen.
- **Pro**: für kleine Unternehmen und Power-User. Ergänzt Domänenbeitritt und Microsoft Entra ID Join, **BitLocker** mit Verwaltungsoptionen, den **Gruppenrichtlinien**-Editor, **Remotedesktop-Host**, **Hyper-V**, Windows Sandbox sowie Unterstützung für Verwaltungstools.
- **Pro for Workstations**: Pro plus Funktionen für High-End-Hardware, etwa Unterstützung für mehr CPUs und Arbeitsspeicher sowie das Dateisystem ReFS.
- **Enterprise**: für Organisationen mit Volumenlizenzierung. Bietet erweiterte Sicherheits- und Verwaltungsfunktionen, etwa mehr Kontrolle über Updates und Anwendungssteuerung sowie Optionen für langfristige Wartung (Long-Term Servicing).
- **Education**: ähnlich wie Enterprise, lizenziert für Bildungseinrichtungen.

### Funktionsvergleich

| Funktion | Home | Pro | Enterprise / Education |
|---|---|---|---|
| Beitritt zu einer Active-Directory-Domäne | Nein | Ja | Ja |
| Gruppenrichtlinien-Editor (gpedit.msc) | Nein | Ja | Ja |
| BitLocker-Laufwerkverschlüsselung (vollständige Verwaltung) | Nein (nur Geräteverschlüsselung auf unterstützter Hardware) | Ja | Ja |
| Remotedesktop-Host (Verbindungen annehmen) | Nein | Ja | Ja |
| Hyper-V | Nein | Ja | Ja |
| Windows Sandbox | Nein | Ja | Ja |
| Erweiterte Update- und App-Steuerungsrichtlinien | Eingeschränkt | Teilweise | Vollständig |

Alle Editionen können als Remotedesktop-**Client** dienen (Verbindung zu anderen PCs herstellen). Nur Pro und höher können der **Host** sein.

### 32-Bit und 64-Bit

Windows 11 gibt es nur als 64-Bit-Version. Bei Windows 10 gab es 32-Bit-Versionen, die nur rund 4 GB RAM nutzen können. Ein Wechsel von 32-Bit auf 64-Bit erfordert eine Neuinstallation (Clean Install).

### Upgrade-Pfade

- **Home auf Pro**: ein In-Place-Upgrade durch Eingabe eines Pro-Product-Keys oder Kauf des Upgrades unter **Einstellungen > System > Aktivierung**. Es ist keine Neuinstallation nötig, und Apps sowie Daten bleiben erhalten.
- **Windows 10 auf Windows 11**: In-Place-Upgrade, sofern die Hardware die Anforderungen erfüllt (TPM 2.0, UEFI mit Secure-Boot-Unterstützung, unterstützte CPU, 4 GB RAM, 64 GB Speicherplatz).
- **Pro auf Enterprise**: über Volumenlizenzierung oder Abonnement-Aktivierung.

### Lizenzierung

Windows-Lizenzen gibt es als **Retail**-Lizenz (auf einen anderen PC übertragbar), **OEM**-Lizenz (an das ausgelieferte Gerät gebunden) und **Volumenlizenz** für Organisationen. Unternehmen sollten Lizenznachweise aufbewahren. Nicht lizenzierte Kopien zeigen Aktivierungswarnungen an und schränken die Personalisierung ein.

### Funktionsupdates und Wartung

Windows erhält monatliche Qualitätsupdates (Sicherheitsupdates) und regelmäßige Funktionsupdates. Jede Version hat ein Supportende (End of Servicing). Der Betrieb einer Version nach dem Supportende bedeutet, dass keine Sicherheitsupdates mehr bereitgestellt werden.

### Edition und Version schnell prüfen

Führen Sie auf einem beliebigen PC `winver` aus, um ein Dialogfeld mit Edition, Version und Build zu öffnen, oder öffnen Sie **Einstellungen > System > Info**. Die Build-Nummer zeigt Ihnen, welches Funktionsupdate installiert ist, und Microsoft veröffentlicht den Wartungszeitplan für jede Version. Bei vielen PCs spart ein Verwaltungstool oder ein kurzes PowerShell-Skript, das die Ausgabe von `Get-ComputerInfo` einsammelt, stundenlanges Ablaufen der Schreibtische.

## So funktioniert es in der Praxis

Für die fünf Laptops des Versicherungsbüros:

```text
1. Edition prüfen: Einstellungen > System > Info -> "Windows 11 Home"
   oder: winver
2. Upgrade-Lizenzen für Windows 11 Pro kaufen (oder Volumenlizenz nutzen)
3. Einstellungen > System > Aktivierung > Product Key ändern -> Pro-Key eingeben
4. Neu starten; "Windows 11 Pro" unter Einstellungen > System > Info bestätigen
5. Domänenbeitritt: Einstellungen > Konten > Auf Geschäfts- oder Schulkonto zugreifen > Verbinden,
   oder Systemeigenschaften (sysdm.cpl) > Computername > Ändern
6. BitLocker aktivieren; Wiederherstellungsschlüssel im Verzeichnis speichern
7. Remotedesktop für den IT-Support aktivieren, sofern die Richtlinie es erlaubt
```

Edition über PowerShell prüfen:

```text
PS> Get-ComputerInfo | Select WindowsProductName, WindowsVersion, OsArchitecture
WindowsProductName  WindowsVersion  OsArchitecture
Windows 11 Pro      2009            64-bit
```

Ergänzen Sie den Einkaufsprozess um einen Hinweis: Geschäfts-PCs müssen mit Pro ausgeliefert oder über einen Geschäftskundenkanal beschafft werden.

### Die passende Edition für verschiedene Benutzende wählen

| Benutzende | Geeignete Edition | Begründung |
|---|---|---|
| Privatanwendende, Familien-PC | Home | Einfach, geringere Kosten |
| Mitarbeitende in kleinem Unternehmen mit Domäne | Pro | Domänenbeitritt, BitLocker, Gruppenrichtlinien |
| Große Organisation | Enterprise | Erweiterte Sicherheit und Verwaltung |
| Schule oder Universität | Education | Funktionsumfang auf Enterprise-Niveau für Bildungseinrichtungen |
| Engineering-Workstation mit vielen Kernen | Pro for Workstations | Hardware- und Dateisystemunterstützung |

Wenn Sie eine neue Kundschaft übernehmen, inventarisieren Sie Edition und Version jedes PCs. Gemischte Editionen sind ein häufiger versteckter Kostenfaktor: Home-Geräte lassen sich nicht auf dieselbe Weise verwalten wie die übrigen Geräte und fallen oft aus Backup- und Sicherheitsrichtlinien heraus.

Planen Sie Upgrades schließlich vor dem Supportende, nicht erst danach. Erstellen Sie eine Liste der PCs, deren Hardware die nächste unterstützte Version nicht ausführen kann, budgetieren Sie den Austausch und vereinbaren Sie ein Datum mit der Geschäftsführung. Gemischte Flotten aus unterstützten und nicht unterstützten PCs sind schwerer abzusichern und zu betreuen, und Prüfende sowie Cyberversicherungen verlangen zunehmend Nachweise dafür, dass alle Endgeräte Sicherheitsupdates erhalten.

Führen Sie diese Austauschliste im Asset-System und gehen Sie sie jedes Quartal gemeinsam mit der Geschäftsführung durch, bis sie leer ist.

### Durchgearbeitetes Beispiel: Die Editionslücke bei fünf Laptops schließen

Die Anfrage des Versicherungsmaklers enthält drei getrennte Anforderungen: Domänenbeitritt, BitLocker-Verwaltung und Remote-Desktop-Unterstützung auf dem Gerät. Bestätigen Sie jede Anforderung, bevor Sie ein Upgrade anbieten. Erfassen Sie zunächst für alle fünf Geräte Edition und Version unter Einstellungen > System > Info oder mit `winver`. Ausgangspunkt ist jeweils Windows 11 Home. Dieser Nachweis ist wichtig: Benötigt ein Gerät nur den Remote-Desktop-Client für ausgehende Verbindungen, ist das allein kein Grund, es als Host einzusetzen. In diesem Fall verlangt der Makler ausdrücklich Domänenbeitritt, BitLocker-Verwaltung und eingehenden Support. Diese Anforderungen entsprechen den oben aufgeführten Pro-Funktionen.

Prüfen Sie danach den Beschaffungsnachweis. Ein Product Key ersetzt keinen Lizenznachweis. Eine OEM-Lizenz ist an das Gerät gebunden, mit dem sie geliefert wurde. Lassen Sie sich vom Eigentümer oder Händler die Upgrade-Lizenz bestätigen und bewahren Sie Beleg oder Volumenlizenznachweis beim Asset auf. Versprechen Sie keine Enterprise-Funktionen oder Volumenlizenzrechte aufgrund eines Retail-Pro-Keys. Benötigt der Makler Enterprise-Kontrollen, klären Sie vor der Planung den passenden Lizenzweg der Organisation. Für die genannten fünf Geräte erfüllt Pro den beschriebenen Bedarf. Planen Sie daher fünf zulässige Pro-Upgrades und sichern Sie den Nachweis für jedes Gerät.

Verwenden Sie zunächst einen Laptop als Pilot. Erfassen Sie Edition, Benutzer, Asset-Tag und wichtige Geschäftsdaten. Geben Sie den Pro-Key unter Einstellungen > System > Aktivierung > Product Key ändern ein, starten Sie neu und prüfen Sie Windows 11 Pro unter Einstellungen > System > Info. Validieren Sie anschließend Domänenbeitritt, die genehmigte BitLocker-Konfiguration und den zulässigen Remote-Desktop-Host. Speichern Sie Wiederherstellungsschlüssel gemäß dem Betriebsverfahren im Verzeichnis. Erst wenn der Eigentümer den Pilotlauf akzeptiert hat, planen Sie dieselbe dokumentierte Folge für die übrigen vier Laptops. Schlagen Aktivierung oder eine erforderliche Funktion fehl, vergleichen Sie Lizenznachweis, Edition und Gerätevorgaben, statt denselben Key auf allen Geräten erneut einzugeben.

Aktualisieren Sie bei der Übergabe den Asset-Datensatz mit vorheriger und aktueller Edition, Lizenznachweis, Datum, Techniker und Testergebnis. Halten Sie fest, ob das Gerät Remote-Desktop-Verbindungen annehmen kann, nicht nur, ob der Client ausgehende Verbindungen herstellt. Bewahren Sie `winver` oder einen Nachweis der Info-Seite auf. Product Keys und BitLocker-Wiederherstellungsschlüssel gehören nicht in ein normales Ticket. Der Eigentümer sieht danach Kosten, Status der fünf Geräte und noch offene Endpunkte.


Planen Sie außerdem die Kosten und den Ablauf für alle fünf Geräte. Prüfen Sie, ob Benutzer während des Upgrades arbeitsfähig bleiben müssen und ob ein Zeitfenster mit dem Eigentümer vereinbart werden muss. Erfassen Sie, welche Geräte bereits Pro besitzen und welche eine gültige Upgrade-Berechtigung benötigen. Bewahren Sie Kaufbelege getrennt von Wiederherstellungsschlüsseln auf und beschränken Sie den Zugriff entsprechend der betrieblichen Vorgaben. Die Inventarliste sollte pro Gerät einen Status enthalten: geprüft, Lizenznachweis vorhanden, Upgrade durchgeführt, Neustart abgeschlossen und Funktionen getestet. So kann der Support den Rollout fortsetzen, ohne eine bereits abgeschlossene Prüfung erneut auszuführen.

:::predict Der Pilot zeigt jetzt Windows 11 Pro, aber Domänenbeitritt und Remote-Desktop-Host wurden noch nicht getestet. Welche Nachweise fehlen, bevor der Eigentümer die übrigen vier Upgrades freigeben kann?
Dokumentieren Sie den erfolgreichen Domänenbeitritt, einen genehmigten eingehenden Remote-Desktop-Host-Test, die erforderliche BitLocker-Verwaltungsprüfung und den Lizenznachweis für den Pilot. Die Editionsbezeichnung allein belegt nicht, dass die betrieblichen Anforderungen erfüllt wurden.
:::

```oca-lab
{
  "id": "aplus-l-2-1-1-edition-decision",
  "type": "branch",
  "title": "Die Edition anhand des Ticketnachweises wählen",
  "prompt": "Wählen Sie Edition und nächste Prüfung passend zu den genannten Anforderungen.",
  "trademark": "Windows ist eine Marke der Microsoft Corporation. OpenCert Academy ist unabhängig von Microsoft.",
  "start": "requirements",
  "nodes": {
    "requirements": {
      "prompt": "Ein Geschäfts-Laptop muss der Unternehmensdomäne beitreten, mit BitLocker verwaltet werden und Remote-Desktop-Support annehmen können. Derzeit läuft Windows 11 Home. Was sollte der Techniker empfehlen?",
      "choices": [
        {"label": "Ein zulässiges In-place-Upgrade auf Windows 11 Pro planen, den Lizenznachweis prüfen und jede benötigte Funktion an einem Pilotgerät testen.", "verdict": "best", "outcome": "Die Empfehlung passt zu den genannten Pro-Funktionen und enthält eine Nachweisprüfung.", "explain": "Domänenbeitritt, BitLocker-Verwaltung und Remote-Desktop-Host sind hier Pro-Funktionen. Prüfen Sie die Upgrade-Lizenz und testen Sie den Pilot, bevor die übrigen Geräte eingeplant werden."},
        {"label": "Home beibehalten, weil jede Windows-Edition Remote-Desktop-Host sein kann.", "verdict": "avoid", "outcome": "Die Edition erfüllt die Host-Anforderung nicht.", "explain": "Home kann als Remote-Desktop-Client ausgehend verbinden, aber keine Host-Verbindungen annehmen. Außerdem fehlen die aufgeführten Funktionen für Domänenbeitritt und vollständige BitLocker-Verwaltung."},
        {"label": "Sofort Enterprise kaufen, ohne den Lizenzweg der Organisation zu prüfen.", "verdict": "avoid", "outcome": "Die Empfehlung überspringt den erforderlichen Lizenznachweis.", "explain": "Enterprise benötigt einen organisatorischen Lizenzweg. Klären Sie diesen und den tatsächlichen Funktionsbedarf, bevor Sie eine Edition anbieten."}
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Endgeräte für Endkonsumenten mit Home für eine Unternehmensdomäne kaufen.** Sie können der Domäne nicht beitreten und benötigen ein Upgrade.
- **Remotedesktop-Client und -Host verwechseln.** Home kann ausgehende Verbindungen aufbauen, aber keine eingehenden annehmen.
- **Ein In-Place-Upgrade von 32-Bit auf 64-Bit versuchen.** Dafür ist eine Neuinstallation erforderlich.
- **Supportende-Daten ignorieren.** Nicht unterstützte Versionen erhalten keine Sicherheitspatches.
- **Lizenznachweise verlieren.** Bewahren Sie Kaufbelege und Schlüssel in einem sicheren System auf.
:::

:::exam-lens Prüfungsschwerpunkt
- Ordnen Sie Funktionen den Editionen Home, Pro, Pro for Workstations, Enterprise und Education zu.
- Wählen Sie die passende Edition für ein Geschäftsszenario (Domänenbeitritt, BitLocker, Gruppenrichtlinien, RDP-Host).
- Erklären Sie Upgrade-Pfade und Lizenztypen (Retail, OEM, Volumenlizenz).
- Kennen Sie die Unterschiede zwischen 32-Bit und 64-Bit sowie die Anforderungen von Windows 11.
:::

## Zusammenfassung

- Home fehlen Domänenbeitritt, Gruppenrichtlinien, vollständiges BitLocker und RDP-Host.
- Pro ist das Minimum für die meisten Unternehmen.
- Home auf Pro ist ein In-Place-Upgrade per Produktschlüssel.
- Windows 11 erfordert 64-Bit, TPM 2.0 und UEFI mit Secure-Boot-Fähigkeit.
- Verfolgen Sie Lizenzen und Supportende-Daten nachverfolgbar.
