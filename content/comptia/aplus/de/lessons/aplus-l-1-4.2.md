---
id: aplus-l-1-4.2
exam: aplus
lang: de
title: "Clientseitige Virtualisierung: Hypervisoren, VM-Anforderungen und Sandboxen"
summary: "Warum Techniker virtuelle Maschinen auf Desktop-PCs ausführen, wie sich Typ-1- und Typ-2-Hypervisoren unterscheiden, welche Hardware und Firmware ein VM-Host benötigt, wie sich Container und Sandboxen vergleichen lassen und wie Sie VMs absichern."
---

## Szenario

Ein Helpdesk-Team möchte eine neue Anwendung vor dem Rollout unter Windows 10, Windows 11 und Ubuntu testen, ohne drei physische PCs aufzustellen. Ein Entwickler benötigt eine alte Version eines Datenbank-Tools, die nur auf einem veralteten Betriebssystem läuft. Und das Sicherheitsteam fragt nach einer sicheren Methode, um verdächtige E-Mail-Anhänge zu öffnen. Alle drei Anforderungen lassen sich mit clientseitiger Virtualisierung erfüllen, wenn Host-Hardware und Einstellungen stimmen.

## Was Sie wissen müssen

### Was Virtualisierung leistet

Virtualisierung führt mehrere **virtuelle Maschinen (VMs)** mit jeweils eigenem Betriebssystem auf einem physischen Computer aus. Der **Hypervisor** teilt CPU, Arbeitsspeicher, Massenspeicher und Netzwerk unter ihnen auf. Einsatzbereiche auf der Clientseite:

- **Test und Entwicklung**: Software und Updates auf verschiedenen Betriebssystemen ausprobieren.
- **Alte Software (Legacy)**: Anwendungen betreiben, die ein altes Betriebssystem erfordern, möglichst vom Netzwerk isoliert.
- **Schulungsumgebungen**: Laborumgebungen mithilfe von Snapshots schnell aufbauen und zurücksetzen.
- **Sandboxing**: Nicht vertrauenswürdige Dateien oder Websites in einer isolierten Umgebung öffnen.
- **Plattformübergreifende Anforderungen**: Linux-Werkzeuge unter Windows oder Windows auf einem anderen Betriebssystem ausführen.

### Hypervisor-Typen

| Typ | Läuft auf | Einsatzbeispiele | Hinweise |
|---|---|---|---|
| Typ 1 (Bare Metal) | Direkt auf der Hardware | Server, Rechenzentren; Architektur von Hyper-V | Bessere Leistung und Isolation |
| Typ 2 (Hosted) | Auf einem Host-Betriebssystem | Desktop-VM-Programme | Einfach zu installieren; Overhead durch Host-OS |

Microsoft Hyper-V unter Windows Pro und Enterprise nutzt eine Typ-1-Architektur, auch wenn Sie es als Windows-Feature aktivieren.

### Host-Anforderungen

- **CPU mit Hardware-Virtualisierung**: Intel VT-x oder AMD-V, aktiviert im UEFI. Second-Level Address Translation (SLAT) wird von Hyper-V benötigt.
- **Ausreichend RAM**: Bedarf des Hosts plus Zuweisung jeder laufenden VM. 16 GB sind ein praktisches Minimum für ein oder zwei VMs; bei mehreren entsprechend mehr.
- **Speicherplatz**: SSD-Speicher für virtuelle Festplatten; jede VM kann 20 bis 60 GB oder mehr benötigen.
- **Netzwerk**: Virtuelle Switches verbinden VMs. Übliche Modi sind **Extern/Bridged** (VM erscheint im physischen Netzwerk), **NAT** (VM teilt die Adresse des Hosts) und **Intern oder Host-only** (VMs kommunizieren nur mit dem Host oder untereinander).
- **Betriebssystem-Edition**: Hyper-V erfordert Windows Pro, Enterprise oder Education.

### Container und Sandboxen

- **Container** verpacken eine Anwendung samt ihren Abhängigkeiten und teilen sich den Kernel des Hosts. Sie starten schnell und verbrauchen weniger Arbeitsspeicher als VMs, bieten aber eine geringere Isolation als eine vollständige VM.
- **Windows Sandbox** ist ein schlanker, temporärer Desktop, der jedes Mal sauber startet und beim Schließen alles verwirft. Gut geeignet zum Öffnen verdächtiger Dateien.

### Sicherheit für VMs

Eine VM ist ein vollständiger Computer. Sie benötigt **Patches**, **Virenschutz** und **Sicherungen** genau wie ein physischer Rechner. Weitere Punkte:

- **Snapshots** (Prüfpunkte) erfassen den Zustand einer VM für ein schnelles Zurücksetzen. Sie sind keine Sicherungen und wachsen mit der Zeit an.
- **VM Escape** ist ein Angriff, bei dem Code aus einer VM in den Hypervisor ausbricht; halten Sie Hypervisoren aktuell.
- **VM-Wildwuchs (VM Sprawl)**: Vergessene VMs erhalten keine Patches. Führen Sie ein Inventar.
- Isolieren Sie alte Legacy-VMs vom Netzwerk oder nutzen Sie interne bzw. Host-only-Switches.
- Lizenzierung: Jedes Gastbetriebssystem benötigt eine gültige Lizenz.

### Einstellungen für virtuelle Hardware

Jede VM besitzt virtuelle Hardware, die Sie konfigurieren. Hyper-V-VMs der **Generation 2** verwenden UEFI-Firmware und unterstützen Secure Boot, während VMs der Generation 1 ein älteres BIOS für betagte Gastbetriebssysteme emulieren. Ein **virtuelles TPM** lässt sich hinzufügen, damit ein Gast mit Windows 11 seine Anforderungen erfüllt und BitLocker nutzen kann. **Dynamischer Arbeitsspeicher** erlaubt es dem Hypervisor, einer VM bei Bedarf mehr RAM zuzuweisen und ihn im Leerlauf wieder zurückzunehmen. **Virtuelle Festplatten** können eine feste Größe haben (gesamter Speicherplatz wird bei der Erstellung belegt, etwas schneller) oder dynamisch wachsend sein (wächst beim Schreiben von Daten, spart Platz). Integrationsdienste sorgen für Zeitsynchronisierung, Herunterfahren über den Host und bessere Treiber. Wenn Sie eine VM nicht mehr benötigen, löschen Sie auch deren Prüfpunkte und Festplatten und nicht nur den Eintrag im Manager, damit der Speicherplatz tatsächlich freigegeben wird.

## So funktioniert es in der Praxis

Hyper-V auf einem Test-PC mit Windows 11 Pro aktivieren:

```text
1. Firmware-Setup: Intel VT-x (oder AMD SVM) aktivieren; speichern und neu starten
2. Prüfen: Task-Manager > Leistung > CPU zeigt „Virtualisierung: Aktiviert“
3. PowerShell (als Administrator):
   PS> Enable-WindowsOptionalFeature -Online -FeatureName Microsoft-Hyper-V -All
4. Neu starten, Hyper-V-Manager öffnen
5. Virtuellen Switch erstellen: Extern, an den Ethernet-Adapter gebunden
6. Neue VM: Generation 2, 4 GB RAM (dynamisch), 60 GB virtuelle Festplatte, ISO einbinden
7. Gastbetriebssystem installieren; Prüfpunkt namens „clean install“ erstellen
```

Für verdächtige Anhänge Windows Sandbox aktivieren:

```text
PS> Enable-WindowsOptionalFeature -Online -FeatureName "Containers-DisposableClientVM"
```

Starten Sie anschließend **Windows Sandbox** über das Startmenü, kopieren Sie die Datei hinein, öffnen Sie sie und schließen Sie die Sandbox, um alles zu verwerfen.

Erstellen Sie für das alte Tool des Entwicklers eine VM an einem **internen** virtuellen Switch ohne Internetzugang, setzen Sie diese nach jeder Nutzung über einen Prüfpunkt zurück und tragen Sie Grund und Verantwortlichen in die Bestandsliste ein.

### Leistungstipps

Wenn VMs langsam laufen, prüfen Sie den RAM des Hosts (Auslagern von VMs auf die Festplatte ist sehr langsam), den Datenträgertyp des Hosts (SSD dringend empfohlen) und die Anzahl der virtuellen CPUs (zu viele vCPUs können die CPU-Zuteilung verlangsamen). Installieren Sie die Integrationsdienste oder Gast-Tools, damit die VM passende Treiber für Grafik, Netzwerk und Zeitsynchronisierung erhält.

Führen Sie für jede VM eine kurze Übersicht: Zweck, Verantwortlicher, Gastbetriebssystem und Version, Netzwerkmodus, Datum des letzten Patches und ob sensible Daten enthalten sind. Prüfen Sie diese Liste vierteljährlich und fahren Sie VMs herunter oder löschen Sie solche, für die niemand mehr zuständig ist. Diese einfache Gewohnheit verhindert den Großteil des VM-Wildwuchses auf Techniker- und Entwickler-PCs.

Speichern Sie ISO-Dateien und VM-Vorlagen in einem festen Ordner, damit das Team neue VMs stets aus denselben freigegebenen Quellen erstellt.

## Häufige Fehler

- **Virtualisierung in der Firmware deaktiviert.** Der Hypervisor startet nicht oder VMs brechen mit einem Fehler ab.
- **Zu wenig RAM auf dem Host.** Host und VMs lagern auf das Laufwerk aus und werden langsam.
- **Snapshots als Sicherungen behandeln.** Sie hängen von der ursprünglichen Festplatte ab und sind keine unabhängige Kopie.
- **Eine alte, ungepatchte VM per Bridge ins Netzwerk hängen.** Nutzen Sie einen internen Switch.
- **Lizenzierung und Updates der Gastsysteme vergessen.**

## Prüfungsschwerpunkt

- Erklären Sie den Zweck clientseitiger Virtualisierung: Testen, Legacy-Software, Schulungsumgebungen, Sandboxing und plattformübergreifende Nutzung.
- Vergleichen Sie Typ-1- und Typ-2-Hypervisoren.
- Nennen Sie die Host-Anforderungen: CPU-Virtualisierungsunterstützung, RAM, Speicherplatz, Netzwerk und Betriebssystem-Edition.
- Vergleichen Sie VMs, Container und Sandboxen sowie deren jeweilige Sicherheitsanforderungen.

## Zusammenfassung

- Hypervisoren führen mehrere VMs auf einem Computer aus.
- Typ 1 läuft direkt auf der Hardware; Typ 2 läuft auf einem Host-Betriebssystem.
- Aktivieren Sie VT-x oder AMD-V in der Firmware und planen Sie RAM und Speicherplatz ein.
- Container teilen den Host-Kernel; Sandboxen sind für den Einmalgebrauch gedacht.
- Patchen, schützen und inventarisieren Sie VMs wie physische Maschinen.
