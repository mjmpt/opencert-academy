---
id: cissp-l-1.11
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-1.11
lang: de
title: 'Lieferketten-Risikomanagement: Lieferanten, Hardware, Software und Dienstleister'
summary: Risiken durch Dritte und Komponenten, wie Sie Lieferanten prüfen und was Mindestsicherheitsanforderungen sowie SBOMs leisten.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/161/r1/upd1/final
  title: SP 800-161 Rev. 1, Cybersecurity Supply Chain Risk Management (NIST)
  checked: 2026-11-23
  expect:
  - supply chain
- url: https://csrc.nist.gov/glossary/term/supply_chain_risk_management
  title: Supply chain risk management, glossary (NIST CSRC)
  checked: 2026-11-23
  expect:
  - supply chain risk management
- url: https://www.cisa.gov/sbom
  title: Software Bill of Materials (CISA)
  checked: 2026-11-23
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
Ein Krankenhaus kauft Infusionspumpen eines Herstellers, der eine Firmware-Komponente eines Drittanbieters einsetzt. Drei Monate nach der Installation wird eine Schwachstelle in dieser Komponente veröffentlicht. Das Krankenhaus kann nicht feststellen, welche seiner Geräte sie enthalten, der Hersteller antwortet nur langsam und der Vertrag räumt kein Auskunftsrecht ein. Gleichzeitig kündigt der Cloud-Abrechnungsanbieter des Krankenhauses den Wechsel eines Unterauftragnehmers in einem anderen Land an. Der Risikoausschuss bittet den Sicherheitsmanager um ein Programm, mit dem Lieferantenrisiken vor dem Kauf verstanden, während der Vertragslaufzeit gesteuert und beim Vertragsende sauber gehandhabt werden.
:::

## Was Sie wissen müssen

### Was Lieferkettenrisiko bedeutet

Eine Lieferkette ist die Gesamtheit aus Organisationen, Personen, Prozessen und Technologien, die Ihnen ein Produkt oder eine Dienstleistung bereitstellen. Supply Chain Risk Management (SCRM) ist die Praxis, Risiken zu identifizieren, zu bewerten und zu verringern, die von Lieferanten, deren Zulieferern sowie vom Fluss von Komponenten, Software, Daten und Diensten ausgehen. Risiken umfassen gefälschte Hardware, manipulierte Firmware, kompromittierte Software-Updates, schwache Sicherheit beim Lieferanten, Insolvenz, geopolitische Einschränkungen und mangelnde Transparenz über Unterkomponenten.

Das Risiko erreicht Sie über mehrere Wege:

- **Hardware**: manipulierte oder gefälschte Bauteile, versteckte Funktionen, mangelhafte Fertigungsqualität.
- **Software**: verwundbare oder schädliche Bibliotheken, kompromittierte Build- oder Update-Systeme, verwaiste Open-Source-Projekte.
- **Dienste**: Cloud-Anbieter, Managed Security Services, Zahlungsabwickler, ausgelagerte Entwicklungsteams.
- **Daten**: Lieferanten, die Ihre Informationen speichern oder verarbeiten.
- **Personen**: Mitarbeitende von Lieferanten mit Zugriff auf Ihre Systeme.
- **Vierte Parteien**: die Lieferanten Ihrer Lieferanten.

### Programmelemente

NIST SP 800-161 betrachtet SCRM als ein Programm, das auf drei Ebenen in das unternehmensweite Risikomanagement integriert ist: auf Ebene des Unternehmens, des Geschäftsprozesses und des Systems. Zentrale Elemente sind:

1. **Governance und Richtlinien**: Unterstützung durch die Führungsebene, Rollen, Risikoappetit für Lieferanten.
2. **Lieferanteninventar und Kritikalität**: Lieferanten auflisten und nach Datenzugriff, Systemzugriff, geschäftlicher Abhängigkeit und Ersetzbarkeit einstufen.
3. **Sorgfaltsprüfung (Due Diligence) vor der Auswahl**: Sicherheitsfragebögen, Nachweise wie unabhängige Prüfberichte und Zertifizierungen, finanzielle Stabilität, Standort, Eigentümerstruktur, Vorfallshistorie.
4. **Vertrag und Anforderungen**: Sicherheitsklauseln, Prüfrecht, Meldefristen bei Vorfällen, Kontrollen für Unterauftragnehmer, Datenstandort, Rückgabe und Löschung von Daten, Service Levels, Haftung.
5. **Laufende Überwachung**: regelmäßige Bewertungen, Leistungsüberprüfung, Verfolgung von Bedrohungen und Schwachstellen, Prüfung von Nachrichten und Sanktionslisten.
6. **Vorfall- und Exit-Management**: wie auf Vorfälle beim Lieferanten reagiert wird und wie ein Ausstieg ohne Verlust von Daten oder Handlungsfähigkeit gelingt.

### Werkzeuge zur Bewertung Dritter

| Werkzeug | Zweck |
|---|---|
| Sicherheitsfragebogen | Erfasst Antworten des Lieferanten zu Kontrollen |
| Unabhängiger Bericht wie ein SOC 2-Bericht oder ein ISO/IEC 27001-Zertifikat | Bestätigung durch Dritte, Geltungsbereich und Daten prüfen |
| Vor-Ort-Prüfung oder Remote-Audit | Direkte Überprüfung bei kritischen Lieferanten |
| Kontinuierliches Monitoring oder Rating-Dienste | Externe Signale zur Angriffsfläche |
| Ergebnisse von Penetrationstests | Nachweis geprüfter Schutzmaßnahmen |
| Software Bill of Materials (SBOM) | Maschinenlesbare Liste der Softwarekomponenten, hilft betroffene Produkte zu finden |

Eine SBOM ist gewissermaßen eine Zutatenliste für Software. CISA fördert die Einführung von SBOMs, damit Kunden beim Bekanntwerden eines Fehlers in einer Komponente schnell feststellen können, ob sie betroffen sind.

### Absicherung von Hardware und Komponenten

Kaufen Sie über autorisierte Kanäle, prüfen Sie Verpackung und Seriennummern, testen Sie die Firmware-Integrität anhand von Hersteller-Hashes, nutzen Sie Secure-Boot-Funktionen und führen Sie eine Liste vertrauenswürdiger Quellen. Wägen Sie Kosten und Risiken von Graumarkt-Bauteilen ab. Für besonders sensible Systeme kann die Beschaffung Inspektionen oder Programme für vertrauenswürdige Fertigungsstätten umfassen.

### Software-Lieferkette

Zu den Kontrollen zählen die Überprüfung von Signaturen bei Paketen und Updates, das Festpinnen von Abhängigkeitsversionen, das Scannen von Abhängigkeiten auf bekannte Schwachstellen, die Nutzung privater Mirrors, der Schutz von Build-Systemen sowie das Einfordern von SBOMs von Anbietern. Sichere Entwicklungspraktiken bei Herstellern und entsprechende Nachweise spielen ebenfalls eine wesentliche Rolle.

### Vertragliche Hebel

Verträge sind das wichtigste Mittel, um Erwartungen in verbindliche Pflichten zu überführen. Typische Klauseln umfassen Sicherheitsanforderungen, Prüf- und Nachweisrechte, Meldung von Vorfällen innerhalb einer festgelegten Frist, Grenzen für Unteraufträge, Datenhandhabung und Löschung, Zusagen zur Geschäftskontinuität, Treuhandhinterlegung (Escrow) von Quellcode für kritische Software, Unterstützung beim Ausstieg sowie Folgen bei Nichteinhaltung.

### Resilienz und Konzentrationsrisiko

Die Abhängigkeit von einem einzigen Lieferanten für eine kritische Funktion erzeugt Konzentrationsrisiko. Optionen sind Dual Sourcing, getestete Ausstiegspläne, Escrow-Vereinbarungen und das Vorhalten einer funktionsfähigen Datenkopie unter eigener Kontrolle.

### Verwandte Begriffe

- **Third-Party Risk Management (TPRM)** ist der auf Anbieter fokussierte Teil des SCRM.
- **Service Level Agreement (SLA)** legt messbare Leistungsziele fest.
- **Memorandum of Understanding und Interconnection Security Agreement** dokumentieren Bedingungen zwischen Organisationen, die Systeme miteinander verbinden.
- **Right to Audit (Prüfrecht)** berechtigt Sie zur Inspektion eines Lieferanten.

## So funktioniert es in der Praxis

### Abstufung von Lieferanten

Nicht jeder Lieferant erfordert dieselbe Prüftiefe. Ein einfaches Stufenmodell spart Aufwand.

| Stufe | Beispiel | Kriterien | Sorgfaltsprüfung |
|---|---|---|---|
| 1 Kritisch | Hersteller von Infusionspumpen, Cloud-Abrechnungsanbieter | Berührt Patientendaten oder Patientensicherheit, schwer zu ersetzen | Vollständige Prüfung, Vor-Ort-Audit oder detaillierte Nachweise, vertraglicher Sicherheitsanhang, jährliche Prüfung, SBOM |
| 2 Wichtig | Lohnabrechnungsanbieter | Verarbeitet sensible Personaldaten | Fragebogen und unabhängiger Bericht, jährliche Prüfung |
| 3 Standard | Bürobedarf | Kein Daten- oder Systemzugriff | Basisprüfungen |

### Vorabprüfung für den Pumpenhersteller

```
1. Anfordern: SBOM in einem Standardformat, Nachweis über sichere Entwicklung,
   Richtlinie zum Umgang mit Schwachstellen, Zusagen zu Patch-Fristen
2. Prüfen: Geltungsbereich des unabhängigen Prüfberichts deckt die Pumpen-Produktlinie ab
3. Vertrag: Meldung an das Krankenhaus innerhalb von 72 Stunden bei einer Schwachstelle,
   die gelieferte Geräte betrifft; Bereitstellung von Patches in definierter Frist;
   Erlaubnis für Sicherheitstests im Labor; Übergabe des Supports bei Ausstieg des Anbieters
4. Betrieb: Jedes Gerät, jede Firmware-Version und jede SBOM im Asset-System erfassen,
   damit neue Sicherheitshinweise innerhalb von Stunden zugeordnet werden können
5. Ausstieg: dokumentierte Übergabe der Servicedaten und Plan für Ersatzteile
```

### Reaktion auf den Komponenten-Fehler

Mit einer SBOM im Asset-System sucht das Team nach der verwundbaren Komponente, listet betroffene Pumpenmodelle auf, wendet kompensierende Kontrollen wie Netzwerkisolierung an, erfragt beim Hersteller ein Patch-Datum und plant Updates in einem klinisch sicheren Zeitfenster. Ohne SBOM müsste es noch immer Fragen stellen.

### Überwachung des Unterauftragnehmer-Wechsels

Die Mitteilung des Cloud-Anbieters löst eine Prüfung aus: neuer Standort und geltendes Recht, Datenflüsse, Zertifizierung des neuen Unterauftragnehmers, vertragliche Einspruchsrechte. Die Entscheidung wird dokumentiert. Ist das Risiko nicht akzeptabel, greift die Ausstiegsklausel des Vertrags.

:::predict Nachweis: Ein Hersteller von Infusionspumpen kann nicht feststellen, welche ausgelieferten Geräte eine kürzlich gemeldete Firmwarekomponente eines Drittanbieters enthalten. Der Krankenhausvertrag berechtigt das Krankenhaus nicht dazu, Angaben zu Komponenten anzufordern. Was sollten Einkauf und Sicherheit für die nächste Vertragsverlängerung verlangen?
Das Krankenhaus sollte den Hersteller als kritisch einstufen, ein nutzbares Komponentenverzeichnis wie eine SBOM verlangen und Vertragsbedingungen für Schwachstellenmeldungen, Reaktionszusagen, Nachweise und Unterstützung bis zum Ausstieg ergänzen. Der Betrieb sollte jedes Gerät und dessen Firmwareversion erfassen, damit sich eine Sicherheitsmeldung den eingesetzten Geräten zuordnen lässt. Solange die betroffenen Geräte unbekannt sind, sollte das Team vom Lieferanten eine begrenzte Bewertung anfordern und bei Bedarf klinisch genehmigte Ausgleichsmaßnahmen einsetzen. Ein Zertifikat allein beantwortet nicht, ob genau dieses Produkt und diese Version die Komponente enthalten. Der verlängerte Vertrag sollte dem Krankenhaus einen wiederholbaren Weg bieten, diese Antwort zu erhalten und sichere Aktualisierungen ohne Unterbrechung der Patientenversorgung abzustimmen.
:::

:::warning Häufige Fehler
- **Nur beim Einkauf prüfen.** Lieferanten verändern sich über die Zeit. Überwachen und bewerten Sie regelmäßig neu.
- **Ein Zertifikat akzeptieren, ohne den Geltungsbereich zu prüfen.** Ein Prüfbericht kann genau den Dienst ausschließen, den Sie nutzen.
- **Vierte Parteien ignorieren.** Auch Unterauftragnehmer können Ihre Daten verarbeiten oder speichern.
- **Kein Ausstiegsplan.** Abhängigkeit ohne Ausweg verschafft dem Lieferanten die gesamte Verhandlungsmacht.
- **Fragebögen ohne Nachverfolgung.** Antworten benötigen bei kritischen Lieferanten Prüfung und Belege.
- **Open Source vergessen.** Kostenlose Komponenten sind dennoch Teil der Lieferkette.
:::

:::exam-lens Prüfungsschwerpunkt
- Erkennen Sie Lieferkettenrisiken bei Hardware, Software und Diensten und wählen Sie geeignete Kontrollen.
- Kennen Sie den Zweck von SBOMs, Prüfrechten, SLAs und unabhängigen Prüfberichten.
- Wählen Sie eine Sorgfaltsprüfung im Verhältnis zur Kritikalität des Lieferanten.
- Verankern Sie Sicherheitsklauseln in Verträgen und planen Sie für Überwachung und Ausstieg.
- Bedenken Sie, dass Sie für Daten verantwortlich bleiben, auch wenn ein Lieferant sie verarbeitet.
:::

## Zusammenfassung

- SCRM umfasst Lieferanten von Hardware, Software, Diensten sowie deren Unterauftragnehmer.
- Stufen Sie Lieferanten nach Kritikalität ein und passen Sie die Prüftiefe dem Risiko an.
- Nutzen Sie Due Diligence, Vertragsklauseln, Überwachung und Ausstiegsplanung über die gesamte Geschäftsbeziehung hinweg.
- SBOMs und verifizierte Updates verringern Risiken in der Software-Lieferkette.
- Unabhängige Berichte helfen nur dann, wenn ihr Geltungsbereich zu Ihrer Nutzung passt.
- Planen Sie gegen Konzentrationsrisiken mit getesteten Ausstiegs- und Ausweichoptionen.
