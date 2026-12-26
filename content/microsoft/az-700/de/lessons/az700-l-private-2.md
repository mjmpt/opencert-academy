---
id: az700-l-private-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-private-2
lang: de
title: Azure-Dienstzugriff mit Dienstendpunkten und Endpunktrichtlinien steuern
summary: Mit Dienstendpunkten im Subnetz vertrauenswürdigen virtuellen Netzwerkdatenverkehr identifizieren und den Zugriff auf unterstützte Azure
  Storage-Ressourcen mit Endpunktrichtlinien einschränken.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-service-endpoints-overview
  title: Azure virtual network service endpoints overview (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - secure and direct connectivity to Azure services over an optimized route
  - secure critical Azure service resources exclusively to your virtual networks
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-service-endpoint-policies-overview
  title: Virtual network service endpoint policies for Azure Storage (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - Endpoint policies allow you to specify the Azure Storage accounts
  - restricts access to all the other storage accounts
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-service-endpoint-policies
  title: Create and associate service endpoint policies (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - enable service endpoint for Azure Storage
  - Create a service endpoint policy to allow access only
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
Ein regionales Analyseteam führt Batchworker in einem Subnetz aus und schreibt Berichte in Azure Storage. Die Worker müssen außerdem ein gemeinsam genutztes Konfigurationskonto lesen. Bei einer Sicherheitsprüfung wird festgestellt, dass das Subnetz andere Storage-Konten in derselben Region erreichen kann. Dadurch entsteht ein vermeidbarer Pfad für Datenexfiltration. Die Netzwerkänderung muss den Zugriff des Subnetzes auf die genehmigten Konten beschränken, ohne die Anwendungen auf Adressen privater Endpunkte umzustellen.
:::

## Was Sie wissen müssen

### Dienstendpunkte identifizieren ein Subnetz gegenüber einem Azure-Dienst

Ein Dienstendpunkt wird für einen Dienst auf einem Subnetz eines virtuellen Netzwerks aktiviert. Er überträgt die Identität des Subnetzes über das Azure-Backbone auf diesen unterstützten Azure-Dienst. Wenn eine Workload eine Verbindung mit dem öffentlichen Endpunkt des Diensts herstellt, kann Azure den Datenverkehr dem ausgehenden virtuellen Netzwerk und Subnetz zuordnen. Die Netzwerkfirewall der Dienstressource kann dann dieses Subnetz zulassen und andere Netzwerkquellen ablehnen.

Dadurch ändert sich die Netzwerkidentität, die für die Dienstfirewall verwendet wird. Dem Storage-Konto wird keine private IP-Adresse im virtuellen Netzwerk zugewiesen. Die Anwendung verwendet weiterhin den normalen Diensthostnamen und die öffentliche Endpunktadresse. Der Datenverkehr bleibt im Microsoft-Netzwerk, nachdem er das virtuelle Netzwerk verlassen hat. Das Dienstendpunktdesign sollte jedoch weder als privater Endpunkt noch als Adressübersetzungsmechanismus beschrieben werden.

Dienstendpunkte werden pro Subnetz und Dienst konfiguriert. Das Aktivieren eines Endpunkts für Microsoft.Storage gewährt nicht automatisch Zugriff auf alle Storage-Konten. Dadurch wird die Subnetzidentität für unterstützte Netzwerkzugriffsregeln verfügbar. Die Firewall des Storage-Kontos benötigt weiterhin eine Regel, die das vorgesehene virtuelle Netzwerk oder Subnetz zulässt. Ein Subnetz kann mehrere Dienstendpunkte für verschiedene Azure-Dienste haben.

Endpunktrichtlinien für Dienstendpunkte fügen eine zweite, engere Kontrolle für Azure Storage hinzu. Eine dem Subnetz zugewiesene Richtlinie kann zulässige Storage-Ressourcen-IDs angeben. Ohne diesen Filter können ein Dienstendpunkt und eine auf ein virtuelles Netzwerk beschränkte Storage-Firewallregel abhängig von den Netzwerkregeln auf Kontoseite weiterhin den Zugriff auf Storage-Konten außerhalb der genehmigten Liste erlauben. Die Richtlinie beschränkt den ausgehenden Datenverkehr des Subnetzes auf die konfigurierten Storage-Ressourcen. Betrachten Sie sie als Grenze für ausgehenden Datenverkehr und stimmen Sie die Firewall des Storage-Kontos auf dasselbe genehmigte Netzwerkdesign ab.

### Die Kontrollen danach unterscheiden, wo sie gelten

Das Subnetz enthält die Endpunktkonfiguration und die Endpunktrichtlinie. Das Storage-Zielkonto hat eine eigene Netzwerkkonfiguration. Diese Kontrollen beantworten unterschiedliche Fragen. Die Subnetzrichtlinie legt fest, welche unterstützten Storage-Ressourcen der Datenverkehr dieses Subnetzes erreichen darf. Die Zielfirewall legt fest, welche Netzwerke dieses Konto erreichen dürfen. Beide Seiten müssen den vorgesehenen Datenverkehr zulassen.

Endpunktrichtlinien gelten dienstspezifisch. Die dokumentierte Richtlinienfunktion umfasst Azure Storage. Gehen Sie nicht davon aus, dass dasselbe Richtlinienobjekt Key Vault, SQL Database oder beliebigen Internetdatenverkehr filtert. Prüfen Sie für Ziele, die private Adressierung oder privates DNS-Verhalten benötigen, Private Link und private Endpunkte gesondert. Verwenden Sie für den allgemeinen Subnetzverkehr Netzwerksicherheitsgruppen, Routing und weitere geeignete Kontrollen für ausgehenden Datenverkehr.

| Kontrolle | Angewendet auf | Hauptentscheidung | Für die Anwendung sichtbare Adressierung |
| --- | --- | --- | --- |
| Dienstendpunkt | Subnetz und Zielfirewall des Diensts | Ist dieses Subnetz eine zulässige Netzwerkquelle? | Öffentlicher Dienstendpunkt und Hostname |
| Endpunktrichtlinie für Dienstendpunkte | Subnetz | Welche unterstützten Storage-Ressourcen darf dieses Subnetz erreichen? | Öffentlicher Dienstendpunkt und Hostname |
| Privater Endpunkt | Subnetz des virtuellen Netzwerks und Private-Link-Ressource | Können Clients den Dienst über seinen privaten Endpunkt erreichen? | Private IP-Adresse über das DNS-Design des Endpunkts |
| Netzwerksicherheitsgruppe | Subnetz oder Netzwerkschnittstelle | Welche IP-, Protokoll- und Portverbindungen sind zulässig? | Bietet keine dienstspezifische Ressourcen-Zulassungsliste |

Eine Endpunktrichtlinie ist nützlich, wenn ein Subnetz Konnektivität über Dienstendpunkte benötigt, aber keinen weitreichenden Zugriff auf Storage-Konten haben soll. Ein privater Endpunkt ist eine andere Wahl, wenn das Design einen Pfad mit privater IP-Adresse zu einer bestimmten Dienstressource erfordert. Entscheiden Sie nicht allein aufgrund des Worts "private" in einer Anforderung. Stellen Sie fest, ob es um die Subnetzidentität, zulässige Zielressourcen oder private Adressierung geht.

### Richtliniendefinitionen und Ressourcenumfang

Eine Endpunktrichtlinie für Dienstendpunkte enthält Definitionen, die einen Dienst und die durch die Richtlinie zulässigen Dienstressourcen identifizieren. Für Storage verwenden die Ressourceneinträge Azure-Ressourcen-IDs. Das ist genauer als ein NSG-Diensttag wie ein regionales Storage-Tag. Ein Diensttag kann eine breite Gruppe von Dienstadressen zusammenfassen. Es identifiziert kein einzelnes Konto. Eine Richtliniendefinition kann die genehmigten Kontorressourcen benennen.

Die Richtlinie ersetzt weder Identitäts- noch Datenautorisierung. Ein zulässiger Netzwerkpfad gewährt einer verwalteten Identität oder einem Benutzer keinen Zugriff auf Blobs. Umgekehrt lässt eine korrekte RBAC-Berechtigung keinen blockierten Netzwerkpfad funktionieren. Netzwerkreichweite und Autorisierung auf der Datenebene bleiben getrennte Prüfungen. Berücksichtigen Sie beides bei der Fehlerbehebung, wenn eine Anwendung einen Autorisierungs- oder Verbindungsfehler erhält.

## Funktionsweise in der Praxis

Angenommen, das Subnetz `analytics` in `vnet-data-east` hat zwei genehmigte Storage-Konten: `streporting` und `stconfig`. Die Änderung betrifft nur dieses Subnetz. Erfassen Sie zunächst die aktuellen Endpunkt- und Richtlinieneinstellungen des Subnetzes, bestätigen Sie, dass sich beide Storage-Konten in der vorgesehenen Umgebung befinden, und ermitteln Sie vorhandene Anwendungsziele. Änderungen am Netzwerkzugriff können Workloads unterbrechen. Planen Sie daher ein Wartungsfenster und bewahren Sie die vorherige Konfiguration für einen Rollback auf.

Aktivieren Sie den Microsoft.Storage-Dienstendpunkt im Subnetz. Öffnen Sie im Azure-Portal das virtuelle Netzwerk, wählen Sie Subnets, öffnen Sie `analytics` und wählen Sie unter Service endpoints Microsoft.Storage aus. Speichern Sie das Subnetz. Erstellen Sie anschließend eine Endpunktrichtlinie für Dienstendpunkte mit einer Definition für die genehmigten Storage-Ressourcen-IDs. Weisen Sie diese Richtlinie `analytics` zu. Die genaue Abfolge im Portal kann sich mit der Benutzeroberfläche ändern. Prüfen Sie daher die resultierende Subnetzkonfiguration und verlassen Sie sich nicht nur auf eine erfolgreiche Speichermeldung.

Eine beispielhafte Azure-CLI-Abfolge ist:

```bash
az network vnet subnet update \\
  --resource-group rg-network \\
  --vnet-name vnet-data-east \\
  --name analytics \\
  --service-endpoints Microsoft.Storage \\
  --service-endpoint-policy endpoint-policy-storage
```

Die Richtlinie und ihre Definitionen müssen vor der Zuweisung vorhanden sein. Eine Definition verwendet eine Ressourcen-ID und keinen Anzeigenamen des Kontos. Eine beispielhafte Ressourcen-ID ist:

```text
/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-data/providers/Microsoft.Storage/storageAccounts/streporting
```

Der obige Bezeichner dient nur zur Veranschaulichung. Ersetzen Sie ihn durch die tatsächlichen Werte für Abonnement, Ressourcengruppe und Konto aus der Bereitstellung. Prüfen Sie, ob der Dienst der Richtliniendefinition Microsoft.Storage ist und jede Ressourcen-ID auf ein genehmigtes Konto verweist. Übernehmen Sie keine Beispielkennung in eine Produktionsumgebung.

Konfigurieren Sie als Nächstes die Netzwerkzugriffsregeln jedes Storage-Kontos so, dass sie das virtuelle Netzwerk oder Subnetz entsprechend dem Design akzeptieren. Die Endpunktrichtlinie allein ist keine Regel der Zielfirewall. Bestätigen Sie, dass die verwaltete Identität der Workload oder eine andere genehmigte Identität über die erforderlichen Datenberechtigungen verfügt. Testen Sie Lesezugriffe auf `stconfig` und Schreibzugriffe auf `streporting`. Testen Sie anschließend eine kontrollierte Anforderung an ein nicht genehmigtes Konto und bestätigen Sie, dass die Netzwerkrichtlinie sie blockiert.

Bei der Überprüfung müssen sowohl der erwartete zulässige Pfad als auch der abgelehnte Pfad beobachtet werden. Prüfen Sie den Endpunkt und die Richtlinienzuweisung des Subnetzes, die Netzwerkkonfiguration von Storage und die Anwendungsprotokolle. Schlägt eine gültige Kontoanforderung fehl, untersuchen Sie DNS-Auflösung, Routenauswahl, Storage-Firewallregeln, Richtlinienzuweisung und Identitätsautorisierung als getrennte Ebenen. Vermeiden Sie bei der Diagnose breite temporäre Zulassungsregeln. Falls eine Regel aufgrund eines genehmigten Änderungsprozesses erforderlich ist, entfernen Sie sie vor dem Abschluss der Änderung.

### Beispiel für eine Entscheidungsabfolge

1. Die Anforderung besagt, dass ein Subnetz über den Dienstendpunktpfad auf ein Storage-Konto zugreifen muss. Aktivieren Sie Microsoft.Storage in diesem Subnetz.
2. Die Anforderung nennt eine Liste genehmigter Konten. Fügen Sie diese Ressourcen-IDs der Endpunktrichtliniendefinition hinzu.
3. Das Storage-Konto muss das Subnetz akzeptieren. Konfigurieren Sie die entsprechende Kontonetzwerkregel.
4. Die Workload benötigt weiterhin Rechte auf der Datenebene. Weisen Sie ihr die Storage-Datenrolle oder eine andere genehmigte Berechtigung zu und überprüfen Sie sie.
5. Testen Sie aus demselben Subnetz ein zulässiges und ein nicht aufgeführtes Konto.

Diese Abfolge macht die Kontrollen nachvollziehbar. Eine funktionierende Verbindung zu einem genehmigten Konto beweist nicht, dass das nicht genehmigte Ziel blockiert wird. Eine blockierte Anforderung allein beweist nicht, dass das erwartete Konto korrekt autorisiert ist.

:::predict Ein Speichersubnetz verwendet einen Dienstendpunkt und seine NSG lässt die Arbeitslast zu. Ein Test erreicht jedoch weitere Speicherkonten, die für diese Anwendung nicht genehmigt wurden. Welche zusätzliche Steuerung sollte die verantwortliche Person prüfen?
Prüfen Sie die auf das Subnetz angewendete Dienstendpunktrichtlinie für Azure Storage und bestätigen Sie, dass sie nur die genehmigten Ressourcen aufführt. Ein Dienstendpunkt macht dem Dienst das Subnetz kenntlich. Für sich genommen beschränkt er das Subnetz nicht auf zwei Konten. Testen Sie den Zugriff auf ein genehmigtes und ein nicht genehmigtes Konto und dokumentieren Sie beide Ergebnisse. Halten Sie Nachweise zu DNS, Route, NSG und Dienstrichtlinie getrennt, damit ein erfolgreicher Netzwerkpfad nicht mit einer Ressourcenberechtigung verwechselt wird.
:::

```oca-lab
{
  "id": "az700-storage-endpoint-policy-scope",
  "type": "branch",
  "title": "Zugriff über Dienstendpunkte auf genehmigte Speicherressourcen beschränken",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Für das Anwendungssubnetz ist der Dienstendpunkt für Azure Storage aktiviert. Ein Test erreicht jedoch Speicherkonten außerhalb der beiden für diese Arbeitslast genehmigten Konten. Was sollte die verantwortliche Person ändern?",
      "choices": [
        {
          "label": "Fügen Sie weiter gefasste NSG-Zulassungsregeln für die genehmigten Konten hinzu und nehmen Sie an, dass dadurch die Ziele des Speicherdienstes begrenzt werden.",
          "verdict": "avoid",
          "outcome": "Die NSG-Änderung bildet die erforderliche Zulassungsliste für Azure-Storage-Ressourcen nicht ab.",
          "explain": "NSGs filtern Netzwerkflüsse. Verwenden Sie für den Ressourcenbereich die unterstützte Dienstendpunktrichtlinie und führen Sie die NSG als separate Flusssteuerung weiter."
        },
        {
          "label": "Wenden Sie auf das Subnetz eine Dienstendpunktrichtlinie an, die nur die genehmigten Speicherressourcen zulässt. Testen Sie danach erlaubte und abgewiesene Ziele.",
          "verdict": "best",
          "outcome": "Der Dienst kann das Subnetz erkennen und die Richtlinie schränkt den zulässigen Bereich der Speicherressourcen ein.",
          "explain": "Ein Dienstendpunkt allein beschränkt das Subnetz nicht auf ausgewählte Konten. Die Endpunktrichtlinie setzt diese zusätzliche Ressourcengrenze. Prüfen Sie sowohl erfolgreichen als auch abgewiesenen Zugriff.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Nach dem Verknüpfen der Richtlinie schlägt der genehmigte Batch weiterhin fehl, während das nicht zugehörige Konto abgewiesen wird. Was sollte vor einer Änderung der Zulassungsliste geprüft werden?",
      "choices": [
        {
          "label": "Fügen Sie vorübergehend alle Speicherkonten hinzu, damit der Batch abgeschlossen werden kann. Prüfen Sie die Richtlinie später.",
          "verdict": "avoid",
          "outcome": "Die vorübergehende Änderung hebt die zu untersuchende Grenze auf und könnte bestehen bleiben.",
          "explain": "Weiten Sie den Zugriff nicht aus, um eine Konfigurationsabweichung zu kaschieren. Lassen Sie die genehmigte Menge unverändert und prüfen Sie das Quellsubnetz sowie die Richtlinienverknüpfung."
        },
        {
          "label": "Bestätigen Sie, dass die Arbeitslast das Subnetz verwendet, in dem Endpunkt und Richtlinie konfiguriert sind. Prüfen Sie außerdem die Kennungen der genehmigten Ressourcen.",
          "verdict": "best",
          "outcome": "Die verantwortliche Person kann eine Abweichung bei Platzierung oder Kennung finden, ohne den Zugriff auf weitere Konten auszuweiten.",
          "explain": "Die Richtlinie gilt für das konfigurierte Subnetz und den festgelegten Ressourcenbereich. Prüfen Sie den tatsächlichen Quellpfad und die genehmigten Kennungen, bevor Sie die Zulassungsliste ändern."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Einen Dienstendpunkt mit einem privaten Endpunkt gleichsetzen.** Die Anwendung verbindet sich weiterhin mit dem Diensthostnamen und dem öffentlichen Endpunkt. Wählen Sie Private Link, wenn private Endpunktadressierung erforderlich ist.
- **Annehmen, dass der Endpunkt allein das Konto absichert.** Konfigurieren Sie die Firewall des Zieldiensts. Der Endpunkt liefert die Subnetzidentität für diese Kontrolle.
- **Ein regionales Diensttag als Zulassungsliste für Konten verwenden.** Ein regionales Tag kann viele Dienstadressen abdecken. Verwenden Sie die unterstützten Ressourcen-Definitionen der Endpunktrichtlinie für eine Storage-Ressourcen-Zulassungsliste.
- **Eine Richtlinie dem falschen Subnetz zuweisen.** Die Richtlinie filtert den Datenverkehr aus ihrem zugeordneten Subnetz. Überprüfen Sie nach der Bereitstellung das genaue virtuelle Netzwerk und Subnetz.
- **Annehmen, dass eine Netzwerkberechtigung Datenzugriff gewährt.** Netzwerkkontrollen und Storage-Autorisierung sind getrennt. Prüfen Sie beide Ebenen.
- **Die Storage-Richtlinienfunktion analog auf einen anderen Dienst anwenden.** Prüfen Sie, ob der Dienst von Endpunktrichtlinien unterstützt wird, bevor Sie Ihr Design darauf aufbauen.
:::

:::exam-lens Prüfungsschwerpunkte
- Erkennen, dass ein Dienstendpunkt die Subnetzidentität mit dem Datenverkehr zu unterstützten Azure-Diensten verknüpft.
- Den Dienstendpunkt anhand der Adressierung und des Verbindungsmodells von einem privaten Endpunkt unterscheiden.
- Eine Endpunktrichtlinie für Dienstendpunkte auswählen, wenn der ausgehende Zugriff auf Azure Storage auf benannte Ressourcen beschränkt werden muss.
- Die Subnetzzuweisung und die Zielfirewall als getrennte Konfigurationspunkte erkennen.
- Netzwerkfilterung von identitätsbasierter Datenautorisierung getrennt halten.
:::

## Zusammenfassung

- Ein Dienstendpunkt überträgt die Subnetzidentität über das Azure-Backbone auf einen unterstützten Azure-Dienst.
- Mit einem Dienstendpunkt werden weiterhin der Diensthostname und der öffentliche Endpunkt verwendet.
- Eine Endpunktrichtlinie für Dienstendpunkte kann den ausgehenden Datenverkehr eines Subnetzes auf bestimmte Azure-Storage-Ressourcen beschränken.
- Konfigurieren Sie sowohl die Subnetzseite als auch die Netzwerkregeln des Storage-Kontos.
- Überprüfen Sie sowohl ein zulässiges als auch ein nicht aufgeführtes Ziel.
- Netzwerkzugriff ersetzt keine Storage-Datenautorisierung.
