---
id: cissp-l-8.4
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-8.4
lang: de
title: Die Sicherheitsauswirkungen erworbener Software bewerten
summary: 'Bewertung von Software, die Sie kaufen oder übernehmen: Standardsoftware (COTS), Open Source, Drittanbieter-Eigenentwicklung, Managed
  Services und Cloud-Dienste in IaaS, PaaS und SaaS mithilfe von Supply Chain Risk Management, SBOMs und Verträgen.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/161/r1/upd1/final
  title: SP 800-161 Rev. 1, Cybersecurity Supply Chain Risk Management Practices (NIST)
  checked: 2026-11-25
  expect:
  - supply chain
- url: https://www.cisa.gov/sbom
  title: Software Bill of Materials (CISA)
  checked: 2026-11-25
  expect:
  - software bill of materials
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
Ein Krankenhausverbund plant in einem Quartal drei Softwarekäufe: ein kommerzielles Radiologie-Bildgebungssystem zur lokalen Installation, eine Open-Source-Analysebibliothek, die das Datenteam nutzen möchte, und eine SaaS-Terminplanungsplattform für 20.000 Patienten. Im vergangenen Jahr traf eine Schwachstelle in einer weit verbreiteten Protokollierungsbibliothek Dutzende Produkte des Krankenhauses, und es dauerte Wochen herauszufinden, welche betroffen waren. Der CISO möchte eine wiederholbare Methode, um die Sicherheitsauswirkungen erworbener Software vor dem Kauf und während der Nutzung zu bewerten und zu wissen, was in jedem Produkt steckt.
:::

## Was Sie wissen müssen

### Warum erworbene Software bewertet werden muss

Die meiste Software, die eine Organisation betreibt, wurde von jemand anderem geschrieben. Die Organisation kann nicht alles selbst prüfen, bleibt aber für das Risiko rechenschaftspflichtig. Erworbene Software bringt die Sicherheitspraktiken des Lieferanten, die eigenen Zulieferer des Lieferanten und dessen Fähigkeit zur Reaktion auf Schwachstellen mit. NIST SP 800-161 Rev. 1 beschreibt Praktiken des **Cybersecurity Supply Chain Risk Management (C-SCRM)** für den Umgang mit diesen Risiken.

### Arten erworbener Software

| Art | Kontrolle über Code | Hauptrisiken | Wichtige Bewertungsmaßnahmen |
|---|---|---|---|
| Commercial Off-the-Shelf (COTS) | Keine; Kontrolle liegt beim Hersteller | Herstellerschwachstellen, langsame Patches, unsichere Standardwerte, Supportende | Sicherheitspraktiken des Herstellers, Patch-Historie, Härtungsleitfäden, Support-Lebenszyklus |
| Open Source | Code sichtbar; Pflege durch Community oder Stiftung | Ungepflegte Projekte, verwundbare oder schädliche Pakete, Lizenzprobleme | Projektgesundheit, Maintainer, Release-Aktivität, SCA-Scans, Lizenzprüfung |
| Von Dritten entwickelt (Individualsoftware) | Vertrag regelt Rechte | Qualität der Entwicklerpraktiken, Eigentum an Code und Fixes | Vertragliche Sicherheitsanforderungen, Code-Review-Rechte, Tests, Escrow |
| Managed Services | Anbieter betreibt Systeme für Sie | Zugriff des Anbieters auf Ihre Daten und Systeme | Kontrollen des Anbieters, Prüfberichte, Zugriffsmanagement, Vorfallspflichten |
| Cloud-Dienste (IaaS, PaaS, SaaS) | Variiert je nach Modell | Lücken bei geteilter Verantwortung, Konfigurationsfehler, Datenstandort | Prüfberichte, Konfigurationsoptionen, Datenschutz, Ausstiegsplan |

### Cloud-Servicemodelle und geteilte Verantwortung

- **IaaS**: Der Anbieter betreibt die physische Infrastruktur und Virtualisierung; der Kunde verwaltet Betriebssysteme, Anwendungen, Daten und einen Großteil der Konfiguration.
- **PaaS**: Der Anbieter verwaltet zusätzlich Betriebssystem und Laufzeitumgebung; der Kunde verwaltet Anwendungen, Daten und Zugriffe.
- **SaaS**: Der Anbieter verwaltet fast alles; der Kunde verwaltet Benutzer, Zugriffseinstellungen, Daten sowie die Konfiguration und Nutzung des Dienstes.

In jedem Modell bleibt der Kunde für seine Daten, Identitäten und Zugriffsentscheidungen verantwortlich. Bewertungen prüfen, was der Kunde konfigurieren kann und welche Nachweise der Anbieter für den Rest liefert.

### Software Bill of Materials

Eine **Software Bill of Materials (SBOM)** ist eine formale Liste der Komponenten, aus denen eine Software besteht, einschließlich Open-Source- und kommerzieller Bestandteile mit Versionen und Abhängigkeiten. Die CISA fördert SBOMs zur Verbesserung der Transparenz. Mit SBOMs von Lieferanten kann eine Organisation schnell beantworten, ob sie von einer neu bekannt gewordenen Schwachstelle in einer Komponente betroffen ist. Lieferanten können zudem angeben, ob eine bekannte Schwachstelle in ihrem Produkt tatsächlich ausnutzbar ist.

### Bewertungsmethoden

- **Sicherheitsfragebögen** und Nachweisanforderungen, ausgerichtet an einem Framework.
- **Unabhängige Prüfberichte**, wie SOC 2 Type II oder ISO/IEC-27001-Zertifikate, mit Blick auf den Geltungsbereich (Scope).
- **Erklärungen zur sicheren Entwicklung**, zum Beispiel nach dem NIST SSDF.
- **Technische Tests** der Produkte vor der Einführung, sofern Lizenzen dies erlauben: Schwachstellenscans, Konfigurationsprüfungen, Penetrationstests.
- **Schwachstellen- und Patch-Historie**: Wie schnell behebt und meldet der Hersteller Probleme?
- **Finanzielle und betriebliche Stabilität** des Lieferanten sowie Daten zum Support-Lebenszyklus.

### Verträge

Verträge machen Erwartungen zu Pflichten: Sicherheitsanforderungen, Recht auf Audits oder Erhalt von Prüfberichten, Fristen für Schwachstellenbenachrichtigung und Behebung, Meldefristen bei Sicherheitsvorfällen, Datenstandort und Verarbeitung, Regeln für Subunternehmer, SBOM-Lieferung, Ankündigungsfrist für Supportende sowie Ausstiegs- und Datenrückgabebedingungen. Bei Individualentwicklung schützt ein **Source Code Escrow** den Kunden, falls der Entwickler die Unterstützung des Produkts einstellt.

### Laufende Überwachung

Die Bewertung endet nicht beim Kauf. Überwachen Sie Herstellerhinweise, gleichen Sie SBOM-Komponenten mit neuen Schwachstellen ab, prüfen Sie Audit-Berichte jährlich und bewerten Sie neu, wenn sich Produkt, Lieferant oder Nutzung ändern.

### Ausstiegsplanung und Datenrückgabe

Erworbene Software und Dienste müssen auch daraufhin bewertet werden, wie sie enden. Vor Vertragsunterzeichnung fragt der Käufer, wie Daten am Vertragsende zurückgegeben werden, in welchem Format, innerhalb welcher Frist und wie der Lieferant die Löschung aus Produktionssystemen und Backups nachweist. Bei Software kann ein Quellcode-Escrow den Käufer schützen, falls der Lieferant ausfällt, und ein dokumentierter Migrationspfad vermeidet eine Bindung an ein Produkt, das keine Sicherheitsupdates mehr erhält. Ein zu Beginn verfasster Ausstiegsplan ist weitaus günstiger als einer, der während eines Streits verhandelt wird.

## So funktioniert es in der Praxis

### Die drei Bewertungen des Krankenhauses

```text
Radiologiesystem (COTS, vor Ort)
  SOC 2 Type II des Herstellers und Patch-Historie (Median 21 Tage für kritische Fixes)
  SBOM vertraglich gefordert; Härtungsleitfaden angewendet; System in einem Medizingeräte-VLAN
  Supportende 2031 erfasst; Vertrag: 72 Std. Benachrichtigung bei kritischen Schwachstellen

Analysebibliothek (Open Source)
  Projektgesundheit: aktive Maintainer, aktuelle Releases, Sicherheitsrichtlinie veröffentlicht
  SCA-Scan: zwei verwundbare transitive Abhängigkeiten -> feste Versionen pinnen
  Lizenz: permissiv, von Rechtsabteilung freigegeben; in interne Liste freigegebener Komponenten aufgenommen

Terminplanungsplattform (SaaS)
  Geteilte Verantwortung: Krankenhaus verwaltet SSO, Rollen, Datenexporte, Aufbewahrungseinstellungen
  Nachweise: SOC 2 Type II (Sicherheit, Verfügbarkeit, Vertraulichkeit), Pentest-Zusammenfassung
  Daten: Patientendaten im Inland gespeichert; Verschlüsselung im Ruhezustand; Meldung bei Vorfällen binnen 24 Std.
  Ausstieg: vollständiger Datenexport im Standardformat innerhalb von 30 Tagen nach Kündigung
```

### Reaktion auf die nächste Bibliotheks-Schwachstelle

Wenn eine neue Lücke in einer verbreiteten Komponente gemeldet wird, durchsucht das Sicherheitsteam das SBOM-Inventar, findet die betroffenen Produkte in Minuten und prüft anschließend die Herstellerhinweise zum Status der Behebung.

:::predict Der Anbieter des Terminplanungssystems stellt einen aktuellen Prüfbericht bereit. Dessen Umfang schließt jedoch den Mandantendienst aus, in dem Patientendaten gespeichert werden sollen. Reicht der Bericht als Beleg für die Genehmigung aus?
Nein. Fordern Sie Belege an, die den Mandantendienst und die dazugehörigen Kontrollen abdecken, etwa einen passend abgegrenzten unabhängigen Bericht oder konkrete Kontrolldokumentation. Prüfen Sie die Zuständigkeiten der Kundschaft und vertragliche Zusagen zu Zugriff, Vorfallmeldungen, Datenrückgabe und Löschung. Lassen Sie die Lücke im Umfang offen, bis Belege oder eine genehmigte Risikoentscheidung sie behandeln.
:::
```oca-lab
{
  "id": "cissp-8-4-supplier-scope",
  "type": "branch",
  "title": "Belege des Anbieters bewerten",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "Ein Krankenhaus erwägt einen SaaS-Terminplanungsdienst für Patientenakten. Der Prüfbericht des Anbieters schließt den Mandantendienst aus. Welche Belege sollte der Einkauf anfordern?",
      "choices": [
        {
          "label": "Belege zum Mandantendienst und den dazugehörigen Kontrollen",
          "verdict": "best",
          "outcome": "Die Bewertung bezieht sich auf den Dienst und die Daten der geplanten Nutzung.",
          "explain": "Der Prüfungsumfang muss zum bewerteten Dienst passen.",
          "next": "terms"
        },
        {
          "label": "Auf Grundlage des Namens des Anbieters und der allgemeinen Zusammenfassung des Berichts genehmigen",
          "verdict": "avoid",
          "outcome": "Für den Mandantendienst besteht weiterhin eine wesentliche Beleglücke.",
          "explain": "Ein Bericht kann keine Schlussfolgerungen zu einem Dienst stützen, den er ausschließt."
        }
      ]
    },
    "terms": {
      "prompt": "Der Anbieter legt einen passend abgegrenzten Bericht vor. Im Vertragsentwurf fehlen jedoch Angaben zu Meldungen bei Datenschutzverletzungen und zur Rückgabe von Patientendaten. Was sollte das Krankenhaus tun?",
      "choices": [
        {
          "label": "Fortfahren und den Umgang mit Daten erst beim Ende des Dienstes aushandeln",
          "verdict": "avoid",
          "outcome": "Dem Krankenhaus fehlen möglicherweise durchsetzbare Pflichten zu Vorfällen und zum Vertragsende.",
          "explain": "Regelungen zum Vertragsende und zu Vorfällen lassen sich nach der Unterzeichnung schwerer vereinbaren."
        },
        {
          "label": "Meldepflichten sowie Bedingungen für Datenrückgabe und Löschung vor der Genehmigung klären",
          "verdict": "best",
          "outcome": "Der Vertrag legt wichtige Pflichten bei Vorfällen und beim Ende des Dienstes fest.",
          "explain": "Vertragsbedingungen machen Erwartungen und Zuständigkeiten des Anbieters ausdrücklich."
        }
      ]
    }
  }
}
```

Das Krankenhaus sollte einen Anbieter anhand des tatsächlich genutzten Dienstes und der darin verarbeiteten Daten bewerten. Ein Prüfbericht ist erst nach Prüfung des Zeitraums, Umfangs, der Ausnahmen und ergänzender Kundenkontrollen aussagekräftig. Ein Sicherheitsfragebogen kann Lücken aufzeigen. Die Antworten sollten aber durch Belege wie Richtlinien, Testzusammenfassungen oder Vertragsbedingungen gestützt sein. Für die Terminplanungsplattform muss das Krankenhaus prüfen, welche Identitätseinstellungen es selbst steuert, wie Patientenakten exportiert werden und was bei Vertragsende mit Sicherungskopien geschieht. Beim Bildgebungsprodukt sind Patch-Zusagen ebenso wichtig wie die Fähigkeit des Anbieters, ein sicheres Aktualisierungsverfahren für die installierte Umgebung bereitzustellen. Eine SBOM schafft Transparenz über Komponenten. Der Käufer braucht außerdem eine Möglichkeit, Aktualisierungen zu erhalten und Komponentenbefunde betroffenen Produktversionen zuzuordnen. Diese Prüfungen sollten den geschäftlichen Auswirkungen entsprechen und bei Änderungen des Anbieters, Produkts oder Einsatzzwecks wiederholt werden. Einkauf, Sicherheit, Recht und Dienstverantwortliche bringen jeweils unterschiedliche Belege ein. Der Entscheidungsdatensatz sollte offene Lücken und die für ihre Annahme zuständige Person nennen.

:::warning Häufige Fehler
- **Annehmen, dass Hersteller die gesamte Sicherheit übernehmen.** Geteilte Verantwortung lässt echte Aufgaben beim Kunden.
- **Open Source ohne Prüfung der Projektgesundheit nutzen.** Ungepflegte Komponenten bleiben verwundbar.
- **Ohne Sicherheitsklauseln im Vertrag kaufen.** Nach der Unterschrift ist die Verhandlungsmacht weg.
- **Prüfberichte lesen, ohne den Scope zu prüfen.** Der von Ihnen genutzte Dienst könnte ausgeschlossen sein.
- **Kein Komponenten-Inventar.** Ohne SBOMs dauert die Auswirkungsanalyse Wochen.
- **Supportende und Ausstieg vergessen.** Planen Sie das Ende, bevor Sie beginnen.
:::

:::exam-lens Prüfungsschwerpunkt
- Die Risiken von COTS-, Open-Source-, Individual-, Managed- und Cloud-Software vergleichen.
- Geteilte Verantwortung für IaaS, PaaS und SaaS erklären.
- SBOMs beschreiben und wie sie die Schwachstellenreaktion unterstützen.
- Bewertungsmethoden und Vertragsklauseln für erworbene Software auflisten.
- Die laufende Überwachung von Lieferanten im Rahmen des Supply Chain Risk Management erklären.
:::

## Zusammenfassung

- Erworbene Software bringt die Sicherheitspraktiken und die Lieferkette des Anbieters mit.
- COTS-, Open-Source-, Individual-, Managed- und Cloud-Software erfordern jeweils eine angepasste Bewertung.
- In jedem Cloud-Modell bleibt der Kunde Eigentümer seiner Daten, Identitäten und Zugriffsentscheidungen.
- SBOMs machen Komponentenschwachstellen produktübergreifend nachvollziehbar.
- Verträge müssen Sicherheits-, Benachrichtigungs-, Audit-, SBOM-, Support- und Ausstiegsklauseln enthalten.
- Überwachen Sie Lieferanten und Komponenten während der gesamten Nutzungsdauer.
