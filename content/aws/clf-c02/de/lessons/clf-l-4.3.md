---
id: clf-l-4.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.3]
lang: de
title: "AWS Support und technische Ressourcen: den richtigen Eskalationspfad wählen"
summary: "Ordnen Sie aktuelle AWS-Supportpläne technischen Eskalationen zu, unterscheiden Sie Trusted Advisor von AWS Health und finden Sie passende Dokumentation, Partner, Marketplace oder Missbrauchskanäle."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/awssupport/latest/user/aws-support-plans.html
    title: "AWS Support plans (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["AWS Business Support+", "AWS Enterprise Support", "AWS Unified Operations", "24x7 phone, web, and chat"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/support-plans-eos.html
    title: "Developer, Business, and Enterprise On-Ramp end of support (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["January 1, 2027", "throughout 2026", "AWS GovCloud (US) Region"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["save money", "Service Limits category", "all Trusted Advisor checks"]
  - url: https://docs.aws.amazon.com/health/latest/ug/what-is-aws-health.html
    title: "What is AWS Health? (AWS documentation)"
    checked: 2026-12-24
    expect: ["AWS Health Dashboard", "Amazon EventBridge", "AWS Health API"]
  - url: https://docs.aws.amazon.com/health/latest/ug/cloud-watch-events-integration.html
    title: "Configuring Amazon EventBridge for AWS Health (AWS documentation)"
    checked: 2026-12-24
    expect: ["specific AWS Health events", "when events change"]
  - url: https://docs.aws.amazon.com/marketplace/latest/buyerguide/what-is-marketplace.html
    title: "What is AWS Marketplace? (AWS documentation)"
    checked: 2026-12-24
    expect: ["third-party software"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["AWS Support plans", "AWS knowledge center", "AWS Trust and Safety team"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/support/describe-services.html
    title: "AWS CLI reference: describe-services"
    checked: 2026-12-24
    expect: ["--service-code-list", "SubscriptionRequiredException"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Checkout-Ausfall um 03:00 Uhr
Die Checkout-API eines regionalen Einzelhändlers ist während einer Verkaufsaktion nicht erreichbar. Der Bereitschaftsingenieur benötigt technische Unterstützung, einen kontospezifischen Wartungshinweis von AWS und Hinweise zu einem möglichen Konfigurationsrisiko. Die Betriebsleitung fragt zudem, ob der Supportplan einen benannten Ansprechpartner für Architekturprüfungen vorsieht. Das Team muss jede Anfrage an den richtigen Dienst und Tarif richten statt ein vages Sammelticket zu öffnen.
:::

## Einen Supportplan nach der Anforderung wählen

| Aktueller Plan | Nutzen, wenn das Ticket erfordert | Wichtige Dienstgrenze |
|---|---|---|
| **Basic Support** | Konto- oder Abrechnungshilfe, Quotenerhöhungen, Dokumentation, Foren und grundlegende Dienststatus-Sicht. | Keine technischen Supportfälle mit Cloud Support Engineers. Enthält eine ausgewählte Teilmenge an Trusted-Advisor-Prüfungen. |
| **AWS Business Support+** | 24x7-Zugang zu Cloud Support Engineers per Telefon, Web und Chat sowie über 500 Trusted-Advisor-Prüfungen und AWS Support API. | Aktuelle AWS-Angaben nennen unter 30 Minuten bis zur menschlichen Reaktion bei geschäftskritischem Systemausfall. Prüfen Sie die aktuelle Tarifseite. |
| **AWS Enterprise Support** | Ein benannter Technical Account Manager (TAM), strategische Reviews und bis zu 15 Minuten Reaktionsziel bei produktionskritischen Fällen. | Der benannte TAM und die tiefere proaktive Begleitung sind die zentralen Eskalationsmerkmale. |
| **AWS Unified Operations** | Tiefere operative Partnerschaft für kritische Workloads mit benanntem TAM und Domain Specialist Engineer, Architekturberatung, Event-Management und Runbooks. | Die höchste Zusammenarbeitsstufe, nicht nur ein anderer Name für Standard-Support. |

Support-Leistungen und Plannamen haben sich geändert. Stand **24. Dezember 2026** listet AWS Basic, AWS Business Support+, AWS Enterprise Support und AWS Unified Operations als aktuelle Pläne. Bestehende Kunden von Developer Support und klassischem Business Support können ihre Pläne fortführen oder vor dem 1. Januar 2027 wechseln. Enterprise-On-Ramp-Kunden werden bei Vertragsverlängerung oder in regelmäßigen Wellen im Jahr 2026 nach vorheriger E-Mail-Ankündigung auf Enterprise Support umgestellt. Für GovCloud (US) nennt AWS eine Ausnahme, in der Developer, Business und Enterprise On-Ramp weiterhin verfügbar bleiben. Stellen Sie einen alten Namen nicht als neu wählbaren Plan in einer regulären kommerziellen Region dar.

Veröffentlichte Reaktionszeiten beschreiben den ersten menschlichen Kontakt nach Schweregrad und Tarif, keine Garantie für eine vollständige Behebung in dieser Frist. Wer einen benannten TAM braucht, wählt Enterprise Support oder höher; der Wechsel von Basic zu Business Support+ eröffnet technische Fälle, weist aber noch keinen TAM zu. Kein Supportplan ersetzt ein getestetes Rollback.

## Den Vorfall zu einer präzisen Belegquelle lenken

Trennen Sie beim Checkout-Ausfall zuerst Anwendungssymptome von Ereignissen auf AWS-Seite. Ein Ingenieur kann im AWS Health Dashboard kontospezifische geplante Änderungen und betroffene Ressourcen prüfen. AWS-Health-Ereignisse lassen sich auch über Amazon EventBridge routen, damit das Betriebsteam seinen Vorfallskanal benachrichtigt, sobald passende Ereignisse eintreffen. Das Dashboard und die EventBridge-Zustellung stehen allen AWS-Kunden zur Verfügung. Der Zugriff auf die AWS Health API hängt vom gewählten Plan und dessen regionaler Verfügbarkeit ab. Ein öffentliches Dienststatus-Ereignis beweist noch nicht, dass die eigenen Ressourcen des Händlers betroffen sind; prüfen Sie zuerst Umfang und betroffene Ressourcen, bevor Sie Verkehr umleiten.

AWS Trusted Advisor beantwortet eine andere Frage: „Hat unsere AWS-Konfiguration ein Problem oder eine Optimierungsmöglichkeit?“ Die Empfehlungen umfassen Kostenoptimierung, Leistung, Sicherheit, Fehlertoleranz, Service Limits und Operational Excellence. Basic Support bietet alle Prüfungen der Kategorie Service Limits sowie ausgewählte Sicherheits- und Fehlertoleranzprüfungen, teils mit manueller Aktualisierung. Business Support+, Enterprise Support und Unified Operations bieten sämtliche Trusted-Advisor-Prüfungen und API-Zugriff. Trusted Advisor ist ein Empfehlungsdienst; er setzt Behebungen nicht automatisch um und dient nicht als Ereignis-Feed für einen AWS-Ausfall.

Das Vorfallsteam kann einer einfachen Belegreihenfolge folgen: Dokumentieren Sie betroffenes Konto, Region, Ressourcenkennungen, erste Beobachtungszeit, Fehlermeldung und jüngstes Änderungsfenster. Prüfen Sie AWS Health nach passenden kontospezifischen Ereignissen. Sehen Sie in den öffentlichen Status-Dashboards nach unabhängigen Ereignissen. Prüfen Sie anschließend vertrauenswürdige Betriebstelemetrie und einen Trusted-Advisor-Befund, falls die Ursache in der Konfiguration liegen könnte. Nennt ein AWS-Health-Hinweis eine Wartungsmaßnahme an einer Ressource, erfassen Sie Zieldatum und Verantwortlichen. Empfiehlt ein Trusted-Advisor-Befund eine Netzwerk- oder Sicherheitsänderung, validieren Sie sie vor dem Anwenden im eigenen Änderungsprozess. Behandeln Sie keinen der beiden Befunde als Anweisung für ungeprüfte Produktionsänderungen.

## Passende Hilfe für die Aufgabe finden

AWS Prescriptive Guidance liefert Muster für Migration, Modernisierung und Betrieb. AWS Knowledge Center enthält Antworten auf häufige Fehler und Dienstfragen. AWS re:Post ist die Community-Frage-und-Antwort-Plattform von AWS, auf der sowohl AWS-Mitarbeitende als auch Community-Mitglieder beitragen. Dokumentation und Best-Practice-Leitfäden stehen auch ohne kostenpflichtigen technischen Supportplan bereit. Die praktische Reihenfolge lautet: genaue Dienstdokumentation und Fehlertext durchsuchen; passenden Knowledge-Center-Artikel lesen; Prescriptive Guidance für breitere Muster heranziehen; dann re:Post für Community-Diskussion nutzen. Für Produktionsprobleme, die einen AWS-Ingenieur erfordern, nutzen Sie einen Plan mit technischen Supportfällen.

Für externe Unterstützung umfasst das AWS Partner Network Beratungs- oder Managed-Service-Partner sowie Softwareanbieter. Ein Systems Integrator unterstützt bei Analyse, Migration oder verwaltetem Betrieb; ein Independent Software Vendor liefert ein Produkt, das auf AWS läuft oder sich damit integriert. AWS Marketplace ist ein Katalog zum Entdecken, Kaufen und Bereitstellen von Drittanbieter-Software, Daten und Diensten. Ein Marketplace-Produkt kann auf der AWS-Rechnung erscheinen, es können aber weiterhin die eigenen Supportbedingungen des Anbieters gelten. AWS Professional Services sind hauseigene spezialisierte Beratungsleistungen von AWS, kein Drittanbieter-Angebot im Marketplace.

Melden Sie vermuteten Missbrauch aus AWS-Ressourcen über den Missbrauchskanal an das **AWS Trust and Safety Team**. Beispiele sind unerwünschte E-Mails, Port-Scans, Schadsoftware oder Denial-of-Service-Aktivität. Eine Abrechnungsfrage oder ein normaler Dienstausfall gehören in einen anderen Kanal. Sichern Sie beim Melden Quelladresse, Zeitraum, Ziel und relevante Logs und vermeiden Sie jede Interaktion mit dem mutmaßlichen Akteur. Ein normaler Supportfall ersetzt keine Meldung an Trust and Safety.

Für einen CLI-gestützten Eskalationsprozess rufen Sie zuerst aktuelle Dienst- und Kategoriecodes ab. Die folgende Leseabfrage erfordert Zugriff auf die Support API. Prüfen Sie den betroffenen Dienst und wählen Sie passende Kategorie- und Schweregradcodes, bevor Sie einen Fall anlegen.

```bash
aws support describe-services \
  --region us-east-1 \
  --query 'services[].{Name:name,Code:code,Categories:categories[].code}' \
  --output json
```

## Den Eskalationspfad auf den Checkout-Fall anwenden

Angenommen, der Händler bestätigt, dass sein eigener RDS-Endpunkt nicht erreichbar ist, während Health Checks der Anwendungsaufgaben fehlschlagen. Der Bereitschaftsingenieur erfasst Datenbankkennung, Region, Startzeit, Anwendungsfehler, letzte bekannte erfolgreiche Anfrage und jüngstes Deployment. Listet das AWS Health Dashboard ein betroffenes RDS-Objekt oder eine geplante Änderung, verknüpft der Ingenieur dieses Ereignis im Vorfallsprotokoll. Fehlt ein passendes Ereignis, beweist diese Abwesenheit noch keine korrekte Anwendungskonfiguration; setzen Sie die regulären Gesundheits- und Netzwerkprüfungen fort. Technische Fälle lassen sich nur öffnen, wenn der abonnierte Plan sie umfasst. Die Fallbeschreibung sollte Geschäftswirkung und beobachtete Belege enthalten statt bloß „Datenbank ausgefallen“.

Wünscht das Team 24x7-Zugang zu Ingenieuren, ist Business Support+ die passende aktuelle Planfähigkeit. Erfordert die Anforderung einen benannten technischen Kontoverantwortlichen für jährliche Architekturprüfungen, ist Enterprise Support die niedrigste klar passende Stufe. Unified Operations kommt in Betracht, wenn ein kritischer Workload eine tiefere laufende Betriebspartnerschaft, spezialisierte Ingenieure, Event-Management und vorbereitete Runbooks benötigt. Käufer sollten veröffentlichte Kosten und Leistungsumfang mit dem gewünschten Engagement vergleichen, statt eine Stufe nur nach dem Namen zu wählen. Kein Supportplan entbindet davon, Vorfallsverantwortung zu behalten, Wiederherstellungen zu testen und interne Änderungskontrollen einzuhalten.

:::predict Ein Manager fordert zwei Kontrollen: eine Warnung bei geplanten AWS-Änderungen an einer RDS-Ressource und eine regelmäßige Prüfung auf unverschlüsselten Speicher oder andere Konfigurationsrisiken. Welche Dienste passen, und welcher Tarifhinweis zählt für technische Supportfälle?
Nutzen Sie AWS Health (optional mit Amazon EventBridge) für AWS-seitige Ereignisse mit Bezug zu Konto oder Ressourcen. Nutzen Sie AWS Trusted Advisor für Konfigurationsempfehlungen. Basic Support umfasst keine technischen Fälle mit Cloud Support Engineers; ein aktueller kostenpflichtiger technischer Supportplan wie AWS Business Support+ bietet sie. Ein benannter TAM gehört zu Enterprise Support.
:::

:::warning Ereignis, Befund und Ingenieurantwort nicht verwechseln
AWS Health meldet AWS-Ereignisse und betroffene Ressourcen. Trusted Advisor prüft Konfigurationen gegen Empfehlungen. Ein Supportfall verbindet berechtigte Kunden mit technischem AWS-Personal. Prüfen Sie stets, ob ein Ereignis wirklich Konto oder Ressource nennt, validieren Sie Befunde mit aktuellen Belegen und wählen Sie die Fall-Schwere anhand dokumentierter Auswirkung.
:::

:::exam-lens CLF-C02 Lernziel clf-4.3: technische Ressourcen und Support-Optionen erkennen
Basic deckt Konto- und Abrechnungshilfe sowie Quotenerhöhungen ab. Business Support+ bietet 24x7-Technikfälle und alle Trusted-Advisor-Prüfungen. Enterprise Support ergänzt einen benannten TAM und schnellere Reaktion bei produktionskritischen Fällen. Unified Operations bietet tiefere operative Beratung. Trusted Advisor prüft Konfigurationen, AWS Health meldet Dienst- und Kontoereignisse. Prescriptive Guidance, Knowledge Center und re:Post dienen der Selbsthilfe. AWS Marketplace bietet Drittanbieterprodukte, und AWS Trust and Safety nimmt Missbrauchsmeldungen entgegen.
:::
