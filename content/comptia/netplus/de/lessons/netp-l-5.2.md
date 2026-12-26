---
id: netp-l-5.2
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-5.2]
lang: de
title: "Fehlerbehebung bei Verkabelung und physischen Schnittstellen"
summary: "Wie Sie Layer-1-Probleme finden und beheben: Kabelfehler und Kategorien, Dämpfung, Übersprechen und Störungen, Glasfaserprobleme, Transceiver-Fehlpaarungen, Schnittstellenzähler (CRC, Runts, Giants), PoE-Probleme und Port-Status."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/3/
    title: "IEEE 802.3 Ethernet Working Group"
    checked: 2026-11-24
    expect: ["ethernet"]
  - url: https://standards.ieee.org/ieee/802.3/10422/
    title: "IEEE 802.3 Standard for Ethernet"
    checked: 2026-11-24
    expect: ["ethernet"]
  - url: https://www.ieee802.org/3/bt/
    title: "IEEE 802.3bt DTE Power via MDI over 4-Pair (IEEE 802.3 WG)"
    checked: 2026-11-24
    expect: ["4-pair"]
  - url: https://www.man7.org/linux/man-pages/man8/ethtool.8.html
    title: "ethtool(8), Linux manual page"
    checked: 2026-12-23
    expect: ["ethtool"]
  - url: https://man7.org/linux/man-pages/man8/ip.8.html
    title: "ip(8), Linux manual page"
    checked: 2026-12-23
    expect: ["statistics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Arbeitsplatz fällt auf 100 Mbit/s Half-Duplex mit steigenden CRC-Fehlern zurück
Ein Lagerbüro meldet, dass drei PCs nahe der Laderampe tagsüber ständig die Netzwerkverbindung verlieren und eine neue Sicherheitskamera an der Rampenwand überhaupt nicht mit Strom versorgt wird. Der Switch zeigt, dass die Ports der PCs fortlaufend hoch- und herunterfahren. Der Lagerleiter sagt, die Kabel hätten jahrelang problemlos funktioniert, doch letzten Monat wurden Gabelstapler verlegt und ein neuer Förderbandmotor installiert. Der Techniker vermutet physische Probleme und muss dies nachweisen.
:::

## Unterbrechungen, Kurzschlüsse, Dämpfung, Duplex-Konflikte und Übersprechen erkennen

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

```oca-lab
{
  "id": "netp-l-5-2-phy-terminal",
  "type": "terminal",
  "title": "Degradierte physische Schnittstelle prüfen",
  "prompt": "Prüfe Linkgeschwindigkeit, Duplexmodus und Fehlerzähler von eth0, um Kabel- oder Duplexprobleme einzugrenzen. Simulierte Ergebnisse. Diese Befehle lesen nur den Schnittstellenstatus und ändern keine Linkeinstellungen.",
  "trademark": "Simuliertes Browser-Lab zu Themen der CompTIA Network+ (N10-009) Prüfung. CompTIA und Network+ sind eingetragene Marken von CompTIA, Inc. OpenCert Academy ist nicht mit CompTIA verbunden.",
  "cwd": "/home/netops",
  "tasks": [
    {
      "id": "ethtool",
      "prompt": "Prüfe ausgehandelte Geschwindigkeit, Duplexmodus und Linkerkennung auf eth0.",
      "hint": "ethtool eth0",
      "accept": [
        "^ethtool\\s+eth0\\s*$"
      ],
      "output": "Settings for eth0:\n  Speed: 100Mb/s\n  Duplex: Half\n  Auto-negotiation: off\n  Link detected: yes",
      "diagnostics": [
        {
          "match": "ping",
          "why": "Prüfe die physischen Linkeinstellungen zuerst mit ethtool eth0, bevor du Layer-3-Pings ausführst."
        }
      ]
    },
    {
      "id": "iplink",
      "prompt": "Prüfe aggregierte RX/TX-Schnittstellenfehler und Kollisionen auf eth0.",
      "hint": "ip -s link show eth0",
      "accept": [
        "^ip\\s+-s\\s+link\\s+show\\s+eth0\\s*$"
      ],
      "output": "2: eth0: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500\n    RX: bytes packets errors dropped missed mcast\n    9482100 10122 412 0 0 0\n    TX: bytes packets errors dropped carrier collsns\n    4819900 9911 0 0 0 289",
      "diagnostics": [
        {
          "match": "^ip\\s+addr",
          "why": "Prüfe die physischen Linkeinstellungen zuerst mit ethtool eth0, bevor du Layer-3-Pings ausführst."
        }
      ]
    }
  ],
  "hostTitle": "netops@phy-lab:~ - bash (SSH)",
  "promptText": "[netops@phy-lab ~]$",
  "envBadge": "RHEL 9 | simulierte schreibgeschützte CLI"
}
```

## Kabeltester, OTDRs, Loopbacks und Schnittstellenzähler einsetzen

Die Untersuchung des Technikers:

1. **Schnittstellenzähler** an den drei PC-Ports:

```
switch# show interfaces GigabitEthernet1/0/14 counters errors
Port    Align-Err  FCS-Err  Xmit-Err  Rcv-Err  UnderSize
Gi1/0/14     212     4180         0     4392        37
switch# show logging | include 1/0/14
%LINK-3-UPDOWN: Interface GigabitEthernet1/0/14, changed state to down
%LINK-3-UPDOWN: Interface GigabitEthernet1/0/14, changed state to up
```

Auf allen drei Ports, die dieselbe Kabeltrasse nutzen, treten viele FCS-Fehler und Link-Flaps auf.

2. **Streckenverlauf prüfen**: Die Trasse verläuft nun über 8 Meter parallel zum Stromkabel des neuen Förderbandmotors. Die Kabel sind ungeschirmte Cat-5e-Kabel.
3. **Testen**: Ein Kabelzertifizierer meldet bei zwei der drei Strecken nicht bestandene NEXT-Werte. Der TDR-Test der dritten Strecke zeigt bei 63 m eine Fehlerstelle, an der ein Gabelstapler die Trasse gequetscht hat.
4. **Beheben**: Die Kabel in einer separaten Trasse mit mindestens 30 cm Abstand zur Stromleitung des Motors verlegen, die beschädigte Strecke durch Cat 6A ersetzen, beide Enden nach T568B neu auflegen und anschließend alle drei Strecken erneut zertifizieren.
5. **Kamera**: `show power inline` zeigt, dass der Port 15.4 W (Klasse 802.3af) liefert. Die Kamera benötigt jedoch PoE+ mit etwa 25 W. Der Port wird auf einen PoE+-fähigen Switch umgelegt.

```
switch# show power inline GigabitEthernet1/0/22
Interface Admin  Oper   Power  Device  Class  Max
Gi1/0/22  auto   faulty 0.0    n/a     n/a    15.4
```

6. **Prüfen**: Zähler zurückgesetzt, nach einem vollen Arbeitstag keine neuen Fehler, Kamera liefert Bild.

Vergleichen Sie stets beide Link-Enden parallel: Geschwindigkeit, Duplex, Auto-Negotiation und optische Empfangsleistung.

Bei einem Linux-Endgerät sind die ersten beiden Prüfungen schreibgeschützt und liefern einen Ausgangswert, bevor jemand Hardware neu steckt oder ersetzt:

```
$ ethtool eth0
Speed: 100Mb/s
Duplex: Half
Auto-negotiation: off
Link detected: yes
$ ip -s link show dev eth0
RX: bytes packets errors dropped missed mcast
   9482100 10122 412 0 0 0
TX: bytes packets errors dropped carrier collsns
   4819900 9911 0 0 0 289
```

Dies ist eine simulierte Ticket-Stichprobe, kein für alle Treiber verbindliches Ausgabeformat. Der Link ist physisch aktiv, aber Half-Duplex und steigende Fehler- und Kollisionszähler sprechen dafür, den Switchport und die gesamte Kabelstrecke zu prüfen. Vergleiche `ethtool eth0` an beiden Enden, wenn auch das andere Endgerät Linux nutzt, und prüfe den ausgehandelten Duplexmodus sowie die Zähler am Switch. Erzwinge nicht nur an einer Seite Full-Duplex als schnelle Lösung: abweichende Einstellungen können weitere Kollisionen verursachen. Wenn beide Seiten korrekt aushandeln und die Fehler weiter steigen, prüfe Patchkabel und Wandstrecke mit einem Zertifizierer und untersuche anschließend die Umgebung auf Schäden oder EMI. Notiere die Ausgangswerte und vergleiche ein neues Zeitintervall, damit alte Summen nicht wie ein aktueller Fehler wirken.

:::predict Was verursacht meist späte Kollisionen und steigende FCS/CRC-Fehler an einem Kupferport?
Ein Duplex-Mismatch (Full vs. Half Duplex) oder physische Kabelschäden beziehungsweise EMI.
:::

:::warning Steigende CRC- oder Input-Error-Zähler auf aktiven Links nie ignorieren
- **Switches tauschen, bevor Kabel getestet wurden.** Die meisten flappenden Links sind Kabel- oder Steckerprobleme.
- **Alte Zählerstände ignorieren.** Setzen Sie sie zurück und messen Sie neue Fehler.
- **Datenkabel direkt neben Stromkabeln oder Motoren verlegen.** Halten Sie Abstand ein oder nutzen Sie sauber geerdete geschirmte Kabel.
- **Glasfaser nicht reinigen.** Ein verschmutzter Stecker sieht unauffällig aus und fällt dennoch aus. Zuerst prüfen und reinigen.
- **Gemischte Transceiver-Typen.** Beide Enden einer Glasfaserverbindung müssen zueinander passende Optiken und Fasertypen verwenden.
- **Unterdimensionierte PoE-Ports.** Prüfen Sie die Geräteklasse und den PoE-Standard des Ports.
- **Patchkabel und Endgeräteseite vergessen.** Techniker messen häufig nur die fest verlegte Strecke in der Wand und übersehen die kurzen Patchkabel sowie die Netzwerkkarte des Endgeräts. Testen Sie den gesamten Kanal vom Switch-Port bis zum Gerät und tauschen Sie zuerst die Patchkabel, da diese am häufigsten ausfallen.
:::

:::exam-lens Physical-Layer-Symptome den passenden Kabeln, Optiken und Testern zuordnen
- Schnittstellenstatus und Zähler auswerten: CRC, Runts, Giants, Late Collisions, Drops, Flaps.
- Kupferprobleme erkennen: Kategorie- und Längengrenzen, Dämpfung, Übersprechen, EMI, falsche Belegung, Beschädigung.
- Glasfaserprobleme erkennen: verschmutzte Stecker, Biegeradius, vertauschtes TX/RX, unpassende Transceiver und Fasertypen.
- PoE-Budget- und Standard-Abweichungen diagnostizieren.
- Das passende Werkzeug wählen: Zertifizierer, Tester, Toner, TDR, OTDR, Lichtleistungs-Messgerät.

Wichtige Punkte:

- Layer-1-Probleme zeigen sich durch flappende Links, niedrige Geschwindigkeiten und Fehlerzähler.
- Kupfer fällt durch Länge, Kategorie, Übersprechen, Störungen und schlechte Stecker aus.
- Glasfaser fällt durch Schmutz, enge Biegungen, vertauschte Fasern und unpassende Optiken aus.
- PoE-Probleme entstehen durch Budgets und Standards.
- Messen Sie mit dem richtigen Werkzeug, bevor Sie Hardware austauschen.
:::
