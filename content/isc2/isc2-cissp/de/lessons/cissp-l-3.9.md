---
id: cissp-l-3.9
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-3.9
lang: de
title: Sicherheitskontrollen für Standorte und Einrichtungen entwerfen
summary: Kontrollen für Verteilerschränke, Serverräume, Medien- und Beweismittellagerung, Sperrbereiche, Versorgung und Strom, Klima und Umgebung
  sowie Brandschutz, Branderkennung und Brandbekämpfung.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/physical_access_control
  title: Physical access control (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - physical access
- url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
  title: SP 800-53 Rev. 5, Security and Privacy Controls (NIST)
  checked: 2026-11-25
  expect:
  - security and privacy controls
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Szenario
Bei einem jährlichen Audit geht der Prüfer durch die Zentrale eines mittelständischen Unternehmens und notiert noch vor dem Mittagessen drei Feststellungen. Der Netzwerk-Verteilerschrank im zweiten Stock steht mit einem Keil offen und dient als Lager für Reinigungsmittel. Der Serverraum wird von einem einzigen Büro-Split-Klimagerät gekühlt, das im letzten Sommer zweimal ausgefallen ist. Und im Sicherheitsbüro hängt der Schlüssel zum Beweismittelschrank an einem Haken direkt daneben, ohne Protokoll darüber, wer ihn geöffnet hat. Der CISO muss auf jede Feststellung mit einem Entwurf, einem Verantwortlichen und einem Termin antworten. Jede Feststellung ist das Versagen einer bestimmten Gebäudekontrolle, und für jede gibt es eine Standardantwort.
:::

## Was Sie wissen müssen

### Verteilerschränke und Verteilereinrichtungen

Verteilerschränke, Intermediate Distribution Frames und Main Distribution Frames enthalten Switches, Patchfelder und Verkabelung ganzer Etagen. Jeder mit Zugang kann Datenverkehr abgreifen, ein fremdes Gerät anschließen oder schlicht Kabel ziehen. Kontrollen: eine verschlossene Tür mit Ausweis- oder Schlüsselkontrolle, ein Zugriffsprotokoll, eine Kamera an der Tür, keine Mitnutzung als Lagerraum und Umgebungsüberwachung der Temperatur. NIST SP 800-53 behandelt dies unter physischer Zutrittskontrolle sowie Schutz von Verteilungs- und Übertragungsleitungen.

### Serverräume und Rechenzentren

- **Zutritt**: Ausweis plus ein zweiter Faktor wie PIN oder Biometrie, beschränkt auf namentlich benannte Mitarbeitende.
- **Zutrittsschleusen** (Mantraps): zwei Türen, die nicht gleichzeitig offen sein können, sodass pro Authentifizierung nur eine Person hindurchgeht. Sie verhindern **Tailgating** und **Piggybacking**.
- **Überwachung**: Kameras an Eingängen und Gängen, Alarme bei zu lange offen stehenden Türen und regelmäßige Prüfung der Protokolle.
- **Bauweise**: keine Außenfenster, Wände vom Rohfußboden bis zur Rohdecke, damit niemand über eine Zwischendecke hinüberklettert.
- **Verkabelung**: Doppelböden oder Kabelrinnen über Kopf, beschriftet und geschützt.

### Medien- und Beweismittellagerung

**Medienlagerung** für Sicherungsbänder und Laufwerke erfordert verschlossene, feuerbeständige Tresore oder Schutzräume, ein Zugriffsprotokoll sowie passende Temperatur und Luftfeuchtigkeit für den jeweiligen Medientyp. Ausgelagerte Kopien benötigen denselben Schutz auf dem Transportweg.

**Beweismittellagerung** muss die **Beweismittelkette** (Chain of Custody) wahren: wer jeden Gegenstand gesichert hat, wann, wo er gelagert wurde und jede Bewegung. Kontrollen sind ein verschlossener Raum oder Schrank mit sehr wenigen Schlüsselinhabern, ein Protokolleintrag für jeden Ein- und Ausgang, manipulationssichere Beutel und Siegel sowie Trennung von allgemeiner Lagerung. In der Audit-Feststellung bricht der Schlüssel neben dem Schrank die Beweismittelkette, weil jeder ihn hätte öffnen können.

### Sperr- und Arbeitsbereiche

Teilen Sie das Gebäude nach Sensitivität in Zonen ein. Besucher werden registriert, mit Ausweisen versehen und begleitet. Mitarbeiterausweise öffnen nur die jeweils benötigten Zonen. Eine Clean-Desk-Richtlinie hält Papiere und Wechselmedien nach Feierabend von Schreibtischen fern. Bildschirme in öffentlich einsehbaren Bereichen nutzen Blickschutzfilter.

### Versorgung und Strom

Kennen Sie die Bezeichnungen für Stromstörungen:

| Ereignis | Kurze Dauer | Lange Dauer |
|---|---|---|
| Stromausfall | Fault | Blackout |
| Unterspannung | Sag | Brownout |
| Überspannung | Spike | Surge |

Kontrollen: doppelte Stromzuführungen aus getrennten Umspannwerken wo möglich, eine **unterbrechungsfreie Stromversorgung (USV/UPS)** zur Überbrückung kurzer Ausfälle und zur Spannungsglättung, ein **Generator** mit Treibstoffverträgen für lange Ausfälle, Überspannungsschutz sowie regelmäßige Lasttests. Eine USV ist so dimensioniert, dass sie läuft, bis der Generator übernimmt, nicht für Stunden.

### Klima und Umgebung

Elektronische Geräte benötigen kontrollierte Temperatur und Luftfeuchtigkeit. Zu trockene Luft fördert elektrostatische Entladung; zu feuchte Luft verursacht Kondensation und Korrosion. Branchenleitlinien wie die ASHRAE-Empfehlungen für Rechenzentren dienen häufig zur Festlegung der Grenzwerte. Weitere Kontrollen:

- **Warmgang- und Kaltgang**-Anordnung, sodass die Lufteinlässe der Geräte kalte Luft ansaugen.
- **Überdruck** im Raum, damit beim Öffnen der Türen Luft nach außen strömt und Staub oder Rauch draußen bleibt.
- Redundante Kühleinheiten (N+1), sodass ein Ausfall den Raum nicht überhitzt.
- **Wasserdetektion** unter Doppelböden und nahe Kühleinheiten; keine Wasserleitungen über Geräten.
- Erdbebensichere Verankerung von Racks in Erdbebengebieten.

### Brandschutz, Branderkennung und Brandbekämpfung

Feuer benötigt Wärme, Brennstoff und Sauerstoff sowie die chemische Kettenreaktion. Brandbekämpfung entfernt einen dieser Faktoren.

**Prävention**: keine brennbare Lagerung in Geräteräumen, gute Ordnung, Kabelmanagement, Schulungen.

**Erkennung**: **Ionisations**-Rauchmelder reagieren schnell auf rasche offene Brände; **optische (photoelektrische)** Melder reagieren auf Schwelbrände; Wärmemelder reagieren auf eine Temperatur oder Anstiegsgeschwindigkeit; Flammenmelder erfassen Infrarot- oder Ultraviolettlicht. Frühsterkennungssysteme saugen in Rechenzentren kontinuierlich Luftproben an.

**Brandklassen** (US-Konvention): A normale brennbare Stoffe wie Papier und Holz; B brennbare Flüssigkeiten und Gase; C unter Spannung stehende elektrische Betriebsmittel; D brennbare Metalle; K Speiseöle und Fette.

**Arten von Wassersprinklern**:

| Typ | Funktionsweise | Eignung |
|---|---|---|
| Nassanlage (Wet pipe) | Rohre immer gefüllt; jeder Kopf öffnet durch Hitze | Büros; am schnellsten, aber Lecks und Unfälle verursachen Wasserschäden |
| Trockenanlage (Dry pipe) | Rohre enthalten Luft; Wasser strömt ein, wenn ein Kopf öffnet | Unbeheizte Bereiche, in denen Rohre einfrieren könnten |
| Vorgesteuerte Anlage (Pre-action) | Trockene Rohre; Wasser strömt erst nach Auslösung eines Meldesystems ein, danach muss ein Kopf öffnen | Rechenzentren und Computeräume; zwei Ereignisse nötig, bevor Wasser fließt |
| Sprühflutanlage (Deluge) | Alle Köpfe öffnen gleichzeitig | Hochrisikobereiche, nicht für Computeräume |

**Gaslöschanlagen** mit sauberen Löschmitteln (Clean Agents) oder Inertgasen löschen Brände ohne Wasserschäden, was zu Geräteräumen passt. Halon wird nicht mehr hergestellt, weil es die Ozonschicht schädigt; moderne Clean Agents und Inertgassysteme haben es ersetzt. Gasgeschützte Räume benötigen vor dem Auslösen Alarme und Evakuierungszeit, da manche Systeme den Sauerstoffgehalt senken.

## So funktioniert es in der Praxis

### Beantwortung der drei Audit-Feststellungen

```text
Feststellung 1: Verteilerschrank offen, als Lager genutzt
  Behebung: Lagergut entfernen, Ausweisleser und Türalarm installieren, Kamera an der Tür,
            vierteljährliche Zugriffsüberprüfung. Verantwortlich: Gebäudemanagement + Netzwerkteam. Frist: 30 Tage.

Feststellung 2: Serverraum von einem Büro-Split-Gerät gekühlt
  Behebung: zwei Präzisionsklimageräte (N+1), Temperatur- und Feuchtigkeitssensoren mit
            Alarmierung an das NOC, Warm- und Kaltgangeinhausung. Verantwortlich: Gebäudemanagement. Frist: 90 Tage.

Feststellung 3: Schlüssel zum Beweismittelschrank neben dem Schrank, kein Protokoll
  Behebung: Schlüssel im Tresor bei zwei benannten Verwahrern, Beweismittelprotokoll für jeden Zugriff,
            manipulationssichere Beutel, Prüfung durch Rechtsabteilung. Verantwortlich: Sicherheitsbüro. Frist: 7 Tage.
```

### Wahl des Brandschutzes für den neuen Serverraum

Das Gebäudemanagement schlägt vor, die Nass-Sprinkleranlage der Büros in den Serverraum zu verlängern. Der CISO widerspricht: Ein beschädigter Sprinklerkopf oder ein versehentlicher Stoß würde die Racks fluten. Der vereinbarte Entwurf umfasst Frühsterkennung für Rauch, eine Clean-Agent-Gaslöschanlage für den Raum sowie eine vorgesteuerte Pre-Action-Sprinkleranlage als bauaufsichtliche Rückfallebene, sodass Wasser erst fließt, wenn sowohl Meldung als auch Hitze eintreten.

:::predict Nachweis: Der Verkabelungsraum ist unverschlossen, die Kühlung ist zweimal ausgefallen, und der Schlüssel zum Beweisraum liegt neben dem Schließfach, ohne protokolliert zu werden. Welche Korrekturmaßnahme sollte zuerst eingeplant werden?
Sichern Sie sofort den offenen Verkabelungsraum: Beschränken und protokollieren Sie den Zutritt und entfernen Sie dort gelagerte, sachfremde Gegenstände. Benennen Sie parallel verantwortliche Personen für die wiederholten Kühlungsausfälle und den nicht protokollierten Schlüssel zum Beweisraum. Richten Sie überwachte Ausfallsicherung und kontrollierte Schlüsselverwahrung ein. Jedes getrennte Ticket sollte Fehlerart, Prüfnachweis, verantwortliche Person und Fälligkeitstermin enthalten.
:::

:::warning Häufige Fehler
- **Verteilerschränke als Abstellraum nutzen.** Sie tragen den Datenverkehr ganzer Etagen und brauchen dieselbe Sorgfalt wie kleine Serverräume.
- **Sich allein auf Ausweiszutritt verlassen.** Ohne Schleuse oder Überwachung lässt ein Ausweis mehrere Personen hinein.
- **Eine USV für Stunden dimensionieren.** Die USV überbrückt bis zum Generator; der Generator bewältigt lange Ausfälle.
- **Standardmäßig Nass-Sprinkler in Computerräumen einsetzen.** Pre-Action verringert versehentliche Wasserschäden.
- **Menschen in gasgeschützten Räumen vergessen.** Die Auslösung erfordert Vorwarnung und Evakuierungszeit.
- **Beweismittelkette durch schwache Schlüsselkontrolle brechen.** Ein einziger unprotokollierter Zugriff kann Beweise unverwertbar machen.
:::

:::exam-lens Prüfungsschwerpunkt
- Wählen Sie Kontrollen für Verteilerschränke, Serverräume, Medien- und Beweismittellagerung.
- Benennen Sie Stromstörungen nach ihrer Dauer und wählen Sie USV, Generator oder Überspannungsschutz.
- Erklären Sie Klima- und Umgebungsanforderungen: Temperatur, Luftfeuchtigkeit, Überdruck, Redundanz.
- Ordnen Sie Brandklassen, Meldertypen und Löschsysteme den passenden Situationen zu.
- Bevorzugen Sie Pre-Action-Sprinkler und Clean-Agent-Systeme für Computerräume.
:::

## Zusammenfassung

- Verteilerschränke und Serverräume benötigen protokollierten, begrenzten Zutritt und Überwachung.
- Zutrittsschleusen verhindern Tailgating; raumhohe Wände verhindern das Übersteigen über Zwischendecken.
- Beweismittellagerung schützt die Beweismittelkette durch Protokolle, Siegel und wenige Schlüsselinhaber.
- Fault und Blackout sind Stromausfälle; Sag und Brownout sind Unterspannungen; Spike und Surge sind Überspannungen.
- Halten Sie Temperatur und Luftfeuchtigkeit im Zielbereich, mit redundanter Kühlung und Überdruck.
- Pre-Action-Sprinkler erfordern zwei Ereignisse, bevor Wasser fließt; Gaslöschanlagen vermeiden Wasserschäden.
