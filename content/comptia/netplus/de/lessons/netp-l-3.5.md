---
id: netp-l-3.5
exam: netplus
lang: de
title: "Netzwerkzugriffs- und Verwaltungsmethoden: VPNs, Fernzugriff und Out-of-Band-Management"
summary: "Wie Benutzer und Administratoren Netzwerke erreichen: Site-to-Site- und Client-VPNs, Full- und Split-Tunnel, Remote Desktop, SSH, APIs und Konsolen, Jump-Hosts sowie In-Band- versus Out-of-Band-Management."
---

## Szenario

Ein Fertigungsunternehmen verfügt über einen Hauptsitz, zwei Werke und 80 Vertriebsmitarbeiter im Außendienst. Derzeit verbinden sich die Werksnetze unverschlüsselt über das Internet mit einem Dateiserver, der Außendienst nutzt einen im Internet freigegebenen Remote-Desktop-Port, und Netzwerkadministratoren verwalten Switches per Telnet über das Produktivnetz. Als im letzten Monat ein Core-Switch ausfiel, verloren die Administratoren den Zugriff auf alle anderen Geräte, weil der Management-Datenverkehr über diesen Switch lief. Die Sicherheitsprüfung fordert verschlüsselte Verbindungen und ein Managementkonzept, das auch bei einem Netzausfall funktioniert.

## Was Sie wissen müssen

### Site-to-Site-VPNs

Ein **Site-to-Site-VPN** verbindet ganze Netzwerke über das Internet durch einen verschlüsselten Tunnel zwischen zwei Gateways (Firewalls oder Routern). Benutzer müssen nichts installieren. Die gängige Protokollfamilie ist **IPsec**:

- **IKE (Internet Key Exchange)** über UDP 500 (und UDP 4500 bei NAT-Traversal) handelt Schlüssel und Security Associations aus.
- **ESP (Encapsulating Security Payload)** verschlüsselt und authentifiziert den Datenverkehr; **AH** authentifiziert lediglich und wird selten eingesetzt.
- Der **Tunnel-Modus** verschlüsselt das gesamte ursprüngliche Paket (verwendet zwischen Gateways); der **Transport-Modus** verschlüsselt die Nutzdaten (verwendet zwischen Hosts).

Alternativen sind **GRE**-Tunnel (allein unverschlüsselt, häufig mit IPsec kombiniert), MPLS-Netze von Providern und SD-WAN-Overlays.

### Client-VPNs (Fernzugriff)

Ein **Client-to-Site-VPN** verbindet ein einzelnes Endgerät mit dem Netzwerk. Optionen sind IPsec-Clients, **SSL/TLS-VPNs** (häufig auf TCP 443, was die meisten Firewalls passieren lassen) und **clientlose** VPNs, die Webanwendungen über ein Browserportal bereitstellen.

- **Full Tunnel**: Der gesamte Datenverkehr des Geräts läuft durch das VPN, sodass das Unternehmen ihn prüfen und filtern kann. Dies erhöht die Bandbreitenlast auf der Unternehmensleitung.
- **Split Tunnel**: Nur der Unternehmensverkehr läuft durch das VPN; Internetverkehr geht direkt ins Netz. Dies reduziert die Last, bietet aber weniger Transparenz und Kontrolle.

### Protokolle für die Fernverwaltung

| Methode | Port | Verwendung | Hinweise |
|---|---|---|---|
| SSH | TCP 22 | Verschlüsselte CLI zu Netzwerkgeräten und Servern | Ersetzt Telnet (TCP 23, Klartext) |
| RDP | TCP 3389 | Windows Remote Desktop | Niemals direkt ins Internet freigeben; VPN oder Gateway verwenden |
| VNC | TCP 5900 und höher | Remote Desktop auf vielen Plattformen | Verschlüsseln und einschränken |
| HTTPS GUI | TCP 443 | Weboberflächen für die Verwaltung | HTTP deaktivieren |
| APIs | Meist HTTPS | Automatisierung, Controller, Cloud | Tokens und Least Privilege einsetzen |
| Console | Seriell oder USB | Direkter Zugriff auf ein Gerät | Nötig für Ersteinrichtung und Wiederherstellung |

### Jump-Hosts und Bastion-Hosts

Ein **Jump-Host** (Bastion-Host) ist ein gehärtetes System, mit dem sich Administratoren zuerst per MFA und mit Protokollierung verbinden, bevor sie Verwaltungsschnittstellen erreichen. Er verringert die Anzahl der Systeme, die direkte Admin-Anmeldungen annehmen, und zeichnet Sitzungen auf.

### In-Band- versus Out-of-Band-Management

- **In-Band-Management** nutzt dasselbe Netzwerk, das auch den Benutzerdatenverkehr transportiert. Das ist einfach, aber bei einem Ausfall dieses Netzes verlieren Sie den Zugriff zur Fehlerbehebung.
- **Out-of-Band-Management (OOB)** nutzt einen getrennten Pfad: ein dediziertes Management-Netzwerk, **Konsolenserver**, die mit den seriellen Ports der Geräte verbunden sind, oder eine Mobilfunk- bzw. separate Internetleitung. Es funktioniert auch dann weiter, wenn das Produktivnetz ausgefallen ist.
- Ein eigenes **Management-VLAN** mit Zugriffslisten bildet einen Mittelweg: logisch getrennt, physisch gemeinsam genutzt.

### Wahl der richtigen Zugriffsmethode

Die passende Methode hängt davon ab, wer worauf und von wo aus zugreifen muss:

| Bedarf | Geeignete Lösung |
|---|---|
| Zweigstelle zum Hauptsitz, dauerhaft aktiv | Site-to-Site-IPsec-VPN oder SD-WAN |
| Mitarbeiter-Laptops zu internen Anwendungen | Client-VPN mit MFA oder Zero Trust Network Access pro Anwendung |
| Partner zu einer einzelnen Webanwendung | Clientloses Portal oder veröffentlichte Anwendung mit Föderation statt vollem Netzzugriff |
| Administrator zu Netzwerkgeräten | SSH oder HTTPS aus einem Management-Netz oder über einen Jump-Host mit TACACS+ und MFA |
| Administrator während eines Netzausfalls | Out-of-Band-Konsolenserver über eine separate Verbindung |
| Automatisierung und Orchestrierung | APIs über HTTPS mit auf die Aufgabe begrenzten Tokens |

**Zero Trust Network Access (ZTNA)** ist eine neuere Alternative zu Client-VPNs: Statt das Gerät ins Netzwerk einzubinden, verbindet ein Broker den Benutzer nach Prüfung von Identität und Gerätezustand jeweils mit genau einer Anwendung. Unabhängig von der Methode sollten Sie stets das Prinzip der geringsten Rechte anwenden, Sitzungen protokollieren und Zugriffsrechte regelmäßig überprüfen, da Fernzugriffe zu den ersten Zielen von Angreifern gehören.

## So funktioniert es in der Praxis

Das neue Konzept des Unternehmens:

1. **Werke**: IPsec-Site-to-Site-Tunnel von jeder Werks-Firewall zur Firewall im Hauptsitz, IKEv2 mit Zertifikaten und AES-GCM-Verschlüsselung. Nur die benötigten Subnetze sind in der Tunnel-Richtlinie enthalten.
2. **Außendienst**: Ein SSL-VPN-Client mit MFA und Full Tunnel, damit die Webfilterung auch im Hotel-WLAN greift. Der offen stehende RDP-Port wird geschlossen; Mitarbeiter nutzen Remote Desktop ausschließlich innerhalb des VPN.
3. **Administratoren**: Telnet wird auf jedem Gerät deaktiviert, SSH ist nur aus dem Management-Subnetz erlaubt:

```
ip domain-name corp.example
crypto key generate rsa modulus 3072
ip ssh version 2
line vty 0 15
 transport input ssh
 access-class MGMT-ONLY in
 login local
ip access-list standard MGMT-ONLY
 permit 10.99.0.0 0.0.0.255
```

4. **Jump-Host**: Administratoren verbinden sich mit MFA auf einen gehärteten Jump-Host; Sitzungsprotokolle gehen an das SIEM.
5. **Out-of-Band**: Ein Konsolenserver im Rack jedes Standorts ist mit den Konsolenports von Core-Switch, Firewall und Router verkabelt und über einen Mobilfunkrouter mit eigenem VPN erreichbar. Fällt der Core-Switch erneut aus, erreichen die Administratoren weiterhin die Konsole jedes Geräts.

## Häufige Fehler

- **Verwaltung per Telnet und HTTP.** Zugangsdaten werden im Klartext übertragen. Verwenden Sie SSH und HTTPS.
- **RDP offen im Internet.** Dies ist ein häufiges Einfallstor für Ransomware. Schützen Sie RDP durch ein VPN oder Gateway mit MFA.
- **Verwaltung ausschließlich In-Band.** Ein Ausfall sperrt Sie aus. Ergänzen Sie Out-of-Band-Zugriff für kritische Geräte.
- **Split Tunnel ohne zusätzliche Kontrollen.** Geräte surfen ohne Schutzmaßnahmen des Unternehmens im Internet. Setzen Sie Endpunktschutz ein oder wählen Sie Full Tunnel.
- **Gemeinsame Admin-Konten.** Es fehlt die Nachvollziehbarkeit. Nutzen Sie persönliche Konten mit zentraler Authentifizierung (RADIUS oder TACACS+).
- **IPsec-Tunnel mit abweichenden Einstellungen.** Nicht übereinstimmende Phase-1- oder Phase-2-Parameter verhindern den Tunnelaufbau. Dokumentieren und gleichen Sie die Parameter ab.

## Prüfungsschwerpunkt

- Site-to-Site- und Client-VPNs, Full- und Split-Tunnel sowie IPsec- und SSL/TLS-VPNs vergleichen.
- Verwaltungsmethoden auswählen: SSH, RDP, VNC, HTTPS GUI, APIs und Konsole.
- Jump-Hosts erklären und begründen, warum sie das Risiko senken.
- In-Band- von Out-of-Band-Management unterscheiden und wissen, wann welche Methode nötig ist.

## Zusammenfassung

- Site-to-Site-VPNs verbinden Netzwerke, Client-VPNs binden Endgeräte an; IPsec und TLS sind die gängigen Protokolle.
- Full-Tunnel bieten Kontrolle, Split-Tunnel sparen Bandbreite.
- Verwenden Sie SSH, HTTPS und APIs mit starker Authentifizierung; vermeiden Sie Telnet und freigegebenes RDP.
- Jump-Hosts zentralisieren und protokollieren administrativen Zugriff.
- Out-of-Band-Management erhält den Gerätezugriff auch bei Netzausfällen.
