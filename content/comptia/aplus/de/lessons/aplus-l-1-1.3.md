---
id: aplus-l-1-1.3
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-1.3]
lang: de
title: "Anschlüsse und Zubehör mobiler Geräte: USB-C, Docks, Bluetooth und NFC"
summary: "So schließen Sie Anschlüsse und Zubehör von Smartphones, Tablets und Laptops an und konfigurieren sie: USB-C und Thunderbolt, Dockingstationen, Bluetooth-Kopplung, NFC, Stifte und Headsets."
origin: ai-draft
sources:
  - url: https://www.usb.org/usb4
    title: "USB4 (USB-IF)"
    checked: 2026-11-24
    expect: ["usb4"]
  - url: https://www.bluetooth.com/learn-about-bluetooth/tech-overview/
    title: "Bluetooth technology overview (Bluetooth SIG)"
    checked: 2026-11-24
    expect: ["bluetooth"]
  - url: https://www.usb.org/usb-charger-pd
    title: "USB Charger (USB Power Delivery), USB-IF"
    checked: 2026-11-24
    expect: ["power delivery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Ein Büro stellt auf Desksharing um. Jeder Arbeitsplatz verfügt über ein USB-C-Dock mit zwei Monitoren, Tastatur, Maus und kabelgebundenem Ethernet. Am ersten Tag gehen beim Helpdesk fünf Tickets ein: Ein Laptop lädt zwar, zeigt aber kein Bild auf den Monitoren, einer zeigt nur einen Monitor, ein Bluetooth-Headset bricht ständig die Verbindung ab, das Smartphone einer Mitarbeiterin bezahlt am Kantinenterminal nicht, und ein Tablet-Stift schreibt nicht mehr. Alle Fälle sind Zubehör- und Anschlussprobleme, die Sie direkt am Arbeitsplatz lösen können sollten.
:::

## Was Sie wissen müssen

### USB-C ist ein Stecker, keine Fähigkeit

**USB Type-C** ist ein verdrehsicherer Stecker. Was ein bestimmter USB-C-Anschluss tatsächlich kann, hängt davon ab, was der Gerätehersteller dahinter verbaut hat:

- **Daten**: USB-2.0-, USB-3.x- oder USB4-Funktionen, abhängig von Anschluss und Kabel. Prüfen Sie die unterstützte Geschwindigkeit in den technischen Daten des Geräts.
- **Strom**: **USB Power Delivery (PD)** handelt höhere Spannungen und Leistungen zum Laden von Laptops aus.
- **Video**: **DisplayPort Alternate Mode** überträgt ein DisplayPort-Signal über das USB-C-Kabel.
- **Thunderbolt**: eine von Intel entwickelte Schnittstelle, die den USB-C-Stecker nutzt und an USB4 angeglichen ist.

Achten Sie auf die Symbole neben dem Anschluss (ein Blitz für Thunderbolt, ein DisplayPort-Symbol, ein Batteriesymbol zum Laden) und prüfen Sie die technischen Daten. Der Laptop, der lädt, aber kein Bild zeigt, hat wahrscheinlich einen USB-C-Anschluss ohne DisplayPort Alt Mode oder ein Dock, das einen Thunderbolt- oder DisplayLink-Treiber benötigt.

Auch Kabel sind entscheidend. Ein Ladekabel kann Daten übertragen, aber kein Video. Ein Dock für mehrere Bildschirme kann ein Kabel und einen Host-Anschluss mit bestimmten Video- und Bandbreitenfunktionen benötigen. Prüfen Sie die technischen Daten von Laptop und Dock gemeinsam.

### Dockingstationen und Port-Replikatoren

Eine **Dockingstation** erweitert einen Laptop über eine einzige Verbindung um zusätzliche Anschlüsse, Stromversorgung und Bildschirmausgänge. Typen:

- **USB-C- oder Thunderbolt-Docks**: universell einsetzbar, funktionieren mit vielen Marken, die die benötigten Modi unterstützen.
- **DisplayLink-Docks**: komprimieren Videosignale über USB und benötigen einen Treiber; hilfreich, wenn der Laptop über USB-C kein Videosignal ausgeben kann.
- **Proprietäre Docks**: herstellerspezifische Anschlüsse bei älteren Business-Laptops.

Ein **Port-Replikator** ist ein einfacheres Gerät, das Anschlüsse ohne Zusatzfunktionen bereitstellt. Grenzen für mehrere Monitore hängen von der Grafikhardware des Laptops und vom Dock ab. Manche Laptops unterstützen über **MST (Multi-Stream Transport)** per Reihenschaltung nur einen externen Bildschirm, was erklärt, warum der Benutzer nur einen Monitor sieht.

### Bluetooth

Bluetooth verbindet Tastaturen, Mäuse, Headsets, Lautsprecher und Wearables über kurze Entfernungen im 2,4-GHz-Band. Die tatsächliche Reichweite hängt von Gerät und Umgebung ab. Schritte zur Kopplung:

1. Versetzen Sie das Zubehör in den Kopplungsmodus (häufig durch langes Drücken, bis eine LED blinkt).
2. Öffnen Sie auf dem Hostgerät die Bluetooth-Einstellungen und wählen Sie das Gerät aus.
3. Bestätigen Sie bei Aufforderung eine PIN oder einen Passkey.
4. Testen Sie die Verbindung und legen Sie das Gerät bei einem Headset als Standard-Audiogerät fest.

**Bluetooth Low Energy (LE)** unterstützt kleine batteriebetriebene Geräte. Störungen durch USB-3.x-Anschlüsse und -Kabel, WLAN im selben Frequenzband, große Entfernung und ein schwacher Akku verursachen Verbindungsabbrüche. Das Entfernen und erneute Koppeln des Geräts behebt oft veraltete Kopplungen.

### NFC und weiteres drahtloses Zubehör

**Near-Field Communication (NFC)** arbeitet auf wenige Zentimeter Entfernung und unterstützt kontaktloses Bezahlen, Ausweisleser und schnelles Koppeln. Wenn ein Smartphone nicht bezahlt, prüfen Sie, ob NFC eingeschaltet ist, ob eine Bezahl-App als Standard festgelegt ist und ob eine dicke Hülle die Antenne blockiert. Weiteres mobiles Zubehör umfasst **Hotspots**, **Smartcards** und Lesegeräte, **Trackpads**, **Headsets** und **Lautsprecher**. Eingabestifte (aktive Stylus-Stifte) müssen geladen werden oder benötigen eine Batterie sowie eine Kopplung mit dem Tablet.

### Vergleich: Verbindungsarten

| Verbindung | Reichweite | Typischer Einsatz | Häufiges Problem |
|---|---|---|---|
| USB-C / Thunderbolt | Kabelgebunden | Docks, Monitore, Speicher, Laden | Anschluss oder Kabel ohne benötigten Modus |
| Bluetooth | Kurze Reichweite, abhängig von Gerät und Umgebung | Headsets, Mäuse, Tastaturen | Störungen, veraltete Kopplung, Akku |
| NFC | Wenige Zentimeter | Bezahlen, Zutrittsausweise, Koppeln | Deaktivierte Einstellung, Hülle blockiert Antenne |
| Wi-Fi Direct / Casting | Raumweit | Bildschirmspiegelung, Drucken | Anderes Netzwerk oder Funktion nicht aktiviert |

### Kabelgebundenes Zubehör und ältere Anschlüsse

Nicht jedes Zubehör nutzt USB-C. Viele Büros haben weiterhin USB-A-Tastaturen und -Mäuse, HDMI- oder DisplayPort-Monitore, 3,5-mm-Klinkenbuchsen für Headsets und kabelgebundenes Ethernet. Adapter und Multiport-Hubs schließen diese Lücke: ein USB-C-auf-HDMI-Adapter, ein USB-C-auf-Ethernet-Adapter oder ein Hub, der mehrere Anschlüsse kombiniert. Jeder Adapter hat eigene Grenzen. Ein USB-C-auf-HDMI-Adapter kann Beschränkungen bei Auflösung und Bildwiederholrate haben. Prüfen Sie vor der Nutzung für Arbeiten mit hoher Auflösung seine technischen Daten sowie die von Monitor und Laptop. Lightning-Anschlüsse finden sich noch bei älteren iPhones und Zubehörteilen, während aktuelle iPhones und iPads USB-C nutzen. Wenn ein Benutzer nach einem „Ladegerät“ fragt, klären Sie den Steckertyp, die benötigte Leistung in Watt und ob das Zubehör auch Daten übertragen muss. Ein beschriftetes Ersatzteilset am Helpdesk (USB-C-PD-Netzteil, Adapter von USB-C auf HDMI und DisplayPort, USB-C auf Ethernet, ein vollwertiges USB-C-Kabel) löst viele Tickets in wenigen Minuten und erspart Rätselraten am Arbeitsplatz.

### Den gesamten Verbindungspfad diagnostizieren

Prüfen Sie bei einem Dockproblem eine Ebene nach der anderen. Bestätigen Sie zunächst die dokumentierten Funktionen des Laptop-Anschlusses. Prüfen Sie danach Kabel, Netzteil des Docks, Dock-Firmware, Bildschirmtreiber und Monitoreingang. Die Form des USB-C-Steckers verrät nicht, ob der Anschluss Daten mit hoher Geschwindigkeit, Laden oder Video unterstützt. Ein Dock kann Strom liefern, obwohl es kein Bildsignal empfängt. In diesem Fall hilft ein Austausch des Netzteils wahrscheinlich nicht beim Bildschirmproblem. Hat der Laptop einen weiteren Anschluss mit der erforderlichen Videofunktion, testen Sie ihn mit einem bekannten funktionierenden Kabel, bevor Sie Treiber ändern.

Prüfen Sie bei mehreren Bildschirmen das Displaylimit des Laptops, den Ausgabemodus des Docks, den Kabeltyp und die Monitoreinstellungen. Ein Dock kann einen nativen Videomodus oder einen USB-Grafiktreiber wie DisplayLink nutzen. Diese Verbindungen benötigen unterschiedliche Einrichtungsschritte. MST kann über einen kompatiblen DisplayPort-Pfad mehrere Bildschirme ansteuern. Die Unterstützung hängt jedoch von Laptop, Betriebssystem, Dock und Bildschirmen ab. Versprechen Sie nicht allein wegen zweier Videoanschlüsse am Dock, dass zwei Monitore funktionieren. Notieren Sie genaue Laptop- und Dockmodelle und prüfen Sie deren technische Daten.

Power Delivery ist ebenfalls eine eigene Funktion. Laptop und Ladegerät handeln eine unterstützte Leistungsstufe aus. Ein angeschlossenes USB-C-Ladegerät ist deshalb nicht automatisch für die Arbeitslast stark genug. Prüfen Sie Geräteanforderungen und Netzteilkennzeichnung. Entlädt sich der Akku, während der Laptop stark beansprucht wird, testen Sie mit dem passenden Ladegerät und einem unterstützten Kabel, bevor Sie den Akku als Ursache einstufen. Manche Docks teilen ihre verfügbare Leistung auf angeschlossene Geräte auf. Prüfen Sie auch die Dokumentation des Docks.

Prüfen Sie bei einem Bluetooth-Headset zuerst Ladestand und Kopplungsmodus. Entfernen Sie anschließend eine veraltete Kopplung und koppeln Sie es erneut. Testen Sie Audioausgabe und Mikrofoneingabe getrennt und wählen Sie jeweils das richtige Gerät aus. Treten weiterhin Aussetzer auf, testen Sie in der Nähe des Hosts, entfernen Sie den Dongle von USB-3-Geräten und vergleichen Sie das Ergebnis mit einem anderen Headset oder Host. So unterscheiden Sie schwachen Akku, Störungen, Treiberprobleme und einen defekten Anschluss. Setzen Sie nicht alle Funkeinstellungen zurück, bevor Sie diese einfachen Befunde gesammelt haben.

Prüfen Sie für NFC-Zahlungen oder Zutrittsausweise, ob Gerät und App den gewünschten Einsatz unterstützen, NFC aktiviert und die richtige Bezahl- oder Zutritts-App ausgewählt ist. Testen Sie ohne dicke oder metallverstärkte Hülle. Ein erfolgreicher NFC-Test belegt nicht, dass Konto, Zahlungstoken oder Zutrittsberechtigung gültig sind. Dafür sind möglicherweise der App-Anbieter oder die Zutrittsverwaltung zuständig. Halten Sie Zugangsdaten und Zahlungsdetails aus dem Ticket heraus und notieren Sie nur das Diagnoseergebnis.

## So funktioniert es in der Praxis

Bearbeitung der Desksharing-Tickets:

```text
Ticket 1 (lädt, kein Bild):
  - Anschlusssymbol prüfen: kein DisplayPort- oder Thunderbolt-Symbol an diesem Port
  - Kabel in den anderen USB-C-Anschluss mit Thunderbolt-Symbol stecken -> beide Monitore funktionieren

Ticket 2 (nur ein Monitor):
  - Laptop-GPU unterstützt zwei Displays über das Dock, aber die Dock-Firmware ist veraltet
  - Dock-Firmware und Grafiktreiber des Laptops aktualisieren -> zweiter Monitor funktioniert

Ticket 3 (Headset bricht ab):
  - Windows: Einstellungen > Bluetooth und Geräte > Headset entfernen
  - Headset laden, neu koppeln, in den Soundeinstellungen als Standard festlegen
  - USB-3-Hub weiter weg vom Bluetooth-Dongle platzieren

Ticket 4 (Smartphone-Bezahlung):
  - Android: Einstellungen > Verbundene Geräte > Verbindungseinstellungen > NFC ein
  - Standard-Bezahl-App prüfen, Metall-Kartenhalter aus der Hülle entfernen

Ticket 5 (Eingabestift):
  - Stiftbatterie ersetzen, in den Bluetooth-Einstellungen neu koppeln, in einer Zeichen-App testen
```

:::warning Häufige Fehler
- **Annehmen, dass jeder USB-C-Anschluss Video und Laden unterstützt.** Lesen Sie die Anschlusskennzeichnungen und Spezifikationen.
- **Das falsche Kabel verwenden.** Einem Ladekabel fehlen oft die Datenleitungen für die Videoübertragung.
- **Treiber und Firmware überspringen.** DisplayLink-Docks benötigen einen Treiber, und viele Dock-Probleme werden durch Firmware-Updates behoben.
- **Störungen im 2,4-GHz-Band ignorieren.** USB-3-Geräte und stark ausgelastetes WLAN können Bluetooth stören.
- **Vergessen, dass NFC eine Einstellung ist.** Benutzer schalten es oft aus, um Akku zu sparen.
:::

:::predict Ein Laptop wird über sein USB-C-Dock geladen, aber beide Monitore bleiben dunkel. Laut technischen Daten unterstützt dieser Anschluss USB-Daten und Laden, aber keine DisplayPort-Ausgabe. Ist ein neues Ladekabel die beste erste Maßnahme?
Nein. Dass Stromversorgung und Daten funktionieren, belegt nicht, dass der Anschluss ein Videosignal überträgt. Prüfen Sie, ob es einen anderen Laptop-Anschluss mit dokumentierter DisplayPort- oder Thunderbolt-Unterstützung gibt, oder nutzen Sie einen kompatiblen Dockpfad wie eine unterstützte DisplayLink-Lösung mit dem erforderlichen Treiber. Bestätigen Sie Laptop- und Dockmodelle, bevor Sie die Unterstützung der Monitore zusagen. Die Steckerform allein belegt keine Videofunktion.
:::

:::exam-lens Prüfungsschwerpunkt
- Identifizieren Sie Anschlusstypen an Mobilgeräten und wissen Sie, was USB-C übertragen kann (Daten, Strom, Video).
- Konfigurieren Sie Dockingstationen und Port-Replikatoren und beheben Sie Probleme bei der Bildausgabe.
- Koppeln Sie Bluetooth-Zubehör und beheben Sie Verbindungsabbrüche.
- Erklären Sie Einsatzbereiche von NFC, einschließlich Bezahlen und Zugangskontrolle, sowie typische Fehlerursachen.
- Wählen Sie passendes Zubehör wie Eingabestifte, Headsets, Hotspots und Smartcard-Leser für den Bedarf eines Benutzers.
:::

## Zusammenfassung

- USB-C ist ein Stecker; die Fähigkeiten hängen von Anschluss und Kabel ab.
- USB Power Delivery übernimmt das Laden von Laptops; DisplayPort Alt Mode und Thunderbolt übertragen Videosignale.
- Docks benötigen den passenden Anschluss, das richtige Kabel sowie aktuelle Treiber und Firmware.
- Bluetooth-Kopplungsprobleme entstehen meist durch veraltete Kopplungen, Funkstörungen oder schwache Akkus.
- NFC arbeitet auf wenige Zentimeter und muss zum Bezahlen aktiviert sein.
