---
id: ccsp-l-5.4
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-5.4
lang: de
title: Unterstützung digitaler Forensik in der Cloud
summary: 'Wie forensische Untersuchungen in Cloud-Umgebungen unterstützt werden: Methoden zur forensischen Datenerfassung, Beweismittelmanagement,
  Erfassung, Sicherung und Aufbewahrung digitaler Beweismittel, Beweismittelkette (Chain of Custody) sowie Herausforderungen durch Mandantenfähigkeit,
  Rechtsprechung und Zusammenarbeit mit dem Anbieter.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/86/final
  title: NIST SP 800-86, Guide to Integrating Forensic Techniques into Incident Response
  checked: 2026-11-24
  expect:
  - forensic
- url: https://csrc.nist.gov/glossary/term/chain_of_custody
  title: Chain of custody (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - chain of custody
- url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
  title: NIST SP 800-61 Rev. 3, Incident Response Recommendations
  checked: 2026-11-24
  expect:
  - incident response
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
Ein E-Commerce-Unternehmen vermutet, dass ein Angreifer auf eine produktive VM zugegriffen, neue Cloud-Zugangsdaten erstellt und Kundendaten in einen externen Storage-Bucket kopiert hat. Möglicherweise werden Strafverfolgungsbehörden eingeschaltet, und die Rechtsabteilung des Unternehmens benötigt Beweismittel, die vor Gericht Bestand haben. Die VMs skalieren automatisch und werden alle paar Stunden ersetzt, Protokolle einiger Dienste werden nur sieben Tage lang aufbewahrt, und der Anbieter gestattet niemandem den Zugriff auf seine physischen Server. Der Cloud Security Manager muss die forensische Reaktion leiten.
:::

## Was Sie wissen müssen

### Forensischer Prozess

NIST SP 800-86 beschreibt den forensischen Prozess in vier Phasen: **Erfassung** (Collection: Daten unter Wahrung der Integrität identifizieren, kennzeichnen, dokumentieren und sichern), **Untersuchung** (Examination: Daten verarbeiten, um relevante Informationen zu extrahieren), **Analyse** (Analysis: Schlussfolgerungen ziehen) und **Berichterstattung** (Reporting). Zudem wird die Planung betont: Richtlinien, Werkzeuge, geschultes Personal und Vereinbarungen, bevor Vorfälle eintreten.

### Herausforderungen in der Cloud

- **Mandantenfähigkeit (Multi-Tenancy)**: Sie können keine gemeinsam genutzte physische Hardware beschlagnahmen; Beweismittel stammen aus Ihren logischen Ressourcen und den Protokollen des Anbieters.
- **Flüchtige Ressourcen**: Instanzen, Container und Funktionen verschwinden; Beweismittel müssen schnell erfasst oder so konzipiert werden, dass sie erhalten bleiben.
- **Datenstandort und Rechtsprechung**: Beweismittel können in anderen Ländern liegen; dort gelten lokale Rechtsverfahren und Datenschutzgesetze.
- **Zusammenarbeit mit dem Anbieter**: Einige Daten (Protokolle der zugrunde liegenden Infrastruktur) kann nur der Anbieter bereitstellen; Verträge sollten festlegen, welche Unterstützung verfügbar ist.
- **Volumen und Verteilung**: Protokolle und Daten sind über viele Dienste und Konten verteilt.
- **Reihenfolge der Flüchtigkeit (Order of Volatility)**: Arbeitsspeicher und der laufende Zustand gehen zuerst verloren.

### Erfassungsmethoden

| Quelle | Methode |
|---|---|
| VM-Datenträger | Snapshot des Volumes erstellen, in ein forensisches Konto kopieren, Hash-Wert bilden |
| VM-Arbeitsspeicher | Tools zur Arbeitsspeichererfassung oder Funktionen des Anbieters nutzen, bevor die Instanz gestoppt wird |
| Container | Container-Image, Protokolle und Node sichern; Snapshots der Node-Datenträger erstellen |
| Cloud-Audit-Protokolle | Verwaltungs- und Datenzugriffsprotokolle für den Zeitraum exportieren |
| Netzwerk | Flow Logs; Traffic Mirroring, falls der Vorfall noch andauert |
| Identität | Anmeldeprotokolle des IdP, Token-Ausstellungen, MFA-Ereignisse |
| SaaS | Export von Audit-Protokollen über Admin-APIs |
| Objektspeicher | Zugriffsprotokolle, Objektversionen, Metadaten |

Erfassen Sie die Daten in einem **isolierten forensischen Konto** mit eingeschränktem Zugriff, Write-Once-Speicher und eigenen Verschlüsselungsschlüsseln.

### Beweismittelmanagement und Beweismittelkette (Chain of Custody)

- Bilden Sie bei der Erfassung für jedes Objekt einen **Hash-Wert** (SHA-256) und prüfen Sie die Hash-Werte bei jeder Übertragung.
- Führen Sie ein lückenloses Protokoll für die **Beweismittelkette (Chain of Custody)**: wer was, wann und wie erfasst hat, wo es gespeichert wurde und jeder einzelne Zugriff.
- Arbeiten Sie ausschließlich mit **Kopien**, niemals mit den Originalbeweismitteln.
- Verwenden Sie dokumentierte und wiederholbare Tools sowie Verfahren, damit Ergebnisse reproduzierbar sind.
- Führen Sie Zeitstempel in UTC und dokumentieren Sie die verwendeten Zeitquellen.

### Vorbereitung in der Cloud

Forensische Bereitschaft (Forensic Readiness) bedeutet, bereits vor Vorfällen auf Untersuchungen vorbereitet zu sein: zentralisierte Protokolle mit langer Aufbewahrungsfrist, die Möglichkeit, Ressourcen schnell zu isolieren und Snapshots zu erstellen, ein vorbereitetes forensisches Konto samt Tools, IAM-Rollen für Einsatzkräfte, Vertragsbedingungen zur Unterstützung durch den Anbieter sowie juristische Ansprechpartner für grenzüberschreitende Beweismittel.

### eDiscovery und behördliche Anfragen

Forensik überschneidet sich mit **eDiscovery**, dem rechtlichen Verfahren zur Identifizierung und Bereitstellung elektronisch gespeicherter Informationen für Rechtsstreitigkeiten. Planen Sie in der Cloud, wie Sie Daten in SaaS- und Speicherdiensten durchsuchen und exportieren, wie Sie Legal Holds anwenden und wie Sie auf Anfragen von Behörden reagieren, die möglicherweise direkt an den Anbieter statt an den Kunden gerichtet werden. Verträge sollten regeln, wie der Anbieter mit behördlichen Anfragen umgeht, ob er Kunden benachrichtigt und wie er Kunden bei eDiscovery unterstützt.

## So funktioniert es in der Praxis

Die Reaktion des Managers:

1. **Eindämmung mit Beweissicherung**: Die verdächtige VM wird über eine Security Group isoliert, die jeglichen Datenverkehr außer dem der forensischen Tools blockiert; das Autoscaling für diese Gruppe wird ausgesetzt, damit die Instanz nicht ersetzt wird.
2. **Arbeitsspeichererfassung** vor jedem Herunterfahren, anschließend **Datenträger-Snapshots**, die für das forensische Konto freigegeben und dorthin kopiert werden.
3. **Protokolle**: Cloud-Audit-Protokolle der letzten 30 Tage (aus dem zentralen Protokollkonto), Flow Logs, IdP-Protokolle sowie Zugriffsprotokolle des verdächtigen externen Buckets (über das Abuse-Verfahren beim Anbieter angefordert, falls er zu einem anderen Konto gehört).
4. **Zugangsdaten**: Die neu erstellten Zugriffsschlüssel werden deaktiviert (nicht gelöscht, um Aufzeichnungen zu erhalten); ihre Nutzungshistorie wird exportiert.
5. **Beweismittelkette**: Jedes Artefakt wird gehasht und dokumentiert; die Analyse erfolgt auf Kopien durch zwei Analysten.
6. **Anbieter und Strafverfolgung**: Der Support des Anbieters wird vertragskonform eingebunden; die Rechtsabteilung bearbeitet Anfragen zu Daten in anderen Rechtsräumen.

Im Beweismittelprotokoll festgehaltene Erfassungsbefehle (beispielhaft):

```bash
# snapshot the volume of the isolated instance and record the hash of the exported image
aws ec2 create-snapshot --volume-id vol-0abc123 --description "INV-2026-044 web-17 root"
sha256sum web-17-root.raw > web-17-root.raw.sha256
```

Die Untersuchung rekonstruiert den zeitlichen Ablauf von einer Phishing-E-Mail über eine gestohlene Admin-Sitzung bis zur Schlüsselerstellung und Datenkopie, mit Beweismitteln, die von der Rechtsabteilung akzeptiert werden.

### Zusammenarbeit mit dem Anbieter

Anbieter kooperieren in der Regel über definierte Kanäle: Support-Fälle, Abuse-Meldungen und Verfahren für Strafverfolgungsbehörden. Sie gewähren Kunden nur selten Zugriff auf Protokolle der gemeinsam genutzten Infrastruktur, können Daten jedoch auf Anfrage sichern. Vereinbaren Sie vorab vertraglich, welche Protokolle und welche Unterstützung in welchem Zeitrahmen verfügbar sind, und testen Sie diesen Prozess in einer Übung.

:::predict Nachweis prüfen: Ein Anbieter bestätigt einen Fehler bei einem Speicherdienst, der möglicherweise das Konto eines Kunden betrifft. Der Kunde hat einen genehmigten Antrag auf Beweissicherung gestellt, während das Plattformteam eine routinemäßige Bereinigung vorbereitet. Was sollte die Vorfallleitung zuerst tun?

Mit dem Anbieter und der Rechtskontaktperson abstimmen, damit die relevanten Aufzeichnungen und Snapshots gesichert werden, bevor die routinemäßige Bereinigung beginnt. Die Erfassung auf das genehmigte Konto, den festgelegten Zeitraum und die vorgesehenen Nachweisquellen beschränken. Dokumentieren, wer jede Maßnahme genehmigt hat, wann sie erfolgte, wie die Nachweise übertragen wurden und wo das Original geschützt ist. Ein Hash kann helfen zu zeigen, dass eine erfasste Kopie nicht verändert wurde. Er belegt für sich allein jedoch weder die Vollständigkeit noch die rechtliche Genehmigung der Erfassung.
:::

:::warning Häufige Fehler
- **Beenden von Instanzen vor der Erfassung.** Flüchtige Beweismittel gehen verloren. Erst isolieren, dann erfassen, danach entscheiden.
- **Autoscaling ersetzt kompromittierte Hosts.** Beweismittel werden automatisch vernichtet. Setzen Sie die Skalierung für betroffene Gruppen aus.
- **Kurze Protokollaufbewahrung.** Der Angriff begann vor dem gespeicherten Zeitraum. Bewahren Sie Audit-Protokolle ausreichend lange auf.
- **Erfassung im kompromittierten Konto.** Angreifer können Beweismittel manipulieren. Verwenden Sie ein separates forensisches Konto.
- **Fehlende Hash-Werte oder fehlende Beweismittelkette.** Beweismittel werden vor Gericht angefochten. Hashen und dokumentieren Sie alles.
- **Ignorieren der Rechtsprechung.** Der Umgang mit Beweismitteln kann gegen Gesetze verstoßen. Ziehen Sie bei grenzüberschreitenden Daten die Rechtsabteilung hinzu.
- **Keine forensischen Tools vorbereitet.** Einsatzkräfte verlieren Stunden mit dem Einrichten von Konten und Werkzeugen. Bereiten Sie ein forensisches Konto, Rollen und Tools vorab vor und testen Sie diese in Übungen.
- **Analysten arbeiten an Originalbeweismitteln.** Änderungen lassen sich nicht rückgängig machen. Arbeiten Sie ausschließlich mit geprüften Kopien.
:::

:::exam-lens Prüfungsschwerpunkt
- Den forensischen Prozess anwenden: Erfassung, Untersuchung, Analyse und Berichterstattung.
- Herausforderungen der Cloud-Forensik erläutern: Mandantenfähigkeit, Flüchtigkeit, Rechtsprechung und Abhängigkeit vom Anbieter.
- Geeignete Erfassungsmethoden für Datenträger, Arbeitsspeicher, Container, Protokolle und SaaS wählen.
- Integrität der Beweismittel und Beweismittelkette wahren sowie forensische Bereitschaft vorab planen.
:::

## Zusammenfassung

- Cloud-Forensik stützt sich auf logische Beweismittel: Snapshots, Arbeitsspeicherabzüge und Protokolle.
- Flüchtige Ressourcen erfordern schnelle Erfassung und ein auf Forensik ausgelegtes Design.
- Verwenden Sie ein isoliertes forensisches Konto, Hash-Werte und eine lückenlose Beweismittelkette.
- Anbieter unterstützen Untersuchungen über vertragliche und rechtliche Kanäle.
- Forensische Bereitschaft wird vor dem Vorfall aufgebaut.
- Planen Sie eDiscovery und behördliche Anfragen mit den Anbietern, bevor sie benötigt werden.
- Setzen Sie Autoscaling für betroffene Gruppen aus und isolieren Sie Ressourcen vor der Beweiserfassung, damit Automatisierung keine Beweise zerstört.
