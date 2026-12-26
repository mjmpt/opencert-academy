---
id: aplus-l-1-2.8
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-2.8]
lang: de
title: "Netzwerkwerkzeuge: Kabeltester, Tongeneratoren, Crimpzangen, WLAN-Analyzer und Befehlszeilenprüfungen"
summary: "Welche Handwerkzeuge und Software-Tools Technikerinnen und Techniker verwenden, um Netzwerkverkabelungen aufzubauen und zu prüfen sowie Konnektivitätsprobleme zu diagnostizieren, und wie Sie diese in einer logischen Reihenfolge einsetzen."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ping
    title: "ping (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["ping"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/tracert
    title: "tracert (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["tracert"]
  - url: https://www.ieee802.org/3/
    title: "IEEE 802.3 Ethernet Working Group"
    checked: 2026-11-24
    expect: ["ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Ein Büro wird umgestaltet. Die Haustechnik hat Schreibtische verschoben, und nun sind sechs Wanddosen tot, zwei arbeiten nur mit 100 Mbit/s, und niemand weiß, welcher Patchpanel-Port zu welcher Dose führt. Der PC einer Benutzerin stellt zwar eine Verbindung her, kann aber nichts laden. Ihr Werkzeugkoffer enthält eine Crimpzange, ein Auflegewerkzeug (Punchdown-Tool), einen Kabeltester, einen Tongenerator samt Empfänger, einen Loopback-Stecker, eine WLAN-Analyzer-App und einen Laptop. Diese Lektion zeigt, welches Werkzeug für welches Problem geeignet ist.
:::

## Was Sie wissen müssen

### Werkzeuge für die Kabelkonfektionierung

- **Crimpzange**: befestigt RJ45-Stecker (8P8C) an den Enden von Twisted-Pair-Patchkabeln. Wird zusammen mit einem **Abisolierwerkzeug** verwendet, um den Außenmantel zu entfernen, ohne die Adern anzuschneiden.
- **Auflegewerkzeug (Punchdown-Tool)**: drückt Adern in die Schneidklemmkontakte (IDC) von Patchpanels und Keystone-Modulen und schneidet den Überstand ab. Verwenden Sie die passende Klinge (110 oder Krone).
- **Belegungsstandards**: T568A und T568B legen die Farbreihenfolge fest. Verwenden Sie für ein Straight-Through-Kabel an beiden Enden denselben Standard. Die meisten Installationen nutzen T568B.

### Prüfwerkzeuge

- **Kabeltester**: prüft Durchgang und Adernbelegung (Wire Map) und erkennt Unterbrechungen, Kurzschlüsse, getrennte Paare (Split Pairs) und gekreuzte Paare. Erweiterte **Zertifizierer** messen außerdem Länge, Dämpfung und Übersprechen, um zu bestätigen, dass eine Strecke eine Kategorienorm erfüllt (Cat 5e, 6, 6A).
- **Tongenerator und Empfänger (Toner and Probe)**: Sie klemmen den Generator an ein Kabelende und verfolgen den Ton am anderen Ende mit der Prüfsonde, beispielsweise um herauszufinden, welcher Patchpanel-Port zu einer Dose gehört.
- **Loopback-Stecker**: verbindet die Sende-Pins eines Ports direkt mit seinen Empfangs-Pins, sodass Sie eine Netzwerkkarte oder einen Switch-Port ohne ein zweites Gerät testen können.
- **Network Tap**: kopiert den Datenverkehr einer Leitung zur Analyse, ohne diese zu unterbrechen.
- **WLAN-Analyzer**: eine App oder ein Gerät, das benachbarte Netzwerke, Kanäle, Signalstärke und Störungen anzeigt.
- **Multimeter**: misst Spannung und Durchgang; nützlich für Stromversorgungen und einfache Kabelprüfungen.

### Software- und Befehlszeilenwerkzeuge

| Werkzeug | Plattform | Aussagekraft |
|---|---|---|
| `ipconfig /all` | Windows | IP-Adresse, Gateway, DNS, DHCP-Status |
| `ip addr`, `ip route` | Linux | Schnittstellen, Adressen, Routen |
| `ping` | Alle | Erreichbarkeit und Umlaufzeit |
| `tracert` / `traceroute` | Windows / Linux, macOS | Der Pfad (Hops) zu einem Ziel |
| `pathping` | Windows | Pfad plus Paketverlust pro Hop |
| `nslookup` | Alle | DNS-Auflösung |
| `netstat` | Windows, Linux | Verbindungen und lauschende Ports |
| `Test-NetConnection` | Windows PowerShell | Ping-, TCP-Port- und Routen-Tests |

### Eine logische Reihenfolge

Arbeiten Sie sich von der physikalischen Schicht nach oben vor:

1. Link-LEDs an der Netzwerkkarte und am Switch-Port prüfen.
2. Die Kabelstrecke testen (Belegung, Länge).
3. Die IP-Konfiguration überprüfen.
4. Das Gateway anpingen, danach eine externe IP, anschließend einen Namen.
5. Die Route verfolgen, wenn entfernte Standorte fehlschlagen.

### Geschwindigkeitsprobleme bei 100 Mbit/s

Eine Verbindung, die 100 Mbit/s statt 1 Gbit/s aushandelt, hat häufig ein beschädigtes Adernpaar, da 100BASE-TX zwei Paare nutzt, während 1000BASE-T alle vier benötigt. Ein Kabeltester zeigt an, welches Paar unterbrochen ist.

### Kabelkategorien und Grenzwerte

Twisted-Pair-Kupferkabel werden nach **Kategorie** eingestuft. Cat 5e unterstützt 1 Gbit/s. Cat 6 unterstützt 1 Gbit/s sowie 10 Gbit/s über kurze Strecken (etwa 55 m). Cat 6A unterstützt 10 Gbit/s bis 100 m. Die standardmäßige Maximallänge für einen Kupfer-Ethernet-Kanal beträgt 100 m, einschließlich der Patchkabel an beiden Enden. **Plenum-zertifiziertes** Kabel besitzt einen Mantel, der weniger giftigen Rauch erzeugt und in vielen Bauvorschriften für luftführende Zwischendecken vorgeschrieben ist. **Geschirmtes** Kabel (STP) hilft in der Nähe starker elektrischer Störquellen wie Motoren oder Vorschaltgeräten von Leuchtstofflampen, muss jedoch ordnungsgemäß geerdet werden. Ein Tester, der nur die Adernbelegung prüft, kann nicht feststellen, ob eine Strecke 10 Gbit/s trägt; dafür brauchen Sie einen Zertifizierer, der die Leitung gegen die Leistungsgrenzwerte der Kategorie misst. Wenn eine Strecke die Zertifizierung nicht besteht, zeigt der Bericht, welcher Test fehlgeschlagen ist und in welcher Entfernung, was Ihnen zeigt, wo Sie suchen müssen.

### Werkzeuge für Glasfaser

Glasfaserverbindungen erfordern andere Werkzeuge. Ein **Visual Fault Locator** leuchtet mit einem roten Laser in die Faser, um Brüche und schlechte Stecker sichtbar zu machen. Ein **optisches Leistungsmessgerät** misst den empfangenen Lichtpegel. Lassen Sie Staubschutzkappen stets auf Glasfasersteckern und reinigen Sie diese vor dem Anschließen mit dem passenden Reinigungswerkzeug, da Schmutz auf einer Steckerendfläche eine der häufigsten Ursachen für Ausfälle von Glasfaserstrecken ist.

## So funktioniert es in der Praxis

**Herausfinden, welcher Port welcher ist.** Stecken Sie den Tongenerator in Wanddose 3B-12, gehen Sie zum Patchpanel und fahren Sie mit der Sonde an den Ports entlang, bis ein lauter Ton erklingt. Beschriften Sie beide Enden und aktualisieren Sie den Portplan.

**Tote Dosen.** Prüfen Sie jede Strecke mit dem Kabeltester. Ergebnisse:

```text
Jack 3B-14: wire map OK, length 38 m        -> patch cable at switch missing
Jack 3B-15: open on pin 7, 8                -> re-punch at panel
Jack 3B-16: split pair 3/6                  -> re-terminate jack in T568B order
```

Legen Sie die Adern mit dem Auflegewerkzeug neu auf, testen Sie erneut und bestätigen Sie 1 Gbit/s am PC:

```text
PS> Get-NetAdapter | Select Name, LinkSpeed
Ethernet  1 Gbps
```

**PC verbindet sich, lädt aber nichts.** Nutzen Sie die Befehlszeilenwerkzeuge der Reihe nach:

```text
C:\> ipconfig /all          -> 10.0.5.88, gateway 10.0.5.1, DNS 10.0.5.10
C:\> ping 10.0.5.1          -> replies
C:\> ping 1.1.1.1           -> replies
C:\> nslookup example.com   -> "DNS request timed out"
```

Das Netzwerk funktioniert, aber DNS schlägt fehl. Auf dem PC ist ein manuell eingetragener DNS-Server konfiguriert, der nicht mehr existiert. Stellen Sie DNS wieder auf automatisch (DHCP) und testen Sie erneut.

**Langsames WLAN in einer Ecke.** Ein WLAN-Analyzer zeigt dort ein Signal des Access Points von -78 dBm und ein Nachbarnetzwerk auf demselben Kanal. Versetzen Sie den Access Point oder ergänzen Sie einen weiteren, und ändern Sie den Kanal.

Wählen Sie das Werkzeug passend zur nächsten Frage. Tongenerator und Empfänger identifizieren eine Kabelstrecke, beweisen aber nicht, dass sie korrekt aufgelegt ist. Ein einfacher Kabeltester kann Fehler in der Adernbelegung aufdecken, zertifiziert jedoch nicht die Leistung für eine bestimmte Kategorie. Ein Loopback-Stecker kann helfen, Port oder Netzwerkkarte vom restlichen Pfad abzugrenzen. Er zeigt nicht, ob ein entfernter Switch oder Dienst funktioniert. Ein WLAN-Analyzer beschreibt die Funkumgebung an seinem Messort. Eine fehlerhafte Kupferterminierung am Schreibtisch kann er nicht diagnostizieren. Notieren Sie Werkzeug und genaues Ergebnis, damit eine andere Fachkraft die Prüfung wiederholen kann.

### Diagnoseübung: tote Dose oder Namensdienst?

Im Ticket zur Büro-Neuordnung meldet eine Benutzerin, dass der PC eine Verbindung herstellt, die Inventarwebsite aber nicht lädt. Sie erfassen:

| Prüfung | Ergebnis |
|---|---|
| Link-LEDs an Netzwerkkarte und Switch | Ein |
| Kabeltester an der Wandstrecke | Adernbelegung OK, 38 m |
| `ipconfig /all` | 10.0.5.88, Gateway 10.0.5.1, DNS 10.0.5.10 |
| `ping 10.0.5.1` | Antworten |
| `ping 1.1.1.1` | Antworten |
| `nslookup inventory.example` | DNS request timed out |
| Derselbe Name von einem nahen PC | Wird aufgelöst |

Die physische Strecke besteht die einfache Prüfung der Adernbelegung, und der PC erreicht Gateway sowie externe IP-Adresse. Das zertifiziert weder die Kabelkategorie noch prüft es die Inventaranwendung. Die Belege sprechen aber gegen eine vollständig tote Dose. Der Fehler liegt bei der Namensabfrage, während ein PC in der Nähe erfolgreich ist. Vergleichen Sie DNS-Server und lokale Konfiguration beider PCs. Ist der DNS-Wert dieses PCs veraltet, stellen Sie die genehmigte Konfiguration wieder her und wiederholen die Abfrage. Legen Sie eine bestandene Strecke nicht erneut auf und tauschen Sie nicht zuerst den Switch wegen eines DNS-Timeouts.

Sobald der Name aufgelöst wird, testen Sie die Inventarwebsite selbst. Wird die Adresse aufgelöst, aber die Anwendung scheitert weiterhin, notieren Sie die zurückgegebene Adresse und den genauen Anwendungsfehler. Prüfen Sie dann die Erreichbarkeit des Dienstes. Ein erfolgreicher `ping` beweist nicht, dass der Anwendungsport verfügbar ist. Ein fehlgeschlagener Ping allein beweist ebenfalls keinen Ausfall, da ICMP blockiert sein kann. Verwenden Sie für den nächsten Schritt ein Werkzeug, das den benötigten Dienst und das Protokoll prüft. Halten Sie die Reihenfolge ein: physischer Pfad, lokale Konfiguration, Gateway, externe Erreichbarkeit, Namensauflösung und anschließend der Dienst.

Vergleichen Sie bei den beiden langsamen Arbeitsplätzen mit 100 Mbps die physischen Testergebnisse mit einem funktionierenden Platz. Eine einfache Adernprüfung erkennt ein offenes oder getrenntes Paar. Beheben Sie nur den gefundenen Fehler, verwenden Sie an beiden Enden denselben T568-Standard und testen Sie erneut. Prüfen Sie anschließend die ausgehandelte Verbindungsgeschwindigkeit am Endgerät. Meldet der Tester eine korrekte Belegung, bleibt die Verbindung aber langsam, reicht der Test möglicherweise nicht zur Erkennung des Leistungsproblems. Verwenden Sie einen passenden Zertifizierungstest oder prüfen Sie weitere Komponenten der Strecke, bevor Sie Teile auf Verdacht austauschen.

:::predict Der PC besteht die Adernprüfung der Wandstrecke, antwortet auf Gateway- und externe IP-Pings, aber seine Namensabfrage läuft in einen Timeout, während ein naher PC denselben Namen auflöst. Welcher Vergleich ist als Nächstes am nützlichsten, und was lässt sich aus dem Kabeltest nicht ableiten?
Vergleichen Sie die DNS-Konfiguration des betroffenen PCs mit der des funktionierenden PCs in der Nähe. Eine bestandene einfache Adernprüfung zertifiziert weder die Leistung der Kabelkategorie noch erklärt sie einen DNS-Timeout.
:::

```oca-lab
{
  "id": "aplus-l-1-2-8-layered-fault-isolation",
  "type": "branch",
  "title": "Belegen vom Wandanschluss folgen",
  "prompt": "Wählen Sie anhand der erfassten Ergebnisse den nächsten Schritt zur Fehlersuche.",
  "trademark": "Originale Diagnoseübung. Windows ist eine Marke der Microsoft Corporation. OpenCert Academy ist unabhängig von Microsoft.",
  "start": "physical",
  "nodes": {
    "physical": {
      "prompt": "Die Link-LEDs leuchten und der Kabeltester meldet eine korrekte Adernbelegung. Der PC hat ein Gateway und erreicht eine externe IP per Ping, aber eine Namensabfrage läuft in einen Timeout. Was vergleichen Sie als Nächstes?",
      "choices": [
        {"label": "DNS-Konfiguration dieses PCs mit einem funktionierenden PC in der Nähe vergleichen.", "verdict": "best", "outcome": "Der Fehler liegt bei der Namensauflösung.", "explain": "Pfad- und IP-Erreichbarkeitstests waren erfolgreich. Vergleichen Sie die Resolver-Einstellungen, bevor Sie Verkabelung oder Website-Eintrag ändern."},
        {"label": "Wandkabel und Switch sofort austauschen.", "verdict": "avoid", "outcome": "Die Belege grenzen keinen physischen Fehler ein.", "explain": "Der Tester meldete eine korrekte Adernbelegung, und der PC erreichte Gateway und externe IP. Das zertifiziert nicht die Kabelleistung, rechtfertigt aber keinen Austausch des Pfads vor einer DNS-Prüfung."}
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Zu weites Aufdrehen der Adern am Stecker.** Dies verursacht Übersprechen und lässt die Zertifizierung scheitern. Behalten Sie die Verdrillung so nah wie möglich an der Kontaktstelle bei.
- **Mischen von T568A und T568B an den beiden Enden** eines Kabels, das als Straight-Through gedacht ist.
- **Einen Dienst allein anhand von Ping beurteilen.** Viele Firewalls blockieren ICMP; ein fehlgeschlagener Ping bedeutet nicht immer, dass der Host ausgefallen ist.
- **Die physikalische Schicht überspringen.** Prüfen Sie LEDs und Kabel, bevor Sie Einstellungen ändern.
- **Fehlende Beschriftung.** Jedes verfolgte Kabel sollte am Ende an beiden Enden beschriftet sein.
:::

:::exam-lens Prüfungsschwerpunkt
- Das richtige Werkzeug wählen: Crimpzange, Abisolierwerkzeug, Auflegewerkzeug, Kabeltester, Tongenerator und Empfänger, Loopback-Stecker, Tap, WLAN-Analyzer.
- Befehlszeilenwerkzeuge einsetzen, um ein Problem Schicht für Schicht einzugrenzen.
- Fehler in der Adernbelegung und Symptome bei der Geschwindigkeitsaushandlung erkennen.
- Die Standards T568A und T568B beim Auflegen und Crimpen anwenden.
:::

## Zusammenfassung

- Crimpzangen und Auflegewerkzeuge erstellen Verbindungen; Tester und Zertifizierer prüfen sie.
- Tongenerator und Empfänger verfolgen unbeschriftete Leitungen.
- Loopback-Stecker testen Ports ohne ein zweites Gerät.
- Arbeiten Sie sich von Link-LEDs über IP-Einstellungen zu Ping, DNS und Routenverfolgung vor.
- Beschriften Sie alles, was Sie verfolgen oder reparieren.
