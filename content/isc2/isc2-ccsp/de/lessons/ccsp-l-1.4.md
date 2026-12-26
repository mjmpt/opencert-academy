---
id: ccsp-l-1.4
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-1.4
lang: de
title: Designprinzipien für sicheres Cloud Computing
summary: 'Wie man sicher für die Cloud plant: der sichere Datenlebenszyklus, cloudbasierte BC- und DR-Planung, Business Impact Analysis mit Kosten-Nutzen-Analyse
  und ROI, funktionale Anforderungen wie Portabilität und Lock-in, Verantwortlichkeiten je Dienstkategorie, Designmuster und DevOps-Sicherheit.'
origin: ai-draft
sources:
- url: https://cloudsecurityalliance.org/research/guidance
  title: CSA Security Guidance
  checked: 2026-11-24
  expect:
  - security guidance
- url: https://csrc.nist.gov/pubs/sp/800/34/r1/final
  title: NIST SP 800-34 Rev. 1, Contingency Planning Guide
  checked: 2026-11-24
  expect:
  - contingency planning
- url: https://csrc.nist.gov/glossary/term/business_impact_analysis
  title: Business impact analysis (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - business impact analysis
- url: https://csrc.nist.gov/pubs/sp/800/218/final
  title: NIST SP 800-218, Secure Software Development Framework
  checked: 2026-11-24
  expect:
  - secure software development framework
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
Ein Versicherungsunternehmen entwirft eine neue Schadenplattform in einer Public Cloud. Der Projektsponsor möchte, dass „Sicherheit später vom Sicherheitsteam erledigt wird“. Der CISO besteht darauf, dass Sicherheit von Grund auf mitgedacht wird: Datenschutz über den gesamten Lebenszyklus, durch das Geschäft vorgegebene Kontinuitätsanforderungen, eine klare Aufgabenteilung mit dem Anbieter sowie sichere Bereitstellungspraktiken für das DevOps-Team. Der Cloud-Sicherheitsarchitekt muss diese Prinzipien in konkrete Designentscheidungen übersetzen.
:::

## Was Sie wissen müssen

### Der sichere Datenlebenszyklus in der Cloud

Der Leitfaden der CSA beschreibt, wie Daten die Phasen **Erstellen (Create)**, **Speichern (Store)**, **Verwenden (Use)**, **Teilen (Share)**, **Archivieren (Archive)** und **Vernichten (Destroy)** durchlaufen. Jede Phase benötigt eigene Kontrollen:

| Phase | Typische Kontrollen |
|---|---|
| Erstellen | Klassifizierung bei der Erstellung, Kennzeichnung, Eingabevalidierung |
| Speichern | Verschlüsselung, Zugriffskontrolle, Backups, Standortregeln |
| Verwenden | Zugriffskontrolle, Monitoring, Maskierung in Nicht-Produktionsumgebungen |
| Teilen | DLP, IRM, Verschlüsselung bei der Übertragung, Verträge mit Empfängern |
| Archivieren | Verschlüsselung, Aufbewahrungsregeln, Integritätsprüfungen, Abrufbarkeit |
| Vernichten | Cryptographic Erase, verifizierte Löschung, Prüfung auf Legal Holds |

Daten bewegen sich nicht immer geradlinig; sie können vielfach geteilt und genutzt werden. Ein Design je Phase verhindert Lücken.

### Business Continuity und Disaster Recovery in der Cloud

Die Cloud verändert die DR-Optionen: mehrere Regionen, Infrastructure as Code, verwaltete Replikation. Die Planung beginnt jedoch weiterhin beim Geschäft: Was ist kritisch, wie lange darf es ausfallen, wie viele Daten dürfen verloren gehen? Die Cloud kann der primäre Standort, der Wiederherstellungsstandort oder beides sein, und der Plan muss sowohl Ausfälle des Anbieters (einer Region oder eines ganzen Anbieters) als auch Fehler des Kunden abdecken.

### Business Impact Analysis

Eine **BIA** identifiziert kritische Prozesse, ihre Abhängigkeiten und die Auswirkungen einer Störung im Zeitverlauf und liefert daraus **RTO**, **RPO** und die maximal tolerierbare Ausfallzeit. **Kosten-Nutzen-Analyse (CBA)** und **Return on Investment (ROI)** vergleichen die Kosten einer Kontrolle (etwa einer zweiten Region) mit den Schäden, die sie verhindert. Eine Kontrolle, die mehr kostet als das Risiko, das sie mindert, erfordert eine geschäftliche Entscheidung, keine rein technische.

### Funktionale Sicherheitsanforderungen

Einige Anforderungen schützen die Handlungsfreiheit und Resilienz des Kunden:

- **Portabilität**: Workloads und Daten zwischen Anbietern oder zurück On-Premises verschieben.
- **Interoperabilität**: mit anderen Systemen und Anbietern zusammenarbeiten.
- **Vendor Lock-in**: Abhängigkeit von proprietären Diensten, Formaten oder Verträgen eines einzelnen Anbieters, was Optionen bei Preisänderungen, Vorfällen oder einem Anbieterausfall einschränkt.

### Verantwortlichkeiten nach Dienstkategorie

Bei IaaS sichert der Kunde Betriebssystem, Anwendungen, Daten und Netzwerkkonfiguration; bei PaaS übernimmt der Anbieter die Plattform und der Kunde sichert Code, Daten und Konfiguration; bei SaaS sichert der Kunde Daten, Identitäten und Konfiguration. Eine **Verantwortlichkeitsmatrix** je Dienst macht dies explizit und wird mit der Dokumentation und dem Vertrag des Anbieters abgeglichen.

### Cloud-Designmuster

Der Prüfungsleitfaden nennt als Quellen für Muster: **SANS-Sicherheitsprinzipien**, **Well-Architected Frameworks** der Anbieter (Säulen für Sicherheit, Zuverlässigkeit und weitere), die **CSA Enterprise Architecture** sowie **Secure-by-Design**-Praktiken (sichere Voreinstellungen, Least Privilege, Defense in Depth, Minimierung der Angriffsfläche).

### DevOps-Sicherheit

DevSecOps verankert Sicherheit in der Auslieferung: Bedrohungsmodellierung im Design, Standards für sichere Programmierung, automatisierte Sicherheitstests in Pipelines (SAST, SCA, DAST), signierte Artefakte, Infrastructure as Code mit Richtlinienprüfungen, Geheimnisverwaltung sowie Monitoring in der Produktion. Das Secure Software Development Framework (SP 800-218) von NIST listet Praktiken zur Vorbereitung der Organisation, zum Schutz von Software, zur Erstellung gut abgesicherter Software und zur Reaktion auf Schwachstellen auf.

### Sicherheitsanforderungen in Verträgen und Designs

Formulieren Sie Sicherheitsanforderungen so, dass sowohl das Designteam als auch der Anbieter daran gemessen werden können. Gute Anforderungen sind spezifisch („Kundendaten verschlüsselt mit vom Kunden verwalteten Schlüsseln in EU-Regionen“), testbar (es gibt eine Möglichkeit zur Überprüfung) und nachvollziehbar (jede lässt sich einem Risiko oder einer Vorschrift zuordnen). Nehmen Sie anbieterbezogene Anforderungen in den Vertrag oder das SLA auf und kundenseitige Anforderungen in das Design sowie als Richtlinienprüfungen in die Pipeline. Gehen Sie bei Design-Reviews jede Lebenszyklusphase und jede Verantwortlichkeit in der Matrix durch und bestätigen Sie, dass sie durch eine Anforderung abgedeckt ist.

## So funktioniert es in der Praxis

Die Designentscheidungen des Architekten für die Schadenplattform:

1. **Datenlebenszyklus**: Schadendaten werden bei der Erstellung als vertraulich klassifiziert; mit vom Kunden verwalteten Schlüsseln verschlüsselt; in Testumgebungen maskiert; mit Reparaturpartnern nur über eine API mit partnerspezifischen Scopes geteilt; nach Fallabschluss mit Integritätsprüfungen in Cold Storage archiviert; nach zehn Jahren durch Schlüsselvernichtung gelöscht, sofern kein Legal Hold besteht.
2. **BIA-Ergebnisse**: Schadenaufnahme RTO 2 Stunden, RPO 15 Minuten; Analysen RTO 2 Tage. Eine zweite Region für die Schadenaufnahme kostet 180.000 EUR pro Jahr; die BIA schätzt die Verluste auf rund 50.000 EUR pro Ausfallstunde der Aufnahme. Die CBA spricht nur bei der Schadenaufnahme für die zweite Region.
3. **Lock-in-Entscheidung**: Nutzung der verwalteten Datenbank des Anbieters (akzeptierter Lock-in zugunsten geringerer Betriebsrisiken), aber Container für den Anwendungscode und offene Datenformate für Exporte, mit jährlich überprüftem Ausstiegsplan.
4. **Verantwortlichkeitsmatrix** für jeden Dienst, abgezeichnet vom Verantwortlichen für die Anbieterbeziehung.
5. **DevSecOps**: Pipeline mit SAST, Abhängigkeits-Scanning und Container-Scanning; Infrastructure as Code mit Richtlinienprüfungen; keine Bereitstellung ohne signierte Artefakte.

```
Auszug aus der Verantwortlichkeitsmatrix (PaaS-Datenbank)
Kontrolle                        Anbieter     Kunde
Physische Sicherheit             X
Patching der Datenbank-Engine    X
Verschlüsselung im Ruhezustand   X (Funktion) X (Schlüsselverwaltung, CMEK)
Zugriffskontrolle auf Daten                   X
Backup-Konfiguration             X (Funktion) X (Aufbewahrung, Wiederherstellungstests)
Auditierung auf Abfrageebene                  X (Aktivierung, Prüfung)
```

:::predict Die Schadensplattform hat ein RTO von einer Stunde und ein RPO von fünfzehn Minuten. Was sollte das Team vor der Auswahl einer regionsübergreifenden Replikation prüfen?

Bestätigen Sie, dass das Unternehmen diese Ziele durch eine BIA genehmigt hat. Messen Sie dann, ob die geplante Replikation und Wiederherstellung sie bei einer realistischen regionalen Störung erreichen können. Replikation allein belegt keine Wiederherstellbarkeit: Das Team braucht getesteten Zugriff auf Infrastrukturdefinitionen, Identitätsdienste, Schlüssel, Abhängigkeiten und aktuelle Sicherungen. Prüfen Sie auch Datenresidenz, Konsistenz, Zuständigkeit für den Wechselbetrieb und die Kosten der zweiten Region. Hängt die Wiederherstellung von einem Anbieterdienst ab, der in der Ausweichregion nicht verfügbar ist, verfehlt der Entwurf sein Ziel. Dokumentieren Sie Testergebnisse und Bedingungen, unter denen das Unternehmen das verbleibende Risiko akzeptiert. Weisen Sie jeder Wiederherstellungsabhängigkeit eine verantwortliche Person zu und prüfen Sie sie nach wesentlichen Änderungen am Dienst erneut.
:::

```oca-lab
{
  "id": "ccsp-141-branch",
  "type": "branch",
  "title": "Wiederherstellungsziele überprüfen",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Für den Schadensdienst gelten ein RTO von einer Stunde und ein RPO von fünfzehn Minuten. Was sollte das Team zuerst tun?",
      "choices": [
        {
          "label": "Kaufen Sie eine zweite Region, bevor Sie den Wiederherstellungsbedarf prüfen.",
          "verdict": "avoid",
          "outcome": "Der Entwurf könnte Geld kosten, ohne das erforderliche Ergebnis zu erreichen.",
          "explain": "Die Wahl einer Kontrolle folgt auf BIA und Kosten-Nutzen-Prüfung."
        },
        {
          "label": "Bestätigen Sie Ziele und Abhängigkeiten anhand einer Geschäftsauswirkungsanalyse.",
          "verdict": "best",
          "outcome": "Der Wiederherstellungsentwurf richtet sich nach genehmigten Geschäftsauswirkungen.",
          "explain": "RTO und RPO müssen geschäftliche Prioritäten und Abhängigkeiten widerspiegeln.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Ein Replikationstest erfüllt das Datenverlustziel, doch die Wiederherstellung dauert drei Stunden. Was sollte geändert werden?",
      "choices": [
        {
          "label": "Testen und verbessern Sie den gesamten Wiederherstellungsweg einschließlich Identität und Schlüsseln.",
          "verdict": "best",
          "outcome": "Der Test misst den Dienst anhand beider Ziele.",
          "explain": "Wiederherstellungsabhängigkeiten und Zeitabläufe müssen gemeinsam erprobt werden."
        },
        {
          "label": "Erklären Sie den Erfolg, weil die Daten repliziert wurden.",
          "verdict": "avoid",
          "outcome": "Das Verfügbarkeitsziel von einer Stunde wird weiterhin verfehlt.",
          "explain": "Replikation belegt nicht die Wiederherstellung des Dienstes."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Sicherheit erst nach dem Design hinzufügen.** Nachbessern kostet mehr und hinterlässt Lücken. Planen Sie Sicherheit direkt mit ein.
- **Die Vernichtungsphase ignorieren.** Daten verbleiben in Backups und Exporten. Planen Sie Löschung und Schlüsselvernichtung.
- **DR ohne BIA entwerfen.** Die Ausgaben passen nicht zum geschäftlichen Schaden. Beginnen Sie mit der BIA.
- **Ungeprüfter Lock-in.** Ein Ausstieg wird im Bedarfsfall unmöglich. Entscheiden und dokumentieren Sie bewusst, wo Lock-in akzeptiert wird.
- **Annehmen, der Anbieter decke mehr ab als vereinbart.** Nutzen Sie für jeden Dienst eine Verantwortlichkeitsmatrix.
- **DevOps-Geschwindigkeit ohne Sicherheits-Gates.** Schwachstellen werden schnell ausgerollt. Automatisieren Sie Sicherheitstests in Pipelines.

- **Ein einziges DR-Design für alle Systeme.** Kritische und nachrangige Systeme erhalten denselben teuren oder denselben schwachen Schutz. Stufen Sie Systeme anhand der BIA-Ergebnisse ab.
:::

:::exam-lens Prüfungsschwerpunkt
- Kontrollen auf jede Phase des sicheren Datenlebenszyklus in der Cloud anwenden.
- BIA, CBA und ROI zur Begründung von BC- und DR-Designs nutzen.
- Portabilität, Interoperabilität und Vendor Lock-in als funktionale Anforderungen behandeln.
- Sicherheitsverantwortlichkeiten für IaaS, PaaS und SaaS zuordnen.
- Quellen für Designmuster und DevOps-Sicherheitspraktiken erkennen.
:::

## Zusammenfassung

- Entwerfen Sie Kontrollen für Erstellen, Speichern, Verwenden, Teilen, Archivieren und Vernichten.
- Die BIA setzt Wiederherstellungsziele; CBA und ROI begründen die Kosten der Kontrollen.
- Portabilität und Interoperabilität verringern das Lock-in-Risiko; akzeptieren Sie Lock-in nur bewusst.
- Verantwortlichkeitsmatrizen machen das Modell der geteilten Verantwortung konkret.
- Secure by Design und DevSecOps bauen Sicherheit direkt in die Bereitstellung ein.
- Formulieren Sie Sicherheitsanforderungen spezifisch, testbar und nachvollziehbar und verankern Sie sie in Verträgen oder Pipelines.
