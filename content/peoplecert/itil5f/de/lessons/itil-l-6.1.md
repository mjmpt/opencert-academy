---
id: itil-l-6.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-6.1]
lang: de
title: "KI im Lebenszyklus digitaler Produkte und Services"
summary: "KI, KI-Reife, GenAI und agentische KI definieren sowie KI-Unterstützung und Automatisierung im Lebenszyklus erklären."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["AI-enabled environments", "manage digital products and services"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["automate work, enhance decision-making", "designing, delivering, managing, and improving"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Copilot-Pilot im Einzelhandelssupport prüfen
Ein Einzelhandels-Service Desk testet einen KI-Copilot. Er fasst eingehende Incidents zusammen, entwirft Knowledge-Artikel und schlägt mögliche Ursachen aus früheren Tickets vor. Die Zeit zum Lesen eines Tickets sinkt sichtbar. Bei dünnen historischen Daten formuliert der Copilot jedoch selbstsicher erfundene Lösungen direkt in aktiven Tickets. Damit KI von einer riskanten Demo zu verlässlicher Fähigkeit im Produkt- und Servicelebenszyklus wird, braucht es klare Begriffe (**AI**, **GenAI**, **Agentic AI**, **AI Maturity**) und ausdrückliche Betriebsleitplanken.
:::

## Vier zentrale KI-Begriffe in ITIL (Version 5) unterscheiden

ITIL Foundation (Version 5) unterscheidet vier Begriffe. So wird eine Schreibhilfe nicht mit einem autonomen Agenten verwechselt und der Kauf eines neuen Modells nicht fälschlich als organisatorische Reife bewertet.

| Begriff | Operative Definition | Beispiel im Service Management | Zu beachtende Grenze |
|---|---|---|---|
| **Artificial Intelligence (AI)** | Systeme, die kontextbezogene Aufgaben wie Klassifizierung, Vorhersage, Anomalieerkennung oder Zusammenfassung durchführen | Eingehende Incidents der passenden Warteschlange zuweisen oder Speicherengpässe vorhersagen | Oberbegriff, der keine autonome Entscheidungsbefugnis bedeutet |
| **Generative AI (GenAI)** | KI, die anhand gelernter Muster neue Inhalte wie Text, Code, Zusammenfassungen oder Knowledge-Entwürfe erzeugt | Lösungszusammenfassung oder Statusmeldung für Kundinnen und Kunden entwerfen | Erzeugt plausibel klingende Entwürfe und kann bei dünner Datengrundlage halluzinieren |
| **Agentic AI** | KI, die mehrstufige Abläufe plant, externe Werkzeuge oder APIs aufruft und mit begrenzter menschlicher Steuerung Ziele verfolgt | Ein Agent liest einen Alarm, fragt Telemetrie ab, prüft CMDB-Abhängigkeiten und entwirft ein Change-Ticket | Braucht strenge Werkzeugrechte, Auditspur und klare Aktionsgrenzen |
| **AI Maturity (KI-Reife)** | Wie zuverlässig, konsistent und sicher die Organisation KI in gesteuerte Routinewertströme integriert | Genehmigte Standardwerkzeuge, geschultes Personal, Stichproben zur Genauigkeit, benannte Owners und Abschalter | **Eigenschaft der Organisation, keine Modellversionsnummer** |

## Wo KI im Lebenszyklus von Produkt und Service helfen kann

KI kann in jeder Lebenszyklusphase messbaren Wert schaffen, wenn zugleich klar ist, wer für Entscheidungen mit Kundenwirkung und offizielle Aufzeichnungen verantwortlich bleibt:

| Lebenszyklusphase | Praktische KI-Unterstützung | Verantwortliche menschliche Entscheidung |
|---|---|---|
| **Discover** | Tausende Tickets, Chats und Umfragen gruppieren, um neue Nachfrage- und Fehlermuster zu erkennen | Entscheiden, welche Muster strategische Mittel und Umfang verdienen |
| **Design** | Zielkonflikte zusammenfassen, Anforderungschecklisten entwerfen und Kapazitätsszenarien modellieren | Rechtliche, barrierefreie und risikobezogene Zielkonflikte freigeben |
| **Acquire & Build** | Testfälle, Konfigurationsskripte und Versionshinweise entwerfen | Produktionscode im Peer Review prüfen, testen und genehmigen |
| **Operate, Deliver & Support** | Monitoringereignisse korrelieren, lange Incidentverläufe zusammenfassen und bekannte Workarounds vorschlagen | Kundenzusagen, Prioritätsentscheidungen und offizielle Datensatzänderungen verantworten |

## Leitplanken: unterstützen, Schwellen setzen, Belege sichern

Wer ungeprüfte KI-Ausgaben automatisch in offizielle Produktionsdaten übernimmt, skaliert unauffällige Datenverfälschung mit Maschinengeschwindigkeit. Im Copilot-Pilot sank die Lesezeit, weil Mitarbeitende flüssige Zusammenfassungen überflogen. Dünne Tickethistorien brachten das Modell jedoch dazu, erfundene Registrierungsschlüssel und Erstattungscodes vorzuschlagen, die echte Eskalationen beschädigten. Eine sichere Einführung folgt vier Leitplanken:

1. **Mit risikoarmen, umkehrbaren Aufgaben beginnen:** Zuerst interne Ticketzusammenfassungen und Knowledge-Entwürfe unterstützen. Kundenaktionen und Produktionskonfigurationen bleiben außen vor.
2. **Quellenverweise und Konfidenzschwellen verlangen:** Nur umkehrbare Ausgaben mit hoher Konfidenz automatisch übernehmen. Unsichere oder kundenwirksame Entwürfe gehen in eine menschliche Prüfwarteschlange. Ohne Ticket-ID oder bestätigten Knowledge-Artikel wird ein Entwurf automatisch als unbelegt markiert.
3. **Genauigkeit stichprobenartig prüfen und Ursachen in den Daten beheben:** Ausgaben wöchentlich kontrollieren und Halluzinationen zu fehlenden CMDB-Beziehungen oder veralteten Knowledge-Daten zurückverfolgen. Eine Halluzination kann auf unvollständige Servicemappings statt nur auf einen fehlerhaften Prompt hinweisen.
4. **Owner, Auditspur und Abschalter zuweisen:** Jeder Copilot gilt als verwaltete Servicekomponente. Prompt- und Aktionsverlauf, Incidentpfad und eine namentlich zuständige Person mit sofortiger Abschaltbefugnis gehören dazu.

### GenAI-Entwurf und Agentic-AI-Ausführung unterscheiden

Organisationen vermischen **Generative AI** und **Agentic AI** häufig, wenn sie Berechtigungen entwerfen. Ein GenAI-Assistent kann in einer schreibgeschützten Vorschau eine Incidentzusammenfassung vorschlagen, die eine Supportfachkraft in Sekunden prüft. Ein **Agentic-AI**-Ablauf kann dagegen Telemetrie abfragen, CMDB-Abhängigkeiten untersuchen und über API-Werkzeuge ein Produktions-Change einreichen. Daher braucht er Least-Privilege-API-Bereiche, ausdrückliche Genehmigungsschwellen je Schritt, unveränderbare Aktionsprotokolle und automatische Schutzschalter bei steigender Fehlerrate.

```text
Betriebsleitplanken für den Einzelhandels-Copilot:
- Umfang:       interne Ticketzusammenfassung und KB-Entwurf (Quellenverweise Pflicht)
- Automatik:    nur schreibgeschützte Vorschau; keine direkten Änderungen an geschlossenen Tickets
- Prüftor:      Menschen prüfen jede kundenwirksame Antwort und offizielle Datensatzänderung
- Qualitäts-KPI: wöchentliche Genauigkeitsstichprobe + gesparte Minuten + Ursachen in Datenlücken
- Kontrolle:    benannte Service Owner, vollständige Prompt-/Aktionsspur, dokumentierter Abschalter
```

### Copilot-Nutzen nach vier Wochen Livebetrieb prüfen

Statt die Zahl erzeugter KI-Zusammenfassungen zu zählen, prüft die Service-Desk-Verantwortung vier wöchentliche Kennzahlen gemeinsam:

- **Faktische Genauigkeit in der Stichprobe:** Anteil von **25** zufällig geprüften Zusammenfassungen ohne erfundene Schritte oder defekte Quellenlinks.
- **Netto-Lösungszeit:** Minuten vom Ticketeingang bis zur bestätigten Lösung. So fallen Fälle auf, in denen ein plausibler, aber falscher Entwurf zusätzliche Nacharbeit erzeugt.
- **Behobene Datenlücken:** Anzahl fehlender CMDB-Abhängigkeiten oder veralteter Knowledge-Artikel, die nach Halluzinationen korrigiert wurden.
- **Gesparte Zeit:** Tatsächliche Minuten, die Mitarbeitende nach Abzug zusätzlicher Prüf- und Korrekturarbeit gewinnen.

### Unbemerkte Modellabweichung und veraltetes Wissen verhindern

Copilots verlieren nicht nur am Einführungstag an Qualität. Produktkataloge, Erstattungsregeln und Anwendungstopologien ändern sich monatlich. Ohne laufende Stichproben kann die faktische Genauigkeit von **94 % im ersten Monat** leise auf **72 %** fallen, weil das Modell stillgelegte Knowledge-Artikel oder überholte Service-Owners zitiert. Eine wöchentliche Prüfung von **20 Tickets** zusammen mit dem Archivierungsrhythmus von Knowledge Management hält die Quellensuche aktuell. Die Service Owner muss den Copilot abschalten dürfen, sobald der Anteil halluzinierter Ausgaben die Schwelle überschreitet.

### Ähnliche Prüfungsoptionen zu itil-6.1 unterscheiden

Prüfungsfragen zu KI im Produkt- und Servicelebenszyklus testen Begriffssicherheit und Verantwortungsgrenzen:

- **AI** erledigt kontextbezogene Aufgaben allgemein, **GenAI** erzeugt Entwürfe für Text, Code oder Zusammenfassungen, **Agentic AI** verfolgt mehrstufige Ziele über Werkzeuge und braucht enge Rechte. **AI Maturity** beschreibt gesteuerte organisatorische Integration, keinen Lizenzkauf.
- Menschliche Verantwortung für Kundenzusagen, Risikofreigaben und offizielle Datensatzänderungen bleibt über **Discover, Design, Build und Operate/Support** erhalten.
- Bevorzugen Sie **Quellenlinks, Konfidenzschwellen, Stichproben zur Qualität, Auditspuren** und einen benannten Owner mit Abschaltbefugnis, bevor der Automatisierungsumfang wächst.

:::predict Vorhersage: Eine IT-Leitung kauft Unternehmenslizenzen für das neueste Spitzenmodell und behauptet, die Organisation habe damit „hohe AI Maturity“ erreicht. Warum ist diese Aussage nach ITIL falsch?
**AI Maturity ist eine organisatorische Fähigkeit, kein Softwarekauf.** Reife zeigt sich in gesteuerter Routinenutzung: genehmigte Datenstandards, geschulte Mitarbeitende, Qualitätsstichproben, menschliche Verantwortlichkeit und Incidentbehandlung, wenn KI-Unterstützung versagt.
:::

:::warning Häufige Fehler bei KI im Service Management
- **Entwürfe ungeprüft in offizielle Datensätze schreiben lassen:** GenAI schlägt vor; verantwortliche Menschen prüfen und übernehmen.
- **GenAI mit Agentic AI verwechseln:** Textentwurf ist generativ. Mehrere Werkzeugaufrufe für ein Ziel sind agentisch und erfordern engere Berechtigungen.
- **Quellenlinks weglassen:** Unbelegte Entwürfe kosten Supportteams Zeit und Vertrauen.
- **Einen erfolgreichen Pilot für reifen Betrieb halten:** Eine Demo ersetzt weder Genauigkeitsstichproben und Ownership noch einen Wiederherstellungspfad bei Fehlern.
:::

:::exam-lens ITIL Foundation (Version 5), Checkpoints zu itil-6.1
- **AI**, **Generative AI (GenAI)**, **Agentic AI** und **AI Maturity** in Szenarien sauber unterscheiden.
- Lebenszyklusphasen (**Discover, Design, Build, Operate/Deliver/Support**) realistischen KI-Hilfen zuordnen und Menschen für Zusagen und Aufzeichnungen verantwortlich halten.
- Vor breiterer Automatisierung **Leitplanken** verlangen: Konfidenzschwellen, menschliche Prüfwarteschlangen, Quellenlinks, Auditlogs, Genauigkeitsstichproben sowie benannten Owner mit Abschaltbefugnis.
:::
