---
id: aplus-l-1-3.7
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-3.7]
lang: de
title: "Verbrauchsmaterialien für Drucker: Laser-, Tintenstrahl-, Thermo- und Nadeldrucker"
summary: "Wie Laser-, Tintenstrahl-, Thermo- und Nadeldrucker funktionieren, welche Teile verschleißen und wie Sie Toner, Bildtrommeln, Fixiereinheiten, Tinte, Farbbänder und Papier sicher austauschen."
origin: ai-draft
sources:
  - url: https://environment.ec.europa.eu/topics/waste-and-recycling/waste-electrical-and-electronic-equipment-weee_en
    title: "Waste from electrical and electronic equipment (European Commission)"
    checked: 2026-11-24
    expect: ["weee"]
  - url: https://learn.microsoft.com/en-us/windows-hardware/drivers/print/
    title: "Printing (Windows drivers, Microsoft Learn)"
    checked: 2026-11-24
    expect: ["print"]
  - url: https://www.comptia.org/en-us/certifications/a/core-1-v15/
    title: "CompTIA A+ Core 1 (V15) exam page"
    checked: 2026-11-24
    expect: ["220-1201"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Ein Lager betreibt vier Druckertypen: einen großen Bürolaserdrucker, einen Tintenstrahldrucker im Marketingraum, Thermoetikettendrucker an den Packstationen und einen alten Nadeldrucker für mehrteilige Lieferscheinformulare. Diese Woche meldet der Laserdrucker „Wartungskit ersetzen“, der Tintenstrahldrucker druckt streifige Fotos, ein Etikettendrucker gibt leere Etiketten aus und die Formulare des Nadeldruckers sind blass. Sie müssen wissen, wie jede Technologie arbeitet, um das richtige Verbrauchsmaterial auszuwählen und jedes Gerät zu reparieren.
:::

## Was Sie wissen müssen

### Laserdrucker

Ein Laserdrucker arbeitet mit statischer Elektrizität, Tonerpulver und Hitze. Der **Abbildungsprozess** umfasst folgende Schritte:

1. **Verarbeiten (Processing)**: Der Drucker baut das Seitenbild im Speicher auf.
2. **Aufladen (Charging)**: Eine Primärladewalze (oder ein Koronadraht) versieht die Bildtrommel mit einer gleichmäßigen negativen Ladung.
3. **Belichten (Exposing)**: Ein Laser schreibt das Bild, indem er bestimmte Bereiche der Bildtrommel entlädt.
4. **Entwickeln (Developing)**: Toner haftet an den entladenen Bereichen.
5. **Übertragen (Transferring)**: Der Toner wird mithilfe einer Übertragungswalze oder eines Transferbands auf das Papier übertragen.
6. **Fixieren (Fusing)**: Die **Fixiereinheit (Fuser)** schmilzt den Toner und presst ihn mit Hitze und Druck in das Papier.
7. **Reinigen (Cleaning)**: Ein Abstreifer entfernt restlichen Toner, und die Ladung der Bildtrommel wird zurückgesetzt.

Verbrauchsmaterialien und Verschleißteile: **Tonerkartusche** (enthält oft bereits die Bildtrommel), bei manchen Modellen separate **Bildtrommel (Imaging Drum)**, **Fixiereinheit**, **Transferband oder Transferwalze**, **Einzugsrollen** und **Trennpolster (Separation Pads)**. Hersteller bieten **Wartungskits (Maintenance Kits)** an, die Fixiereinheit und Rollen bündeln und nach einer bestimmten Seitenzahl getauscht werden. Setzen Sie nach dem Einbau des Kits den Seitenzähler zurück.

Die Fixiereinheit wird sehr heiß. Lassen Sie den Drucker abkühlen, bevor Sie hineingreifen.

### Tintenstrahldrucker

Tintenstrahldrucker sprühen winzige Tintentropfen aus einem **Druckkopf** auf das Papier. Bei einigen Bauarten ist der Druckkopf in die Patrone integriert; andere besitzen einen fest verbauten Druckkopf mit separaten Tintentanks. Verbrauchsmaterialien: **Tintenpatronen** oder Tanks, der Druckkopf (bei manchen Modellen) und eine **Duplexeinheit**. Streifen und fehlende Farben deuten meist auf verstopfte Düsen hin: Führen Sie die Dienstprogramme für **Druckkopfreinigung** und **Ausrichtung** aus und drucken Sie ein Düsentestmuster. Kalibrieren Sie den Drucker nach dem Patronenwechsel. Tinte trocknet ein, wenn der Drucker wochenlang ungenutzt steht.

### Thermodrucker

**Thermodirektdrucker** erhitzen spezielles wärmeempfindliches Papier; es werden weder Tinte noch Toner benötigt. Etiketten und Belege verblassen mit der Zeit sowie durch Hitze oder Sonnenlicht. **Thermotransferdrucker** nutzen ein erhitztes **Farbband**, um Tinte auf Etiketten zu übertragen, was deutlich länger hält. Leere Etiketten bei einem Thermodirektdrucker bedeuten oft, dass das Papier falsch herum eingelegt wurde (beschichtete Seite vom Druckkopf abgewandt) oder kein Thermopapier verwendet wird. Reinigen Sie das **Heizelement** gemäß Herstellerempfehlung mit Isopropylalkohol.

### Nadeldrucker

**Nadeldrucker (Impact-Drucker)** schlagen mit Nadeln im **Druckkopf** auf ein getränktes **Farbband**, um das Papier zu bedrucken. Sie sind laut und langsam, können aber **mehrteilige Durchschreibesätze** bedrucken, weshalb Lager und Logistikunternehmen sie weiterhin einsetzen. Das Papier wird häufig über einen **Traktorvorschub** (Führungslöcher) transportiert. Ein blasser Druck weist auf ein abgenutztes Farbband hin; fehlende waagerechte Linien bedeuten eine defekte Nadel im Druckkopf.

### Vergleich

| Typ | Druckverfahren | Wichtigste Verbrauchsmaterialien | Typischer Einsatz |
|---|---|---|---|
| Laser | Toner wird mit Hitze fixiert | Toner, Bildtrommel, Fixiereinheit, Rollen | Hohes Druckvolumen im Büro |
| Tintenstrahl | Aufgesprühte Tinte | Tintenpatronen oder Tanks, Druckkopf | Farbe, Fotos, geringes Volumen |
| Thermo | Hitze auf Spezialpapier oder Farbband | Thermopapier, Farbband | Etiketten, Belege |
| Nadel (Impact) | Nadeln schlagen auf ein Farbband | Farbband, Druckkopf, Endlospapier | Mehrteilige Formulare |

### Entsorgung

Toner, Tinte und Druckerteile dürfen nicht in den Restmüll gelangen. Nutzen Sie das Rücknahmeprogramm des Herstellers oder einen zertifizierten Entsorger und beachten Sie die lokalen Vorschriften für Elektronikschrott. Lagern Sie Toner fern von Wärmequellen und beseitigen Sie verschütteten Toner mit einem speziellen Tonersauger, nicht mit einem normalen Staubsauger, da feines Tonerpulver Staubsauger beschädigen und aufgewirbelt werden kann.

### Probleme bei der Papierzufuhr

Viele Druckertickets betreffen eher das Papier als das Verbrauchsmaterial. **Papierstaus** entstehen durch feuchtes oder gewelltes Papier, überfüllte Fächer, ein falsches Papiergewicht für das Fach oder abgenutzte Einzugsrollen, die durchrutschen. **Mehrfacheinzüge** deuten auf ein abgenutztes Trennpolster oder auf Papier hin, das vor dem Einlegen nicht aufgefächert wurde. **Zerknitterte Ausdrucke** bei einem Laserdrucker können von der Fixiereinheit oder dem Papierweg stammen. Lagern Sie Papier flach in seiner Verpackung an einem trockenen Ort, stellen Sie Papiertyp und -format im Druckermenü passend zum eingelegten Papier ein und tauschen Sie Rollen planmäßig aus. Folgen Sie beim Beseitigen eines Staus den angezeigten Pfeilen und Klappen, ziehen Sie das Papier in Transportrichtung heraus und prüfen Sie auf kleine abgerissene Reste, die sonst den nächsten Stau verursachen.

### Die richtigen Verbrauchsmaterialien auswählen

Originalzubehör des Herstellers ist auf das Gerät abgestimmt und behält in der Regel die Garantie bei. Kompatible oder wiederaufbereitete Kartuschen können günstiger sein, schwanken jedoch in der Qualität, und manche Drucker zeigen Warnmeldungen an, wenn sie solche erkennen. Bei Leasinggeräten umfasst der Vertrag oft auch das Verbrauchsmaterial; prüfen Sie daher den Vertrag vor einer Bestellung.

## So funktioniert es in der Praxis

Arbeiten Sie die Tickets aus dem Lager ab:

```text
Laserdrucker „Wartungskit ersetzen“:
  - Kit für das exakte Modell bestellen (Fixiereinheit + Rollen)
  - Ausschalten, Netzstecker ziehen, laut Geräteanleitung abkühlen lassen (in diesem Beispiel mindestens 30 Minuten)
  - Fixiereinheit, Einzugs- und Trennrollen gemäß Anleitung tauschen
  - Wartungszähler im Gerätemenü zurücksetzen; Testseite drucken

Tintenstrahldrucker mit streifigen Fotos:
  - Düsentest ausführen; Druckkopfreinigung zweimal starten; erneut prüfen
  - Cyan-Patrone mit Lücken im Testmuster ersetzen; Ausrichtung ausführen

Etikettendrucker mit leeren Etiketten:
  - Etiketten falsch herum eingelegt; mit der beschichteten Seite zum Druckkopf neu einlegen
  - Medienkalibrierung des Druckers starten, damit er die Etikettenabstände erkennt

Nadeldrucker mit blassen Formularen:
  - Farbband ersetzen; Druckkopfabstand für mehrteilige Formulare einstellen
```

Halten Sie für jedes Modell einen kleinen Bestand an Verbrauchsmaterialien vor, protokollieren Sie Wechsel und Seitenzahlen und richten Sie auf der Verwaltungsseite des Druckers oder im Überwachungstool Warnmeldungen zum Füllstand ein.

### Hinweise vor der Teilebestellung auswerten

Die vier Meldungen weisen auf unterschiedliche Prozessschritte hin. Eine Wartungskit-Meldung beweist keinen leeren Toner. Bestätigen Sie Modell und Kit, folgen Sie den Serviceanweisungen, setzen Sie den Zähler wie dokumentiert zurück und drucken Sie eine Testseite. Bleibt die Warnung bestehen, prüfen Sie den Reset, bevor Sie ein weiteres Kit bestellen.

Drucken Sie beim Tintenstrahler vor dem Austausch von Verbrauchsmaterialien einen Düsentest. Fehlende Segmente einer Farbe sprechen für ein Düsen- oder Tintenpfadproblem; eine niedrige Füllstandsanzeige spricht für ein Versorgungsproblem. Führen Sie die unterstützte Reinigung aus und vergleichen Sie ein zweites Muster. Die Reinigung verbraucht Tinte, wiederholen Sie sie also nicht endlos. Bleiben Lücken, prüfen Sie Patronensitz und Wartungshinweise. Die Ausrichtung korrigiert die Position, keine verstopfte Düse.

Unterscheiden Sie beim Etikettendrucker Thermodirekt- und Thermotransferverfahren: Letzteres nutzt ein Farbband, Thermodirektdruck beschichtetes Papier. Prüfen Sie Medientyp, Ausrichtung, Sensorposition und Druckmodus, bevor Sie den Druckkopf ersetzen. Testen Sie bekannt kompatible Medien. Eine vollständig leere Rolle deutet auf Medium oder Ausrichtung hin; ein feststehender fehlender Streifen kann auf ein beschädigtes Heizelement hindeuten. Folgen Sie den Reinigungshinweisen des Modells.

Unterscheiden Sie beim Nadeldrucker ein gleichmäßig blasses Bild von fest fehlenden Linien. Ein abgenutztes Farbband verringert die Druckdichte; eine wiederkehrende Leerzeile kann auf ein Nadelproblem hindeuten. Prüfen Sie Bandführung und Druckkopfabstand und danach jede Kopie eines Formulars. Blasse untere Durchschläge können auf Formularstärke oder falschen Abstand hindeuten.

Drucken Sie nach einer Änderung eine Testseite und erfassen Sie Modell, Teilekennung, Seitenzahl und Ergebnis. Lagern Sie Verbrauchsmaterialien gemäß Vorgabe. Prüfen Sie bei Leasinggeräten Vertragsregeln für zugelassene Materialien und Rückgabe. Recyclingmöglichkeiten unterscheiden sich; folgen Sie den geltenden Hersteller- oder lokalen Vorgaben.

:::predict Die Wartungsmeldung des Laserdruckers bleibt nach dem Kitwechsel bestehen. Die Testseite ist sauber, die Kit-Teilenummer passt zum Modell und im Serviceprotokoll ist kein Zählerreset vermerkt. Welcher Folgeschritt passt zu diesen Hinweisen?
Prüfen Sie das dokumentierte Verfahren zum Zurücksetzen des Wartungszählers für dieses Modell und bestätigen Sie den neuen Zählerstand. Die Warnung kann bestehen bleiben, wenn der Servicezähler nicht zurückgesetzt wurde.
:::

:::warning Häufige Fehler
- **Die Fixiereinheit direkt nach dem Drucken berühren.** Das kann zu Verbrennungen führen.
- **Einen normalen Staubsauger für Toner verwenden.** Nutzen Sie einen zugelassenen Tonersauger.
- **Vergessen, den Wartungszähler zurückzusetzen.** Die Warnmeldung bleibt sonst bestehen.
- **Thermodirektpapier falsch herum einlegen.** Die Etiketten bleiben leer.
- **Kartuschen und Patronen im Restmüll entsorgen.** Führen Sie sie dem Recycling zu.
- **Eine Patrone ersetzen, obwohl der Druckkopf verstopft ist.** Zuerst reinigen und einen Düsentest drucken.
:::

:::exam-lens Prüfungsschwerpunkt
- Beschreiben Sie die Schritte des Laser-Abbildungsprozesses und die in jedem Schritt beteiligten Teile.
- Tauschen Sie Verbrauchsmaterialien aus: Toner, Bildtrommel, Fixiereinheit, Wartungskits, Tinte, Farbbänder und Thermopapier.
- Kalibrieren und reinigen Sie Tintenstrahl- und Thermodrucker.
- Erkennen Sie, wann ein Nadeldrucker die richtige Wahl ist.
- Entsorgen Sie Verbrauchsmaterialien fachgerecht.
:::

## Zusammenfassung

- Laser: aufladen, belichten, entwickeln, übertragen, fixieren, reinigen.
- Probleme bei Tintenstrahldruckern sind oft verstopfte Düsen; reinigen und ausrichten.
- Thermodirektdrucker benötigen wärmeempfindliches Papier in der richtigen Ausrichtung.
- Nadeldrucker bedrucken mehrteilige Formulare mit einem Farbband.
- Lassen Sie Fixiereinheiten abkühlen und recyceln Sie alle Verbrauchsmaterialien.
