---
id: ccsp-l-4.6
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-4.6
lang: de
title: 'Cloud-Anwendungsarchitektur: ergänzende Sicherheitskomponenten und Kryptographie'
summary: 'Wie Cloud-Anwendungen durch Architektur geschützt werden: Web Application Firewalls, Database Activity Monitoring, XML- und API-Gateways,
  Kryptographie in Anwendungen, Sandboxing, Anwendungsvirtualisierung und Orchestrierung sowie Microservices- und Serverless-Muster.'
origin: ai-draft
sources:
- url: https://owasp.org/www-project-top-ten/
  title: OWASP Top 10
  checked: 2026-11-24
  expect:
  - web application security risks
- url: https://csrc.nist.gov/pubs/sp/800/190/final
  title: NIST SP 800-190, Application Container Security Guide
  checked: 2026-11-24
  expect:
  - container
- url: https://cloudsecurityalliance.org/research/guidance
  title: CSA Security Guidance
  checked: 2026-11-24
  expect:
  - security guidance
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
Ein Ticketing-Unternehmen zerlegt seinen Monolithen in einer Public Cloud in Microservices: ein Web-Frontend, eine öffentliche API, Dienste für Veranstaltungen, Bestellungen und Zahlungen, eine Serverless-Funktion zur Erzeugung von PDF-Tickets sowie eine verwaltete Datenbank. Während des Design-Reviews fragt der Architekt, welche Sicherheitskomponenten vor und zwischen diese Bausteine gehören, wo Kryptographie eingesetzt wird und wie Dienste voneinander isoliert werden. Die Cloud-Sicherheitsleitung antwortet mit einer Referenzarchitektur.
:::

## Was Sie wissen müssen

### Ergänzende Sicherheitskomponenten

| Komponente | Aufgabe | Platzierung |
|---|---|---|
| Web Application Firewall (WAF) | Filtert HTTP-Verkehr auf Angriffe wie Injection und Cross-Site Scripting, Bots und Ratenmissbrauch | Vor Web-Apps und APIs (oft am CDN oder Load Balancer) |
| API Gateway | Authentifiziert Clients, erzwingt Kontingente, validiert Anfragen, leitet an Dienste weiter, protokolliert Aufrufe | Vor APIs, auch zwischen internen Domänen |
| XML Gateway | Prüft und validiert XML- und SOAP-Nachrichten, Schema-Durchsetzung, Schutz vor XML-Bedrohungen | Vor Legacy-XML-Diensten und B2B-Integrationen |
| Database Activity Monitoring (DAM) | Überwacht und alarmiert bei Datenbankabfragen und privilegierten Aktivitäten, unabhängig von den eigenen Logs der Datenbank | Nahe an Datenbanken |
| Service Mesh | Mutual TLS zwischen Diensten, Traffic-Richtlinien, Telemetrie | Zwischen Microservices |
| Content Delivery Network | Speichert Inhalte im Cache, fängt DDoS-Verkehr am Rand ab | Vor öffentlichen Inhalten |

Diese Komponenten sorgen für Defense in Depth, ersetzen jedoch keinen sicheren Code.

### Kryptographie in Anwendungen

- **TLS** für sämtlichen Datenverkehr, einschließlich interner Aufrufe (oft über ein Service Mesh mit Mutual TLS).
- **Verschlüsselung im Ruhezustand** durch verwaltete Dienste sowie **Verschlüsselung auf Anwendungsebene** für besonders sensible Felder (Verschlüsselung vor dem Speichern, sodass Datenbankadministratoren nur Chiffretext sehen).
- **Envelope Encryption** mit Schlüsseln aus einem KMS; Schlüssel niemals hart kodieren.
- **Signieren** von Tokens (JWT mit starken Algorithmen, Schlüsselrotation), Webhooks und Nachrichten für Integrität und Authentizität.
- **Passwort-Hashing** mit langsamen, gesalzenen Algorithmen.

### Sandboxing und Isolation

**Sandboxing** führt Code in einer eingeschränkten Umgebung aus, sodass sich eine Kompromittierung nicht ausbreitet: getrennte Container oder VMs je Dienst, gVisor-ähnliche oder MicroVM-Sandboxes für nicht vertrauenswürdigen Code, eingeschränkte Systemaufrufe, schreibgeschützte Dateisysteme, keine unnötigen Privilegien. Serverless-Funktionen laufen in vom Anbieter verwalteten Sandboxes; Kunden kontrollieren weiterhin deren Berechtigungen und Code.

### Anwendungsvirtualisierung und Orchestrierung

**Container** bündeln Anwendungen samt ihren Abhängigkeiten; **Orchestrierer** (Kubernetes) planen und verwalten sie. Zur Sicherheit der Orchestrierung gehören: Absicherung der Control-Plane-API, RBAC, Netzwerkrichtlinien zwischen Pods, Admission Control (nur signierte, gescannte Images; keine privilegierten Pods), Secrets-Verwaltung und Node-Härtung (NIST SP 800-190). **Anwendungsvirtualisierung** kann auch bedeuten, Anwendungen für Benutzer von zentralen Servern bereitzustellen und so von Endgeräten zu isolieren.

### Microservices- und Serverless-Muster

- **Zero Trust zwischen Diensten**: Jeden Aufruf authentifizieren und autorisieren (Dienstidentitäten, mTLS, Scopes), dem Netzwerk niemals vertrauen.
- **Minimalprinzip je Dienst**: Jede Funktion oder jeder Dienst hat eine eigene Identität und nur die benötigten Berechtigungen.
- **Ereignisgesteuerte Architekturen**: Ereignisse validieren und autorisieren, nicht nur HTTP-Aufrufe; Warteschlangen und Topics schützen.
- **Geheimnisse**: Zur Laufzeit aus einem Secrets Manager beziehen.
- **Observability**: Verteiltes Tracing und zentrale Protokollierung, um über viele kleine Komponenten hinweg untersuchen zu können.

### Überwachung der Komponenten

Jede Komponente liefert Sicherheitssignale: WAF-Blockierungsprotokolle, Authentifizierungsfehler am Gateway, Autorisierungsverweigerungen im Mesh, DAM-Alarme. Senden Sie diese mit einheitlichen Kennungen an das SIEM, damit Analysten eine Anfrage vom Rand bis zur Datenbank nachverfolgen können.

## So funktioniert es in der Praxis

Die Referenzarchitektur der Sicherheitsleitung für die Ticketing-Plattform:

1. **Edge**: CDN mit DDoS-Schutz; WAF mit verwalteten Regelsätzen, Bot-Schutz und Rate Limits auf Login- und Kauf-Endpunkten.
2. **API Gateway**: OAuth 2.0 für mobile und Partner-Clients; Validierung der Anfrageschemas; Kontingente je Client.
3. **Service Mesh**: Mutual TLS zwischen allen Diensten; Autorisierungsrichtlinien, sodass nur der Bestelldienst den Zahlungsdienst aufrufen darf.
4. **Zahlungsdienst**: Kartendaten werden niemals gespeichert (Tokens vom Zahlungsanbieter); Verschlüsselung auf Feldebene für Telefonnummern von Kunden mit einem KMS-Schlüssel, den nur der Bestelldienst verwenden darf.
5. **PDF-Funktion**: Serverless, eigene Identität mit Lesezugriff auf eine Warteschlange und Schreibzugriff auf einen Bucket; Abhängigkeiten gescannt; läuft mit kurzem Timeout.
6. **Datenbank**: Verwaltete Datenbank nur über privaten Endpunkt; DAM alarmiert bei Massenabfragen von Kundentabellen und bei privilegierten Änderungen.
7. **Kubernetes**: Admission Policy blockiert unsignierte Images und privilegierte Pods; Netzwerkrichtlinien setzen Default-Deny zwischen Namespaces durch.

Eine Autorisierungsrichtlinie im Mesh (vereinfacht):

```yaml
apiVersion: security.istio.io/v1
kind: AuthorizationPolicy
metadata:
  name: payments-allow-orders
  namespace: payments
spec:
  action: ALLOW
  rules:
  - from:
    - source:
        principals: ["cluster.local/ns/orders/sa/orders-service"]
    to:
    - operation:
        methods: ["POST"]
        paths: ["/v1/charges"]
```

### Abwägung zwischen Komponenten und Komplexität

Jede zusätzliche Komponente erhöht den Betriebsaufwand und die Zahl möglicher Ausfallpunkte. Wählen Sie Komponenten nach Risiko: Eine WAF und ein API Gateway sind für Anwendungen im Internet Standard; DAM ist für Datenbanken mit als vertraulich bzw. eingeschränkt eingestuften Daten gerechtfertigt; ein XML Gateway nur dort, wo XML-Integrationen bestehen. Verwaltete Varianten des Anbieters verringern den Betriebsaufwand. Überprüfen Sie die Architektur bei neuen Diensten, damit die Sicherheitskomponenten mit dem System Schritt halten.

### Die Architektur testen

Prüfen Sie, ob die Komponenten tatsächlich schützen: Führen Sie im Staging WAF-Tests mit bekannten Angriffsmustern durch, bestätigen Sie, dass ein Dienst ohne passende Identität vom Mesh abgewiesen wird, und prüfen Sie, ob DAM-Alarme bei simulierten Massenexporten auslösen. Ungetestete Kontrollen erzeugen trügerische Sicherheit.

:::predict Die Universität verlangt Passkeys für Mitarbeitende, doch ein Auftragnehmer hat in einer föderierten SaaS-App weiterhin ein lokales Passwort. Außerdem meldet eine Führungskraft, dass ein ausgeschiedener Mitarbeiter über Nacht aktiv blieb. Welches Problem im Identitätslebenszyklus sollte zuerst behoben werden?
Schließen Sie zuerst den Zugriffsweg der ausgeschiedenen Person, indem die maßgebliche Statusänderung im HR-System die föderierte Identität deaktiviert und aktive Sitzungen innerhalb der vorgeschriebenen Frist widerruft. Prüfen Sie anschließend, ob die SaaS-Anwendung die Deprovisionierung erhält und ob der lokale Passwortzugang deaktiviert oder kontrolliert ist. Das lokale Konto ist ein Umgehungsweg, aber das bekannte Konto der ausgeschiedenen Person stellt bereits ein aktives Zugriffsrisiko dar. Testen Sie den gesamten Ablauf für Eintritt, Wechsel und Austritt mit einer namentlich benannten Anwendungsverantwortlichen Person. Erfassen Sie Zeitstempel vom Quellereignis bis zur Deaktivierung beim Anbieter und prüfen Sie neben Mitarbeitenden auch externe Identitäten. Unterstützt die App keine automatische Deprovisionierung, weisen Sie einer nachverfolgten manuellen Kontrolle eine kurze Frist und eine verantwortliche Person zu und verlangen Sie Nachweise. Behandeln Sie eine erfolgreiche SSO-Anmeldung nicht als Beleg dafür, dass die Entfernung im Lebenszyklus funktioniert.
:::

```oca-lab
{
  "id": "ccsp-identity-decision-v1",
  "type": "branch",
  "title": "Zugriffsentscheidung prüfen",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Das HR-Austrittsdatum eines Auftragnehmers ist verstrichen, doch die föderierte SaaS-Anmeldung funktioniert weiterhin. Was ist zuerst zu tun?",
      "choices": [
        {
          "label": "Quellidentität deaktivieren, Sitzungen widerrufen und die Deprovisionierung in der SaaS-App prüfen.",
          "verdict": "best",
          "outcome": "Der bekannte Zugriffsweg der ausgeschiedenen Person ist geschlossen und geprüft.",
          "explain": "Das maßgebliche Lebenszyklusereignis verwenden und anschließend die Entfernung in nachgelagerten Systemen bestätigen.",
          "next": "second"
        },
        {
          "label": "Bis zur nächsten vierteljährlichen Zugriffsprüfung warten.",
          "verdict": "avoid",
          "outcome": "Das Konto bleibt während der Prüfungslücke aktiv.",
          "explain": "Regelmäßige Prüfungen ersetzen keine zeitnahe Deprovisionierung."
        }
      ]
    },
    "second": {
      "prompt": "Die SaaS-App kann die Entfernung nicht automatisieren. Welche Kontrolle sollte die verantwortliche Person einrichten?",
      "choices": [
        {
          "label": "Eine zeitnahe manuelle Deaktivierung mit verantwortlicher Person, Frist und Nachweis nachverfolgen.",
          "verdict": "best",
          "outcome": "Die Entfernung ist zugeordnet und überprüfbar.",
          "explain": "Ein zeitlich begrenztes manuelles Verfahren nutzen und die Integration erneut bewerten."
        },
        {
          "label": "Das Konto aktiv lassen, bis der Anbieter die Funktion ergänzt.",
          "verdict": "avoid",
          "outcome": "Für die bekannte Lücke gibt es keine Ausgleichskontrolle.",
          "explain": "Auch dokumentierte Einschränkungen brauchen eine verantwortliche Person und eine Maßnahme."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Die WAF als Ersatz für sicheren Code betrachten.** Sie senkt das Risiko, aber Angreifer umgehen Regeln. Beheben Sie auch den Code.
- **Unverschlüsseltes HTTP zwischen internen Diensten.** Angreifer im Netzwerk lesen und verändern den Verkehr. Nutzen Sie Mutual TLS.
- **Eine einzige Identität für alle Dienste.** Eine Kompromittierung breitet sich aus. Geben Sie jedem Dienst eine eigene Identität und eigene Berechtigungen.
- **Privilegierte Container.** Der Ausbruch auf den Host wird leichter. Blockieren Sie sie per Richtlinie.
- **Ungeschützte Ereigniskanäle.** Angreifer schleusen Ereignisse ein. Authentifizieren Sie Produzenten und validieren Sie Ereignisse.
- **Zu viele nicht verwaltete Komponenten.** Der Betrieb scheitert. Bevorzugen Sie verwaltete Komponenten und begründen Sie jede anhand des Risikos.

- **Gateways, die vollständige Request-Bodies protokollieren.** Protokolle füllen sich mit Tokens und personenbezogenen Daten. Protokollieren Sie Metadaten und maskieren Sie sensible Felder.
- **Kein Verantwortlicher für Sicherheitskomponenten.** WAF-Regeln und Mesh-Richtlinien veralten. Benennen Sie Verantwortliche und überprüfen Sie sie regelmäßig.
:::

:::exam-lens Prüfungsschwerpunkt
- Kennen Sie Zweck und Platzierung von WAF, API Gateway, XML Gateway, DAM und Service Mesh.
- Wenden Sie Kryptographie in Anwendungen an: TLS, Verschlüsselung auf Feldebene, Signierung, Schlüsselverwaltung.
- Nutzen Sie Sandboxing, Sicherheit bei der Container-Orchestrierung sowie Microservices- und Serverless-Muster.
:::

## Zusammenfassung

- Ergänzende Komponenten legen Schutzschichten um und zwischen Anwendungsteile.
- Kryptographie schützt Datenverkehr, sensible Felder und Nachrichtenintegrität.
- Sandboxing und Orchestrierungskontrollen begrenzen Kompromittierungen.
- Microservices erfordern Zero Trust zwischen Diensten und das Minimalprinzip je Dienst.
- Testen Sie die Architektur und halten Sie sie angemessen zum Risiko.
- Senden Sie Signale der Komponenten mit gemeinsamen Kennungen an das SIEM und protokollieren Sie Metadaten statt vollständiger Bodies.
