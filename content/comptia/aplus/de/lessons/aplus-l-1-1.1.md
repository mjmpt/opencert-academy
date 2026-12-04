---
id: aplus-l-1-1.1
exam: aplus
lang: de
title: "Laptop-Hardware: Komponenten sicher austauschen und aufrüsten"
summary: "So tauschen Sie Akkus, Arbeitsspeicher, Speicherlaufwerke, Tastaturen und WLAN-Karten in Laptops aus, planen die Arbeit und erkennen, welche Teile bei modernen, dünnen Geräten vor Ort ersetzt werden können."
---

## Szenario

Ein Ticket aus dem Vertrieb geht ein: „Der Laptop ist langsam und der Akku hält nur 40 Minuten.“ Das Gerät ist ein drei Jahre alter 14-Zoll-Business-Laptop mit 8 GB RAM und einem NVMe-Laufwerk mit 256 GB, das zu 95 Prozent gefüllt ist. Die Führungskraft möchte das Problem bis Freitag vor einer Fachmesse beheben lassen und fragt, ob Sie das Gerät einfach aufrüsten können, statt ein neues zu bestellen. Sie müssen entscheiden, welche Teile sich austauschen lassen, in welcher Reihenfolge Sie vorgehen und was Sie vor dem Öffnen des Gehäuses prüfen.

## Was Sie wissen müssen

### Planen Sie, bevor Sie das Gehäuse öffnen

Laptops sind dicht gebaut und lassen sich leicht beschädigen. Prüfen Sie vor jeder Reparatur das genaue Modell und suchen Sie im Servicehandbuch des Herstellers nach. Darin steht, welche Teile vom Kunden ausgetauscht werden dürfen (Customer Replaceable Units, CRUs), für welche ein Techniker benötigt wird (Field Replaceable Units, FRUs) und welche auf der Platine verlötet sind. Bei vielen dünnen Laptops sind der Arbeitsspeicher verlötet und der Akku an der Handballenauflage verklebt. Dann kann es richtig sein, nur das Laufwerk auszutauschen. Notieren Sie die Seriennummer und den Garantiestatus: Das Öffnen eines Geräts kann manche Garantien ungültig machen. Der Hersteller tauscht einen abgenutzten Akku möglicherweise kostenlos aus.

Sichern Sie zuerst die Daten des Benutzers, auch wenn Sie nur den Arbeitsspeicher aufrüsten. Ein abgerutschter Schraubendreher kann das Laufwerk oder die Platine beschädigen.

### Elektrostatische Entladung und Stromversorgung

Statische Aufladung Ihres Körpers kann Bauteile zerstören, ohne dass ein sichtbarer Funke entsteht. Tragen Sie ein Antistatik-Armband, das mit einem Erdungspunkt verbunden ist, arbeiten Sie auf einer Antistatikmatte und lassen Sie Teile bis zum Einbau in ihren Antistatikbeuteln. Fahren Sie den Laptop vollständig herunter, statt ihn nur in den Ruhezustand zu versetzen, ziehen Sie das Netzteil ab und trennen Sie, sofern das Handbuch es vorgibt, den internen Akkuanschluss, bevor Sie die Platine berühren. Bei einigen Modellen gibt es dafür im Firmware-Setup eine Option zum Trennen des Akkus.

### Akkus

Laptop-Akkus sind Lithium-Ionen-Akkus. Ihre Kapazität nimmt mit den Ladezyklen ab. Anzeichen für Verschleiß sind eine kurze Laufzeit, ein plötzliches Abschalten bei 20 bis 30 Prozent Ladung und ein aufgeblähter Akku, der das Touchpad oder die Bodenabdeckung anhebt. Ein aufgeblähter Akku ist ein Sicherheitsrisiko: Nehmen Sie das Gerät außer Betrieb, durchstechen oder verbiegen Sie den Akku nicht und lagern Sie ihn bis zum Recycling in einem feuerfesten Behälter. Verwenden Sie immer das Ersatzteil des Herstellers, denn Akkuspannung, Anschluss und Firmware-Kommunikation unterscheiden sich je nach Modell.

Viele aktuelle Laptops werden über USB-C mit **USB Power Delivery (USB PD)** geladen. Ladegerät und Laptop handeln Spannung und Stromstärke miteinander aus. Ein Ladegerät für Mobiltelefone mit geringer Leistung kann den Laptop zwar eingeschaltet halten, ihn unter Last aber nicht laden. Benutzer melden das dann als „Akku wird nicht geladen“.

### Arbeitsspeicher

Laptop-Arbeitsspeicher verwendet den kleinen **SODIMM**-Formfaktor. Bei neueren, dünnen Geräten ist **LPDDR**-Speicher auf der Platine verlötet oder ein kompaktes **CAMM**-Modul verbaut. Prüfen Sie vor dem Kauf den Speichertyp (DDR4 oder DDR5), die Anzahl der Steckplätze, die maximal unterstützte Kapazität und ob bereits ein Steckplatz belegt ist. Ein passendes Modulpaar ermöglicht Dual-Channel-Leistung. Windows 11 benötigt mindestens 4 GB, aber für den geschäftlichen Einsatz sind heute 16 GB ein realistischer Mindestwert.

### Speicherlaufwerke

Moderne Laptops verwenden **M.2**-Solid-State-Laufwerke. M.2 bezeichnet den Formfaktor. Das Laufwerk kann das NVMe-Protokoll über PCIe oder das ältere SATA-Protokoll verwenden. Manche Steckplätze unterstützen nur eines davon. Prüfen Sie die Kerbe (M-Key oder B+M-Key) und den Längencode, zum Beispiel 2280 (22 mm breit, 80 mm lang). Ältere Laptops haben 2,5-Zoll-SATA-Schächte. Wenn Sie das Systemlaufwerk austauschen, klonen Sie entweder das alte Laufwerk oder installieren Sie das Betriebssystem neu und stellen Sie die Daten wieder her.

### Weitere Komponenten

- **Tastatur und Touchpad**: Bei dünnen Modellen sind sie oft Teil des Obergehäuses. Ein „Tastaturaustausch“ kann deshalb den Austausch der gesamten Handballenauflage bedeuten.
- **WLAN-Karte**: Eine M.2-2230-Karte mit Antennenkabeln. Markieren Sie vor dem Ausbau, welches Kabel zu welchem Anschluss gehört, häufig Main und Aux.
- **Biometrie**: Fingerabdruckleser und IR-Kameras für Windows Hello sind über kleine Flachbandkabel angeschlossen, die leicht reißen.
- **Near Field Communication (NFC)** und Smartcard-Lesegeräte kommen in Business-Modellen vor. Nach einem Austausch benötigen sie möglicherweise Treiber.

### Vergleich: Welche Teile lassen sich normalerweise austauschen?

| Komponente | Typischer dünner Laptop | Typischer Business- oder Gaming-Laptop |
|---|---|---|
| Akku | Intern, verschraubt oder verklebt | Intern, verschraubt, manchmal extern |
| Arbeitsspeicher | LPDDR verlötet | Ein oder zwei SODIMM-Steckplätze |
| Speicherlaufwerk | Ein M.2-Steckplatz | Ein oder zwei M.2-Steckplätze, manchmal ein 2,5-Zoll-Schacht |
| WLAN-Karte | Oft verlötet | M.2-2230-Karte |
| Tastatur | Teil des Obergehäuses | Bei manchen Modellen ein separates Teil |

## So funktioniert es in der Praxis

Für den Laptop aus dem Vertrieb sieht der Plan so aus:

```text
1. Garantie und Servicehandbuch für Modell XYZ 14 Gen 3 prüfen
   -> Akku: CRU, Arbeitsspeicher: 1 SODIMM-Steckplatz + 8 GB verlötet, SSD: M.2 2280 NVMe
2. Akku-Bericht erstellen und Verschleiß bestätigen:
   powercfg /batteryreport /output C:\temp\battery.html
   -> Auslegungskapazität 57.000 mWh, volle Ladekapazität 21.400 mWh (37 Prozent)
3. Benutzerdaten auf die Dateifreigabe sichern
4. Herunterfahren, Netzteil abziehen, internen Akku im Firmware-Setup deaktivieren
5. Antistatik-Armband anlegen; Schrauben der Bodenabdeckung entfernen (zwei verschiedene Längen beachten)
6. Akku austauschen, 8 GB SODIMM einsetzen (gleicher DDR-Typ und gleiche Geschwindigkeit), SSD durch 1 TB NVMe ersetzen
7. Zusammenbauen, starten und im Task-Manager unter Leistung > Arbeitsspeicher 16 GB bestätigen
8. Abbild wiederherstellen oder Betriebssystem neu installieren und anschließend Daten wiederherstellen
9. Akku-Bericht erneut erstellen und die neue volle Ladekapazität im Ticket notieren
```

Der Akku-Bericht ist ein integriertes Windows-Tool. Er zeigt die Auslegungskapazität, die aktuelle volle Ladekapazität und die letzte Nutzung. Damit erhalten Sie Nachweise für das Ticket und einen Garantieanspruch.

Dokumentieren Sie die ausgetauschten Teile, die Teilenummern und die Entsorgung der alten Teile. Lithium-Akkus gehören ins Akku-Recycling und nicht in den Restmüll.

## Häufige Fehler

- **Arbeitsspeicher kaufen, bevor Sie die Platine geprüft haben.** Ein DDR5-Modul passt nicht in einen DDR4-Steckplatz, und manche Laptops haben überhaupt keinen Steckplatz. Prüfen Sie zuerst das Servicehandbuch.
- **Einen magnetischen Schraubendreher in der Nähe des Laufwerks verwenden oder lose Schrauben im Gehäuse liegen lassen.** Eine lose Schraube kann einen Kurzschluss auf der Platine verursachen. Verwenden Sie eine Teileablage und eine Schraubenübersicht.
- **Flachbandkabel gerade herausziehen.** Die meisten haben eine kleine Verriegelung (ZIF-Anschluss), die zuerst angehoben werden muss.
- **Antennenkabel verwechseln.** Vertauschte oder lose Kabel verursachen einen schwachen WLAN-Empfang, der wie ein Routerproblem wirkt.
- **Einen aufgeblähten Akku ignorieren.** Er kann Feuer fangen. Nehmen Sie das Gerät sofort außer Betrieb und führen Sie den Akku ordnungsgemäß dem Recycling zu.
- **BitLocker vergessen.** Ein Austausch der Platine oder Änderungen an den Firmware-Einstellungen können eine BitLocker-Wiederherstellungsabfrage auslösen. Halten Sie den Wiederherstellungsschlüssel bereit, bevor Sie beginnen.

## Prüfungsschwerpunkt

- Wählen Sie das passende Ersatzteil für einen Laptop: Akku, SODIMM-Arbeitsspeicher, M.2- oder 2,5-Zoll-Speicherlaufwerk, WLAN-Karte oder Tastatur.
- Kennen Sie die Sicherheitsmaßnahmen: ausschalten, Netzteil abziehen, Akku trennen und ESD-Schutz verwenden.
- Erkennen Sie physische Datenschutz- und Sicherheitskomponenten wie biometrische Lesegeräte und NFC.
- Entscheiden Sie, wann eine Komponente verlötet ist und stattdessen ein anderes Teil oder ein neues Gerät benötigt wird.
- Erklären Sie die Grundlagen des Ladens mit USB-C Power Delivery und warum ein Ladegerät mit geringer Leistung Probleme verursacht.

## Zusammenfassung

- Prüfen Sie vor dem Öffnen eines Laptops das Servicehandbuch des Modells, die Garantie und den BitLocker-Status.
- Verwenden Sie ESD-Schutz und trennen Sie die Stromversorgung einschließlich des internen Akkus, bevor Sie arbeiten.
- Laptop-Arbeitsspeicher ist ein SODIMM-Modul oder verlöteter LPDDR-Speicher. Speicherlaufwerke sind meist M.2 (NVMe oder SATA).
- Aufgeblähte Akkus sind eine Brandgefahr und müssen ausgebaut und recycelt werden.
- Belegen Sie den Akkuverschleiß mit `powercfg /batteryreport`.
- Notieren Sie Teilenummern, Änderungen und Entsorgung im Ticket.
