---
id: itil-l-4.3
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-4.3]
lang: de
title: "Governance und ihre ermöglichenden Aktivitäten"
summary: "Governance, ihren Zweck und die Aktivitäten erklären, die sie ermöglichen."
origin: ai-draft
sources:
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["Alignment between governance, practices and continual improvement", "Holistic thinking across people, technology and partners"]
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["ITIL Value System", "value chain activities"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Complianceprüfung bei einem regionalen Energieversorger
Eine interne Prüfung deckt zwei Jahre unkoordinierter Entscheidungen auf: Regionalleitungen schlossen eigenständig Lieferantenverträge, gewährten Ausnahmen von der Aufbewahrungsfrist für Kundendaten und genehmigten riskante Abrechnungsänderungen am Wochenende, ohne zentrale Stelle zu informieren. Alle Teams wollten sinnvoll handeln. Trotzdem kann der Vorstand den Aufsichtsbehörden nicht belegen, wer das Gesamtrisiko übernommen hat. Die Governance muss klare Richtung, nachvollziehbare Entscheidungsschwellen und aktive Assurance wiederherstellen, ohne jedes alltägliche Ticket vor einen Vorstandsausschuss zu bringen.
:::

## Bewerten, ausrichten und überwachen: Aufgabe der Governance

**Governance** ist das System, mit dem eine Organisation **gelenkt und kontrolliert** wird. Im ITIL Value System erfüllt sie drei Kernaufgaben:

- **Evaluate (bewerten):** Bedürfnisse der Stakeholder, regulatorische Pflichten, Strategie und aktuelle Belege zu Leistung und Risiko prüfen.
- **Direct (ausrichten):** Verantwortung zuweisen, Policies festlegen, die Risikobereitschaft bestimmen und klare **Entscheidungsrechte und Schwellenwerte** definieren.
- **Monitor (überwachen):** Compliance, Ergebnisse und Ausnahmetrends verfolgen, um zu prüfen, ob die Policies in der Praxis wirken.

Governance **führt nicht den täglichen Betrieb aus**. Wenn ein Governancegremium Routine-Tickets mikromanagt oder jede kleine Standardänderung genehmigt, wachsen Warteschlangen. Teams umgehen dann womöglich die offiziellen Kanäle. Verschwindet Governance dagegen, häufen lokale Teams Risiken für das Gesamtunternehmen an, ohne dass jemand sie sieht.

Beide Extreme schaden dem Energieversorger. In den letzten zwei Jahren fehlten klare Schwellen für **Direct**. So konnten Regionalleitungen ungeprüfte Lieferantenverträge unterschreiben und Regeln zur Aufbewahrung von Kundendaten lokal aussetzen. Dadurch entstand regulatorisches Risiko, das der Vorstand nicht einmal vollständig erfassen konnte. Würde der Vorstand nun jeden routinemäßigen Einkauf über **500 $** oder jeden Standard-Patch an einer Firewall selbst genehmigen, entstünde eine mehrwöchige Warteschlange. Teams könnten Rechnungen aufteilen oder Änderungen außerhalb des Systems organisieren.

Wirksames **Evaluate, Direct und Monitor** hält strategische Richtung und Risikogrenzen auf Leitungsebene klar. Innerhalb vorher vereinbarter Leitplanken können Betriebsteams zügig arbeiten.

## Policies mit Aktivitäten und Schwellen in den Betrieb bringen

Policies steuern den Alltag nur dann, wenn sie durch konkrete **ermöglichende Aktivitäten** und **numerische oder risikobasierte Schwellen** gestützt werden. Jede Person im Team sollte sie nennen können, ohne erst einen Ausschuss anzurufen.

| Ermöglichende Governanceaktivität | Beantwortete Praxisfrage | Kontrolle beim Energieversorger | Warnsignal bei Fehlen |
|---|---|---|---|
| **Entscheidungsrechte und Strukturen** | Wer entscheidet regional, zentral und auf Vorstandsebene? | Regionen genehmigen Standardänderungen, die Zentrale Abrechnungsschemata, der Vorstand regulatorische Risiken | Genehmigungen sind nicht nachvollziehbar, Verträge widersprechen einander |
| **Policies und Risikoschwellen** | Wo endet lokale Freiheit und wann beginnt die Eskalation? | Ausgabenlimits, Aufbewahrungsgrenzen, Fehlerbudget und Risikoschwelle für Wochenendänderungen | Allgemeine Blockaden oder unsichtbares lokales Risiko |
| **Planung und Priorisierung** | Welche Anforderungen erhalten knappe Mittel und Personal? | Portfolio wird nach regulatorischem und Kundenrisiko geordnet | Regionale Wunschprojekte verdrängen verpflichtende Compliancearbeit |
| **Monitoring und Assurance** | Werden Grenzen eingehalten und entstehen die beabsichtigten Ergebnisse? | Gemeinsame monatliche Prüfung von Ergebnissen, Ausnahmen und Auditbelegen | Überraschungen bei einer Aufsichtsprüfung |
| **Lernen aus Policies und Schwellen** | Sind Leitplanken noch realistisch? | Regelmäßige Prüfung bei wiederkehrenden Ausnahmen | Veraltete Grenzen, die Teams still umgehen |

## Freiheit und Kontrolle durch risikobasierte Eskalation ausgleichen

Gute Governance gewährt Teams **schnelle Autonomie unterhalb der Schwelle** und ermöglicht **schnelle, belegte Eskalation oberhalb der Schwelle**:

- **Unterhalb der Schwelle:** Routinearbeit innerhalb der Policy läuft weiter, ohne auf ein Führungsgremium zu warten.
- **Oberhalb der Schwelle:** Grenzfälle gehen mit dokumentierter Begründung und Ablaufdatum an eine namentlich zuständige Person.
- **Wiederkehrende Ausnahmen:** Entstehen legitime Ausnahmen häufig, wertet Governance das als Hinweis, die Schwelle selbst zu überprüfen und anzupassen, statt dauerhafte Umgehungen zu akzeptieren.

```text
Governance-Neustart beim Energieversorger:
- Entscheidungsebenen: Region (Standardbetrieb) | Zentrale (Abrechnung/Lieferant > 50.000 $) | Vorstand (Gesetzespflichten/Daten)
- Ausnahmen:          benannte Risikoverantwortung + dokumentiertes Risiko + Prüfung nach spätestens 90 Tagen
- Schwellenpflege:    halbjährliches Audit, veraltete Grenzen entfernen, neue Regeln ergänzen
```

### Prüfen, ob das Governance-Modell im Alltag wirkt

Eine dreistufige Entscheidungstabelle zu veröffentlichen, beweist noch keine funktionierende Governance. Neunzig Tage nach dem Neustart prüft die interne Assurance-Leitung vier Belege:

1. **Schwellen verstanden:** Fünf Regionalleitungen befragen. Jede Person soll das Lieferantenlimit von **50.000 $**, die Genehmigungsgrenze für Abrechnungsänderungen am Wochenende und den Eskalationsweg für Aufbewahrungsfragen erklären können.
2. **Ausnahmeregister gepflegt:** Prüfen, ob jede aktive Ausnahme eine namentlich zuständige Risikoperson, eine kompensierende Kontrolle und ein festes Ablaufdatum nach **90 Tagen** hat. Abgelaufene Einträge sind zu schließen oder formell zu erneuern, nicht still weiterzuführen.
3. **Tempo unterhalb der Schwelle:** Durchlaufzeit routinemäßiger regionaler Standardänderungen messen. Die zentrale Aufsicht darf risikoarme tägliche Arbeit nicht verlangsamen.
4. **Rückmeldung in die Policy:** Erzeugt eine Policy in einem Quartal **fünf oder mehr** legitime Ausnahmen, wird die Schwelle überarbeitet. Teams werden nicht dafür bestraft, innerhalb einer unpraktischen Regel zu arbeiten.

### Entscheidungsebenen für Lieferanten, Abrechnung und Daten festlegen

Das dreistufige Modell begrenzt Engpässe und erhält zugleich die Verantwortung für das Gesamtrisiko:

- **Region, schnelle lokale Entscheidungen:** Routinemäßige Tarifänderungen, Standardmitteilungen an Kundinnen und Kunden sowie Lieferantenverlängerungen unter **50.000 $** innerhalb vereinbarter Vertragsbedingungen genehmigen.
- **Zentrale, regionsübergreifendes Risiko:** Änderungen am Abrechnungsschema, Lieferantenverträge über **50.000 $** für mehrere Regionen und risikoreiche Wochenendfenster prüfen, in denen eine Kundenunterbrechung droht.
- **Vorstand, gesetzliche Pflichten und Unternehmensrisiko:** Standards zur Datenaufbewahrung setzen, Zielkonflikte bei regulatorischer Compliance entscheiden und Audittrends halbjährlich prüfen, statt einzelne Routinetickets zu lesen.

Eine festgelegte Ablaufprüfung nach **90 Tagen** bringt Risiken wieder ans Licht, bevor eine vorläufige Abkürzung zur dauerhaft unzugewiesenen Praxis wird. Wiederkehrende Ausnahmen zeigen der Assurance-Leitung, wo eine Leitlinie unter Spitzenlast unrealistisch geworden ist. Governance kann Schwellen dann gezielt anpassen, statt Vertrauen durch stillschweigende Umgehungen zu verlieren.

### Ähnliche Prüfungsoptionen zu itil-4.3 unterscheiden

Prüfungsfragen zu Governance testen die Grenze zwischen **Richtung und Aufsicht** und **täglicher Ausführung** sowie den Umgang mit Schwellen:

- Risikobereitschaft, Entscheidungsrechte, Policies und Compliance-Assurance gehören zu **Governance** (**Evaluate, Direct, Monitor**). Routinearbeit innerhalb dieser Grenzen erledigen Betriebsteams.
- Antworten mit Genehmigung des Vorstands für jede kleine operative Änderung oder mit völlig freier lokaler Entscheidung ohne Eskalationsgrenzen sind unplausibel.
- Bevorzugen Sie **risikobasierte Eskalationsstufen**, dokumentierte und befristete Ausnahmen mit benannten Verantwortlichen sowie regelmäßige Policyprüfungen anhand von Ausnahmetrends.

:::predict Vorhersage: Nach der Prüfung nicht genehmigter Regionalverträge schlägt eine Führungskraft vor, dass der Vorstand jeden IT-Einkauf und jeden Änderungsantrag über **500 $** persönlich genehmigt. Warum widerspricht das ITIL-Governance?
**Der Vorschlag verwechselt Governanceaufsicht mit operativer Ausführung.** Wenn auch risikoarme Routineentscheidungen durch den Vorstand müssen, entstehen lange Genehmigungswarteschlangen, die Leistung verzögern und Teams zum Umgehen der Kontrollen bewegen. Risikobasierte Schwellen geben lokale Freiheit innerhalb klarer Grenzen und reservieren zentrale Prüfung für wesentliche Risiken.
:::

:::warning Häufige Governancefehler
- **Aufsicht mit Ausführung verwechseln:** Vorstände setzen Richtung und Grenzen und überwachen. Betriebsteams liefern innerhalb dieser Grenzen.
- **Policies ohne Schwellen formulieren:** Vage Hinweise wie „mit Daten sorgfältig umgehen“ sagen niemandem, wann eine Eskalation nötig ist.
- **Schwellen jahrelang ungeprüft lassen:** Alte Grenzen blockieren normalen Betrieb oder lassen neue regulatorische Risiken durch.
- **Wiederholte Ausnahmen ignorieren:** Häufige Ausnahmen zeigen meist eine überholte Policy, nicht bloß fehlende Disziplin.
:::

:::exam-lens ITIL Foundation (Version 5), Checkpoints zu itil-4.3
- Governance (**Evaluate, Direct, Monitor**, Entscheidungsrechte und Grenzen) von **operativer Ausführung** unterscheiden.
- Auf **risikobasierte Eskalation**, ausdrückliche **Schwellen** und **benannte Verantwortliche für Ausnahmen** achten, nicht auf pauschale zentrale Genehmigung oder völlige lokale Freiheit.
- Erkennen, dass Governance die eigenen **Schwellen anhand von Ausnahmetrends und Auditbelegen überwacht und überprüft**.
:::
