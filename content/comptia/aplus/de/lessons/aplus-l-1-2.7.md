---
id: aplus-l-1-2.7
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-2.7]
lang: de
title: "Internetverbindungsarten und Netzwerktypen"
summary: "Wie sich Glasfaser, Kabel, DSL, Satellit, Mobilfunk und Fixed Wireless vergleichen lassen und was LAN, WAN, PAN, MAN, WLAN und SAN bedeuten, damit Sie für jeden Standort die passende Verbindung empfehlen können."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/3/
    title: "IEEE 802.3 Ethernet Working Group"
    checked: 2026-11-24
    expect: ["ethernet"]
  - url: https://www.ieee802.org/11/
    title: "IEEE 802.11 Wireless LAN Working Group"
    checked: 2026-11-24
    expect: ["802.11"]
  - url: https://www.bluetooth.com/learn-about-bluetooth/tech-overview/
    title: "Bluetooth technology overview (Bluetooth SIG)"
    checked: 2026-11-24
    expect: ["bluetooth"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Eine Tierarztpraxisgruppe hat drei Standorte: eine Stadtklinik, eine Vorstadtklinik und eine Großtierpraxis in einem ländlichen Tal. Videoanrufe mit Fachleuten frieren am ländlichen Standort ein, und die Vorstadtklinik hatte einen ganzen Tag lang kein Internet, als Bauarbeiten ihre einzige Leitung durchtrennten. Die Eigentümer bitten Sie, die Verbindungsoptionen für jeden Standort zu vergleichen und zu erklären, warum der „schnelle 100-Mbit/s-Satellit“ auf dem Land bei Anrufen dennoch träge wirkt.
:::

## Was Sie wissen müssen

### Internetverbindungsarten

**Glasfaser** (Fiber to the Premises) überträgt Licht über Glasleitungen bis zu einem **ONT** am Standort. Diese Technik bietet die höchsten Geschwindigkeiten, oft symmetrisch (gleicher Upload und Download), niedrige Latenz und Unempfindlichkeit gegenüber elektrischen Störungen. Die Verfügbarkeit ist die größte Einschränkung.

**Kabel** nutzt das Koaxialnetz des Kabelfernsehanbieters mit einem **Kabelmodem** (DOCSIS). Die Download-Geschwindigkeiten sind hoch, der Upload ist meist niedriger, und die Bandbreite wird mit Nachbarn geteilt, sodass die Geschwindigkeit abends sinken kann.

**DSL** läuft über Kupfer-Telefonleitungen. Die Geschwindigkeit nimmt mit der Entfernung zur Technik des Anbieters ab. Viele Anbieter stellen DSL zugunsten von Glasfaser schrittweise ein.

**Satellit**:
- **Geostationäre (GEO)** Satelliten umkreisen die Erde in etwa 36,000 km Höhe. Die Signale legen eine große Strecke zurück, was eine Umlaufzeit (Latenz) von rund 600 ms ergibt und Videoanrufe sowie VPNs selbst bei hoher Bandbreite beeinträchtigt.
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
Stadtklinik:     Glasfaser 500/500 primär + 5G-Router als Failover
Vorstadtklinik:  Kabel 300/30 primär + 5G-Failover (Ausfall durch Bauarbeiten)
Landpraxis:      GEO-Satellit durch LEO-Satellit ersetzen (Latenz bei Videoanrufen)
                 + 4G-Failover, sofern der Empfang ausreicht
Alle Standorte:  Router mit Dual-WAN, Zustandsprüfungen und Failover-Warnungen
```

Messen Sie vorher und nachher. Ein Ping-Test zeigt den Latenzunterschied:

```text
C:\> ping -n 10 8.8.8.8
GEO-Satellit: Durchschnitt = 640ms
LEO-Satellit: Durchschnitt = 45ms
```

Führen Sie einen Geschwindigkeitstest zu verschiedenen Tageszeiten durch und prüfen Sie die Upload-Geschwindigkeit, da Videoanrufe und Cloud-Backups davon abhängen. Dokumentieren Sie die Ergebnisse im Ticket.

Die Ping-Werte im Beispiel sind Beobachtungen für dieses Szenario. Sie versprechen nicht, dass jeder Anbieter oder jede Satellitenverbindung dieselben Zahlen liefert. Wiederholen Sie Tests mit demselben kabelgebundenen Gerät und notieren Sie Uhrzeit, Ziel und verwendete Verbindung. Einzelne Ergebnisse können durch die Route oder vorübergehende Bedingungen beeinflusst sein. Vergleichen Sie den Verlauf mit der tatsächlichen Aufgabe der Benutzer: Ein einfrierender Anruf am entfernten Standort kann auf hohe oder schwankende Verzögerung hindeuten, auch wenn ein Geschwindigkeitstest ausreichend Download-Kapazität meldet. Fragen Sie vor einer Tarifempfehlung, ob Upload oder Jitter während des Gesprächs ebenfalls schwanken.

Die Auswahl der Verbindung richtet sich nach den Standortbedingungen. Prüfen Sie für die Stadtklinik, ob Glasfaser bis ins Gebäude reicht und ob die Vertragsbedingungen zu einer Klinik passen, die auf Cloud-Akten angewiesen ist. Bei der Vorstadtklinik zeigt der Baustellenschaden, warum eine Backup-Leitung einen anderen physischen Weg nehmen sollte. Folgen beide Dienste demselben Graben oder derselben Maststrecke, kann ein einzelner Schaden beide unterbrechen. Vergleichen Sie für die Landpraxis verfügbare Satellitenoptionen und Mobilfunksignal direkt an den vorgesehenen Standorten für Schüssel und Router. Eine theoretische Abdeckungskarte ersetzt keine Prüfung vor Ort. Fragen Sie den Anbieter nach Datenlimits, Entstörzeiten und Adressanforderungen der Fernzugriffsdienste der Klinik.

Die Netzwerkreichweite beschreibt, was verbunden ist, nicht die Technik des Internetanbieters. Ethernet- und WLAN-Geräte der Klinik bilden lokale Netzwerke. Der Funkteil ist ein WLAN. Ein Bluetooth-Headset bei einer Ärztin gehört zu einem PAN. Die Verbindung zwischen Stadt- und Vorstadtklinik ist Teil eines WAN. Ein SAN ist ein dediziertes Speichernetzwerk und unterscheidet sich sowohl vom Benutzer-LAN als auch von einem NAS-Gerät. Wenn ein Ticket „das Netzwerk ist ausgefallen“ meldet, klären Sie, ob damit WLAN vor Ort, Internetleitung, Standortverbindung oder gemeinsamer Speicher gemeint ist.

### Diagnoseübung: Gesprächsqualität in der Landpraxis

Die Landpraxis meldet einfrierende Gespräche, obwohl ihr Tarif 100 Mbps verspricht. Während eines Gesprächs erfasst die Fachkraft mit einem kabelgebundenen Laptop:

| Beleg | GEO-Satellitenverbindung | Alternativer LEO-Test |
|---|---:|---:|
| Downloadtest | 96 Mbps | 88 Mbps |
| Durchschnitt von zehn Pings an dasselbe Ziel | 640 ms | 45 ms |
| Rückmeldung während des Tests | Lange Pausen und verzögerte Antworten | Gespräch wirkt direkter |

Die Durchsatzwerte sind ähnlich, die gemessene Umlaufzeit und das Nutzungserlebnis unterscheiden sich jedoch deutlich. Das spricht dafür, Latenz als möglichen Faktor zu untersuchen, statt nur die Download-Bandbreite zu betrachten. Bestätigen Sie die Route und wiederholen Sie den Vergleich zu einem anderen Zeitpunkt. Prüfen Sie freie Sicht zum Himmel und die Vertragsbedingungen der LEO-Option. Berücksichtigen Sie Kosten, Datenlimits und Backup-Bedarf der Klinik. Wird die Alternative gewählt, testen Sie vor Abschluss des Tickets ein echtes Gespräch und den Zugriff auf Cloud-Akten. Hinterlegen Sie die Ergebnisse beim Standort, damit spätere Beschwerden unter vergleichbaren Bedingungen geprüft werden können.

:::predict Welche Belege erklären am besten, warum der beworbene 100-Mbps-GEO-Dienst trotzdem verzögerte Gespräche verursacht, und was sollte vor einer Änderung geprüft werden?
Der GEO-Test zeigt trotz ähnlichem Download-Durchsatz eine viel höhere Umlaufzeit. Das passt zu den gemeldeten Pausen. Wiederholen Sie vergleichbare Messungen und prüfen Sie die alternative Verbindung vor Ort, einschließlich freier Himmelssicht, Daten- und Vertragsbedingungen sowie eines echten Gesprächs.
:::

:::warning Häufige Fehler
- **Auswahl allein nach der Download-Geschwindigkeit.** Upload, Latenz und Jitter bestimmen die Gesprächsqualität.
- **Zwei Leitungen auf derselben Trasse.** Ein einziger Baggerbiss legt beide lahm.
- **Datenlimits bei Mobilfunk-Backup ignorieren.** Ein Failover, das tagelang läuft, kann das Datenvolumen erschöpfen.
- **Satellitenschüssel mit versperrter Himmelssicht montieren.** Bäume und Gebäude verursachen Verbindungsabbrüche.
- **Ein SAN mit einem NAS verwechseln.** Ein SAN ist ein Speichernetzwerk; ein NAS ist ein Dateifreigabegerät im LAN.
:::

:::exam-lens Prüfungsschwerpunkt
- Glasfaser, Kabel, DSL, Satellit (GEO und LEO), Mobilfunk und Fixed Wireless vergleichen.
- Bandbreite, Durchsatz, Latenz und Jitter erklären und darlegen, warum sie für Anwendungen wichtig sind.
- PAN, LAN, WLAN, MAN, WAN und SAN erkennen.
- Primär- und Backup-Verbindungen für einen Standort empfehlen.
:::

## Zusammenfassung

- Glasfaser ist am schnellsten und oft symmetrisch; Kabel und DSL sind asymmetrisch.
- GEO-Satelliten haben eine hohe Latenz; LEO-Satelliten verringern sie deutlich.
- Mobilfunk und Fixed Wireless eignen sich für Backups und ländliche Standorte.
- Netzwerktypen reichen vom PAN bis zum WAN, ergänzt durch das SAN für Speicher.
- Nutzen Sie unterschiedliche Verbindungen verschiedener Anbieter für echte Redundanz.
