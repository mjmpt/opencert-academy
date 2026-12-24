---
id: clf-l-2.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.3]
lang: de
title: "Zugriffsverwaltung: IAM-Benutzer, Rollen, Richtlinien, Root-Benutzer und IAM Identity Center"
summary: "Wer in einem AWS-Konto was darf, warum der Root-Benutzer unter Verschluss bleibt, wie Richtlinien, Rollen und Least Privilege funktionieren und wo IAM Identity Center und Secrets Manager passen."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM (AWS documentation)"
    checked: 2026-11-24
    expect: ["temporary credentials", "least-privilege", "MFA"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_root-user.html
    title: "AWS account root user (AWS documentation)"
    checked: 2026-11-24
    expect: ["root user"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
    title: "What is IAM Identity Center? (AWS documentation)"
    checked: 2026-11-24
    expect: ["IAM Identity Center"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
    title: "What is AWS Secrets Manager? (AWS documentation)"
    checked: 2026-11-24
    expect: ["rotate"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
    title: "IAM policy evaluation logic"
    checked: 2026-12-23
    expect: ["explicit deny", "identity-based policies"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html
    title: "Identity-based policy examples for Amazon S3"
    checked: 2026-12-23
    expect: ["s3:getobject", "s3:putobject", "s3:listbucket"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_getting-report.html
    title: "Generate credential reports for your AWS account"
    checked: 2026-12-23
    expect: ["credential report", "generated within the past four hours"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/iam/get-credential-report.html
    title: "AWS CLI command reference: get-credential-report"
    checked: 2026-12-23
    expect: ["base64-encoded", "generatedtime"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/revoke-user-permissions.html
    title: "Revoke user access in IAM Identity Center"
    checked: 2026-12-23
    expect: ["permission set assignments", "revoke user access"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html
    title: "Rotate AWS Secrets Manager secrets"
    checked: 2026-12-23
    expect: ["automatic rotation", "rotation by lambda function"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_identity-vs-resource.html
    title: "Identity-based policies and resource-based policies"
    checked: 2026-12-24
    expect: ["Identity-based policies are attached", "Resource-based policies are attached", "both accounts"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic_policy-eval-basics.html
    title: "Policy evaluation for requests within a single account"
    checked: 2026-12-24
    expect: ["explicit deny in any", "same account"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Zugriffs-Bereinigung vor dem Kunden-Audit
Eine Marketingagentur hat ihr AWS-Konto vor zwei Jahren mit der E-Mail-Adresse der Gründung erstellt, und alle teilen sich weiterhin das Passwort dieses **Root-Benutzers**. Ein nächtliches Berichtsskript verwendet einen statischen Zugriffsschlüssel aus einem geteilten Dokument, und ein früherer Dienstleister kennt den Login noch. Um den AWS-Zugriff vor der nächsten Kundenprüfung abzusichern, muss der Root-Benutzer geschützt, das Personal auf **AWS IAM Identity Center** umgestellt, statische Schlüssel durch **IAM-Rollen (temporäre Zugangsdaten)** ersetzt und verbleibende Zugangsdaten in **AWS Secrets Manager** gespeichert werden.
:::

## Grundbausteine von AWS IAM und Schutz des Root-Benutzers

- **AWS-Konto-Root-Benutzer**: ist die mit dem Konto erstellte Identität. Ihr Zugriff stammt nicht aus Benutzer- oder Rollenrichtlinien. Schützen Sie die Root-Zugangsdaten, erzwingen Sie MFA für die Root-Anmeldung und reservieren Sie Root für Aufgaben, die ihn zwingend erfordern. AWS Organizations kann den Root-Zugriff für Mitgliedskonten zentral verwalten.
- **IAM Identity Center** (empfohlen für Mitarbeitende): bietet Single Sign-On über mehrere AWS-Konten hinweg mit Ihrem Identitätsanbieter (z. B. Microsoft Entra ID oder Okta) und **Permission Sets**, die Zugriffe über Rollen definieren. Entfernen Sie beim Offboarding die Zuweisungen und folgen Sie dem Verfahren zum Widerruf aktiver Sitzungen, wenn der Zugriff vor Sitzungsablauf enden muss.
- **IAM-Rollen** (empfohlen für Workloads und kontoübergreifenden Zugriff): stellen automatisch **temporäre Zugangsdaten** für EC2-Instanzen, Lambda-Funktionen oder föderierte Benutzer aus und vermeiden langlebige Schlüssel auf Servern oder im Code.
- **IAM-Benutzer und -Gruppen**: langlebige Identitäten innerhalb eines Kontos; weisen Sie Richtlinien **IAM-Gruppen** statt einzelnen Benutzern zu und vermeiden Sie IAM-Benutzer, wo Föderation oder Rollen nutzbar sind.
- **IAM-Richtlinien**: JSON-Dokumente, die erlaubte oder verweigerte Anfragen beschreiben. Eine Anweisung kann `Effect`, `Action`, `Resource` und `Condition` enthalten. Der Zugriff startet mit einem impliziten Deny. Ein zutreffendes Allow gewährt Zugriff innerhalb der geltenden Grenzen. Ein passendes explizites Deny überstimmt jedes Allow.
- **AWS Secrets Manager vs. Systems Manager Parameter Store**: **Secrets Manager** speichert Geheimnisse wie Datenbankzugangsdaten und unterstützt konfigurierte Rotation; **Parameter Store** speichert Konfigurationswerte und einfachere Geheimnisse.

## Interaktives Labor: Least-Privilege-Auswertung in AWS IAM durchsetzen

Schalten Sie die Regeln für `reporting_lambda_role` um. Ausgangspunkt ist eine aktive Alt-Erlaubnis zum Löschen eines Kampagnenobjekts. Am Ende muss die Rolle das bekannte Eingabeobjekt lesen und das bekannte Ausgabeobjekt schreiben können. Sie darf die Eingabe weder löschen noch den Quell-Bucket auflisten. Das Labor prüft passende Anweisungen für eine Rolle. Es wertet keine Bedingungen, Permissions Boundaries, Organisationsrichtlinien oder Bucket-Policies aus.

```oca-lab
{
  "id": "clf-l-2-3-iam-policy",
  "type": "policy",
  "title": "AWS IAM Least-Privilege- und Explicit-Deny-Auswertung",
  "prompt": "Aktivieren Sie die minimal nötigen Regeln, damit die Lambda-Rolle campaigns/q4.csv lesen, reports/q4.csv schreiben und weder die Eingabe löschen noch den Quell-Bucket auflisten darf.",
  "trademark": "Simulierte AWS-IAM-Richtlinienübung. Amazon Web Services und AWS sind Marken von Amazon.com, Inc. oder seinen verbundenen Unternehmen. OpenCert Academy ist nicht mit Amazon Web Services verbunden und wird nicht von AWS unterstützt.",
  "rules": [
    {
      "id": "iam-lambda-read-campaign",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": true
    },
    {
      "id": "iam-lambda-write-reports",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::agency-reports/reports/q4.csv",
      "enabled": false
    },
    {
      "id": "iam-lambda-broad-delete-legacy",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": true
    },
    {
      "id": "iam-explicit-deny-delete-campaign",
      "effect": "DENY",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "Lambda-Rolle liest agency-campaign-data",
      "subject": "reporting_lambda_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "expect": "ALLOW",
      "explain": "Ein explizites Allow gewährt Lesezugriff auf das Quellobjekt im Kampagnen-Bucket."
    },
    {
      "label": "Lambda-Rolle schreibt agency-reports",
      "subject": "reporting_lambda_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::agency-reports/reports/q4.csv",
      "expect": "ALLOW",
      "explain": "Aktivieren Sie iam-lambda-write-reports, damit die Rolle fertige Berichte schreiben kann."
    },
    {
      "label": "Lambda-Rolle versucht s3:DeleteObject auf agency-campaign-data",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "expect": "DENY",
      "explain": "Aktivieren Sie iam-explicit-deny-delete-campaign (oder deaktivieren Sie das alte Allow): ein explizites Deny überstimmt immer jedes Allow."
    },
    {
      "label": "Lambda-Rolle versucht den Quell-Bucket aufzulisten",
      "subject": "reporting_lambda_role",
      "action": "s3:ListBucket",
      "resource": "arn:aws:s3:::agency-campaign-data",
      "expect": "DENY",
      "explain": "Der Worker liest einen bekannten Schlüssel. Keine Regel gewährt die Bucket-Aktion ListBucket."
    }
  ]
}
```

## Die eng gefasste S3-Identitätsrichtlinie schreiben

Nutzen Sie die offiziellen [AWS-Beispiele für S3-Identitätsrichtlinien](https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html), um den Ressourcentyp je Aktion zu bestimmen. Das Anbieterbeispiel gewährt sowohl Bucket- als auch Objektberechtigungen. Im Berichtsticket erhält die Lambda-Funktion beide Objektschlüssel aus ihrer Job-Konfiguration. Sie durchsucht keinen Bucket; vergeben Sie daher nur Zugriff auf die benannten Objekte und lassen Sie Bucket-Aktionen weg. Dieses Beispiel geht von demselben AWS-Konto, Beispiel-Bucket-Namen und gewöhnlichen Objekten ohne zusätzliche KMS-Berechtigungen aus.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv"
    },
    {
      "Effect": "Allow",
      "Action": "s3:PutObject",
      "Resource": "arn:aws:s3:::agency-reports/reports/q4.csv"
    }
  ]
}
```

Hängen Sie Berechtigungen wie diese an die Ausführungsrolle an. Getrennt davon erlaubt die Trust Policy der Rolle dem Lambda-Dienst, sie anzunehmen. Die Vertrauensbeziehung beantwortet, wer Anmeldedaten für die Rolle erhalten darf. Die Berechtigungsrichtlinie beantwortet, was die Rolle damit tun darf. Entfernen Sie die alte Löschfreigabe, wenn sie nicht mehr benötigt wird. Während des Übergangs überstimmt ein eng gefasstes explizites Deny für `s3:DeleteObject` ein passendes Allow. Testen Sie Versuche, einen Bucket aufzulisten oder ein fremdes Objekt zu lesen, um die enge Begrenzung zu belegen.

## Mitarbeiterzugriff und aktive Sitzungen getrennt behandeln

Weisen Sie Analysten und Betriebspersonal unterschiedliche Permission Sets nach ihren Ticket-Aufgaben zu. Ein Berichtsanalyst liest Berichte, stellt aber keine Lambda-Funktion bereit. Wenn ein Dienstleister ausscheidet, entfernen Sie die Rollenzuweisungen. Folgen Sie bei einem akuten Vorfall dem [Verfahren zum Widerruf aktiver Sitzungen](https://docs.aws.amazon.com/singlesignon/latest/userguide/revoke-user-permissions.html) in IAM Identity Center. Das Deaktivieren der Identität beim Identitätsanbieter entzieht bereits ausgestellten AWS-Rollensitzungen die Rechte nicht sofort. Prüfen Sie, dass der Dienstleister keine neue Sitzung erhält und dass betroffene aktive Sitzungen beendet wurden.

Ein Entwickler kann nicht über eine Identitätsrichtlinie mit einer erfundenen Anmeldeaktion zum Konto-Root-Benutzer werden. Beenden Sie die routinemäßige Root-Nutzung, indem Sie Arbeit auf zugewiesene Rollen verlagern und Root-Anmeldung sowie Wiederherstellung schützen. Das AWS-Kontoteam verantwortet die Root-Wiederherstellung. Normale Administratoren sollten über eigene Identitäten arbeiten, sodass CloudTrail jede Aktion einem Principal zuordnet.

## Kontozugangsdaten mit dem IAM Credential Report prüfen

Folgen Sie nach der Umstellung des Berichtsskripts dem offiziellen [AWS-Verfahren für den Credential Report](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_getting-report.html), um den Status alter IAM-Benutzer und -Schlüssel zu prüfen. Bitten Sie einen autorisierten Operator, den Bericht zu erzeugen, falls kein aktueller vorliegt. Das folgende Beispiel ruft einen vorhandenen Bericht mit `GetCredentialReport` ab. Führen Sie es in einem freigegebenen Audit-Verzeichnis aus.

```bash
aws iam get-credential-report --query Content --output text | base64 --decode > credential-report.csv
```

`get-credential-report` liefert Base64-kodierte CSV-Daten. Der Bericht umfasst von IAM verwaltete Zugangsdaten wie Passwortstatus, MFA-Status und Angaben zu den ersten zwei Zugriffsschlüsseln je IAM-Benutzer. Ein innerhalb der letzten vier Stunden erstellter Bericht kann von AWS wiederverwendet werden. Vergleichen Sie den Erstellungszeitpunkt mit der Änderung, bevor Sie ihn als Nachweis werten. Prüfen Sie dienstspezifische Zugangsdaten und IAM-Identity-Center-Zuweisungen getrennt vom IAM Credential Report.

Falls ein Passwort weiterhin bestehen muss, benennen Sie den nutzenden Dienst und die Zuständigkeit für Lesen und Rotation. Eine Anwendung mit Datenbankpasswort kann es beispielsweise über eine Rolle aus Secrets Manager abrufen. Konfigurieren Sie eine unterstützte Rotation und prüfen Sie, dass sich die Anwendung danach erneut verbinden kann. Das bloße Speichern eines Passworts rotiert es in der Datenbank noch nicht.

:::predict Prüfen Sie vor dem Aufdecken: Ein IAM-Benutzer gehört zwei IAM-Gruppen an. Gruppe A enthält eine Richtlinie mit `Allow s3:*` auf allen Buckets, während Gruppe B eine Richtlinie mit `Deny s3:DeleteObject` auf `arn:aws:s3:::agency-campaign-data/*` enthält. Kann der Benutzer Objekte in `agency-campaign-data` löschen?
**Nein.** Bei der Auswertung von AWS-IAM-Richtlinien überstimmt ein **explizites Deny IMMER jedes explizite Allow**, unabhängig davon, welche Richtlinie oder Gruppe das Allow gewährt hat.
:::

:::warning Typische IAM-Prüfungsfallen
- **Zugriffsschlüssel auf EC2-Instanzen oder im Code ablegen**: Hängen Sie eine **IAM-Rolle** an, damit AWS automatisch kurzlebige temporäre Zugangsdaten bereitstellt.
- **Für jeden Mitarbeitenden doppelte IAM-Benutzer in jedem Konto anlegen**: Nutzen Sie **AWS IAM Identity Center** für zentrales SSO über alle Konten.
- **Secrets Manager mit KMS verwechseln**: **AWS KMS** verwaltet Verschlüsselungsschlüssel; **AWS Secrets Manager** speichert Geheimnisse und unterstützt konfigurierte Rotation für Zugangsdaten.
:::

:::exam-lens CLF-C02 Domain 2 (clf-2.3) Prüfpunkte
- Schützen Sie den **Root-Benutzer** (MFA aktiv, keine Zugriffsschlüssel, nur Root-Aufgaben).
- Bevorzugen Sie **temporäre Zugangsdaten** (**IAM-Rollen** für EC2/Lambda/Cross-Account; **IAM Identity Center** für Mitarbeiter-SSO).
- Merken Sie sich die Auswertungsreihenfolge: **Standardmäßig implizites Deny -> explizites Allow -> explizites Deny gewinnt IMMER**.
- Wählen Sie **AWS Secrets Manager**, wenn nach dem Speichern und **automatischen Rotieren** von Datenbankpasswörtern oder API-Geheimnissen gefragt wird.
:::


## Identitätsrichtlinien, Ressourcenrichtlinien und Rollen-Trust vergleichen

Eine identitätsbasierte Richtlinie hängt an einem IAM-Benutzer, einer Gruppe oder einer Rolle und beschreibt, was diese Identität anfordern darf. Eine ressourcenbasierte Richtlinie hängt an einer Ressource wie einem S3-Bucket und beschreibt, welcher Principal welche Aktionen ausführen darf. Eine IAM-Rolle hat außerdem eine Trust Policy: Diese Ressourcenrichtlinie legt fest, welcher Principal `sts:AssumeRole` aufrufen darf. Die Trust Policy ist nicht die Berechtigungsrichtlinie der Rolle. Eine Rolle braucht erst einen erlaubten Vertrauenspfad für temporäre Zugangsdaten und dann die Berechtigungen für die Dienstaktion.

Eine Bucket-Policy ist eine an den Bucket angehängte ressourcenbasierte Richtlinie. Diese fiktive Richtlinie im selben Konto erlaubt der Rolle das Lesen des Eingabeobjekts und verweigert S3-Anfragen ohne TLS an den Bucket und seine Objekte. Die Leseerlaubnis entfernt keinen Zugriff aus einer anderen Richtlinie. Ein passendes explizites Deny überstimmt ein Allow.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DenyRequestsWithoutTLS",
      "Effect": "Deny",
      "Principal": "*",
      "Action": "s3:*",
      "Resource": [
        "arn:aws:s3:::agency-campaign-data",
        "arn:aws:s3:::agency-campaign-data/*"
      ],
      "Condition": { "Bool": { "aws:SecureTransport": "false" } }
    },
    {
      "Sid": "AllowReportRoleReadInput",
      "Effect": "Allow",
      "Principal": { "AWS": "arn:aws:iam::111122223333:role/reporting_lambda_role" },
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv"
    }
  ]
}
```

Die Berichtsfunktion läuft im selben Konto wie beide Beispiel-Buckets. Die Identitätsrichtlinie ihrer Rolle erlaubt `s3:GetObject` auf dem Eingabeschlüssel und `s3:PutObject` auf dem Berichtsschlüssel. Sie hat kein `s3:ListBucket`, kein Löschen und keinen Platzhalterzugriff. Eine Bucket-Policy kann eine ressourcenseitige Einschränkung oder ein explizites Deny ergänzen, aber ein zusätzliches Allow macht das Gesamtdesign nicht nach dem Minimalprinzip sicher, wenn eine andere Richtlinie breiteren Zugriff gewährt. In einem kontoübergreifenden Design müssen beide Seiten berücksichtigt werden. In jedem Fall überstimmt ein passendes explizites Deny jedes Allow.

Eine typische Trust Policy für diese Funktion nennt nur den Lambda-Dienstprincipal und enthält keine Schlüssel oder Passwörter:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": { "Service": "lambda.amazonaws.com" },
      "Action": "sts:AssumeRole"
    }
  ]
}
```

Die Berechtigungsrichtlinie der Rolle bleibt die zuvor gezeigte Zwei-Objekt-Richtlinie. Die Trust-Anweisung beantwortet „Wer darf diese Rolle annehmen?“, die Aussagen zu `s3:GetObject` und `s3:PutObject` beantworten „Was darf die angenommene Rolle tun?“. Der Bereitstellungsverantwortliche sollte Ausführungsrolle und Trust-Principal prüfen, bevor er S3-Rechte untersucht. Eine Rolle, die nicht angenommen werden kann, scheitert noch vor ihren S3-Berechtigungen.

Prüfen Sie Rolle, angehängte verwaltete Richtlinien und Ressourcenrichtlinie getrennt im Lesemodus. Das Rollendokument zeigt die Vertrauensbeziehung; angehängte und Inline-Richtlinien zeigen die Berechtigungen der Rolle. Die S3-Bucket-Policy ist die Ressourcensicht. Vergleichen Sie exakte Aktionen und ARNs: `s3:ListBucket` gilt für den Bucket-ARN, während `s3:GetObject`, `s3:PutObject` und `s3:DeleteObject` für Objekt-ARNs gelten. Eine Richtlinie kann syntaktisch gültiges JSON sein und dennoch zu weit gefasst sein oder auf den falschen ARN zeigen.

Für Mitarbeitende weisen Permission Sets von IAM Identity Center Kontozugriffe über Rollen zu und unterstützen zentrale Föderation. Ein Permission Set ist nicht dasselbe wie eine Workload-Ausführungsrolle. Wählen Sie Permission Sets nach der Aufgabe einer Person und nutzen Sie Workload-Rollen für EC2, Lambda oder andere Dienste mit temporären Zugangsdaten. Entfernen Sie beim Offboarding eines Dienstleisters die Zuweisungen und beenden Sie aktive Sitzungen gemäß dem dokumentierten Widerrufsverfahren. Verlassen Sie sich nicht allein darauf, den Benutzer im vorgelagerten Identitätsanbieter zu deaktivieren.

Der Credential Report eignet sich für die Inventur von IAM-Benutzerpasswörtern und Zugriffsschlüsseln, ersetzt aber weder die Prüfung von IAM-Identity-Center-Zuweisungen noch von Rollen-Trust oder S3-Bucket-Policies. Prüfen Sie seinen Zeitstempel, bevor Sie ihn als Nachweis einer aktuellen Änderung werten. Speichern Sie ihn nur an einem freigegebenen Audit-Ort und legen Sie niemals geheime Werte oder aktive Schlüssel in einer Lektion, einem Terminal-Fixture oder einem Ticket ab.
