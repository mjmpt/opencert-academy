---
id: aplus-l-1-5.7
exam: aplus
lang: de
title: "Fehlerbehebung in kabelgebundenen und drahtlosen Netzwerken"
summary: "So diagnostizieren Sie fehlende oder eingeschränkte Konnektivität, langsame Geschwindigkeiten, sporadische Verbindungsabbrüche, IP-Konflikte, Port Flapping, hohe Latenz und Probleme mit der WLAN-Abdeckung mithilfe eines schichtweisen Ansatzes und Standardtools."
---

## Szenario

In einem Callcenter gibt es drei Netzwerktickets. Eine Reihe von sechs PCs hat keinen Netzwerkzugang mehr, nachdem Reinigungskräfte über Nacht Schreibtische verschoben haben. Der Laptop einer Teamleitung meldet im WLAN „Kein Internet, gesichert“ und hat eine Adresse, die mit 169.254 beginnt. Außerdem beschweren sich Mitarbeitende auf der gesamten Fläche, dass Gespräche jeden Nachmittag abbrechen. Netzwerkprobleme fühlen sich für Benutzende oft gleich an („das Internet geht nicht“), daher benötigen Sie ein strukturiertes Vorgehen, um Verkabelungs-, Adressierungs-, WLAN- und Kapazitätsprobleme voneinander zu trennen.

## Was Sie wissen müssen

### Schichtweise vorgehen

Beginnen Sie auf der physischen Schicht und arbeiten Sie sich nach oben vor:

1. **Physische Schicht**: Link-LEDs, Kabel, Switch-Ports, WLAN-Signal.
2. **Adressierung**: IP-Adresse, Subnetzmaske, Standardgateway, DNS (`ipconfig /all`).
3. **Lokale Erreichbarkeit**: Standardgateway anpingen.
4. **Externe Erreichbarkeit**: eine externe IP-Adresse anpingen.
5. **Namensauflösung**: einen Namen mit `nslookup` auflösen.
6. **Anwendung**: den konkreten Dienst testen (Website, VPN, VoIP).

Der Schritt, bei dem der Test fehlschlägt, zeigt Ihnen, wo Sie suchen müssen.

### Häufige Symptome

| Symptom | Wahrscheinliche Ursachen |
|---|---|
| Keine Link-LED, „Netzwerkkabel wurde entfernt“ | Kabel, Wanddose, Patchkabel, Switch-Port deaktiviert |
| APIPA-Adresse (169.254.x.x) | DHCP-Server nicht erreichbar, Bereich voll, falsches VLAN, DHCP Relay fehlt |
| Warnung „Doppelte IP-Adresse“ | Statische Adresse liegt im DHCP-Bereich, zwei identische statische Adressen |
| IPs lassen sich anpingen, Namen jedoch nicht | DNS-Server falsch konfiguriert oder ausgefallen |
| Langsame Übertragungen | Duplex-Mismatch, Aushandlung auf 100 Mbps, Überlastung, schwaches WLAN-Signal |
| Sporadische Verbindungsabbrüche | Beschädigtes Kabel, Port Flapping, Störungen, Roaming-Probleme, Energiesparmodus der NIC |
| Hohe Latenz und Jitter | Überlastete Leitungen, stark ausgelastetes WLAN, ISP-Probleme; beeinträchtigt Anrufe und Video |
| Begrenzte WLAN-Reichweite oder Funklöcher | AP-Platzierung, Hindernisse, geringe Sendeleistung, falsches Frequenzband |
| Keine Verbindung zum WLAN möglich | Falsches Passwort, abweichende Sicherheitseinstellungen, MAC-Filter, keine DHCP-Adressen frei |

### WLAN-Besonderheiten

Prüfen Sie Signalstärke und Signalqualität, das verwendete Frequenzband und den Kanal, Störungen durch Nachbarnetze und Geräte, die Anzahl der Clients pro AP sowie ob der Client zu einem näher gelegenen AP wechselt (Roaming). Nachmittagsprobleme bedeuten häufig **Überlastung**: mehr Personen, mehr Videoanrufe und stärker belegte Kanäle. Prüfen Sie die AP-Auslastung und die Client-Zahlen im Controller oder im Cloud-Dashboard.

### Port Flapping und Verkabelung

**Port Flapping** bedeutet, dass ein Switch-Port wiederholt hoch- und herunterfährt. Die Switch-Logs zeigen dies an. Ursachen sind beschädigte Kabel, defekte Stecker, fehlerhafte NICs und Energiespareinstellungen. Tauschen Sie zuerst das Patchkabel aus und prüfen Sie anschließend die verlegte Kabelstrecke mit einem Kabeltester.

### Werkzeuge

- `ipconfig /all`, `ipconfig /release`, `ipconfig /renew`, `ipconfig /flushdns`
- `ping`, `tracert`, `pathping` (kombiniert Routenverfolgung mit Verluststatistiken pro Hop)
- `nslookup`
- WLAN-Analyse-Apps, `netsh wlan show interfaces`
- Switch-Schnittstellenzähler (Fehler, CRC), Kabeltester

### Fehler bei der WLAN-Authentifizierung

Wenn das WLAN **WPA2-Enterprise oder WPA3-Enterprise** verwendet, melden sich Benutzende mit ihren Verzeichnis-Anmeldedaten oder einem Zertifikat über einen RADIUS-Server an. Probleme äußern sich dann anders: Das Gerät erkennt ein starkes Signal, kann sich aber nicht verbinden oder fragt immer wieder nach Anmeldedaten. Häufige Ursachen sind ein abgelaufenes Passwort, ein abgelaufenes oder nicht vertrauenswürdiges Zertifikat auf dem RADIUS-Server, ein Client, der dem Serverzertifikat nicht vertraut, oder ein RADIUS-Server, der vom Controller aus nicht erreichbar ist. Prüfen Sie die Protokolle des RADIUS-Servers auf die Anmeldeversuche des Benutzenden, da dort der Ablehnungsgrund steht. Bei **WPA2/WPA3-Personal** ist meist eine kürzlich geänderte Passphrase die Ursache, die auf dem Gerät nicht aktualisiert wurde: Entfernen Sie das Netzwerk und verbinden Sie es erneut.

### Netzwerkänderungen dokumentieren

Netzwerklösungen ändern oft gemeinsam genutzte Konfigurationen wie DHCP-Bereiche, Switch-Ports oder AP-Einstellungen. Halten Sie daher jede Änderung sowohl im Änderungsprotokoll als auch im Ticket fest. Geben Sie die Werte vorher und nachher, den Zeitpunkt sowie die freigebende Person an.

## So funktioniert es in der Praxis

**Sechs PCs nach dem Umstellen der Schreibtische offline.**

```text
- Link-LEDs bei allen sechs aus; Schreibtische stehen nun an einer anderen Wand
- Wanddosen 2C-01 bis 2C-06 am Patchpanel nicht aufgelegt (zuvor nie genutzt)
- Dosen mit Leitungssucher verfolgen, auf Switch-Ports im Callcenter-VLAN patchen, testen -> online
- Portplan aktualisieren
```

**Laptop mit 169.254-Adresse.**

```text
C:\> ipconfig /all
   Autoconfiguration IPv4 Address . : 169.254.87.12
C:\> netsh wlan show interfaces
   SSID : CallCenter-Staff    Signal : 88%
```

Das Signal ist stark, die Funkverbindung ist also in Ordnung, aber DHCP ist fehlgeschlagen. Andere Laptops in derselben SSID funktionieren. Das Protokoll des DHCP-Servers zeigt, dass der Bereich für Mitarbeitende voll ist. Verkürzen Sie die Lease-Dauer für diesen WLAN-Bereich und erweitern Sie den Adressbereich, anschließend:

```text
C:\> ipconfig /release
C:\> ipconfig /renew
   IPv4 Address . . . . . . . . . . : 10.20.8.141
```

**Gesprächsqualität am Nachmittag.**

```text
C:\> pathping voip-gateway.provider.example
  Hop 1 (AP/gateway): 0% loss
  Hop 4 (ISP edge):   12% loss
```

Der Paketverlust beginnt außerhalb des Büros am Übergabepunkt des ISP während der Stoßzeiten. Gleichzeitig zeigt das Dashboard einen AP mit 70 Clients. Zwei Maßnahmen: Eröffnen Sie ein Ticket beim ISP inklusive `pathping`-Ausgabe, konfigurieren Sie **QoS** auf dem Router zur Priorisierung von Sprachverkehr und ergänzen Sie einen weiteren AP, um die Last zu verteilen.

### Vergleich: kabelgebunden vs. drahtlos

| Prüfung | Kabelgebunden | Drahtlos |
|---|---|---|
| Physische Schicht | Link-LED, Kabeltest, Switch-Port-Status | Signal (dBm), Rauschen, Kanal, Frequenzband |
| Geschwindigkeit | Ausgehandelte Link-Geschwindigkeit (1 Gbps erwartet) | Empfangs-/Senderate, Airtime-Nutzung |
| Häufige Ursache für Aussetzer | Beschädigtes Kabel, Port Flapping | Störungen, Roaming, Energiesparmodus |
| Kapazitätsproblem | Sättigung des Uplinks | Zu viele Clients pro AP |

Bitten Sie vor dem Schließen des Tickets eine betroffene Person, die ursprüngliche Aufgabe zu testen, etwa einen Anruf oder eine Dateikopie, und dokumentieren Sie das Ergebnis. So stellen Sie sicher, dass die Lösung aus Sicht der Benutzenden funktioniert und nicht nur bei Ihrem eigenen Test.

## Häufige Fehler

- **Bei den Einstellungen beginnen, obwohl das Kabel ausgesteckt ist.** Prüfen Sie zuerst die Link-LEDs.
- **Statische IPs vergeben, um APIPA zu „beheben“.** Beheben Sie stattdessen das DHCP-Problem, sonst erzeugen Sie später IP-Konflikte.
- **Dem WLAN die Schuld für ISP-Probleme geben.** Nutzen Sie `pathping` oder `tracert`, um zu sehen, wo der Verlust beginnt.
- **Tageszeitabhängige Muster ignorieren.** Probleme nur am Nachmittag weisen auf Überlastung hin.
- **Dokumentation nicht aktualisieren**, nachdem Ports neu gepatcht wurden.

## Prüfungsschwerpunkt

- Diagnostizieren Sie fehlende Konnektivität, eingeschränkte Konnektivität, sporadische Konnektivität, langsame Geschwindigkeiten und hohe Latenz.
- Erkennen Sie APIPA, IP-Konflikte, Port Flapping, Jitter und Probleme mit der WLAN-Abdeckung.
- Setzen Sie `ipconfig`, `ping`, `tracert`, `pathping`, `nslookup` und WLAN-Werkzeuge in logischer Reihenfolge ein.
- Empfehlen Sie Maßnahmen wie Reservierungen, QoS, AP-Platzierung und Kabeltausch.

## Zusammenfassung

- Arbeiten Sie sich von der physischen Verbindung über Adressierung, Erreichbarkeit und DNS bis zur Anwendung hoch.
- 169.254 bedeutet, dass DHCP fehlgeschlagen ist; beheben Sie DHCP, statt statische Adressen einzutragen.
- Port Flapping und sporadische Abbrüche deuten meist auf Verkabelungs- oder NIC-Probleme hin.
- Nutzen Sie `pathping`, um Paketverluste entlang der Route zu lokalisieren.
- Überlastung und Störungen verursachen tageszeitabhängige WLAN-Probleme.
