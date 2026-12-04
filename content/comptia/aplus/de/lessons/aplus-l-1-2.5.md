---
id: aplus-l-1-2.5
exam: aplus
lang: de
title: "Einrichten eines SOHO-Netzwerks: Router, WLAN, Adressierung und sichere Standardeinstellungen"
summary: "Der schrittweise Aufbau eines Small-Office- oder Home-Office-Netzwerks: Übergabepunkt des Internetanbieters, Router- und Firewall-Einstellungen, WLAN mit WPA3, DHCP-Bereich und Reservierungen, Portweiterleitung und die Abschlussprüfungen vor dem Verlassen des Standorts."
---

## Szenario

Ein zweiköpfiges Architekturbüro eröffnet in einem umgebauten Ladenlokal. Vorhanden sind ein Glasfaseranschluss, zwei Desktop-PCs, zwei Laptops, ein Großformatdrucker, ein NAS für Projektdateien und ein Smart-TV für Kundenpräsentationen. Gewünscht sind außerdem ein Gäste-WLAN für Besucher und Fernzugriff auf das NAS von zu Hause. Sie haben einen Nachmittag Zeit für die komplette Einrichtung, und die Inhaberin wünscht sich „etwas Sicheres, das einfach funktioniert“. Diese Lektion führt Sie durch diese Installation.

## Was Sie wissen müssen

### Die Bestandteile eines SOHO-Netzwerks

Ein Small-Office- oder Home-Office-Netzwerk (SOHO) besteht meist aus:

- Einem **Übergabepunkt des Internetanbieters**: ein ONT für Glasfaser, ein Kabelmodem oder ein DSL-Modem.
- Einem **SOHO-Router**: kombiniert Router, NAT, Firewall, DHCP-Server, DNS-Weiterleitung, einen kleinen Switch und einen WLAN-Access-Point.
- Optional einem separaten **Switch** für mehr kabelgebundene Ports sowie **Access Points oder Mesh-Knoten** für größere Räume.
- **Endgeräten**: PCs, Laptops, Druckern, NAS, Telefonen und IoT-Geräten.

### Adressierung und NAT

Innerhalb des Büros verwenden Geräte **private IPv4-Adressen** aus den Bereichen nach RFC 1918: 10.0.0.0/8, 172.16.0.0/12 und 192.168.0.0/16. Die WAN-Seite des Routers erhält vom Internetanbieter eine öffentliche Adresse. **Network Address Translation (NAT)**, genauer Port Address Translation, ermöglicht es allen internen Geräten, diese eine öffentliche Adresse gemeinsam zu nutzen, indem Verbindungen anhand von Ports verfolgt werden. IPv6 kann ebenfalls aktiv sein; die meisten SOHO-Router vergeben globale IPv6-Adressen an Clients und filtern eingehenden Verkehr über die Firewall.

Der **DHCP-Server** des Routers vergibt Adressen aus einem **Adressbereich (Scope)**, zum Beispiel 192.168.10.100 bis 192.168.10.199, samt Gateway 192.168.10.1 und DNS-Servern. Geräte, die andere zuverlässig finden müssen, etwa Drucker und NAS, erhalten **DHCP-Reservierungen** (jedes Mal dieselbe Adresse, gebunden an die MAC-Adresse) oder eine **statische Adresse** außerhalb des DHCP-Bereichs.

### WLAN-Einrichtung

- **SSID**: der Netzwerkname. Wählen Sie einen neutralen Namen, der weder das Unternehmen noch das Routermodell verrät.
- **Sicherheit**: **WPA3-Personal** (SAE), sofern alle Geräte es unterstützen, oder **WPA2/WPA3-Übergangsmodus**. Niemals WEP oder offene Netze. Nutzen Sie eine lange Passphrase.
- **Gästenetzwerk**: eine eigene SSID mit **Client-Isolation**, nur Internetzugang, kein Zugriff auf das Büro-LAN.
- **Bänder**: 2,4 und 5 GHz (und 6 GHz, falls verfügbar) aktivieren; Band Steering verschiebt fähige Clients auf 5 GHz.
- **WPS**: abschalten. Das PIN-Verfahren weist bekannte Schwachstellen auf.

### Sicherheitsbasis für den Router

| Einstellung | Sichere Wahl | Begründung |
|---|---|---|
| Admin-Passwort | Lang, eindeutig, im Passwortmanager gespeichert | Standardpasswörter sind öffentlich bekannt |
| Firmware | Sofort aktualisieren, automatische Updates aktivieren falls verfügbar | Behebt bekannte Schwachstellen |
| Fernverwaltung über WAN | Aus | Macht die Administrationsoberfläche im Internet erreichbar |
| UPnP | Aus, sofern eine Anwendung es nicht zwingend benötigt | Erlaubt Geräten, Ports ohne Prüfung zu öffnen |
| WPS | Aus | Anfällig für PIN-Angriffe |
| WLAN-Sicherheit | WPA3 oder WPA2/WPA3 gemischt, AES | Starke Verschlüsselung |
| Gästenetzwerk | Eigene SSID, isoliert | Hält Besucher vom LAN fern |

### Eingehender Zugriff: Portweiterleitung, DMZ und VPN

**Portweiterleitung (Port Forwarding)** leitet Verkehr, der auf einem öffentlichen Port eintrifft, an ein internes Gerät weiter, zum Beispiel TCP 443 an das NAS. Das funktioniert, setzt dieses Gerät jedoch dem gesamten Internet aus. Eine **DMZ-Host**-Einstellung leitet alle Ports an ein Gerät weiter, was riskant und nur selten angebracht ist. Die sicherere Lösung für den Fernzugriff ist ein **VPN** (in vielen Routern und NAS-Geräten integriert) oder der sichere Relay-Dienst des Herstellers mit Multi-Faktor-Authentifizierung.

### Inhaltsfilterung und Kindersicherung

Viele SOHO-Router bieten DNS-basierte Inhaltsfilterung, Zeitpläne und gerätebezogene Sperren. In einem kleinen Unternehmen helfen diese Funktionen, bekannte schädliche Domains zu blockieren. Ein filternder DNS-Dienst lässt sich auch als Upstream-DNS des Routers eintragen.

### Mesh und kabelgebundener Backhaul

In langen oder mehrstöckigen Räumen deckt ein einzelner Router selten alles ab. **Mesh-WLAN-Systeme** nutzen mehrere Knoten mit derselben SSID und reichen Datenverkehr untereinander weiter. Verbinden Sie die Knoten möglichst per Ethernet (kabelgebundener Backhaul), da drahtloser Backhaul Sendezeit belegt und den Durchsatz bei jedem Hop halbiert.

## So funktioniert es in der Praxis

Die Einrichtung am Nachmittag:

```text
1. ONT verbinden -> Router-WAN-Port; Internetverbindung auf einem Laptop bestätigen
2. Am Router anmelden (http://192.168.1.1 oder Hersteller-App), Admin-Passwort ändern
3. Firmware aktualisieren; neu starten
4. LAN: Router-IP 192.168.10.1/24 festlegen, DHCP-Bereich .100 bis .199
5. Reservierungen: NAS 192.168.10.10, Drucker 192.168.10.11
6. WLAN: SSID "Studio-Office", WPA3/WPA2 gemischt, starke Passphrase
7. Gäste: SSID "Studio-Guest", Isolation ein, Zeitplan 08:00 bis 20:00
8. WPS, UPnP und Fernverwaltung abschalten
9. Router-VPN aktivieren (oder NAS-Hersteller-VPN); keine Portweiterleitung auf das NAS
10. Smart-TV ins Gäste- oder ein separates IoT-Netzwerk legen
11. Router-Konfiguration auf dem NAS und einem USB-Stick sichern
```

Danach von jedem Gerät aus testen:

```text
C:\> ipconfig
   IPv4 Address. . . . . . . . . . . : 192.168.10.104
   Default Gateway . . . . . . . . . : 192.168.10.1
C:\> ping 192.168.10.10
Reply from 192.168.10.10: bytes=32 time<1ms TTL=64
C:\> nslookup example.com
```

Verbinden Sie ein Smartphone mit der Gäste-SSID und bestätigen Sie, dass es 192.168.10.10 nicht erreichen kann. Testen Sie das VPN über einen mobilen Hotspot, um die Arbeit von zu Hause aus zu simulieren.

### Übergabe

Hinterlassen Sie ein einseitiges Dokument: Kundennummer und Supportnummer des Internetanbieters, Routermodell und Admin-URL, Speicherort des Admin-Passworts, SSIDs, IP-Plan, Reservierungen sowie die richtige Reihenfolge zum Neustarten der Geräte (zuerst ONT, dann Router, dann Switch). Schreiben Sie keine Passwörter direkt auf dieses Dokument.

## Häufige Fehler

- **Standard-Admin-Zugangsdaten belassen.** Angreifer probieren diese zuerst aus.
- **Ports auf ein NAS weiterleiten.** NAS-Geräte sind häufige Ziele für Ransomware; nutzen Sie ein VPN.
- **Statische Adressen mit dem DHCP-Bereich überschneiden lassen.** Verursacht IP-Konflikte. Legen Sie statische Adressen außerhalb des Bereichs an oder nutzen Sie Reservierungen.
- **IoT-Geräte ins Hauptnetzwerk hängen.** Verwenden Sie eine Gäste- oder IoT-SSID.
- **Die Router-Konfiguration nicht sichern.** Ein Zurücksetzen auf Werkseinstellungen bedeutet sonst, alles aus dem Gedächtnis neu aufzubauen.
- **Doppeltes NAT.** Wenn das Gerät des Internetanbieters ebenfalls routet, schalten Sie es in den Bridge-Modus, da sonst VPNs und Spiele gestört sein können.

## Prüfungsschwerpunkt

- Konfigurieren Sie einen SOHO-Router: WAN, LAN-Adressierung, DHCP-Bereich, Reservierungen, statische Adressen.
- Sichern Sie WLAN mit WPA3 oder WPA2 ab und deaktivieren Sie WPS, UPnP und Fernverwaltung.
- Wählen Sie für eingehenden Zugriff zwischen Portweiterleitung, DMZ und VPN.
- Richten Sie ein Gästenetzwerk und eine Inhaltsfilterung ein.
- Erkennen Sie Symptome von doppeltem NAT und IP-Konflikten.

## Zusammenfassung

- SOHO-Router vereinen Routing, NAT, Firewall, DHCP und WLAN.
- Nutzen Sie intern private Bereiche nach RFC 1918 und NAT zur öffentlichen Adresse.
- Sichern Sie den Router zuerst ab: Passwort, Firmware, WPS, UPnP, Fernverwaltung.
- Bevorzugen Sie für den Fernzugriff ein VPN statt Portweiterleitung.
- Isolieren Sie Gäste und IoT-Geräte und dokumentieren Sie das Konzept für die Eigentümer.
