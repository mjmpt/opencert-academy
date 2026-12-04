---
id: clf-l-2.3
exam: clf-c02
lang: de
title: "Zugriffsverwaltung: IAM-Benutzer, Rollen, Richtlinien, der Root-Benutzer und IAM Identity Center"
summary: "Wer in einem AWS-Konto was tun darf, warum der Root-Benutzer weggeschlossen bleibt, wie Richtlinien, Rollen und geringste Rechte funktionieren und wo IAM Identity Center und Secrets Manager passen."
---

## Szenario

Eine Marketingagentur hat ihr AWS-Konto vor zwei Jahren mit der E-Mail-Adresse der Gründerin eröffnet. Alle melden sich noch immer mit einem gemeinsamen Passwort als dieser Root-Benutzer an. Der Zugriffsschlüssel für ein nächtliches Berichtsskript steht in einem freigegebenen Dokument, und ein externer Dienstleister, der im Frühjahr ausgeschieden ist, kennt das Passwort noch immer. Ein Kunde hat für nächsten Monat ein Sicherheitsreview angesetzt. Die neue IT-Leitung erhält ein Ticket: „Bereinigen Sie die Zugriffe vor dem Review. Niemand nutzt Root, alle erhalten eine eigene Anmeldung, und das Skript verwendet keinen gespeicherten Schlüssel mehr.“

## Was Sie wissen müssen

### Der Root-Benutzer

Die E-Mail-Adresse und das Passwort, die beim Erstellen des Kontos verwendet wurden, gehören zum **Root-Benutzer (Root User)**. Er besitzt vollständigen Zugriff auf alle Dienste und Ressourcen im Konto, und IAM-Richtlinien im Konto können ihn nicht einschränken. Wegen dieser Macht empfiehlt AWS:

- Schützen Sie den Root-Benutzer mit **MFA**. AWS erzwingt MFA für Root-Benutzer, doch Sie müssen das Gerät weiterhin registrieren und sicher verwahren.
- Erstellen Sie keine Zugriffsschlüssel (Access Keys) für den Root-Benutzer.
- Nutzen Sie ihn nur für Aufgaben, die ihn zwingend erfordern, und verwenden Sie andere Identitäten für die tägliche Arbeit.

Zu den Aufgaben, die Root erfordern, zählen das Ändern der Root-E-Mail-Adresse oder des Passworts, das Schließen des Kontos, das Wiederherstellen von Berechtigungen, wenn sich der einzige IAM-Administrator ausgesperrt hat, sowie das Bearbeiten einer S3-Bucket-Richtlinie, die alle Prinzipale verweigert. Die IAM-Dokumentation führt die vollständige Liste.

### Bausteine von IAM

**AWS Identity and Access Management (IAM)** steuert, wer sich anmelden darf (Authentifizierung) und was diese Identität tun darf (Autorisierung).

| Element | Was es ist | Wofür Sie es nutzen |
|---|---|---|
| **IAM-Benutzer (IAM User)** | Eine Identität mit langfristigen Anmeldeinformationen in einem Konto | Seltene Fälle, die keine Föderation oder Rollen nutzen können |
| **IAM-Gruppe (IAM Group)** | Eine Sammlung von Benutzern, die sich Richtlinien teilen | Dieselben Berechtigungen mehreren Benutzern gewähren |
| **IAM-Rolle (IAM Role)** | Eine Identität, die jemand oder etwas übernimmt, mit temporären Anmeldeinformationen | Workloads auf AWS, kontoübergreifender Zugriff, föderierte Mitarbeitende |
| **IAM-Richtlinie (IAM Policy)** | Ein JSON-Dokument, das Aktionen auf Ressourcen erlaubt oder verweigert | Berechtigungen definieren |

### Wie Richtlinien funktionieren

Eine Richtlinie enthält Anweisungen (Statements). Jede Anweisung besitzt einen **Effect** (Allow oder Deny), **Actions** (wie `s3:GetObject`), **Resources** (wie einen einzelnen Bucket) und optionale **Conditions**. Anfragen werden standardmäßig verweigert. Ein explizites Allow gewährt Zugriff, und ein explizites Deny setzt sich immer gegen ein Allow durch.

**AWS-verwaltete Richtlinien (AWS Managed Policies)** werden von AWS für gängige Aufgabenbereiche erstellt und aktualisiert. **Kundenverwaltete Richtlinien (Customer Managed Policies)** sind Ihre eigenen und können präziser sein. Starten Sie zum Einstieg mit verwalteten Richtlinien und wechseln Sie dann zu kundenverwalteten Richtlinien, die nur das Nötige gewähren.

### Bewährte Verfahren, die in der Prüfung abgefragt werden

- **Prinzip der geringsten Rechte (Least Privilege)**: Gewähren Sie nur die Berechtigungen, die eine Aufgabe erfordert, und schränken Sie sie später anhand von Zugriffsdaten weiter ein.
- **Temporäre Anmeldeinformationen**: Menschen melden sich per Föderation an, Workloads nutzen Rollen. Eine EC2-Instanz oder Lambda-Funktion erhält eine IAM-Rolle statt eines gespeicherten Zugriffsschlüssels.
- **MFA** für jeden Menschen mit Konsolenzugriff und vor allem für Root.
- **Ungenutztes entfernen**: Benutzer, Rollen, Schlüssel und Berechtigungen. IAM zeigt Informationen zur letzten Verwendung an, um dabei zu helfen.
- **Bedingungen (Conditions) nutzen**, um Leitplanken hinzuzufügen, etwa das Erzwingen von MFA oder eines bestimmten Netzwerks.

### IAM Identity Center

**AWS IAM Identity Center** ist der empfohlene Weg, Mitarbeitenden Zugriff auf viele AWS-Konten und Anwendungen zu geben. Benutzer melden sich einmal an, über das Identity-Center-Verzeichnis oder einen externen Identitätsanbieter wie Microsoft Entra ID oder Okta. **Permission Sets** legen fest, was ein Benutzer in jedem Konto tun darf, und Identity Center erstellt die passenden Rollen. Wenn jemand das Unternehmen verlässt, entfernt das Deaktivieren im Identitätsanbieter den Zugriff überall.

### Geheimnisse und Schlüssel

**AWS Secrets Manager** speichert Geheimnisse wie Datenbankpasswörter und API-Schlüssel, steuert per IAM, wer sie lesen darf, und kann sie automatisch **rotieren**. **AWS Systems Manager Parameter Store** speichert Konfigurationswerte und einfachere Geheimnisse. Anwendungen rufen das Geheimnis zur Laufzeit ab, sodass es niemals im Code oder in einem freigegebenen Dokument liegt.

### Vergleich der Zugriffsmethoden

| Bedarf | Beste Wahl |
|---|---|
| Mitarbeiterzugriff auf mehrere Konten mit einer Anmeldung | IAM Identity Center mit Permission Sets |
| Eine EC2-Instanz, die aus S3 liest | An die Instanz angehängte IAM-Rolle |
| Ein Partnerkonto, das einen Bucket liest | Kontoübergreifende IAM-Rolle oder Bucket-Richtlinie |
| Ein Drittanbieter-Tool, das keine Rollen nutzen kann | IAM-Benutzer mit enger Richtlinie und rotierten Schlüsseln, als letztes Mittel |

## So funktioniert es in der Praxis

Die IT-Leitung plant die Bereinigung als eine Änderung in vier Schritten.

```text
Änderung: AWS-Zugriffsbereinigung (Agenturkonto 111122223333)

Schritt 1  Root-Benutzer
           Passwort ändern, MFA-Gerät registrieren, alle Root-Access-Keys löschen
           Wiederherstellungsdaten im Firmentresor lagern, nicht in einem geteilten Dokument
Schritt 2  Mitarbeiteranmeldung
           IAM Identity Center aktivieren, Firmen-Identitätsanbieter verbinden
           Permission Sets: AdminAccess (2 Personen), PowerUser (Entw.), ReadOnly (Kundenbetr.)
Schritt 3  Berichtsskript
           Skript in eine Lambda-Funktion mit IAM-Rolle verschieben
           Rollenrichtlinie: einen S3-Bucket lesen, einen Berichts-Bucket schreiben
           Alten Zugriffsschlüssel löschen
Schritt 4  Überprüfung
           IAM-Credential-Report erstellen, ungenutzte Benutzer und Schlüssel entfernen
```

### Eine Richtlinie nach dem Prinzip der geringsten Rechte für das Skript

```text
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": ["s3:GetObject"],
      "Resource": "arn:aws:s3:::agency-campaign-data/*"
    },
    {
      "Effect": "Allow",
      "Action": ["s3:PutObject"],
      "Resource": "arn:aws:s3:::agency-reports/*"
    }
  ]
}
```

Die Rolle kann einen Bucket lesen und in einen anderen schreiben. Alles andere ist nicht erlaubt, da alles nicht Erlaubte standardmäßig verweigert wird.

### Das Ergebnis prüfen

Das Dashboard der IAM-Konsole zeigt Sicherheitsempfehlungen wie Root-MFA an. Über die CLI:

```text
aws iam get-account-summary
aws iam generate-credential-report
aws iam get-credential-report
```

Die Zusammenfassung zählt Benutzer, Rollen und MFA-Geräte. Der Credential Report listet jeden Benutzer mit Alter und letzter Verwendung von Passwort und Schlüsseln auf und kommt in das Nachweispaket für den Kunden.

## Häufige Fehler

- **Root für die tägliche Arbeit nutzen.** Root kann nicht durch IAM-Richtlinien eingeschränkt werden. Sichern Sie ihn mit MFA ab und nutzen Sie ihn nur für Aufgaben, die Root erfordern.
- **Zugriffsschlüssel auf Instanzen oder im Code speichern.** Hängen Sie eine Rolle an und lassen Sie AWS temporäre Anmeldeinformationen ausgeben.
- **AdministratorAccess vergeben, um schnell voranzukommen.** Beginnen Sie mit geringsten Rechten und ergänzen Sie Berechtigungen, wenn ein echter Bedarf entsteht.
- **Denken, ein Allow schlage ein Deny.** Ein explizites Deny gewinnt immer.
- **Für jede Person in jedem Konto IAM-Benutzer anlegen.** Nutzen Sie IAM Identity Center für die zentrale Anmeldung über Konten hinweg.

## Prüfungsschwerpunkt

- Erklären Sie, warum der Root-Benutzer mit MFA geschützt und auf reine Root-Aufgaben beschränkt sein sollte.
- Unterscheiden Sie IAM-Benutzer, Gruppen, Rollen und Richtlinien und wählen Sie eine Rolle für Workloads.
- Wenden Sie das Prinzip der geringsten Rechte an und erkennen Sie die Regeln für Standardverweigerung und explizites Deny.
- Wählen Sie IAM Identity Center für Single Sign-On der Belegschaft über mehrere Konten hinweg.
- Wählen Sie Secrets Manager zum Speichern und Rotieren von Anmeldeinformationen.

## Zusammenfassung

- Der Root-Benutzer besitzt uneingeschränkten Zugriff; schützen Sie ihn mit MFA und vermeiden Sie die tägliche Nutzung.
- IAM-Benutzer, Gruppen, Rollen und Richtlinien legen fest, wer was tun darf; Rollen liefern temporäre Anmeldeinformationen.
- Anfragen werden standardmäßig verweigert, Allow gewährt Zugriff, explizites Deny gewinnt immer.
- IAM Identity Center bietet Mitarbeitenden eine Anmeldung für viele Konten über Permission Sets.
- Secrets Manager speichert und rotiert Geheimnisse, sodass sie niemals im Code oder in Dokumenten liegen.
