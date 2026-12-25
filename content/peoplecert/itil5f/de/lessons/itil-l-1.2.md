---
id: itil-l-1.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.2]
lang: de
title: "Begriffe Erlebnis, Strategie und Transformation"
summary: "Erklären Sie Erlebnis, Strategie und Transformation sowie die Frage, wie jeder Begriff eine Managemententscheidung verändert."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Digital product and service management concepts", "value creation"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Governance-Fall im Programm-Board
Das Programm-Board für den digitalen Arbeitsplatz prüft ein neu eingeführtes Beschäftigtenportal. Die Systemverfügbarkeit liegt bei 99,9 %, doch die Schulungsteilnahme ist gesunken und zwei Finanzabteilungen nutzen im Stillen weiter ihre alten Tabellenkalkulationen, weil Monatsabschlüsse langsamer und unklarer wirkten. In der Runde nennt eine Führungskraft jedes Software-Upgrade eine „Transformation“, eine andere behandelt das Jahresbudget als „Strategie“, und der Support verweist auf Nutzerfrustration. Bevor Mittel für Phase zwei freigegeben werden, braucht das Board scharfe operative Definitionen, die Finanzierungs- und Stilllegungsentscheidungen tatsächlich steuern.
:::

## Erlebnis, Strategie und Transformation durch beobachtbare Tests definieren

In ITIL Foundation (Version 5) zählt Vokabular nur dann, wenn es verändert, wie Führungskräfte Belege prüfen und Ressourcen binden. Jeder der drei Begriffe trägt einen konkreten Governance-Test:

| Governance-Begriff | Operative Definition | Konkreter Nachweistest | Zu verwerfende Scheinvariante |
|---|---|---|---|
| **Erlebnis (Experience)** | Wie ein Konsument ein Angebot während realer Aufgaben wahrnimmt und bewertet | Abgeschlossene Aufgaben ohne Schatten-Workarounds, klare Führung, Vertrauen bei Fehlerbehebung | Technische Verfügbarkeit oder Seitenladezeit in Millisekunden allein |
| **Strategie** | Bewusste Gesamtheit von Entscheidungen, die knappe Ressourcen über einen definierten Zeitraum auf gewählte Ergebnisse lenkt | Benanntes Prioritätsergebnis, Mittelverlagerung UND explizite **Ausschlüsse** (was nicht verfolgt wird) | Jahresbudget-Tabelle oder Wunschliste, die jede Anfrage genehmigt |
| **Transformation** | Nachhaltige Veränderung in der Wertschöpfung und Bereitstellung über Struktur, Kompetenzen, Technologie, Partner und Messgrößen hinweg | Monate veränderten Alltagsverhaltens, stillgelegte Alt-Workarounds und stabil verbesserte Ergebnisse | Werkzeugtausch am Launch-Tag bei unveränderten Gewohnheiten, Anreizen und Kennzahlen |

## Das Erlebnis wird am Punkt der Nutzung beurteilt

Technische Verfügbarkeit und schnelle Serverantworten sind wichtig, doch sie ergeben kein gutes Erlebnis. Ein Portal, das in 200 Millisekunden lädt, aber verwirrende Feldbezeichnungen und stumme Fehlerzustände zeigt, liefert unter Monatsabschlussdruck ein schlechtes Erlebnis. Umgekehrt kann ein geringfügig langsamerer Ablauf hohes Vertrauen gewinnen, wenn Statusmeldungen eindeutig sind, Prüfhinweise genau erklären, wie ein Eintrag korrigiert wird, und der Support in der Abschlusswoche erreichbar bleibt.

Erlebnis umfasst drei praktische Momente im Ablauf des Konsumenten:
- **Klarheit vor dem Handeln**: Erkennt eine Finanzsachbearbeiterin auf einen Blick, welche Felder Pflicht sind, welcher Annahmeschluss gilt und wohin die Zahl als Nächstes geht?
- **Sicherheit während der Ausführung**: Bestätigt das Portal den Eingang eindeutig mit Zeitstempel und Referenznummer, statt endlos zu laden oder ungespeicherte Zeilen zu verlieren?
- **Rückhalt bei Störungen**: Erreicht die nutzende Person bei einem unerwarteten Fehler am 28. des Monats kompetente Hilfe vor Ablauf der Meldefrist?

Lesen Sie **Workarounds** als objektiven Erlebnisbeleg. Führen Mitarbeitende neben einem offiziellen System parallele Tabellen, melden sie damit faktisch, dass der offizielle Weg zu viel Zeit, Klarheit oder Vertrauen kostet. Workarounds als Sturheit abzutun oder Nutzung per Rundschreiben zu erzwingen macht die Führung blind für reale Design- und Supportlücken.

## Strategie erfordert explizite Zielkonflikte und Ausschlüsse

Ein Budget ermöglicht eine Strategie, aber ein Budget allein ist keine Strategie. Ebenso versagt ein Foliensatz mit zwölf Wunschprioritäten ohne Zielkonflikte im Alltag, sobald Engineering und Support an Kapazitätsgrenzen stoßen. Eine echte Strategie benennt:
1. **Das gewählte Ergebnis** über einen festgelegten Zeithorizont, formuliert in messbaren Geschäftszielen statt Produktnamen.
2. **Die finanzierten Prioritäten**, die knappes Personal, Lieferantenkapazität und Managementaufmerksamkeit zuerst erhalten.
3. **Die bewussten Ausschlüsse**: was die Organisation zurückstellt, nicht mehr finanziert oder stilllegt, wenn Ziele konkurrieren.

Prüfen Sie jedes vorgeschlagene Strategiepapier mit der Frage, was gestoppt wird. Wurde nichts ausgeschlossen oder neu priorisiert, beschreibt das Papier Aktivitäten statt strategischer Wahl. Im Portal-Review schafft das zweiquartalige Zurückstellen maßgeschneiderter Abteilungs-Startportale Engineering-Kapazität, um die geführte Validierung zu korrigieren und die Live-Bereitschaft am Monatsende zu besetzen. Ohne diesen Ausschluss zersplittert Engineering seine Stunden auf fünf Sonderportale, während der zentrale Abschlussprozess defekt bleibt.

## Transformation verändert das Betriebsmuster, nicht nur die Software

Ein Altportal durch ein moderneres SaaS-Werkzeug zu ersetzen, während identische Genehmigungsketten, Abteilungssilos und reine Aktivitätskennzahlen bestehen bleiben, ist ein **technisches Upgrade**, keine **Transformation**. Echte Transformation verändert Rollen, Fähigkeiten, Abläufe, Partnerregeln, Anreize und Leistungsmaße gemeinsam, damit alte Gewohnheiten nicht denselben Engpass in neuer Software nachbauen.

Betrachten Sie, was gleichzeitig umgestellt werden muss, damit das Mitarbeiterportal als echte Transformation gilt:
- **Struktur und Rollen**: Wechsel von getrennten Abteilungs-Hilfewarteschlangen zu einem bereichsübergreifenden Service Owner für den Monatsabschluss.
- **Kompetenzen und Verhalten**: Schulung der Finanzteams auf den geführten Portalweg sowie Befähigung der Support-Analysten zur Lösung von Abschlussblockaden statt bloßer Passwort-Resets.
- **Prozesse und Abläufe**: Ablösung mehrstufiger E-Mail-Freigaben durch automatisierte Plausibilitätsprüfungen und einen eindeutigen prüfbaren Einreichungsstatus.
- **Messgrößen und Anreize**: Abschaffung der reinen Ticket-Abschlusszahl als Haupt-KPI zugunsten der Erstabschlussquote beim Monatsende und der Beseitigung paralleler Tabellen.

Erst wenn diese verknüpften Änderungen über mehrere Betriebszyklen tragen, hier nachgewiesen durch drei aufeinanderfolgende Monatsabschlüsse ohne Schatten-Tabellen, kann das Programm-Board eine tatsächliche Transformation bestätigen.

```text
Vorstandsentscheidung (Q2-Review des Arbeitsplatzservices):
- Erlebnisbeleg:        2 Abteilungen nutzen trotz 99,9 % Verfügbarkeit weiter parallele Monatsabschluss-Tabellen
- Strategieergebnis:    Ein verlässlicher Portalweg für den Monatsabschluss innerhalb von 2 Quartalen
- Finanzierte Priorität: Geführte Aufgabenprüfung und Supportbesetzung zum Monatsabschluss
- Ausgeschlossen:       Individuelle Abteilungsportale warten, bis der zentrale Weg verlässlich ist
- Transformationsbeleg: Parallele Tabellen abgeschaltet und 3 Monatsabschlüsse ohne Abbruch
```

### Freigabe der Phase-zwei-Mittel anhand der drei Governance-Tests prüfen

Bevor das Programm-Board Mittel für Phase zwei freigibt, durchläuft der Service Owner drei konkrete Prüfungen, die direkt an den Q2-Beschluss anknüpfen:

1. **Erlebnisprüfung**: Beobachten Sie fünf reale Monatsendsendungen mit Personal aus den beiden nachhinkenden Abteilungen. Prüfen Sie, ob Validierungshinweise Eingabefehler verhindern, ohne dass Mitarbeitende auf private Rechenblätter ausweichen.
2. **Strategieprüfung**: Stellen Sie sicher, dass Backlog-Einträge für abteilungsspezifische Startportale sichtbar unter der expliziten Ausschlussregel geparkt bleiben, damit Engineering auf geführte Validierung und Abschluss-Support fokussiert bleibt.
3. **Transformationsprüfung**: Verfolgen Sie den Abbau paralleler Tabellen, Schulungsabschlüsse und fehlerfreie Ersteinreichungen über drei aufeinanderfolgende Monatszyklen, bevor ein verändertes Betriebsmuster behauptet wird.

Liegt die Verfügbarkeit bei 99,9 %, während parallele Tabellen fortbestehen, wertet das Board diese Lücke als unvollendete Transformation und hält den Ausbau von Phase zwei zurück, statt Startmetriken zu feiern.

### Ähnliche Prüfungsoptionen zu itil-1.2 unterscheiden

Prüfungsfragen zu diesen drei Begriffen koppeln häufig eine attraktive Oberflächenkennzahl an ein tieferes Governance-Versagen:
- Wählen Sie Antworten, die **Erlebnis** über Aufgabenerfüllung, Klarheit, Vertrauen und Abwesenheit von Workarounds messen statt allein über Serverantwortzeit oder Uptime.
- Wählen Sie Antworten, die **Strategie** durch bewusste Zielkonflikte, Ressourcenfokus und **explizite Ausschlüsse** definieren statt durch das Abnicken jeder Anfrage im Budgetplan.
- Wählen Sie Antworten, die **Transformation** als nachhaltigen mehrzyklischen Wandel über Menschen, Struktur, Abläufe, Technologie, Partner und Messgrößen begreifen statt als eintägige Softwareumstellung.

:::predict Vorher einschätzen: Eine Organisation ersetzt ihr altes ITSM-Ticketsystem in sechs Wochen durch eine moderne Cloud-Plattform, behält aber exakt dieselben Freigabe-Engpässe, Abteilungsübergaben und Ticketvolumen-KPIs bei. Der Programmsponsor verkündet am Go-Live-Tag „digitale Transformation abgeschlossen“. Erfüllt dies die ITIL-Definition von Transformation?
**Nein.** Ein Werkzeug auszutauschen, ohne Betriebsstruktur, Kompetenzen, Abläufe, Anreize und Messgrößen zu verändern, ist ein Technologiewechsel oder Upgrade. Transformation ist erst bewiesen, wenn sich das zugrunde liegende Muster der Wertschöpfung dauerhaft verschiebt.
:::

:::warning Häufige Boardroom-Fallen bei diesen drei Begriffen
- **Technische Verfügbarkeit mit Erlebnis gleichsetzen**: Verfügbarkeit misst einen System-Output, während Erlebnis Aufgabensicherheit, Klarheit und Erholung erfasst.
- **Eine Budgetliste als Strategie bezeichnen**: Finanzierung ohne explizite Priorität und Ausschluss lässt Teams weiter um dasselbe knappe Personal konkurrieren.
- **Transformation am Starttag verkünden**: Der Go-Live beweist die Umsetzung einer Änderung; anhaltender Verhaltenswandel und stillgelegte Workarounds beweisen Transformation.
- **Schatten-Tabellen abtun**: Inoffizielle Workarounds sind eindeutige Belege dafür, dass das offizielle Erlebnis unter Druck versagt.
:::

:::exam-lens Prüfpunkte für Lernziel itil-1.2 in ITIL Foundation (Version 5)
- Prüfen Sie jede Aussage zum **Erlebnis** anhand realer Aufgabenerfüllung, Nutzerbewertung sowie Vorhandensein oder Fehlen von Workarounds.
- Erkennen Sie **Strategie** an expliziter Priorität, Ressourcenlenkung und **bewusstem Ausschluss** konkurrierender Anfragen.
- Trennen Sie einen einmaligen Tool-Wechsel von **Transformation**, die Struktur, Kompetenzen, Technologie, Partner und Kennzahlen nachhaltig verändert.
:::
