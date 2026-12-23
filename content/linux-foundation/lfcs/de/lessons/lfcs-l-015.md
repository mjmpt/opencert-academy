---
exam: lfcs
lang: de
id: lfcs-l-015
title: Resiliente Linux-Verbindungen mit Bridges und Bonds aufbauen
summary: Layer-2-Bridging von Link-Aggregation unterscheiden und anschließend eine Änderung überprüfen, ohne die Host-Konnektivität
  zu verlieren.
---

:::brief Host bei Uplink-Ausfall erreichbar halten
Ein regionales Lager betreibt zwei Linux-Virtualisierungshosts mit jeweils zwei Ethernet-Ports, die an verwaltete Switches angeschlossen sind. Ein Wartungsticket fordert, dass virtuelle Maschinen ein gemeinsames Layer-2-Segment nutzen können und ein Kabelausfall den Host nicht isoliert. Der Administrator muss entscheiden, welche Verbindungen in eine Bridge und welche in einen Bond gehören, und vor Abschluss des Wartungsfensters nachweisen, dass die Änderung funktioniert.
:::

## Bridging, Bonding und Fehlererkennung

### Eine Bridge leitet Ethernet-Frames weiter

Eine Linux-Bridge ist ein virtueller Layer-2-Switch. Sie verbindet Ports und leitet Ethernet-Frames anhand der Ziel-MAC-Adressen weiter. Eine Bridge wird nicht zum Router, nur weil mehrere Schnittstellen angeschlossen sind. Wenn der Host eine IP-Adresse in diesem Segment haben soll, benötigt er eine separate Layer-3-Schnittstelle, beispielsweise das Bridge-Gerät selbst. Virtuelle Netzwerkkarten von Gästen können an dieselbe Bridge angeschlossen werden, damit die Gäste an diesem Layer-2-Netzwerk teilnehmen.

Die Bridge lernt Quell-MAC-Adressen und ordnet sie Ports zu. Wenn sie ein Ziel kennt, kann sie die Weiterleitung zum erlernten Port vornehmen. Unbekannte Ziele und Broadcast-Verkehr werden gemäß den Weiterleitungsregeln der Bridge behandelt. Dies unterscheidet sich von einer Linux-IP-Route, die anhand eines IP-Präfixes den nächsten Hop auswählt. Halten Sie diese Unterscheidung beim Debugging klar: Eine fehlende Route wird nicht durch Hinzufügen eines Bridge-Ports behoben, und eine Bridge kann nicht selbst zwischen separaten IP-Subnetzen routen.

Das Bridging physischer Schnittstellen kann ein vorhandenes LAN auf einen Host erweitern oder virtuelle Maschinen mit diesem LAN verbinden. Eine Bridge kann auch ausschließlich virtuelle Segmente verbinden. Wenn die Verwaltungsadresse eines Hosts derzeit auf einer physischen NIC liegt, ändert ihre Verschiebung auf eine neue Bridge die Schnittstelle, der die Adresse zugewiesen ist, und kann die Fernverwaltung unterbrechen. Planen Sie vor einer Änderung an einem per Fernzugriff verwalteten Server einen Konsolenzugriff oder ein Rollback.

### Bonding kombiniert Verbindungen für Ausfallsicherheit oder Verteilung

Bonding stellt mehrere physische Netzwerkschnittstellen als eine logische Schnittstelle dar. Der Bonding-Modus bestimmt, ob eine Standby-Verbindung übernimmt, ob der Datenverkehr verteilt werden kann und welche Funktionen der Switch unterstützen muss. Active-Backup wird häufig für die Link-Redundanz gewählt, ohne dass auf dem Switch eine Link-Aggregation-Gruppe erforderlich ist. Ein Verteilungsmodus wie 802.3ad hängt von einer kompatiblen Switch-Konfiguration und dem Verhalten der Verbindungen ab. Zwei angeschlossene Kabel allein beweisen nicht, dass der konfigurierte Modus vom vorgeschalteten Switch unterstützt wird.

Die Bond-Überwachung ist wichtig. Der Treiber kann den Link-Status beobachten, während Überwachungsverfahren, die die Netzwerk-Erreichbarkeit prüfen, einige Ausfälle jenseits eines Trägerverlusts erkennen können. Ein Link kann Träger melden, obwohl der Pfad hinter dem lokalen Switch unterbrochen ist. Umgekehrt kann eine übermäßig aggressive Überwachung bei vorübergehenden Störungen unnötige Failover auslösen. Lesen Sie die Konfiguration des Netzwerkmanagers der Distribution und den Bonding-Status des Kernels gemeinsam aus, statt davon auszugehen, dass ein persistentes Profil und ein laufendes Kernel-Gerät übereinstimmen.

Eine Bridge und ein Bond lösen unterschiedliche Probleme und können übereinandergeschichtet werden. Bei einer verbreiteten Host-Konfiguration liegt ein Bond unter einer Bridge: Physische Ports werden dem Bond untergeordnet, und der Bond wird an die Bridge angeschlossen. Virtuelle Gäste werden dann an die Bridge angeschlossen. Die Layer-3-Konfiguration des Hosts gehört normalerweise auf die Bridge, wenn der Host eine Adresse in diesem gebridgten Netzwerk benötigt. Die genaue Syntax für die persistente Konfiguration hängt von der Distribution und dem Netzwerkmanager ab.

### Redundanz ist eine Eigenschaft der Topologie

Ein Bond kann vor einem Kabel- oder NIC-Ausfall schützen, aber nicht automatisch vor einem ausgefallenen Switch, gemeinsamer Stromversorgung, fehlerhafter VLAN-Konfiguration oder einem ausgefallenen vorgeschalteten Router. Active-Backup-Verbindungen, die an zwei Switches enden, erfordern eine Topologie dieser Switches, die das vorgesehene Failover unterstützt. Eine Topologie mit mehreren Switches kann außerdem eine Schleifenvermeidung erfordern. Eine Bridge kann Teil einer Schleife werden, wenn redundante Layer-2-Pfade ohne ein Spanning-Tree-Konzept verbunden werden.

Dokumentieren Sie vor einer Änderung für jedes Mitglied den Switch-Port, das VLAN, die Verbindungsgeschwindigkeit und die Aggregationseinstellungen. Bestätigen Sie, ob beide Verbindungen denselben Switch oder ein unterstütztes Multi-Chassis-Paar erreichen. Bitten Sie das Netzwerkteam, die Switch-Konfiguration im selben Wartungsplan zu überprüfen. Eine Linux-Konfiguration kann syntaktisch gültig sein und trotzdem fehlschlagen, wenn der Switch ein anderes Aggregationsprotokoll oder eine andere VLAN-Tagging-Konfiguration erwartet.

### Persistente Konfiguration und Live-Status unterscheiden

Befehle wie `ip link` können Live-Schnittstellen untersuchen oder ändern. Ein Netzwerkmanager der Distribution speichert die persistente Konfiguration in der Regel getrennt. Eine vorübergehende Änderung mit `ip link set` kann nach einem Neustart verschwinden, während ein gespeichertes Profil möglicherweise noch nicht aktiv ist. Ermitteln Sie vor dem Bearbeiten von Dateien, welcher Netzwerkmanager zuständig ist. Lassen Sie nicht zwei unabhängige Werkzeuge dieselbe Schnittstelle verwalten.

| Anforderung | Bridge | Bond |
|---|---|---|
| Virtuelle Netzwerkkarten mit einem Ethernet-Segment verbinden | Ja, Bridge-Ports leiten Layer-2-Frames weiter | Nein, er verbindet selbst keine Gast-Ports |
| Physische NICs zu einer logischen Verbindung kombinieren | Nein | Ja |
| Link-Failover bereitstellen | Nicht ihr Zweck | Abhängig von Bonding-Modus und Überwachung |
| Switch-Aggregationskonfiguration erfordern | Nicht für gewöhnliches lokales Bridging, die Topologie bleibt jedoch wichtig | Erforderlich für Modi wie 802.3ad |
| IP-Konfiguration des Hosts führen | Auf der Bridge-Schnittstelle möglich | Auf dem Bond möglich, wenn er nicht unter einer Bridge angeschlossen ist |

## Bond mit Bridge aufbauen und prüfen

Ein Virtualisierungshost verwendet `enp2s0` und `enp3s0` für einen redundanten Uplink. Das Netzwerkteam bestätigt das Active-Backup-Verhalten an zwei Switch-Ports. Die Bridge `br0` verbindet den Host und die Gastschnittstellen mit dem Lager-VLAN. Prüfen Sie zuerst die Schnittstellennamen und ihre Zuständigkeit. Auf einem System mit NetworkManager untersuchen Sie dessen aktive Verbindungen und den Gerätestatus mit `nmcli`. Leiten Sie den Schnittstellennamen nicht von einem anderen Host ab.

Für ein entbehrliches Labor oder ein Labor mit Konsolenzugriff lässt sich die Live-Topologie mit iproute2-Befehlen einrichten. Die persistente Konfiguration der Distribution sollte anschließend über den aktiven Netzwerkmanager erstellt werden.

```sh
ip -br link
ip -br address
ip route
ip link add bond0 type bond mode active-backup miimon 100
ip link set enp2s0 master bond0
ip link set enp3s0 master bond0
ip link set bond0 up
ip link add br0 type bridge
ip link set bond0 master br0
ip link set br0 up
bridge link show
cat /proc/net/bonding/bond0
```

Diese Vorlage lässt eine Adressmigration bewusst aus, da die richtige Adresse, das Präfix, das Gateway und das VLAN vom Standort abhängen. Wenn die Adresse des Hosts von `enp2s0` nach `br0` verschoben wird, entfernen Sie sie von der alten Schnittstelle und konfigurieren Sie sie mit dem Netzwerkmanager des Systems auf der Bridge. Behalten Sie die vorhandene Standardroute und die DNS-Einstellungen bei. Bevor die Änderung angewendet wird, sollte ein Remote-Operator ein zeitgesteuertes Rollback vorbereiten oder den Zugriff über eine Out-of-Band-Konsole sicherstellen.

Überprüfen Sie die Bridge-Mitgliedschaft mit `bridge link show`. Überprüfen Sie den Bond-Modus, den aktiven Slave und den Link-Status in `/proc/net/bonding/bond0`. Bestätigen Sie, dass die Bridge die erwartete Adresse hat und die Routen weiterhin über das vorgesehene Gateway führen. Testen Sie die Erreichbarkeit eines lokalen Gateways und eines genehmigten Dienstes. Ein erfolgreicher Ping an den Host selbst beweist nicht, dass die Weiterleitung zu Gästen oder externen Zielen funktioniert.

Trennen Sie während des genehmigten Wartungsfensters ein Mitgliedskabel oder deaktivieren Sie in Abstimmung mit dem Netzwerkteam den zugehörigen Switch-Port administrativ. Prüfen Sie, ob der Bond das erwartete verbleibende Mitglied auswählt und ein Gast seinen Dienst weiterhin nutzen kann. Stellen Sie die Verbindung wieder her, prüfen Sie die Wiederherstellung und dokumentieren Sie die Zeitstempel. Führen Sie an einem Produktions-Uplink keinen Ausfalltest ohne Wartungsgenehmigung und einen unabhängigen Verwaltungszugang durch.

Die Bonding-Dokumentation zu Linux 6.12 beschreibt die mit `miimon` konfigurierte Carrier-Überwachung. Die Übung setzt ein Intervall von 100 Millisekunden. Wird ein Kabel entfernt, kann der Carrier absinken. Bei einem Fehler in einem nachgelagerten Switch kann er aktiv bleiben. Beobachte beim Umschalten den aktiven Port und führe einen zugelassenen Ende-zu-Ende-Test aus. Nach Erstellung des Bonds meldet der Bonding-Treiber Mitgliedsinformationen in `/proc/net/bonding/bond0`.

```console
$ cat /proc/net/bonding/bond0
```

## Layer-2-Schleifen und Failover-Grenzen

- **Die Host-Adresse auf einem Bridge-Mitglied belassen.** Verschieben Sie die Layer-3-Einstellungen auf die Bridge, wenn der Host an diesem gebridgten Segment teilnimmt.
- **Einen Bond mit einer Bridge verwechseln.** Ein Bond kombiniert Verbindungen. Für den Anschluss von Gästen und die Layer-2-Weiterleitung ist weiterhin eine Bridge erforderlich.
- **802.3ad ohne Abstimmung mit dem Switch auswählen.** Stimmen Sie den Aggregationsmodus und die Mitgliedsports des Switches ab, bevor Sie die Linux-Konfiguration aktivieren.
- **Annehmen, dass Redundanz jeden Ausfall abdeckt.** Prüfen Sie Switch, Stromversorgung, VLAN, vorgeschaltetes Routing und gemeinsame Kabelpfade.
- **Verwaltungsverbindungen ohne Rollback aus der Ferne ändern.** Sorgen Sie vor dem Verschieben von Adressen für Konsolenzugriff oder ein getestetes Rollback.
- **Einem gespeicherten Profil vertrauen, ohne den Live-Status zu prüfen.** Untersuchen Sie nach der Aktivierung das aktive Gerät, die Routen, die Bridge-Mitgliedschaft und den Bond-Status.

:::exam-lens Bridge oder Bond auswählen
- Eine Linux-Bridge als Layer-2-Gerät zur Frame-Weiterleitung erkennen.
- Einen Bond auswählen, wenn mehrere physische Verbindungen als eine logische Schnittstelle erscheinen müssen.
- Failover-Modi von Aggregationsmodi unterscheiden und die Anforderungen an den Switch berücksichtigen.
- Die Live-Beziehung zwischen physischen Ports, Bond, Bridge, Host-Adresse und Gastschnittstellen analysieren.
:::

## Failover-Nachweise erfassen

- Eine Bridge verbindet Layer-2-Ports und leitet Ethernet-Frames weiter.
- Ein Bond kombiniert physische Verbindungen gemäß einem konfigurierten Modus.
- Eine Bridge über einem Bond ist ein verbreitetes Design für virtuelle Gäste mit ausfallsicheren Uplinks.
- Adresse und Route des Hosts müssen auf der richtigen logischen Schnittstelle konfiguriert sein.
- Prüfen Sie den Live-Status und testen Sie ein geplantes Failover über einen genehmigten Pfad.
