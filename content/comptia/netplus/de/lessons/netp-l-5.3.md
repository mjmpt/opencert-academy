---
id: netp-l-5.3
exam: netplus
lang: de
title: "Fehlerbehebung bei Netzwerkdiensten: Adressierung, DHCP, DNS, Routing und VLAN-Probleme"
summary: "Wie Sie häufige Dienstprobleme diagnostizieren: IP-Konflikte, falsche Subnetzmasken und Gateways, DHCP-Erschöpfung und Rogue-Server, DNS-Fehler, VLAN- und Trunk-Fehler, Routing-Schleifen und fehlende Routen, ACL-Blockaden sowie NTP-Probleme."
---

## Szenario

Der IT-Techniker eines Hotels hat in einer Schicht fünf offene Tickets: Ein Gast meldet „verbunden, aber kein Internet“; der Drucker an der Rezeption ist nicht mehr erreichbar, seit ein neuer Laptop hinzugekommen ist; Benutzer im Konferenzraum erhalten Adressen aus einem unbekannten Bereich 192.168.0.x; das neue VLAN für Smart-TVs hat überhaupt keine Konnektivität; und externe Mitarbeiter erreichen das Buchungssystem per IP, nicht jedoch per Name. Jedes Ticket betrifft ein anderes Dienstproblem. Diese Lektion zeigt, wie Sie diese Ursachen schnell eingrenzen.

## Was Sie wissen müssen

### Adressierungsprobleme

| Symptom | Wahrscheinliche Ursache | Prüfung |
|---|---|---|
| Adresse 169.254.x.x | DHCP nicht erreichbar | DHCP-Server, Relay, Scope, VLAN |
| Lokale Hosts erreichbar, andere Subnetze nicht | Falsches oder fehlendes Standardgateway | `ipconfig`, Erreichbarkeit des Gateways |
| Manche lokalen Hosts nicht erreichbar | Falsche Subnetzmaske | Maske mit dem Subnetzplan vergleichen |
| Sporadische Abbrüche, Warnungen über doppelte IP | IP-Adresskonflikt | ARP-Tabelle, DHCP-Reservierungen, statische Zuweisungen |
| Adresse aus unerwartetem Bereich | Rogue-DHCP-Server | DHCP-Snooping, Gerät über MAC-Adresse suchen |
| Neue Clients erhalten keine Adresse, andere laufen | DHCP-Scope erschöpft | Scope-Auslastung, Lease-Dauer |

### DNS-Probleme

- Name schlägt fehl, aber IP funktioniert: DNS-Server nicht erreichbar, falscher DNS-Server konfiguriert, fehlender Eintrag oder veralteter Cache.
- Falsche Antwort: veralteter Eintrag, Fehlkonfiguration bei Split-Horizon, Cache-Poisoning.
- Langsamer erster Zugriff: Timeouts bei einem ausgefallenen primären DNS-Server, bevor der sekundäre antwortet.
- Werkzeuge: `nslookup`, `dig`, `ipconfig /flushdns`, Prüfung der TTL.

### VLAN- und Switching-Probleme

- Port im **falschen VLAN** (Access-Port falsch konfiguriert): Das Gerät erhält eine Adresse aus einem anderen Subnetz oder gar keine.
- VLAN **fehlt in der Allowed-Liste des Trunks**: Geräte in diesem VLAN auf einem entfernten Switch erreichen ihr Gateway nicht.
- **Native-VLAN-Mismatch**: Datenverkehr gelangt ins falsche VLAN und Switches protokollieren Fehler.
- VLAN auf einem Switch nicht angelegt oder die SVI ist heruntergefahren (`shutdown`).
- **Spanning Tree** blockiert nach einer Topologieänderung den falschen Port, was zu einem suboptimalen Pfad führt.

### Routing-Probleme

- **Fehlende Route**: Der Router kennt keinen Pfad zu einem Subnetz; Traceroute endet an diesem Router.
- **Routing-Schleife (Routing Loop)**: Traceroute zeigt wiederholt dieselben Hops, bis die TTL abläuft.
- **Asymmetrisches Routing**: Datenverkehr geht über einen Pfad hinaus und kehrt über einen anderen zurück, was Stateful Firewalls oft unterbricht.
- **Falsche Standardroute** oder fehlende Rückroute von der Gegenseite.
- Dynamische Routing-Nachbarschaften bilden sich nicht (unpassende Area, Timer oder Authentifizierung).

### Weitere Dienstprobleme

- **ACL- oder Firewall-Regel** blockiert einen Port: Ping funktioniert, die Anwendung schlägt fehl. Prüfen Sie den Port mit `Test-NetConnection` oder `nc`.
- **NTP**: Falsche Uhrzeit stört Kerberos-Authentifizierung, Zertifikate und Logs.
- **Zertifikatsprobleme**: Abgelaufene Zertifikate oder nicht passende Namen stören HTTPS-Dienste.
- **Erschöpfter NAT- oder PAT-Pool**: Neue ausgehende Sitzungen schlagen zu Stoßzeiten fehl.

### Eine Prüfungsreihenfolge für Dienste

Wenn ein Benutzer sagt „das Netzwerk ist ausgefallen“, prüfen Sie die Dienste in der Reihenfolge, wie ein Client sie nutzt:

1. **Link**: Ist die Schnittstelle aktiv und mit der richtigen Geschwindigkeit verbunden?
2. **Adresse**: Hat der Client eine Adresse im richtigen Subnetz mit der richtigen Maske? Eine APIPA-Adresse oder ein unerwarteter Bereich deutet auf DHCP hin.
3. **Gateway**: Kann der Client sein Standardgateway anpingen? Wenn nicht, prüfen Sie VLAN, SVI und ARP.
4. **Hinter dem Gateway**: Erreicht er eine IP-Adresse in einem anderen Subnetz oder im Internet? Wenn nicht, prüfen Sie Routen, ACLs und NAT.
5. **Namen**: Funktioniert die Namensauflösung und liefert sie die richtige Adresse? Wenn nicht, prüfen Sie DNS-Einstellungen, Einträge und Caches.
6. **Anwendung**: Ist der Port offen und antwortet der Dienst? Testen Sie den Port und lesen Sie die Anwendungs-Logs.

Der erste Schritt, der fehlschlägt, zeigt Ihnen, welchen Dienst Sie untersuchen müssen. Tragen Sie das Ergebnis jedes Schritts ins Ticket ein, damit eine Eskalation auf Fakten aufbaut.

## So funktioniert es in der Praxis

Die Schicht des Technikers:

1. **Gast „kein Internet“**: Der Laptop zeigt `169.254.33.7`. Andere Gäste haben keine Probleme. Der Gäste-DHCP-Scope zeigt 250 von 250 Adressen vergeben bei einer Lease-Dauer von 7 Tagen. **Ursache**: Scope-Erschöpfung. **Behebung**: Lease-Dauer auf 4 Stunden verkürzt und den Scope auf ein /22 erweitert.
2. **Drucker an der Rezeption**: Der neue Laptop wurde mit der statischen IP des Druckers konfiguriert. `arp -a` auf dem Gateway-Switch zeigt, wie die IP des Druckers zwischen zwei MAC-Adressen hin- und herspringt. **Ursache**: IP-Konflikt. **Behebung**: Laptop auf DHCP umgestellt, dem Drucker eine Reservierung zugewiesen und die Adresse vom Scope ausgeschlossen.
3. **Konferenzraum 192.168.0.x**: Ein Gast hat einen Reise-Router (Travel Router) eingesteckt. `show ip dhcp snooping binding` ist leer, da Snooping auf diesem Switch ausgeschaltet ist. **Behebung**: Travel Router entfernt, DHCP-Snooping aktiviert und nur dem Uplink vertraut.
4. **Smart-TV-VLAN**: Das VLAN existiert auf dem Access-Switch, aber:

```
switch# show interfaces trunk
Port      Vlans allowed on trunk
Gi1/0/48  10,20,30
```

VLAN 40 fehlt auf dem Trunk zum Core. **Behebung**: `switchport trunk allowed vlan add 40`.

5. **Externe Mitarbeiter per Name**: Auf einem externen Laptop:

```
C:\> nslookup booking.hotel.example
Server:  dns.isp.example
*** dns.isp.example can't find booking.hotel.example: Non-existent domain
```

Das VPN-Profil nutzt Split Tunnel und übermittelt den internen DNS-Server nicht. **Behebung**: VPN-Profil aktualisiert, sodass interne DNS-Server und das interne Domänensuffix übergeben werden.

Jede Behebung wird mit dem betroffenen Benutzer verifiziert, und das Ticket dokumentiert die Ursache für die Wissensdatenbank.

## Häufige Fehler

- **Bei „kein Internet“ direkt die Internetleitung verdächtigen.** Prüfen Sie zuerst die Adresse des Clients.
- **Statische Adressen innerhalb von DHCP-Bereichen.** Konflikte sind die Folge. Schließen Sie sie aus oder legen Sie Reservierungen an.
- **Den Trunk vergessen, wenn ein VLAN ergänzt wird.** Das VLAN funktioniert dann nur auf einem einzigen Switch.
- **Nur mit Ping testen.** ICMP kann durchkommen, während der Anwendungsport blockiert ist. Testen Sie den Port.
- **DNS nur auf dem Client leeren.** Veraltete Einträge können auf dem Server oder im Cache eines Resolvers mit langer TTL liegen.
- **Den Rückweg ignorieren.** Eine Route in nur eine Richtung genügt nicht; prüfen Sie beide Richtungen.
- **Mehrere Einstellungen gleichzeitig ändern.** Wenn VLAN, Route und DNS-Eintrag zusammen bearbeitet werden, erkennen Sie nicht, welche Änderung das Problem behoben oder ausgelöst hat. Nehmen Sie eine Änderung vor, testen Sie sie und gehen Sie dann weiter.

## Prüfungsschwerpunkt

- APIPA-Adressen, falsche Masken oder Gateways, IP-Konflikte, Rogue-DHCP und Scope-Erschöpfung diagnostizieren.
- DNS-Probleme diagnostizieren: falscher Server, fehlender Eintrag, veralteter Cache, Split-Tunnel-DNS.
- VLAN-Probleme diagnostizieren: falsches Access-VLAN, Trunk-Allowed-Listen, Native-VLAN-Mismatch.
- Routing-Probleme diagnostizieren: fehlende Routen, Schleifen, asymmetrische Pfade.
- ACL-, NTP-, Zertifikats- und NAT-Erschöpfungsprobleme erkennen.

## Zusammenfassung

- Beginnen Sie mit der eigenen Konfiguration des Clients: Adresse, Maske, Gateway, DNS.
- DHCP-Probleme zeigen sich durch APIPA-Adressen, fremde Bereiche oder fehlende Adressen für neue Clients.
- DNS-Probleme zeigen sich als „funktioniert per IP, nicht per Name“.
- VLAN-Probleme verstecken sich häufig in der Trunk-Konfiguration.
- Routing-Probleme werden in Traceroute sichtbar; prüfen Sie stets beide Richtungen.
