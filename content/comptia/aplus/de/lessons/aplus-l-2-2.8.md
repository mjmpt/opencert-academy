---
id: aplus-l-2-2.8
exam: aplus
lang: de
title: "Methoden zur Datenvernichtung und Entsorgung"
summary: "So wählen Sie zwischen Löschen, Überschreiben, kryptografischem Löschen, Entmagnetisieren und physischer Zerstörung für Laufwerke und Geräte, wie die Bereinigungsstufen nach NIST SP 800-88 angewendet werden und warum Vernichtungszertifikate und eine lückenlose Nachweiskette wichtig sind."
---

## Szenario

Eine Praxis ersetzt 30 PCs, 4 Laptops, ein NAS mit acht Laufwerken, zwei Multifunktionsdrucker aus einem auslaufenden Leasingvertrag und eine Kiste voller alter USB-Sticks. Einige PCs sollen an eine Schule gespendet werden, die geleasten Drucker gehen an die Leasinggesellschaft zurück und der Rest geht in das Recycling. Auf allen Geräten können Patientendaten liegen. Die Praxisleitung fragt: „Reicht es, sie zu formatieren?“ Das reicht nicht, und die richtige Methode hängt davon ab, was als Nächstes mit dem jeweiligen Gerät geschieht.

## Was Sie wissen müssen

### Warum Löschen und Formatieren nicht ausreichen

Beim **Löschen** einer Datei wird nur ihr Eintrag aus dem Dateisystem entfernt; die Daten bleiben auf dem Datenträger, bis sie überschrieben werden. Eine **Schnellformatierung** legt ein neues leeres Dateisystem an, lässt aber die meisten Daten an Ort und Stelle. Wiederherstellungsprogramme können beides zurückholen. Eine **Standardformatierung (vollständige Formatierung)** unter aktuellem Windows schreibt Nullen auf das Volume, was besser ist, aber Bereiche außerhalb des Volumes sowie Reservebereiche von SSDs nicht erfasst.

### Bereinigungskategorien (NIST SP 800-88)

- **Clear (Bereinigen)**: benutzeradressierbaren Speicher mit logischen Techniken überschreiben (zum Beispiel durch ein vollständiges Überschreiben). Schützt vor einfachen Wiederherstellungswerkzeugen. Geeignet, wenn der Datenträger innerhalb der Organisation bleibt.
- **Purge (Säubern)**: macht die Wiederherstellung selbst mit Labortechniken undurchführbar. Zu den Methoden gehören die integrierten **Secure Erase**-Befehle des Laufwerks, **kryptografisches Löschen (Cryptographic Erase)** (Zerstören des Verschlüsselungsschlüssels eines selbstverschlüsselnden oder mit BitLocker geschützten Laufwerks) und **Entmagnetisieren (Degaussing)** bei magnetischen Datenträgern.
- **Destroy (Zerstören)**: physische Zerstörung (Schreddern, Zerkleinern, Pulverisieren, Verbrennen), sodass der Datenträger nicht wiederverwendet werden kann.

### Methoden nach Datenträgertyp

| Datenträger | Wiederverwendung intern | Verlässt die Organisation | Lebensende |
|---|---|---|---|
| HDD | Überschreiben (Clear) | Secure Erase oder Entmagnetisieren (Purge) | Schreddern, Bohren, Entmagnetisieren und Zerstören |
| SSD / NVMe | Secure Erase oder Crypto Erase | Hersteller-Secure-Erase, Crypto Erase | Auf kleine Partikelgröße schreddern |
| USB-Sticks, SD-Karten | Überschreiben (weniger zuverlässig) | Zerstören | Schreddern |
| Smartphones und Tablets | Werkseinstellung mit aktiver Verschlüsselung | Werkseinstellung (Crypto Erase) | Bei hoher Vertraulichkeit zerstören |
| Drucker und MFPs | Herstellerfunktion zum Überschreiben | Sicheres Löschen durch Hersteller oder Laufwerk ausbauen | Internes Laufwerk zerstören |
| Optische Datenträger | Nicht wiederverwendbar | Schreddern | Schreddern |

**Entmagnetisieren (Degaussing)** nutzt ein starkes Magnetfeld zum Löschen magnetischer Medien; dabei wird in der Regel auch die Funktionsfähigkeit der HDD zerstört. Auf SSDs oder Flash-Speicher funktioniert Entmagnetisieren **nicht**.

Das **Durchbohren** von HDD-Magnetscheiben ist eine verbreitete Methode vor Ort, lässt jedoch Teile der Scheiben intakt; bei hoher Vertraulichkeit sollten Sie schreddern lassen.

### Werkzeuge und Einstellungen zum Überschreiben

- **Windows**: `format X: /fs:NTFS /p:1` schreibt einmal Nullen in jeden Sektor des Volumes; `cipher /w:X:\` überschreibt freien Speicherplatz. Laufwerkshersteller stellen Werkzeuge für Secure Erase bereit, und viele Firmware-Setups enthalten eine Secure-Erase-Option.
- **BitLocker** macht kryptografisches Löschen einfach: Volume und zugehörige Schlüssel löschen und anschließend neu formatieren.
- **Linux**: `blkdiscard` für SSDs und `shred` für Dateien (weniger zuverlässig auf SSDs und Journaling-Dateisystemen).

### Auslagerung und Dokumentation

Entsorgungsdienstleister bieten Abholung, Schreddern vor Ort und Recycling an. Bewahren Sie Folgendes auf:

- Eine **Bestandsliste (Asset-Liste)** mit jedem Gerät und jeder Laufwerksseriennummer.
- **Nachweise der Übergabekette (Chain of Custody)** von der Abholung bis zur Vernichtung.
- Ein **Vernichtungs- oder Bereinigungszertifikat** des Dienstleisters mit Seriennummern, Methode und Datum.
- Recycling gemäß den Vorschriften für Elektroaltgeräte (wie der EU-WEEE-Richtlinie).

### Wesentliche Inhalte einer Datenvernichtungsrichtlinie

Eine kurze Richtlinie beseitigt Unsicherheiten. Sie sollte festlegen, welche Datenklassifizierungen welche Bereinigungsstufe erfordern, wer die Entsorgung genehmigen darf, welche Dienstleister zugelassen sind, welche Aufzeichnungen wie lange aufbewahrt werden müssen und wie Geräte während des Wartens auf die Entsorgung gelagert werden (in einem verschlossenen Käfig oder Schrank, nicht in einem offenen Lagerraum). Sie sollte auch Geräte umfassen, die im Rahmen von Garantie oder Leasing zurückgegeben werden, da diese die Kontrolle der Organisation verlassen. Prüfen Sie die Richtlinie, wenn neue Gerätetypen hinzukommen, etwa Telefone mit eSIMs oder Drucker mit großem internem Speicher, und schulen Sie Techniker einmal pro Jahr darin.

### Ergebnis überprüfen

Überprüfen Sie das Ergebnis nach einer Löschung. Viele Secure-Erase-Werkzeuge erstellen einen Bericht; bewahren Sie ihn zusammen mit dem Asset-Datensatz auf. Machen Sie bei Überschreibungen eine Stichprobe, indem Sie versuchen, das Laufwerk mit einem Wiederherstellungsprogramm auszulesen, das nichts finden sollte. Vergleichen Sie bei einer ausgelagerten Vernichtung das Zertifikat des Dienstleisters mit Ihrer Bestandsliste, bevor Sie das Entsorgungsticket schließen, und haken Sie bei jeder fehlenden Seriennummer nach.

## So funktioniert es in der Praxis

Plan für die Praxis:

```text
30 PCs (BitLocker aktiv):
  - 10 an Schule gespendet: Hersteller-Secure-Erase (Purge), sauberes OS neu installieren, Seriennummern erfassen
  - 20 recycelt: Laufwerke ausbauen, über zertifizierten Anbieter schreddern; Vernichtungszertifikat
4 Laptops (NVMe, BitLocker): interne Neuausgabe -> Crypto Erase + Image neu aufspielen
NAS mit 8 HDDs: Laufwerke vor Ort geschreddert; Anbieterzertifikat listet alle 8 Seriennummern
2 geleaste MFPs: vor Abholung "Secure Data Erase" des Herstellers im Admin-Menü ausführen;
  mit Leasinggesellschaft abstimmen; im Ticket festhalten
USB-Sticks: schreddern
Alle: Asset-Register aktualisieren (Status "disposed", Datum, Methode, Zertifikatsnummer)
```

Auf einem PC, der gespendet werden soll, nach dem Secure Erase:

```text
C:\> diskpart
DISKPART> list disk
DISKPART> select disk 0
DISKPART> clean all      (schreibt Nullen in jeden Sektor; bei großen Laufwerken sehr langsam)
```

`clean all` ist ein Überschreiben auf Clear-Niveau. Bevorzugen Sie bei SSDs das Secure Erase des Laufwerks.

### Auswahl anhand des Risikos

Stellen Sie zwei Fragen: Wie vertraulich sind die Daten, und wohin geht das Gerät? Patientendaten, die die Organisation verlassen, erfordern Purge oder Destroy. Ein Laptop, der innerhalb desselben Teams von einer Person zur nächsten wechselt, benötigt möglicherweise nur Clear und ein neues Image. Halten Sie diese Regeln in einer kurzen Datenvernichtungsrichtlinie fest, damit Techniker nicht im Einzelfall entscheiden müssen.

Bewahren Sie Zertifikate und die Bestandsliste gemeinsam für den in der Richtlinie festgelegten Zeitraum auf.

## Häufige Fehler

- **Schnellformatieren und anschließend spenden.** Die Daten lassen sich leicht wiederherstellen.
- **SSDs entmagnetisieren.** Bei Flash-Speicher bewirkt das nichts.
- **Drucker, Telefone und Netzwerkgeräte vergessen.** Auch diese speichern Daten.
- **Keine Aufzeichnungen auf Seriennummernebene.** Ein Zertifikat ohne Seriennummern beweist wenig.
- **Geräte über den Restmüll entsorgen.** Befolgen Sie die Vorschriften für Elektroschrott und Batterien.

## Prüfungsschwerpunkt

- Für ein Szenario zwischen Clear, Purge und Destroy wählen.
- Physische Zerstörungsmethoden kennen: Schreddern, Bohren, Entmagnetisieren, Verbrennen.
- Überschreiben, Secure Erase und kryptografisches Löschen kennen sowie wissen, welche Verfahren auf HDDs und SSDs funktionieren.
- Vernichtungszertifikate, Nachweiskette (Chain of Custody) und Auslagerung erläutern.

## Zusammenfassung

- Löschen und Schnellformatieren lassen Daten wiederherstellbar zurück.
- Clear für interne Wiederverwendung; Purge für Datenträger, die das Haus verlassen; Destroy am Lebensende.
- Entmagnetisieren funktioniert nur auf magnetischen Medien.
- Kryptografisches Löschen ist auf verschlüsselten Laufwerken schnell und wirksam.
- Führen Sie Aufzeichnungen auf Seriennummernebene und bewahren Sie Vernichtungszertifikate auf.
