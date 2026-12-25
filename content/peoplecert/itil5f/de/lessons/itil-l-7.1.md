---
id: itil-l-7.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-7.1]
lang: de
title: "ITIL und DevOps"
summary: "Erklären, wie ITIL und DevOps sich im Lebenszyklus digitaler Produkte und Services ergänzen."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["works alongside frameworks such as PRINCE2", "governance, project management, and delivery frameworks"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["The guiding principles that inform practical decision-making", "The practices that enable digital product and service delivery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Stillstand zwischen Release-Pipeline und Change-Gremium
Ein Team für digitale Produkte erstellt und testet Software mehrmals täglich über automatisierte CI/CD-Pipelines. Releases bleiben dennoch **drei Wochen** liegen, bis ein monatlich tagendes Change Advisory Board (CAB) unterschreibt. Der Betrieb wehrt sich gegen schnellere Releases, weil die Entwicklung ohne Monitoring-Dashboards, Support-Runbooks oder getestete Rollbackpläne ausliefert. Der Stillstand endet erst, wenn klar ist: **ITIL und DevOps ergänzen sich** in einem gemeinsamen Produkt- und Servicelebenszyklus.
:::

## Ergänzung statt Konkurrenz: der Beitrag beider Ansätze

„ITIL gegen DevOps“ als Wettbewerb zu behandeln, ist ein verbreiteter Organisationsfehler. Beide lösen unterschiedliche Teile der Ende-zu-Ende-Wertschöpfung:

- **DevOps ohne ITIL-Disziplin** liefert Code schnell in den Betrieb, erzeugt aber undokumentierte Betriebsschulden, ungeklärte Lieferantenabhängigkeiten, unklare Risikoschwellen und uneinheitliche Incidentbehandlung.
- **ITIL ohne DevOps-Feedback** steuert langsame, seltene Releases. Teams erfahren erst Monate später, was Konsumentinnen und Konsumenten brauchen, und nutzen Papierarbeit statt automatisierter Belege.

Im selben Lebenszyklus liefert **DevOps Tempo, Automatisierung und schnelles Feedback**. **ITIL** steuert Serviceziele, Risiken und strukturierte Practices. Gemeinsam bauen sie den dreiwöchigen CAB-Rückstand ab, ohne die Produktion unüberwachten oder nicht rücksetzbaren Releases auszusetzen.

### Risikogestuftes Change Enablement ermöglicht schnelle CI/CD-Pipelines

Ein monatliches CAB behandelt einen risikoarmen CSS-Fehler wie eine Änderung am zentralen Zahlungsdatenbankschema. **Risikogestuftes Change Enablement** ersetzt diese Einheitsprüfung:

- **Vorab genehmigte Standard Changes:** Routinemäßige, umkehrbare Releases bestehen automatisierte Unit- und Integrationstests, Sicherheitsscan, Peer Review und getesteten Rollback in der Pipeline. Sie werden automatisch ausgerollt, solange der Service innerhalb seines monatlichen Zuverlässigkeits-**Error-Budgets** bleibt.
- **Risikogeprüfte Normal Changes:** Änderungen mit großer Wirkung, etwa Schemaänderungen, Wechsel des Zahlungsdienstleisters oder regulatorische Anpassungen, lösen gezielte Peer- und Risikoprüfung aus. Sie nutzt dieselben Pipelinebelege statt manueller Word-Formulare.
- **Emergency Changes:** Korrekturen kritischer Ausfälle werden mit Freigabe durch den Service Owner beschleunigt. Eine verpflichtende Dokumentation nach der Umsetzung erhält die Auditierbarkeit.

## Verbindungspunkte zwischen DevOps und ITIL Practices

| Fähigkeit | DevOps-Beitrag | ITIL-Beitrag | Gemeinsames Ergebnis |
|---|---|---|---|
| **Change-Entscheidungen** | Automatisierte Tests, Peer Code Review, Sicherheitsscans, unveränderbare Deployment-Logs | Risikostufen, Vorabgenehmigung von Standard Changes, **Change Enablement** | Risikoarme Changes laufen bei belegtem Pipelineerfolg automatisch durch; Hochrisiko wird gezielt eskaliert |
| **Zuverlässigkeit und Betrieb** | Infrastructure as Code, Telemetrie, automatisierter Rollback, Produkt-Ownership im Bereitschaftsdienst | **Service Level Objectives (SLOs)**, Error-Budgets, benannter Service Owner | Monitoring, Runbooks und Rollback sind vor dem Release Teil der Definition of Done |
| **Aus Fehlern lernen** | Schuldarme Post-Incident-Prüfungen, schnelle Hotfixes | **Incident Management**, **Problem Management**, **Continual Improvement** | Wiederholte Incidents werden als dauerhafte Korrektur ins Produkt-Backlog übernommen |
| **Wert messen** | Deploymenthäufigkeit, Lead Time, mittlere Wiederherstellungszeit | Kundenergebnisse, Erfahrungswerte, Gesamtkosten des Services | Tempo und Stabilität verbessern sich gemeinsam |

## Übergabemauern durch gemeinsame Verantwortung ersetzen

Wenn Entwicklung Code „über den Zaun“ in den Betrieb wirft, entstehen langsame Releases und fragile Produktionssysteme. Gemeinsame DevOps- und ITIL-Arbeit beseitigt die Mauer auf zwei Wegen:

1. **Automatisierte Belege ersetzen Papierunterschriften:** Change Enablement bezieht echte CI/CD-Testergebnisse, Peer Reviews und Error-Budget-Status direkt aus der Pipeline. Screenshots in manuelle Formulare zu kopieren ist nicht erforderlich.
2. **Gemeinsame Serviceverantwortung:** Produktteams planen Monitoring, Alarme, Runbooks und Rollbacktests in jeden Sprint ein. Ein benannter Service Owner verfolgt Kundenergebnisse, Lieferantenabhängigkeiten und kontinuierliche Verbesserung über den gesamten Lebenszyklus.

```text
Gemeinsame DevOps- und ITIL-Releasevereinbarung:
- Serviceziel:      Checkout-SLO 99,9 % + monatliches Error-Budget des Service Owners
- Pipelinebeleg:    automatisierte Tests + Sicherheitsscan + Peer Review + getesteter Rollback
- Change-Regel:     Standardstufe automatisch genehmigt, wenn Pipeline besteht und Error-Budget > 20 %
- Rückkopplung:     P1/P2-Incidents und Problem-Datensätze automatisch im nächsten Sprint-Backlog
```

### Error-Budget und Definition of Done durchsetzen

Drei schnelle Deployments verursachen Checkout-Timeouts und verbrauchen innerhalb von **zehn Tagen 85 %** des monatlichen Error-Budgets. Es bleiben **15 %**, also weniger als die Freigabeschwelle von **20 %**. Die automatische Freigabe pausiert. Sprintkapazität wechselt von neuen Funktionen zu Ursachenbehebung im **Problem Management**, besserer Telemetrie und gehärtetem Rollback, bis der Checkout wieder stabil ist.

Bei der monatlichen Prüfung werden drei Belege kontrolliert:

1. Anteil der Standard-Pipeline-Releases ohne manuelle Gremienverzögerung bei eingehaltenem **99,9-%-SLO**.
2. Monitoringalarme, Support-Runbooks und getestete Rollbacks als Teil der **Definition of Done** jedes Sprints.
3. Anteil wiederkehrender Ursachen von P1/P2-Incidents, die direkt im nächsten Produktentwicklungssprint landen.

Die Error-Budget-Regel macht aus Pipelinebelegen eine konkrete Freigabeentscheidung. Ein bestandenes Sicherheitsscan allein reicht nicht: Die Standardfreigabe gilt nur, wenn der Checkout zugleich sein **99,9-%-SLO** hält und mehr als **20 %** des Monatsbudgets verfügbar sind. Wird die Schwelle unterschritten, pausiert die Automatik. Neue Funktionen warten, während Teams die Zuverlässigkeit mit Ursachenbehebung, zusätzlicher Telemetrie und überprüftem Rollback wiederherstellen. Das ist keine Rückkehr zum monatlichen CAB, sondern eine überprüfbare, risikogestufte Regel.

Auch bei einer Normal Change bleiben die Pipelineergebnisse nützlich. Peer Review, Testergebnisse und Sicherheitsbefunde bilden den Nachweis für eine gezielte Risikoprüfung. Das Gremium bewertet dadurch konkrete Auswirkungen und Abhängigkeiten, statt dieselben Unterlagen manuell neu zu erfassen. Bei einer Emergency Change beschleunigt die Freigabe durch den Service Owner die Wiederherstellung; die nachträgliche Dokumentation hält den Auditpfad offen.

### Gemeinsame Build-and-Run-Verantwortung in jedem Sprint

Die Betriebsgruppe in „DevOps“ umzubenennen genügt nicht. Das Produktteam reserviert in jedem Feature-Sprint Kapazität für Betriebsbereitschaft und Zuverlässigkeit:

- **Betriebsfähigkeit in der Definition of Done:** Ein Checkout-Feature ist nach dem Merge in `main` noch nicht fertig. Gesundheitsalarme, aktuelle Support-Runbooks und verifizierter Rollback müssen im selben Pull Request enthalten sein.
- **Schuldarme Prüfung in Problem Management überführen:** Löst ein Deployment Checkoutfehler aus, prüfen Entwicklung und Support die Ursache innerhalb von **48 Stunden** gemeinsam **30 Minuten** lang. Sie ergänzen dauerhafte Regressionstests, statt sich in getrennten Ticketwarteschlangen zu beschuldigen.
- **Gemeinsame Wertkennzahlen:** Produktleitung und Betrieb prüfen Deploymenthäufigkeit und Lead Time neben Checkout-Abschlussquote, Error-Budget und Supportkosten je Transaktion. So feiert niemand **20 Releases pro Woche**, während die Zuverlässigkeit sinkt.

### Ähnliche Prüfungsoptionen zu itil-7.1 unterscheiden

- Antworten ablehnen, die **DevOps als Ersatz für ITIL** darstellen oder ein **manuelles CAB für jeden routinemäßigen CI/CD-Commit** verlangen.
- **Automatische Test-, Sicherheits- und Peer-Review-Belege** aus der Pipeline in risikogestuftes Change Enablement leiten, gesteuert durch **SLOs und Error-Budgets**.
- Gemeinsame Verantwortung, eingebaute Betriebsfähigkeit (Monitoring, Runbooks, Rollback) und Problem Management als Weg wiederkehrender Ursachen ins Produkt-Backlog bevorzugen.

:::predict Vorhersage: Continuous Deployment veröffentlicht **20 Releases pro Woche**. Checkoutfehler verdoppeln sich, weil das Team Error-Budgets ignoriert und Monitoring-Dashboards auslässt. Welche Hälfte der DevOps- und ITIL-Zusammenarbeit fehlte?
**ITIL-Servicegovernance und Zuverlässigkeitsziele: SLOs, Error-Budgets, Betriebsfähigkeitsstandards und Rückmeldung aus Problem Management.** DevOps automatisiert Build und Deployment. ITIL legt Ergebnisgrenzen und Risikokontrollen fest, deren Belege die Pipeline vor einem Release prüfen muss.
:::

:::warning Häufige Fehlmuster bei ITIL und DevOps
- **ITIL und DevOps als Gegensätze behandeln:** Keiner ersetzt den anderen; beide stärken denselben Lebenszyklus.
- **Risikoarme automatisierte Releases durch monatliche Unterschriftengremien schicken:** Pipelinebelege stattdessen für risikogestufte Freigaben verwenden.
- **Nur Deploymentzahlen messen:** Häufige Releases ohne Konsumentenergebnis und Stabilitätskennzahlen messen Bewegung, nicht Wert.
- **Wiederkehrende Incidents in der Service-Desk-Warteschlange versanden lassen:** Problem Management direkt mit Produkt-Backlogs verbinden.
:::

:::exam-lens ITIL Foundation (Version 5), Checkpoints zu itil-7.1
- **Ergänzung** wählen: ITIL und DevOps arbeiten in einem Lebenszyklus zusammen, statt einander zu ersetzen.
- **CI/CD-Pipelinebelege steuern Change Enablement**, **SLOs und Error-Budgets begrenzen Releases**, Incident- und Problem-Daten fließen in Produkt-Backlogs.
- **Gemeinsame Verantwortung** mit Monitoring, Runbooks und Rollback gegenüber Build-vs-Run-Übergabemauern bevorzugen.
:::
