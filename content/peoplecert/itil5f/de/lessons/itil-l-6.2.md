---
id: itil-l-6.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-6.2]
lang: de
title: "KI-Governance und Fähigkeiten"
summary: "KI-Governance erklären und Fähigkeiten bewerten, um KI im Value System verantwortungsvoll auszubauen."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["AI governance does not operate in isolation", "Complexity-Ready ITIL (Version 5)", "automate work, enhance decision-making", "designing, delivering, managing, and improving"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief KI-Risikoprüfung bei einer Regionalbank
Drei Geschäftsbereiche einer Regionalbank führten KI-Assistenten schnell und ohne gemeinsame Aufsicht ein. Innerhalb von **90 Tagen** verschickte der Kundenservice ungeprüfte KI-Entwürfe für Kreditbriefe, der Einkauf fügte vertrauliche Lieferantenverträge in ein nicht genehmigtes öffentliches Werkzeug ein und das Marketing behauptete enorme Zeiteinsparungen ohne Auditspur. Die Chief Risk Officer lehnt sowohl ein pauschales KI-Verbot als auch einen Freifahrtschein ab. Sie verankert **AI Governance** und die **ITIL AI Capability Assessment** im bestehenden ITIL Value System.
:::

## AI Governance wirkt im Value System und nicht losgelöst davon

**AI Governance** umfasst Verantwortlichkeiten, Policies, Risikostufen, Datenregeln und Belege. Sie steuert Auswahl, Einführung, Überwachung und Stilllegung von KI in Produkten und Services. Sie darf **nicht isoliert** neben dem Value System stehen:

| Teil des Value System | Rolle in AI Governance | Beispiel aus der Bank |
|---|---|---|
| **Guiding Principles** | KI an Wert, Transparenz, Einfachheit und Risikobereitschaft ausrichten | Verifizierte Kundenergebnisse statt Hype priorisieren |
| **Governance** | Risikostufen, Datenschutzgrenzen, Genehmigungsschwellen und Verantwortung festlegen | Interne Zusammenfassungen mit geringem Risiko zügig zulassen; Kunden- und Regulierungstexte verpflichtend freigeben lassen |
| **Value Chain und Practices** | Kontrollen in laufende Abläufe, Lieferantenverträge, Sicherheitsprüfungen und Incidentprotokolle einbauen | Supplier Management prüft Modellanbieter; Information Security setzt genehmigte Datenflüsse durch; Incident Management erfasst KI-Fehler |
| **Continual Improvement** | Livequalität stichprobenartig prüfen, Fähigkeitslücken finanzieren und schwache Nutzungen beenden | Use-Case-Register vierteljährlich prüfen, bestätigte Anwendungen erweitern und ungenaue stoppen |

Wer Kontrollen über vorhandene Governance und Practices verteilt, verhindert ein überlastetes zentrales KI-Gremium, das Teams mit Schattenwerkzeugen umgehen. Drei bestehende ITIL Practices bearbeiten die Risiken der Bank ohne parallele Bürokratie:

- **Information Security Management** legt genehmigte Unternehmensendpunkte und Regeln zur Datenmaskierung fest. Der Einkauf soll vertrauliche Lieferantenverträge nicht in öffentliche Verbraucher-Chatbots kopieren.
- **Supplier Management** prüft Datenaufbewahrung, Ausschluss der Nutzung zum Modelltraining, Verschlüsselung und Ausstiegsklauseln externer Modellanbieter, bevor Teams sie mit einer Abteilungskreditkarte buchen.
- **Incident und Problem Management** behandeln erfundene Kundenbriefe oder verzerrte Bewertungsergebnisse als echte Servicefehler mit Ursachen-Owner, nicht als harmlose Modellbesonderheiten.

Liegen Kontrollen in normalen Service Practices, folgen Teams einem vertrauten Governancepfad vom Vorschlag bis zur Stilllegung.

## Interaktives Entscheidungslabor: KI mit Belegen sicher ausbauen

Treffen Sie für die Chief Risk Officer der Bank zwei aufeinanderfolgende Governanceentscheidungen. Sie sollen unkontrollierte KI-Experimente durch gestufte, vertrauenswürdige Fähigkeiten ersetzen.

```oca-lab
{
  "id": "itil-l-6-2-aigov-branch",
  "type": "branch",
  "title": "Gestufte KI-Governance und Einsatzbereitschaft etablieren",
  "prompt": "Treffen Sie zwei aufeinanderfolgende Governanceentscheidungen. Begrenzen Sie KI-Risiken, ohne legitimen Geschäftswert zu stoppen.",
  "trademark": "Schematische Governanceübung. ITIL ist eine eingetragene Marke von PeopleCert. OpenCert Academy ist weder mit PeopleCert verbunden noch von PeopleCert unterstützt.",
  "start": "g1",
  "nodes": {
    "g1": {
      "prompt": "Schritt 1: Ein Team hat Lieferantenverträge in ein nicht genehmigtes öffentliches Werkzeug kopiert, ein anderes ungeprüfte KI-Kundenbriefe verschickt. Welche Governance sollte die Chief Risk Officer einführen?",
      "choices": [
        {
          "label": "Ein zentrales Register der KI-Anwendungsfälle mit ausdrücklichen Risikostufen (interne Entwürfe mit geringem Risiko gegenüber kundenwirksamen oder regulierten Ausgaben), genehmigten Datenregeln, benannten Owners und Stichproben zur Qualität in bestehenden Value-System-Practices anlegen",
          "outcome": "Ausgewogene, ermöglichende KI-Governance",
          "verdict": "best",
          "explain": "Gestufte Governance schützt regulierte Daten und Kundschaft. Zugleich können interne Hilfen mit geringem Risiko zügig eingesetzt werden. So werden sowohl leichtfertige Offenlegung als auch Umgehungen über Schatten-KI vermieden.",
          "next": "g2"
        },
        {
          "label": "Alle KI-Werkzeuge auf unbestimmte Zeit verbieten, bis eine neue eigenständige KI-Abteilung jeden einzelnen Prompt manuell genehmigt",
          "outcome": "Erzeugt Schatten-KI und blockiert Wert",
          "verdict": "avoid",
          "explain": "Pauschalverbote und zentrale Mikrogenehmigung drängen Teams zu nicht genehmigten privaten Werkzeugen und verhindern sichere, überprüfbare Produktivitätsgewinne."
        }
      ]
    },
    "g2": {
      "prompt": "Schritt 2: Ein Bereich möchte seinen KI-Assistenten nächsten Monat auf regulierte Hypothekenberatung ausweiten. Die ITIL AI Capability Assessment zeigt gute Werkzeuge und engagierte Führung, aber schlechte Datenqualität und keinerlei Genauigkeitsstichproben. Was soll die Skalierungsentscheidung steuern?",
      "choices": [
        {
          "label": "Sofort ausweiten, weil der Anbieter 96 % Genauigkeit meldet und die Führung das Vorhaben unterstützt",
          "outcome": "Skaliert über das schwächste Fähigkeitselement hinaus",
          "verdict": "avoid",
          "explain": "Anbieterwerte ersetzen weder die eigene Datenqualität noch Genauigkeitsstichproben. Eine Ausweitung trotz schwacher Daten vervielfacht regulatorische Fehler."
        },
        {
          "label": "Die Ausweitung auf regulierte Beratung zurückstellen, zuerst in die schwächsten bewerteten Elemente (Datenqualität und Ausgabestichproben) investieren und den Umfang erst bei sicherer Leistung anhand von Livebelegen erweitern",
          "outcome": "Fähigkeiten anhand von Belegen ausbauen",
          "verdict": "best",
          "explain": "Das ITIL AI Capability Model richtet die Einführung am schwächsten bewerteten Glied aus (Verantwortung, Daten, Werkzeuge, Fähigkeiten oder Messung), bevor riskantere Anwendungen hinzukommen."
        }
      ]
    }
  }
}
```

## Investitionen mit dem ITIL AI Capability Model takten

Das **ITIL AI Capability Model** bewertet anhand von fünf praktischen Säulen, ob ein Bereich KI sicher in laufenden Wertströmen betreiben kann:

1. **Führung und Verantwortung:** Hat jeder KI-Anwendungsfall einen benannten Business Owner, eine Risikostufe und eine klare Befugnis, ihn auszusetzen oder zu beenden?
2. **Datenqualität und Zugriffsregeln:** Sind Trainings- und Abrufquellen aktuell, sauber, zugriffsgesteuert und frei von Offenlegung sensibler Daten?
3. **Kontrollierte Werkzeuge:** Sind genehmigte Modelle von Supplier Management und Information Security geprüft und Prompt- sowie Ausgabelogs aktiv?
4. **Geschulte Menschen:** Können Frontline-Mitarbeitende KI-Entwürfe prüfen, Halluzinationen erkennen und unerwartetes Verhalten eskalieren?
5. **Ergebnis- und Risikomessung:** Prüft das Team Genauigkeit echter Ausgaben, Fehlerkosten und Kundenwirkung statt Werbevergleichen des Anbieters zu vertrauen?

Die Regel für das Tempo lautet: **Die schwächste Fähigkeitssäule bestimmt die sichere Skalierungsgeschwindigkeit**, nicht die stärkste Werkzeugdemo. Ein prüfbares **AI Use-Case Register** wird vierteljährlich bewertet. Anwendungen mit stabilen Belegen können wachsen; KI-Hilfen, die Qualität nicht halten, werden stillgelegt.

### KI-Anwendungsregister der Bank vierteljährlich pflegen

```text
KI-Anwendungsregister der Regionalbank (Governanceprüfung Q2):
- UC-01 Interne Betriebszusammenfassung: Stufe niedrig | Owner Betriebsleitung | Genauigkeit 96 % -> Nutzung erweitern
- UC-02 Vertragsklauseln Einkauf:        Stufe mittel  | Owner Rechtsleitung  | genehmigter Endpunkt -> überwachen
- UC-03 Kunden-Kreditbriefe:             Stufe hoch    | Owner Kreditdirektion | menschliche Freigabe Pflicht
- UC-04 Hypothekenberatung:              Halt          | schwache Daten + keine Stichproben -> Daten zuerst verbessern
```

Jede Quartalsprüfung kontrolliert für jeden Eintrag Stichprobengenauigkeit, Incidentanzahl und Datenkonformität. Gut belegte Anwendungen mit niedrigem Risiko lassen sich schrittweise ausweiten. Vorzeitige Hochrisikoanwendungen wie UC-04 bleiben gesperrt, bis Datenqualität und Stichprobenkontrollen geprüft sind.

### Risikostufen mit Genehmigung und Überwachung verbinden

Gestufte Governance erhält Produktivitätsgewinne mit geringem Risiko, ohne regulierte Bankabläufe zu gefährden:

- **Stufe niedrig (interne Entwürfe, Suche, Zusammenfassungen):** Vorab innerhalb geprüfter Unternehmensendpunkte zulassen, Promptprotokollierung und monatliche Genauigkeitsstichproben aktivieren. Nach einer kurzen **20-minütigen** Datenschutzunterweisung können Mitarbeitende die Werkzeuge verwenden.
- **Stufe mittel (interne Entscheidungshilfe, Prüfung von Lieferantenverträgen):** Information Security prüft Datengrenzen, Supplier Management den Vertrag. Bevor etwas in einen offiziellen Datensatz gelangt, ist menschliche Prüfung Pflicht.
- **Stufe hoch (Kundenbriefe, Kreditwürdigkeit, regulierte Hypothekenberatung):** Formelle Freigabe durch den Service Owner, dokumentierte Bias- und Halluzinationstests, Mensch-in-der-Schleife vor jeder Kundenmitteilung und sofortiger Rückfallplan bei sinkender Qualität.

Risikostufen sind besser als beide Extreme. Pauschalverbote führen zu ungeprüften privaten Browserwerkzeugen. Freie Selbstbedienung kann dagegen ungeprüfte Kreditbriefe in regulierte Postfächer bringen.

### Eine Genehmigung an den tatsächlichen Einsatz koppeln

Die Risikostufe beschreibt nicht nur das Modell, sondern was ein konkreter Anwendungsfall tun darf und wer die Folgen prüft. Ein interner Entwurf mit niedrigem Risiko darf nach Freigabe am genehmigten Endpunkt zügig in breiterem Kreis erprobt werden. Er darf dadurch aber nicht automatisch Kundendaten in einen externen Dienst übertragen. Bei mittlerem Risiko wird vor jedem Eintrag in ein offizielles System eine menschliche Prüfung verlangt. Bei hohem Risiko braucht jede Kundenkommunikation eine nachvollziehbare Freigabe und einen getesteten Rückfallweg. Wird die Anwendung geändert, ändert sich auch ihre Risikobeurteilung: Eine bislang interne Suche kann eine höhere Stufe erreichen, sobald sie Kreditentscheidungen beeinflusst. Das Register hält daher Einsatzumfang, Daten, verantwortliche Person, aktuelle Belege und Rücknahmekriterien gemeinsam fest.

### Fähigkeitslücken in finanzierte Verbesserungsarbeit umsetzen

Zeigt die ITIL AI Capability Assessment engagierte Führung, aber geringe Datenqualität und fehlende Genauigkeitsstichproben wie bei **UC-04**, finanziert die Bank zuerst die Lücken über **Continual Improvement**, statt einen verfrühten Einsatz zu genehmigen. Data Stewards bereinigen und kennzeichnen Hypothekenregelwerke. Risk erstellt einen Ground-Truth-Test mit **50 Fällen**. Support erfasst KI-Fehler in Incident Management. Erst wenn Genauigkeit und Compliance in **zwei Testzyklen** live bestätigt wurden, darf das Governancegremium UC-04 als begrenzten Pilot starten.

### Schwache KI-Anwendungsfälle sauber stilllegen

AI Governance umfasst auch die **geordnete Stilllegung**, wenn ein Assistent keinen Nettowert mehr bringt. Zeigen wöchentliche Stichproben häufige Halluzinationen oder mehr menschliche Prüfminuten als eingesparte Zeit, dokumentiert der Use-Case-Owner die Stilllegung im **AI Use-Case Register**, entzieht Information Security den Zugriff auf den Modellendpunkt, informiert Frontline-Teams und archiviert Promptprotokolle für das Audit. So sammeln sich abgebrochene Experimente nicht als unbemerkte Sicherheits- und Compliancegefahr an.

### Ähnliche Prüfungsoptionen zu itil-6.2 unterscheiden

Prüfungsfragen zu AI Governance und Fähigkeiten testen die Einbettung ins Value System und diszipliniertes Skalierungstempo:

- Isolierte KI-Governance-Silos und unbegrenzte Pauschalverbote sind keine gute Lösung; beides kann Schatten-KI fördern.
- **AI Governance** in bestehende ITIL Practices wie Governance, Supplier Management, Information Security, Incident/Problem und Continual Improvement integrieren. **Risikostufen** und ein **AI Use-Case Register** verwenden.
- Beim Ausbau einer Fähigkeit zuerst die **schwächste bewertete Säule** anhand interner Livebelege verbessern, nicht Anbieterangaben vertrauen.

:::predict Vorhersage: Warum müssen externe KI-Modellanbieter über vorhandene **Supplier-Management-** und **Information-Security-Practices** gesteuert werden, statt dass Teams sie informell mit einer Kreditkarte anmelden?
Modellanbieter verarbeiten Organisationsdaten, legen Verfügbarkeit und Preise fest und bringen Pflichten zu Aufbewahrung und Compliance mit sich. Bestehende ITIL Practices machen Verträge, Datengrenzen und Incidentpfade durchsetzbar, bevor vertrauliche Daten in ein Werkzeug gelangen.
:::

:::exam-lens ITIL Foundation (Version 5), Checkpoints zu itil-6.2
- **AI Governance** in das bestehende ITIL Value System integrieren: Policies in Governance, Ausführung in Value Chain und Practices, Qualitätsprüfungen in Continual Improvement. Sie wirkt nie isoliert.
- **Risikostufen** und ein **AI Use-Case Register** mit Owner, Daten, Risiko, Genauigkeitsstichproben und Stilllegungskriterien nutzen, nicht Pauschalverbote oder ungeprüfte Rechte.
- Vor Skalierung das **ITIL AI Capability Model** anwenden und anhand echter interner Belege das **schwächste Fähigkeitselement** stärken, nicht allein anhand einer Anbieter-Demo.
:::
