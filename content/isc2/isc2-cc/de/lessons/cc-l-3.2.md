---
id: cc-l-3.2
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-3.2
lang: de
title: 'Logische Zugriffskontrollen: Least Privilege, Funktionstrennung, DAC, MAC und RBAC'
summary: Die Prinzipien, die begrenzen, was ein authentifizierter Benutzer tun darf (Need to Know, Least Privilege, Funktionstrennung), sowie die wichtigsten Zugriffskontrollmodelle (DAC, MAC, RBAC und ABAC) und wann welches Modell passt.
sources:
- url: https://csrc.nist.gov/glossary/term/least_privilege
  title: Least privilege (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - least privilege
- url: https://csrc.nist.gov/glossary/term/separation_of_duty
  title: Separation of duty (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - separation of duty
- url: https://csrc.nist.gov/glossary/term/role_based_access_control
  title: Role-based access control (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - role-based access control
- url: https://csrc.nist.gov/glossary/term/mandatory_access_control
  title: Mandatory access control (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - mandatory access control
- url: https://csrc.nist.gov/glossary/term/discretionary_access_control
  title: Discretionary access control (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - discretionary access control
---

:::brief Helpdesk fragt nach weitreichenden Gehaltsexport-Rechten
In einem Fertigungsunternehmen kann eine einzelne Sachbearbeiterin in der Kreditorenbuchhaltung einen neuen Lieferanten anlegen, Rechnungen erfassen und Zahlungen freigeben. Über 18 Monate zahlt sie 230.000 Euro an einen selbst angelegten Scheinlieferanten aus. Gleichzeitig erlaubt der Dateiserver der Entwicklungsabteilung jedem Benutzer, beliebige Ordner für beliebige Personen freizugeben, sodass vertrauliche Produktentwürfe in einem für „Jeder“ freigegebenen Ordner landen. Die neue Sicherheitsbeauftragte soll die logische Zugriffskontrolle so neu gestalten, dass keine Einzelperson allein Betrug begehen kann und sensible Dateien nur den Berechtigten zugänglich bleiben.
:::

## Least Privilege, Separation of Duties, DAC, MAC und RBAC anwenden

### Logischer gegenüber physischem Zugriff

**Physische Zugriffskontrollen** regeln den Zutritt zu Gebäuden und Räumen. **Logische Zugriffskontrollen** steuern den Zugriff auf Systeme, Anwendungen und Daten per Software: Konten, Berechtigungen, Zugriffskontrolllisten, Gruppenmitgliedschaften und Richtlinien. Sobald ein Benutzer authentifiziert ist, entscheidet die logische Zugriffskontrolle darüber, wozu er **autorisiert** ist.

### Grundprinzipien

- **Need to Know (Kenntnis nur bei Bedarf)**: Eine Person erhält nur dann Zugriff auf bestimmte Informationen, wenn ihre Aufgabe dies erfordert, selbst bei hoher Sicherheitsfreigabe oder leitender Position.
- **Least Privilege (Prinzip der geringsten Rechte)**: Benutzer, Programme und Prozesse erhalten nur die minimalen Zugriffsrechte, die für ihre Aufgabe nötig sind, und nur für die minimal nötige Zeit. NIST beschreibt es als Beschränkung von Zugriffsrechten auf das notwendige Minimum. Eine Helpdesk-Kraft darf Passwörter zurücksetzen, aber keine Firewall-Regeln ändern.
- **Funktionstrennung (Separation of Duties, SoD)**: Eine kritische Aufgabe wird so aufgeteilt, dass **keine einzelne Person** sie von Anfang bis Ende allein steuert. Das Anlegen eines Lieferanten, das Prüfen einer Rechnung und das Freigeben einer Zahlung übernehmen unterschiedliche Personen. SoD sorgt dafür, dass Betrug eine **Absprache (Collusion)** zwischen zwei oder mehr Personen erfordert, was deutlich unwahrscheinlicher ist.
- **Vier-Augen-Prinzip (Dual Control / Two-Person Rule)**: Zwei berechtigte Personen müssen bei einer sensiblen Handlung zusammenwirken, etwa beim Öffnen eines Tresors oder bei einer Schlüsseländerung.
- **Job Rotation** und **Pflichturlaub (Mandatory Vacations)**: Das regelmäßige Wechseln von Aufgaben und vorgeschriebene Abwesenheiten helfen, verdeckten Betrug aufzudecken, weil zeitweise jemand anderes die Arbeit übernimmt.

### Privilegierter Zugriff

Konten mit administrativen Rechten verdienen die strengsten Beschränkungen: getrennte Admin-Konten, MFA, Just-in-Time-Rechteerhöhung, Sitzungsaufzeichnung und regelmäßige Überprüfung. Least Privilege ist hier besonders wichtig, weil ein kompromittiertes Admin-Konto jede andere Kontrolle aushebeln kann.

### Zugriffskontrollmodelle

**Discretionary Access Control (DAC, benutzerbestimmte Zugriffskontrolle)**

- Der **Eigentümer** einer Ressource entscheidet, wer darauf zugreifen darf.
- Üblich in Dateisystemen: Wer einen Ordner erstellt, kann ihn freigeben und Berechtigungen setzen.
- Flexibel und einfach, aber riskant für sensible Daten: Eigentümer können Fehler machen, und Schadsoftware, die unter dem Benutzerkonto läuft, erbt dessen Rechte.
- Die „Jeder“-Freigabe auf dem Entwicklungsserver ist ein typisches DAC-Problem.

**Mandatory Access Control (MAC, verbindliche Zugriffskontrolle)**

- Das **System** erzwingt Zugriffe anhand von **Labels**: Jedes Subjekt besitzt eine **Freigabestufe (Clearance)** und jedes Objekt eine **Klassifizierung** (zum Beispiel Vertraulich, Geheim, Streng Geheim), oft ergänzt um Kategorien oder Bereiche.
- Benutzer können Berechtigungen nicht ändern, nicht einmal bei selbst erstellten Dateien.
- Wird in militärischen und staatlichen Systemen sowie in gehärteten Betriebssystemen eingesetzt.
- Stark und konsistent, aber starr und aufwendig zu verwalten.

**Role-Based Access Control (RBAC, rollenbasierte Zugriffskontrolle)**

- Berechtigungen werden **Rollen** zugewiesen (etwa „Kreditorenbuchhaltung“ oder „Zahlungsfreigabe“), und Benutzer werden diesen Rollen zugeordnet.
- Bei einem Stellenwechsel ändern Sie nur die Rollen, nicht Dutzende einzelner Berechtigungen.
- Unterstützt Least Privilege und Funktionstrennung: Sie können festlegen, dass eine Person nicht zwei widersprüchliche Rollen gleichzeitig innehaben darf.
- Das am weitesten verbreitete Modell in Unternehmen.

**Attribute-Based Access Control (ABAC, attributbasierte Zugriffskontrolle)**

- Entscheidungen beruhen auf **Attributen** des Benutzers (Abteilung, Freigabe), der Ressource (Klassifizierung, Eigentümer), der Aktion und der Umgebung (Uhrzeit, Standort, Gerätezustand).
- Eine Regel kann lauten: „Ingenieure der F&E-Abteilung dürfen Konstruktionsdateien mit dem Label Intern von einem verwalteten Gerät aus während der Arbeitszeit lesen.“
- Sehr flexibel und gut geeignet für Cloud- und Zero-Trust-Architekturen, erfordert jedoch gepflegte Attributdaten und sorgfältiges Richtliniendesign.

**Rule-Based Access Control (regelbasierte Zugriffskontrolle)** wendet systemweite Regeln an, etwa Firewall-Regeln oder „keine Anmeldungen zwischen 23:00 und 05:00 Uhr“, unabhängig davon, wer der Benutzer ist.

### Zugriffskontrolllisten und Gruppen

Eine **Zugriffskontrollliste (Access Control List, ACL)** legt fest, welche Benutzer oder Gruppen welche Rechte an einem Objekt haben (Lesen, Schreiben, Ausführen, Löschen). Werden Berechtigungen über **Gruppen** statt über einzelne Benutzer verwaltet, bleiben ACLs übersichtlich und prüfbar.

### Standardmäßige Verweigerung (Default Deny)

Zugriffskontrolle sollte von einem **impliziten Verbot (Implicit Deny)** ausgehen: Wenn keine Regel den Zugriff ausdrücklich erlaubt, wird er verweigert. So bleiben Konfigurationsfehler auf der sicheren Seite.

```oca-lab
{
  "id": "cc-l-3-2-rbac-policy",
  "type": "policy",
  "title": "RBAC Least-Privilege- und Funktionstrennungsprüfung",
  "prompt": "Aktivieren Sie die minimalen Regeln, damit payroll_clerk Abrechnungen vorbereitet, finance_approver Zahlungen freigibt und keine Rolle unzulässige Rechte besitzt.",
  "trademark": "Browser-Simulation gemäß dem ISC2 Certified in Cybersecurity (CC) Exam Outline. ISC2 und Certified in Cybersecurity sind Marken von ISC2, Inc. OpenCert Academy steht in keiner Verbindung zu ISC2.",
  "rules": [
    {
      "id": "allow-clerk-prepare",
      "effect": "ALLOW",
      "subject": "payroll_clerk",
      "action": "payroll:PrepareBatch",
      "resource": "corp/payroll/batches",
      "enabled": true
    },
    {
      "id": "allow-clerk-approve-legacy",
      "effect": "ALLOW",
      "subject": "payroll_clerk",
      "action": "payroll:ApprovePayment",
      "resource": "corp/payroll/batches",
      "enabled": true
    },
    {
      "id": "allow-approver-approve",
      "effect": "ALLOW",
      "subject": "finance_approver",
      "action": "payroll:ApprovePayment",
      "resource": "corp/payroll/batches",
      "enabled": false
    },
    {
      "id": "deny-clerk-ssn-export",
      "effect": "DENY",
      "subject": "payroll_clerk",
      "action": "payroll:ExportSSN",
      "resource": "corp/payroll/pii",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "payroll_clerk bereitet einen Gehaltslauf vor",
      "subject": "payroll_clerk",
      "action": "payroll:PrepareBatch",
      "resource": "corp/payroll/batches",
      "expect": "ALLOW",
      "explain": "Die Vorbereitung gehört zur regulären Aufgabe der Rolle."
    },
    {
      "label": "payroll_clerk versucht eine Zahlung freizugeben",
      "subject": "payroll_clerk",
      "action": "payroll:ApprovePayment",
      "resource": "corp/payroll/batches",
      "expect": "DENY",
      "explain": "Deaktivieren Sie allow-clerk-approve-legacy, um Separation of Duties durchzusetzen."
    },
    {
      "label": "finance_approver gibt einen Gehaltslauf frei",
      "subject": "finance_approver",
      "action": "payroll:ApprovePayment",
      "resource": "corp/payroll/batches",
      "expect": "ALLOW",
      "explain": "Aktivieren Sie allow-approver-approve für die unabhängige Freigaberolle."
    },
    {
      "label": "payroll_clerk versucht rohe SSN-Daten zu exportieren",
      "subject": "payroll_clerk",
      "action": "payroll:ExportSSN",
      "resource": "corp/payroll/pii",
      "expect": "DENY",
      "explain": "Aktivieren Sie deny-clerk-ssn-export für Least Privilege."
    }
  ]
}
```

## Rollenberechtigungen vor der Freigabe prüfen

Die Neugestaltung durch die Sicherheitsbeauftragte:

```text
Finanzen (RBAC + SoD):
  Rollen: Lieferantenpflege, Kreditorenbuchhaltung, Zahlungsfreigabe, Treasury-Freigabe
  SoD-Regel: kein Benutzer darf zwei dieser Rollen gleichzeitig innehaben
  Zahlungen > 10.000 EUR: doppelte Freigabe (zwei Zahlungsfreigeber)
  Verpflichtender 2-wöchiger Urlaub pro Jahr im Finanzbereich; Vertretung durch andere
Entwicklungsdateien (von DAC zu RBAC/ABAC):
  Berechtigungen für „Jeder“ entfernen; Freigaben nur über Gruppen
  Eine Gruppe pro Projekt, Eigentümer genehmigt Mitgliedschaft
  Dateien mit Label Vertraulich nur von verwalteten Geräten lesbar (ABAC-Regel)
Admins: getrennte Admin-Konten, Just-in-Time-Erhöhung, MFA, vierteljährliche Prüfung
Vierteljährliche Zugriffsüberprüfung: Führungskräfte bestätigen Rollenmitgliedschaften
```

### Wie der Betrug verhindert worden wäre

Im neuen Modell kann die Sachbearbeiterin Rechnungen erfassen, aber weder Lieferanten anlegen noch Zahlungen freigeben. Um einen Scheinlieferanten zu bezahlen, bräuchte sie die Mithilfe einer Person aus der Lieferantenpflege und einer Person aus der Freigabe. Durch den Pflichturlaub übernimmt zudem zwei Wochen lang eine andere Kraft die Rechnungen und würde einen unbekannten Lieferanten eher bemerken.

### Konflikte aufspüren

Die Sicherheitsbeauftragte exportiert alle Rollenzuweisungen und führt eine SoD-Prüfung durch. Vier Personen besitzen noch widersprüchliche Rollen aus früheren Notfällen. Jeder Konflikt wird entfernt oder, wo die Teamgröße dies nicht zulässt, als Risikoausnahme mit einer kompensierenden Kontrolle dokumentiert: einer monatlichen Prüfung aller Zahlungen durch die Finanzleitung.

:::predict Welches Prinzip verhindert, dass eine einzelne Person einen Lieferanten anlegt und zugleich Zahlungen an ihn freigibt?
Separation of Duties teilt sensible Abläufe auf mehrere Rollen auf, um Betrugs- und Fehlerrisiken zu senken.
:::

:::warning Keine dauerhaften Admin-Rechte für Routine-Tickets vergeben
- **Weitreichende Rechte „vorübergehend“ vergeben** und nie wieder entfernen.
- **Least Privilege mit Need to Know verwechseln.** Least Privilege begrenzt Rechte und Aktionen, Need to Know begrenzt den Zugang zu bestimmten Informationen.
- **Glauben, SoD verhindere jeden Betrug.** Es erfordert Absprachen, was das Risiko deutlich senkt, aber nicht vollständig ausschließt.
- **DAC für hochsensible Daten einsetzen**, bei denen Eigentümer frei teilen können.
- **Berechtigungen einzelnen Personen zuweisen** statt Rollen oder Gruppen.
:::

:::exam-lens Zugriffskontrollmodelle passenden Anforderungen zuordnen
- Least Privilege, Need to Know und Funktionstrennung auf ein Szenario anwenden.
- Dual Control, Job Rotation und Pflichturlaub erkennen.
- DAC, MAC, RBAC, ABAC und regelbasierte Zugriffskontrolle voneinander unterscheiden.
- Das passende Modell für ein Szenario wählen, etwa MAC für eingestufte Daten oder RBAC für Unternehmensrollen.

Wichtige Erkenntnisse:

- Logische Zugriffskontrollen legen fest, was authentifizierte Benutzer tun dürfen.
- Least Privilege und Need to Know begrenzen Rechte und Informationszugang.
- Funktionstrennung teilt kritische Aufgaben auf, sodass Betrug Absprachen erfordert.
- Bei DAC entscheiden Eigentümer, bei MAC Labels, bei RBAC Rollen und bei ABAC Attribute.
- Verwalten Sie Zugriffe über Rollen und Gruppen und überprüfen Sie diese regelmäßig.
:::
