---
id: ccsp-l-4.5
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-4.5
lang: de
title: 'Einsatz geprüfter sicherer Software: APIs, Lieferkette und Software von Drittanbietern'
summary: 'Wie Sie vertrauenswürdige Software in der Cloud einsetzen: Absicherung von APIs, Lieferkettenmanagement mit Lieferantenbewertung, Integritäts-,
  Authentizitäts- und Lizenzprüfungen, SBOMs sowie Verwaltung von Drittanbieter- und Open-Source-Software.'
origin: ai-draft
sources:
- url: https://owasp.org/API-Security/
  title: OWASP API Security Project
  checked: 2026-11-24
  expect:
  - api security
- url: https://csrc.nist.gov/pubs/sp/800/161/r1/upd1/final
  title: NIST SP 800-161 Rev. 1, Cybersecurity Supply Chain Risk Management
  checked: 2026-11-24
  expect:
  - supply chain
- url: https://www.cisa.gov/sbom
  title: CISA Software Bill of Materials
  checked: 2026-11-24
  expect:
  - software bill of materials
- url: https://www.rfc-editor.org/rfc/rfc6749
  title: RFC 6749, The OAuth 2.0 Authorization Framework
  checked: 2026-11-24
  expect:
  - oauth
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
Ein Logistik-SaaS-Unternehmen bindet 200 Kundensysteme über APIs an, läuft auf Containern aus öffentlichen Basis-Images, nutzt 1.400 Open-Source-Pakete und verbindet mehrere SaaS-Drittanbieter-Tools (Monitoring, E-Mail, Zahlungen) mit seiner Produktionsumgebung. Ein Lieferkettenangriff auf ein verbreitetes Build-Tool sowie ein durchgesickerter API-Schlüssel eines Partners, mit dem Sendungsdaten abgezogen wurden, haben den Vorstand davon überzeugt, dass „geprüfte sichere Software“ ein festes Programm werden muss. Der Cloud-Sicherheitsmanager entwirft es.
:::

## Was Sie wissen müssen

### APIs absichern

APIs sind das Eingangstor von Cloud-Anwendungen. Zentrale Praktiken, abgebildet auf die OWASP API Security Top 10:

- **Authentifizierung**: OAuth 2.0 mit kurzlebigen Zugriffstoken, OpenID Connect für Benutzeridentitäten, Mutual TLS für Partner mit hohem Vertrauensbedarf; API-Schlüssel nur zur Identifizierung von Clients, nicht als alleinige Authentifizierung.
- **Autorisierung auf Objekt- und Funktionsebene**: Prüfen Sie, ob der Aufrufer auf jedes konkrete Objekt (Broken Object Level Authorization ist das größte API-Risiko) und auf jede Funktion zugreifen darf.
- **Eingabevalidierung und Schema-Durchsetzung**: Validieren Sie Anfragen gegen OpenAPI-Schemas; weisen Sie unerwartete Felder zurück, um Mass Assignment zu verhindern.
- **Rate Limiting und Kontingente**, um Missbrauch und Ressourcenerschöpfung zu verhindern.
- **Inventar**: Kennen Sie jede API und Version, einschließlich alter und Test-Endpunkte, die Angreifer gezielt suchen.
- **Protokollierung und Überwachung** von API-Aufrufen je Client.
- **API Gateways** zentralisieren Authentifizierung, Rate Limiting und Protokollierung.

### Lieferkettenmanagement

NIST SP 800-161 beschreibt das Cybersecurity Supply Chain Risk Management (C-SCRM). Für Software gilt:

- **Lieferantenbewertung**: Sicherheitspraktiken, Zertifizierungen, Umgang mit Schwachstellen, finanzielle Tragfähigkeit, Standort und Unterauftragsverarbeiter.
- **Integrität**: Prüfen Sie, ob Software nicht verändert wurde: Prüfsummen, signierte Pakete und Container-Images, reproduzierbare Builds, Herkunftsnachweise (Provenance Attestations, zum Beispiel im SLSA-Stil).
- **Authentizität**: Bestätigen Sie, dass die Software aus der angegebenen Quelle stammt (Signaturprüfung gegen vertrauenswürdige Schlüssel, offizielle Registries).
- **Lizenzierung**: Prüfen Sie Open-Source-Lizenzen auf Verpflichtungen und Konflikte und erfassen Sie kommerzielle Lizenzen.
- **Software Bill of Materials (SBOM)**: eine maschinenlesbare Liste der Komponenten und Versionen in einem Produkt, die von der CISA gefördert wird. Mit SBOMs beantworten Sie die Frage „Sind wir betroffen?“ innerhalb von Stunden, wenn eine neue Schwachstelle bekannt wird.

### Verwaltung von Drittanbieter-Software

- Führen Sie ein **Inventar** der Drittanbieter- und Open-Source-Komponenten sowie SaaS-Integrationen.
- Nutzen Sie **vertrauenswürdige Repositories** (interne Mirrors und Proxies) mit Scanning, statt zur Build-Zeit direkt aus dem Internet zu laden.
- **Pinnen Sie Versionen** und aktualisieren Sie gezielt; überwachen Sie Schwachstellen mit SCA-Werkzeugen.
- Begrenzen Sie **Berechtigungen von Integrationen**: Ein Monitoring-SaaS benötigt Lesezugriff auf Metriken, keine Administratorrechte.
- Planen Sie für das **Support-Ende** und aufgegebene Projekte.

### Prüfung vor dem Einsatz

Vor dem produktiven Einsatz sollte Software Folgendes bestehen: Quellen- und Signaturprüfung, Schwachstellenscan, Lizenzprüfung, Konfigurationsprüfung sowie bei wichtigen Anbietern eine Sicherheitsbewertung und Vertragsbedingungen (Benachrichtigung bei Schwachstellen, Behebungsfristen, Auditrecht).

### Open-Source-Risiken in der Praxis

Open-Source-Komponenten machen den Großteil einer modernen Anwendung aus, daher ist ihr Risiko auch Ihr Risiko. Schauen Sie über bekannte Schwachstellen hinaus: Prüfen Sie, ob ein Projekt gepflegt wird (aktuelle Releases, aktive Maintainer, eine Sicherheitsrichtlinie), wie weit es verbreitet ist und ob seine eigenen Abhängigkeiten gesund sind. Bevorzugen Sie gut gepflegte Projekte für kritische Funktionen und planen Sie Ersatz für aufgegebene Projekte. Achten Sie auf **Typosquatting** (Pakete mit Namen, die bekannten Paketen ähneln) und **Dependency Confusion** (ein Angreifer veröffentlicht ein öffentliches Paket mit demselben Namen wie ein internes Paket), was interne Registries mit Namespace-Regeln verhindern. Wird eine kritische Komponente nur von sehr wenigen Personen gepflegt, sollten Sie deren Unterstützung oder einen eigenen Fork für Patches erwägen.

### API-Inventar und Lebenszyklus

Alte APIs sind ein häufiger Angriffsweg. Führen Sie ein Inventar mit Verantwortlichen, Versionen, verarbeiteten Daten und Konsumenten; veröffentlichen Sie eine Abkündigungsrichtlinie; überwachen Sie den Datenverkehr auf abgekündigten Versionen; und schalten Sie diese planmäßig ab. Testen Sie APIs mit derselben Sorgfalt wie Benutzeroberflächen, einschließlich Autorisierungstests für jeden Objekttyp.

## So funktioniert es in der Praxis

Das Programm des Managers:

1. **API-Sicherheit**: Alle externen APIs hinter einem API Gateway mit OAuth 2.0 Client Credentials und Mutual TLS für große Partner; Scopes je Client beschränkt auf die eigenen Sendungen (Prüfungen auf Objektebene in den Diensten); Rate Limits je Client; API-Inventar aus der Gateway-Konfiguration erzeugt; alte v1-Endpunkte abgeschaltet.
2. **Vorfall mit Partnerschlüssel**: API-Schlüssel durch OAuth-Clients mit 1-Stunden-Tokens ersetzt; Anomaliewarnungen, sobald sich das Anfragemuster eines Clients ändert.
3. **Build-Lieferkette**: Internes Artefakt-Repository dient als Proxy für öffentliche Registries mit Malware- und Schwachstellenscanning; Builds nutzen gepinnte Versionen und erzeugen SBOMs sowie signierte Herkunftsnachweise; bei der Bereitstellung werden Image-Signaturen geprüft.
4. **Open Source**: SCA in jeder Pipeline; Lizenzrichtlinie blockiert strenge Copyleft-Lizenzen in ausgelieferten Komponenten, sofern die Rechtsabteilung nicht zustimmt.
5. **SaaS-Integrationen**: Überprüfung der Berechtigungen jeder Integration; der Schlüssel des E-Mail-Anbieters ist auf das Senden beschränkt; vierteljährliche Zugriffsüberprüfung der Integrationen.

Beantwortung einer neuen Schwachstellenmeldung mithilfe von SBOMs:

```
Abfrage: Komponenten mit dem Namen "xml-parser" und Version < 4.2.1 über alle SBOMs
Ergebnis: 3 Dienste betroffen (shipment-import 2.8.0, label-service 1.4.2, billing-export 3.1.0)
Maßnahme: gepatchte Builds innerhalb von 26 Stunden bereitgestellt; Kunden per Sicherheitshinweis informiert
```

### Verträge und Pflichten von Anbietern

Für kommerzielle Software und SaaS sollten Verträge zeitnahe Schwachstellenbenachrichtigungen, Patch-Fristen nach Schweregrad, SBOMs oder Komponentenlisten auf Anfrage, sichere Entwicklungspraktiken, Benachrichtigung bei Sicherheitsvorfällen sowie ein Prüfungsrecht vorsehen. Überprüfen Sie kritische Anbieter jährlich.

### Zustand der Lieferkette messen

Verfolgen Sie den Anteil bereitgestellter Images mit geprüfter Signatur, das Alter der ältesten ungepatchten kritischen Abhängigkeit, die Zahl der Komponenten ohne bekannte Maintainer und die Zeit von der Bekanntgabe bis zur Behebung. Diese Kennzahlen zeigen, ob das Programm wirkt.

:::predict Ein Cloudteam schlägt eine Schutzmaßnahme vor, die jeden Upload von nicht verwalteten Geräten blockiert, auch bei einem genehmigten Arbeitsablauf im Außendienst. Wie sollte die Sicherheitsverantwortliche den Vorschlag bewerten?
Bewerten Sie die Schutzmaßnahme anhand der Datenklassifizierung, der Aufgabe der Benutzer und des dokumentierten Ausnahmeverfahrens, bevor Sie sie umfassend aktivieren. Die Sperre kann die Gefährdung senken, aber auch legitime Arbeit verhindern und nicht genehmigte Umgehungen fördern, wenn es für den Außendienst keinen unterstützten Weg gibt. Stellen Sie fest, welche Daten der Arbeitsablauf verarbeitet, ob verwaltete Geräte oder eine genehmigte Alternative verfügbar sind und welche Überwachung Richtlinienverstöße erkennen kann. Erproben Sie die Regel mit repräsentativen Benutzern, prüfen Sie blockierte Ereignisse und bestätigen Sie, dass die Ausnahme eine verantwortliche Person, einen Geltungsbereich und ein Ablaufdatum hat. Behalten Sie den Standardschutz für risikoreiche Daten bei und gewähren Sie nur dann eine eng begrenzte, dokumentierte Ausnahme, wenn der geschäftliche Bedarf belegt ist. Messen Sie sowohl die Abdeckung der Richtlinie als auch die betrieblichen Auswirkungen und passen Sie sie anhand beobachteter Nachweise an.
:::

:::warning Häufige Fehler
- **API-Schlüssel als alleinige Authentifizierung.** Sie geraten in Umlauf und laufen nicht ab. Nutzen Sie OAuth-Tokens und Mutual TLS.
- **Fehlende Prüfungen auf Objektebene.** Aufrufer lesen fremde Daten durch Ändern von IDs. Autorisieren Sie jedes Objekt.
- **Pakete zur Build-Zeit direkt aus dem Internet laden.** Bösartige oder veränderte Pakete gelangen in Builds. Nutzen Sie Proxies mit Scanning.
- **Keine SBOMs.** Sie können nicht schnell feststellen, ob Sie betroffen sind. Erzeugen und speichern Sie SBOMs.
- **Überprivilegierte SaaS-Integrationen.** Ein kompromittierter Anbieter greift auf Ihre Daten zu. Begrenzen Sie Berechtigungen.
- **Lizenzen ignorieren.** Rechtliche Verpflichtungen überraschen Sie später. Prüfen Sie Lizenzen in der Pipeline.

- **Einer Signatur vertrauen, ohne den Unterzeichner zu prüfen.** Eine gültige Signatur eines unbekannten Schlüssels beweist nichts. Prüfen Sie gegen Schlüssel, denen Sie für diesen Herausgeber vertrauen.
:::

:::exam-lens Prüfungsschwerpunkt
- Sichern Sie APIs mit starker Authentifizierung, Autorisierung auf Objektebene, Validierung, Rate Limiting und Inventar ab.
- Steuern Sie die Software-Lieferkette: Lieferantenbewertung, Integrität, Authentizität, Lizenzierung und SBOMs.
- Verwalten Sie Drittanbieter- und Open-Source-Software über Inventare, vertrauenswürdige Repositories und Integrationen nach dem Minimalprinzip.
:::

## Zusammenfassung

- APIs benötigen starke Authentifizierung und Autorisierung auf Objektebene.
- Prüfen Sie Integrität und Authentizität jeder Komponente vor dem Einsatz.
- SBOMs machen die Reaktion auf Schwachstellen schnell.
- Vertrauenswürdige Repositories und SCA begrenzen Open-Source-Risiken.
- Verträge und Berechtigungen begrenzen Risiken durch Drittanbieter.
- Prüfen Sie den Pflegezustand von Open-Source-Projekten, schützen Sie sich vor Typosquatting und Dependency Confusion und schalten Sie alte APIs planmäßig ab.
