---
id: clf-l-2.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.4]
lang: de
title: "Sicherheitsdienste: Shield, WAF, GuardDuty, Inspector, Security Hub und wo Sie Hilfe finden"
summary: "Welcher AWS-Dienst Angriffe blockiert, welcher Bedrohungen erkennt, welcher Schwachstellen oder sensible Daten findet, wie Netzwerkkontrollen passen und wo Sicherheitsrat und -produkte zu finden sind."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/shield-chapter.html
    title: "AWS Shield (AWS documentation)"
    checked: 2026-11-24
    expect: ["DDoS"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
    title: "AWS WAF (AWS documentation)"
    checked: 2026-11-24
    expect: ["web application firewall"]
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty? (AWS documentation)"
    checked: 2026-11-24
    expect: ["threat detection"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "What is Amazon Inspector? (AWS documentation)"
    checked: 2026-11-24
    expect: ["vulnerability", "Amazon EC2 instances", "container images in Amazon ECR", "Lambda functions"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
    title: "What is AWS Security Hub? (AWS documentation)"
    checked: 2026-11-24
    expect: ["security posture"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor (AWS Support User Guide)"
    checked: 2026-11-24
    expect: ["close security gaps"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-are-securityhub-services.html
    title: "What are Security Hub and Security Hub CSPM?"
    checked: 2026-12-24
    expect: ["Security Hub CSPM", "Security Hub", "GuardDuty", "Inspector"]
  - url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
    title: "What is Amazon Macie?"
    checked: 2026-12-24
    expect: ["sensitive data", "Amazon S3"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Notfallplan für eine schlechte Sicherheitswoche
Ein Online-Ticketanbieter gerät an drei aufeinanderfolgenden Tagen unter Druck: Dienstag bringt eine volumetrische DDoS-Flut während eines Konzertverkaufs, Mittwoch zeigen Logs abgeflossene Zugangsdaten von einer bösartigen IP-Adresse und Donnerstag meldet eine ungepatchte Bibliotheks-CVE auf zwei EC2-Webservern. Indem Sie jede Bedrohung dem genauen **AWS-Schutz-, Erkennungs-, Scan- und Bündelungsdienst** zuordnen, erhält das Betriebsteam eine geschlossene Abwehr.
:::

## Wie AWS-Sicherheitsdienste vom Edge-Schutz bis zur zentralen Übersicht gestaffelt sind

```oca-walkthrough
{
  "id": "clf-l-2-4-security-pipeline",
  "mode": "flow",
  "platform": "AWS Layered Security Architecture",
  "title": "DDoS, Webangriffe, aktive Bedrohungen und CVEs den richtigen AWS-Sicherheitsdiensten zuordnen",
  "caption": "Shield fängt DDoS-Fluten ab, WAF filtert bösartigen HTTP-Verkehr, GuardDuty erkennt aktive Bedrohungen aus Logs, Inspector scannt Softwareschwachstellen und Security Hub bündelt alle Befunde.",
  "trademark": "Originales Architekturdiagramm von OpenCert Academy auf Basis der AWS-Dokumentation. Amazon Web Services und AWS sind Marken von Amazon.com, Inc. oder seinen verbundenen Unternehmen. OpenCert Academy ist nicht mit Amazon Web Services verbunden und wird nicht von AWS unterstützt.",
  "nodes": [
    { "id": "sh", "role": "DDoS-Abwehr", "label": "AWS Shield" },
    { "id": "waf", "role": "L7-HTTP-Filter", "label": "AWS WAF" },
    { "id": "gd", "role": "Bedrohungserkennung", "label": "Amazon GuardDuty" },
    { "id": "insp", "role": "CVE-Scanning", "label": "Amazon Inspector" },
    { "id": "hub", "role": "Zentrale Sicht", "label": "AWS Security Hub" }
  ],
  "edges": [
    { "from": "sh", "to": "waf", "label": "bereinigter L3/L4-Verkehr" },
    { "from": "waf", "to": "gd", "label": "Laufzeit-Logs" },
    { "from": "gd", "to": "hub", "label": "Bedrohungsbefunde" },
    { "from": "insp", "to": "hub", "label": "CVE-Befunde" }
  ],
  "steps": [
    {
      "label": "1. Volumetrische DDoS-Fluten am Edge abfangen (AWS Shield)",
      "note": "Shield Standard ist automatisch und kostenlos für alle AWS-Konten (L3/L4-Schutz auf CloudFront und Route 53). Das kostenpflichtige Shield Advanced ergänzt erweiterte Abwehr, Zugang zum Shield Response Team (SRT) und Kostenschutz vor DDoS-Skalierung.",
      "activeNodes": ["sh"],
      "states": { "sh": "DDoS abgewehrt" },
      "badge": "Shield stoppt Fluten; WAF prüft HTTP-Inhalte"
    },
    {
      "label": "2. Bösartige HTTP-Anfragen und Bots filtern (AWS WAF)",
      "note": "Angebunden an CloudFront, Application Load Balancers oder API Gateway blockiert AWS WAF SQL-Injection, XSS, schlechte Bots, geografisch gesperrten Verkehr und Scraping-IPs mit hoher Rate.",
      "activeNodes": ["sh", "waf"],
      "activeEdge": "sh->waf",
      "states": { "waf": "SQLi-/Ratenregeln" },
      "badge": "Nutzen Sie AWS Firewall Manager für WAF-/Shield-Regeln über Organizations"
    },
    {
      "label": "3. Aktive Kompromittierungen aus Logs erkennen (Amazon GuardDuty)",
      "note": "GuardDuty analysiert CloudTrail, VPC Flow Logs und DNS-Logs mit Threat Intelligence und ML ohne Agenten, um gestohlene Schlüssel, Krypto-Mining oder bösartige IPs zu melden.",
      "activeNodes": ["gd"],
      "states": { "gd": "Schlüsselmissbrauch gemeldet" },
      "badge": "Regionaler Dienst: GuardDuty in jeder aktiven Region einschalten"
    },
    {
      "label": "4. EC2, ECR-Images und Lambda auf CVEs scannen (Amazon Inspector)",
      "note": "Inspector scannt fortlaufend EC2-Instanzen, ECR-Container-Images und Lambda-Funktionen auf bekannte Softwareschwachstellen und ungewollte Netzwerkerreichbarkeit und scannt bei neuen CVEs erneut.",
      "activeNodes": ["insp"],
      "states": { "insp": "CVE in alter Bibliothek" },
      "badge": "Sensible PII in S3 finden? Mit Amazon Macie kombinieren"
    },
    {
      "label": "5. Alle Befunde und Sicherheitsbewertungen bündeln (AWS Security Hub)",
      "note": "Security Hub sammelt Befunde aus GuardDuty, Inspector, Macie und Partner-Tools in einem kontoübergreifenden Dashboard gegen Sicherheitsstandards (Amazon Detective unterstützt bei der Ursachenanalyse).",
      "activeNodes": ["gd", "insp", "hub"],
      "activeEdge": "insp->hub",
      "states": { "hub": "Einheitliche Lageansicht" },
      "badge": "Macht aus verteilten Warnungen eine priorisierte Aufgabenliste"
    }
  ]
}
```

## Kurzreferenz der AWS-Sicherheits- und Beratungsdienste

| Sicherheitsbedarf | Exakter AWS-Dienst | Unterscheidendes Prüfungsmerkmal |
|---|---|---|
| **DDoS-Schutz** | **AWS Shield** (**Standard** = kostenlos automatisch; **Advanced** = kostenpflichtig + SRT + Kostenschutz) | DDoS-Flut, L3/L4, Shield Response Team |
| **Filterung von Webanfragen** | **AWS WAF** (auf CloudFront, ALB, API Gateway) | SQL-Injection, XSS, ratenbasierte IP-Sperre, Bot-Kontrolle |
| **Firewallregeln über mehrere Konten** | **AWS Firewall Manager** | Zentrale Verwaltung von WAF, Shield Advanced und Security Groups über AWS Organizations |
| **Aktive Bedrohungserkennung** | **Amazon GuardDuty** | Analysiert CloudTrail, VPC Flow Logs und DNS-Logs mit ML und Threat Intelligence |
| **Softwareschwachstellen-Scan** | **Amazon Inspector** | Automatisierte CVE- und Erreichbarkeitsscans auf **EC2, ECR und Lambda** |
| **Erkennung sensibler Daten in S3** | **Amazon Macie** | Findet personenbezogene Daten/Kreditkarten und exponierte Buckets in **Amazon S3** |
| **Ursachenanalyse** | **Amazon Detective** | Visualisiert Aktivitätsgraphen, um zu klären, *warum* ein Sicherheitsbefund auftrat |
| **Zentrale Befunde und Sicherheitslage** | **AWS Security Hub** | Bündelt Befunde aus GuardDuty, Inspector und Macie und prüft Sicherheitsstandards |
| **Instanz- und Subnetz-Firewalls** | **Security Groups** (zustandsbehaftet, nur Allow) und **Network ACLs** (zustandslos, Allow + Deny) | VPC-Netzwerkkontrollen |
| **Konfigurationshilfe und Drittanbieter-Tools** | **AWS Trusted Advisor** (Sicherheitsprüfungen), **AWS Marketplace** (Drittanbieter-Firewalls), **AWS Knowledge Center / Security Center / Docs** | Offene Ports / fehlende Root-MFA schließen; Sicherheits-Appliances von Partnern kaufen |

Aktivieren Sie GuardDuty schnell in Ihrer aktiven Region:

```bash
aws guardduty create-detector --enable --region eu-west-1
```

:::predict Prüfen Sie vor dem Aufdecken: Ein Ingenieur möchte (1) veraltete Softwarebibliotheken mit bekannten CVEs auf EC2 und ECR-Container-Images automatisch finden und (2) Buckets mit ungeschützten Sozialversicherungsnummern in Amazon S3 automatisch erkennen. Welche zwei verschiedenen AWS-Dienste lösen diese Aufgaben?
**1. Amazon Inspector** scannt EC2, ECR und Lambda auf Softwareschwachstellen (CVEs) und ungewollte Netzwerkerreichbarkeit. **2. Amazon Macie** entdeckt sensible Daten (PII) und fehlkonfigurierte öffentliche oder unverschlüsselte Buckets in **Amazon S3**.
:::

:::warning Typische Verwechslungen bei AWS-Sicherheitsdiensten
- **WAF statt Shield bei volumetrischem DDoS wählen**: **Shield** mildert DDoS-Fluten; **WAF** filtert HTTP-/HTTPS-Anfrageinhalte (SQLi, XSS, Ratenlimits).
- **GuardDuty mit Inspector verwechseln**: **GuardDuty** erkennt *aktive Bedrohungen* in Logs (bösartige IPs, gestohlene Schlüssel); **Inspector** scannt nach *Softwareschwachstellen (CVEs)*.
- **Glauben, Shield Standard sei kostenpflichtig**: Shield Standard ist für jedes AWS-Konto **kostenlos und automatisch**; **Shield Advanced** ist die kostenpflichtige Stufe.
:::

:::exam-lens CLF-C02 Domain 2 (clf-2.4) Prüfpunkte
- Ordnen Sie Bedrohungen schnell zu: DDoS -> **Shield** (Standard kostenlos vs. Advanced kostenpflichtig/SRT); SQLi/XSS/Ratenlimit -> **WAF**; aktive Log-Bedrohungserkennung -> **GuardDuty**; EC2/ECR/Lambda-CVEs -> **Inspector**; sensible S3-Daten -> **Macie**; Ursachen-Graph -> **Detective**; zentrales Dashboard -> **Security Hub**.
- Merken Sie sich: **Trusted Advisor** empfiehlt das Schließen von Sicherheitslücken (offene Ports, fehlende Root-MFA), während **AWS Marketplace** Sicherheitsprodukte von Drittanbietern liefert.
:::


## Den Vorfall nach der Frage sortieren, die der Beleg beantworten muss

Trennen Sie beim hohen Verkehr am Dienstag zuerst Verfügbarkeitsschutz von Webanfrage-Regeln. AWS Shield Standard ist automatischer DDoS-Schutz; AWS WAF ist eine konfigurierbare Web-ACL, die HTTP- und HTTPS-Merkmale prüft und Allow-, Block-, Count- oder Ratenregeln anwendet. Eine WAF-Regel ersetzt keinen DDoS-Schutz auf Netzwerk- und Transportebene. Wenn nach einer kostenpflichtigen Funktion von Shield Advanced oder dem Response Team gefragt wird, prüfen Sie Vertrag und Ressourcenberechtigung statt es in Standard vorauszusetzen. Belege sind die geschützte Ressource, der Schutzumfang und das Ereignisprotokoll, nicht ein absichtlicher Lasttest auf die Produktion.

Die Warnung über abgeflossene Zugangsdaten am Mittwoch ist ein Erkennungs- und Reaktions-Ticket. Amazon GuardDuty analysiert Sicherheitssignale und erzeugt Befunde über verdächtige Aktivitäten; es patcht keine Anwendung und beweist nicht automatisch, welcher Mitarbeitende den Schlüssel besaß. Sichern Sie Befund-ID, Konto, Region, betroffenen Principal oder Ressource, ersten Zeitstempel und Schweregrad und folgen Sie dem freigegebenen Prozess zur Eindämmung. Kopieren Sie keine Zugangsdaten in das Ticket und stellen Sie die verdächtige Aktivität nicht nach. Lautet die Frage stattdessen, ob ein Paket eine bekannte Schwachstelle hat, ist Amazon Inspector der passende Scanner.

Die Meldung über die veraltete Bibliothek am Donnerstag gehört ebenfalls zu Inspector. Inspector erkennt unterstützte EC2-Instanzen, ECR-Container-Images und Lambda-Funktionen fortlaufend und meldet Schwachstellen oder ungewollte Netzwerkerreichbarkeit. Das Team muss prüfen, ob die Ressource im Geltungsbereich liegt, das installierte Paket und den Verantwortlichen benennen und den Befund nach einem freigegebenen Patch erneut prüfen. Inspector ist kein Log-basierter Bedrohungsdetektor, und „kein Befund“ beweist nicht, dass jedes Paket oder jede Abhängigkeit geprüft wurde.

Die Datenschutzfrage zu Kundenkennungen in S3 gehört zu Amazon Macie. Macie hilft, sensible Daten in S3 zu erkennen und bewertet Sicherheit und Zugriffskonfiguration der Buckets. Ein Befund erfordert die Prüfung durch den Datenverantwortlichen anhand des erwarteten Zwecks und Zugriffspfads. Eine Klassifizierung sensibler Daten ist weder ein Schwachstellenscan noch eine Sperrregel. Kopieren Sie keine echten Kundendaten in eine Übung; verwenden Sie einen fiktiven Befund mit Bucket-Name, Region, Entdeckungszeit und Verantwortlichem.

AWS Security Hub und AWS Security Hub CSPM erfüllen in der aktuellen AWS-Dokumentation verwandte, aber getrennte Aufgaben. Security Hub bietet eine einheitliche Erfahrung zum Priorisieren und Bearbeiten von Befunden, während Security Hub CSPM die Sicherheitslage gegen Standards und Best Practices bewertet. Befunde von GuardDuty und Inspector können in Security Hub zusammenfließen. Die Grundlagenprüfung nutzt oft den vertrauten Begriff AWS Security Hub für zentrale Befunde, aber ein Betriebsticket sollte den genauen Dienst oder das Feature nennen, das den Befund erzeugt hat. Verwechseln Sie die zentrale Übersicht nicht mit dem Werkzeug, das die Bedrohung erkannt, die Software gescannt oder die Konfiguration geprüft hat.

Ein kurzer Triage-Eintrag hält fest: was geschah, welcher Dienst den ersten Beleg liefert, was er belegen kann und was nicht. Bei DDoS-Symptomen dokumentieren Sie Ressource und Verfügbarkeit vor der Wahl von Shield oder WAF. Bei IAM-Anomalien sichern Sie GuardDuty-Kontext und CloudTrail-Aktivität. Bei CVEs prüfen Sie den Inspector-Ressourcen- und Paketnachweis. Bei sensiblen S3-Daten leiten Sie den Macie-Befund an den Datenverantwortlichen. Security Hub hilft bei der Priorisierung; Trusted Advisor liefert Kontoempfehlungen und AWS Marketplace listet Partnerprodukte. Keines davon ersetzt die Untersuchung des Primärbefunds.

Halten Sie diese Lektion defensiv und auf die Dienstauswahl ausgerichtet. Die richtige Reaktion auf eine Warnung besteht darin, autorisierte Belege zu sichern, dem Notfallplan zu folgen und den Dienstverantwortlichen um Freigabe zur Eindämmung zu bitten. Ein Schulungsbeispiel enthält keinen Angriffsverkehr, keinen Exploit-Code und keine Anleitungen zum Testen echter Endpunkte. Ein benannter Befund, ein harmloser Log-Auszug und ein Vorher-Nachher-Status reichen aus, um Dienstauswahl und Zuständigkeit sicher zu erlernen.
