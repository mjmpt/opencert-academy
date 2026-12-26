---
id: cissp-l-7.13
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.13
lang: de
title: An Business-Continuity-Planung und -Übungen mitwirken
summary: 'Wie Sicherheit Business Continuity unterstützt: Projektumfang und Governance, Business Impact Analysis, Wiederherstellungsstrategien,
  Planentwicklung, Übungen und Pflege sowie die Sicherheitskontrollen, die während einer Störung weiterlaufen müssen.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/business_impact_analysis
  title: Business impact analysis (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - business impact analysis
- url: https://csrc.nist.gov/pubs/sp/800/84/final
  title: SP 800-84, Guide to Test, Training, and Exercise Programs for IT Plans and Capabilities (NIST)
  checked: 2026-11-25
  expect:
  - exercise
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
Der Kontinuitätsplan eines landesweiten Lebensmittelhändlers wurde vom Facility-Team verfasst und deckt Brände und Überschwemmungen am Hauptsitz ab. Stattdessen tritt ein pandemieähnliches Szenario ein: 40 Prozent des Lagerpersonals sind krank oder drei Wochen in Isolation, ein wichtiger Verpackungslieferant schließt, und Büroangestellte arbeiten von zu Hause aus auf privaten Geräten, weil es nicht genug Laptops gibt. Bestellungen verzögern sich, und ein Angreifer nutzt die Verwirrung mit gefälschten Lieferantenrechnungen aus. Der Vorstand bittet den CISO, dem Business-Continuity-Programm beizutreten und sicherzustellen, dass der nächste Plan Menschen, Lieferanten und Technik abdeckt und die Sicherheit während der Störung aufrechterhält.
:::

## Was Sie wissen müssen

### Business Continuity und Disaster Recovery

**Business Continuity (BC)** hält kritische Geschäftsfunktionen während und nach einer Störung auf einem akzeptablen Niveau am Laufen. **Disaster Recovery (DR)** stellt die IT-Systeme wieder her, die diese Funktionen unterstützen. BC ist umfassender: Es deckt Menschen, Standorte, Lieferanten, Prozesse und Kommunikation ebenso ab wie Technik. DR-Pläne sind ein Teil des BC-Programms.

### Governance und Umfang

Ein BC-Programm benötigt **Unterstützung durch das Top-Management**, einen Sponsor, einen Programmverantwortlichen und einen definierten Umfang (welche Standorte, Prozesse und Szenarien). Sicherheitsexperten wirken im Programmteam neben Fachbereichen, Facility Management, HR, Rechtsabteilung, IT und Kommunikation mit.

### Business Impact Analysis

Die **Business Impact Analysis (BIA)** analysiert Geschäftsfunktionen und die Auswirkungen, die eine Störung auf sie hätte. Schritte:

1. Geschäftsfunktionen und -prozesse samt ihren Verantwortlichen identifizieren.
2. Die Auswirkungen einer Störung im Zeitverlauf bestimmen: finanziell, operativ, rechtlich und regulatorisch, Reputationsschäden sowie Schäden für Menschen.
3. Die **Maximum Tolerable Downtime (MTD)** für jede Funktion festlegen und daraus **RTO** und **RPO** für unterstützende Systeme ableiten.
4. Abhängigkeiten identifizieren: IT-Systeme, Daten, Menschen, Fähigkeiten, Lieferanten, Standorte.
5. Funktionen nach Kritikalität einstufen.

Die Sicherheit liefert wichtige Beiträge: welche Daten sensibel sind, welche Kontrollen selbst in einer Krise gesetzlich vorgeschrieben sind und auf welche Abhängigkeiten (etwa den Identity Provider oder das Schlüsselmanagement) jedes andere System angewiesen ist.

### Risikobewertung für die Kontinuität

Neben der BIA identifiziert eine Risikobewertung die Bedrohungen, die den Betrieb am ehesten stören können: Naturereignisse, Versorgungsausfälle, Cyberangriffe wie Ransomware, Lieferantenausfälle, Pandemien und Verlust von Schlüsselpersonal. Viele Pläne nutzen heute **szenarioagnostische** Ansätze, die für den Verlust einer Ressource (Standort, Personal, IT, Lieferant) planen statt für jede mögliche Ursache.

### Wiederherstellungsstrategien

| Verlorene Ressource | Beispielstrategien |
|---|---|
| Standort | Ausweichbüros, Homeoffice, gegenseitige Vereinbarungen |
| Personal | Kreuzschulungen, dokumentierte Verfahren, Nachfolgepläne, Zeitarbeitskräfte |
| IT-Systeme | DR-Standorte, Cloud-Wiederherstellung, manuelle Behelfslösungen |
| Lieferanten | Zweitlieferanten, Lagerpuffer, Vertragsklauseln zur Kontinuität |
| Daten | Backups, Replikation, Offline-Kopien |

### Planentwicklung

Der BC-Plan dokumentiert Rollen, Aktivierungskriterien, Verfahren zur Fortführung kritischer Funktionen, Kontaktlisten, Kommunikationspläne und die Verknüpfung mit DR-, Krisenmanagement- und Incident-Response-Plänen. Pläne sind knapp, handlungsorientiert und verfügbar, wenn normale Systeme ausgefallen sind.

### Sicherheit während einer Störung

Störungen schaffen Sicherheitslücken, die Angreifer ausnutzen:

- Mitarbeitende arbeiten von neuen Orten aus auf unbekannten Geräten.
- Notfallprozesse überspringen normale Freigaben, etwa bei dringenden Lieferantenzahlungen.
- Überlastete Helpdesks setzen Passwörter ohne ordentliche Prüfung zurück.
- Phishing und Betrug ahmen Krisenmitteilungen nach.

Sicherheitsplanung hält kritische Kontrollen aufrecht: vorab freigegebene sichere Fernzugriffsoptionen, ein Vorrat an verwalteten Geräten oder sicheren virtuellen Desktops, eine auch in der Krise verpflichtende Zahlungsprüfung, Identitätsprüfung bei Passwort-Resets durch den Helpdesk sowie fortlaufendes Monitoring am Ausweichstandort.

### Übungen und Pflege

Pläne werden mit Tabletops, Funktionsübungen und Volltests geübt, wie in NIST SP 800-84 beschrieben. Übungen prüfen Pläne, schulen Mitarbeitende und decken Lücken auf. Das Programm wird gepflegt: Pläne werden mindestens jährlich, nach größeren Änderungen und nach realen Ereignissen überprüft, mit Versionskontrolle und Verteilung an die Personen, die sie benötigen.

### Krisenmanagement und die Verknüpfung zu anderen Plänen

Eine schwere Störung erfordert ein Krisenmanagement-Team aus oberen Führungskräften, das strategische Entscheidungen trifft, externe Stellungnahmen freigibt und Prioritäten setzt, während BC- und DR-Teams die operative Arbeit übernehmen. Die Pläne müssen aufeinander verweisen: Der Incident-Response-Plan kann den BC-Plan auslösen, der wiederum den DR-Plan auslösen kann. Klare Auslöser und Übergaben verhindern, dass zwei Teams am selben Problem arbeiten, während ein drittes Problem unbeachtet bleibt.

## So funktioniert es in der Praxis

### Der verbesserte BC-Plan des Lebensmittelhändlers, Sicherheitsteile

```text
BIA-Ergebnisse (Top-Funktionen):
  Bestellannahme        MTD 24 h    hängt ab von: ERP, Identität, Callcenter, EDI
  Lagerversand          MTD 12 h    hängt ab von: WMS, Personal, Lkw, Verpackungslieferant
  Lieferantenzahlungen  MTD 5 Tage  hängt ab von: ERP-Finanzen, Bankportal, Freigaben

Dem Plan hinzugefügte Sicherheitsanforderungen:
  Remote-Arbeit: 300 virtuelle Desktops in Bereitschaft; keine Privatgeräte für ERP-Zugriff
  Zahlungen: Rückruf-Verifizierung bei jeder Änderung von Bankdaten, auch in einer Krise
  Helpdesk: Skript zur Identitätsprüfung bei Resets; zusätzliches Personal vorab geschult
  Kommunikation: Belegschaft informiert, dass Krisenmeldungen nur über einen Kanal kommen
  Monitoring: SIEM- und EDR-Abdeckung für virtuelle Desktops und Ausweichstandort bestätigt
  Lieferanten: zweiter Verpackungslieferant qualifiziert; Sicherheitsprüfung vorab erledigt

Übungsplan: Tabletop jedes Quartal (wechselnde Szenarien: Ransomware, Personalengpass,
  Lieferantenausfall); jährliche Funktionsübung
```

### Ein Tabletop-Inject, das Sicherheit testet

```text
Inject bei T+2 h: "Die Kreditorenbuchhaltung erhält eine E-Mail vom CEO des
Verpackungslieferanten mit der Bitte, eine dringende Rechnung auf ein neues Bankkonto
zu zahlen, damit die Belieferung weiterläuft."
Erwartete Reaktion: Rückrufverfahren befolgen; nicht zahlen; an Sicherheit melden.
```

:::predict Der Händler verfügt nur noch über einen Vorrat an verwalteten Laptops für zwei Wochen. Personalmangel und die Schließung eines Zulieferers könnten jedoch drei Wochen dauern. Welche Kontinuitätsmaßnahme sollte das Programm vor einer Aktivierung priorisieren?
Das Programm sollte bestimmen, welche Lager- und Bestellfunktionen weiterlaufen müssen, verwaltete Geräte diesen Rollen zuweisen und eine sichere Ausweichlösung für das übrige Personal vereinbaren. Es sollte die Ausweichlösung mit Betrieb, Sicherheit und der zuständigen Person beim Zulieferer abstimmen. Private Geräte sollten nicht spontan zur Standardlösung werden, da ihnen möglicherweise genehmigte Identitäts-, Überwachungs- und Datenschutzkontrollen fehlen. Die BIA sollte Personal- und Geräteabhängigkeiten, die geschäftlichen Auswirkungen eines Ausfalls jeder Funktion sowie die Zeit bis zu einem nicht mehr tragbaren Schaden dokumentieren. Wiederherstellungsziele sollten diese geschäftlichen Entscheidungen widerspiegeln und nicht die Kapazität des Systems, das sich am einfachsten wiederherstellen lässt. Bei der nächsten Übung sollten Geräteknappheit und Ausfall des Zulieferers gemeinsam getestet werden. Dazu gehört auch, wer eine alternative Beschaffung genehmigen kann und wie das Personal verifizierte Anweisungen erhält. Eine erfolgreiche Übung führt zu Verantwortlichen und Fristen für Lücken. Bei der nächsten Überprüfung wird der Fortschritt kontrolliert. Zum Beispiel kann die Serviceverantwortliche die verbleibenden Geräte dem Versandpersonal vorbehalten und für die dritte Woche einen genehmigten Leihgerätepool organisieren. Halten Sie fest, wer jedes Leihgerät abholt, und prüfen Sie vor dem Aufbrauchen des Vorrats, ob darauf die Versandanwendung läuft. Kann ein Zulieferer diesen Termin nicht einhalten, eskalieren Sie den Engpass, solange noch eine andere Möglichkeit verfügbar ist.
:::

:::warning Häufige Fehler
- **BC nur als IT- oder Facility-Projekt behandeln.** Es braucht jeden Geschäftsbereich.
- **Die BIA überspringen.** Ohne sie sind Prioritäten und RTOs bloße Vermutungen.
- **Nur für den Verlust des Standorts planen.** Personal-, Lieferanten- und Cyber-Szenarien sind ebenso wahrscheinlich.
- **Sicherheitskontrollen in einer Krise fallen lassen.** Angreifer nutzen genau diese Lücken aus.
- **Pläne, die niemand übt.** Übungen finden die Lücken, bevor es ein reales Ereignis tut.
- **Veraltete Pläne.** Überprüfen Sie nach Änderungen und mindestens jährlich.
:::

:::exam-lens Prüfungsschwerpunkt
- Business Continuity von Disaster Recovery unterscheiden.
- Die Schritte und Ergebnisse einer BIA beschreiben, einschließlich MTD, RTO und RPO.
- Wiederherstellungsstrategien für den Verlust von Standorten, Personal, IT und Lieferanten empfehlen.
- Erklären, wie Sicherheit BC unterstützt und welche Kontrollen während einer Störung weiterlaufen müssen.
- BC-Übungen und Planpflege beschreiben.
:::

## Zusammenfassung

- BC hält kritische Funktionen am Laufen; DR stellt die IT wieder her, die sie unterstützt.
- Das Programm benötigt Unterstützung der Geschäftsleitung, einen definierten Umfang und bereichsübergreifende Beteiligung.
- Die BIA stuft Funktionen ein und legt MTD, RTO und RPO anhand der Auswirkungen über die Zeit fest.
- Planen Sie für den Verlust von Ressourcen: Standorte, Personal, IT, Daten und Lieferanten.
- Halten Sie Sicherheitskontrollen während Störungen aufrecht; Angreifer zielen auf Krisen ab.
- Üben Sie Pläne regelmäßig und halten Sie sie aktuell.
