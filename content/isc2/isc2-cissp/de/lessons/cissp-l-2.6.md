---
id: cissp-l-2.6
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-2.6
lang: de
title: Datensicherheitskontrollen und Compliance-Anforderungen bestimmen
summary: Datenzustände, Scoping und Tailoring, Auswahl von Standards sowie Schutzmethoden wie DRM, DLP und CASB.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/tailoring
  title: Tailoring (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - tailoring
- url: https://csrc.nist.gov/glossary/term/data_loss_prevention
  title: Data loss prevention (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - data loss
- url: https://csrc.nist.gov/glossary/term/digital_rights_management
  title: Digital rights management (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - rights
- url: https://www.pcisecuritystandards.org/
  title: PCI Security Standards Council
  checked: 2026-11-23
  expect:
  - pci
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
Ein Telemedizin-Unternehmen verarbeitet Videokonsultationen von Patienten, Rezepte, Abrechnungen und Analysen. Es ist in drei Ländern tätig, akzeptiert Kartenzahlungen, nutzt eine Cloud-Analyseplattform und teilt anonymisierte Daten mit einem Forschungspartner. Auditoren stehen vor der Tür, und das Produktteam möchte eine neue Funktion einführen, die Konsultationsnotizen in einem Freitextfeld speichert. Der Sicherheitsmanager muss entscheiden, welche Kontrollen für welche Daten gelten, prüfen, ob die Auswahl die Compliance-Anforderungen erfüllt, und den Entwicklern erklären, warum manche Daten stärker geschützt werden als andere.
:::

## Was Sie wissen müssen

### Kontrollen folgen den Daten und Pflichten

Datensicherheitskontrollen werden auf Grundlage von drei Eingangsgrößen ausgewählt:

1. **Klassifizierung und Wert** der Daten (aus den vorherigen Lektionen).
2. **Gesetzliche, regulatorische und vertragliche Pflichten**, die mit dem jeweiligen Datentyp verbunden sind.
3. **Risikobewertung** der Bedrohungen und des Zustands der Daten (at rest, in transit, in use).

Ziel ist es, die richtigen Kontrollen an der richtigen Stelle zu angemessenen Kosten anzuwenden und Auditoren gegenüber Nachweise vorlegen zu können.

### Scoping und Tailoring

Frameworks liefern einen umfangreichen Katalog an Kontrollen. Organisationen wenden diese nicht blind an.

- **Scoping**: Festlegung, welche Systeme und Daten in den Geltungsbereich eines bestimmten Standards fallen. PCI DSS gilt für die Cardholder Data Environment, sodass Segmentierung den Geltungsbereich und den Aufwand reduziert.
- **Tailoring**: Anpassung der Kontroll-Baseline an den Kontext der Organisation durch Entfernen, Hinzufügen oder Ändern von Kontrollen mit dokumentierter Begründung.
- **Compensating Controls (Kompensierende Kontrollen)**: Alternativen, die den Zweck einer Anforderung erfüllen, wenn die vorgegebene Kontrolle nicht angewendet werden kann.
- **Control Inheritance (Kontrollvererbung)**: Ein System stützt sich auf Kontrollen, die von einer Plattform oder einem Anbieter bereitgestellt werden, etwa die physische Sicherheit in einem Cloud-Rechenzentrum. Dokumentieren Sie mithilfe eines Shared Responsibility Model, wer was bereitstellt.

### Standards und Baselines

| Quelle | Typische Verwendung |
|---|---|
| PCI DSS | Sicherheit von Zahlungskartendaten, durchgesetzt über Verträge der Kartenorganisationen |
| HIPAA Security Rule | Schutz elektronischer geschützter Gesundheitsinformationen in den USA |
| DSGVO (GDPR) und andere Datenschutzgesetze | Sicherheit personenbezogener Daten und Rechenschaftspflicht |
| ISO/IEC 27001 und 27002 | Managementsystem und Kontrollkatalog |
| NIST SP 800-53 und SP 800-171 | Kontrollen für US-Bundesbehörden und zum Schutz von Controlled Unclassified Information in Systemen von Auftragnehmern |
| Branchenspezifische Vorschriften | Finanz-, Energie-, Telekommunikationssektor und weitere |

### Technische Kontrollen nach Datenzustand

| Zustand | Kontrollen |
|---|---|
| At rest (im Ruhezustand) | Vollständige Festplatten- oder Datenbankverschlüsselung, Verschlüsselung auf Dateiebene für sensible Felder, Schlüsselverwaltung getrennt von den Daten, Zugriffskontrolle, Backup-Schutz |
| In transit (bei der Übertragung) | TLS für Web und APIs, VPN, sichere Dateiübertragung, gegenseitige Authentifizierung, E-Mail-Verschlüsselung bei Bedarf |
| In use (in Verwendung) | Starke Authentifizierung, rollenbasierter Zugriff, Maskierung von Feldern in Benutzeroberflächen, Anwendungskontrollen, sichere Enklaven für hochsensible Verarbeitung |

Die Schlüsselverwaltung ist Teil der Datensicherheit. Eine Verschlüsselung ist nur so stark wie der Schutz der Schlüssel, deren Rotation, Sicherung und Vernichtung.

### Data Loss Prevention und Rechteverwaltung

- **Data Loss Prevention (DLP)** prüft Daten in motion, at rest und auf Endpunkten und blockiert oder warnt bei Richtlinienverstößen, etwa bei Kartennummern in E-Mails.
- **Digital Rights Management (DRM) oder Information Rights Management (IRM)** verknüpft Nutzungsrechte direkt mit einer Datei, sodass der Schutz mitwandert: kein Drucken, kein Weiterleiten, Ablaufdatum.
- **Cloud Access Security Broker (CASB)** und Cloud-Security-Posture-Tools überwachen SaaS- und Cloud-Daten.
- **Database Activity Monitoring** überwacht Abfragen auf sensiblen Datenspeichern.

### Privacy Engineering

Gestalten Sie Systeme so, dass Datenschutz von Grund auf integriert ist: weniger erheben, Identifikatoren vom Inhalt trennen, Zwecke festlegen, Betroffenen Auskunfts- und Löschwege bieten und Verarbeitungsverzeichnisse führen. Für neue risikoreiche Verarbeitungen werden Datenschutz-Folgenabschätzungen (Privacy Impact Assessments bzw. Data Protection Impact Assessments) durchgeführt.

### Nachweise und Compliance

Kontrollen zählen nur, wenn Sie diese belegen können. Sammeln Sie kontinuierlich Nachweise: Konfigurationsexporte, Protokolle von Zugriffsüberprüfungen, Scan-Ergebnisse, Schulungsnachweise und Richtliniengenehmigungen. Ordnen Sie jede Kontrolle der erfüllten Anforderung zu, sodass eine einzige Kontrolle mehreren Standards dienen kann. Interne Audits und Readiness Reviews decken Lücken auf, bevor externe Auditoren sie finden.

### Dritte und Datenweitergabe

Daten, die mit Partnern geteilt werden, erfordern einen Vertrag, der Zweck, Sicherheitsanforderungen, Rückgabe oder Löschung sowie Auditrechte festlegt. Für Analysen und Forschung wenden Sie De-Identifizierung an und testen das Risiko einer Re-Identifizierung.

## So funktioniert es in der Praxis

### Erstellung einer Kontrollzuordnung für das Telemedizin-Unternehmen

| Datentyp | Pflichten | Zentrale Kontrollen | Nachweise |
|---|---|---|---|
| Patientenakten | Gesundheitsdatenschutzrecht, besondere Kategorien nach DSGVO | Feldverschlüsselung, rollenbasierter Zugriff mit Break-Glass-Protokollierung, Audit-Trails, Aufbewahrungsfristen | Zugriffsüberprüfung, Protokollstichproben, DPIA |
| Zahlungskartendaten | PCI DSS | Tokenisierung über Zahlungsanbieter, Netzwerksegmentierung, keine Speicherung von Kartendaten | Scope-Diagramm, Anbieter-Attestierung |
| Video-Sitzungsstreams | Datenschutzrecht, Vertrag | TLS mit starken Chiffren, standardmäßig keine Aufzeichnung, Einwilligungsbildschirm | Konfigurationsexport, Einwilligungsprotokolle |
| Analyseauszüge | Datenschutzrecht, Forschungsvereinbarung | De-Identifizierung, Unterdrückung kleiner Fallzahlen, eingeschränkter Arbeitsbereich | Bericht zum Re-Identifizierungstest |
| Konsultationsnotizen (neues Freitextfeld) | Gesundheitsdatenschutzrecht | Als sensible Gesundheitsdaten klassifizieren, Feld verschlüsseln, DLP-Scan auf Identifikatoren, Zugriff nur für behandelnden Arzt | Design-Review-Nachweis |

### Reduzierung des PCI-Geltungsbereichs

Anstatt Kartennummern selbst zu verarbeiten, leitet das Unternehmen die Zahlung auf die gehostete Seite des Anbieters um und erhält ein Token. Die Cardholder Data Environment schrumpft auf den Anbieter. Das Unternehmen behält dennoch Pflichten: Es muss die Integrität der Weiterleitung sicherstellen, die Attestation of Compliance des Anbieters vorhalten und diese jährlich überprüfen.

### Ein Tailoring-Nachweis

```
Baseline:      NIST SP 800-53 Moderate-Set, angepasst an das Unternehmensrisiko
Kontrolle:     Sitzungssperre nach 15 Min. Inaktivität
Tailoring:     Klinische Arbeitsstationen: 30 Min. mit Abmeldung per Proximity-Badge
Begründung:    Patientensicherheit, gemeinsam genutzte Stationen in Behandlungsräumen
Kompensierend: Badge-basierte automatische Abmeldung beim Verlassen durch den Arzt,
               Blickschutzfilter für Bildschirme, Monitoring inaktiver Sitzungen
Genehmigt von: CISO und klinische Leitung; Überprüfung 2027-06
```

### Sammlung von Nachweisen

Erstellen Sie einen Kalender für wiederkehrende Nachweise: vierteljährliche Zugriffsüberprüfungen, monatliche Schwachstellenscans, jährlicher Penetrationstest und Schulungsbestätigungen. Speichern Sie die Aufzeichnungen in einem kontrollierten Repository, gekennzeichnet nach Kontroll-ID.

:::predict Nachweis: Ein Finanzteam möchte Gehaltsabrechnungsdateien an einen neuen gehosteten Dienst senden. Die Anbieterprüfung ist jedoch unvollständig, und das Ziel steht nicht auf der genehmigten Liste. Welche Kontrollentscheidung ist angemessen?
Die Übertragung der Gehaltsdaten blockieren, bis das Ziel die Anbieterprüfung bestanden hat und der Dateneigentümer Zweck und Umgang genehmigt. Zugriff, Aufbewahrung, Löschung, Verschlüsselungsverantwortung und Bedingungen für Sicherheitsvorfälle prüfen. Muss die Finanzabteilung zwischenzeitlich fortfahren, einen bereits genehmigten Dienst verwenden und diese vorübergehende Entscheidung dokumentieren. Dringlichkeit berechtigt nicht zur Nutzung eines nicht gelisteten Ziels.
:::

### Durchgearbeitetes Beispiel: Die Entscheidung anwenden

Die Übertragung aussetzen und Dateneigentümer, Klassifizierung, Ziel und Geschäftszweck feststellen. Das Sicherheitsteam sollte den Dienst anhand der Anforderungen der Organisation bewerten, bevor es die Datenübertragung genehmigt. Eine Richtlinienangabe allein reicht nicht aus. Der Ablauf braucht eine durchsetzbare Zielregel, einen Verantwortlichen und einen Prüfweg für berechtigte Ausnahmen. Eine Verhinderung von Datenabfluss kann eine Übertragung melden oder blockieren. Der Hinweis muss aber Mitarbeitende erreichen, die rechtzeitig entscheiden können. Das Team sollte prüfen, welche Daten der Dienst speichert, wer darauf zugreifen kann, wie der Anbieter Löschungen handhabt und welche Nachweise seine Zusagen belegen. Wird der Dienst genehmigt, sind zulässige Felder, Zugriffsrollen, Aufbewahrung, Verschlüsselungsverantwortung und Kontakte für Sicherheitsvorfälle zu dokumentieren. Die Regel mit einem harmlosen Beispieldatensatz ohne Gehaltsinformationen testen. Bestätigen, dass ein genehmigtes Ziel funktioniert und ein nicht genehmigtes Ziel wie vorgesehen gestoppt oder eskaliert wird. Das Testergebnis zum Kontrolldatensatz nehmen. Ist der Geschäftsbedarf dringend, einen bereits genehmigten Kanal verwenden und die vorübergehende betriebliche Entscheidung dokumentieren. Dringlichkeit darf nicht als Genehmigung gelten, den Dateneigentümer zu umgehen.

:::warning Häufige Fehler
- **Alle Kontrollen überall anwenden.** Scoping und Tailoring sparen Geld und lenken die Aufmerksamkeit auf das Wesentliche.
- **Compliance mit Sicherheit gleichsetzen.** Die Erfüllung eines Standards setzt ein Mindestniveau, bietet aber keinen vollständigen Schutz.
- **Schwache Schlüsselverwaltung.** Verschlüsselte Daten mit gefährdeten Schlüsseln sind nicht geschützt.
- **Shared Responsibility vergessen.** Cloud-Anbieter sichern ihren Teil, der Kunde sichert Konfiguration und Daten.
- **Fehlende Nachweise.** Eine nicht nachgewiesene Kontrolle gilt im Audit als fehlend.
- **Datenweitergabe ohne Vertragsbedingungen.** Haftung und gesetzliche Pflichten verbleiben bei Ihnen.
:::

:::exam-lens Prüfungsschwerpunkt
- Wählen Sie Kontrollen auf Basis von Datentyp, Zustand und Pflichten aus, nicht nach einem bevorzugten Produkt.
- Verstehen Sie Scoping, Tailoring, kompensierende Kontrollen und Kontrollvererbung.
- Ordnen Sie DLP, DRM, Tokenisierung und Verschlüsselung den passenden Szenarien zu.
- Erkennen Sie, welche Standards zu welchen Datentypen gehören.
- Wählen Sie Antworten, die Nachweise liefern und Schlüsselverwaltung korrekt einsetzen.
:::

## Zusammenfassung

- Kontrollen werden anhand von Klassifizierung, rechtlichen Pflichten und Risiko ausgewählt.
- Grenzen Sie den Scope eng ein, führen Sie Tailoring mit dokumentierter Begründung durch und nutzen Sie bei Bedarf kompensierende Kontrollen.
- Schützen Sie Daten at rest, in transit und in use durch eine disziplinierte Schlüsselverwaltung.
- DLP, Rechteverwaltung und Monitoring begegnen Datenabfluss und Missbrauch.
- Eine einzige Kontrolle kann mehreren Standards dienen, wenn sie zugeordnet und nachgewiesen wird.
- Verträge und De-Identifizierung regeln, was die Organisation verlässt.
