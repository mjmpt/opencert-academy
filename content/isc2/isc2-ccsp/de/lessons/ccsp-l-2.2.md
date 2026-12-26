---
id: ccsp-l-2.2
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-2.2
lang: de
title: Cloud-Datenspeicherarchitekturen und ihre Bedrohungen
summary: 'Wie Sie Cloud-Speicher sicher gestalten: Langzeit-, ephemerer, Raw-, Objekt- und Volume-Speicher, wie jeder Typ in IaaS, PaaS und SaaS
  eingesetzt wird sowie die Bedrohungen je Typ mit den passenden Kontrollen.'
origin: ai-draft
sources:
- url: https://cloudsecurityalliance.org/research/guidance
  title: CSA Security Guidance
  checked: 2026-11-24
  expect:
  - security guidance
- url: https://csrc.nist.gov/pubs/sp/800/144/final
  title: NIST SP 800-144, Guidelines on Security and Privacy in Public Cloud Computing
  checked: 2026-11-24
  expect:
  - privacy
- url: https://attack.mitre.org/matrices/enterprise/cloud/
  title: MITRE ATT&CK Cloud Matrix
  checked: 2026-11-24
  expect:
  - cloud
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
Das Sicherheitsteam eines Medienunternehmens führt einen Cloud-Posture-Scan durch und findet: zwei Object-Storage-Buckets, die von jedem im Internet gelesen werden können, unverschlüsselte Volume-Snapshots, die mit einem anderen Konto geteilt wurden, sensible Dateien auf temporären Festplatten automatisch skalierter VMs sowie ein Raw-Storage-Gerät an einem Datenbankserver ohne Zugriffsprotokollierung. Jeder Befund betrifft einen anderen Speichertyp. Die Cloud-Sicherheitsleitung muss die Speichertypen, ihre Bedrohungen und die Kontrollen erklären, die das Unternehmen standardmäßig anwenden sollte.
:::

## Was Sie wissen müssen

### Speichertypen

| Typ | Beschreibung | Typische Verwendung |
|---|---|---|
| Langzeitspeicher (Long-Term Storage) | Haltbarer, kostengünstiger Speicher für Daten, die über Jahre aufbewahrt werden | Archive, Backups, Compliance-Aufzeichnungen |
| Ephemerer Speicher | Temporärer Speicher, der verschwindet, sobald eine Instanz stoppt | Caches, Scratch-Speicher, temporäre Dateien |
| Raw Storage | Direkter Zugriff auf ein physisches oder virtuelles Blockgerät ohne Dateisystem-Abstraktion durch den Anbieter | Spezialisierte Datenbanken, manche virtuellen Appliances |
| Object Storage | Daten gespeichert als Objekte mit Metadaten, Zugriff über API (Buckets und Schlüssel) | Dateien, Medien, Data Lakes, statische Websites |
| Volume- (Block-)Speicher | Virtuelle Festplatten, die an virtuelle Maschinen angehängt werden | Betriebssystem-Laufwerke, Datenbank-Laufwerke |

In **IaaS** nutzen Kunden Volumes, Object Storage, ephemere Festplatten und mitunter Raw-Geräte direkt. In **PaaS** wird der Speicher häufig vom Dienst verwaltet (Datenbanken, Warteschlangen, Data Warehouses). In **SaaS** übernimmt der Anbieter die Speicherung; Kunden steuern Daten und Konfiguration innerhalb der Anwendung sowie Exporte.

### Bedrohungen für Speicher

| Bedrohung | Am stärksten betroffene Typen | Kontrollen |
|---|---|---|
| Fehlkonfigurierter öffentlicher Zugriff | Object Storage | Öffentlichen Zugriff per Richtlinie blockieren, Least-Privilege-Zugriff, Posture-Monitoring |
| Unbefugter Zugriff mit gestohlenen Zugangsdaten | Alle | Starke Identität, MFA, kurzlebige Zugangsdaten, Zugriffsprotokollierung |
| Datenabfluss über Snapshots oder geteilte Images | Volume-Speicher | Snapshots verschlüsseln, Freigaben beschränken, Inventarisierung und Überprüfung |
| Restdaten auf ephemeren Festplatten | Ephemer | Keine sensiblen Daten dort speichern oder verschlüsseln; auf Löschung durch den Anbieter stützen |
| Verlust oder Verfälschung | Alle | Versionierung, Backups, Replikation, Unveränderlichkeit (Immutability) |
| Ransomware und böswillige Löschung | Objekt, Volume, Backups | Unveränderlicher Speicher, Object Lock, separate Backup-Konten |
| Missbrauch durch Insider beim Anbieter | Alle | Verschlüsselung mit vom Kunden verwalteten Schlüsseln, Anbieternachweise |
| Fragen zu Rechtsordnung und Standort | Langzeit- und replizierte Daten | Standortkontrollen, Verträge |
| Fehlende Sichtbarkeit | Raw Storage, nicht verwaltete Volumes | Protokollierung, Monitoring, Inventar |

Die MITRE ATT&CK Cloud Matrix dokumentiert Angriffstechniken gegen Cloud-Speicher, wie den Zugriff auf Daten aus Cloud-Speichern, die Übertragung in ein anderes Cloud-Konto und die Datenvernichtung, was bei der Priorisierung von Kontrollen hilft.

### Standardkontrollen

Die meisten Organisationen definieren eine Speicher-Baseline: Verschlüsselung im Ruhezustand mit verwalteten oder vom Kunden verwalteten Schlüsseln, privater Zugriff als Standard, Blockierung des öffentlichen Zugriffs auf Konto- oder Organisationsebene, Versionierung und Backups für wichtige Daten, aktivierte Zugriffsprotokollierung, Lebenszyklus- und Aufbewahrungsregeln sowie Tagging mit Verantwortlichem und Klassifizierung.

### Speicher in PaaS und SaaS

Bei PaaS und SaaS wählen Kunden keine Festplatten aus, dennoch bestehen Speicherentscheidungen. Für eine verwaltete Datenbank: Verschlüsselung mit den richtigen Schlüsseln aktivieren, Netzwerkzugriff beschränken, Backups und Aufbewahrung konfigurieren und Audit-Protokolle einschalten. Für SaaS: prüfen, wo Daten gespeichert werden, ob der Kunde eigene Schlüssel einbringen kann, wie Exporte funktionieren, wie lange gelöschte Daten aufbewahrt werden und ob von Benutzern geteilte Dateien zu öffentlichen Links werden können. Viele SaaS-Datenlecks entstehen durch Freigabefunktionen und nicht durch Schwachstellen im Speicher.

### Haltbarkeit ist kein Backup

Anbieter werben mit einer sehr hohen Haltbarkeit (Durability) für Object Storage. Haltbarkeit schützt vor Hardwareausfällen, nicht jedoch vor Löschung, Überschreiben oder Ransomware durch jemanden mit gültigem Zugriff. Versionierung, Object Lock und separate Backups schützen vor diesen Ereignissen.

## So funktioniert es in der Praxis

Die Behebung und Baseline der Leitung:

1. **Öffentliche Buckets**: Einer hostete die öffentliche Website (beabsichtigt); er wird hinter ein CDN mit eingeschränktem Origin-Zugriff verlagert, und der Bucket selbst wird privat geschaltet. Der andere enthielt versehentlich interne Berichte; er wird privat geschaltet und seine Zugriffsprotokolle werden auf Downloads geprüft. Eine organisationsweite Richtlinie blockiert nun den öffentlichen Bucket-Zugriff außer in einem dedizierten, genehmigten Konto.
2. **Geteilte Snapshots**: mit vom Kunden verwalteten Schlüsseln verschlüsselt; kontoübergreifende Freigabe nur noch für das Backup-Konto erlaubt; ein wöchentlicher Job listet Snapshots auf und meldet jeden, der außerhalb genehmigter Konten geteilt wird.
3. **Ephemere Festplatten**: Die Transkodierungsanwendung wird so angepasst, dass sensible Dateien durch den Arbeitsspeicher gestreamt und nur verschlüsselte temporäre Dateien geschrieben werden; eine Designregel verbietet sensible Daten auf ephemerem Speicher ohne Verschlüsselung.
4. **Raw Storage**: Die Datenbank-Appliance erhält eine Zugriffsprotokollierung auf Betriebssystemebene, und das Team dokumentiert, warum Raw Storage erforderlich ist.
5. **Baseline** als Richtlinie festgeschrieben: Verschlüsselung verpflichtend, öffentlicher Zugriff blockiert, Protokollierung aktiv, Versionierung aktiv für als kritisch getaggte Daten, Tags für Verantwortlichen und Klassifizierung verpflichtend.

Eine Posture-Prüfregel in verständlicher Form:

```
Regel: storage-public-access
Geltungsbereich: alle Object-Storage-Buckets
Bedingung: Bucket erlaubt anonymes Lesen oder Schreiben UND Konto ist nicht "public-web-approved"
Schweregrad: kritisch
Aktion: Sicherheits-Bereitschaft alarmieren, automatische Behebung durch Entfernen des öffentlichen Zugriffs nach 1 Stunde, falls nicht bestätigt
```

Nach einem Monat zeigt der Scan null kritische Speicherbefunde.

### Speicherauswahl für sensible Daten

Fragen Sie beim Entwurf eines neuen Systems, welchen Speichertyp die Daten benötigen, und wenden Sie anschließend die strengsten Kontrollen an, die die Datenklassifizierung verlangt: streng vertrauliche Daten in Object Storage mit vom Kunden verwalteten Schlüsseln, privaten Endpunkten und Zugriffsprotokollen; niemals unverschlüsselt auf ephemerem Speicher; Backups in einem separaten Konto mit Unveränderlichkeit.

:::predict Eine Sicherheitsprüfung findet einen unverschlüsselten Snapshot, der für ein nicht genehmigtes Konto freigegeben ist. Was sollte die verantwortliche Person vor dem Entzug des Zugriffs feststellen?

Stellen Sie fest, wem der Snapshot gehört, welchem Wiederherstellungszweck er dient, wer ihn erhalten hat und ob das Konto bereits darauf zugegriffen oder ihn kopiert hat. Sichern Sie relevante Prüfprotokolle, entziehen Sie dann die nicht genehmigte Freigabe und setzen Sie Verschlüsselung sowie genehmigte Zugriffskontrollen für Sicherungen durch. Bestätigen Sie, dass die Wiederherstellung von einer freigegebenen Kopie weiterhin möglich ist, bevor Sie den ursprünglichen Snapshot löschen. Eine schnelle Berechtigungsänderung ohne diese Prüfung kann die Wiederherstellung stören. Bleibt die Freigabe bestehen, dauert die Offenlegung an. Aktualisieren Sie das Inventar und richten Sie Warnmeldungen für künftige kontenübergreifende Freigaben ein. Aussagen zur Dauerhaftigkeit ersetzen keine Sicherungskontrollen. Ein Snapshot sollte die Klassifizierung und Aufbewahrungsanforderungen der kopierten Datenträger übernehmen. Der Reaktionsbericht sollte Snapshot-Kennung, verantwortliche Person, Klassifizierung, Freigabezeitraum und Entscheidungsbefugnis festhalten. Die Sicherheitsabteilung kann dann Zugriffsereignisse mit dem genehmigten Wiederherstellungszweck vergleichen und klären, ob eine Benachrichtigung oder weitere Prüfung nötig ist. Die Speichergrundkonfiguration sollte Freigabeeinstellung und Verschlüsselungsstatus testen, denn jede einzelne Kontrolle lässt für sich eine Lücke. Prüfen Sie Ausnahmen mit Ablaufdatum und benannter freigebender Person, damit ein vorübergehender Wiederherstellungsbedarf nicht zur dauerhaften Offenlegung wird.
:::

:::warning Häufige Fehler
- **Versehentlich öffentlicher Object Storage.** Blockieren Sie öffentlichen Zugriff auf der höchsten Ebene und erlauben Sie Ausnahmen nur dort, wo sie genehmigt sind.
- **Snapshots und Images vergessen.** Sie kopieren vollständige Festplatten, oft inklusive Geheimnissen. Verschlüsseln und kontrollieren Sie Freigaben.
- **Sensible Daten auf ephemeren Festplatten.** Sie können dort verbleiben, bis der Anbieter die Festplatte bereinigt. Vermeiden oder verschlüsseln Sie sie.
- **Keine Zugriffsprotokollierung.** Bei Untersuchungen fehlen Beweise. Aktivieren Sie Protokolle für sensiblen Speicher.
- **Backups im selben Konto wie die Produktion.** Angreifer löschen beides. Trennen Sie die Konten.
- **Kein Inventar.** Unbekannter Speicher lässt sich nicht schützen. Taggen und inventarisieren Sie kontinuierlich.

- **Standardmäßig unbegrenzte Aufbewahrung.** Alte Daten erhöhen Risiko und Kosten. Wenden Sie Lebenszyklusregeln an.
:::

:::exam-lens Prüfungsschwerpunkt
- Langzeit-, ephemeren, Raw-, Objekt- und Volume-Speicher sowie deren Einsatz in IaaS, PaaS und SaaS beschreiben.
- Bedrohungen für jeden Speichertyp benennen.
- Kontrollen anwenden: Zugriffsrichtlinien, Verschlüsselung, Protokollierung, Versionierung, Unveränderlichkeit, Standortregeln und Posture-Monitoring.
:::

## Zusammenfassung

- Die Cloud bietet verschiedene Speichertypen mit jeweils eigenen Risiken.
- Fehlkonfiguration und gestohlene Zugangsdaten sind die häufigsten Speicherbedrohungen.
- Snapshots, Images und ephemere Festplatten werden leicht übersehen.
- Eine Speicher-Baseline mit Verschlüsselung, privatem Zugriff, Protokollierung und Backups verhindert die meisten Befunde.
- Posture-Monitoring und Inventare halten die Baseline dauerhaft durchgesetzt.
