---
exam: lfcs
lang: de
id: lfcs-l-006
title: Libvirt-VMs mit kontrollierten Lebenszyklusänderungen betreiben
summary: Libvirt-Domains untersuchen, definieren, starten, stoppen und Fehler beheben, während die Gastkonfiguration und der
  Speicher geschützt werden.
---

:::brief Build-Gast fehlt nach dem Neustart
Ein Softwareunternehmen betreibt eine kleine Build-Farm auf einem Linux-Virtualisierungshost, der mit libvirt verwaltet wird. Während eines Vorfalls wurde ein Gast aus einer XML-Datei gestartet, verschwand jedoch nach dem Neustart des Hosts. Die Systemadministration muss den vorgesehenen persistenten Gast wiederherstellen, seine virtuelle Hardware und Speicheranbindung überprüfen und vermeiden, die falsche Domain zu ändern.
:::

## Verbindungen, Definitionen und Gastlebenszyklus

### Libvirt-Verbindung und Domain-Lebenszyklus

Libvirt stellt eine Verwaltungs-API für Virtualisierungstreiber bereit. `virsh` ist der zugehörige Befehlszeilenclient. Eine Domain ist der libvirt-Begriff für eine virtuelle Maschine oder einen anderen verwalteten Gast. Die ausgewählte Verbindung bestimmt, welcher Host und Treiber einen Befehl erhält. Ein Befehl, der über eine Systemverbindung ausgeführt wird, kann hostweite Gäste betreffen und erfordert üblicherweise administrative Berechtigungen; eine Sitzungsverbindung verwaltet in der Regel die Gäste des aufrufenden Benutzers. Überprüfen Sie die Verbindungs-URI, wenn die Ausgabe nicht den Erwartungen entspricht. Nehmen Sie niemals an, dass ein Gast fehlt, bevor Sie Verbindung und Berechtigungen überprüft haben.

Eine Domain kann dauerhaft aus XML definiert oder für einen temporären Lauf erstellt werden. `virsh define` registriert eine persistente Domainkonfiguration. Dadurch wird der Gast nicht automatisch gestartet. `virsh start` startet eine definierte Domain. `virsh create` startet eine Domain aus einer XML-Datei zur sofortigen Verwendung; laut libvirt-Referenz sind erstellte Domains temporär oder vorhandene persistente Gäste mit einer einmaligen Konfiguration. Die Definition einer temporären Domain verschwindet, wenn sie zerstört oder der Host heruntergefahren wird. Das erklärt, warum ein manuell aus XML erstellter Gast nach einem Neustart möglicherweise nicht im Autostart-Bestand erscheint.

Aktiv und inaktiv beschreiben den Laufzeitstatus. Persistent und temporär beschreiben, ob eine Definition erhalten bleibt. Eine persistente Domain kann inaktiv sein, und eine temporäre Domain kann aktiv sein. `virsh list --all` zeigt bekannte Domains, einschließlich inaktiver persistenter Domains. `virsh domstate` meldet den Status; `virsh dominfo` liefert Details zur Identifikation und zum Status.

### Domain-XML und Ressourcendefinitionen

Domain-XML beschreibt virtuelle Hardware und Gastkonfiguration, darunter Name, Arbeitsspeicher, vCPU-Zuweisung, Geräte, Festplatten, Netzwerkschnittstellen und Starteinstellungen. Verwenden Sie `virsh dumpxml`, um die wirksame Definition einer bekannten Domain zu untersuchen. XML ist nicht einfach eine Datei mit Bezeichnungen: Sie enthält Gerätequellen und Kennungen, die auf gemeinsam genutzten Speicher, Bridges oder Hostgeräte verweisen können. Wird eine XML-Datei unverändert kopiert und definiert, können doppelte UUIDs, Namen oder Gerätereferenzen entstehen. Prüfen Sie Identität und Ressourcenzuordnung, bevor Sie die Datei klonen oder registrieren.

Arbeitsspeicher- und vCPU-Werte beschreiben virtuelle Ressourcen. Ob sie bereitgestellt werden können, hängt jedoch von der Hostkapazität und der Überbuchungsrichtlinie ab. Überzählige vCPUs können mit anderen Gästen um Ressourcen konkurrieren. Ein Festplatteneintrag kann auf eine Datei, ein Blockgerät, Netzwerkspeicher oder eine andere Quelle verweisen. Bestätigen Sie vor einer Änderung Pfad und Format. Das Entfernen einer Festplatte aus einer Definition löscht die zugrunde liegenden Daten nicht auf sichere Weise.

### Lebenszyklusaktionen und Persistenz

Ein ordnungsgemäßes Herunterfahren fordert das Gastbetriebssystem auf, den Betrieb einzustellen. Dafür sind ein funktionierender Gast-Agent oder eine ACPI-Verarbeitung erforderlich, und der Vorgang wird möglicherweise nicht zeitnah abgeschlossen. `virsh destroy` stoppt eine laufende Domain sofort, ähnlich wie das Trennen der Stromversorgung. Die persistente Definition der Domain wird dadurch nicht gelöscht, doch ein abruptes Herunterfahren kann Dateisysteme oder Anwendungen des Gasts in einem inkonsistenten Zustand zurücklassen. Verwenden Sie diese Aktion nur, wenn sich ein dringendes Problem nicht ordnungsgemäß beheben lässt und die betrieblichen Auswirkungen bekannt sind.

Autostart ist eine Eigenschaft einer persistenten Domain. Wird er aktiviert, fordert libvirt auf, diese Domain beim Systemstart des Hosts zu starten. Das garantiert nicht, dass die Anwendung des Gasts fehlerfrei läuft, und setzt voraus, dass die benötigten Hostnetzwerke und Speicher verfügbar sind. Prüfen Sie vor der Aktivierung des Autostarts die Abhängigkeiten des Gasts. Ein Gast kann starten, bevor eine externe Einbindung oder Bridge bereit ist. Stellen Sie sicher, dass der Host über einen erprobten Wiederherstellungsweg verfügt und der Autostart keine Ressourcenüberlastung verursacht.

### Fehlerbehebung bei Konsole, Netzwerk und Speicher

Wenn ein laufender Gast nicht erreichbar ist, überprüfen Sie vor einem Neustart seine Konsole, virtuelle Netzwerkkarte, Bridge oder sein virtuelles Netzwerk sowie die Adresszuweisung. Die IP-Erkennung kann von einem Gast-Agent, DHCP-Leases oder dem Netzwerkdesign abhängen. Eine fehlende Adresse in einer Abfrage beweist nicht, dass der Gast keine Netzwerkverbindung hat.

Vergleichen Sie bei Speicherproblemen die XML-Quelle mit dem Host-Speicherbestand und den aktuellen Protokollen. Fehlt eine Festplattenquelle, sollten Sie keine Ersatzquelle mit demselben Gastziel definieren, bevor die Daten bestätigt wurden. Nach einer Änderung des hostseitigen Pfads kann ein Gast im Wiederherstellungsmodus starten. Ein erfolgreicher Domain-Start allein belegt jedoch nicht, dass die richtige Festplatte angebunden ist. Halten Sie Domain-Name, UUID, Quelle und vorgesehene Änderung im Vorfallbericht fest.

## Dauerhaften Build-Gast wiederherstellen

Der Gast der Build-Farm wurde während eines Ausfalls von einem Operator mithilfe einer XML-Datei erstellt. Die aktuelle Administration überprüft vor Änderungen zunächst die Verbindung und den Bestand:

```sh
virsh uri
virsh list --all
virsh dominfo build-worker-07
```

Die URI bestätigt die Systemverbindung von libvirt. Der Gast fehlt in der Domainliste. Daher sucht die Administration die freigegebene XML-Datei aus dem Konfigurationsmanagement und überprüft Name, UUID, Festplattenquelle und Netzwerkschnittstelle. Eine Sicherungskopie der XML-Datei wird im üblichen Änderungsprotokoll aufbewahrt. Die Administration prüft die Syntax mit dem verfügbaren XML-Validierungswerkzeug und registriert dann die Definition:

```sh
virt-xml-validate build-worker-07.xml
virsh define build-worker-07.xml
virsh dominfo build-worker-07
```

Die Befehle sind Beispiele für einen Host, auf dem das Dienstprogramm und das Schema installiert sind. Die Validierung prüft die XML-Struktur, beweist jedoch nicht, dass referenzierter Speicher, Netzwerke oder Hardware verfügbar sind. Die Administration vergleicht die Festplattenquelle mit dem Datastore-Bestand und bestätigt, dass es sich um die vorhandene Festplatte des Gasts handelt und nicht um ein ähnlich benanntes, veraltetes Abbild. Erst dann startet sie den Gast und überprüft seinen Status:

```sh
virsh start build-worker-07
virsh domstate build-worker-07
virsh domiflist build-worker-07
virsh domblklist build-worker-07 --details
```

Der Gast wechselt in den laufenden Zustand, aber sein Build-Dienst ist noch nicht erreichbar. Die Schnittstellenliste zeigt, dass er mit dem erwarteten virtuellen Netzwerk verbunden ist. Die Administration überprüft die Host-Bridge und die Richtlinie für DHCP oder statische Adressierung und bestätigt anschließend über die Gastkonsole oder einen zugelassenen Gast-Agent den Status des Betriebssystems. Die Wiederherstellung des Dienstes wird getrennt von der Lebenszyklusaktion des Hypervisors dokumentiert.

Anschließend entscheidet das Team, ob dieser Gast einen Hostneustart überstehen soll. Da es sich um einen produktiven Build-Worker handelt, bleibt seine persistente Definition erhalten. Der Autostart wird aktiviert, nachdem geprüft wurde, dass Speicher- und Netzwerkabhängigkeiten korrekt gestartet werden:

```sh
virsh autostart build-worker-07
virsh dominfo build-worker-07
```

Für ein geplantes Wartungsfenster fordert die Administration das Herunterfahren des Gasts an und wartet, bis der Vorgang abgeschlossen ist. Wird der Gast nicht beendet, sollten Sie seine Konsole und den Anwendungsstatus untersuchen, bevor Sie einen erzwungenen Stopp wählen. Ein destruktiver Befehl hat eine andere betriebliche Bedeutung als ein ordnungsgemäßes Herunterfahren:

```sh
virsh shutdown build-worker-07
virsh domstate build-worker-07
```

Erfordert ein Notfall den sofortigen Stopp, sollten Sie zunächst die Anwendungskonsistenz und die Auswirkungen auf laufende Arbeiten berücksichtigen. Ein erzwungener Stopp sollte dokumentiert werden. Beim nächsten Start sind anschließend das Gastdateisystem und die Dienste zu überprüfen. Er ist kein routinemäßiger Ersatz für das Herunterfahren.

| Aktion | Domain-Definition bleibt erhalten? | Gaststatus danach | Geeignete Verwendung |
|---|---|---|---|
| `define` | Ja, persistent | Üblicherweise inaktiv, bis der Gast gestartet wird | Geprüfte XML-Datei für die laufende Verwaltung registrieren |
| `create` | Temporär, sofern nicht die einmalige XML-Konfiguration eines vorhandenen persistenten Gasts verwendet wird | Startet sofort | Kontrollierter temporärer Lauf oder einmalige Konfiguration |
| `start` | Ja, sofern bereits persistent | Bei Erfolg aktiv | Eine zuvor definierte inaktive Domain starten |
| `shutdown` | Ja | Wird beendet, nachdem der Gast die Anforderung verarbeitet hat | Geplante, ordnungsgemäße Wartung |
| `destroy` | Ja, bei einer persistenten Domain | Wird sofort gestoppt | Dringender Stopp, wenn ein ordnungsgemäßes Herunterfahren nicht infrage kommt |
| `undefine` | Entfernt die persistente Definition | Bedeutet nicht, dass die Festplattendaten sicher gelöscht werden können | Domain nach Prüfung von Speicher und Metadaten außer Betrieb nehmen |

Libvirt dokumentiert einen lokalen Testtreiber zur Übung von Befehlen. Er hält den simulierten Gastzustand im Arbeitsspeicher. `test:///default` stellt eine Verbindung zur integrierten Konfiguration her. Verwende für Übungen zum Gastlebenszyklus eine interaktive Sitzung mit `virsh -c test:///default`, damit die Verbindung zwischen Befehlen offen bleibt. Der Testtreiber startet keinen QEMU-Gast und greift nicht auf dessen Datenträger zu. Übe damit den Zusammenhang zwischen `uri`, `list --all` und der ausgewählten Verbindung, bevor du reale Gäste verwaltest.

```console
$ virsh -c test:///default list --all
```

## Domain-Auswahl und Risiken beim Stoppen

- **Falsche Verbindungs-URI verwenden.** Bestätigen Sie URI und Berechtigungen, bevor Sie entscheiden, dass eine Domain fehlt, oder Lebenszyklusbefehle ausführen.
- **Aktiv mit persistent verwechseln.** Prüfen Sie sowohl den Laufzeitstatus als auch, ob eine Definition für den Hoststart erhalten bleibt.
- **Annehmen, dass die XML-Validierung die Betriebsbereitschaft beweist.** Sie prüft die Struktur, nicht die Verfügbarkeit von Festplattenpfaden, Netzwerken oder Geräten.
- **XML ohne Prüfung der Identität wiederverwenden.** Überprüfen Sie Name, UUID, Festplattenquellen und Netzwerkanbindungen, bevor Sie eine Kopie definieren.
- **`destroy` als normales Herunterfahren verwenden.** Damit wird sofort gestoppt, wodurch Schreibvorgänge oder Aufträge des Gasts unterbrochen werden können.
- **Speicher nach dem Aufheben der Domain-Definition löschen.** Prüfen Sie Datenverantwortung, Sicherungen und Aufbewahrung getrennt vom Entfernen der libvirt-Definition.

:::exam-lens Dauerhafte und transiente Domains
- Unterscheiden Sie zwischen dem Definieren einer persistenten Domain und dem Erstellen eines temporären Laufzeitgasts.
- Verwenden Sie `virsh`-Befehle zur Prüfung der ausgewählten Verbindung und des Domainstatus.
- Lesen Sie die Domain-XML, um die Konfiguration von Arbeitsspeicher, CPU, Festplatten und Netzwerk zu prüfen.
- Wählen Sie je nach Vorfall und Datenrisiko ein ordnungsgemäßes Herunterfahren oder einen sofortigen Stopp.
- Erklären Sie, warum die XML-Validierung nicht nachweist, dass die Hostressourcen bereit sind.
:::

## Gast und Dienst prüfen

- Bestätigen Sie die libvirt-Verbindung, bevor Sie Gäste untersuchen oder ändern.
- Persistente Definition und aktiver Laufzeitstatus sind voneinander unabhängige Eigenschaften.
- Prüfen Sie vor der Registrierung die XML-Identität und alle Verweise auf Hostressourcen.
- Überprüfen Sie nach dem Start einer Domain Speicher, Netzwerk und Zustand des Gasts.
- Behandeln Sie sofortige Stopps und das Löschen von Speicher als getrennte Aktionen mit erheblichen Auswirkungen.
