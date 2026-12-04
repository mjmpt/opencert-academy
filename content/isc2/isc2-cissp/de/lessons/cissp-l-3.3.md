---
id: cissp-l-3.3
exam: isc2-cissp
lang: de
title: "Kontrollen auf Basis der Systemsicherheitsanforderungen auswählen"
summary: "Von Anforderungen zu Kontrollen: Baselines, Evaluationskriterien, Zertifizierung und Autorisierung."
---

## Szenario

Eine Krankenhausgruppe beschafft eine neue Plattform für Patientenakten sowie eine Reihe von Gateways für Medizingeräte. Dem Einkauf liegen zwei Angebote vor. Ein Anbieter offeriert ein Produkt mit Zertifikat aus einer unabhängigen Evaluation. Der andere bezeichnet sein Produkt als „Bankenniveau“ und verweist auf interne Tests. Das Krankenhaus muss das Gesundheitsdatenschutzrecht einhalten, und seine Risikobewertung stuft den Schaden bei Vertraulichkeit und Verfügbarkeit als hoch ein. Die Sicherheitsarchitektin muss Kontrollen auf Grundlage der Systemanforderungen auswählen, festlegen, wie viel Assurance erforderlich ist, und verstehen, wie die interne Betriebsgenehmigung (Autorisierung) mit der externen Produktevaluation zusammenhängt.

## Was Sie wissen müssen

### Von Anforderungen zu Kontrollen

Die Auswahl von Kontrollen folgt einer wiederholbaren Abfolge:

1. **Kategorisieren** Sie das System nach den Auswirkungen auf Vertraulichkeit, Integrität und Verfügbarkeit.
2. **Wählen Sie eine Baseline** passender Kontrollen für die Kategorie aus einem Katalog.
3. **Passen Sie die Baseline an (Tailoring)** an die Umgebung, mit dokumentierter Begründung.
4. **Implementieren** Sie die Kontrollen im System selbst oder geerbt von einer Plattform.
5. **Bewerten (Assess)** Sie, ob sie wie vorgesehen wirken.
6. **Autorisieren** Sie den Betrieb auf Grundlage des Restrisikos.
7. **Überwachen (Monitor)** Sie fortlaufend.

Dies ist der Ablauf des NIST Risk Management Framework (SP 800-37) mit dem Kontrollkatalog SP 800-53 und den Prüfverfahren SP 800-53A. ISO/IEC 27001 besitzt einen eigenen Zyklus mit Anhang-A-Kontrollen und einer Erklärung zur Anwendbarkeit (Statement of Applicability).

### Kontrollfamilien

SP 800-53 gliedert Kontrollen in Familien wie Access Control, Audit and Accountability, Configuration Management, Contingency Planning, Identification and Authentication, Incident Response, Maintenance, Media Protection, Physical Protection, Risk Assessment, System and Communications Protection, System Integrity sowie Supply Chain Risk Management. Baselines (Low, Moderate, High) bündeln Kontrollen entsprechend der Schadenshöhe.

### Kontrollarten und ihre Kombination

Wählen Sie eine Mischung. Präventive Kontrollen stoppen Ereignisse, detektive erkennen sie, korrigierende beheben sie und wiederherstellende stellen den Betrieb wieder her. Administrative, technische und physische Kontrollen ergänzen einander. Kompensierende Kontrollen schließen Lücken. Gemeinsame Kontrollen (Common Controls), die von der Organisation bereitgestellt werden (etwa ein zentrales Verzeichnis), werden von vielen Systemen geerbt, was Kosten und Inkonsistenzen senkt.

### Kosten und Nutzen

Wählen Sie Kontrollen, deren Kosten durch die Risikoreduzierung gerechtfertigt sind. Berücksichtigen Sie Anschaffungs- und Betriebskosten, Personalaufwand, Auswirkungen auf die Leistung und Belastung der Benutzer. Nutzen Sie die Risikobewertung zur Begründung der Auswahl.

### Assurance und Evaluation

Assurance ist das Vertrauen darauf, dass Kontrollen wirksam sind. Es kann aus Design, Tests, unabhängigen Prüfungen und Betriebsnachweisen stammen. Produktevaluationsverfahren liefern Assurance durch Dritte.

| Verfahren | Hinweise |
|---|---|
| TCSEC (Orange Book) | Frühe US-Evaluationskriterien mit den Klassen D, C, B, A, ausgerichtet auf Vertraulichkeit |
| ITSEC | Europäische Kriterien, die Funktionalität und Assurance trennten |
| Common Criteria (ISO/IEC 15408) | Internationaler Standard. Produkte werden gegen ein Protection Profile (PP) oder ein Security Target (ST) evaluiert. Ergebnisse nutzen Evaluation Assurance Levels EAL1 bis EAL7 |

Ein EAL drückt die Tiefe und Gründlichkeit der Evaluation aus, nicht wie stark das Produkt selbst ist. Ein höherer EAL bedeutet gründlichere Tests und Dokumentation. Ein Produkt mit einem niedrigeren EAL kann für einen Anwendungsfall mit geringerem Risiko dennoch ausreichen. Das Target of Evaluation (TOE) ist das geprüfte Produkt oder die Komponente. Ein Protection Profile formuliert Anforderungen für eine Produktklasse, und ein Security Target ist die spezifische Aussage des Herstellers.

### Zertifizierung und Akkreditierung, heute Autorisierung

Ältere Begriffe: **Zertifizierung (Certification)** ist die technische Bewertung eines Systems gegen Anforderungen, und **Akkreditierung (Accreditation)** ist die formale Entscheidung des Managements, das Risiko zu akzeptieren und den Betrieb zuzulassen. NIST spricht heute von Assessment und **Authorization to Operate (ATO)**, erteilt durch einen Authorizing Official. Beide Begriffspaare erscheinen in Prüfungsfragen. Beachten Sie, dass sich die Produktevaluation (Common Criteria) von der Systemautorisierung unterscheidet: Ein zertifiziertes Produkt muss in Ihrer Umgebung dennoch konfiguriert und freigegeben werden.

### Weitere Quellen für Assurance

SOC-Berichte, ISO/IEC-27001-Zertifizierung des Anbieters, FIPS-140-Validierung für kryptografische Module, Penetrationstests und Code-Reviews. Jedes Verfahren hat einen definierten Geltungsbereich, und Sie müssen prüfen, ob es das von Ihnen genutzte Produkt abdeckt.

### Betriebliche Rahmenbedingungen

Kontrollen müssen zum Zweck des Systems passen. Medizingeräte vertragen oft keine Agenten oder häufigen Patches, sodass Netzwerksegmentierung und Monitoring Host-Kontrollen ersetzen. Altsysteme benötigen unter Umständen kompensierende Kontrollen.

## So funktioniert es in der Praxis

### Kontrollen für die Patientenakten-Plattform auswählen

1. **Kategorisieren**: Vertraulichkeit hoch, Integrität hoch, Verfügbarkeit hoch, daher insgesamt hoch.
2. **Baseline**: die High-Baseline aus dem gewählten Katalog auswählen.
3. **Tailoring**: Kontrollen entfernen, die nicht zutreffen (etwa solche für staatliche Verschlusssachen), gesundheitsspezifische Datenschutzanforderungen ergänzen wie ein detailliertes Zugriffsprotokoll für jeden Aufruf einer Patientenakte und die Vererbung vom Identitätsdienst und Rechenzentrum des Krankenhauses festlegen.
4. **Dokumentieren** in einem System Security Plan.

Ein Auszug der Kontrollzuordnung:

| Anforderung | Kontrollfamilie | Implementierung | Bereitgestellt durch |
|---|---|---|---|
| Nur behandelndes Personal darf eine Akte lesen | Access Control | Rollen- plus Behandlungsbeziehungsprüfung, Break-Glass mit Überprüfung | Anwendung und Identitätsdienst des Krankenhauses |
| Jeder Zugriff wird protokolliert | Audit and Accountability | Unveränderliches Audit-Protokoll, 7 Jahre Aufbewahrung | Anwendung, zentraler Protokollierungsdienst |
| Dienst übersteht Standortausfall | Contingency Planning | Aktiv-aktiv über zwei Standorte, RTO 1 Std., RPO 5 Min. | Anbieter und Rechenzentrum des Krankenhauses |
| Starke Kryptografie | System and Communications Protection | Validierte kryptografische Module, TLS | Anbieter |
| Patches innerhalb definierter Frist eingespielt | System Integrity | Monatlicher Zyklus, Notfallpfad | Krankenhausbetrieb |

### Vergleich der beiden Anbieter

Das evaluierte Produkt bringt ein Security Target mit, das beschreibt, was getestet wurde. Das Team liest das Target, um zu prüfen, ob die evaluierte Konfiguration dem entspricht, was eingesetzt werden soll. Für die Behauptung „Bankenniveau“ des anderen Anbieters fehlen unabhängige Nachweise; daher fordert das Team eine Bewertung durch Dritte sowie Testzugang an und bewertet beide Angebote nach denselben Anforderungen.

```
Anbieter A: Common Criteria EAL4 für die Kernplattform, Security Target
            deckt Authentifizierungs- und Audit-Module ab; Verschlüsselungsmodul
            besitzt FIPS-Validierung; Lieferketten-Attestierung vorgelegt.
Anbieter B: Interne Testzusammenfassung, kein Scope-Dokument, keine Prüfung durch Dritte.
Entscheidung: A bevorzugt; prüfen, ob evaluierte Konfiguration einsetzbar ist;
              von B unabhängige Nachweise verlangen vor erneuter Berücksichtigung.
```

### Autorisierung

Nach der Implementierung prüft ein unabhängiger Assessor die Kontrollen, und ein Bericht listet Feststellungen auf. Der Authorizing Official (eine leitende Führungskraft) prüft das Restrisiko und unterzeichnet eine ATO zusammen mit einem Plan of Action and Milestones (POA&M) zur Behebung offener Punkte. Kontinuierliches Monitoring hält das Bild aktuell.

## Häufige Fehler

- **Kontrollen aus einem Produktkatalog wählen.** Beginnen Sie bei Anforderungen und Risiko.
- **Ein Common-Criteria-Zertifikat als Sicherheitsgarantie in der eigenen Umgebung lesen.** Es gilt nur für eine bestimmte Konfiguration und ein bestimmtes Target.
- **EAL mit Stärke verwechseln.** Er misst die Gründlichkeit der Evaluation.
- **Eine Baseline ohne Tailoring übernehmen.** Sie zahlen für irrelevante Kontrollen und übersehen spezifische Anforderungen.
- **Autorisierung überspringen.** Ein Betrieb ohne formale Risikoentscheidung lässt keinen verantwortlichen Eigentümer.
- **Geerbte Kontrollen ignorieren.** Vererbung spart Aufwand, muss aber dokumentiert und überprüft werden.

## Prüfungsschwerpunkt

- Folgen Sie der Abfolge Categorize, Select, Tailor, Implement, Assess, Authorize, Monitor.
- Erklären Sie Common-Criteria-Begriffe: TOE, Protection Profile, Security Target, EAL.
- Unterscheiden Sie Zertifizierung (technische Evaluation) von Akkreditierung oder Autorisierung (Risikoakzeptanz durch das Management).
- Wählen Sie Kontrollen anhand von Schadensstufen, Kosten-Nutzen-Verhältnis und betrieblichen Rahmenbedingungen aus.
- Erkennen Sie die FIPS-140-Validierung als Assurance für kryptografische Module, nicht für ein Gesamtsystem.

## Zusammenfassung

- Wählen Sie Kontrollen anhand von Anforderungen und Schadenspotenzial und passen Sie sie an den Kontext an.
- Nutzen Sie Kataloge wie SP 800-53 und ISO/IEC 27002, um nicht bei null zu beginnen.
- Common Criteria bietet unabhängige Produkt-Assurance über EAL-Stufen, Protection Profiles und Security Targets.
- Zertifizierung ist die technische Bewertung. Akkreditierung oder Autorisierung ist die Risikoakzeptanz des Managements.
- Geerbte und kompensierende Kontrollen senken Kosten und decken Einschränkungen ab.
- Führen Sie Nachweise und überwachen Sie nach der Autorisierung kontinuierlich.
