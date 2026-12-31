---
id: ctfl-l-5.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.2]
lang: de
title: "Risikomanagement: Projektrisiken, Produktrisiken, Analyse und Steuerung"
summary: "Berechnen Sie den Risikograd aus Wahrscheinlichkeit und Auswirkung, unterscheiden Sie Projekt- und Produktrisiken, nutzen Sie die Produktrisikoanalyse für Umfang und Gründlichkeit der Tests und wählen Sie Maßnahmen wie Minderung, Akzeptanz, Übertragung und Notfallplanung."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://csrc.nist.gov/glossary/term/risk_management
    title: "NIST CSRC Glossary: Risk Management"
    checked: '2026-12-30'
    expect: ["risk management"]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Triage unter Termindruck bei einer Telemedizinplattform
Ein Telemedizinanbieter führt ein aktualisiertes Modul zur Rezeptverlängerung für 40 Kliniken ein. Fünf Testtage vor der Einführung erkennt QA zwölf mögliche Probleme: Ein Warnhinweis zu Wechselwirkungen könnte ausbleiben, der Bestätigungsdialog könnte das Empfangspersonal verwirren, der SMS-Anbieter der Staging-Umgebung liegt zwei Tage zurück und der leitende Automatisierungsingenieur fällt unerwartet aus. Jede Oberfläche gleich gründlich zu testen ist unmöglich. Risikomanagement hilft, Lieferbedrohungen von Gefahren für die Softwarequalität zu trennen und knappe Testzeit dort einzusetzen, wo ein Fehler den größten Schaden anrichtet.
:::

## Risikoattribute und Risikograd

Beim Softwaretesten ist ein **Risiko** ein mögliches zukünftiges Ereignis, eine Gefahr, Bedrohung oder Situation, deren Eintritt negative Folgen hätte (FL-5.2.1, K1). Ist das Problem bereits eingetreten, handelt es sich nicht mehr um ein Risiko, sondern um ein aktives **Problem**, das bearbeitet werden muss.

Zwei grundlegende Merkmale beschreiben jedes Risiko:

- **Eintrittswahrscheinlichkeit:** Wahrscheinlichkeit, dass das unerwünschte Ereignis eintritt. Mathematisch liegt sie strikt zwischen null und eins (0 < p < 1). Eine Wahrscheinlichkeit von 0 bedeutet unmöglich, 1 bedeutet Gewissheit und ist damit kein ungewisses Risiko.
- **Auswirkung (Schaden):** Schwere der Folgen beim Eintritt, gemessen etwa als finanzieller Verlust, Zeitplanverzug, Beeinträchtigung von Benutzern, regulatorische Strafe, Reputationsschaden oder Sicherheitsrisiko.

Aus Wahrscheinlichkeit und Auswirkung ergibt sich der **Risikograd**. Er dient als Prioritätswert dafür, wie dringend und gründlich ein Risiko behandelt werden muss. Höhere Risikograde erfordern stärkere Maßnahmen und frühere Aufmerksamkeit.

Teams bestimmen den Risikograd mit drei Ansätzen:

- **Quantitativ:** Numerische Wahrscheinlichkeit und Auswirkung werden multipliziert. Eine Wahrscheinlichkeit von 0.4 und ein Ausfallschaden von $50,000 ergeben beispielsweise eine erwartete Exposition von $20,000.
- **Qualitativ:** Einstufungen wie Niedrig, Mittel und Hoch werden in einer **Risikomatrix** kombiniert. Hohe Wahrscheinlichkeit und hohe Auswirkung können zum Beispiel ein kritisches Risiko ergeben.
- **Hybrid:** Numerische Skalen, etwa 1 bis 5 für Wahrscheinlichkeit und Auswirkung, ergeben einen Wert von 1 bis 25. Die Werte werden für Berichte in farbige Stufen wie Niedrig, Mittel, Hoch und Kritisch eingeteilt.

Die Nutzung von Risikoanalyse und Risikosteuerung zur Auswahl, Priorisierung und Verwaltung von Testaktivitäten heißt **risikobasiertes Testen**. Damit wird der Grundsatz umgesetzt, dass vollständiges Testen unmöglich ist: Die gründlichste Prüfung erfolgt dort, wo ein Versagen den größten Schaden anrichtet.

## Projektrisiken und Produktrisiken

CTFL v4.0 unterscheidet zwei Arten von Test-Risiken (FL-5.2.2, K2). Eine Verwechslung führt zu ungeeigneten Maßnahmen. Zusätzliche Grenzwerttests beheben keinen Personalmangel beim Lieferanten.

| Dimension | Projektrisiken | Produktrisiken |
|---|---|---|
| **Schwerpunkt** | Management und Steuerung des Testprojekts und der Lieferung | Qualitätsmerkmale des Softwareprodukts selbst, ausgerichtet an ISO/IEC 25010 |
| **Typische Kategorien** | Organisation (verspätete Lieferungen, falsche Schätzungen, Budgetkürzungen), Personal (Kompetenzlücken, Konflikte, Fluktuation, Kommunikationsprobleme), Technik (Umfangszuwachs, ungeeignete Werkzeuge), Lieferanten (Verzögerung, Insolvenz) | Funktionale Defekte (fehlende oder falsche Funktionen, falsche Berechnungen), Zuverlässigkeit (Abstürze), Performanceeffizienz (langsame Reaktion, schlechte Algorithmen), Usability (verwirrende UI), Sicherheit (Schwachstellen), Wartbarkeit (schlechte Architektur) |
| **Mögliche Folgen** | Verpasste Termine, Budgetüberschreitung, reduzierter Umfang, Nichterreichen geplanter Testziele | Unzufriedene Benutzer, Umsatz- oder Vertrauensverlust, Schaden an Dritten, mehr Supportaufwand, hohe Wartungskosten, Bußgelder oder bei sicherheitskritischen Systemen Verletzungen und Todesfälle |
| **Beispiele aus der Telemedizin** | Der SMS-Anbieter der Staging-Umgebung ist zwei Tage spät; der leitende Automatisierungsingenieur ist abwesend | Der Wechselwirkungsalarm bleibt aus; der Bestätigungsdialog verwirrt Klinikpersonal |
| **Hauptverantwortliche für die Minderung** | Testmanager, Projektmanager, Lieferverantwortliche oder Einkauf | Entwickler, Architekten, Product Owner, Sicherheitsexperten und Tester |

**Projektrisiken können Produktrisiken verursachen**, wenn sie nicht gesteuert werden. Fällt ein Automatisierungsingenieur aus und führt niemand Regressionstests aus, kann ein unentdeckter Berechnungsfehler in Produktion gelangen. Führen Sie die Kategorien trotzdem getrennt im Risikoregister, denn die frühen Maßnahmen unterscheiden sich.

:::predict Ein Zahlungs-Startup entdeckt morgens zwei Risiken: (1) Die Lizenz des Cloud-Lasttestwerkzeugs läuft drei Tage vor den Tests zur Hochsaison ab. (2) Die Rundungslogik für Währungen könnte bei Erstattungen Centbruchteile verlieren. Was ist Projekt- und was Produktrisiko?
Die ablaufende Lizenz ist ein **Projektrisiko** (technischer oder Lieferantenbereich), das Testzeitplan und Testfähigkeit bedroht. Der Rundungsfehler ist ein **Produktrisiko** der funktionalen Korrektheit, das Kunden und finanzielle Compliance betrifft.
:::

## Produktrisiken identifizieren und bewerten

Risikomanagement besteht aus zwei fortlaufenden Phasen: **Risikoanalyse** (Risiken verstehen) und **Risikosteuerung** (Maßnahmen ergreifen und Ergebnisse prüfen). Die **Produktrisikoanalyse** schafft ein gemeinsames Verständnis, damit das Team Testaufwand dort konzentriert, wo er das verbleibende Produktrisiko am besten senkt. Idealerweise beginnt sie früh im SDLC, etwa bei der Anforderungserhebung oder Releaseplanung, statt erst nach dem Programmieren.

Die Produktrisikoanalyse umfasst zwei Aktivitäten (FL-5.2.3, K2):

1. **Risikoidentifizierung:** Eine möglichst vollständige Liste möglicher Probleme des Produkts erstellen. Product Owner, Entwickler, Tester, Support, Compliance und gelegentlich Endbenutzer liefern unterschiedliche Perspektiven. Geeignet sind Brainstorming, Workshops, Interviews, frühere Defekte, Checklisten und Ursache-Wirkungs-Diagramme.
2. **Risikobewertung:** Erkannte Risiken gruppieren, zum Beispiel nach Sicherheit, Performance oder Abrechnungsgenauigkeit, Wahrscheinlichkeit und Auswirkung bewerten, Risikograd berechnen, priorisieren und mögliche Maßnahmen vorschlagen. Kategorien sind nützlich, weil Risiken derselben Gruppe oft von ähnlichen Maßnahmen profitieren. Umgehungen der Autorisierung können etwa eine automatisierte API-Sicherheitssuite und eine Prüfung der Rollenmatrix erfordern.

Die Analyse beeinflusst **Testumfang** und **Testtiefe** auf sechs konkrete Arten:

- **Testumfang:** Festlegen, welche Funktionen, Integrationen und Abläufe getestet werden und welche Bereiche mit geringem Risiko nur kurze Smoke-Tests erhalten.
- **Teststufen und -arten:** Geeignete Stufen (Komponente, Integration, System, Abnahme) und Arten auswählen, etwa Lasttests bei Durchsatzrisiken oder Penetrationstests bei Einschleusungsrisiken.
- **Testverfahren und Abdeckungsziele:** Bei risikoreicher Logik strengere Verfahren und höhere Ziele festlegen, beispielsweise BVA mit drei Werten oder Branch Coverage statt Statement Coverage.
- **Aufwandsschätzung:** Mehr Stunden und Testfälle für risikoreiche Module einplanen als für statische Informationsseiten.
- **Priorisierung:** Tests für die höchsten Risiken zuerst ansetzen, damit kritische Defekte früh entdeckt werden und noch Zeit zur Behebung bleibt.
- **Weitere Maßnahmen:** Ermitteln, ob zusätzliche Sicherungen nötig sind, etwa Architekturänderung, formelles Codeaudit, Canary-Deployment oder weitere Entwicklerschulung.

## Produktrisiken mindern, akzeptieren, übertragen oder absichern

Nach der Analyse folgt die **Produktrisikosteuerung** (FL-5.2.4, K2). Sie kombiniert **Risikominderung** durch Maßnahmen zur Senkung des Risikograds mit **Risikoüberwachung**. Bei der Überwachung wird geprüft, ob Maßnahmen gewirkt haben, werden neue Daten zur Anpassung früherer Schätzungen gesammelt und neue Risiken erkannt.

Vier strategische Reaktionen kommen infrage:

1. **Risikominderung (Reduktion):** Wahrscheinlichkeit, Auswirkung oder beides senken. Tests mindern Produktrisiken vor allem, indem sie Defekte früh finden, damit sie vor der Freigabe behoben werden. Weitere Hebel sind passende Spezialkenntnisse der Tester, größere Testunabhängigkeit, statische Reviews und Analysen, strengere Verfahren und höhere Abdeckungsziele, gezielte nichtfunktionale Tests sowie dynamische und Regressionstests.
2. **Risikoakzeptanz:** Auf weitere Minderungsmaßnahmen verzichten, weil deren Kosten den erwarteten Schaden übersteigen oder das Restrisiko innerhalb der Toleranz der Beteiligten liegt. Die Akzeptanz muss bewusst dokumentiert und von einer verantwortlichen Person genehmigt werden. Sie darf kein versehentliches Versäumnis sein.
3. **Risikoübertragung:** Finanzielle oder betriebliche Folgen an Dritte übertragen, etwa durch Cyberhaftpflichtversicherung, einen externen Zahlungsdienstleister mit Verantwortung für PCI-Kartenspeicherung oder Entschädigungsklauseln in Lieferantenverträgen. Die Übertragung verringert meist die Auswirkung für die eigene Organisation, beseitigt aber nicht den Softwarefehler.
4. **Notfallplanung:** Ein Ausweichverfahren vorbereiten, das *nur bei Eintritt* des Risikos greift. Beispiele sind Feature-Flags für sofortigen Rollback, Circuit Breaker zum Abschalten eines überlasteten Empfehlungselements oder ein manueller Faxprozess für Apotheken, wenn die elektronische Verschreibung ausfällt.

:::warning Tests senken Produktrisiken, garantieren aber kein Nullrisiko
Auch gründliche risikobasierte Tests lassen **Restrisiken**. Tests erkennen Defekte in untersuchten Pfaden und Bedingungen. Sie können nicht beweisen, dass unter allen künftigen Eingaben und Umgebungen nie ein Fehler auftritt. Ergänzen Sie Testmaßnahmen durch Überwachung sowie klare Rollback- und Notfallverfahren für kritische Produktionsabläufe.
:::

## Interaktives Szenario: Produktrisiken in der Telemedizin triagieren

Gehen Sie zwei verknüpfte Entscheidungen zur Einführung der Rezeptverlängerung durch. Ordnen Sie die Maßnahme dem tatsächlichen Risikotyp und Risikograd zu.

```oca-lab
{
  "id": "ctfl-l-5-2-risk-triage",
  "type": "branch",
  "title": "Analyse und Steuerung von Produktrisiken",
  "prompt": "Fünf Testtage vor der Einführung von Rezeptverlängerungen für 40 Kliniken: triagieren Sie das größte Risiko und wählen Sie die stärkste Maßnahme zur Risikosteuerung.",
  "trademark": "ISTQB ist eine eingetragene Marke des International Software Testing Qualifications Board. OpenCert Academy ist unabhängig und weder mit ISTQB verbunden noch von ISTQB unterstützt.",
  "start": "classify",
  "nodes": {
    "classify": {
      "prompt": "Vier Risiken stehen an der Tafel. Welches erfordert sofortige Produktrisikominderung durch gründlicheren Testentwurf und Testausführung?",
      "choices": [
        {
          "label": "Der Anbieter des SMS-Gateways lieferte seine Testsandbox zwei Tage verspätet",
          "verdict": "avoid",
          "outcome": "Projektrisiko fälschlich als Produktrisiko eingestuft",
          "explain": "Eine verspätete Lieferantensandbox ist ein Projektrisiko, das den Zeitplan bedroht. Eskalieren Sie es an das Projektmanagement oder simulieren Sie das Gateway vorübergehend, statt klinische Testentwurfszeit als Reaktion auf ein Softwaredefektrisiko einzusetzen."
        },
        {
          "label": "Der Wechselwirkungsalarm könnte bei unverträglichen Medikamenten unbemerkt ausbleiben (mittlere Wahrscheinlichkeit, katastrophale Auswirkung auf die Patientensicherheit)",
          "next": "control",
          "verdict": "best",
          "outcome": "Höchstes Produktrisiko zuerst priorisiert",
          "explain": "Auch bei mittlerer Wahrscheinlichkeit ergibt die katastrophale Gefährdung der Patientensicherheit einen kritischen Risikograd. Dieses Produktrisiko hat beim risikobasierten Testen höchste Priorität und erfordert fachkundige klinische Prüfung sowie strengste Testabdeckung."
        },
        {
          "label": "Eine Schrift im Marketingbanner wird auf einem älteren Tablet mit einem Pixel weniger Breite dargestellt (geringe Wahrscheinlichkeit, kosmetische Auswirkung)",
          "verdict": "avoid",
          "outcome": "Kosmetisches Risiko mit geringer Auswirkung vor Patientensicherheit eingeordnet",
          "explain": "Geringe Wahrscheinlichkeit und vernachlässigbare Auswirkung ergeben einen niedrigen Risikograd. Dafür knappe Tage vor der Freigabe einzusetzen widerspricht risikobasiertem Testen. Das Risiko kann dokumentiert akzeptiert oder zurückgestellt werden."
        }
      ]
    },
    "control": {
      "prompt": "Entwickler haben die Alarm-Engine korrigiert, bis zur Einführung bleiben drei Tage. Welche Kombination von Maßnahmen zur Produktrisikosteuerung ist am stärksten?",
      "choices": [
        {
          "label": "Das Risiko ausschließlich mit einer Lieferantenversicherung übertragen und Regressionstests überspringen, um den Termin zu halten",
          "verdict": "avoid",
          "outcome": "Gefährliche Abhängigkeit von Risikoübertragung",
          "explain": "Eine Versicherung kann Rechtskosten nach einem Schaden ausgleichen, verhindert aber nicht, dass ein Patient unverträgliche Medikamente erhält. Ein hohes Risiko für die Patientensicherheit muss vor der Freigabe aktiv gemindert werden."
        },
        {
          "label": "Einen unabhängigen Tester mit Fachkenntnis einsetzen, statische Analyse sowie Entscheidungstabellen- und Grenzwerttests durchführen, Regressionstests wiederholen und einen Rollback per Feature-Flag vorbereiten",
          "verdict": "best",
          "outcome": "Mehrschichtige Minderung mit Notfallplanung",
          "explain": "Wirksame Produktrisikosteuerung kombiniert vorbeugende statische Prüfungen, gezielte dynamische Tests mit hoher Abdeckung durch erfahrene unabhängige Tester und einen konkreten Notfallplan mit Rollback und manueller klinischer Kontrolle, falls Produktion einen unerwarteten Sonderfall zeigt."
        },
        {
          "label": "Das Restrisiko im Stand-up mündlich akzeptieren, weil Entwickler ihrer Korrektur vertrauen",
          "verdict": "avoid",
          "outcome": "Informelle, ungeprüfte Risikoakzeptanz",
          "explain": "Das Vertrauen von Entwicklern ersetzt keine Testnachweise. Kritische Risiken für die Patientensicherheit erfordern formelle Prüfung und Governance, keine beiläufige mündliche Zustimmung."
        }
      ]
    }
  }
}
```

Vor der Freigabe sollte das Team das Risiko erneut bewerten. Eine Maßnahme kann die Eintrittswahrscheinlichkeit senken, ohne die mögliche Auswirkung zu verändern. Auch neue Informationen aus Tests oder Änderungen am Produkt können die Priorität verschieben. Deshalb gehören aktueller Risikograd, Verantwortlichkeit und vereinbarte Reaktion in die laufende Kommunikation.

:::exam-lens Risikomanagement-Fallen in CTFL v4.0 erkennen
Prüfen Sie bei Aufgaben zu Abschnitt 5.2 zuerst, ob **Projektrisiko** (Lieferung, Budget, Personal, Lieferant, Werkzeuge, Umfangszuwachs) oder **Produktrisiko** (Qualitätsmangel, der Benutzern oder Beteiligten auffällt) gemeint ist. Achten Sie dann auf absolute Aussagen: Die Wahrscheinlichkeit liegt strikt zwischen 0 und 1, Akzeptanz verlangt eine bewusste Bewertung durch Beteiligte, und Übertragung verlagert die *Folgen*, nicht den Defekt. **Risikoüberwachung** ist keine einmalige Abhakaktion. Sie prüft die Wirksamkeit von Maßnahmen und entdeckt Risiken, die späte Codeänderungen verursachen.
:::
