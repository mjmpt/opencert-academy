---
id: cissp-l-3.4
exam: isc2-cissp
lang: de
title: "Sicherheitsfunktionen von Informationssystemen"
summary: "Speicherschutz, TPM, HSM, Verschlüsselung, Secure Boot und die Trusted Computing Base."
---

## Szenario

Ein Ingenieurbüro gibt neue Laptops an Mitarbeiter aus, die Konstruktionsdateien für einen Rüstungskunden bearbeiten. Der Kunde verlangt, dass die Geräte nachweisen können, dass sie vertrauenswürdige Software gebootet haben, dass Festplatten mit Schlüsseln verschlüsselt sind, die sich nicht vom Gerät kopieren lassen, und dass ein Schadprogramm nicht den Arbeitsspeicher anderer Programme auslesen kann. Die Sicherheitsarchitektin muss dem Endpoint-Team erklären, welche Hardware- und Betriebssystemfunktionen diese Eigenschaften bereitstellen und wie sie zusammenwirken. Gleichzeitig fragt ein Serverteam, ob virtuelle Maschinen auf gemeinsam genutzten Hosts ausreichend für Workloads verschiedener Kunden getrennt sind.

## Was Sie wissen müssen

### Die Hardware- und Firmware-Basis

Systemsicherheit beginnt unterhalb des Betriebssystems. Funktionen in Prozessoren, Firmware und dedizierten Chips liefern einen Vertrauensanker (Root of Trust), den Software allein nicht bereitstellen kann.

### Prozessor- und Speicherschutz

- **Privilege Rings und Betriebsmodi**: Der Prozessor trennt privilegierten Kernel-Code von Benutzercode. Ring 0 (Kernel) darf Operationen ausführen, die Ring 3 (User) verwehrt sind. Systemaufrufe überschreiten diese Grenze kontrolliert.
- **Virtueller Speicher und Prozessisolation**: Jeder Prozess erhält seinen eigenen Adressraum, den die Memory Management Unit (MMU) durchsetzt. Ein Prozess kann ohne Berechtigung nicht den Speicher eines anderen lesen.
- **Speicherschutzfunktionen**: No-Execute (NX oder DEP) markiert Datenseiten als nicht ausführbar, Address Space Layout Randomization (ASLR) erschwert die Vorhersage von Adressen, Stack Canaries erkennen Pufferüberläufe, und Control-Flow Integrity erschwert die Übernahme des Kontrollflusses.
- **Hardware-gestützte Virtualisierung**: Prozessorerweiterungen ermöglichen es einem Hypervisor, Gäste isoliert auszuführen.
- **Trusted Execution Environments (TEE)** und sichere Enklaven: ein isolierter Bereich, in dem Code und Daten selbst vor dem Betriebssystem geschützt sind. Verwendet für Schlüsselverarbeitung und Confidential Computing in der Cloud.

### Trusted Platform Module (TPM)

Ein TPM ist ein dedizierter Sicherheitschip oder ein Firmware-Modul, das Folgendes bereitstellt:

- Sichere Erzeugung und Speicherung kryptografischer Schlüssel, die den Chip niemals im Klartext verlassen.
- **Platform Configuration Registers (PCRs)**, die Messwerte (Hashes) von Boot-Komponenten speichern und damit Measured Boot sowie Remote Attestation unterstützen.
- **Sealing**: Schlüssel werden nur freigegeben, wenn sich die Plattform in einem erwarteten Zustand befindet, wodurch Festplattenverschlüsselungsschlüssel an einen vertrauenswürdigen Startvorgang gebunden werden können.
- Zufallszahlengenerierung und Geräteidentität.

Produkte zur Festplattenverschlüsselung nutzen ein TPM zur Speicherung des Datenträgerschlüssels, sodass die Festplatte nach Ausbau und Einbau in ein anderes Gerät nicht gelesen werden kann; ein veränderter Bootloader ändert die Messwerte und blockiert die Schlüsselfreigabe.

### Secure Boot und Root of Trust

| Mechanismus | Grundidee |
|---|---|
| Hardware Root of Trust | Ein unveränderlicher Ausgangspunkt, etwa Boot-ROM, der die nächste Stufe verifiziert |
| Secure Boot | Jede Stufe verifiziert die Signatur der nächsten, bevor sie diese ausführt |
| Measured Boot | Jede Stufe zeichnet einen Hash im TPM auf, um eine spätere Prüfung zu ermöglichen |
| Remote Attestation | Ein System weist seinen gemessenen Zustand gegenüber einem Prüfer nach |
| Firmware-Schutz | NIST SP 800-193 beschreibt Platform Firmware Resiliency: Firmware schützen, Manipulation erkennen und wiederherstellen |

### Hardware Security Modules (HSM)

Ein HSM ist ein manipulationsresistentes Gerät, das kryptografische Schlüssel erzeugt, speichert und verwendet und dabei Operationen innerhalb des Geräts ausführt. Eingesetzt für Zertifizierungsstellen, Zahlungssysteme und Schlüsselverwaltungsdienste. Im Vergleich zu einem TPM wird ein HSM gemeinsam genutzt, bietet höheren Durchsatz und wird zentral verwaltet.

### Virtualisierung und Container

| Technologie | Isolation | Hinweise |
|---|---|---|
| Virtuelle Maschine (VM) | Hypervisor trennt Gäste mit jeweils eigenem Kernel | Starke Isolation; Escape-Schwachstellen sind selten, aber schwerwiegend |
| Container | Prozesse teilen sich den Host-Kernel, getrennt durch Namespaces und Control Groups | Leichtgewichtiger, schwächere Isolation; daher sind Host-Härtung und Least Privilege entscheidend |
| Microkernel und Unikernel | Minimale Kernel | Kleinere TCB |

Type-1-Hypervisoren laufen direkt auf der Hardware. Type-2-Hypervisoren laufen auf einem Host-Betriebssystem. Die Härtung des Hypervisors und der Verwaltungsebene ist kritisch.

### Kryptografische Fähigkeiten

Hardwarebeschleunigung der Verschlüsselung ermöglicht vollständige Festplatten- und Netzwerkverschlüsselung bei geringem Aufwand. Self-Encrypting Drives verschlüsseln direkt im Laufwerkscontroller. Prüfen Sie die Qualität der Implementierung, da einige Self-Encrypting Drives Schwachstellen aufwiesen.

### Fehlertoleranz- und Integritätsfunktionen

Error-Correcting Memory (ECC) erkennt und korrigiert Bitfehler. Watchdog-Timer setzen hängende Systeme zurück. Sichere Update-Mechanismen prüfen signierte Firmware. Hardware-Tamper-Sensoren reagieren auf physisches Öffnen.

### Grenzen und Angriffe

Hardwarefunktionen verringern Risiken, beseitigen sie aber nicht. Seitenkanalangriffe (Side-Channel Attacks) messen Zeitverhalten, Stromverbrauch oder Cache-Nutzung, um Geheimnisse abzuleiten. Schwachstellen bei spekulativer Ausführung ließen bei einigen Prozessoren Daten über Privilegiengrenzen hinweg abfließen. Gegenmaßnahmen umfassen Microcode-Updates, Betriebssystemanpassungen und für sensible Workloads dedizierte Hosts.

## So funktioniert es in der Praxis

### Erfüllung der Kundenanforderungen

| Anforderung | Funktion | Konfiguration |
|---|---|---|
| Vertrauenswürdigen Boot nachweisen | Secure Boot und Measured Boot mit TPM | Secure Boot in Firmware aktivieren, Firmware-Einstellungen mit Passwort sperren, Attestation an Endpoint-Management-System übermitteln |
| Schlüssel nicht kopierbar | TPM-versiegelte Festplattenverschlüsselung | Vollständige Festplattenverschlüsselung mit TPM und PIN, Wiederherstellungsschlüssel in geschütztem Vault hinterlegt |
| Speicherisolation | Betriebssystemfunktionen | DEP, ASLR und virtualisierungsbasierte Sicherheitsfunktionen aktivieren, sofern unterstützt |
| Veränderte Firmware erkennen | Firmware-Integritätsprüfung | Hersteller-Tools prüfen Signaturen und alarmieren bei Abweichung |
| Updatesicherheit | Signierte Firmware-Updates | Nur vom Hersteller signierte Pakete werden akzeptiert |

### Konzeptionelle Measured-Boot-Kette

```
Boot-ROM (unveränderlich)  -> verifiziert Firmware-Signatur
Firmware                   -> misst Bootloader in PCR 0-4
Bootloader                 -> misst Kernel in PCR 4-8
Betriebssystem             -> misst Treiber und Richtlinie in PCR 7-11
Datenträgerschlüssel nur entsiegelt, wenn PCR-Werte dem erwarteten Zustand entsprechen
Attestation-Dienst vergleicht gemeldete PCRs mit freigegebenen Werten
```

Wenn ein Angreifer den Bootloader verändert, weichen die PCR-Werte ab, das TPM verweigert die Freigabe des Datenträgerschlüssels, und der Endpoint Manager markiert das Gerät.

### Beantwortung der Virtualisierungsfrage

Für Workloads verschiedener Kunden entscheidet das Team: Isolation auf VM-Ebene auf getrennten Hypervisor-Clustern, mit dedizierten Hosts für die sensibelsten Mandanten sowie Netzwerksegmentierung und getrennten Verwaltungskonten. Container sind innerhalb eines Mandanten erlaubt, jedoch nicht als Isolationsgrenze zwischen Kunden.

### Härtung eines Hypervisor-Hosts

Halten Sie das Verwaltungsnetzwerk getrennt, nutzen Sie MFA und rollenbasierten Zugriff für Administratoren, patchen Sie zeitnah, entfernen Sie ungenutzte Dienste, aktivieren Sie die Protokollierung an ein zentrales System und schränken Sie VM-Escape-Pfade wie unnötige gemeinsam genutzte Geräte ein.

## Häufige Fehler

- **Annehmen, ein TPM allein verschlüssele Daten.** Es schützt Schlüssel. Die Verschlüsselungssoftware nutzt es.
- **Container als gleichwertig mit VMs behandeln.** Sie teilen sich einen Kernel.
- **Firmware ignorieren.** Kompromittierte Firmware überlebt Neuinstallationen des Betriebssystems.
- **Hardwarefunktionen ohne Patchen vertrauen.** Microcode und Firmware benötigen Updates.
- **Wiederherstellungsschlüssel vergessen.** Verlorene Wiederherstellungsschlüssel können den Datenzugriff unmöglich machen.
- **Glauben, Hardware beende Seitenkanäle.** Diese erfordern mehrschichtige Gegenmaßnahmen.

## Prüfungsschwerpunkt

- Beschreiben Sie, was TPM, HSM, Secure Boot, Measured Boot und Attestation leisten.
- Erklären Sie Speicherschutztechniken wie DEP, ASLR und Prozessisolation.
- Vergleichen Sie die Isolation von VMs und Containern.
- Verstehen Sie die Rolle eines Trusted Execution Environment.
- Wählen Sie die Hardwarefunktion, die zu einer Anforderung wie Schlüsselschutz oder Boot-Integrität passt.

## Zusammenfassung

- Hardware Roots of Trust liefern eine Grundlage, die Software allein nicht bieten kann.
- TPMs schützen Schlüssel und zeichnen Boot-Messwerte für Sealing und Attestation auf.
- HSMs führen kryptografische Operationen in manipulationsresistenten Geräten für gemeinsam genutzte Dienste aus.
- Speicherschutz und Privilegientrennung begrenzen den Schaden fehlerhaften Codes.
- VMs isolieren stärker als Container, die sich einen Kernel teilen.
- Hardwarefunktionen erfordern Patchen, saubere Konfiguration und mehrschichtige Verteidigung.
