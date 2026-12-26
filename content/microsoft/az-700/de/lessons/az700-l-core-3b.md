---
id: az700-l-core-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-3
lang: de
title: Azure Route Server und NAT Gateway für unterschiedliche Netzwerkanforderungen einsetzen
summary: Routen dynamisch mit unterstützten NVAs austauschen und verwaltete ausgehende Quelladressübersetzung für ausgewählte Subnetze bereitstellen.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/route-server/overview
  title: Azure Route Server overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure Route Server is a fully managed Azure service
- url: https://learn.microsoft.com/en-us/azure/virtual-network/nat-gateway/nat-overview
  title: Azure NAT Gateway overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - A NAT gateway doesn't permit unsolicited inbound connections from the internet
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
Ein Medienunternehmen betreibt zwei virtuelle Netzwerkgeräte (NVAs) in einem Hub-Netzwerk, die Routen mit Azure-Workloads austauschen. Ein Wartungsfenster steht bevor, und das Netzwerkteam möchte keine statischen Routen mehr auf jedem Gerät pflegen. Ein separates Anwendungs-Subnetz benötigt vorhersagbare ausgehende Quelladressen für eine Zulassungsliste eines Anbieters. Sie müssen entscheiden, wo Azure Route Server eingesetzt wird und ob NAT Gateway die zweite Anforderung erfüllt.
:::

## Was Sie wissen müssen

### Azure Route Server tauscht Routen aus

Azure Route Server ist ein verwalteter Dienst, der dynamisches Routing zwischen einem virtuellen Netzwerkgerät und einem virtuellen Azure-Netzwerk ermöglicht. Er verwendet das Border Gateway Protocol (BGP), um Routen mit unterstützten virtuellen Netzwerkgeräten auszutauschen. Das Gerät kündigt Präfixe an Route Server an, und Route Server kann Routen des virtuellen Azure-Netzwerks an das Gerät ankündigen. Dadurch müssen Routenlisten auf dem Gerät seltener manuell gepflegt werden, wenn sich Präfixe verbundener Netzwerke ändern.

Route Server ist ein Dienst zum Austausch von Routen auf der Steuerungsebene. Er untersucht keine Pakete, filtert keinen Datenverkehr, bietet keine Übersetzung für den Internet-Egress und ersetzt keine Firewall. Das NVA bleibt für die Weiterleitung und alle Sicherheitsrichtlinien verantwortlich. Eine über BGP gelernte Route kann die Routenauswahl beeinflussen, aber für die Datenebene sind weiterhin ein gültiger nächster Hop, die Weiterleitung durch das Gerät und eine passende Routenauswahl des Subnetzes erforderlich.

Ein gängiges Design platziert Route Server und NVAs in einem Hub-VNet. Das Gerät stellt über BGP eine Peeringverbindung mit Route Server her. Beim Design müssen die unterstützte BGP-Konfiguration des Geräteanbieters und die Bereitstellungsanforderungen von Azure Route Server berücksichtigt werden. Für eine Bereitstellung ist ein dediziertes Subnetz namens AzureRouteServerSubnet mit der erforderlichen Adressierung und den Dienstbeschränkungen vorgesehen. Platzieren Sie keine anderen Workloads in diesem Subnetz. Prüfen Sie die aktuellen Bereitstellungsanforderungen, bevor Sie den Adressbereich des Hubs zuweisen.

Route Server ist nützlich, wenn ein NVA Azure-VNet-Routen dynamisch lernen muss oder Azure die vom NVA angekündigten Routen lernen muss. Er ist nicht automatisch für jedes Hub-and-Spoke-Design erforderlich. Eine kleine, feste Topologie lässt sich möglicherweise einfacher mit UDRs verwalten. Eine dynamische Topologie mit sich ändernden Präfixen oder Geräten kann vom Routenaustausch profitieren, sofern das NVA das erforderliche BGP-Verhalten unterstützt.

### NAT Gateway bietet ausgehende Quelladressübersetzung

Azure NAT Gateway ist ein verwalteter Dienst für ausgehende Konnektivität eines Subnetzes. Er bietet eine Quellnetzwerkadressübersetzung für ausgehende Verbindungen und verwendet zugeordnete öffentliche IP-Adressen oder ein Präfix öffentlicher IP-Adressen als externe Quelladresse. Das ist nützlich, wenn ein externer Dienst für eine Zulassungsliste einen stabilen Satz von Quelladressen benötigt. Die Zuordnung zum Subnetz bestimmt, welcher Workload-Datenverkehr das NAT Gateway verwendet.

NAT Gateway nimmt keine unaufgeforderten eingehenden Verbindungen an. Es ist weder ein Load Balancer noch eine eingehende Firewall oder ein Ersatz für ein VPN Gateway. Außerdem wählt es keine beliebigen Routen über ein NVA aus. Routing und ausgehende Übersetzung sind verwandte, aber getrennte Entscheidungen: Eine Route bestimmt den nächsten Hop, während NAT Gateway für unterstützten Datenverkehr aus dem zugeordneten Subnetz eine ausgehende Übersetzung bereitstellt.

Ein NAT Gateway kann mehrere öffentliche IP-Adressen oder ein Präfix verwenden, um die Kapazität für ausgehendes SNAT bereitzustellen. Dadurch ist der Satz externer Quelladressen klar festgelegt, aber der Partner muss jede zugewiesene Adresse zulassen. Wenn stabile Adressen wichtig sind, sollten Sie sich nicht auf eine Adresse verlassen, die das Team später möglicherweise entfernt. Dokumentieren Sie die Zuständigkeit und aktualisieren Sie die Zulassungslisten der Partner, bevor Sie die zugeordneten öffentlichen IP-Ressourcen ändern.

Wenn ein Subnetz mehrere Egress-Mechanismen hat, müssen Sie ermitteln, welcher für die Verbindung maßgeblich ist. Azure dokumentiert NAT Gateway als bevorzugte Methode für ausgehenden Datenverkehr, wenn es einem Subnetz zugeordnet ist. Leiten Sie den tatsächlichen Pfad nicht allein aus einem Diagramm ab. Prüfen Sie Routingtabellen, Subnetzzuordnungen, Firewallanforderungen und die vom Ziel beobachtete Quelladresse. Wenn die Richtlinie eine zentrale Überprüfung verlangt, leiten Sie den Datenverkehr durch die vorgesehene Firewallarchitektur und prüfen Sie, ob NAT Gateway zum Workload-Subnetz oder zu einem anderen Egress-Punkt gehört.

### Wählen Sie den Dienst passend zum Weiterleitungsproblem

Route Server ermöglicht den dynamischen Routenaustausch zwischen Azure und einem NVA. NAT Gateway ermöglicht ausgehende Quelladressübersetzung und skalierbares SNAT. Eine Firewall übernimmt die Überprüfung und Filterung von Richtlinien. Ein VPN Gateway oder ExpressRoute Gateway stellt eine private Verbindung zu externen Netzwerken bereit. Diese Dienste können nebeneinander eingesetzt werden, aber keiner sollte allein deshalb gewählt werden, weil in der Anforderung das Wort Netzwerk vorkommt.

| Anforderung | Geeigneter Dienst oder geeignetes Feature | Was er nicht leistet |
| --- | --- | --- |
| Routen dynamisch mit einem NVA austauschen | Azure Route Server mit BGP | Untersucht keine Pakete und übersetzt keine Quelladressen |
| Einem Subnetz vorhersagbare öffentliche Quelladressen für ausgehenden Datenverkehr geben | NAT Gateway mit öffentlichen IP-Ressourcen | Nimmt keine neuen eingehenden Verbindungen an und filtert keinen Anwendungsdatenverkehr |
| Datenverkehr überprüfen und zulassen oder ablehnen | Firewall oder konfiguriertes NVA | Kündigt ohne Routingkonfiguration nicht automatisch jede Route an |
| Ein Standortnetzwerk privat erreichen | VPN Gateway oder ExpressRoute Gateway | Bietet keinen allgemeinen ausgehenden SNAT-Pool für den Internetzugriff |

## So funktioniert es in der Praxis

Das Medienunternehmen verwendet 10.50.0.0/16 für seine Hub- und Workload-Netzwerke. Der NVA-Anbieter unterstützt BGP und kündigt eine zusammengefasste Route für eine Zweigstelle an. Die Techniker stellen Route Server im dedizierten Route-Server-Subnetz des Hubs bereit, konfigurieren den BGP-Peer des Geräts und prüfen, ob die erwarteten Azure- und Zweigstellenpräfixe auf beiden Seiten angezeigt werden. Anschließend untersuchen sie die effektiven Routen auf der NIC eines Test-Workloads, um zu bestätigen, welcher nächste Hop für ein Ziel in der Zweigstelle ausgewählt wird.

Für die ausgehende Anwendung gilt eine andere Anforderung. Der Anbieter akzeptiert Datenverkehr nur von einer zugelassenen öffentlichen Quelladresse. Das Team erstellt eine öffentliche IP-Adresse des Typs Standard oder ein Präfix öffentlicher IP-Adressen, erstellt ein NAT Gateway, ordnet die Adressressource zu und verknüpft das NAT Gateway mit dem Anwendungs-Subnetz. Ein kontrollierter Test aus der Anwendung bestätigt die öffentliche Quelladresse, die der Anbieter sieht. Das Team trägt den Wert in das Ticket zur Zulassungsliste ein, bevor es Produktions-Workloads verschiebt.

Ein CLI-Workflow kann die NAT-Gateway-Ressourcen erstellen. Namen und Region müssen dem Bereitstellungsplan entsprechen:

```bash
az network public-ip create \
  --resource-group rg-edge-prod \
  --name pip-egress-prod \
  --location eastus \
  --sku Standard \
  --allocation-method Static

az network nat gateway create \
  --resource-group rg-edge-prod \
  --name nat-app-prod \
  --location eastus \
  --public-ip-addresses pip-egress-prod

az network vnet subnet update \
  --resource-group rg-app-prod \
  --vnet-name vnet-app-east \
  --name snet-workers \
  --nat-gateway nat-app-prod
```

Der Techniker überprüft die Ressourcenzuordnungen im Portal und testet eine echte ausgehende Verbindung. Durch das Erstellen des NAT Gateway ist nicht nachgewiesen, dass das richtige Subnetz es verwendet, dass eine Firewallrichtlinie die Verbindung zulässt oder dass eine Zulassungsliste eines Drittanbieters aktualisiert wurde. Jeder Punkt ist eine separate Abnahmeprüfung.

Überprüfen Sie für Route Server den BGP-Peeringstatus und die auf dem NVA angekündigten Routen. Untersuchen Sie anschließend die von Azure gelernten Routen und die effektiven Routen für einen virtuellen Computer im vorgesehenen Subnetz. Wenn die Route vorhanden ist, der Datenverkehr aber fehlschlägt, prüfen Sie die Weiterleitung durch das NVA und die Firewallrichtlinie, statt BGP wiederholt zu ändern. Wenn eine statische UDR die beabsichtigte gelernte Route überschreibt, überarbeiten Sie das Routendesign gezielt und testen Sie die Rückrichtung erneut.

Der Änderungsdatensatz sollte Nachweise für Steuerungs- und Datenebene unterscheiden. Eine BGP-Sitzung mit dem Status „Established“ belegt eine Routingnachbarschaft, nicht die Erreichbarkeit der Anwendung. Eine Zuordnung des NAT Gateway belegt die Subnetzkonfiguration, nicht den Erfolg einer Anwendungsverbindung. Erfassen Sie während des Wartungsfensters Routenausgaben, Geräteprotokolle und die beobachtete Egress-Adresse, damit für ein Rollback eine klare Ausgangsbasis vorliegt.

:::predict Zwei Hub-NVAs tauschen BGP-Routen mit Azure aus. Ein Workload-Subnetz benötigt eine stabile ausgehende Adresse für eine Anbieterliste zulässiger Adressen. Welche Dienste erfüllen diese getrennten Anforderungen?

Verwenden Sie Azure Route Server zum dynamischen Routenaustausch mit den BGP-fähigen NVAs und prüfen Sie anschließend die gelernten und effektiven Routen. Verwenden Sie für die ausgehende Quelladresse des Workload-Subnetzes ein NAT Gateway mit der genehmigten öffentlichen IP-Ressource. Route Server leitet keine Pakete weiter, und NAT Gateway ermöglicht keine eingehenden Verbindungen und ersetzt keine Firewallrichtlinie.
:::

```oca-lab
{
  "id": "az700-core3b-route-egress-v1",
  "type": "branch",
  "title": "Routenaustausch und ausgehende Identität passend zum Bedarf zuordnen",
  "start": "routes",
  "nodes": {
    "routes": {
      "prompt": "Die Hub-NVA unterstützt BGP, und das Team möchte statische Routen auf jeder Appliance nicht länger manuell pflegen. Was sollte es prüfen?",
      "choices": [
        {
          "label": "Stellen Sie Azure Route Server in seinem dedizierten Subnetz bereit, konfigurieren Sie den BGP-Peer und prüfen Sie angekündigte und gelernte Präfixe.",
          "verdict": "best",
          "outcome": "Der Routenaustausch lässt sich anhand der Routennachweise der Appliance und Azure prüfen.",
          "explain": "Route Server tauscht Routen aus. Die NVA leitet weiterhin Pakete weiter und wendet ihre eigene Richtlinie an.",
          "next": "egress"
        },
        {
          "label": "Verwenden Sie NAT Gateway, um die BGP-Routen der NVA an Azure-Workloads weiterzugeben.",
          "verdict": "avoid",
          "outcome": "Die Anforderung an den Routenaustausch bleibt unerfüllt.",
          "explain": "NAT Gateway übersetzt ausgehende Quelladressen und ist kein Dienst zum Austausch von BGP-Routen."
        }
      ]
    },
    "egress": {
      "prompt": "Ein separates Subnetz benötigt eine vorhersehbare öffentliche Quelladresse für eine Anbieterliste zulässiger Adressen. Welche Konfiguration sollte die verantwortliche Person prüfen?",
      "choices": [
        {
          "label": "Ordnen Sie dem Anwendungs-Subnetz ein NAT Gateway und dessen genehmigte Standard-IP-Adresse oder Präfix zu. Bestätigen Sie anschließend die beobachtete ausgehende Adresse.",
          "verdict": "best",
          "outcome": "Der Anbieter kann die tatsächlich vom Subnetz verwendete Quelladresse zulassen.",
          "explain": "Die Ressourcenzuordnung und eine kontrollierte Prüfung des ausgehenden Datenverkehrs bestätigen die konfigurierte ausgehende Identität."
        },
        {
          "label": "Verlassen Sie sich auf Route Server, damit die ausgehende Quelladresse des Subnetzes stabil bleibt.",
          "verdict": "avoid",
          "outcome": "Der Routenaustausch allein erfüllt die Anforderung an eine ausgehende Adresse nicht.",
          "explain": "Route Server tauscht Routen aus. Er stellt keine NAT-Quelladressübersetzung bereit."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- Route Server als Gerät zur Paketweiterleitung behandeln. Das NVA leitet den Datenverkehr weiterhin weiter und wendet seine eigene Richtlinie an.
- Route Server bereitstellen, ohne die Anforderungen an das dedizierte Subnetz geprüft zu haben. Reservieren Sie den passenden Adressraum, bevor der Hub ausgelastet ist.
- Route Server für eine kleine, statische Routensammlung wählen, die sich klar mit UDRs verwalten lässt. Richten Sie den Dienst nach der Häufigkeit von Routenänderungen und der betrieblichen Zuständigkeit aus.
- Erwarten, dass NAT Gateway eingehende Konnektivität bereitstellt. Es dient ausgehenden Verbindungen und der Quelladressübersetzung.
- Annehmen, dass NAT Gateway eine Firewall ersetzt oder den Datenverkehr zur Überprüfung zwingend über sie leitet. Prüfen Sie den ausgewählten Routen- und Richtlinienpfad separat.
- Die Zulassungsliste eines Partners mit nur einer Adresse aktualisieren, obwohl das NAT Gateway einen Adresssatz verwenden kann. Stimmen Sie alle zugeordneten öffentlichen Adressen ab.
:::

:::exam-lens Prüfungsschwerpunkte
- Den BGP-Routenaustausch zwischen einem NVA und Azure als Anwendungsfall für Route Server erkennen.
- Dynamischen Routenaustausch von Paketüberprüfung und -weiterleitung unterscheiden.
- NAT Gateway auswählen, wenn ein Subnetz verwaltete ausgehende Konnektivität und bekannte öffentliche Quelladressen benötigt.
- NAT Gateway für unaufgeforderten eingehenden Zugriff oder Firewallfilterung ausschließen.
- Routenlernen, effektive Routen, Subnetzzuordnung und Rückweg als getrennte Prüfungen verifizieren.
:::

## Zusammenfassung

- Route Server tauscht über BGP Routen mit unterstützten NVAs aus.
- Das NVA leitet Pakete weiterhin weiter und setzt seine eigene Richtlinie durch.
- NAT Gateway bietet einem zugeordneten Subnetz verwaltete ausgehende Quelladressübersetzung.
- NAT Gateway bietet keinen eingehenden Zugriff und ersetzt keine Überprüfungsmechanismen.
- Überprüfen Sie die Konfiguration der Steuerungsebene und das tatsächliche Verhalten des Datenverkehrs unabhängig voneinander.
