---
id: itil-l-4.4
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-4.4]
lang: de
title: "Begriffe und Aktivitäten der Wertschöpfungskette"
summary: "Begriffe der Wertschöpfungskette und Aktivitäten erklären, die Nachfrage in Wert umwandeln."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["ITIL Value System", "value chain activities"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["The ITIL Value System and its role in translating opportunity and demand into value", "The four dimensions shaping digital product and service management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Kapazitätsengpass im Paketnetz
Ein landesweiter Paketdienst verfehlt regelmäßig seine Zusagen für Abendzustellungen. Der Vertrieb verkauft Next-Day-Upgrades mit spätem Annahmeschluss, ohne die Auslastung der Sortierzentren zu prüfen. Regionale Depots fangen die Überlastung informell mit teuren Überstunden ab, und die Finanzabteilung kann nicht feststellen, wo die Marge verloren geht. Jedes Team verteidigt seine lokalen Kennzahlen, doch Kundinnen und Kunden erleben ein einziges gebrochenes Versprechen. Die **Wertschöpfungskette** und ihre **Wertströme** zeigen, wo Nachfragesignale, Übergaben und Rückmeldungen tatsächlich versagen.
:::

## Wertschöpfungskette und Wertstrom genau unterscheiden

Prüfungsfragen testen oft den Unterschied zwischen der systemweiten **Wertschöpfungskette** und einem bestimmten operativen **Wertstrom**:

| Begriff | Umfang | Definition | Beispiel aus dem Paketnetz |
|---|---|---|---|
| **Wertschöpfungskette** | Betriebsmodell auf Systemebene | Verbundene Kernaktivitäten (**Plan**, **Improve**, **Engage**, **Design and transition**, **Obtain/build**, **Deliver and support**), die gemeinsam Nachfrage oder Chancen in Produkte, Services und Wert umwandeln | Das gesamte Betriebsmodell vom Kundenkontakt und der Kapazitätsplanung bis zu Sortierung, Transport und Serviceverbesserung |
| **Wertstrom** | Konkreter Nachfragepfad | Ein durchgängiger Pfad aus Schritten und einer passenden Kombination von Kettenaktivitäten und Practices für **eine bestimmte Nachfrageart** | Drei verschiedene Pfade: *Standard-Paketstrom*, *Abend-Prioritätsupgrade* und *Rücksendung beschädigter Ware* |

Als Faustregel gilt: Fragen zur Kohärenz des Gesamtsystems gehören auf die Ebene der **Wertschöpfungskette**. Bei Flussverzögerungen, Warteschlangen und Übergaben geht es um den **Wertstrom**.

## Aktivitäten mit Ein- und Austrittskriterien sowie Rückmeldung verbinden

Die Aktivitäten der Wertschöpfungskette laufen weder in einer festen Reihenfolge noch isoliert voneinander. Jede Aktivität erhält **Inputs** wie Nachfrage, Einschränkungen, Ressourcen, Partnerergebnisse und Feedback. Sie erzeugt **Outputs** für nachgelagerte Aktivitäten oder Konsumentinnen und Konsumenten.

Viele Betriebsfehler liegen **an der Grenze zwischen Aktivitäten**, nicht innerhalb eines einzelnen Teams:

- **Engage** muss klare und kapazitätsgeprüfte Kundenzusagen an **Plan** und **Deliver and support** übergeben. Verkauft der Vertrieb Abendzustellungen, ohne die Sortiergrenzen des Depots zu prüfen, versagt die Übergabe.
- **Design and transition** muss getestete, supportfähige Verfahren an **Deliver and support** übergeben.
- **Deliver and support** muss tatsächliche Ausnahmequoten, Überstundenkosten und Beschwerden an **Improve** und **Engage** zurückmelden. So bleiben kommerzielle Zusagen realistisch.

Ausdrückliche **Eintritts- und Austrittskriterien** an jeder Aktivitätsgrenze halten Teams davon ab, unvollständige oder unmögliche Zusagen weiterzureichen und den Schaden in informellen Depotüberstunden zu verstecken.

So greifen die sechs Aktivitäten, wenn der Paketdienst ein einzelnes **Abend-Prioritätsupgrade** bearbeitet, ineinander:

1. **Engage:** Vertrieb oder Buchungsportal erfasst den Upgradewunsch, prüft die aktuelle Hubkapazität und bestätigt einen realistischen Annahmeschluss.
2. **Plan:** Netzwerkplanung reserviert abendliche Sortierfenster und Kurierfahrten anhand von Regionalprognosen und saisonaler Personalplanung.
3. **Design and transition:** Betriebstechnik aktualisiert die Routingregeln der Handscanner und prüft die Depotverfahren, bevor Upgrades zur Feiertagsspitze starten.
4. **Obtain/build:** Technik richtet eine Echtzeit-Kapazitätsschnittstelle zwischen Verkaufsportal und Sortiersteuerung ein oder beschafft zusätzliche Kurierfahrzeuge.
5. **Deliver and support:** Depots sortieren Pakete, Kuriere liefern abends aus, und der Kundensupport bearbeitet aktuelle Probleme mit erneuten Zustellungen.
6. **Improve:** Jede verpasste Abendzusage, Überstundenschicht und fehlgeleitete Scannerbuchung fließt wöchentlich an **Plan** und **Engage** zurück. So werden Annahmeschlüsse und Kapazitäten vor der nächsten Spitzenauslastung angepasst.

Ein **Wertstrom** läuft nicht bei jeder Anfrage blind durch alle sechs Kästen. Eine gewöhnliche Paketzustellung nutzt vor allem **Engage** und **Deliver and support**. Eine Reklamation wegen beschädigter Ware verbindet **Deliver and support**, **Improve** und Regeln zur Partnererstattung.

```text
Prüfung der Übergaben in der Paket-Wertschöpfungskette:
- Eingangssignal:     verkaufte Abend-Upgrades je Postleitzahlgebiet
- Schwache Grenze:    Engage (Vertriebszusage) -> Deliver (Sortiergrenze im Depot)
- Verdeckte Kosten:   informelle Abendüberstunden + manuelle Umleitung von Kurierfahrten
- Korrektur:          Echtzeit-Kapazitätsprüfung als Austrittskriterium vor der Zusage
- Rückmeldung:        tatsächliche Pünktlichkeit und Ausnahmekosten wöchentlich an Engage und Plan
```

### Die fehlerhafte Übergabe ohne Schuldzuweisung beheben

Damit die Korrektur zwischen **Engage** und **Deliver and support** im laufenden Betrieb wirkt, prüft die Leitung des Paketnetzes wöchentlich drei Kennzahlen:

- **Abweisungsquote an der Grenze:** Wie oft blockiert das Verkaufsportal Abend-Upgrades automatisch, sobald ein regionales Sortierzentrum **95 %** Auslastung erreicht? So wird manuelle Kurierhektik nach dem Annahmeschluss ersetzt.
- **Verdeckte Überstunden:** Sinken die Abendüberstunden in den Depots zusammen mit manuellen Umleitungsanrufen? Das zeigt, ob die Kosten tatsächlich beseitigt und nicht in ein anderes Schichtbudget verschoben wurden.
- **Genauigkeit des durchgängigen Versprechens:** Welcher Anteil der Abend-Upgrades wird innerhalb des zugesagten Kundenzeitfensters geliefert? Vertriebsleitungen und Depotleitungen prüfen den Wert gemeinsam **jeden Montagmorgen**.

Wenn Vertriebszusagen die aktuelle Hubkapazität beachten und Zustellausnahmen an **Engage** und **Plan** zurückfließen, gehen Margenverluste im ganzen Wertstrom zurück.

### Drei unterschiedliche Wertströme des Paketdienstes vergleichen

Eine Wertschöpfungskette unterstützt mehrere Wertströme mit unterschiedlichem Tempo, Kontrollen und Rückmeldungen:

- **Standard-Paketstrom:** Große Mengen durchlaufen automatisierte Sortierung und Zustellung am nächsten Arbeitstag. Standardkapazitätsgrenzen und planmäßige Sammelabfahrten steuern den Ablauf.
- **Abend-Prioritätsupgrade:** Enge Prüfung des Annahmeschlusses zwischen **Engage** und **Deliver and support**, aktuelle Kontrolle der Fahrzeugauslastung vor Bestätigung und bevorzugte Sortierung im Hub.
- **Rücksendung beschädigter Ware:** Rücknahmeanfrage, Fotobelege, Prüfung der Lieferantenhaftung und schnelle Kundengutschrift. Die Erkenntnisse fließen in **Improve**, um Verpackungsfehler zu erkennen.

Wer alle drei als eine undifferenzierte Warteschlange behandelt, bremst Standardpakete mit manuellen Prüfungen aus oder lässt Abend-Upgrades bei einer Auslastungsspitze ungeschützt.

### Ähnliche Prüfungsoptionen zu itil-4.4 unterscheiden

Prüfungsfragen zu Begriffen und Aktivitäten der Wertschöpfungskette prüfen, ob Sie den Aufbau und kritische Übergaben richtig erkennen:

- Die **Wertschöpfungskette** ist das systemweite Set der sechs verbundenen Aktivitäten **Plan, Improve, Engage, Design and transition, Obtain/build, Deliver and support**. Ein **Wertstrom** ist ein konkreter, durchgängiger Pfad für eine bestimmte Nachfrageart.
- Antworten, nach denen jede Anfrage alle sechs Aktivitäten in einem festen Wasserfall durchlaufen muss oder die Beschleunigung eines isolierten Teams automatisch das Kundenergebnis verbessert, sind falsch.
- Prüfen Sie **Inputs, Outputs, Ein- und Austrittskriterien, informelle Ausgleichsarbeit und Rückmeldungen** an Aktivitätsgrenzen, statt nur das letzte Team in der Kette verantwortlich zu machen.

:::predict Vorhersage: Das Sortierzentrum kauft schnellere Barcodescanner und steigert seine Sortierleistung um **25 %**. Die pünktliche Next-Day-Zustellung verbessert sich trotzdem nicht, weil der Vertrieb nach **18:00 Uhr** weiter Kurierfahrten überbucht. Welches Prinzip erklärt, warum der lokale Geschwindigkeitsgewinn nicht genügt?
**Die Optimierung eines einzelnen Aktivitätsglieds verbessert den durchgängigen Wert nicht, wenn eine nachgelagerte Einschränkung oder fehlerhafte Übergabe den Fluss beherrscht.** Änderungen an der Wertschöpfungskette sind am durchgängigen Konsumentenergebnis und ihren Folgen für nachgelagerte Schritte zu messen, nicht an isolierter Teamgeschwindigkeit.
:::

:::warning Fehlerbilder bei Wertschöpfungskette und Wertstrom
- **Organigrammkästen statt Ende-zu-Ende-Fluss abbilden:** Abteilungsdiagramme verbergen Übergaben, an denen Wartezeit und Nacharbeit entstehen.
- **Informelle Ausgleichsarbeit ignorieren:** Nicht erfasste Überstunden und manuelle Notmaßnahmen verschleiern die tatsächlichen Kosten einer Aktivität.
- **Wertschöpfungskette mit einem Wertstrom verwechseln:** Standard-, Prioritäts- und Rücksendungsströme durchlaufen dieselbe Kette mit jeweils anderen Geschwindigkeiten und Kontrollen.
- **Rückmeldungen nicht weiterleiten:** Ohne Zustellausnahmen an Engage und Plan kehrt dieselbe Überlastung in jeder Spitzensaison zurück.
:::

:::exam-lens ITIL Foundation (Version 5), Checkpoints zu itil-4.4
- **Wertschöpfungskette** als verbundenes Betriebsmodell auf Systemebene von **Wertstrom** als konkretem Ende-zu-Ende-Pfad für eine definierte Nachfrageart unterscheiden.
- Nachfrage über **Inputs -> Aktivitäten -> Übergaben -> Outputs -> Rückmeldung** verfolgen und informelle Kosten von Ausnahmen berücksichtigen.
- Wiederkehrende Fehler an Aktivitätsgrenzen untersuchen: Prüfen, ob **Eintritts- und Austrittskriterien** fehlen, statt nur das zuletzt beteiligte Team zu beschuldigen.
:::
