---
id: aplus-l-1-3.1
exam: aplus
lang: de
title: "Kabel und Anschlüsse: Netzwerk, Video, Peripherie und Speicher"
summary: "Wie Sie Twisted-Pair-, Koaxial- und Glasfaser-Netzwerkkabel, Videokabel wie HDMI und DisplayPort, USB- und Thunderbolt-Peripheriekabel sowie interne SATA- und Stromanschlüsse erkennen und passende Adapter auswählen."
---

## Szenario

Eine Anwaltskanzlei ersetzt alte Desktop-Rechner durch Small-Form-Factor-PCs und neue 4K-Monitore. Die alten Monitore nutzten VGA und DVI, der Projektor im Konferenzraum hat nur HDMI, der Etikettendrucker am Empfang besitzt einen USB-B-Anschluss, und im Serverschrank gibt es eine Mischung aus Kupfer- und Glasfaser-Uplinks. Die Projektleitung drückt Ihnen eine Kiste voller Kabel und Adapter in die Hand und bittet Sie, vor dem Umzug am Samstag herauszufinden, was wohin gehört.

## Was Sie wissen müssen

### Netzwerkkabel

**Twisted-Pair**-Kupferkabel sind der Standard für Büro-Ethernet. Adernpaare sind miteinander verdrillt, um Störungen aufzuheben. Ungeschirmtes Twisted Pair (**UTP**) ist weit verbreitet; geschirmtes (**STP**) wird in der Nähe elektrischer Störquellen eingesetzt. Die Stecker sind **RJ45** (8P8C). Kategorien bestimmen die unterstützte Geschwindigkeit: Cat 5e (1 Gbit/s), Cat 6 (1 Gbit/s, 10 Gbit/s auf kurzen Strecken), Cat 6A (10 Gbit/s bis 100 m) und Cat 8 für kurze Verbindungen im Rechenzentrum. Die Belegung folgt **T568A** oder **T568B**. **Plenum**-Mäntel sind in luftführenden Bereichen erforderlich; **Erdverlegungskabel (Direct Burial)** sind für unterirdische Strecken ausgelegt.

**Koaxialkabel** haben einen Mittelleiter und eine Abschirmung und werden für Kabelinternet und Fernsehen mit **F-Steckern** eingesetzt. **RG-6** ist der übliche Typ.

**Glasfaserkabel** übertragen Licht:
- **Singlemode**-Fasern haben einen sehr dünnen Kern und werden über lange Strecken (Kilometer) eingesetzt.
- **Multimode**-Fasern haben einen dickeren Kern und kommen innerhalb von Gebäuden und Rechenzentren auf kürzeren Strecken zum Einsatz.
- Zu den Steckern gehören **LC** (klein, verbreitet an Switches und SFP-Modulen), **SC** (quadratisch, Push-Pull) und **ST** (rund, Bajonettverschluss, älter).

### Videokabel

| Anschluss | Signal | Hinweise |
|---|---|---|
| HDMI | Digitales Video und Audio | Fernseher, Projektoren, Monitore |
| DisplayPort | Digitales Video und Audio | Monitore; unterstützt Daisy-Chaining (MST) |
| USB-C (DP Alt Mode) | DisplayPort über USB-C | Laptops und Dockingstations |
| DVI | Digital (DVI-D) oder analog und digital (DVI-I) | Ältere Monitore |
| VGA | Analog | Ältere Projektoren und Monitore; geringere Qualität |

Adapter von digital auf analog (beispielsweise HDMI auf VGA) benötigen aktive Elektronik; passive Adapter funktionieren nur, wenn die Quelle das Zielsignal direkt unterstützt.

### Peripheriekabel

- **USB**: Type-A (flacher Host-Anschluss), Type-B (quadratisch, Drucker), Mini-B und Micro-B (ältere Telefone und Geräte), Type-C (verdrehsicher, aktuell). Die Geschwindigkeiten reichen von USB 2.0 (480 Mbit/s) über USB 3.x (5, 10 und 20 Gbit/s) bis hin zu USB4 (40 Gbit/s und mehr).
- **Lightning**: Apples älterer proprietärer Anschluss für iPhones und Zubehör.
- **Thunderbolt**: Hochgeschwindigkeitsschnittstelle, die bei aktuellen Geräten USB-C-Stecker nutzt (ältere Versionen verwendeten Mini DisplayPort).
- **Seriell (DB9)**: ältere RS-232-Ports, noch immer für den Konsolenzugriff auf Netzwerkgeräte genutzt, oft mit einem USB-auf-Seriell-Adapter.

### Interne Speicher- und Stromanschlüsse

- **SATA**-Datenanschluss (7-polig) und **SATA-Stromanschluss** (15-polig) für 2,5-Zoll- und 3,5-Zoll-Laufwerke.
- **eSATA**: externes SATA, heute selten.
- **M.2**: ein Steckplatz direkt auf dem Motherboard; kein Kabel erforderlich.
- **Molex** 4-polig: ältere Stromversorgung für ältere Laufwerke und Lüfter.
- **SAS**: Serial Attached SCSI, eingesetzt in Servern.

### Adapter und Konverter

Häufige Adapter: USB-C auf HDMI oder DisplayPort, USB-C auf Ethernet, USB-A auf USB-C, DVI auf HDMI (passiv, digital), HDMI auf VGA (aktiv) und USB auf Seriell. Prüfen Sie vor einer Sammelbestellung die unterstützte Auflösung und Bildwiederholrate der Videoadapter.

## So funktioniert es in der Praxis

Ordnen Sie die Ausstattung der Kanzlei zu:

```text
New SFF PC outputs:      2 x DisplayPort, 1 x HDMI
New 4K monitors inputs:  DisplayPort, HDMI, USB-C
  -> Use DisplayPort cables (4K at 60 Hz) for dual monitors
Conference projector:    HDMI only
  -> HDMI cable + USB-C to HDMI adapter for visiting laptops
Label printer:           USB-B
  -> USB-A to USB-B cable (printer cable)
Closet uplinks:          switch SFP+ ports, multimode fiber to the floor switch
  -> LC-LC multimode patch cords; keep dust caps on
Old VGA projector in training room:
  -> HDMI to VGA active adapter until it is replaced
```

Testen Sie vor dem Umzug jeweils ein Exemplar jedes Kabeltyps mit den tatsächlichen Geräten, prüfen Sie, ob die Monitore mit nativer Auflösung und Bildwiederholrate laufen, und beschriften Sie das Adapter-Set für den Konferenzraum.

### Kabel schnell auseinanderhalten

Wenn Sie eine Kiste unbeschrifteter Kabel sortieren, schauen Sie auf beide Steckerenden und auf den Aufdruck am Kabelmantel. Netzwerkkabel zeigen die Kategorie („CAT6“) und manchmal „PLENUM“ oder „CMP“. Glasfaser-Patchkabel sind häufig orange oder türkis (Aqua) für Multimode und gelb für Singlemode, mit passenden Steckern. USB-C-Kabel, die hohe Datenraten oder 240 W Ladeleistung unterstützen, tragen meist entsprechende Logos oder Watt-Angaben; unmarkierte Exemplare sind oft nur zum Laden geeignet oder auf USB 2.0 beschränkt. HDMI-Kabel mit der Aufschrift „Ultra High Speed“ unterstützen die höchsten Auflösungen. Ein einfaches System aus Etiketten und Beuteln (nach Typ und Länge sortiert) verhindert, dass am stressigen Umzugswochenende das falsche Kabel gegriffen wird.

### Kabelmanagement und Sicherheit

Sauberes Kabelmanagement gehört zur Arbeit dazu. Verlegen Sie Kabel abseits von Laufwegen, nutzen Sie Kabelkanäle und Kabelbinder (bei Netzwerkkabeln lieber Klettbänder als stramme Kunststoff-Kabelbinder) und halten Sie Strom- und Datenkabel nach Möglichkeit getrennt, um Störungen zu verringern. Lassen Sie am Gerät eine kleine Serviceschleife, damit es bewegt werden kann, ohne dass das Kabel unter Zug steht. Beschädigte Isolierungen, unter Tischbeinen eingequetschte Kabel und geknickte Glasfasern sind häufige Ursachen für sporadische Störungen.

Gehen Sie nach dem Umzug jeden Arbeitsplatz mit der jeweiligen Person durch, bestätigen Sie, dass beide Monitore und die Dockingstation funktionieren, und vermerken Sie jedes getauschte Kabel oder jeden Adapter im Ticket, damit der Bestand korrekt bleibt.

## Häufige Fehler

- **VGA an einem 4K-Monitor verwenden.** Analoges VGA kann kein 4K übertragen und wirkt unscharf; nutzen Sie DisplayPort oder HDMI.
- **Annehmen, jedes USB-C-Kabel übertrage Video.** Reine Ladekabel und USB-2.0-Kabel tun dies nicht.
- **Singlemode- und Multimode-Glasfasern mischen.** Die Verbindung funktioniert nicht oder bleibt unzuverlässig.
- **100 m bei Kupfer-Ethernet überschreiten.** Das Signal verschlechtert sich; nutzen Sie Glasfaser oder fügen Sie einen Switch hinzu.
- **Passive Adapter für analoge Ziele kaufen.** HDMI auf VGA erfordert einen aktiven Konverter.
- **Glasfaserkabel zu eng biegen.** Das Unterschreiten des Biegeradius beschädigt die Faser oder erhöht die Dämpfung.

## Prüfungsschwerpunkt

- Netzwerkkabel und Stecker identifizieren: Cat 5e/6/6A/8, RJ45, Koax mit F-Stecker, Glasfaser mit LC, SC und ST.
- Singlemode- und Multimode-Glasfaser unterscheiden.
- Videoanschlüsse erkennen: HDMI, DisplayPort, DVI, VGA, USB-C.
- USB-Typen, Lightning, Thunderbolt, Seriell, SATA, eSATA, Molex und M.2 identifizieren.
- Den passenden Adapter oder Konverter für ein Szenario auswählen.

## Zusammenfassung

- Twisted Pair nutzt RJ45; die Kategorie bestimmt die Geschwindigkeit; 100 m ist das Limit für Kupfer.
- Glasfaser gibt es als Singlemode (große Entfernungen) oder Multimode (kurze Entfernungen) mit LC-, SC- oder ST-Steckern.
- HDMI und DisplayPort sind die aktuellen Videostandards; VGA ist analog und veraltet.
- USB-C ist eine Steckerform, deren Fähigkeiten vom Port und vom Kabel abhängen.
- SATA, M.2 und Molex verbinden Speicher und Stromversorgung im Inneren des PCs.
