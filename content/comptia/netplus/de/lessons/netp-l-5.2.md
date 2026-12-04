---
id: netp-l-5.2
exam: netplus
lang: de
title: "Fehlerbehebung bei Verkabelung und physischen Schnittstellen"
summary: "Wie Sie Layer-1-Probleme finden und beheben: Kabelfehler und Kategorien, Dämpfung, Übersprechen und Störungen, Glasfaserprobleme, Transceiver-Fehlpaarungen, Schnittstellenzähler (CRC, Runts, Giants), PoE-Probleme und Port-Status."
---

## Szenario

Ein Lagerbüro meldet, dass drei PCs nahe der Laderampe tagsüber ständig die Netzwerkverbindung verlieren und eine neue Sicherheitskamera an der Rampenwand überhaupt nicht mit Strom versorgt wird. Der Switch zeigt, dass die Ports der PCs fortlaufend hoch- und herunterfahren. Der Lagerleiter sagt, die Kabel hätten jahrelang problemlos funktioniert, doch letzten Monat wurden Gabelstapler verlegt und ein neuer Förderbandmotor installiert. Der Techniker vermutet physische Probleme und muss dies nachweisen.

## Was Sie wissen müssen

### Anzeichen eines Layer-1-Problems

- Link-LEDs sind aus, gelb oder blinken unregelmäßig (Flapping).
- Wiederholte **Up/Down**-Wechsel der Schnittstelle in den Switch-Logs.
- Niedriger ausgehandelte Geschwindigkeit als erwartet (100 Mbps statt 1 Gbps).
- Steigende **Fehlerzähler** auf der Schnittstelle.
- Probleme, die von Tageszeit, Wetter, Bewegung oder nahegelegenen Maschinen abhängen.

### Schnittstellenzähler

| Zähler | Bedeutung | Häufige Ursache |
|---|---|---|
| CRC errors / FCS errors | Frames kamen beschädigt an | Defektes Kabel, Störungen, schlechter Stecker, Duplex-Mismatch |
| Runts | Frames kleiner als 64 Bytes | Kollisionen, Duplex-Mismatch, defekte NIC |
| Giants | Frames größer als die zulässige Größe | MTU-Mismatch, Jumbo Frames nur auf einer Seite |
| Late collisions | Kollisionen nach den ersten 64 Bytes | Duplex-Mismatch, Kabel zu lang |
| Input oder Output Drops / Discards | In Puffern verworfene Frames | Überlastung (nicht physisch), QoS |
| Link Flaps | Port wechselt wiederholt den Zustand | Wackeliger Stecker, beschädigtes Kabel, Stromproblem am Endgerät |

Setzen Sie die Zähler zurück, warten Sie ab und prüfen Sie erneut: Alte Fehler aus einem früheren Ereignis können in die Irre führen.

### Probleme bei Kupferkabeln

- **Falsche Kategorie**: Cat 5e unterstützt 1 Gbps bis 100 m; Cat 6 unterstützt 10 Gbps bis etwa 55 m; Cat 6A unterstützt 10 Gbps bis 100 m.
- **Länge über 100 m** bei Twisted-Pair-Ethernet führt zu Fehlern und Verbindungsabbrüchen.
- **Dämpfung (Attenuation)**: Das Signal wird mit der Entfernung schwächer.
- **Übersprechen (Crosstalk)**: Signal von einem Adernpaar koppelt in ein anderes ein (Nahnebensprechen NEXT, Fernnebensprechen FEXT), oft durch zu stark aufgedrillte Adern an den Anschlüssen.
- **EMI und Störungen**: Motoren, Leuchtstofflampen und Stromkabel neben Datenkabeln verfälschen Signale. Halten Sie Abstand oder verwenden Sie geschirmte Kabel (STP) mit korrekter Erdung.
- **Fehlerhafte Konfektionierung**: falsche Belegung (T568A an einem Ende, T568B am anderen ergibt ein Crossover-Kabel), Split Pairs, beschädigte Kontakte.
- **Physische Schäden**: gequetschte, geknickte oder durchtrennte Kabel, Wassereintritt.

### Glasfaserprobleme

- **Verschmutzte Stecker**: der häufigste Glasfaserfehler. Prüfen und reinigen Sie die Stecker vor allem anderen.
- **Biegeradius** unterschritten: Licht tritt aus der Faser aus.
- **Falscher Fasertyp**: Singlemode und Multimode lassen sich nicht mischen; OM3- und OM4-Multimode haben unterschiedliche Reichweiten.
- **TX/RX vertauscht**: Eine Faser sendet in den Sender des anderen Geräts.
- **Transceiver-Mismatch**: SFP-Module mit unterschiedlichen Wellenlängen oder Standards an beiden Enden (zum Beispiel 10GBASE-SR auf einer Seite und LR auf der anderen) oder nicht unterstützte Fremdoptiken.
- **Signalverlust**: Prüfen Sie **dB-Verlustbudgets** und Lichtpegel (DOM-Werte über `show interfaces transceiver`).

### PoE-Probleme

- **Budget überschritten**: Der Switch kann nicht alle angeschlossenen Geräte versorgen.
- **Falscher Standard**: Eine Kamera, die 802.3at (PoE+, bis etwa 30 W an der Quelle) oder 802.3bt (4-Pair, höhere Leistung) benötigt, steckt an einem Port, der nur 802.3af liefert.
- **Lange oder minderwertige Kabel** erhöhen den Spannungsabfall.

### Werkzeuge

Kabeltester und **Zertifizierer** (Verdrahtungsplan, Länge, NEXT, bestanden oder nicht bestanden gemäß Kategorie), **Toner und Probe** (Leitungssucher) zum Verfolgen von Kabeln, **Time-Domain Reflectometer (TDR)** zur Entfernungsbestimmung einer Störstelle, **Optical TDR (OTDR)** für Glasfaser, **Lichtleistungs-Messgeräte** und **Glasfasermikroskope**, **Loopback-Stecker** sowie die integrierte Kabeldiagnose des Switches.

### Eine Layer-1-Checkliste

Vor tiefergehenden Tests: Link-LED und Port-Status prüfen; beide Stecker neu einstecken; ein bekanntermaßen funktionierendes Patchkabel testen; einen anderen Switch-Port ausprobieren; Geschwindigkeit und Duplex prüfen; Fehlerzähler auslesen und zurücksetzen; bei Glasfaser beide Stecker inspizieren und reinigen sowie übereinstimmende Transceiver-Typen bestätigen. Diese Prüfungen dauern Minuten und lösen einen Großteil der physischen Probleme.

## So funktioniert es in der Praxis

Die Untersuchung des Technikers:

1. **Schnittstellenzähler** auf den drei PC-Ports:

```
switch# show interfaces GigabitEthernet1/0/14 counters errors
Port    Align-Err  FCS-Err  Xmit-Err  Rcv-Err  UnderSize
Gi1/0/14     212     4180         0     4392        37
switch# show logging | include 1/0/14
%LINK-3-UPDOWN: Interface GigabitEthernet1/0/14, changed state to down
%LINK-3-UPDOWN: Interface GigabitEthernet1/0/14, changed state to up
```

Hohe FCS-Fehler und Link Flaps auf allen drei Ports, die in derselben Kabelrinne liegen.

2. **Kabelweg abgehen**: Die Rinne verläuft nun über 8 Meter direkt neben dem Stromkabel des neuen Förderbandmotors. Die Kabel sind ungeschirmte Cat-5e-Leitungen.
3. **Messen**: Ein Kabelzertifizierer zeigt auf zwei der drei Strecken fehlgeschlagene NEXT-Werte. Ein TDR-Test auf der dritten Strecke lokalisiert einen Fehler bei 63 m, wo ein Gabelstapler die Kabelrinne gequetscht hat.
4. **Beheben**: Die Kabel in eine eigene Rinne mit mindestens 30 cm Abstand zur Motorstromleitung umverlegen, die beschädigte Strecke durch Cat 6A ersetzen, beide Enden nach T568B neu auflegen und alle drei Strecken erneut zertifizieren.
5. **Kamera**: `show power inline` zeigt, dass der Port 15,4 W liefert (Klasse 802.3af), die Kamera aber PoE+ mit rund 25 W benötigt. Der Port wird auf einen PoE+-fähigen Switch umgelegt.

```
switch# show power inline GigabitEthernet1/0/22
Interface Admin  Oper   Power  Device  Class  Max
Gi1/0/22  auto   faulty 0.0    n/a     n/a    15.4
```

6. **Prüfen**: Zähler zurückgesetzt, nach einem vollen Arbeitstag keine neuen Fehler, Kamera liefert Bild.

## Häufige Fehler

- **Switches tauschen, bevor Kabel getestet wurden.** Die meisten flappenden Links sind Kabel- oder Steckerprobleme.
- **Alte Zählerstände ignorieren.** Setzen Sie sie zurück und messen Sie neue Fehler.
- **Datenkabel direkt neben Stromkabeln oder Motoren verlegen.** Halten Sie Abstand ein oder nutzen Sie sauber geerdete geschirmte Kabel.
- **Glasfaser nicht reinigen.** Ein verschmutzter Stecker sieht unauffällig aus und fällt dennoch aus. Zuerst prüfen und reinigen.
- **Gemischte Transceiver-Typen.** Beide Enden einer Glasfaserverbindung müssen zueinander passende Optiken und Fasertypen verwenden.
- **Unterdimensionierte PoE-Ports.** Prüfen Sie die Geräteklasse und den PoE-Standard des Ports.
- **Patchkabel und Endgeräteseite vergessen.** Techniker messen häufig nur die fest verlegte Strecke in der Wand und übersehen die kurzen Patchkabel sowie die Netzwerkkarte des Endgeräts. Testen Sie den gesamten Kanal vom Switch-Port bis zum Gerät und tauschen Sie zuerst die Patchkabel, da diese am häufigsten ausfallen.

## Prüfungsschwerpunkt

- Schnittstellenstatus und Zähler auswerten: CRC, Runts, Giants, Late Collisions, Drops, Flaps.
- Kupferprobleme erkennen: Kategorie- und Längengrenzen, Dämpfung, Übersprechen, EMI, falsche Belegung, Beschädigung.
- Glasfaserprobleme erkennen: verschmutzte Stecker, Biegeradius, vertauschtes TX/RX, unpassende Transceiver und Fasertypen.
- PoE-Budget- und Standard-Abweichungen diagnostizieren.
- Das passende Werkzeug wählen: Zertifizierer, Tester, Toner, TDR, OTDR, Lichtleistungs-Messgerät.

## Zusammenfassung

- Layer-1-Probleme zeigen sich durch flappende Links, niedrige Geschwindigkeiten und Fehlerzähler.
- Kupfer fällt durch Länge, Kategorie, Übersprechen, Störungen und schlechte Stecker aus.
- Glasfaser fällt durch Schmutz, enge Biegungen, vertauschte Fasern und unpassende Optiken aus.
- PoE-Probleme entstehen durch Budgets und Standards.
- Messen Sie mit dem richtigen Werkzeug, bevor Sie Hardware austauschen.
