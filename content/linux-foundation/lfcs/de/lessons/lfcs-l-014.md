---
exam: lfcs
lang: de
id: lfcs-l-014
title: Statische Routen hinzufügen und überprüfen
summary: Einen nächsten Hop auswählen, eine Route sicher einrichten und den vorgesehenen Pfad über den Netzwerkmanager des
  Hosts dauerhaft konfigurieren.
---

:::brief Neues Subnetz benötigt eine spezifische Route
Ein Warehouse-Server wurde in ein neues Subnetz verschoben, und das Betriebsteam meldet, dass ein Anwendungsnetzwerk vom Überwachungshost aus nicht erreichbar ist. Das Standardgateway verarbeitet weiterhin den Internetverkehr, daher würde sein Austausch andere Dienste unterbrechen. Sie müssen die Routenauswahl untersuchen, eine spezifische Route über den richtigen Router hinzufügen und sie mithilfe des für die Netzwerkkonfiguration des Systems zuständigen Dienstes dauerhaft einrichten.
:::

## Präfixauswahl und Policy Routing

### Eine Route beschreibt ein Ziel und einen Pfad

Eine IPv4-Route ordnet einem Zielpräfix einen nächsten Hop, eine Ausgabeschnittstelle oder beides zu. Der Kernel verwendet das Ergebnis der Routensuche, um zu entscheiden, wohin ein Paket gesendet wird. Der Befehl `ip route` liest und ändert Routen in der Linux-Routingtabelle. Verwenden Sie `ip route show`, um Einträge zu untersuchen. Eine Route kann ein Zielnetzwerk, ein Gateway, ein Gerät, einen Hinweis auf eine Quelladresse, eine Metrik und ein Protokollkennzeichen angeben. Verwenden Sie nur Attribute, die für den Entwurf erforderlich und von der Hostkonfiguration unterstützt werden.

Eine direkt verbundene Route erscheint normalerweise, wenn eine Schnittstelle mit einer Adresse und einem Präfix konfiguriert wird. Der Kernel kann Pakete für dieses Subnetz direkt über die Schnittstelle senden und löst Nachbaradressen auf der Schicht 2 auf. Für eine Route zu einem entfernten Subnetz wird normalerweise ein Router als nächster Hop verwendet, der über ein verbundenes Netzwerk erreichbar ist. Eine Standardroute ist ein Auffangpfad für Ziele, die keiner spezifischeren Route entsprechen. Sie sollte nicht als Abkürzung hinzugefügt werden, wenn lediglich ein einzelnes Anwendungspräfix fehlt.

Die Routingentscheidung verwendet das spezifischste passende Präfix. Beispielsweise wird eine Route `/24` zu `10.70.12.0/24` gegenüber einer Route `/16` zu `10.70.0.0/16` für eine Adresse innerhalb von `/24` bevorzugt. Haben mehrere Kandidaten dieselbe Präfixlänge, beeinflussen Metriken und andere Attribute die Auswahl. Eine Metrik ist ein Präferenzwert und keine Bandbreitenmessung.

Der nächste Hop muss über die ausgewählte Verbindung erreichbar sein, sofern die Konfiguration keine ausdrücklich unterstützte On-Link-Anordnung verwendet. Liegt das Gateway außerhalb aller verbundenen Subnetze, wird die Route möglicherweise abgelehnt oder die Nachbarauflösung schlägt fehl. ### Lokale Routen und Weiterleitungsrouten

Eine auf einem Server eingerichtete Route steuert den von diesem Server erzeugten Verkehr und seine gesendeten Antworten. Dadurch wird der Server nicht automatisch zu einem Router für andere Hosts. Ein Linux-Rechner, der Pakete zwischen Schnittstellen weiterleitet, benötigt außerdem eine aktivierte Kernel-Weiterleitung und eine Firewallrichtlinie, die den Verkehr zulässt. Laut Kernel-Dokumentation ist die IPv4-Weiterleitung standardmäßig deaktiviert. Halten Sie die Fehlersuche bei Hostrouten getrennt von der Gateway-Konfiguration.

Der Rückweg ist wichtig. Sendet Host A ein Paket über Router R1 an einen Server, der Server antwortet jedoch über einen nicht zugehörigen Router R2, sehen zustandsbehaftete Firewalls und NAT möglicherweise nicht beide Richtungen. Die Verbindung kann fehlschlagen, obwohl jeder Host irgendeine Route zum Ziel hat. Prüfen Sie beide Richtungen, einschließlich der Rückroute des entfernten Systems zum Quellnetzwerk.

Linux kann Policy Routing mit mehreren Tabellen und Regeln verwenden, die sich auf Auswahlkriterien wie Quelladresse oder Paketmarkierung stützen. In diesem Fall lässt sich der ausgewählte Pfad möglicherweise nicht allein anhand der Haupttabelle erklären. `ip rule show` zeigt die Regeln der Richtliniendatenbank an, und `ip route show table all` hilft dabei, Routen in anderen Tabellen als der Haupttabelle aufzudecken. ### Vorübergehender Zustand und dauerhafte Konfiguration

`ip route add` ändert die Routingtabelle des laufenden Kernels. Das ist für einen kontrollierten Test nützlich, aber die Route verschwindet normalerweise beim Neustart des Rechners oder wenn der Netzwerkmanager den Zustand der Schnittstelle neu aufbaut. Die dauerhafte Konfiguration gehört in das Konfigurationssystem, das für die Schnittstelle zuständig ist, beispielsweise NetworkManager, systemd-networkd oder den Netzwerk-Konfigurationsdienst einer Distribution. Dateinamen und Syntax unterscheiden sich je nach Distribution und Version. Ermitteln Sie den aktiven Dienst und verwenden Sie dessen unterstützte Konfiguration. Prüfen Sie anschließend die Route nach einem Neuladen und einem Neustart innerhalb eines genehmigten Wartungsfensters.

Bevorzugen Sie ein spezifisches Zielpräfix gegenüber einer Standardroute. Eine spezifische Route betrifft weniger Pakete und macht die Absicht deutlich. Nehmen Sie Ziel, nächsten Hop, Schnittstelle, erwartetes Quellnetzwerk und Rollback in den Änderungsdatensatz auf. Hat der Kernel bereits eine Route zu demselben Präfix, vergleichen Sie Metriken und Protokollzuständigkeit, bevor Sie sie ersetzen. Mehrere konkurrierende Routen können zu einem anderen Ergebnis führen, als ein einzelner manueller Test erwarten lässt.

| Routenform | Auswahlscope | Typische Verwendung |
|---|---|---|
| Verbundenes Präfix | Ein direkt angeschlossenes Subnetz | Nachbarn in einem Schnittstellennetzwerk erreichen |
| Spezifisches statisches Präfix | Ein entferntes Zielnetzwerk | Ein entferntes Büro oder ein Dienstsegment erreichen |
| Standardroute | Ziele ohne spezifischere Übereinstimmung | Allgemein ausgehenden Verkehr an einen vorgelagerten Router senden |
| Route in einer Richtlinientabelle | Durch Regeln ausgewählte Pakete | Pfade nach Quelle, Markierung oder Routingdomäne trennen |

## Pfad zum entfernten Netz prüfen

Ein Überwachungshost verwendet `192.0.2.25/24` auf `ens192`. Der Router unter `192.0.2.1` ermöglicht den Zugriff auf das Anwendungsnetzwerk `198.51.100.0/24`. Der Host hat bereits eine Standardroute über diesen Router, aber die gewünschte Route wird ausdrücklich hinzugefügt, damit die Änderung begrenzt und sichtbar bleibt. Prüfen Sie zuerst die Adresse, alle Routen und den vom Kernel gewählten Pfad zu einem repräsentativen Ziel.

```sh
ip -br address show dev ens192
ip route show
ip route get 198.51.100.42
ip rule show
```

Die Ausgabe der Routensuche ist hilfreicher als die Annahme, dass ein Ziel das vorgesehene Gateway verwendet. Sie meldet den für die Abfrage ausgewählten Pfad. Wenn der Host mehrere Adressen oder Richtlinienregeln hat, geben Sie in der Diagnoseabfrage gegebenenfalls eine Quelladresse an. Prüfen Sie, ob das ausgewählte Ausgabegerät und die Quelladresse dem Netzwerkentwurf entsprechen. Eine erfolgreiche Abfrage bestätigt nur, dass der lokale Kernel eine Route ausgewählt hat. Sie beweist nicht, dass der Router korrekt weiterleitet oder auf der Gegenseite eine Rückroute vorhanden ist.

Fügen Sie für einen vorübergehenden Test das spezifische Präfix hinzu und fragen Sie anschließend den ausgewählten Pfad erneut ab:

```sh
ip route add 198.51.100.0/24 via 192.0.2.1 dev ens192
ip route show 198.51.100.0/24
ip route get 198.51.100.42
```

Das Gateway ist über `ens192` direkt erreichbar, daher ist in diesem Beispiel ein plausibler nächster Hop vorhanden. Der Befehl macht die Route nicht dauerhaft.

Schlägt der Test fehl, verfolgen Sie ein Ziel und eine Quelle. Prüfen Sie, ob die Routensuche das erwartete Gerät auswählt, ob die Nachbarauflösung das Gateway findet und ob Pakete die Schnittstelle verlassen. Untersuchen Sie anschließend den vorgelagerten Router und die Rückroute. Eine Paketerfassung kann die lokale Routenauswahl von einer Verwerfung auf dem vorgelagerten System unterscheiden. Erweitern Sie die Route nicht auf `0.0.0.0/0`, nur damit das Problem scheinbar verschwindet, denn dadurch könnte jedes Ziel umgeleitet werden, für das es keine spezifischere Übereinstimmung gibt.

Sobald die Route bestätigt ist, tragen Sie sie mithilfe des dokumentierten Formats der installierten Distribution in die Konfiguration des aktiven Netzwerkmanagers für `ens192` ein. Laden Sie die Konfiguration innerhalb des genehmigten Wartungsfensters neu und überprüfen Sie anschließend die Routenauswahl sowie die Beständigkeit nach einem Neustart. Entfernen Sie den vorübergehenden Eintrag, falls er nicht übernommen wurde.

Eine Route kann mit einem passenden Löschbefehl aus der laufenden Tabelle entfernt werden, wenn der Test zurückgesetzt werden muss:

```sh
ip route del 198.51.100.0/24 via 192.0.2.1 dev ens192
ip route show
```

Verwenden Sie beim Entfernen einer Route genau die von `ip route show` angezeigten Attribute. Ist der Netzwerkmanager für die Route zuständig, entfernen Sie auch dessen dauerhafte Einstellung oder setzen Sie sie zurück. Andernfalls kann er den Eintrag erneut installieren und beim nächsten Vorfall Verwirrung verursachen. Vergewissern Sie sich nach dem Rollback, dass die Standardroute und nicht zugehörige verbundene Netzwerke unverändert geblieben sind.

Der iproute2-Befehl `ip route get` ermittelt den Pfad zu einem Ziel mit der Routenauswahl des Kernels. Gib `from` an, wenn der Test eine Anwendung mit fester lokaler Adresse darstellen soll und quellbasierte Regeln greifen können. Der gewählte Pfad belegt den Lookup. Prüfe Datenverkehr und Rückweg separat. Die Terminalausgabe unten ist für ein bereits eingerichtetes Schulungsnetz simuliert.

```oca-lab
{
  "id": "lfcs-014-route-check",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Route zum freigegebenen Ziel auflösen",
  "prompt": "Schreibgeschützte Simulation des Routing-Lookups.",
  "promptText": "[learner@route-check ~]$",
  "hostTitle": "learner@route-check:~",
  "envBadge": "Simulation",
  "welcome": "Schreibgeschützte Simulation des Routing-Lookups.",
  "tasks": [
    {
      "id": "route-for-app",
      "prompt": "Route zu 198.51.100.42 mit der Quelle 192.0.2.20 ermitteln.",
      "hint": "ip route get DESTINATION from SOURCE verwenden.",
      "accept": [
        "^ip\\s+route\\s+get\\s+198\\.51\\.100\\.42\\s+from\\s+192\\.0\\.2\\.20$"
      ]
    }
  ],
  "commands": {
    "ip route get 198.51.100.42 from 192.0.2.20": "198.51.100.42 from 192.0.2.20 via 192.0.2.1 dev ens192 uid 1000\n    cache"
  }
}
```

## Fehler bei Next Hop, Metrik und Rücknahme

- **Die Standardroute wegen eines einzelnen fehlenden Subnetzes ersetzen.** Fügen Sie ein spezifisches Präfix hinzu, damit nicht zugehörige Ziele ihren bestehenden Pfad beibehalten.
- **Einen nicht erreichbaren nächsten Hop auswählen.** Prüfen Sie, ob sich das Gateway auf einer verbundenen Verbindung befindet oder absichtlich als On-Link konfiguriert ist.
- **Eine aktive Route für dauerhaft halten.** Konfigurieren Sie die Route über den Dienst, der für die Schnittstelle zuständig ist, und prüfen Sie sie nach einem Neustart.
- **Nur die Haupttabelle lesen.** Prüfen Sie die Richtlinienregeln und alle Tabellen, wenn die Routenauswahl nicht zum sichtbaren Eintrag in der Haupttabelle passt.
- **Routing mit Weiterleitung verwechseln.** Die eigene Route eines Servers aktiviert nicht das Routing von Verkehr für andere Hosts.
- **Den Rückweg ignorieren.** Vergewissern Sie sich, dass das Zielnetzwerk eine Route zurück zur ursprünglichen Quelle hat.

:::exam-lens Konfigurierte Routen und Pfad zum Ziel
- Eine Route lesen und Ziel, nächsten Hop, Schnittstelle und Metrik bestimmen.
- Eine spezifische Route auswählen, statt den Standardpfad unnötig zu ändern.
- Die Ausgabe der Routensuche verwenden, um den vom Kernel ausgewählten Pfad zu einem Ziel zu bestätigen.
- Eine vorübergehende Kernelroute von der dauerhaften Konfiguration des Netzwerkmanagers unterscheiden.
- Policy Routing und Erreichbarkeit des Rückwegs prüfen, wenn eine Route korrekt erscheint, der Verkehr aber fehlschlägt.
:::

## Route und Dienst überprüfen

- Routen ordnen Zielpräfixen einen nächsten Hop oder ein Ausgabegerät zu.
- Im Allgemeinen liefert das längste passende Präfix die spezifischste Übereinstimmung für ein Ziel.
- `ip route get` zeigt den vom Kernel für eine Zielabfrage ausgewählten Pfad.
- Änderungen an aktiven `ip route` benötigen eine dauerhafte Konfiguration über den aktiven Netzwerkmanager.
- Prüfen Sie den Hin- und Rückweg und verwechseln Sie Routing nicht mit der Paketweiterleitung.
