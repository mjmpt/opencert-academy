---
id: netp-l-3.4
exam: netplus
lang: de
title: "IPv4- und IPv6-Netzwerkdienste: DHCP, DNS, NTP und Adresszuweisung"
summary: "Wie Sie zentrale Netzwerkdienste implementieren: DHCP-Scopes, Optionen, Reservierungen und Relay, SLAAC und DHCPv6, DNS-Einträge, Zonen und Sicherheit sowie NTP-Zeitsynchronisation."
---

## Szenario

Ein Unternehmen eröffnet ein neues Bürogeschoss mit 150 Benutzern, 40 IP-Telefonen, 20 Druckern und einem Gäste-WLAN. Am ersten Tag erhalten neue Laptops Adressen aus dem Bereich 169.254, Telefone finden ihren Call-Server nicht, Benutzer in einem VLAN können keine internen Namen auflösen, und der Domain-Controller protokolliert Authentifizierungsfehler, weil die Switches eine falsche Uhrzeit anzeigen. Jedes Symptom weist auf einen zentralen Netzwerkdienst hin. Der Techniker muss DHCP, DNS und NTP für IPv4 und IPv6 korrekt einrichten.

## Was Sie wissen müssen

### DHCP für IPv4

Das **Dynamic Host Configuration Protocol** weist IP-Einstellungen automatisch zu. Der Austausch folgt dem **DORA**-Ablauf: **Discover** (Client-Broadcast), **Offer** (Server schlägt eine Adresse vor), **Request** (Client fordert sie an), **Acknowledge** (Server bestätigt). Clients verwenden UDP 68, Server UDP 67.

- Ein **Scope** (Bereich) ist ein Adressbereich für ein Subnetz, mit **Ausschlüssen (Exclusions)** für statische Geräte.
- Eine **Reservierung** vergibt einem Gerät (anhand der MAC-Adresse identifiziert) immer dieselbe Adresse, was für Drucker sinnvoll ist.
- Die **Lease-Dauer** steuert, wie lange ein Client die Adresse behält; Clients erneuern die Lease nach der Hälfte der Laufzeit. Kurze Leases eignen sich für Gästenetze, längere Leases für stabile Büronetze.
- **Optionen** liefern Konfigurationseinstellungen: Standardgateway (Option 3), DNS-Server (Option 6), Domänenname (Option 15), NTP-Server (Option 42) sowie herstellerspezifische Optionen wie einen Call-Server oder TFTP-Server für Telefone (zum Beispiel Option 150 bei manchen Telefonsystemen oder Option 66).
- Ein Client, der keinen DHCP-Server erreicht, weist sich selbst eine **APIPA**-Adresse (Link-Local) aus **169.254.0.0/16** zu, die nur im lokalen Segment funktioniert.

**DHCP-Relay**: Ein DHCP-Discover ist ein Broadcast und überschreitet keine Router. Ein Router oder Layer-3-Switch mit einem **Relay-Agent** (häufig als „IP-Helper“-Adresse konfiguriert) leitet die Anfrage als Unicast an einen zentralen DHCP-Server weiter und teilt dem Server mit, aus welchem Subnetz die Anfrage stammt.

### IPv6-Adresszuweisung

- **SLAAC** (Stateless Address Autoconfiguration): Der Router sendet **Router Advertisements** mit dem Präfix; der Host bildet seine eigene Adresse (mit einer zufälligen oder datenschutzbasierten Schnittstellen-ID) und nutzt den Router als Gateway.
- **Stateless DHCPv6**: SLAAC für die Adresse, DHCPv6 für zusätzliche Optionen wie DNS-Server.
- **Stateful DHCPv6**: Der Server weist Adressen zu, ähnlich wie DHCP für IPv4.
- Flags in Router Advertisements (M und O) teilen Hosts mit, welche Methode zu verwenden ist. Jede IPv6-Schnittstelle besitzt außerdem eine **Link-Local**-Adresse aus **fe80::/10**.

### DNS

Das **Domain Name System** ordnet Namen Adressen und weiteren Informationen über UDP und TCP Port **53** zu.

| Eintrag | Zweck |
|---|---|
| A / AAAA | Name zu IPv4- bzw. IPv6-Adresse |
| CNAME | Alias auf einen anderen Namen |
| MX | Mailserver für eine Domäne |
| TXT | Text, verwendet für SPF, DKIM und Domänenverifizierung |
| PTR | Adresse zu Name (Reverse Lookup) |
| NS | Nameserver für eine Zone |
| SOA | Start of Authority: Seriennummer der Zone und Timer |
| SRV | Standort eines Dienstes (Host und Port), verwendet von Active Directory und VoIP |

**Zonen**: **Forward**-Zonen (Namen zu Adressen) und **Reverse**-Zonen (Adressen zu Namen). Ein **Primary**-Server hält die beschreibbare Kopie; **Secondary**-Server erhalten Kopien per **Zonentransfer**. **Rekursive** Resolver schlagen Antworten im Auftrag von Clients nach; **autoritative** Server antworten für ihre eigenen Zonen. Der **TTL**-Wert legt fest, wie lange Antworten zwischengespeichert werden. **Split-Horizon-DNS** liefert internen Benutzern interne Antworten. Sicherheitsfunktionen: **DNSSEC** signiert Einträge, sodass Resolver die Authentizität prüfen können; **DNS over HTTPS (DoH)** und **DNS over TLS (DoT, Port 853)** verschlüsseln Anfragen.

### NTP

Das **Network Time Protocol** (UDP **123**) synchronisiert Uhren. Das **Stratum** beschreibt den Abstand zu einer Referenzuhr: Stratum 0 ist die Uhr selbst (GPS, Atomuhr), Stratum-1-Server sind direkt mit ihr verbunden und so weiter. Eine korrekte Uhrzeit ist entscheidend für Authentifizierung (Kerberos lehnt große Zeitabweichungen ab), Log-Korrelation, Zertifikate und geplante Aufgaben. Verwenden Sie mindestens zwei oder drei interne NTP-Quellen, die sich mit vertrauenswürdigen vorgelagerten Servern synchronisieren; **NTS** (Network Time Security) ergänzt Authentifizierung.

### IP-Adressmanagement

Wenn Netzwerke wachsen, veralten Tabellenkalkulationen mit Adresslisten schnell. Ein **IPAM**-Tool verwaltet Subnetze, DHCP-Scopes, Reservierungen und DNS-Einträge zentral, häufig durch Integration in die DHCP- und DNS-Server, und zeigt an, welche Adressen frei sind. Es hilft, Konflikte zu vermeiden, und beschleunigt die Planung neuer VLANs.

## So funktioniert es in der Praxis

Der Techniker richtet die Dienste für das neue Stockwerk ein (VLAN 10 Benutzer, VLAN 20 Telefone, VLAN 30 Drucker, VLAN 40 Gäste):

1. **DHCP-Scopes** auf dem zentralen Server, jeweils einer pro VLAN, mit Ausschlüssen für die ersten 20 Adressen. Lease-Dauer 8 Tage für Benutzer, 4 Stunden für Gäste. Druckerreservierungen über die MAC-Adresse. Telefon-Scope mit der Option für den Call-Server.
2. **Relay** auf dem Layer-3-Switch, da sich der DHCP-Server im Rechenzentrum befindet:

```
interface Vlan10
 ip address 10.10.10.1 255.255.255.0
 ip helper-address 10.0.5.10
interface Vlan20
 ip address 10.10.20.1 255.255.255.0
 ip helper-address 10.0.5.10
```

Das fehlende Relay in VLAN 10 war die Ursache für die 169.254-Adressen.

3. **IPv6**: Router Advertisements mit dem Präfix `2001:db8:10:10::/64`, gesetztem O-Flag und Stateless DHCPv6 zur Vergabe der DNS-Server.
4. **DNS**: interne Zone `corp.example` mit A- und AAAA-Einträgen für Server, PTR-Einträgen in den Reverse-Zonen sowie von Active Directory erstellten SRV-Einträgen. Das Gäste-VLAN verwendet ausschließlich öffentliche Resolver.
5. **NTP**: zwei interne NTP-Server synchronisieren sich mit öffentlichen Stratum-1- und Stratum-2-Quellen; alle Switches und Server verweisen auf diese internen Server:

```
ntp server 10.0.5.20
ntp server 10.0.5.21
clock timezone UTC 0
```

Tests von einem Client aus:

```
ipconfig /all          (Adresse, Gateway, DNS über DHCP)
nslookup fileserver.corp.example
nslookup 10.0.5.30     (Reverse Lookup)
w32tm /query /status   (Zeitquelle und Offset)
```

## Häufige Fehler

- **Kein DHCP-Relay in einem neuen VLAN.** Clients fallen auf APIPA-Adressen zurück. Konfigurieren Sie die Helper-Adresse.
- **Scopes überschneiden sich mit statischen Adressen.** Es entstehen Adresskonflikte. Schließen Sie statische Bereiche aus.
- **Fehlende PTR-Einträge.** Einige Anwendungen und Logs sind auf Reverse Lookups angewiesen. Legen Sie Reverse-Zonen an.
- **Lange DNS-TTLs vor einer Migration.** Clients behalten alte Adressen über Stunden hinweg im Cache. Senken Sie die TTLs rechtzeitig im Voraus.
- **Geräte ohne NTP.** Die Authentifizierung schlägt fehl und Logs lassen sich nicht korrelieren. Richten Sie alle Geräte auf dieselben Zeitquellen aus.
- **Rogue-DHCP-Server.** Ein eingesteckter Heimrouter verteilt falsche Adressen. Aktivieren Sie DHCP-Snooping auf den Switches.

## Prüfungsschwerpunkt

- DHCP-Scopes, Ausschlüsse, Reservierungen, Lease-Zeiten, Optionen und Relay konfigurieren.
- SLAAC, Stateless und Stateful DHCPv6 sowie Link-Local-Adressierung erklären.
- DNS-Eintragstypen, Zonentypen und DNS-Sicherheitsoptionen (DNSSEC, DoH, DoT) auswählen.
- NTP, Stratum-Ebenen und die Bedeutung der Zeitsynchronisation erläutern.
- Symptome wie APIPA-Adressen und Fehler bei der Namensauflösung erkennen.

## Zusammenfassung

- DHCP weist IPv4-Einstellungen über DORA zu; Relay-Agents leiten Anfragen über Router hinweg weiter.
- IPv6-Hosts verwenden SLAAC, Stateless DHCPv6 oder Stateful DHCPv6.
- DNS-Einträge ordnen Namen Adressen und Diensten zu; Zonen, TTLs und DNSSEC steuern Verhalten und Vertrauen.
- NTP hält Uhren für Authentifizierung, Protokolle und Zertifikate synchron.
- Viele Probleme am ersten Betriebstag beruhen auf fehlenden Relays, Einträgen oder Zeitquellen.
