---
id: netp-l-4.2
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-4.2]
lang: de
title: "Netzwerkangriffe und ihre Auswirkungen"
summary: "Welche Angriffe ein Netzwerkadministrator erkennen muss: DoS und DDoS, On-Path-Angriffe, ARP- und DNS-Poisoning, VLAN-Hopping, MAC-Flooding, Rogue-DHCP und Rogue-APs, Evil Twins, Phishing und weiteres Social Engineering sowie Malware."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/denial_of_service
    title: "Denial of service (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["denial"]
  - url: https://csrc.nist.gov/glossary/term/man_in_the_middle_attack
    title: "Man-in-the-middle attack (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["attack"]
  - url: https://csrc.nist.gov/glossary/term/spoofing
    title: "Spoofing (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["spoofing"]
  - url: https://csrc.nist.gov/glossary/term/social_engineering
    title: "Social engineering (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["social engineering"]
  - url: https://www.rfc-editor.org/rfc/rfc826
    title: "RFC 826, An Ethernet Address Resolution Protocol"
    checked: 2026-11-24
    expect: ["address resolution protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief ARP-Spoofing fängt Datenverkehr im ungeschützten Gastbereich ab
Am selben Dienstag gehen beim Netzwerkteam einer Universität drei Tickets ein. Die Bibliothek meldet, dass Studierende im WLAN beim Aufruf des Studierendenportals Zertifikatswarnungen sehen. Das Finanzbüro berichtet, der Switch in ihrem Gebäudeflügel sei langsam geworden und jemand habe Datenverkehr von Finanz-PCs auf dem Laptop eines Studierenden beobachtet. Zudem ist die öffentliche Website nicht mehr erreichbar, weil sie mehrere Gigabit pro Sekunde an Datenmüll empfängt. Jedes Ticket beschreibt einen anderen Angriff. Diese Lektion behandelt die Netzwerkangriffe, die Sie erkennen müssen, was sie bewirken und wie sie gestoppt werden.
:::

## DDoS, ARP-/DNS-Poisoning, VLAN-Hopping und Phishing erkennen

### Verfügbarkeitsangriffe

- **Denial of Service (DoS)**: Eine einzelne Quelle überlastet einen Dienst mit Datenverkehr oder Anfragen oder nutzt eine Schwachstelle aus, um ihn zum Absturz zu bringen.
- **Distributed Denial of Service (DDoS)**: Viele Quellen (häufig ein **Botnet** aus kompromittierten Geräten) greifen gleichzeitig an. Typen sind volumetrische Fluten (UDP, ICMP), Protokollangriffe (SYN-Floods, die Verbindungstabellen erschöpfen) und Fluten auf Anwendungsebene (viele HTTP-Anfragen). **Amplification- und Reflection-Angriffe** senden kleine Anfragen mit gefälschter Quelladresse an Dienste wie offene DNS-Resolver oder NTP-Server, die daraufhin große Antworten an das Opfer schicken.
- Abwehrmaßnahmen: DDoS-Schutz und Traffic-Scrubbing durch den Provider oder die Cloud, Rate-Limiting, SYN-Cookies sowie der Verzicht auf eigene offene Resolver oder Reflektoren.

### On-Path-Angriffe (Man-in-the-Middle)

Der Angreifer positioniert sich zwischen zwei Kommunikationspartnern, um Datenverkehr mitzulesen oder zu verändern.

- **ARP-Spoofing oder ARP-Poisoning**: ARP besitzt keine Authentifizierung; daher sendet ein Angreifer gefälschte ARP-Antworten, die die IP-Adresse des Gateways der MAC-Adresse des Angreifers zuordnen. Der Datenverkehr fließt dann über den Angreifer. Abwehr: **Dynamic ARP Inspection** auf Switches in Verbindung mit Daten aus dem DHCP-Snooping.
- **DNS-Poisoning oder DNS-Spoofing**: Der Angreifer bringt falsche Einträge in den Cache eines Resolvers ein oder beantwortet Anfragen schneller als der echte Server und leitet Benutzer auf gefälschte Seiten um. Abwehr: DNSSEC-Validierung, sichere Resolver, verschlüsseltes DNS.
- **Rogue-DHCP-Server**: Vergibt die Adresse des Angreifers als Gateway oder DNS-Server. Abwehr: **DHCP-Snooping**, das DHCP-Offers nur an Uplink-Ports akzeptiert.
- **Evil Twin**: Ein gefälschter Access Point mit derselben SSID wie ein legitimer AP. Clients verbinden sich und ihr Datenverkehr läuft über den Angreifer. Abwehr: 802.1X mit Prüfung des Serverzertifikats, Wireless Intrusion Prevention sowie Schulung der Benutzer, Zertifikatswarnungen ernst zu nehmen.
- **Rogue Access Point**: Ein unautorisierter AP, der an das kabelgebundene Netz angeschlossen wird und eine offene Hintertür schafft. Abwehr: Funk-Scans und 802.1X auf Switch-Ports.

### Switch-Angriffe

- **MAC-Flooding**: Der Angreifer sendet Frames mit vielen gefälschten Quell-MAC-Adressen, um die MAC-Tabelle zu füllen. Manche Switches fluten daraufhin den gesamten Verkehr wie ein Hub, sodass der Angreifer Frames anderer Benutzer sieht. Abwehr: **Port Security** zur Begrenzung der MAC-Adressen pro Port.
- **VLAN-Hopping**: Durch **Switch Spoofing** (Aushandeln eines Trunks mit einem Switch-Port im Auto-Trunk-Modus) oder **Double Tagging** (Ausnutzen des Native VLAN) sendet der Angreifer Datenverkehr in VLANs, die er nicht erreichen dürfte. Abwehr: Auto-Trunking auf Access-Ports deaktivieren, Access-Ports explizit festlegen, ein ungenutztes Native VLAN verwenden und es taggen.

### Angriffe auf Zugangsdaten und Social Engineering

- **Phishing** (E-Mail), **Smishing** (SMS), **Vishing** (Sprachanruf), **Spear-Phishing** (gezielt), **Whaling** (Führungskräfte).
- **Tailgating** und **Piggybacking**: Einer autorisierten Person durch eine gesicherte Tür folgen.
- **Shoulder Surfing** (Über-die-Schulter-Schauen) und **Dumpster Diving** (Durchsuchen von Abfall).
- **Passwortangriffe**: Brute Force, Wörterbuchangriffe, Password Spraying (ein häufiges Passwort gegen viele Konten), Credential Stuffing (Wiederverwendung geleakter Passwörter).

### Malware

Viren, Würmer (verbreiten sich selbstständig über das Netzwerk), Trojaner, Ransomware, Spyware, Rootkits und Botnet-Agenten. Würmer und Ransomware nutzen das Netzwerk zur Ausbreitung, weshalb Segmentierung den Schaden begrenzt.

### Zuordnung von Angriffen zu Schutzmaßnahmen

| Angriff | Wichtigste Netzwerkabwehr |
|---|---|
| DDoS | DDoS-Schutzdienst, Rate-Limiting, vorgelagerte Filterung |
| ARP-Poisoning | Dynamic ARP Inspection |
| Rogue-DHCP | DHCP-Snooping |
| MAC-Flooding | Port Security |
| VLAN-Hopping | Statische Access-Ports, kein Auto-Trunking, ungenutztes getaggtes Native VLAN |
| Evil Twin, Rogue-AP | 802.1X mit Zertifikatsprüfung, Wireless IPS |
| DNS-Poisoning | DNSSEC-Validierung, sichere Resolver |
| Phishing | E-Mail-Filterung, MFA, Schulung |

### Spuren richtig lesen

Die meisten Angriffe hinterlassen Spuren in bereits vorhandenen Werkzeugen: Switch-Logs zu Port-Security-Verstößen und MAC-Sprüngen, Verwerfungszähler von DHCP-Snooping und ARP-Inspection, Rogue-AP-Berichte des Wireless Controllers, Firewall- und Flow-Logs für Fluten sowie DNS-Logs für ungewöhnliche Anfragen.

## Jeden Angriffsvektor seiner OSI-Schicht und Auswirkung zuordnen

Das Universitätsteam bearbeitet die drei Tickets:

1. **Zertifikatswarnungen in der Bibliothek**: Ein WLAN-Scan entdeckt einen zweiten AP im Lesesaal, der die Studierenden-SSID mit hoher Sendeleistung ausstrahlt und an einen Laptop angeschlossen ist. Es handelt sich um einen **Evil Twin**. Das Team entfernt ihn, aktiviert Rogue-AP-Erkennung und Containment im Wireless Controller und erinnert Studierende daran, Zertifikatswarnungen niemals zu bestätigen.
2. **Switch im Finanzbüro**: Die Switch-Logs zeigen tausende neue MAC-Adressen auf einem Port innerhalb einer Minute. Dies ist **MAC-Flooding**, wodurch der Switch Finanzdatenverkehr an alle Ports geflutet hat. Das Team konfiguriert Port Security sowie DHCP-Snooping mit Dynamic ARP Inspection:

```
ip dhcp snooping
ip dhcp snooping vlan 10,20
ip arp inspection vlan 10,20
interface range GigabitEthernet1/0/1 - 46
 switchport mode access
 switchport port-security
 switchport port-security maximum 3
 switchport port-security violation restrict
interface GigabitEthernet1/0/48
 ip dhcp snooping trust
 ip arp inspection trust
```

3. **Website-DDoS**: Flow-Daten zeigen UDP-Verkehr von tausenden Quellen auf Port 123, einen **NTP-Amplification**-Angriff. Das Team aktiviert den DDoS-Scrubbing-Dienst des Providers und stellt die Website hinter ein CDN mit DDoS-Schutz.

Jeder Vorfall wird mit Angriffsname, Belegen und hinzugefügter Schutzmaßnahme dokumentiert.

Kombinieren Sie DHCP Snooping, DAI und Port Security auf Access-Switches mit Edge-Flow-Monitoring.

:::predict Welche Switch-Funktion wehrt ARP-Spoofing mithilfe der DHCP-Snooping-Tabelle ab?
Dynamic ARP Inspection (DAI) verwirft gefälschte ARP-Pakete, die nicht zur vertrauenswürdigen Snooping-Bindung passen.
:::

:::warning DHCP Snooping auf Benutzer-Access-Switches nicht deaktiviert lassen
- **Zertifikatswarnungen ignorieren.** Sie sind oft das einzige sichtbare Anzeichen eines On-Path-Angriffs.
- **Access-Ports im dynamischen Trunk-Modus belassen.** Das ermöglicht Switch Spoofing. Konfigurieren Sie den Access-Modus explizit.
- **Kein DHCP-Snooping.** Jedes Gerät kann als DHCP-Server auftreten. Aktivieren Sie es und vertrauen Sie nur Uplinks.
- **Offene DNS-Resolver oder NTP-Server betreiben.** Sie werden zur Verstärkung von Angriffen auf andere missbraucht. Schränken Sie den Zugriff ein.
- **Phishing als reines Benutzerproblem abtun.** Ergänzen Sie Filterung und MFA, damit ein einzelner Klick nicht das Netzwerk kompromittiert.
- **Flache Netzwerke.** Würmer und Ransomware breiten sich überall aus. Segmentieren Sie das Netz.
:::

:::exam-lens Angriffssignaturen, Zielschichten und erste Gegenmaßnahmen erkennen
- DoS-, DDoS-, Amplification- und Reflection-Angriffe sowie deren Abwehr erkennen.
- On-Path-Angriffe identifizieren: ARP-Poisoning, DNS-Poisoning, Rogue-DHCP, Evil Twin, Rogue-AP.
- MAC-Flooding und VLAN-Hopping sowie die Switch-Funktionen zu deren Abwehr erklären.
- Social-Engineering- und Passwortangriffe sowie die Auswirkungen von Malware auf Netzwerke einordnen.

Wichtige Punkte:

- DDoS-Angriffe erschöpfen Bandbreite, Verbindungstabellen oder Anwendungen; nutzen Sie vorgelagerten Schutz.
- On-Path-Angriffe missbrauchen Vertrauen in ARP, DNS, DHCP und WLAN; Switch- und WLAN-Schutzfunktionen blockieren sie.
- MAC-Flooding und VLAN-Hopping zielen auf Switches; Port Security und strikte Port-Modi stoppen sie.
- Social Engineering und Passwortangriffe richten sich gegen Menschen; MFA und Schulungen senken das Risiko.
- Segmentierung begrenzt, wie weit sich Malware ausbreiten kann.
:::
