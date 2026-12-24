---
id: clf-l-4.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.2]
lang: de
title: "AWS-Abrechnungskontrolle: schätzen, warnen, analysieren und zuordnen"
summary: "Wählen Sie Pricing Calculator für die Planung, Budgets für Schwellenwerte, Cost Explorer für Analysen und aktivierte Kostenzuordnungs-Tags für die Weiterverrechnung über Konten hinweg."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-managing-costs.html
    title: "Managing your costs with AWS Budgets (AWS documentation)"
    checked: 2026-12-24
    expect: ["actual", "forecasted", "budgeted amount"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/ce-what-is.html
    title: "Analyzing your costs and usage with AWS Cost Explorer (AWS documentation)"
    checked: 2026-12-24
    expect: ["view and analyze your costs and usage", "forecasted costs"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/pricing-calculator.html
    title: "Generating estimates with Pricing Calculator (AWS documentation)"
    checked: 2026-12-24
    expect: ["estimate your planned cloud costs", "purchase commitments"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-controls.html
    title: "Configuring budget actions (AWS documentation)"
    checked: 2026-12-24
    expect: ["run an action on your behalf", "manual approval"]
  - url: https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/activating-tags.html
    title: "Activating user-defined cost allocation tags (AWS documentation)"
    checked: 2026-12-24
    expect: ["management account", "up to 24 hours"]
  - url: https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/consolidated-billing.html
    title: "Consolidated billing for AWS Organizations (AWS documentation)"
    checked: 2026-12-24
    expect: ["consolidated billing"]
  - url: https://docs.aws.amazon.com/hands-on/latest/control-your-costs-free-tier-budgets/control-your-costs-free-tier-budgets.html
    title: "Control Your AWS Costs (AWS tutorial)"
    checked: 2026-12-24
    expect: ["Monthly cost budget", "budgeted amount"]
  - url: https://aws.amazon.com/terms/
    title: "AWS Site Terms"
    checked: 2026-12-24
    expect: ["CC-BY-SA-4.0"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["billing", "budget", "cost management"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/budgets/describe-budget.html
    title: "AWS CLI reference: describe-budget"
    checked: 2026-12-24
    expect: ["--account-id", "--budget-name"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Kostenüberraschung bei einem Forschungsstipendium
Eine Universität führt dreißig AWS-Mitgliedskonten für getrennte Forschungsstipendien. Nach einem langen Wochenende bemerkt ein Labor, dass ein GPU-Experiment länger als geplant lief. Die Finanzabteilung muss einen geplanten Ersatz schätzen, das Labor vor einer Überschreitung warnen, die Monatsrechnung erklären und Ausgaben nach Stipendium zuordnen. Jede Frage erfordert ein anderes Werkzeug. In dieser Lektion erfolgt nur eine Leseprüfung und ein sicherer Trainings-Walkthrough; es werden keine echten Budgets angelegt oder Abrechnungseinstellungen geändert.
:::

## In jeder Abrechnungsphase das richtige Werkzeug nutzen

| Frage im Ticket | Werkzeug | Was es liefert | Was es nicht tut |
|---|---|---|---|
| „Was könnte diese geplante Architektur kosten?“ | **AWS Pricing Calculator** | Modellierte Schätzung aus gewählten Diensten, Regionen, Nutzung, Rabatten und Kaufannahmen. | Zeigt weder die echte Kontorechnung noch garantiert es reale Nutzung. |
| „Nähern sich tatsächliche oder prognostizierte Kosten unserem Schwellenwert?“ | **AWS Budgets** | Schwellenwerte für Kosten, Nutzung, Reservierungen und Savings Plans mit Warnungen und optionalen Aktionen. | Ein Budget ist kein harter Ausgabendeckel. Eine Warnung kann eintreffen, während weiterer Verbrauch anfällt. |
| „Welches Konto, welcher Dienst, welche Region oder welches Tag hat die Änderung im Vormonat verursacht?“ | **AWS Cost Explorer** | Interaktive Ansichten, Filter, Gruppierungen, Trends und Prognosen zu Kosten und Nutzung. | Sendet keine Budget-Schwellenwertwarnungen. |
| „Welche detaillierten Einzelposten stützen die Weiterverrechnung?“ | **AWS Cost and Usage Report (CUR) oder Data Exports** | Detaillierte Abrechnungs- und Nutzungsdaten für Berichte und Analysen. | Ersetzt weder das Anlegen eines Budgets noch die Wahl eines Schwellenwerts. |
| „Wie werden Konten gruppiert und abgerechnet?“ | **AWS Organizations** | Mitgliedskonten, OUs, konsolidierte Abrechnung und Richtlinienschranken. | Konsolidierte Abrechnung führt Ressourcen oder Berechtigungen nicht zusammen. |
| „Welchem Stipendium gehört der Kostenanteil einer Ressource?“ | **Kostenzuordnungs-Tags oder Konto-Tags** | Aktivierte Kostendimensionen zum Gruppieren berechtigter Abrechnungsdaten. | Ein normales Ressourcen-Tag ist nicht automatisch eine aktive Kostendimension. |

Nutzen Sie Pricing Calculator vor einem Änderungsantrag, Budgets während der laufenden Nutzung, Cost Explorer nach Aktualisierung der Abrechnungsdaten und CUR bzw. Data Exports für feingranulare Finanzberichte.

## Vor dem Bereitstellen schätzen

Das Labor beantragt einen Ersatz-Compute-Cluster samt Datenbank, Speicher und ausgehender Datenübertragung. Die Schätzung hält Region, Instanzfamilie und -anzahl, erwartete Stunden, Speichervolumen, Datenübertragung sowie geplante Savings-Plan- oder Reserved-Instance-Abdeckung fest. Ein Schätzlink samt Eingangsannahmen wird dem Architekturticket beigefügt. Ein zweiter Prüfer kontrolliert, ob jeder benötigte Dienst enthalten ist und ob die Laufzeit- oder Verpflichtungsannahmen dem Vorschlag entsprechen.

Eine Schätzung ist ein Modell, keine Rechnung. Die Nutzung kann von der Prognose abweichen, Preise und Rabatte können sich ändern, und eine modellierte Architektur kann Datenverkehr, Support oder Softwarekosten auslassen. Ändern Sie zum Vergleich von Alternativen jeweils nur eine Annahme: eine kleinere Instanz, ein kürzeres Betriebszeitfenster, eine andere Speicherklasse oder eine Compute-Verpflichtung. Wirkt eine Option nur deshalb günstiger, weil Datenbank-I/O oder ausgehender Internetverkehr vergessen wurden, ist der Vorschlag unvollständig. Bewahren Sie Link und Annahmentabelle auf, um später einen Cost-Explorer-Bericht im selben Umfang zu vergleichen.

## Ein Budget als Warnkontrolle konfigurieren

Das offizielle Tutorial zeigt den Pfad **Use a template (simplified)** und die Vorlage **Monthly cost budget**. Unten können Sie die echten Steuerelemente prüfen, ohne ein Formular abzusenden. Die Demonstrationswerte und die E-Mail-Adresse stammen aus dem Quellbild und sind rein illustrativ. Kopieren Sie sie nicht in ein echtes AWS-Konto. Der Standardwert **$100.00** ist kein Ausgabenlimit, kein Stipendienlimit und keine Ausgabengenehmigung. Der Screenshot zeigt Warnungen bei 85 % real, 100 % real und 100 % prognostiziert.

Der Trainings-Walkthrough hebt jedes Steuerelement einzeln hervor: zuerst den vereinfachten Vorlagenpfad, dann die Monatskosten-Vorlage, danach das Betragsfeld und schließlich die Warnübersicht. Die Anleitung endet beim Lesen des Formulars. In einer echten Organisation müsste ein autorisierter Abrechnungsadministrator Geltungsbereich, Empfänger, Kostenfilter, Schwellenwerte und eventuelle Aktionen vor dem Speichern freigeben.

```oca-walkthrough
{
  "id": "clf-l-4-2-monthly-budget-template",
  "mode": "screen",
  "platform": "AWS Billing and Cost Management: AWS Budgets",
  "title": "Eine Monatskosten-Budgetvorlage lesen, ohne sie abzusenden",
  "trademark": "Die Screenshots stammen aus dem offiziellen AWS-Tutorial Control Your AWS Costs. Zuschnitte entfernen die Konsolenkopfzeile sowie Herstellermarken und werden unter CC BY-SA 4.0 angepasst. Copyright Amazon Web Services. AWS und AWS Budgets sind Marken von Amazon.com, Inc. oder seinen verbundenen Unternehmen. OpenCert Academy ist unabhängig von AWS.",
  "steps": [
    {
      "label": "Den vereinfachten Vorlagenpfad prüfen",
      "img": "/static/course/clf-c02/budget-template-type.webp",
      "alt": "Budgeteinrichtung mit ausgewählter Option Use a template simplified",
      "hotspots": [{"x": 2.31, "y": 13.55, "w": 47.06, "h": 17.29}],
      "note": "Lesen Sie die ausgewählte Option Use a template (simplified). Dieser Walkthrough ist rein visuell und erstellt oder speichert kein Budget."
    },
    {
      "label": "Monthly cost budget finden",
      "img": "/static/course/clf-c02/budget-template-type.webp",
      "alt": "Vorlage Monthly cost budget unter den AWS-Budgetvorlagen ausgewählt",
      "hotspots": [{"x": 50.63, "y": 58.64, "w": 47.06, "h": 17.52}],
      "note": "Die Vorlage Monthly cost budget dient einem wiederkehrenden monatlichen Kostenziel. Die Auswahl im Bild löst keine Kontoaktion aus."
    },
    {
      "label": "Das Betragsfeld lesen",
      "img": "/static/course/clf-c02/budget-template-alerts.webp",
      "alt": "Budgetbetragsfeld mit dem illustrativen Wert 100.00",
      "hotspots": [{"x": 2.31, "y": 40.84, "w": 62.71, "h": 6.30}],
      "note": "Der angezeigte Wert 100.00 ist ein Beispielwert aus dem Tutorial. Er ist kein Deckel und autorisiert keine Ausgaben."
    },
    {
      "label": "Standard-Warnschwellen prüfen",
      "img": "/static/course/clf-c02/budget-template-alerts.webp",
      "alt": "Informationsübersicht mit realen und prognostizierten Warnschwellen",
      "hotspots": [{"x": 2.42, "y": 82.63, "w": 95.06, "h": 13.74}],
      "note": "Die Vorlagenübersicht zeigt reale Kosten bei 85 % und 100 % sowie prognostizierte Kosten bei 100 %. Eine Benachrichtigung ist kein harter Ausgabenstopp."
    }
  ]
}
```

### Eine Warnung setzen und die Produktionsgrenze explizit halten

Für ein genehmigtes Forschungsstipendium könnte die Finanzabteilung eine reale Kostenwarnung bei 70 % des Monatsziels und eine Prognosewarnung bei 90 % prüfen. Diese Schwellenwerte sind Richtlinienentscheidungen, keine allgemeinen AWS-Standards. Eine Prognose erfordert ausreichende historische Nutzungsdaten und kann sich ändern, sobald neuer Verbrauch eintrifft. Budgetdaten stehen nicht verzögerungsfrei bereit, sodass Kosten vor oder nach einer Schwellenwertmeldung weiter auflaufen können. Ein Projekt kann optional eine Budget-Aktion konfigurieren, diese erfordert jedoch eine IAM-Rolle, ein genaues Ziel und eine bewusste Richtlinienfreigabe. Manche Aktionen setzen eine einschränkende IAM-Policy oder greifen auf ausgewählte EC2- oder RDS-Ressourcen zu; sie gehören nicht beiläufig in ein Trainingsbeispiel.

Prüfen Sie vor der Freigabe den Geltungsbereich von Zahlungs- oder Einzelkonto, Stipendienfilter, E-Mail-Abonnement und Schwellentyp. Eine positive Abnahmeprüfung bestätigt, dass Geltungsbereich und Empfänger des gespeicherten Budgets mit dem unterschriebenen Änderungsticket übereinstimmen und die Konsole Kostentyp sowie Zeitraum richtig anzeigt. Als Negativprüfung suchen Sie in Cost Explorer nach demselben Stipendium und stellen sicher, dass ein nicht aktiviertes Tag nicht irrtümlich als gültige Kostenzuordnungsdimension behandelt wird. Stimmt der Empfänger nicht oder umfasst das Budget alle Konten statt eines einzelnen Stipendiums, stoppen Sie und korrigieren das Design vor jedem Speichern.

## Das gespeicherte Budget zurücklesen

In einem autorisierten Trainingskonto prüft die folgende Leseabfrage das benannte Budget und meldet Zeitraum sowie Betrag. Konto-ID und Antwort sind Fixtures. Der Schwellenwert von **$2,000** (`"Amount": "2000"`) in diesem CLI-Beispiel ist bewusst getrennt vom illustrativen **$100.00**-Screenshot der obigen Vorlage. Prüfen Sie Filter und Benachrichtigungen separat.

```bash
aws budgets describe-budget \
  --account-id 111122223333 \
  --budget-name research-training-monthly \
  --query 'Budget.{Name:BudgetName,Limit:BudgetLimit,Period:TimeUnit}' \
  --output json
```

```json
{
  "Name": "research-training-monthly",
  "Limit": {"Amount": "2000", "Unit": "USD"},
  "Period": "MONTHLY"
}
```

## Ausgaben analysieren und über Konten zuordnen

Nach Aktualisierung der Monatsdaten gruppiert die Universität Cost Explorer nach Dienst und verknüpftem Konto und filtert nach dem Forschungs-Tag. Sie vergleicht den aktuellen mit dem vorherigen Monat, prüft die Datumsgranularität und klärt, ob der GPU-Anstieg aus einem geplanten Experiment oder einem vergessenen Worker stammte. Cost Explorer unterstützt visuelle Analysen und Prognosen; für detaillierte Einzelposten nutzt die Finanzabteilung CUR oder Data Exports sowie bei Bedarf einen eigenen Athena-Bericht. Bewahren Sie Filter und Datumsbereich auf, damit andere Prüfer das Ergebnis nachvollziehen können.

In AWS Organizations steuert das Verwaltungskonto die konsolidierte Abrechnung und kann die Kosten der Mitgliedskonten einsehen. Konten bleiben jedoch eigenständige Sicherheits- und Ressourcengrenzen, selbst bei konsolidierter Zahlung. Die Organisation kann Konten in Organisationseinheiten (OUs) gliedern und Service Control Policies (SCPs) als maximale Berechtigungsschranken einsetzen; eine SCP ist jedoch weder eine Rechnung noch ein Tag. Behaupten Sie nicht, dass das Taggen einer OU einzelne Ressourcenkosten automatisch nach Projekt aufteilt.

Bei benutzerdefinierten Kostenzuordnungs-Tags bringen Teams zuerst einheitliche Schlüssel wie `grant-id` und `project` auf unterstützten Ressourcen an. Anschließend aktiviert das Verwaltungskonto der Organisation genau diese Tag-Schlüssel in Billing and Cost Management. Ein eigenständiges Konto aktiviert seine Tags selbst. Mitgliedskonten einer Organisation aktivieren organisationsweite Ressourcen-Tags nicht aus der eigenen Abrechnungsansicht. Ein Schlüssel kann nach dem Taggen etwas Zeit bis zum Erscheinen benötigen, und Kostenberichte können nach der Aktivierung bis zu 24 Stunden für eine weitere Datenaktualisierung brauchen. Beachten Sie Groß- und Kleinschreibung: `GrantId` und `grantid` sind verschiedene Schlüssel. Konto-Tags bilden eine eigene Kostenzuordnungsdimension für Kosten, die sich nicht sauber an einzelne Ressourcen-Tags koppeln lassen.

Eine Tag-Aktivierung schreibt alte Rechnungen nicht rückwirkend um. Bringt das Labor `grant-id=marine-2026` am Montag an, aktiviert den Schlüssel später und prüft am Dienstag den Bericht, fehlen aktuelle Kosten möglicherweise noch bis zur nächsten Aktualisierung. Der Verantwortliche sollte den aktiven Status prüfen und die nächste Datenaktualisierung abwarten. Für frühere Monate nutzen Sie eine dokumentierte Zuordnungstabelle oder die Kontodimension; die Aktivierung füllt keine historischen Zeilen rückwirkend auf.

## Das richtige Kostenwerkzeug vorhersagen und prüfen

:::predict Ein Team hat drei Anfragen: einen geplanten Aurora-Einsatz schätzen, die Finanzabteilung bei Überschreiten einer Stipendienschwelle durch reale oder prognostizierte Kosten informieren und erklären, welches Konto und welcher Dienst den Anstieg im Vormonat ausgelöst haben. Welche AWS-Werkzeuge passen?
Nutzen Sie AWS Pricing Calculator für die Kostenschätzung der geplanten Architektur, AWS Budgets für Schwellenwertbenachrichtigungen zu realen oder prognostizierten Kosten und Cost Explorer für historische Kosten- und Nutzungsanalysen. CUR oder Data Exports liefern detaillierte Zeilen für separate Finanzberichte. Eine Budgetwarnung stoppt den Verbrauch nicht automatisch.
:::

:::warning Eine Budgetwarnung ist kein harter Ausgabendeckel
AWS Budgets kann benachrichtigen und unterstützte Aktionen ausführen, doch AWS-Nutzung und Kosten können nach einer Benachrichtigung weiterlaufen. Ein Schwellenwert von `$100` in einem Tutorial-Bild reserviert kein Geld und sperrt keinen Dienst. Behandeln Sie ein Budget als Überwachungskontrolle und prüfen Sie jede automatisierte Aktion getrennt nach Umfang, Ziel, Rolle, Freigabe und Rollback.
:::

:::exam-lens CLF-C02 Lernziel clf-4.2: Abrechnungs- und Kostenwerkzeuge unterscheiden
Pricing Calculator schätzt geplante Nutzung vor der Bereitstellung. Budgets vergleicht reale oder prognostizierte Werte mit Schwellenwerten und unterstützt konfigurierte Aktionen. Cost Explorer analysiert historische Nutzung und Trends. CUR oder Data Exports liefern detaillierte Datensätze. Organizations gruppiert Konten und konsolidiert die Abrechnung; Kostenzuordnungs-Tags müssen im zuständigen Abrechnungsbereich aktiviert werden.
:::

### Screenshot-Nachweis und Quelle

Die Screenshots sind Zuschnitte aus dem offiziellen [AWS-Tutorial Control Your AWS Costs](https://docs.aws.amazon.com/hands-on/latest/control-your-costs-free-tier-budgets/control-your-costs-free-tier-budgets.html) auf Basis des Originalbildes [name-cost-budget.png](https://docs.aws.amazon.com/images/hands-on/latest/control-your-costs-free-tier-budgets/images/name-cost-budget.png). Die Zuschnitte entfernen Konsolenkopfzeile und Herstellermarken ohne Veränderung der Steuerelemente. Copyright Amazon Web Services. Angepasst unter der [Creative Commons Attribution-ShareAlike 4.0 International License](https://creativecommons.org/licenses/by-sa/4.0/) gemäß den [AWS Site Terms](https://aws.amazon.com/terms/). AWS und AWS Budgets sind Marken von Amazon.com, Inc. oder seinen verbundenen Unternehmen. OpenCert Academy ist unabhängig von AWS.
