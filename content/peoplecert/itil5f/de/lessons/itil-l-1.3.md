---
id: itil-l-1.3
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.3]
lang: de
title: "Serviceangebote und Serviceinteraktionen"
summary: "Erklären Sie Serviceangebote sowie die Interaktionen, die Anbieter, Konsumenten und Partner verbinden."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Discover how value is co-created", "Value co-creation"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["Who is ITIL (Version 5) aimed at overall", "continual improvement"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Eskalation im Arbeitsplatzbetrieb
Regionalbüroleitungen eskalieren ein wiederkehrendes Problem in der Abrechnungswoche: Beschäftigte können sich an gemeinsam genutzten Druckern nicht anmelden, Tickets springen zwischen Facility Management, IT Identity und einem externen Druckdienstleister hin und her, und der Dienstleister beharrt darauf, sein Vertrag decke nur Hardware-Reparaturen ab. Jede Gruppe meldet ihre eigene Queue als erledigt, doch die Regionalbüros können Lohnpakete weiterhin nicht rechtzeitig drucken. Ihre Aufgabe ist es, ein klares **Serviceangebot** mit expliziten Grenzen zu definieren und die gestörten **Serviceinteraktionen** zwischen den Teams zu reparieren.
:::

## Ein Serviceangebot rund um Konsumentenergebnisse schnüren

Ein **Serviceangebot** ist eine formale Beschreibung eines oder mehrerer Services, gebündelt für den Bedarf einer bestimmten Konsumentengruppe. Ein klar verfasstes Angebot beendet Abgrenzungsstreitigkeiten schon vor dem Störfall, indem es fünf Punkte ausdrücklich festlegt:

1. **Ziel-Konsumentengruppe**: Wer zur Nutzung des Angebots berechtigt ist (Mitarbeitende der Regionalbüros).
2. **Beabsichtigtes Ergebnis**: Was der Konsument erreicht (verlässliche Anmeldung und Druckausgabe in der Spitzenwoche der Entgeltabrechnung).
3. **Enthaltene Fähigkeiten**: Güter, Ressourcenzugang und Serviceaktionen zusammen (Identitätsentstörung, Druckwarteschlangenzugang, gesteuerte Druckerreparatur).
4. **Explizite Ausschlüsse**: Was NICHT enthalten ist (etwa Support für private Heimdrucker).
5. **Nutzungsbedingungen**: Voraussetzungen und vereinbarte Eskalationswege.

Richten Sie die Bündelung auf **Ergebnisvollständigkeit für den Konsumenten** aus, nicht nach der zufälligen internen Abteilungsstruktur der IT. Fehlen einem Angebot Ausschlüsse, löst jede unerwartete Anfrage Schuldzuweisungen aus; trennt ein Angebot eng gekoppelte Schritte über unkoordinierte Silos, müssen Konsumenten den Service selbst zusammenbauen.

Beachten Sie, wie jedes der fünf Elemente ein konkretes Betriebsproblem in der Abrechnungswoche verhindert:
- Die Benennung der **Ziel-Konsumentengruppe** verhindert, dass unberechtigte Anfragen Spitzenkapazität verbrauchen, ohne berechtigte Standorte auszuschließen.
- Die Festlegung des **beabsichtigten Ergebnisses** zwingt Identity, Facility und Druckdienstleister, auf pünktlichen Entgeltdruck hinzuarbeiten statt einzelne Warteschlangeneinträge abzuschließen.
- Das Bündeln der **enthaltenen Fähigkeiten** in einem Angebot sorgt dafür, dass Mitarbeitende genau eine Anfrage stellen statt zu raten, ob ein defekter Kartenleser zu IT Identity oder Facility gehört.
- Veröffentlichte **explizite Ausschlüsse** (private Heimdrucker oder nicht standardisierte USB-Geräte) geben dem Service Desk klare Handhabe, Anfragen außerhalb des Umfangs binnen Minuten höflich abzulehnen.
- Klare **Nutzungsbedingungen** (gültige Verzeichniszugänge, freigegebene Bürohardware, Eskalationsfristen in der Abrechnungswoche) machen deutlich, was der Konsument beisteuert, damit die Erbringung reibungslos läuft.

## Serviceinteraktionen und verantwortliche Übergaben nachverfolgen

Wert entsteht nicht durch einen statischen Katalogeintrag; er entsteht in **Serviceinteraktionen** (Anfragen, Störungsmeldungen, Änderungen, Beratung und Alltagsbetrieb), die Konsument, Anbieter und unterstützende Lieferanten verknüpfen. Tickets prallen ab, wenn jedes Team nur sein eigenes Postfach optimiert, während niemand den Übergabeweg verantwortet.

Bei der Eskalation im Regionalbüro verursachten drei Interaktionsfehler die 48-stündige Verzögerung, obwohl jedes Einzelteam seine interne Kennzahl einhielt:
1. **Unstrukturierte Annahme**: Regionalmitarbeitende riefen bei Hardware direkt Facility an und schrieben bei Anmeldefehlern eine E-Mail an IT Identity, wodurch ein Vorfall in zwei unverbundene Tickets zerfiel.
2. **Belegverlust bei der Übergabe**: Leitete Facility ein Ticket an den Druckdienstleister weiter, fehlten Drucker-Asset-ID und Fehlercodes des Kartenlesers, sodass der Dienstleister den Einsatz ablehnte.
3. **Fehlende Ende-zu-Ende-Frist**: Der Druckdienstleister maß sein 4-Stunden-Reparatur-SLA ab Annahme eines vollständigen Auftrags, während niemand die gesamte Wartezeit des Konsumenten ab Stillstand des Entgeltdrucks maß.

Zur Behebung braucht es **eine verantwortliche Übergaberolle** (hier den Service Desk), die die Konsumentenbeziehung von der Annahme bis zur Abnahme hält, einen verbindlichen Mindestdatensatz vor jeder Weiterleitung definiert und die Gesamtwiederherstellungszeit an der Abrechnungsfrist misst.

```oca-walkthrough
{
  "id": "itil-l-1-3-interactions",
  "mode": "flow",
  "platform": "ITIL (Version 5) Service Interactions",
  "title": "Abprallende Tickets durch einen verantwortlichen Interaktionspfad beseitigen",
  "caption": "Wert fließt, wenn Rollen, Übergabenachweise und eine zentrale Nutzerverantwortung Anbieter, interne Teams und Vertragslieferanten verbinden.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    { "id": "user", "role": "Konsument", "label": "Regionalpersonal" },
    { "id": "desk", "role": "Übergabe-Owner", "label": "Service Desk" },
    { "id": "idteam", "role": "Interner Anbieter", "label": "Identity-Team" },
    { "id": "vendor", "role": "Lieferant", "label": "Druckdienstleister" }
  ],
  "edges": [
    { "from": "user", "to": "desk", "label": "Einzelannahme" },
    { "from": "desk", "to": "idteam", "label": "Auth-Prüfung" },
    { "from": "idteam", "to": "vendor", "label": "Geräte-Einsatz" }
  ],
  "steps": [
    {
      "label": "1. Konsument tritt über eine klare Angebotsgrenze ein",
      "note": "Regionalpersonal meldet eine Druckanmeldestörung über genau ein veröffentlichtes Arbeitsplatzangebot statt zwischen IT und Facility zu raten.",
      "activeNodes": ["user", "desk"],
      "activeEdge": "user->desk",
      "states": { "user": "Abrechnung blockiert", "desk": "Hält Nutzerpfad" },
      "badge": "Service Desk bleibt Ende-zu-Ende verantwortlich"
    },
    {
      "label": "2. Strukturierte Nachweise wandern durch die interne Übergabe",
      "note": "Der Service Desk erfasst Nutzer-ID, Drucker-ID und Fehlercode einmalig und leitet mit definierter Eskalationsfrist an das Identity-Team weiter.",
      "activeNodes": ["desk", "idteam"],
      "activeEdge": "desk->idteam",
      "states": { "idteam": "Prüft Ausweis/SSO" },
      "badge": "Klare Übergabedaten verhindern Rückfragen an frustrierte Mitarbeitende"
    },
    {
      "label": "3. Vertragslieferant führt abgegrenzte Hardwarereparatur aus",
      "note": "Sobald Identity gültige Zugänge bestätigt, geht der Hardwarefall unter Vertrag raus, während der Service Desk die Gesamtwiederherstellung misst.",
      "activeNodes": ["idteam", "vendor"],
      "activeEdge": "idteam->vendor",
      "states": { "vendor": "Repariert Hardware" },
      "badge": "Gerätevertrag stützt das Angebot; Anbieter verantwortet Ergebnis"
    }
  ]
}
```

## Anbieter und Konsument sind Interaktionsrollen, keine Organigrammkästchen

Dasselbe interne Team tritt routinemäßig in einer Interaktion als **Anbieter** und in einer anderen als **Konsument** auf:

| Interaktionskontext | Rolle von Workplace IT | Rolle des Identity-Teams | Rolle des externen Druckdienstleisters |
|---|---|---|---|
| **Bereitstellung des Regionaldrucks** | **Anbieter** (verantwortet Gesamtergebnis) | Unterstützender interner Anbieter | **Lieferant** (erbringt vertragliche Hardwarereparatur) |
| **Nutzung von SSO-Verzeichnistoken** | **Konsument** | **Anbieter** | Nicht beteiligt |
| **Ausstellung von Ausweisen für Fremdtechniker** | **Anbieter** (gewährt temporären Zugang) | Zugriffsautorisierer | **Konsument** (nutzt Zugangsdaten) |

Die Festlegung von Rollen je Interaktion schafft sofort Klarheit: Der Lieferant erbringt Gerätereparaturen gemäß Vertrag, während der interne Serviceanbieter für das vollständige Arbeitsplatzergebnis verantwortlich bleibt.

```text
Veröffentlichtes Serviceangebot (Anmeldung und Druck in Regionalbüros):
- Konsumenten:      Beschäftigte in Regionalbüros
- Ergebnis:         Anmeldung und Druck von Gehaltsunterlagen ohne Verzögerung
- Enthalten:        Hilfe bei Identitätsproblemen, Druckwarteschlange, Lieferanteneinsatz
- Ausgeschlossen:   Private Heimdrucker (außerhalb des Umfangs)
- Übergabe-Owner:   Service Desk verantwortet Nutzerkommunikation und Eskalationsfristen
```

### Das korrigierte Angebot in der nächsten Abrechnungswoche prüfen

Bevor der Workplace-IT-Service-Owner die Eskalation als behoben schließt, prüft er während des nächsten monatlichen Abrechnungsfensters vier konkrete Betriebssignale:
1. **Einhaltung des zentralen Eingangs**: Bestätigen Sie, dass 100 % der regionalen Druck- und Anmelde-Incidents über das veröffentlichte Angebot eingehen und nicht über private Team-Postfächer.
2. **Null abprallende Tickets**: Prüfen Sie Übergaben zwischen Service Desk, Identity-Team und externem Dienstleister, um sicherzustellen, dass Nutzer-ID, Drucker-Asset-ID und Fehlercodes beim ersten Transfer vollständig vorliegen.
3. **Ende-zu-Ende-Wiederherstellungszeit**: Vergleichen Sie die 4-Stunden-Reparaturuhr des Dienstleisters mit der gesamten Wartezeit des Konsumenten von der Ticketaufgabe bis zum erfolgreichen Druck der Abrechnungspakete.
4. **Klarheit bei Ausschlüssen**: Prüfen Sie, ob Anfragen außerhalb des Umfangs (wie Heimdrucker) sauber unter Verweis auf den veröffentlichten Ausschluss geschlossen statt fallweise ausdiskutiert wurden.

Hält der Lieferant seine Vertragsfristen ein, während die Gesamtwartezeit dennoch die Abrechnungsfrist reißt, passt der Service Owner die internen Identity-Übergabefristen an, statt den Lieferanten zu beschuldigen.

### Ähnliche Prüfungsoptionen zu itil-1.3 unterscheiden

Prüfungsfragen zu Serviceangeboten und Interaktionen testen oft, ob Sie **interne Aufbauorganisation** mit **konsumentengerichteten Rollen** verwechseln. Wenden Sie beim Vergleichen drei Regeln an:
- Bevorzugen Sie **gebündelte, ergebnisvollständige Serviceangebote** mit expliziten Ausschlüssen gegenüber Katalogen, die nur interne IT-Teamnamen abbilden.
- Verorten Sie die **Ende-zu-Ende-Ergebnisverantwortung** beim internen Serviceanbieter, selbst wenn ein externer Lieferant technische Teilleistungen vertraglich erbringt.
- Bestimmen Sie **Anbieter**, **Konsument** und **Lieferant** dynamisch für genau die im Fragetext beschriebene Interaktion, statt Abteilungsnamen als unveränderlich zu behandeln.

:::predict Vorher einschätzen: Ein externer Drucklieferant erfüllt sein Hardware-Reparatur-SLA binnen 4 Stunden, doch Regionalmitarbeitende warteten 2 Tage, weil das Ticket ohne Drucker-IDs zwischen IT und Facility hin- und hergereicht wurde. Wer verantwortet die Behebung des zusammengesetzten Nutzererlebnisses?
**Der interne Serviceanbieter (und sein benannter Service Owner).** Der Lieferant hat seine abgegrenzte Hardwareleistung erfüllt, aber das Zusammenführen von Fähigkeiten, Übergaben und Ende-zu-Ende-Konsumentenergebnissen obliegt dem Anbieter des Arbeitsplatzservice.
:::

:::warning Typische Fehler bei Serviceangeboten und Interaktionen
- **Angebote ohne explizite Ausschlüsse veröffentlichen**: Unklare Grenzen verwandeln jeden Sonderfall in einen Zuständigkeitskonflikt.
- **Bereiche ohne Übergaben gestalten**: Selbst schnelle Einzelteams enttäuschen Konsumenten, wenn Tickets zwischen Queues abprallen und Kontext verlieren.
- **Organigramm-Etiketten mit Interaktionsrollen verwechseln**: Ein Team kann nach oben einen Service bereitstellen und nach unten Netz- oder Identitätsservices konsumieren.
- **Einen engen Lieferantenvertrag das Konsumentenergebnis definieren lassen**: Hardwareklauseln ersetzen keine durchgängige Arbeitsplatzverantwortung.
:::

:::exam-lens Prüfpunkte für Lernziel itil-1.3 in ITIL Foundation (Version 5)
- Definieren Sie ein **Serviceangebot** mit klarer Zielgruppe, Ergebnis, enthaltenen Fähigkeiten und **expliziten Ausschlüssen**.
- Erkennen Sie, dass **Wert durch Serviceinteraktionen verwirklicht wird**; abprallende Tickets und verlorene Übergabedaten sind Interaktionsmängel, die eine verantwortliche Rolle verlangen.
- Vergeben Sie **Anbieter**, **Konsument** und **Lieferant** als dynamische **Rollen je Interaktion**, nicht als dauerhafte Abteilungstitel.
:::
