---
id: cissp-l-5.4
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-5.4
lang: de
title: Autorisierungsmechanismen implementieren und verwalten
summary: Wie RBAC, regelbasierte Zugriffskontrolle, MAC, DAC, ABAC und risikobasierte Zugriffskontrolle funktionieren, wo jedes Modell passt und
  wie sich Autorisierung im großen Maßstab ohne Rollenexplosion verwalten lässt.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/162/upd2/final
  title: SP 800-162, Guide to Attribute Based Access Control (NIST)
  checked: 2026-11-25
  expect:
  - attribute based access control
- url: https://csrc.nist.gov/glossary/term/role_based_access_control
  title: Role-based access control (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - role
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
Ein Handelsunternehmen mit 2.000 Mitarbeitenden stellt fest, dass sein Rollenmodell auf 4.000 Rollen angewachsen ist. Jede Ausnahme wurde zu einer neuen Rolle: „Trader EU mit Lesezugriff auf Asien-Research“, „Trader EU mit Lesezugriff auf Asien-Research, befristet“. Zugriffsüberprüfungen dauern Monate, Führungskräfte genehmigen ohne zu lesen, und Prüfer können nicht mehr nachvollziehen, wer was tun darf. Gleichzeitig wünscht das Unternehmen zusätzliche Prüfungen für Trades mit hohem Volumen, die von ungewöhnlichen Standorten ausgelöst werden. Die Leitung für Identity Management muss ein Modell vorschlagen, das Rollen für den Regelfall beibehält, Ausnahmen ohne neue Rollen abbildet und sich an laufende Risiken anpasst.
:::

## Was Sie wissen müssen

### Autorisierung in einem Satz

Autorisierung entscheidet, was ein authentifiziertes Subjekt mit einem Objekt tun darf. Das **Zugriffskontrollmodell** legt fest, wer diese Entscheidung trifft und auf welcher Grundlage. Hinter jedem Modell steht das Konzept des **Reference Monitors**: eines stets aufgerufenen, manipulationssicheren Mechanismus, der jeden Zugriff gegen die Richtlinie prüft.

### Discretionary Access Control

Bei **DAC** entscheidet der Eigentümer eines Objekts, wer darauf zugreifen darf. Dateisysteme, in denen Benutzer einen Ordner für Kolleginnen und Kollegen freigeben können, sind klassisches DAC, umgesetzt mit Access Control Lists. DAC ist flexibel und vertraut, lässt sich im großen Maßstab aber schwer kontrollieren: Eigentümer geben zu großzügig frei, und Schadsoftware, die im Kontext des Benutzers läuft, erbt dessen Rechte.

### Mandatory Access Control

Bei **MAC** weist eine zentrale Instanz Objekten **Labels** (Klassifizierung wie Vertraulich oder Geheim sowie Compartments) und Subjekten **Clearances** (Freigaben) zu. Das System vergleicht beide, und Benutzer können Labels nicht ändern oder Zugriffe selbstständig teilen. MAC eignet sich für Umgebungen mit strenger Klassifizierung, etwa militärische und bestimmte behördliche Systeme, und bildet die Grundlage von Modellen wie Bell-LaPadula. Es ist stark, aber starr und administrativ aufwendig.

### Role-Based Access Control

Bei **RBAC** werden Berechtigungen Rollen zugewiesen, die Arbeitsfunktionen abbilden, und Benutzer werden diesen Rollen zugeordnet. Wechselt jemand die Position, wechselt die Rolle. RBAC funktioniert gut, wenn Aufgaben stabil und einheitlich sind. Es unterstützt **Funktionstrennung (Separation of Duties)** durch Regeln, die verhindern, dass eine Person widersprüchliche Rollen innehat. Seine Schwäche ist die **Rollenexplosion**: Wird jede Ausnahme zur eigenen Rolle, wird das Modell unbeherrschbar, wie im Szenario.

### Regelbasierte Zugriffskontrolle

**Regelbasierte Zugriffskontrolle** (Rule-based Access Control) wendet globale Regeln auf alle Subjekte unabhängig von ihrer Identität an, etwa Firewall-Regeln, „keine Anmeldungen außerhalb von 06:00 bis 22:00 Uhr“ oder „Uploads über 100 MB werden blockiert“. Regeln ergänzen häufig andere Modelle.

### Attribute-Based Access Control

**ABAC**, beschrieben in NIST SP 800-162, entscheidet anhand von Attributen des **Subjekts** (Abteilung, Freigabe, Schulung), des **Objekts** (Klassifizierung, Eigentümer, Region), der **Aktion** (lesen, freigeben) und der **Umgebung** (Uhrzeit, Standort, Gerätezustand). Eine Richtlinie kann lauten: „Analysten in der EU dürfen EU-Researchberichte von verwalteten Geräten während der Geschäftszeiten lesen.“ ABAC deckt feingranulare und wechselnde Bedingungen ohne neue Rollen ab. Es erfordert verlässliche Attributdaten und eine Policy Engine: einen **Policy Decision Point**, der die Richtlinie auswertet, und einen **Policy Enforcement Point**, der das Ergebnis durchsetzt.

### Risikobasierte Zugriffskontrolle

**Risikobasierte** (oder adaptive) Zugriffskontrolle ergänzt die Entscheidung um einen laufenden Risiko-Score, basierend auf Signalen wie einem neuen Gerät, einem ungewöhnlichen Standort, unmöglichem Reisen, Threat Intelligence oder dem Transaktionswert. Das Ergebnis kann Erlauben, Verweigern oder die Anforderung einer **Step-up-Authentifizierung** sein.

### Vergleich

| Modell | Wer entscheidet | Grundlage | Stärke | Schwäche | Typischer Einsatz |
|---|---|---|---|---|---|
| DAC | Objekteigentümer | ACLs des Eigentümers | Flexibel | Schwer steuerbar; Malware erbt Rechte | Dateifreigaben, persönliche Daten |
| MAC | Zentrale Instanz | Labels und Clearances | Stark, konsistent | Starr, hoher Verwaltungsaufwand | Klassifizierte Systeme |
| RBAC | Administratoren | Arbeitsrollen | Skaliert bei stabilen Rollen; SoD | Rollenexplosion | Unternehmensanwendungen |
| Regelbasiert | Administratoren | Globale Regeln | Einfach, einheitlich | Nicht identitätsbezogen | Firewalls, Zeitbegrenzungen |
| ABAC | Richtlinienautoren | Attribute und Richtlinien | Feingranular, dynamisch | Abhängig von Attributqualität | Datenzentriert, Cloud |
| Risikobasiert | Richtlinie plus Risiko-Engine | Laufende Risikosignale | Passt sich Bedrohungen an | Feinabstimmung, Fehlalarme | Anmeldung und Transaktionen |

### Verwaltung von Autorisierung

Unabhängig vom Modell erfordert die Verwaltung: klare Verantwortliche für Rollen und Richtlinien, dokumentierte Genehmigung von Zugriffen, regelmäßige Überprüfungen, Prüfungen auf Funktionstrennung für toxische Kombinationen sowie Protokollierung von Autorisierungsentscheidungen bei hochwertigen Aktionen.

## So funktioniert es in der Praxis

### Das hybride Design des Handelsunternehmens

```text
Schicht 1: RBAC für den Regelfall
  ~120 Geschäftsrollen (Trader EU, Trader Asia, Risk Analyst, Ops Settlement)
  Verantwortung bei den Bereichsleitungen, quartalsweise überprüft, SoD-Regeln zwischen Trader und Settlement

Schicht 2: ABAC für Ausnahmen
  Richtlinie: subject.department = Trading AND subject.region = object.region
              OR subject.research_entitlement CONTAINS object.region
  Research-Berechtigungen pro Person mit Enddatum vergeben, keine neuen Rollen

Schicht 3: risikobasierte Prüfungen für Trades mit hohem Volumen
  IF trade.value > threshold AND (device.unmanaged OR location.unusual)
     THEN Step-up-Authentifizierung mit Sicherheitsschlüssel verlangen
  IF unmögliches Reisen erkannt THEN blockieren und alarmieren
```

Die 4.000 Rollen schrumpfen auf rund 120. Ausnahmen werden zu Attributen mit Enddatum. Riskante Trades erhalten zusätzliche Prüfungen, ohne normale Geschäfte auszubremsen.

### Eine Richtlinienentscheidung Schritt für Schritt

1. Ein Trader fordert das Öffnen eines Asien-Researchberichts an.
2. Der Enforcement Point (das Research-Portal) fragt den Decision Point.
3. Der Decision Point liest die Attribute des Traders, die Region des Berichts und den Gerätezustand.
4. Die Richtlinie erlaubt den Zugriff, weil der Trader über eine aktive Asien-Research-Berechtigung und ein verwaltetes Gerät verfügt.
5. Die Entscheidung wird zusammen mit den verwendeten Attributen protokolliert.

:::predict Eine Händlerin besitzt eine aktive regionale Berechtigung für Recherchen. Die Zugriffsanfrage kommt jedoch von einem nicht verwalteten Gerät. Die Richtlinie erlaubt den Zugriff allein aufgrund der Berechtigung. Was sollte die für die Richtlinie verantwortliche Person ändern?
Verlangen Sie für diesen vertraulichen Bericht sowohl eine gültige Berechtigung als auch einen zulässigen Gerätestatus. Die Richtlinie sollte die Attribute des Subjekts, des Objekts, der Handlung und der relevanten Umgebung auswerten. Bei einem nicht verwalteten Gerät muss sie den Zugriff verweigern oder eine zusätzliche Prüfung verlangen. Für die Berechtigung müssen eine verantwortliche Person, ein geschäftlicher Grund und ein Enddatum festgelegt sein. Das Entscheidungsprotokoll sollte die verwendeten Attribute und die Richtlinienversion erfassen, unnötige sensible Werte jedoch auslassen. Vor der Einführung sollte die verantwortliche Person einen zulässigen und einen abgewiesenen Fall mit geeigneten Identitäten testen. Besprechen Sie die Ergebnisse mit der für Forschungsdaten verantwortlichen Person, denn die technische Richtlinie kann nicht entscheiden, ob eine geschäftliche Berechtigung angemessen ist. Eine weit gefasste Rolle kann für den üblichen Zugriff sinnvoll sein, doch eine Ausnahme darf eine Gerätebedingung nicht stillschweigend umgehen. Erfordert ein geschäftlicher Bedarf Zugriff von einem nicht verwalteten Gerät, dokumentieren Sie die Ausnahme und ergänzen Sie eine Ausgleichsmaßnahme, etwa Lesezugriff oder einen genehmigten verwalteten Arbeitsbereich. Prüfen Sie die Ausnahme bei ihrem Ablauf erneut, statt sie standardmäßig zu verlängern.
:::

:::warning Häufige Fehler
- **Für jede Ausnahme eine neue Rolle anlegen.** Das führt zu Rollenexplosion; nutzen Sie Attribute für Ausnahmen.
- **DAC für sensible Daten einsetzen.** Eigentümer geben zu breit frei und Schadsoftware erbt Rechte.
- **ABAC mit schlechten Attributdaten einführen.** Falsche Attribute führen zu falschen Entscheidungen.
- **Funktionstrennung beim Rollendesign ignorieren.** Widersprüchliche Rollen bei einer Person ermöglichen Betrug.
- **Risikobasierte Regeln so streng einstellen, dass Benutzer Umgehungswege suchen.** Mit realen Daten feinjustieren.
- **Richtlinien nie überprüfen.** Rollen und Regeln entfernen sich mit der Zeit vom Geschäftsbedarf.
:::

:::exam-lens Prüfungsschwerpunkt
- DAC, MAC, RBAC, regelbasierte, ABAC- und risikobasierte Modelle anhand einer Beschreibung erkennen.
- Ein Modell für ein Szenario auswählen und die Abwägungen erklären.
- Rollenexplosion erläutern und zeigen, wie ABAC sie eindämmt.
- Policy Decision Point und Policy Enforcement Point beschreiben.
- Funktionstrennung im Autorisierungsdesign anwenden.
:::

## Zusammenfassung

- Bei DAC entscheiden Eigentümer; MAC setzt Labels und Clearances zentral durch.
- RBAC ordnet Berechtigungen Arbeitsrollen zu und unterstützt Funktionstrennung.
- Regelbasierte Kontrollen wenden globale Regeln auf alle an.
- ABAC wertet Subjekt-, Objekt-, Aktions- und Umgebungsattribute für feingranulare Entscheidungen aus.
- Risikobasierte Kontrolle reagiert auf laufende Signale und kann Step-up-Authentifizierung anfordern.
- Modelle kombinieren: Rollen für den Regelfall, Attribute für Ausnahmen, Risiko für hochwertige Aktionen.
