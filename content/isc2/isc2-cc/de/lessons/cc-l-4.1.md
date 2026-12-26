---
id: cc-l-4.1
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-4.1
lang: de
title: 'Netzwerkgrundlagen für die Sicherheit: Modelle, Adressierung, Ports und Protokolle'
summary: 'Das Netzwerkwissen, das Sicherheitsfachkräfte brauchen: das OSI- und TCP/IP-Modell, IPv4- und IPv6-Adressierung, häufige Ports und ihre sicheren Alternativen sowie WLAN-Sicherheit, zusammen mit der Rolle von Firewalls und VPNs.'
sources:
- url: https://csrc.nist.gov/glossary/term/firewall
  title: Firewall (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - firewall
- url: https://csrc.nist.gov/glossary/term/virtual_private_network
  title: Virtual private network (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - virtual private network
---

:::brief Firewall-Ticket verwechselt verschlüsselte und unverschlüsselte Ports
Ein neuer SOC-Analyst bei einem regionalen Online-Händler erhält eine Warnmeldung: „Ausgehendes TCP 23 von 10.20.4.17 an 203.0.113.50.“ Die erfahrene Analystin stellt drei Fragen: Welches Protokoll nutzt diesen Port, ist diese Adresse intern oder extern, und auf welcher Schicht würde eine Firewall den Verkehr blockieren? Der neue Analyst kennt Sicherheitskonzepte gut, Netzwerktechnik aber nur oberflächlich. Die erfahrene Analystin nimmt sich einen Nachmittag Zeit, um die Netzwerkgrundlagen zu erklären, auf denen jede Sicherheitsrolle aufbaut.
:::

## Netzwerkmodelle, Adressierung, Ports und Protokolle verbinden

### Warum Netzwerkwissen für die Sicherheit wichtig ist

Die meisten Angriffe laufen über Netzwerke. Um Warnmeldungen zu lesen, Firewall-Regeln zu schreiben oder einen Vorfall zu verstehen, müssen Sie wissen, wie Daten übertragen werden: Adressen, Ports, Protokolle und die Schichten, zu denen sie gehören.

### Das OSI-Modell

Das **OSI-Modell** beschreibt Netzwerke in sieben Schichten, von physischen Signalen bis zu Anwendungen:

1. **Bitübertragungsschicht (Physical)**: Kabel, Funksignale, Steckverbinder.
2. **Sicherungsschicht (Data Link)**: Frames im lokalen Netzwerk, MAC-Adressen, Switches, VLANs.
3. **Vermittlungsschicht (Network)**: IP-Adressen und Routing zwischen Netzwerken, Router.
4. **Transportschicht (Transport)**: Ende-zu-Ende-Übertragung mit TCP oder UDP, Portnummern.
5. **Sitzungsschicht (Session)**: Aufbau und Verwaltung von Sitzungen zwischen Anwendungen.
6. **Darstellungsschicht (Presentation)**: Datenformate, Kodierung, Verschlüsselung und Komprimierung.
7. **Anwendungsschicht (Application)**: Protokolle, mit denen Benutzer und Anwendungen arbeiten, wie HTTP, DNS und SMTP.

Eine englische Merkhilfe von Schicht 1 aufwärts lautet: „Please Do Not Throw Sausage Pizza Away“.

### Das TCP/IP-Modell

Das **TCP/IP-Modell** ist das praktische Modell des Internets mit vier Schichten: **Netzzugang** (Link), **Internet** (IP), **Transport** (TCP/UDP) und **Anwendung**. Es entspricht grob den OSI-Schichten 1 bis 2, 3, 4 und 5 bis 7.

### TCP und UDP

- **TCP** ist verbindungsorientiert und zuverlässig. Es baut eine Verbindung über einen **Drei-Wege-Handshake (Three-Way Handshake)** auf (SYN, SYN-ACK, ACK), nummeriert Daten, bestätigt den Empfang und sendet verlorene Pakete erneut. Genutzt für Web, E-Mail und Dateiübertragung.
- **UDP** ist verbindungslos und schnell, ohne Zustellgarantie. Genutzt für DNS-Abfragen, Streaming, Sprache und viele Spiele.

### IP-Adressierung

- **IPv4**-Adressen sind 32 Bit lang und werden als vier Zahlen geschrieben, etwa 192.168.1.10. Es gibt rund 4,3 Milliarden Adressen, zu wenige für jedes Gerät.
- **Private Bereiche** (RFC 1918) werden innerhalb von Organisationen genutzt und im Internet nicht geroutet: **10.0.0.0/8**, **172.16.0.0/12** und **192.168.0.0/16**. **Network Address Translation (NAT)** übersetzt private Adressen am Netzwerkrand in öffentliche.
- **IPv6**-Adressen sind 128 Bit lang und werden in hexadezimalen Gruppen wie 2001:db8::1 geschrieben, was einen gewaltigen Adressraum schafft. Sicherheitswerkzeuge müssen auch IPv6 abdecken, sonst nutzen Angreifer es als blinden Fleck.
- **Subnetze** unterteilen Netzwerke in kleinere Segmente, was sowohl dem Routing als auch der Sicherheit dient.

In der Warnmeldung ist 10.20.4.17 eine interne private Adresse; 203.0.113.50 ist extern.

### Häufige Ports und sichere Alternativen

Ports kennzeichnen Dienste auf der Transportschicht. Well-known Ports liegen zwischen 0 und 1023.

```text
Unsicher / Klartext              Sichere Alternative
FTP      20/21                   SFTP 22 (über SSH) oder FTPS 990
Telnet   23                      SSH 22
HTTP     80                      HTTPS 443
SMTP     25 (Server zu Server)   SMTP mit STARTTLS 587 (Einlieferung)
POP3     110                     POP3S 995
IMAP     143                     IMAPS 993
SNMP v1/v2c 161                  SNMPv3
LDAP     389                     LDAPS 636
DNS      53                      DNS over TLS 853 / DNS over HTTPS 443
RDP      3389                    RDP hinter VPN oder Gateway, mit MFA
```

Telnet auf Port 23 überträgt alles im Klartext, einschließlich Passwörtern. Ausgehendes Telnet von einer Arbeitsstation ist verdächtig und muss untersucht werden.

### Firewalls

Eine **Firewall** setzt Regeln durch, welcher Datenverkehr zwischen Netzwerken passieren darf. Arten:

- **Paketfilter (Packet-Filtering)**: erlaubt oder blockiert nach IP-Adresse, Port und Protokoll (Schichten 3 und 4). Schnell, aber einfach.
- **Stateful Firewall**: verfolgt Verbindungen, sodass Rückverkehr zu einer erlaubten Verbindung automatisch zugelassen wird.
- **Application-Level / Next-Generation Firewall (NGFW)**: prüft Anwendungsdaten (Schicht 7), erkennt Anwendungen und Benutzer und enthält oft Intrusion Prevention.
- **Web Application Firewall (WAF)**: schützt Webanwendungen vor Angriffen wie SQL-Injection.

Bewährte Praxis ist **Deny by Default**: zunächst alles blockieren und dann nur das Nötige erlauben.

### VPNs

Ein **Virtual Private Network (VPN)** baut einen verschlüsselten Tunnel über ein nicht vertrauenswürdiges Netz wie das Internet auf. Häufige Einsatzarten sind **Remote Access** (Laptop ins Büro) und **Site-to-Site**-Verbindungen zwischen Standorten. Gängige Technologien sind **IPsec** und **TLS-basierte** VPNs.

### WLAN-Sicherheit

- **WPA3** ist der aktuelle Standard und sollte bevorzugt werden; **WPA2** mit AES ist akzeptabel, wo WPA3 nicht verfügbar ist.
- **WEP** und das ursprüngliche **WPA** sind gebrochen und dürfen nicht mehr verwendet werden.
- Der **Enterprise-Modus** nutzt 802.1X mit individuellen Zugangsdaten pro Benutzer, was deutlich besser ist als ein gemeinsames Passwort.
- Trennen Sie das **Gäste-WLAN** von internen Netzwerken.

### Namensauflösung und Zeitsynchronisation

Zwei Hilfsprotokolle sind für die Sicherheit besonders wichtig. **DNS** (Port 53) übersetzt Namen in Adressen, weshalb Angreifer es für Phishing-Domains und Datenabfluss missbrauchen. **NTP** (Port 123) hält Systemuhren synchron, was nötig ist, um Protokolle bei einer Untersuchung zeitlich korrekt zuzuordnen.

## Dienstports und Protokolle bei der Fehlersuche prüfen

Die erfahrene Analystin geht die Warnmeldung Schritt für Schritt durch:

```text
Meldung: ausgehendes TCP 23 von 10.20.4.17 -> 203.0.113.50
Schicht 3: 10.20.4.17 ist privat (10.0.0.0/8), interne Arbeitsstation
           203.0.113.50 steht im Beispiel für das externe Ziel
Schicht 4: TCP-Port 23 = Telnet, unverschlüsselte Fernanmeldung
Bewertung: Arbeitsstationen sollten niemals Telnet ins Internet nutzen;
           mögliche Schadsoftware oder Fehlgebrauch
Maßnahmen:
  1. Firewall-Protokolle prüfen: wurde der Verkehr erlaubt? (Stateful-Regelsatz)
  2. 10.20.4.17 isolieren, falls ungeklärt; Endpunktteam hinzuziehen
  3. Regeländerung: ausgehendes 23 standardmäßig verbieten; SSH 22 nur
     vom Admin-Jump-Host erlauben
```

### Was die Prüfung der Firewall-Regeln ergibt

Die ausgehenden Regeln erlauben aus historischen Gründen auf mehreren Ports „Any to Any“. Das Team ersetzt sie durch Deny-by-Default-Regeln für ausgehenden Verkehr und eine kurze Liste erlaubter Dienste: Web (80 und 443) über den Proxy, DNS nur zu internen Resolvern und E-Mail nur vom Mailserver.

### Verwaltungsverkehr verschlüsseln

Die Prüfung entdeckt außerdem Switches, die noch über Telnet und SNMPv2c verwaltet werden. Diese werden innerhalb eines Monats auf SSH und SNMPv3 umgestellt.

:::predict Ein Administrator erlaubt TCP 80 statt TCP 443 für ein TLS-Portal. Was passiert mit HTTPS-Clients?
HTTPS-Verkehr über TCP 443 bleibt blockiert, solange die Regel nicht zum verschlüsselten Port und Protokoll passt.
:::

:::warning Keine breiten Portbereiche für eine einzelne Anwendung öffnen
- **OSI-Schichten verwechseln**: IP gehört zu Schicht 3, TCP/UDP und Ports zu Schicht 4.
- **Private Adressen für sicher halten.** Sie werden lediglich im Internet nicht geroutet.
- **IPv6 vergessen** in Firewall-Regeln und Überwachung.
- **Klartextprotokolle erlauben**, wie Telnet, FTP und HTTP, wenn sensible Daten übertragen werden.
- **Ein VPN als vollständigen Schutz ansehen.** Es verschlüsselt nur den Tunnel; die Endpunkte müssen weiterhin abgesichert werden.
:::

:::exam-lens Typische Ports und Protokolle sicher einordnen
- Die OSI-Schichten benennen und gängige Geräte sowie Protokolle richtig zuordnen.
- TCP und UDP vergleichen und den Drei-Wege-Handshake beschreiben.
- Private IPv4-Bereiche und Grundlagen von IPv6 erkennen.
- Gängige Ports den passenden Protokollen zuordnen und sichere Alternativen wählen.
- Firewall-Arten, VPNs und WLAN-Sicherheitsstandards beschreiben.

Wichtige Erkenntnisse:

- Das OSI-Modell hat sieben Schichten, das TCP/IP-Modell vier.
- TCP ist zuverlässig und verbindungsorientiert; UDP ist schnell und verbindungslos.
- 10/8, 172.16/12 und 192.168/16 sind private IPv4-Bereiche.
- Bevorzugen Sie SSH, HTTPS, SFTP, LDAPS und SNMPv3 statt Klartextprotokollen.
- Firewalls setzen Regeln durch, VPNs verschlüsseln Tunnel und WPA3 sichert WLANs.
:::
