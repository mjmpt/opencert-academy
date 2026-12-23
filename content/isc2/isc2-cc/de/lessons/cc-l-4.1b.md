---
id: cc-l-4.1b
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-4.1
lang: de
title: 'Netzwerkbedrohungen und Abwehr: DDoS, Man-in-the-Middle, Malware, IDS und IPS'
summary: 'Die häufigsten Angriffe auf Netzwerke und angeschlossene Systeme (Denial of Service, Man-in-the-Middle, Spoofing, Malware und physische Angriffe) sowie die Abwehrmaßnahmen zu ihrer Erkennung oder Verhinderung: IDS, IPS, Antimalware, Filterung und Monitoring.'
sources:
- url: https://csrc.nist.gov/glossary/term/intrusion_detection_system
  title: Intrusion detection system (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - intrusion detection system
- url: https://csrc.nist.gov/glossary/term/firewall
  title: Firewall (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - firewall
---

:::brief IDS meldet Portscans und verdächtigen ausgehenden Verkehr
Am Black Friday wird die Website eines Online-Elektronikhändlers extrem langsam. Der Datenverkehr beträgt das 40-Fache des Normalwerts und stammt von Tausenden Adressen. In derselben Woche verbindet sich ein Vertriebsmitarbeiter im Hotel mit einem kostenlosen WLAN namens „Hotel_Guest_Free“ und stellt später fest, dass sein E-Mail-Passwort geändert wurde. Außerdem meldet das Endpunktwerkzeug auf einem Lager-PC eine Datei, die Netzlaufwerke verschlüsselt. Das Sicherheitsteam muss der Geschäftsleitung jeden Angriff erklären und darlegen, welche Abwehrmaßnahmen ihn verhindert oder erkannt hätten.
:::

## DDoS, MitM, Malware, IDS und IPS voneinander abgrenzen

### Denial of Service

Ein **Denial-of-Service-Angriff (DoS)** versucht, ein System unbenutzbar zu machen, indem er es überlastet oder eine Schwachstelle ausnutzt. Ein **Distributed-Denial-of-Service-Angriff (DDoS)** nutzt viele Quellen, oft ein **Botnet** aus infizierten Geräten, sodass einfaches Blockieren einzelner Adressen kaum hilft. Arten:

- **Volumetrisch**: überflutet die Netzwerkleitung mit Datenverkehr, etwa durch UDP-Floods oder Verstärkungsangriffe (Amplification), die offene DNS- oder NTP-Server missbrauchen.
- **Protokollbasiert**: erschöpft Ressourcen von Servern oder Firewalls, zum Beispiel eine **SYN-Flood**, die viele TCP-Handshakes beginnt, aber nie abschließt.
- **Anwendungsschicht**: sendet viele scheinbar legitime Anfragen, etwa wiederholte Suchanfragen in einem Online-Shop, um die Anwendung zu überlasten.

Abwehr: **DDoS-Schutzdienste** von Providern oder Cloud-Plattformen, die Verkehr aufnehmen und filtern, **Content Delivery Networks (CDNs)**, Ratenbegrenzung (Rate Limiting), SYN-Cookies, zusätzliche Kapazität sowie ein abgestimmter Reaktionsplan mit dem Internetanbieter.

### Man-in-the-Middle- und On-Path-Angriffe

Bei einem **Man-in-the-Middle-Angriff (MITM)** oder **On-Path-Angriff** schaltet sich der Angreifer unbemerkt zwischen zwei Parteien, um Verkehr mitzulesen oder zu verändern. Beispiele:

- **Evil-Twin-WLAN**: ein gefälschter Zugangspunkt mit vertrauenswürdig wirkendem Namen.
- **ARP-Spoofing** (oder Poisoning): In einem lokalen Netz beansprucht der Angreifer die IP-Adresse eines anderen Geräts, sodass der Verkehr über ihn läuft.
- **DNS-Spoofing**: Senden falscher DNS-Antworten, damit Benutzer auf einer gefälschten Website landen.
- **Session Hijacking**: Stehlen eines Sitzungstokens, um eine angemeldete Sitzung zu übernehmen.

Abwehr: Verschlüsselung mit Authentifizierung (**TLS/HTTPS**, VPNs), Zertifikatsprüfungen, HSTS auf Websites, **DNSSEC** wo verfügbar, Switch-Funktionen gegen ARP-Spoofing und Sensibilisierung der Benutzer für öffentliche WLANs.

### Spoofing und weitere Angriffe

- **IP-Spoofing**: Fälschen der Absenderadresse von Paketen, häufig bei DDoS eingesetzt.
- **MAC-Spoofing**: Ändern der Hardwareadresse eines Geräts, um einfache Netzwerkzugangskontrollen zu umgehen.
- **Replay-Angriff**: Mitschneiden gültigen Verkehrs, etwa einer Authentifizierungsnachricht, und erneutes Senden. Abwehr durch Zeitstempel, Nonces und Sitzungstoken.
- **Passwortangriffe** über das Netzwerk: Brute Force, Credential Stuffing mit geleakten Passwörtern sowie Password Spraying mit häufigen Passwörtern gegen viele Konten. Abwehr durch MFA, Kontosperren oder Drosselung sowie Überwachung.

### Malware

**Malware** ist Software, die Schaden anrichten soll. Typen:

- **Virus**: hängt sich an Dateien an und verbreitet sich, wenn diese ausgeführt werden.
- **Wurm (Worm)**: verbreitet sich selbstständig über Netzwerke ohne Zutun der Benutzer.
- **Trojaner**: gibt sich als nützliche Software aus, enthält aber schädliche Funktionen.
- **Ransomware**: verschlüsselt oder stiehlt Daten und fordert Lösegeld.
- **Spyware** und **Keylogger**: sammeln heimlich Informationen.
- **Rootkit**: verbirgt sich tief im System, um privilegierte Zugriffe aufrechtzuerhalten.
- **Botnet-Agent**: ermöglicht einem Angreifer die Fernsteuerung des Geräts als Teil einer Gruppe.
- **Dateilose Malware (Fileless Malware)**: läuft im Arbeitsspeicher mit Bordmitteln und hinterlässt kaum Dateien.

Abwehr: Antimalware und **Endpoint Detection and Response (EDR)**, zeitnahes Patchen, Least Privilege, Anwendungs-Allowlists, E-Mail- und Webfilterung, Netzwerksegmentierung sowie Offline-Backups gegen Ransomware.

### Intrusion Detection und Prevention

- Ein **Intrusion Detection System (IDS)** überwacht Netzwerkverkehr oder Host-Aktivitäten und **meldet** verdächtiges Verhalten. Es wirkt **erkennend (detektiv)** und betrachtet meist eine Kopie des Datenverkehrs.
- Ein **Intrusion Prevention System (IPS)** sitzt **inline** im Datenstrom und kann schädlichen Verkehr in Echtzeit **blockieren**. Es wirkt **vorbeugend (präventiv)**, allerdings kann ein Fehlalarm (False Positive) legitimen Verkehr sperren.
- **Netzwerkbasiert** (NIDS/NIPS) überwacht Netzwerkverkehr; **Host-basiert** (HIDS/HIPS) läuft auf einem einzelnen System.
- Erkennungsmethoden: **signaturbasiert** (bekannte Muster, wenige Fehlalarme, übersieht neue Angriffe) und **anomalie- oder verhaltensbasiert** (Abweichungen von einer Baseline, kann neue Angriffe finden, mehr Fehlalarme).

### Monitoring und Protokollierung

Firewalls, IDS/IPS, Server und Endpunkte erzeugen Protokolle. Ein **SIEM** sammelt und korreliert sie, sodass ein Muster über mehrere Systeme hinweg, etwa viele fehlgeschlagene Anmeldungen gefolgt von einer erfolgreichen Anmeldung aus einem neuen Land, zu einer einzigen Warnmeldung zusammengeführt wird.

### KI bei Netzwerkangriffen und Abwehr

Angreifer nutzen KI, um überzeugendes Phishing zu formulieren und Scans zu automatisieren. Verteidiger setzen maschinelles Lernen in der Anomalieerkennung und im EDR ein. KI-gestützte Erkennung erfordert dennoch Feinabstimmung und menschliche Prüfung.

### Seitenkanäle und physische Netzwerkangriffe

Manche Angriffe kommen ohne Malware aus. Ein Angreifer kann ein kleines Gerät an eine freie Netzwerkdose in einem Besprechungsraum anschließen oder einen unbefugten WLAN-Zugangspunkt (Rogue Access Point) installieren. Port Security, NAC und regelmäßige WLAN-Scans erkennen oder blockieren solche Angriffe.

```oca-lab
{
  "id": "cc-l-4-1b-firewall-policy",
  "type": "policy",
  "title": "Bewertung von Perimeter-Firewall-Regeln",
  "prompt": "Konfigurieren Sie die minimalen Regeln, damit externe Clients HTTPS (443) erreichen, während Telnet (23) und direkter Datenbankzugriff (5432) blockiert werden.",
  "trademark": "Browser-Simulation gemäß dem ISC2 Certified in Cybersecurity (CC) Exam Outline. ISC2 und Certified in Cybersecurity sind Marken von ISC2, Inc. OpenCert Academy steht in keiner Verbindung zu ISC2.",
  "rules": [
    {
      "id": "allow-https-web",
      "effect": "ALLOW",
      "subject": "internet_client",
      "action": "tcp:443",
      "resource": "dmz/web-gateway",
      "enabled": true
    },
    {
      "id": "allow-telnet-legacy",
      "effect": "ALLOW",
      "subject": "internet_client",
      "action": "tcp:23",
      "resource": "dmz/web-gateway",
      "enabled": true
    },
    {
      "id": "deny-telnet-edge",
      "effect": "DENY",
      "subject": "internet_client",
      "action": "tcp:23",
      "resource": "dmz/web-gateway",
      "enabled": false
    },
    {
      "id": "deny-direct-db",
      "effect": "DENY",
      "subject": "internet_client",
      "action": "tcp:5432",
      "resource": "internal/customer-db",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "Externer Client verbindet sich über TCP 443 mit dem Web-Gateway",
      "subject": "internet_client",
      "action": "tcp:443",
      "resource": "dmz/web-gateway",
      "expect": "ALLOW",
      "explain": "HTTPS-Verkehr zum DMZ-Web-Gateway ist ausdrücklich erlaubt."
    },
    {
      "label": "Externer Client versucht Telnet auf TCP 23",
      "subject": "internet_client",
      "action": "tcp:23",
      "resource": "dmz/web-gateway",
      "expect": "DENY",
      "explain": "Aktivieren Sie deny-telnet-edge oder deaktivieren Sie allow-telnet-legacy."
    },
    {
      "label": "Externer Client versucht direkten Datenbankzugriff auf TCP 5432",
      "subject": "internet_client",
      "action": "tcp:5432",
      "resource": "internal/customer-db",
      "expect": "DENY",
      "explain": "Direkter Internetzugriff auf interne Datenbanken muss gesperrt bleiben."
    }
  ]
}
```

## Erkennungs- und Blockierregeln am Netzwerkübergang abstimmen

Die Erklärung des Teams für die Geschäftsleitung:

```text
Black-Friday-Verlangsamung: DDoS auf Anwendungsschicht durch ein Botnet
  Hätte geholfen: Cloud-DDoS-Schutz + CDN, Ratenbegrenzung auf der Suche,
                  WAF-Regeln, vorab vereinbarter Plan mit dem ISP
Hotel-WLAN: Evil-Twin-MITM; Vertriebsmitarbeiter meldete sich auf gefälschter Webmail-Seite an
  Hätte geholfen: Always-on-VPN auf Laptops, MFA für E-Mail, Schulung
Lager-PC: Ransomware (Trojaner aus einem gefälschten Rechnungsanhang)
  Erkannt durch: EDR (Verschlüsselungsverhalten), eingedämmt durch Isolierung des PCs
  Hätte zusätzlich geholfen: Filterung von E-Mail-Anhängen, keine Admin-Rechte,
                             segmentierte Dateifreigaben, Offline-Backups
Monitoring: IDS am Internetrand, IPS-Modus nach Feinabstimmung; SIEM-Regeln
```

### Das IPS abstimmen

Das Netzwerkteam betreibt das neue System zunächst einen Monat lang im IDS-Modus. Es bereinigt Fehlalarme, etwa ein Backup-Werkzeug, das wie Datenabfluss aussieht. Erst danach schaltet es in den IPS-Modus um und blockiert bekannte Exploit-Signaturen inline.

### Den DDoS-Plan testen

Außerdem führt das Team einen geplanten Test mit dem DDoS-Schutzanbieter durch und bestätigt, dass der Verkehr innerhalb weniger Minuten zum Scrubbing-Dienst umgeleitet wird und der Shop erreichbar bleibt.

:::predict Was ist der wesentliche betriebliche Unterschied zwischen IDS und IPS?
Ein IDS überwacht passiv und warnt, während ein IPS inline arbeitet und schädlichen Verkehr aktiv blockieren kann.
:::

:::warning Passive Erkennung nicht mit aktiver Blockierung verwechseln
- **IDS und IPS verwechseln.** Ein IDS meldet, ein IPS blockiert inline.
- **Annehmen, eine Firewall allein stoppe DDoS.** Große Datenfluten sättigen die Leitung bereits vor der Firewall.
- **Jede Schadsoftware als Virus bezeichnen.** Kennen Sie Wurm, Trojaner, Ransomware und Rootkit.
- **Voraussetzen, HTTPS-Websites seien immer sicher.** Auch eine Phishing-Seite kann ein gültiges Zertifikat besitzen.
- **Sich nur auf Signaturen verlassen**, da diese neue Angriffe übersehen.
:::

:::exam-lens Passende Abwehr für jedes Netzwerkangriffsmuster wählen
- DoS- und DDoS-Angriffe sowie deren Abwehr beschreiben.
- MITM-Angriffe wie Evil Twin, ARP-Spoofing und DNS-Spoofing beschreiben.
- Malware-Arten anhand ihres Verhaltens unterscheiden.
- IDS und IPS, netzwerk- und hostbasierte Systeme sowie Signatur- und Anomalieerkennung voneinander abgrenzen.

Wichtige Erkenntnisse:

- DDoS nutzt viele Quellen, um die Verfügbarkeit zu überlasten; Cloud-Schutz und CDNs helfen.
- MITM-Angreifer schalten sich zwischen Parteien; Verschlüsselung und Authentifizierung schützen.
- Malware-Typen unterscheiden sich darin, wie sie sich verbreiten und wie sie wirken.
- IDS erkennt, IPS verhindert inline; Signatur- und Anomalieverfahren ergänzen sich.
- Ein SIEM korreliert Protokolle aus vielen Quellen zu aussagekräftigen Warnmeldungen.
:::
