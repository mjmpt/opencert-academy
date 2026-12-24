---
id: clf-l-1.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.3]
lang: de
title: "Eine Migration planen: das AWS CAF und die Migrationsstrategien"
summary: "Die Vorteile eines Wechsels zu AWS, die sechs Perspektiven des AWS CAF, die sieben gängigen Migrationsstrategien und die Dienste, die Server, Datenbanken und große Datenmengen verschieben."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/overview-aws-cloud-adoption-framework/welcome.html
    title: "An Overview of the AWS Cloud Adoption Framework (AWS whitepaper)"
    checked: 2026-11-24
    expect: ["AWS Cloud Adoption Framework (AWS CAF)"]
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/large-migration-guide/migration-strategies.html
    title: "Migration strategies (AWS Prescriptive Guidance)"
    checked: 2026-11-24
    expect: ["Rehost", "Replatform", "Refactor", "Retire", "Retain", "Relocate", "Repurchase"]
  - url: https://docs.aws.amazon.com/mgn/latest/ug/what-is-application-migration-service.html
    title: "What is AWS Transform MGN? (AWS documentation)"
    checked: 2026-12-24
    expect: ["continuous block-level replication"]
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/transitioning-from-vmware-to-the-aws-cloud/introduction.html
    title: "Transitioning from VMware to the AWS Cloud (AWS Prescriptive Guidance)"
    checked: 2026-12-24
    expect: ["no longer resold by AWS", "available through Broadcom"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 18-Monats-Plan für den Rechenzentrumsauszug
Eine Klinikgruppe muss ein veraltetes Rechenzentrum mit 220 Servern räumen, bevor der Mietvertrag in 18 Monaten ausläuft. Der Bestand mischt 60 VMware-VMs, 92 eigene Linux-Java-Anwendungen, 24 selbst betriebene PostgreSQL-Server, ältere E-Mail- und HR-Pakete, 6 Laborsysteme mit direkter Kabelverbindung zu Klinikgeräten sowie 18 vergessene Server ohne Anmeldung in zwei Jahren. Ein reibungsloser Auszug erfordert organisatorische Ausrichtung über das **AWS Cloud Adoption Framework (AWS CAF)**, die Einordnung jeder Anwendung in die **7 Rs** und die passenden AWS-Migrationsdienste.
:::

## Die sechs Perspektiven des AWS Cloud Adoption Framework (AWS CAF)

Technische Migrationspläne geraten häufig bei Budget, Schulung oder Risikofreigabe ins Stocken. Das **AWS CAF** strukturiert die Cloud-Transformation in **sechs Perspektiven** (drei **geschäftliche** und drei **technische** Perspektiven) über vier Phasen (**Envision, Align, Launch, Scale**):

| Gruppe | CAF-Perspektive | Typische Beteiligte | Hauptfokus |
|---|---|---|---|
| **Business** | **Business** | CEO, CFO, Product Owner | Sicherstellen, dass Cloud-Investitionen Geschäftsergebnisse fördern (Umsatz, Risikominderung, ESG, Effizienz) |
| **Business** | **People** | HR, Teamleitungen, Belegschaft | Technik und Geschäft verbinden durch **Schulung**, Qualifizierung, neue Rollen, Kultur und Change Management |
| **Business** | **Governance** | CIO, Programmleitungen, Risikoverantwortliche | Cloud Financial Management, Portfolio-Priorisierung, Nutzenverfolgung, Risiko- und Compliance-Kontrollen |
| **Technical** | **Platform** | Architekten, Plattform-Ingenieure | Multi-Account-Landing-Zone, Netzwerk, wiederverwendbare Muster, CI/CD-Pipelines |
| **Technical** | **Security** | CISO, Sicherheitsingenieure | Identitäten, Erkennung, Infrastruktur- und Datenschutz, Incident Response |
| **Technical** | **Operations** | Ops- und SRE-Teams | Monitoring, Observability, Incident- und Event-Management, Patching, Resilienz |

## Die sieben Migrationsstrategien (die 7 Rs)

Nach der Bestandsaufnahme ordnen Sie jede Anwendung nach Geschäftswert, Frist und Umbauaufwand einer von sieben Strategien zu:

| Strategie | Kurzname / Bedeutung | Aufwand | Beispiel aus dem Klinik-Portfolio |
|---|---|---|---|
| **Rehost** | *Lift and shift* (Server unverändert nach EC2 verschieben) | Gering / schnell | 92 eigene Linux-Java-Server rasch vor Mietvertragsende verschieben |
| **Relocate** | *Hypervisor-Level Lift and Shift* (einen VMware-Cluster ohne Änderung der VMs an ein unterstütztes Ziel verschieben) | Geringe Anwendungsänderung | Prüfen, ob die 60 kleinen VMware-VMs unverändert umziehen können, sobald das Ziel bestätigt ist |
| **Replatform** | *Lift, tinker, and shift* (verwaltete Dienste nutzen, ohne den Anwendungskern umzuschreiben) | Mittel | 24 selbst betriebene PostgreSQL-Datenbanken zu **Amazon RDS** verschieben |
| **Refactor** | *Re-architect* (Cloud-nativ mit Serverless/Containern für Agilität und Skalierung neu entwerfen) | Hoch | Zentrale Terminbuchungs-API in Phase 2 modernisieren |
| **Repurchase** | *Drop and shop* (Eigen- oder Altsoftware durch ein SaaS-Produkt ersetzen) | Mittel | Ältere E-Mail- und HR-Pakete durch SaaS ersetzen |
| **Retain** | *Revisit* (vorerst lokal behalten wegen Hardwarebindung oder Compliance) | Derzeit kein Umzug | 6 Laborsysteme mit physischer Anbindung an lokale Klinikgeräte |
| **Retire** | Ungenutzte Systeme nach Freigabe der Verantwortlichen abschalten | Keine Migration | Abhängigkeiten und Aufbewahrung für 18 Berichtsserver prüfen, bevor sie abgeschaltet werden |

## AWS-Migrationsdienste passend zu Workloads wählen

- **AWS Transform MGN** (früher *AWS Application Migration Service*): **kontinuierliche Block-Level-Replikation** physischer, virtueller oder Cloud-Server nach AWS für **Rehost**-Migrationen mit minimaler Ausfallzeit und schnellen Cutover-Tests.
- **AWS Database Migration Service (AWS DMS)**: migriert relationale und NoSQL-Datenbanken (homogen oder heterogen) und hält die Quelldatenbank bis zum endgültigen Cutover online.
- **AWS DataSync**: automatisierte, beschleunigte Online-Dateiübertragung zwischen lokalem NFS/SMB-Speicher und **Amazon S3**, **Amazon EFS** oder **Amazon FSx**.

```text
4-Wellen-Migrationsreihenfolge der Klinik:
- Welle 1 (Retire):                Abhängigkeiten, Aufbewahrung und Freigaben für die 18 Kandidaten prüfen, dann freigegebene Workloads abschalten
- Welle 2 (Rehost + Relocate):     AWS Transform MGN für 92 Java-Server; 60 VMware-VMs nur bei bestätigtem Relocate-Ziel
- Welle 3 (Replatform + Repurchase): AWS DMS -> Amazon RDS für 24 PostgreSQL-DBs + SaaS für E-Mail/HR
- Welle 4 (Refactor + Retain):     Buchungs-API nach Auszug modernisieren; 6 hardwaregebundene Laborsysteme behalten
```

## Einen umkehrbaren Cutover der ersten Welle mit messbaren Nachweisen planen

Die Anzahl der VMware-Systeme kennzeichnet einen Relocate-Kandidaten; das Migrationsteam muss das Ziel bestätigen, bevor es in den genehmigten Zeitplan aufgenommen wird. AWS verkauft keine neuen Abonnements oder Verlängerungen von VMware Cloud on AWS mehr über AWS selbst. Prüfen Sie bei einem bestehenden unterstützten Vertrag die Anbieterbedingungen, Zielkapazität und Konnektivität. Wenn dieser Weg nicht verfügbar ist, bewerten Sie die VMs für ein einzelnes Rehosting oder eine andere passende Strategie.

Die erste Anwendung sollte klein genug zum Lernen und wichtig genug zum Prüfen des Migrationsprozesses sein. In diesem Portfolio kann das Team einen risikoarmen internen Berichtsdienst aus den 92 Linux-Java-Servern wählen, nachdem der Verantwortliche bestätigt hat, dass er nicht zu den für Retire vorgesehenen Altsystemen gehört. AWS Transform MGN kann unterstützte Quellserver für einen Rehost-Pfad kontinuierlich replizieren. Das Team muss dennoch Netzwerk, Security Groups, Identitäten, Lizenzen, DNS und Anwendungsabhängigkeiten prüfen, bevor das Ziel als bereit gilt.

Erfassen Sie vor einem Änderungsfenster eine Baseline: übliches Anfragevolumen, Fehlerrate, Antwortzeit, eventuellen Datenbank-Lag und das letzte erfolgreiche Backup. Definieren Sie ein kurzes Validierungsskript oder eine Checkliste für Dienststatus, einen repräsentativen Lesevorgang, einen autorisierten Test-Schreibvorgang und die erwartete nachgelagerte Integration. Halten Sie den Quell-Workload während der ersten Prüfphase verfügbar, sofern Anwendungsdesign und Änderungsplan das zulassen. Der Cutover gilt erst als angenommen, wenn das Ziel dieselben Prüfungen besteht und der Verantwortliche den Geschäftsablauf bestätigt, nicht schon wenn die virtuelle Maschine hochfährt.

Beispielsweise kann das Change Board 30 Minuten stabilen Zielzustand, eine Antwortzeit im 95. Perzentil unter 500 Millisekunden, höchstens 0,5 Prozentpunkte mehr Anwendungsfehler und eine erfolgreiche Testtransaktion verlangen. Das sind szenariospezifische Akzeptanzschwellen, keine AWS-Garantien. Verfehlt das Ziel die Schwelle, stoppen Sie weiteren Produktivverkehr, sichern Logs und Replikationsstatus und lenken DNS oder Routing gemäß dem freigegebenen Plan zurück zur Quelle. Die konkrete Rollback-Methode hängt von der Anwendung ab und davon, ob das Ziel bereits Schreibvorgänge akzeptiert hat. Sobald zwei Systeme schreiben, kann eine einfache DNS-Rückkehr auseinanderlaufende Daten erzeugen. Ein Migrationsplan muss festlegen, wie Schreibvorgänge pausiert, Testdaten abgeglichen oder verworfen und die führende Kopie bestimmt werden.

Vergleichen Sie nach dem Fenster Quell- und Zielmetriken und legen Sie die Belege im Migrationsdatensatz ab. Bestätigen Sie, dass das Ziel-Backup gelaufen ist, Monitoring-Alarme den Betriebsverantwortlichen erreichen und Zugriffe nach dem Prinzip der geringsten Rechte funktionieren. Schalten Sie die Quelle nicht sofort ab, nur weil die neue Instanz gesund wirkt. Ein definierter Beobachtungszeitraum und ein erfolgreicher Restore- oder Recovery-Test bieten einen sicheren Zeitpunkt für den Rückbau. So liefert der erste Rehost Erfahrungen für die nächsten Wellen und hält den Auszugstermin im Blick.

Die CAF-Perspektiven machen den Cutover zu einer abgestimmten Änderung statt zu einer bloßen Serverkopie. Plattform-Verantwortliche belegen, dass Landing Zone, Netzwerkruten und Kontokontrollen stehen. Sicherheitsverantwortliche validieren Identitäten, Logs, Verschlüsselung und Incident Response. Betriebsteams aktualisieren Alarme und Runbooks. Business- und Governance-Verantwortliche bestätigen Serviceziel, Budget, Risikoentscheidung und Nutzenmessung. People-Verantwortliche stellen sicher, dass das künftige Betriebsteam den neuen Ablauf geübt hat. Eine Migration kann technisch gelingen, während die Organisation sie nicht tragen kann; deshalb liefert jede Perspektive Belege, bevor eine Welle als abgeschlossen gilt.

:::predict Prüfen Sie vor dem Aufdecken: Ein Migrationsleiter plant, einen Cluster mit 60 VMware-VMs ohne Änderung der Gastbetriebssysteme oder Anwendungen direkt auf **VMware Cloud on AWS** zu verschieben, und außerdem einen selbst betriebenen MySQL-Server ohne Codeänderung auf **Amazon RDS** zu verlegen. Benennen Sie beide 7-R-Strategien genau.
**1. Relocate** (einen gesamten VMware-Cluster auf Hypervisor-Ebene auf VMware Cloud on AWS verschieben). **2. Replatform** (gezielte Cloud-Optimierungen wie der Wechsel einer selbst betriebenen Datenbank zu Amazon RDS, ohne den Anwendungskern neu zu schreiben).
:::

:::warning Typische Fallen bei Migrationsstrategien
- **Rehost mit Relocate verwechseln**: **Rehost** verschiebt einzelne Server zu EC2 (oft mit AWS Transform MGN); **Relocate** verschiebt eine VMware- oder Container-Plattform auf Infrastruktur-/Hypervisor-Ebene (wie VMware Cloud on AWS).
- **Die Perspektive People vergessen**: Schulungen, neue Cloud-Rollen und organisatorisches Change Management gehören zur Perspektive **People** (Gruppe Business).
- **Retire und Retain übersehen**: Ungenutzte Server abzuschalten spart sofort Geld, und hardwaregebundene Systeme zu behalten ist eine bewusste, gültige Architekturentscheidung.
:::

:::exam-lens CLF-C02 Domain 1 (clf-1.3) Prüfpunkte
- Trennen Sie die **drei geschäftlichen CAF-Perspektiven** (**Business, People, Governance**) von den **drei technischen Perspektiven** (**Platform, Security, Operations**).
- Ordnen Sie jedes Szenario eindeutig allen **7 Rs** zu: **Rehost**, **Relocate**, **Replatform**, **Refactor**, **Repurchase**, **Retain** und **Retire**.
- Ordnen Sie Migrationswerkzeuge zu: **AWS Transform MGN** (Server über kontinuierliche Block-Level-Replikation), **AWS DMS** (Datenbanken mit minimaler Ausfallzeit) und **AWS DataSync** (Online-Dateiübertragung zu S3/EFS/FSx).
:::
