---
id: cissp-l-2.5
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-2.5
lang: de
title: Angemessene Aufbewahrung von Assets, End of Life und End of Support sicherstellen
summary: Aufbewahrungspläne und Maßnahmen, wenn Hardware und Software das End of Life oder End of Support erreichen.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/88/r1/final
  title: SP 800-88 Rev. 1, Guidelines for Media Sanitization (NIST)
  checked: 2026-11-23
  expect:
  - media sanitization
- url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
  title: SP 800-40 Rev. 4, Guide to Enterprise Patch Management Planning (NIST)
  checked: 2026-11-23
  expect:
  - patch management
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
Eine Bezirksverwaltung betreibt ein Genehmigungssystem auf einem Serverbetriebssystem, dessen Hersteller den Support vor zwei Jahren eingestellt hat. Laut dem Anwendungsanbieter würde ein Upgrade mehr kosten als das Jahresbudget der Abteilung. Daher belässt das IT-Team den Server in einem isolierten VLAN und hofft auf das Beste. Unabhängig davon möchte ein Aktenverwalter Papierakten zu Genehmigungen, die älter als fünf Jahre sind, schreddern, um Platz zu sparen. Das Landesarchivgesetz schreibt jedoch vor, dass bestimmte Genehmigungen dreißig Jahre lang aufbewahrt werden müssen, und Steuerprüfungen können sieben Jahre zurückreichen. Der Sicherheitsmanager wird gebeten, eine Richtlinie für Aufbewahrung und Lebenszyklus zu erstellen, die sowohl Datensätze als auch Hardware und Software am Ende ihrer Lebensdauer abdeckt.
:::

## Was Sie wissen müssen

### Zwei Bedeutungen von Aufbewahrung und eine von Lebensdauer

Dieses Thema verbindet drei Konzepte:

1. **Datenaufbewahrung (Data Retention)**: wie lange Informationen aufbewahrt werden müssen oder dürfen.
2. **Asset-Aufbewahrung (Asset Retention)**: wie lange Hardware und Software im Einsatz bleiben und unterstützt werden.
3. **End of Life (EOL) und End of Support (EOS)**: der Zeitpunkt, zu dem ein Hersteller den Verkauf, die Aktualisierung oder das Patchen eines Produkts einstellt.

### Aufbewahrung von Informationen

Aufbewahrungsfristen werden durch folgende Faktoren bestimmt:

- **Gesetze und Vorschriften**: Steuer-, Arbeits-, Gesundheits-, Finanz-, Geldwäsche- und Branchenvorschriften, die Mindestfristen festlegen.
- **Datenschutzrecht**: Personenbezogene Daten dürfen nicht länger als für ihren Zweck erforderlich aufbewahrt werden, was eine Höchstfrist festlegt.
- **Verträge**: Bedingungen von Kunden oder Partnern.
- **Geschäftlicher Bedarf**: betrieblicher und historischer Nutzen.
- **Rechtsstreitigkeiten**: Aufbewahrungspflichten bei Rechtsstreitigkeiten (Legal Holds) setzen die reguläre Vernichtung außer Kraft.

Das Ergebnis ist ein **Aufbewahrungsplan (Retention Schedule)**: Für jeden Datensatztyp werden eine Frist, ein Auslöser (z. B. der Abschluss eines Falls oder das Ende eines Beschäftigungsverhältnisses), eine Speicherregel und eine Entsorgungsmethode festgelegt. Pläne werden von der Rechtsabteilung und dem Fachverantwortlichen genehmigt, regelmäßig überprüft und auch auf Backups und Archive angewendet.

Sowohl eine zu kurze als auch eine zu lange Aufbewahrung birgt Risiken. Eine vorzeitige Löschung kann gesetzliche Pflichten verletzen oder Beweismittel vernichten. Eine zu lange Aufbewahrung erhöht die Auswirkungen von Datenschutzverletzungen und die Kosten für Beweissicherungsverfahren (Discovery).

### Akten- und Schriftgutverwaltung (Records Management)

Aufzeichnungen (Records) sind Informationen, die als Nachweis einer Aktivität aufbewahrt werden. Das Records Management definiert Standards für Erstellung, Klassifizierung, Speicherung, Abruf, Aufbewahrung und Aussonderung. Die Sicherheit unterstützt die Integrität (Aufzeichnungen können nicht verändert werden), die Verfügbarkeit über die gesamte Aufbewahrungsfrist hinweg sowie die Vertraulichkeit.

Lange Aufbewahrungsfristen werfen technische Probleme auf. Speichermedien altern, Dateiformate veralten, und kryptografische Schlüssel müssen weiterhin verfügbar bleiben. Planen Sie eine regelmäßige Migration auf aktuelle Medien und Formate, eine Schlüsselarchivierung sowie Lesbarkeitstests ein.

### Backups und Archive

Backups dienen der Wiederherstellung. Archive dienen der langfristigen Aufbewahrung. Eine Vermischung beider Konzepte verursacht Probleme. Die Aufbewahrung von Backups sollte den Wiederherstellungsanforderungen und gesetzlichen Vorgaben entsprechen. Wo Gesetze die Löschung personenbezogener Daten vorschreiben, dokumentieren Sie, wie Backups ablaufen und wie wiederhergestellte Daten erneut bereinigt werden.

### End of Life und End of Support

| Begriff | Bedeutung | Risiko |
|---|---|---|
| End of Sale | Hersteller stellt den Verkauf des Produkts ein | Ersatzteile werden schwerer beschaffbar |
| End of Life | Hersteller stellt die Weiterentwicklung des Produkts ein | Keine neuen Funktionen |
| End of Support oder End of Service | Hersteller stellt Patches und Hilfeleistung ein | Neue Schwachstellen bleiben offen, Compliance kann scheitern |
| Extended Support | Kostenpflichtige Fortführung von Patches | Teuer, verschafft aber Zeit |

Nicht unterstützte Software kann nicht gepatcht werden, sodass jede neue Schwachstelle dauerhaft bestehen bleibt. Auditoren und Kartenorganisationen werten nicht unterstützte Systeme häufig als Feststellung (Finding). Hardware am End of Life fällt mit höherer Wahrscheinlichkeit aus, und Ersatzteile sind unter Umständen nicht mehr verfügbar.

### Umgang mit EOL und EOS

- Verfolgen Sie Lebenszyklusdaten für jedes Asset im Inventar.
- Planen Sie den Austausch vor Ablauf des Supports und budgetieren Sie diesen.
- Wenn ein Austausch nicht möglich ist, setzen Sie kompensierende Kontrollen ein: Netzwerkisolierung, strikte Zugriffskontrolle, Application Allow-Listing, virtuelles Patchen mit einem Intrusion Prevention System, verstärktes Monitoring sowie eine dokumentierte Risikoakzeptanz mit Enddatum.
- Berücksichtigen Sie bei der Beschaffung die Support-Dauer. Verlangen Sie von Lieferanten Zusagen zum Lebenszyklus.
- Ziehen Sie Open-Source- und Cloud-Dienste in Betracht, die Lebenszykluspflichten auf den Anbieter verlagern, und berücksichtigen Sie dabei neue Abhängigkeiten.

### Sichere Entsorgung am End of Life

Wenn Assets außer Betrieb genommen werden, bereinigen oder vernichten Sie datentragende Medien, entfernen Sie Lizenzen, aktualisieren Sie das Inventar, widerrufen Sie gerätebezogene Zertifikate und Zugangsdaten und führen Sie Nachweise. Wiederaufbereitung, Spende und Weiterverkauf erfordern eine besonders gründliche Medienbereinigung.

### Aspekte der digitalen Langzeitarchivierung

Schützen Sie Aufzeichnungen, die Jahrzehnte überdauern müssen, vor Bit Rot durch Prüfsummen und regelmäßige Überprüfungen, dokumentieren Sie Formate und speichern Sie Kopien an getrennten Standorten. Kryptografische Algorithmen können mit der Zeit schwächer werden, sodass signierte Aufzeichnungen möglicherweise neu signiert oder mit Zeitstempeln versehen werden müssen.

## So funktioniert es in der Praxis

### Erstellung des Aufbewahrungsplans für den Bezirk

| Datensatztyp | Mindestaufbewahrung | Auslöser | Höchstfrist / Entsorgung | Grundlage |
|---|---|---|---|---|
| Baugenehmigungsakte | 30 Jahre | Abschluss der Genehmigung | Übergabe an Landesarchiv | Landesarchivgesetz |
| Zahlungsdaten von Antragstellern | 7 Jahre | Transaktionsdatum | Sichere Löschung | Steuerprüfungszeitraum |
| Beschwerde-E-Mails von Bürgern | 3 Jahre | Fallabschluss | Löschung | Richtlinie, Datenschutzgrenze |
| Sicherheitsprotokolle | 1 Jahr online, 3 Jahre Archiv | Protokolldatum | Löschung | Richtlinie und Auditanforderungen |
| Personalakten | 7 Jahre | Beendigung | Sichere Löschung | Arbeitsrecht |

Der Vernichtungsplan des Aktenverwalters wird anhand dieser Tabelle geprüft, bevor etwas zerstört wird. Zuvor läuft eine Prüfung auf Legal Holds.

### Umgang mit dem nicht unterstützten Server

1. Fakten erfassen: Betriebssystem seit 2024 ohne Support, Anwendungsabhängigkeit, Kosten des Upgrades.
2. Risiko bewerten: Der Server enthält personenbezogene Daten von Antragstellern, hat intern einen exponierten Administrationsport und kann nicht gepatcht werden.
3. Behandlung festlegen: Austausch innerhalb von 12 Monaten, bis dahin Einsatz kompensierender Kontrollen.

```
Nachweis zur Risikoakzeptanz
System:         Genehmigungsserver PERM-01
Problem:        Betriebssystem seit 2024-10-31 ohne Support (End of Support)
Auswirkung:     Mittel bis hoch (Antragsdaten, öffentlicher Dienst)
Kompensierend:  Isoliertes VLAN, Allow-List für 3 Client-Hosts,
                Host-Intrusion-Prevention, tägliches Backup monatlich getestet,
                Monitoring von Admin-Anmeldungen
Eigentümer:     Director of Planning
Genehmigt von:  CIO und Risikoausschuss
Ablaufdatum:    2027-10-31; Ersatzprojekt im Budget FY27 finanziert
```

Der Nachweis enthält einen Eigentümer, eine Frist und kompensierende Kontrollen, wodurch ein ungesteuertes Problem zu einem gesteuerten Risiko wird.

### Verfolgung von Lebenszyklusdaten

Ein Inventarfeld für das Support-Enddatum ermöglicht einen Bericht über Assets, deren Support in den nächsten 12, 24 und 36 Monaten ausläuft. Die Finanzabteilung erhält diesen Bericht für die Budgetplanung.

:::predict Nachweis: Der Herstellersupport für einen Server endet nächstes Quartal. Der Ersatz verzögert sich, und ein kritischer Patch ist verfügbar. Was sollte der Anlagenverantwortliche jetzt tun?
Den kritischen Patch auf einem repräsentativen System prüfen und testen und anschließend die Bereitstellung mit einem Rücksetzplan einplanen. Während sich der Ersatz verzögert, sollte der Anlagenverantwortliche die Supportfrist, den zuständigen Genehmiger, kompensierende Kontrollen und einen mit Datum versehenen Ausmusterungsplan dokumentieren. Eine bloße Isolation stellt den Herstellersupport nicht wieder her und macht eine undokumentierte Ausnahme nicht vertretbar.
:::

### Durchgearbeitetes Beispiel: Die Entscheidung anwenden

Das Supportende und die Patchgefährdung dokumentieren, den Dienstverantwortlichen benennen und eine zeitlich begrenzte Risikentscheidung festlegen. Der Verantwortliche sollte den Patch auf einem repräsentativen System prüfen, die Bereitstellung einplanen und einen getesteten Rücksetzweg vorhalten. Kann der Ersatz nicht vor Supportende eintreffen, sind Geschäftsbedarf, kompensierende Kontrollen, zuständiger Genehmiger und ein verbindlicher Ausmusterungstermin zu dokumentieren. Die Netzwerkerreichbarkeit auf erforderliche Gegenstellen beschränken, unnötige Dienste entfernen, Verwaltungszugriffe prüfen und die Überwachung während der Ausnahme verstärken. Diese Kontrollen verringern die Gefährdung, stellen aber den Herstellersupport nicht wieder her. Der Einkauf sollte den Ersatztermin früh genug erfahren, um Budget und Migrationskapazität bereitzustellen. Das Anlagenverzeichnis sollte die Ausnahme mit Gerätekennung, Softwareversion, Patchstatus, Supportfrist und Änderungsdatensatz verknüpfen. Nach der Bereitstellung prüft der Betrieb den Dienstzustand und bestätigt die gemeldete Version. Bei der Ausmusterung verifiziert das Team die Datenmigration, entfernt die Anlage aus Überwachungs- und Identitätssystemen und bereinigt die Datenträger nach dem genehmigten Verfahren der Organisation. Eine Ausnahme ohne Verantwortlichen oder Ablaufdatum ist kein Lebenszyklusplan.



```oca-lab
{
  "id": "cissp-branch-2-5-md",
  "type": "branch",
  "title": "Die Ausnahme für den Server ohne Support begrenzen",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Der Ersatzserver verspätet sich, und der Support für das aktuelle System endet nächstes Quartal. Was gehört in die Ausnahme?",
      "choices": [
        {
          "label": "Das System weiterbetreiben, ohne die Supportfrist zu dokumentieren.",
          "verdict": "avoid",
          "outcome": "Der Dienst läuft mit einer Version ohne Support weiter, ohne genehmigten Verantwortlichen oder Ablauf.",
          "explain": "Ein getrenntes VLAN stellt weder Herstellerpatches noch eine überprüfbare Risikentscheidung bereit."
        },
        {
          "label": "Verantwortlichen, Frist, Gefährdung, kompensierende Kontrollen und Ausmusterungstermin benennen.",
          "verdict": "best",
          "outcome": "Die Ausnahme benennt einen Verantwortlichen, Nachweise, Kontrollen und eine Ausmusterungsfrist.",
          "explain": "Eine klar begrenzte Ausnahme macht die Gefährdung und den geplanten Ausstieg prüfbar.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Ein Patch wurde eingeplant. Was schließt die Änderung ab?",
      "choices": [
        {
          "label": "Davon ausgehen, dass die Bereitstellung erfolgreich war, weil niemand ein Problem gemeldet hat.",
          "verdict": "avoid",
          "outcome": "Die nicht unterstützte Version könnte weiter aktiv sein und das Anlagenverzeichnis falsch sein.",
          "explain": "Die Änderung erst schließen, nachdem Bereitstellungsnachweise und Dienstzustand geprüft wurden."
        },
        {
          "label": "Die bereitgestellte Version und den Dienstzustand prüfen und dann das Anlagenverzeichnis aktualisieren.",
          "verdict": "best",
          "outcome": "Bereitgestellte Version, Dienstzustand und Anlagenverzeichnis sind geprüft.",
          "explain": "Eine Prüfung nach der Änderung belegt, dass der Patch die vorgesehene Anlage erreicht hat und der Dienst weiterhin nutzbar ist."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Eine einzige Aufbewahrungsfrist für alles.** Unterschiedliche Datensätze unterliegen unterschiedlichen rechtlichen Vorgaben.
- **Missachtung der Höchstaufbewahrung im Datenschutzrecht.** Das unbegrenzte Speichern von Daten kann einen Rechtsverstoß darstellen.
- **Betrieb nicht unterstützter Systeme ohne Plan.** Eine undokumentierte Ausnahme ist ein ungesteuertes Risiko.
- **Backups überdauern den Aufbewahrungsplan.** Alte Backups können gelöschte Daten wieder einführen.
- **Fehlender Legal-Hold-Prozess.** Routinemäßige Löschungen können Beweismittel vernichten.
- **Vergessen, dass langlebige Daten lesbare Formate und Schlüssel benötigen.**
:::

:::exam-lens Prüfungsschwerpunkt
- Leiten Sie eine Aufbewahrungsentscheidung aus Gesetz, Vertrag, Datenschutzgrenzen und geschäftlichem Bedarf ab.
- Kennen Sie den Unterschied zwischen EOL und EOS und wissen Sie, warum nicht unterstützte Systeme riskant sind.
- Wählen Sie kompensierende Kontrollen, wenn ein sofortiger Austausch nicht möglich ist.
- Berücksichtigen Sie Backups, Archive und Legal Holds bei Überlegungen zur Aufbewahrung.
- Wählen Sie Antworten, die eine Risikoakzeptanz mit Eigentümer und Ablaufdatum dokumentieren.
:::

## Zusammenfassung

- Aufbewahrung ist ein Gleichgewicht zwischen gesetzlichen Mindestpflichten und datenschutzrechtlichen Höchstgrenzen.
- Ein Aufbewahrungsplan benennt Frist, Auslöser, Speicherung und Entsorgung für jeden Datensatztyp.
- EOS bedeutet, dass keine Patches mehr erscheinen und jede neue Schwachstelle offen bleibt.
- Verfolgen Sie Lebenszyklusdaten und planen Sie den Austausch vor Ablauf des Supports.
- Setzen Sie kompensierende Kontrollen und befristete Risikoakzeptanzen ein, wenn ein Austausch warten muss.
- Entsorgen Sie ausgemusterte Assets mit verifizierter Bereinigung und aktualisierten Nachweisen.
