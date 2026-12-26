---
id: ccsp-l-5.1
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-5.1
lang: de
title: Physische und logische Cloud-Infrastruktur aufbauen
summary: 'Wie Sie Cloud-Infrastruktur sicher aufbauen: hardwarespezifische Sicherheit wie TPMs und HSMs, Installation und Konfiguration von Verwaltungswerkzeugen,
  Härtung virtueller Hardware und des Gastbetriebssystems sowie sichere Netzwerk- und Speicherkonfiguration von Anfang an.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/125/final
  title: NIST SP 800-125, Guide to Security for Full Virtualization Technologies
  checked: 2026-11-24
  expect:
  - virtualization
- url: https://csrc.nist.gov/pubs/fips/140-3/final
  title: FIPS 140-3
  checked: 2026-11-24
  expect:
  - cryptographic module
- url: https://www.cisecurity.org/controls
  title: CIS Critical Security Controls
  checked: 2026-11-24
  expect:
  - cis controls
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
Eine nationale Bank baut eine Private Cloud für das Kernbankgeschäft auf und bringt zugleich neue Workloads in eine Public Cloud. Das Infrastrukturteam muss Server einbauen, die Virtualisierungsplattform installieren, Verwaltungswerkzeuge einrichten und erste VM-Images erstellen, während das Public-Cloud-Team Landing Zones aufbaut. Der CISO möchte Sicherheit vom ersten Server und ersten Konto an eingebaut sehen, nicht erst nach dem Produktivstart. Der Cloud-Sicherheitsarchitekt verfasst die Aufbaustandards.
:::

## Was Sie wissen müssen

### Hardwarespezifische Sicherheit

- **Trusted Platform Module (TPM)**: ein Hardware-Chip, der Schlüssel speichert und den Startvorgang misst, um **Secure Boot** und **Measured Boot** zu unterstützen, sodass manipulierte Firmware oder Bootloader erkannt werden. Virtuelle TPMs (vTPM) bieten dasselbe für VMs.
- **Hardware-Sicherheitsmodule (HSMs)**: manipulationssichere Geräte zur Schlüsselerzeugung und -speicherung, validiert nach FIPS 140; eingesetzt für Root-Schlüssel, Signierung und Zahlungskryptographie.
- **Firmware und BIOS/UEFI**: aktuell halten, mit Passwörtern schützen, Secure Boot aktivieren, ungenutzte Schnittstellen deaktivieren.
- **Hardware-Lieferkette**: über vertrauenswürdige Kanäle beschaffen, Integrität bei Lieferung prüfen.

### Verwaltungswerkzeuge installieren und konfigurieren

Verwaltungswerkzeuge (Hypervisor-Manager, Orchestrierungsplattformen, Konfigurationsmanagement, Monitoring) sind hochwertige Angriffsziele:

- Aus verifizierten Quellen installieren; Signaturen prüfen.
- Verwaltungsschnittstellen in isolierte Verwaltungsnetze legen.
- Mit zentraler Identität, MFA und rollenbasiertem Zugriff integrieren; Standardkonten entfernen.
- Alle Verwaltungsaktionen in einen zentralen, geschützten Speicher protokollieren.
- Verwaltungswerkzeuge vorrangig patchen.

### Sicherheit virtueller Hardware und des Gastbetriebssystems

- **Virtuelle Hardware**: Geben Sie VMs nur die virtuellen Geräte, die sie benötigen (keine unnötigen USB-, seriellen oder CD-Geräte), aktivieren Sie vTPM und Secure Boot und begrenzen Sie Ressourcen-Sharing-Funktionen, die Side-Channel-Risiken erhöhen, wo erforderlich.
- **Härtung des Gastbetriebssystems**: Starten Sie mit gehärteten Basis-Images (zum Beispiel ausgerichtet an CIS Benchmarks), entfernen Sie ungenutzte Pakete und Dienste, konfigurieren Sie Host-Firewalls, aktivieren Sie Protokollierung und Endpunktschutz, spielen Sie Patches ein und nutzen Sie Konfigurationsmanagement für Konsistenz.
- **Golden Images**: Erstellen Sie Images über eine automatisierte Pipeline, scannen Sie sie, signieren Sie sie und bauen Sie sie regelmäßig neu, damit neue VMs gepatcht starten.

### Sicheres Netzwerk und sicherer Speicher von Anfang an

- **Netzwerk**: Trennen Sie Verwaltungs-, Speicher-, Mandanten- und öffentliche Netze; Default-Deny-Firewallregeln; verschlüsselte Verbindungen; abgesicherte DNS- und Zeitdienste.
- **Speicher**: Verschlüsselung im Ruhezustand mit verwalteten Schlüsseln; getrennter Speicher für Backups mit Unveränderlichkeit; Zugriff beschränkt auf die Systeme, die ihn benötigen.

### Public-Cloud-Landing-Zones

In Public Clouds bedeutet „Infrastruktur aufbauen“ das Anlegen von Konten und Subscriptions mit Leitplanken: Organisationsstruktur, zentrale Identität, Protokollierung in ein separates Konto, Netzwerk-Baselines, Policy-as-Code (zulässige Regionen, vorgeschriebene Verschlüsselung, blockierter öffentlicher Zugriff) und standardmäßig aktivierte Sicherheitswerkzeuge. Eine **Landing Zone** liefert diese automatisch für jedes neue Konto.

### Härtungsstandards und Baselines

Härtung ist mit veröffentlichten Baselines einfacher und konsistenter. **CIS Benchmarks** liefern Konfigurationsempfehlungen für Betriebssysteme, Hypervisoren, Container und Cloud-Konten; **CIS Controls** priorisieren Schutzmaßnahmen in der Organisation; Sicherheitsleitfäden der Hersteller decken konkrete Produkte ab. Übernehmen Sie eine Baseline, dokumentieren Sie Abweichungen mit Begründung und messen Sie die Konformität automatisch per Konfigurationsscanning. Aktualisieren Sie Baselines bei neuen Versionen und bauen Sie Images gegen die neue Baseline neu, statt alte Images von Hand zu patchen.

### Trennung zwischen Aufbau und Betrieb

Nutzen Sie getrennte Identitäten und Pipelines für den Aufbau der Infrastruktur (Erstellen von Images, Vorlagen und Landing Zones) und für deren Betrieb (Bereitstellen von Anwendungen, tägliche Änderungen). Dies begrenzt den Schaden bei einer Kompromittierung eines Betriebskontos und macht Änderungen am Fundament sichtbar und überprüfbar. Speichern Sie Infrastrukturdefinitionen in der Versionskontrolle mit Prüfpflicht für Änderungen an Leitplanken und Netzwerkgrundlagen.

## So funktioniert es in der Praxis

Die Aufbaustandards des Architekten:

1. **Server**: über freigegebene Lieferanten beschafft; bei Lieferung Firmware aktualisiert, UEFI Secure Boot aktiviert, TPM aktiviert, BMC (Out-of-Band-Management) in einem isolierten Netz mit eindeutigen Zugangsdaten.
2. **Virtualisierungsplattform**: von signierten Medien installiert; Verwaltungsserver in einem dedizierten Verwaltungsnetz, nur über einen PAM-Jump-Host erreichbar; Integration in das Verzeichnis der Bank mit MFA; Standardkonten deaktiviert; Protokolle an das SIEM.
3. **HSMs**: zwei FIPS-140-3-Level-3-HSMs im Cluster für Kernbankenschlüssel, administriert im Vier-Augen-Prinzip.
4. **Golden Images**: wöchentlich durch eine Pipeline aus CIS-ausgerichteten Baselines gebaut, gescannt, signiert; VMs dürfen nur aus signierten Images erstellt werden; Konfigurationsmanagement erzwingt Einstellungen.
5. **Public Cloud**: Landing Zone mit verbindlichen Leitplanken für jedes neue Konto:

```
Leitplanken für jedes neue Konto:
- Nur SSO; keine lokalen IAM-Benutzer; MFA erzwungen
- Audit-Protokolle in zentrales Log-Konto gestreamt (einmal schreibbar)
- Standard-VPC entfernt; Basisnetzwerk mit privaten Subnetzen
- Richtlinie: öffentlichen Speicher verbieten, Verschlüsselung mit freigegebenen Schlüsseln verlangen, zulässige Regionen = 2
- Sicherheitsdienste aktiviert: Posture Management, Bedrohungserkennung, Schwachstellenscanning
```

### Überprüfung vor dem Produktivbetrieb

Prüfen Sie den Aufbau vor dem Produktivgang: Scannen Sie auf fehlende Patches und Fehlkonfigurationen, bestätigen Sie Secure Boot und TPM-Attestierung, testen Sie, dass Verwaltungsschnittstellen aus Mandantennetzen nicht erreichbar sind, und prüfen Sie, ob Protokolle zentral ankommen. Dokumentieren Sie die Ergebnisse als Teil der Änderungsfreigabe.

### Dokumentation

Halten Sie die Aufbaudokumentation aktuell: Hardware-Inventar mit Firmware-Versionen, Netzpläne, Image-Versionen und Baselines. Dies beschleunigt Vorfallsreaktion und Audits.

:::predict Ein neues Konto verfügt über SSO- und Verschlüsselungsrichtlinien, doch seine Auditprotokolle bleiben im selben Konto gespeichert und Verwaltungsschnittstellen sind aus Mandantennetzen erreichbar. Kann die Landing Zone die Bauprüfung bestehen?
Nein. Die Leitplanken decken sinnvolle Kontrollen ab, doch die Nachweise zeigen zwei grundlegende Lücken. Protokolle neben den Workloads können von denselben Kontoadministratoren geändert oder gelöscht werden. Die Erreichbarkeit aus Mandantennetzen setzt die Verwaltungsebene Systemen aus, die keine Infrastruktur verwalten sollten. Leiten Sie Auditereignisse an ein separat kontrolliertes zentrales Konto weiter und prüfen Sie Eingang und Aufbewahrung. Beschränken Sie Verwaltungsschnittstellen auf das isolierte Verwaltungsnetz und testen Sie vor dem Produktivbetrieb ihre Erreichbarkeit aus Mandantennetzen. Dokumentieren Sie außerdem die Prüfergebnisse, die Version der Ausgangskonfiguration und alle genehmigten Abweichungen. Eine Checkliste ist allein kein Nachweis: Für jede Kontrolle braucht es eine beobachtbare Konfiguration oder ein Testergebnis. Nehmen Sie das Konto erst dann in den Produktivbetrieb, wenn die Lücken behoben sind oder eine befugte Risikoentscheidung eine begründete Ausnahme dokumentiert.
:::

:::warning Häufige Fehler
- **Standardzugangsdaten auf Verwaltungsschnittstellen.** Angreifer finden sie. Ändern oder deaktivieren Sie alle Standardkonten.
- **Verwaltungsnetze aus Mandantennetzen erreichbar.** Kompromittierungen greifen auf die Steuerungsebene über. Isolieren Sie sie.
- **Unsignierte oder veraltete Images.** VMs starten verwundbar. Bauen, scannen, signieren und erneuern Sie regelmäßig.
- **Secure Boot und TPM deaktiviert.** Manipulationen auf Boot-Ebene bleiben unentdeckt. Aktivieren Sie beide.
- **Konten ohne Leitplanken angelegt.** Unsichere Konfigurationen entstehen schnell. Nutzen Sie Landing Zones.
- **Keine Prüfung vor dem Produktivstart.** Lücken bleiben verborgen. Prüfen und dokumentieren Sie.

- **Dieselben Konten bauen und betreiben Infrastruktur.** Ein kompromittiertes Betriebskonto kann Leitplanken ändern. Trennen Sie Aufbau- und Betriebsidentitäten sowie Pipelines.
- **Baselines nie aktualisiert.** Neue Versionen bringen neue Einstellungen. Überprüfen Sie Baselines mit jedem größeren Release.
- **Hardware ohne Prüfung angenommen.** Manipulierte oder gefälschte Geräte gelangen ins Rechenzentrum. Prüfen Sie bei Lieferung.
:::

:::exam-lens Prüfungsschwerpunkt
- Nutzen Sie Hardware-Sicherheitsfunktionen: TPM, Secure und Measured Boot, HSMs, Firmware-Sicherheit.
- Installieren und konfigurieren Sie Verwaltungswerkzeuge sicher.
- Härten Sie virtuelle Hardware und Gastbetriebssysteme mit Baselines und Golden Images.
- Bauen Sie sichere Netzwerke, Speicher und Public-Cloud-Landing-Zones von Beginn an auf.
:::

## Zusammenfassung

- Sicherheit beginnt bei der Hardware mit TPMs, Secure Boot und HSMs.
- Verwaltungswerkzeuge benötigen Isolation, starke Identität und Protokollierung.
- Gehärtete, signierte Golden Images geben jeder VM einen sicheren Start.
- Netze und Speicher werden vom ersten Tag an segmentiert und verschlüsselt.
- Landing Zones wenden Leitplanken automatisch auf jedes neue Cloud-Konto an.
- Übernehmen Sie veröffentlichte Baselines wie CIS Benchmarks, messen Sie Konformität automatisch und trennen Sie Aufbau- und Betriebsidentitäten.
- Prüfen Sie jeden Aufbau vor dem Produktivstart und halten Sie die Aufbaudokumentation für Audits und Vorfallsreaktion aktuell.
