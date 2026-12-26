---
id: cissp-l-3.6b
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-3.6
lang: de
title: Public Key Infrastructure, Zertifikate und Schlüsselmanagement
summary: Wie Zertifikate Identitäten an Schlüssel binden, wie Zertifizierungsstellen und Vertrauensketten funktionieren und wie Schlüssel über
  ihren gesamten Lebenszyklus verwaltet werden.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/57/pt1/r5/final
  title: SP 800-57 Part 1 Rev. 5, Key Management (NIST)
  checked: 2026-11-23
  expect:
  - key management
- url: https://datatracker.ietf.org/doc/html/rfc5280
  title: RFC 5280 X.509 Certificate and CRL Profile (IETF)
  checked: 2026-11-23
  expect:
  - certificate
  - revocation
- url: https://csrc.nist.gov/glossary/term/public_key_infrastructure
  title: Public key infrastructure (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - public key infrastructure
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
Die Checkout-Seite eines Online-Händlers zeigt an einem Montagmorgen Zertifikatswarnungen, weil ein Wildcard-Zertifikat am Wochenende abgelaufen ist. Niemand war für die Verlängerung verantwortlich, das Zertifikat war manuell auf zwölf Load Balancern installiert worden, und der private Schlüssel liegt in einem freigegebenen Ordner, den acht Techniker lesen können. Eine Woche zuvor fragte ein Partner, wie das Unternehmen ein Zertifikat widerrufen würde, falls dessen privater Schlüssel abfließt, und niemand konnte antworten. Der Sicherheitsarchitekt wird beauftragt, eine Zertifikats- und Schlüsselmanagementpraxis aufzubauen, die Ausfälle verhindert, Risiken begrenzt und Personalwechsel übersteht.
:::

## Was Sie wissen müssen

### Was ein Zertifikat leistet

Public-Key-Kryptografie benötigt eine Möglichkeit zu erkennen, dass ein öffentlicher Schlüssel wirklich zu der erwarteten Partei gehört. Ein **digitales Zertifikat** bindet eine Identität (einen Namen, eine Domain, ein Gerät oder eine Organisation) an einen öffentlichen Schlüssel und wird von einer **Zertifizierungsstelle (CA)** signiert. Das übliche Format ist X.509, für das Internet in RFC 5280 profiliert. Ein Zertifikat enthält das Subjekt, den öffentlichen Schlüssel, den Aussteller, Gültigkeitsdaten, die Schlüsselverwendung, Erweiterungen wie Subject Alternative Names sowie die Signatur der CA.

### Komponenten einer Public Key Infrastructure

| Komponente | Rolle |
|---|---|
| Certificate Authority (CA) | Stellt Zertifikate aus und signiert sie |
| Root CA | Spitze des Vertrauensbaums, selbstsigniert, offline gehalten und stark geschützt |
| Intermediate (Issuing) CA | Signiert Endentitäts-Zertifikate im Namen der Root, damit die Root offline bleibt |
| Registration Authority (RA) | Prüft die Identität, bevor die CA ausstellt |
| Certificate Repository | Veröffentlicht Zertifikate und Widerrufsdaten |
| Certificate Revocation List (CRL) | Signierte Liste widerrufener Zertifikate |
| Online Certificate Status Protocol (OCSP) | Echtzeitabfrage zum Status eines Zertifikats |
| End Entity | Server, Benutzer, Gerät oder Dienst, der ein Zertifikat besitzt |
| Relying Party | Die Partei, die ein Zertifikat prüft, bevor sie ihm vertraut |

Ein Client bildet eine **Vertrauenskette** vom Endzertifikat über Zwischenzertifikate bis zu einer Root, der er bereits vertraut. Er prüft Signaturen, Gültigkeitsdaten, den Namen, die Schlüsselverwendung und den Widerrufsstatus.

### Öffentliche und private CAs

Öffentliche CAs werden von Browsern als vertrauenswürdig eingestuft und stellen Webzertifikate nach Validierung der Domainkontrolle (und bei manchen Typen auch der Organisationsidentität) aus. Private (Unternehmens-)CAs stellen Zertifikate für die interne Nutzung aus: Geräte, Benutzer, VPN, Code-Signierung, interne Dienste. Der Betrieb einer privaten CA bedeutet, dass Sie sie als kritische Infrastruktur schützen, Widerrufsinformationen veröffentlichen und Richtlinien pflegen müssen.

### Zertifikatstypen und Verwendungszwecke

| Typ | Verwendung |
|---|---|
| TLS-Serverzertifikat | Authentifizierung einer Website oder eines Dienstes; kann ein Wildcard sein oder mehrere Namen abdecken |
| Client-Zertifikat | Authentifizierung eines Benutzers oder Geräts, etwa bei Mutual TLS oder VPN |
| Code-Signing-Zertifikat | Nachweis der Herkunft und Integrität von Software |
| E-Mail-Zertifikat (S/MIME) | Signieren und Verschlüsseln von E-Mails |
| Gerätezertifikat | Identifizierung von IoT- oder verwalteten Geräten |

### Widerruf und Gültigkeit

Zertifikate haben begrenzte Laufzeiten, um den Schaden eines Schlüssellecks einzugrenzen. Wird ein privater Schlüssel kompromittiert oder ändert sich eine Identität, widerruft die CA das Zertifikat. Clients erfahren über CRLs oder OCSP vom Widerruf. OCSP Stapling ermöglicht es dem Server, beim Handshake einen aktuellen signierten Status mitzuliefern. Branchenregeln haben die Laufzeiten öffentlicher TLS-Zertifikate verkürzt, sodass Automatisierung (etwa das ACME-Protokoll) heute Standard ist.

### Vertrauensmodelle

- **Hierarchisch** (CA-Baum): der Standard im Internet.
- **Web of Trust**: Benutzer signieren sich gegenseitig ihre Schlüssel, wie bei PGP.
- **Bridge und Cross-Zertifizierung**: verknüpfen getrennte Hierarchien.
- **Certificate Pinning**: eine Anwendung akzeptiert nur erwartete Schlüssel. Leistungsfähig, aber riskant bei schlechter Verwaltung.

### Lebenszyklus des Schlüsselmanagements

NIST SP 800-57 beschreibt die Phasen des Schlüssellebenszyklus und die Faktoren, die Schlüssellaufzeiten bestimmen.

1. **Erzeugung**: zugelassene Zufallsgeneratoren in einer geschützten Umgebung nutzen.
2. **Verteilung und Etablierung**: sichere Kanäle, Key Wrapping, Schlüsselaustausch.
3. **Speicherung**: HSMs, Schlüsselverwaltungsdienste, strenge Zugriffskontrollen, getrennt von den geschützten Daten.
4. **Verwendung**: ein Schlüssel für einen Zweck, mit beschränktem Zugriff.
5. **Rotation und Rekeying**: Schlüssel nach Zeitplan oder nach Vorfällen wechseln und bei Bedarf neu verschlüsseln oder neu verpacken.
6. **Backup und Escrow**: geschützte Kopien für die Wiederherstellung aufbewahren. Key Escrow hinterlegt Kopien bei einer vertrauenswürdigen Stelle unter definierten Freigaberegeln.
7. **Widerruf und Aussetzung**.
8. **Archivierung**: Schlüssel aufbewahren, die zum Entschlüsseln aufbewahrter Daten benötigt werden.
9. **Vernichtung**: alle Kopien entfernen, wenn sie nicht mehr benötigt werden, und dies protokollieren.

Zu den Kontrollen zählen **Split Knowledge** (niemand kennt den gesamten Schlüssel), **Dual Control** (zwei Personen müssen zusammenwirken), Funktionstrennung zwischen Schlüsselverwaltern und Datenadministratoren sowie Audit-Protokollierung jeder Schlüsseloperation. Eine **Schlüsselhierarchie** nutzt einen Hauptschlüssel zum Schutz von Datenverschlüsselungsschlüsseln, sodass beim Rotieren des Hauptschlüssels nicht alle Daten neu verschlüsselt werden müssen.

### Kryptoperiode

Eine Kryptoperiode ist der Zeitraum, in dem ein Schlüssel zur Nutzung autorisiert ist. Kürzere Zeiträume begrenzen das Risiko und die Datenmenge unter einem Schlüssel. Einflussfaktoren sind Algorithmusstärke, Datensensitivität, Nutzungsvolumen und Einfachheit der Rotation.

### Schlüsselmanagement in der Cloud

Cloud-Schlüsselverwaltungsdienste und kundenverwaltete Schlüssel erlauben es Kunden, die Rotation zu steuern und dem Anbieter den Zugriff zu entziehen. Modelle wie Bring-your-own-key und Hold-your-own-key erhöhen die Kontrolle, steigern aber auch den Betriebsaufwand.

## So funktioniert es in der Praxis

### Den nächsten Ablaufausfall verhindern

1. **Inventarisieren** Sie jedes Zertifikat: Eigentümer, Namen, Aussteller, Ablaufdatum, Speicherort, Schlüsselspeicherung. Nutzen Sie Netzwerkerkennung und CA-Protokolle.
2. **Automatisieren** Sie Ausstellung und Verlängerung mit ACME oder der CA-API und verteilen Sie über die API des Load Balancers.
3. **Alarmieren** Sie bei 30, 14 und 7 Tagen mit einem benannten Hauptverantwortlichen und einer Vertretung.
4. **Verkürzen Sie Laufzeiten**, da Automatisierung häufige Verlängerungen günstig macht.
5. **Schützen Sie Schlüssel**: erzeugen Sie sie auf dem Gerät oder in einem HSM, versenden Sie sie niemals per E-Mail und speichern Sie sie nicht in freigegebenen Ordnern.

Ein Inventareintrag:

```
Zertifikat:        *.shop.example.com
Aussteller:        Public CA, Intermediate "Issuing CA 2"
Gültig:            2026-09-01 bis 2026-12-01
Eigentümer:        Platform team (primär), Web team (sekundär)
Schlüsselspeicher: Cloud-Schlüsseldienst, nicht exportierbar
Verteilt auf:      lb-eu-1 bis lb-eu-12 über Automatisierungsjob "cert-sync"
Verlängerung:      Automatisch an Tag 60; Alarm, falls bis Tag 75 nicht verlängert
```

### Planung für eine Schlüsselkompromittierung

Erstellen Sie ein Runbook: Zertifikat bei der CA widerrufen, neues Schlüsselpaar und Zertifikat ausstellen, ausrollen, prüfen ob der OCSP-Status widerrufen anzeigt, Protokolle nach der Nutzung des alten Schlüssels durchsuchen, Partner benachrichtigen und den Vorfall dokumentieren. Üben Sie dies einmal im Jahr.

### Eine private CA sicher aufbauen

```
Root CA:          offline, in einem Tresor; HSM; Zwei-Personen-Zugriff; wird nur
                  alle paar Jahre zum Signieren von Intermediates genutzt
Issuing CAs:      online, in einem HSM, stellen kurzlebige Zertifikate aus
Richtlinie:       dokumentierte Certificate Policy und Practice Statement
Widerruf:         CRL alle 24 h veröffentlicht; OCSP-Responder hochverfügbar
Audit:            alle Signaturereignisse protokolliert und überprüft
```

Bleibt die Root offline, lässt sich die Kompromittierung einer Issuing CA durch deren Widerruf beheben, ohne das Vertrauen überall neu aufbauen zu müssen.

:::predict Nachweis: Ein abgelaufenes Platzhalterzertifikat betrifft zwölf Load Balancer, und acht Ingenieurinnen und Ingenieure können den privaten Schlüssel lesen. Was sollte die verantwortliche Person vorrangig angehen?
Ersetzen Sie vorrangig das abgelaufene Zertifikat und beschränken Sie den Zugriff auf dessen privaten Schlüssel. Benennen Sie eine für den Dienst verantwortliche Person, erfassen Sie alle zwölf Load Balancer, spielen Sie die erneuerte Zertifikatskette ein und prüfen Sie sie. Entziehen Sie anschließend den weitreichenden Lesezugriff der Ingenieurinnen und Ingenieure über einen geschützten Schlüsselspeicher oder eine Dienstidentität. Behalten Sie Prüfungen an Endpunkten und Clients bei, damit die verantwortliche Person bestätigen kann, dass alte Anmeldedaten nicht mehr akzeptiert werden.
:::

:::warning Häufige Fehler
- **Kein Verantwortlicher für die Verlängerung.** Ausfälle durch abgelaufene Zertifikate sind Managementfehler.
- **Private Schlüssel an freigegebenen Orten.** Schlüssel dürfen für Personen, die sie nicht benötigen, nicht lesbar sein.
- **Widerrufsprüfung ignorieren.** Prüfen Clients den Status nicht, schützt ein Widerruf nichts.
- **Lange Laufzeiten ohne Rotation.** Ein Leck bleibt über Jahre hinweg nutzbar.
- **Betrieb einer ungeschützten privaten CA.** Deren Kompromittierung ermöglicht es Angreifern, vertrauenswürdige Zertifikate auszustellen.
- **Archivschlüssel vergessen.** Langfristig aufbewahrte Daten benötigen möglicherweise alte Schlüssel zum Entschlüsseln.
:::

:::exam-lens Prüfungsschwerpunkt
- Beschreiben Sie eine PKI: Root- und Intermediate-CAs, RA, CRL, OCSP, Vertrauenskette.
- Wissen Sie, was ein Zertifikat enthält und wie ein Client es validiert.
- Verfolgen Sie den Schlüssellebenszyklus und wenden Sie Split Knowledge, Dual Control sowie Funktionstrennung an.
- Halten Sie Root-CAs offline und stellen Sie über Intermediates aus.
- Planen Sie Widerruf und Rotation und erklären Sie die Rolle der Automatisierung.
:::

## Zusammenfassung

- Zertifikate binden Identitäten über eine CA-Signatur an öffentliche Schlüssel.
- Vertrauen fließt von der Root über Intermediate zum Endzertifikat und wird mit Gültigkeit und Widerrufsdaten geprüft.
- Offline-Roots, HSMs und strenge Verfahren schützen die CA.
- Schlüsselmanagement umfasst Erzeugung, Speicherung, Nutzung, Rotation, Archivierung und Vernichtung.
- Split Knowledge, Dual Control und Protokollierung verringern das Risiko durch einzelne Personen.
- Automatisierung und Inventarisierung verhindern Ablaufausfälle und beschleunigen die Reaktion auf Vorfälle.
