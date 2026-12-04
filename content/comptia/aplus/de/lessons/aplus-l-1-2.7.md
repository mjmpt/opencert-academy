---
id: aplus-l-1-2.7
exam: aplus
lang: de
title: "Internetverbindungsarten und Netzwerktypen"
summary: "Wie sich Glasfaser, Kabel, DSL, Satellit, Mobilfunk und Fixed Wireless vergleichen lassen und was LAN, WAN, PAN, MAN, WLAN und SAN bedeuten, damit Sie für jeden Standort die passende Verbindung empfehlen können."
---

## Szenario

Eine Tierarztpraxisgruppe hat drei Standorte: eine Stadtklinik, eine Vorstadtklinik und eine Großtierpraxis in einem ländlichen Tal. Videoanrufe mit Fachleuten frieren am ländlichen Standort ein, und die Vorstadtklinik hatte einen ganzen Tag lang kein Internet, als Bauarbeiten ihre einzige Leitung durchtrennten. Die Eigentümer bitten Sie, die Verbindungsoptionen für jeden Standort zu vergleichen und zu erklären, warum der „schnelle 100-Mbit/s-Satellit“ auf dem Land bei Anrufen dennoch träge wirkt.

## Was Sie wissen müssen

### Internetverbindungsarten

**Glasfaser** (Fiber to the Premises) überträgt Licht über Glasleitungen bis zu einem **ONT** am Standort. Diese Technik bietet die höchsten Geschwindigkeiten, oft symmetrisch (gleicher Upload und Download), niedrige Latenz und Unempfindlichkeit gegenüber elektrischen Störungen. Die Verfügbarkeit ist die größte Einschränkung.

**Kabel** nutzt das Koaxialnetz des Kabelfernsehanbieters mit einem **Kabelmodem** (DOCSIS). Die Download-Geschwindigkeiten sind hoch, der Upload ist meist niedriger, und die Bandbreite wird mit Nachbarn geteilt, sodass die Geschwindigkeit abends sinken kann.

**DSL** läuft über Kupfer-Telefonleitungen. Die Geschwindigkeit nimmt mit der Entfernung zur Technik des Anbieters ab. Viele Anbieter stellen DSL zugunsten von Glasfaser schrittweise ein.

**Satellit**:
- **Geostationäre (GEO)** Satelliten umkreisen die Erde in etwa 36.000 km Höhe. Die Signale legen eine große Strecke zurück, was eine Umlaufzeit (Latenz) von rund 600 ms ergibt und Videoanrufe sowie VPNs selbst bei hoher Bandbreite beeinträchtigt.
- **Low-Earth-Orbit (LEO)** Konstellationen umkreisen die Erde deutlich niedriger, wodurch die Latenz viel geringer ausfällt und näher an kabelgebundenen Anschlüssen liegt. Sie benötigen eine freie Sicht zum Himmel.
Regen und Schnee können Satellitensignale abschwächen.

**Mobilfunk** (4G LTE, 5G) nutzt einen Mobilfunkrouter oder Hotspot mit einer SIM-Karte. Diese Lösung eignet sich für Standorte ohne kabelgebundene Optionen, temporäre Einsatzorte und **Backup**-Leitungen. Datenlimits und schwankende Signalstärke setzen hier die Grenzen.

**Wireless ISP (WISP)** oder Fixed Wireless arbeitet mit Richtantennen von einem nahegelegenen Mast aus. Erfordert Sichtverbindung und kann durch Wetter und Hindernisse beeinträchtigt werden.

### Vergleich der Verbindungsarten

| Typ | Typische Latenz | Upload vs. Download | Haupteinschränkungen | Gut geeignet für |
|---|---|---|---|---|
| Glasfaser | Sehr niedrig | Oft symmetrisch | Verfügbarkeit | Primärleitung, wo verfügbar |
| Kabel | Niedrig | Asymmetrisch | Geteilte Bandbreite | Primärleitung in Städten |
| DSL | Niedrig bis mittel | Asymmetrisch | Entfernung, veraltete Leitungen | Ausweichlösung, wenn nichts Besseres verfügbar ist |
| GEO-Satellit | Sehr hoch | Asymmetrisch | Latenz, Wetter | Grundversorgung in abgelegenen Gebieten |
| LEO-Satellit | Niedrig bis mittel | Asymmetrisch | Freie Himmelssicht, Kosten | Ländliche Primärleitung |
| Mobilfunk 4G/5G | Niedrig bis mittel | Variiert | Signal, Datenlimits | Backup und temporäre Standorte |
| Fixed Wireless | Niedrig bis mittel | Variiert | Sichtverbindung | Ländliche und vorstädtische Gebiete |

### Bandbreite, Durchsatz und Latenz

**Bandbreite** ist die maximale Kapazität einer Verbindung. **Durchsatz** ist das, was Sie tatsächlich erreichen. **Latenz** ist die Zeit, die ein Paket für die Übertragung benötigt, gemessen in Millisekunden. **Jitter** bezeichnet Schwankungen der Latenz. Sprach- und Videoübertragung in Echtzeit erfordern niedrige Latenz und geringen Jitter dringender als hohe Bandbreite. Genau deshalb frieren Anrufe über eine 100-Mbit/s-GEO-Satellitenverbindung trotzdem ein.

### Netzwerktypen nach Reichweite

- **PAN (Personal Area Network)**: Geräte rund um eine einzelne Person, etwa Bluetooth-Headsets und Smartwatches.
- **LAN (Local Area Network)**: ein Gebäude oder eine Etage, meist über Ethernet und WLAN.
- **WLAN (Wireless LAN)**: ein LAN über Wi-Fi.
- **MAN (Metropolitan Area Network)**: ein stadtweites Netzwerk, beispielsweise zur Verbindung mehrerer Campus-Standorte.
- **WAN (Wide Area Network)**: verbindet entfernte Standorte miteinander; das Internet ist das größte WAN.
- **SAN (Storage Area Network)**: ein dediziertes Netzwerk, das Servern blockbasierten Zugriff auf gemeinsamen Speicher bietet.

### Redundanz

Unternehmensstandorte kombinieren häufig zwei unterschiedliche Verbindungsarten von verschiedenen Anbietern, zum Beispiel Glasfaser plus 5G, an einem Router mit **Failover**-Unterstützung. Getrennte physische Wege sind entscheidend: Zwei Leitungen im selben Graben fallen gemeinsam aus.

### Getaktete Verbindungen und Kosten

Mobilfunk- und manche Satellitentarife haben Datenlimits oder berechnen zusätzliches Datenvolumen. Unter Windows können Sie eine Verbindung unter **Einstellungen > Netzwerk und Internet** als **getaktet** markieren, wodurch Hintergrunddownloads wie Updates eingeschränkt werden. Markieren Sie Failover- und Hotspot-Verbindungen als getaktet, damit ein längerer Ausfall nicht das gesamte Datenvolumen für Updates und Cloud-Synchronisierung aufbraucht. Geschäftstarife unterscheiden sich außerdem bei den **Service Level Agreements**: Eine Business-Glasfaserleitung verspricht oft eine Entstörung innerhalb weniger Stunden, während ein Privatkundentarif Tage dauern kann. Für Standorte, die nicht offline arbeiten können, etwa eine Klinik mit Patientenakten in der Cloud, sind das SLA und eine zweite Leitung wichtiger als die beworbene Maximalgeschwindigkeit. Fragen Sie Anbieter nach der voraussichtlichen Entstörzeit und ob eine statische öffentliche IP-Adresse enthalten ist, da VPNs und manche Fernzugriffslösungen eine solche benötigen.

### Prüfen, wofür Sie bezahlen

Wenn Benutzer über langsame Verbindungen klagen, testen Sie zuerst über eine Kabelverbindung direkt am Router, damit das WLAN nicht die tatsächliche Leitungsgeschwindigkeit verfälscht. Wiederholen Sie den Test zu verschiedenen Tageszeiten und protokollieren Sie die Ergebnisse. Liegen die kabelgebundenen Messwerte deutlich unter der vertraglich vereinbarten Geschwindigkeit, eröffnen Sie beim ISP ein Ticket und fügen Sie die Messdaten bei.

## So funktioniert es in der Praxis

Empfehlungen für die Tierarztpraxisgruppe:

```text
City clinic:     Fiber 500/500 primary + 5G router as failover
Suburban clinic: Cable 300/30 primary + 5G failover (roadworks outage)
Rural practice:  Replace GEO satellite with LEO satellite (latency for video calls)
                 + 4G failover if signal allows
All sites:       Router with dual WAN, health checks, alerts on failover
```

Messen Sie vorher und nachher. Ein Ping-Test zeigt den Latenzunterschied:

```text
C:\> ping -n 10 8.8.8.8
GEO satellite:  Average = 640ms
LEO satellite:  Average = 45ms
```

Führen Sie einen Geschwindigkeitstest zu verschiedenen Tageszeiten durch und prüfen Sie die Upload-Geschwindigkeit, da Videoanrufe und Cloud-Backups davon abhängen. Dokumentieren Sie die Ergebnisse im Ticket.

## Häufige Fehler

- **Auswahl allein nach der Download-Geschwindigkeit.** Upload, Latenz und Jitter bestimmen die Gesprächsqualität.
- **Zwei Leitungen auf derselben Trasse.** Ein einziger Baggerbiss legt beide lahm.
- **Datenlimits bei Mobilfunk-Backup ignorieren.** Ein Failover, das tagelang läuft, kann das Datenvolumen erschöpfen.
- **Satellitenschüssel mit versperrter Himmelssicht montieren.** Bäume und Gebäude verursachen Verbindungsabbrüche.
- **Ein SAN mit einem NAS verwechseln.** Ein SAN ist ein Speichernetzwerk; ein NAS ist ein Dateifreigabegerät im LAN.

## Prüfungsschwerpunkt

- Glasfaser, Kabel, DSL, Satellit (GEO und LEO), Mobilfunk und Fixed Wireless vergleichen.
- Bandbreite, Durchsatz, Latenz und Jitter erklären und darlegen, warum sie für Anwendungen wichtig sind.
- PAN, LAN, WLAN, MAN, WAN und SAN erkennen.
- Primär- und Backup-Verbindungen für einen Standort empfehlen.

## Zusammenfassung

- Glasfaser ist am schnellsten und oft symmetrisch; Kabel und DSL sind asymmetrisch.
- GEO-Satelliten haben eine hohe Latenz; LEO-Satelliten verringern sie deutlich.
- Mobilfunk und Fixed Wireless eignen sich für Backups und ländliche Standorte.
- Netzwerktypen reichen vom PAN bis zum WAN, ergänzt durch das SAN für Speicher.
- Nutzen Sie unterschiedliche Verbindungen verschiedener Anbieter für echte Redundanz.
