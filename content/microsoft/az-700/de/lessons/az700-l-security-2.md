---
id: az700-l-security-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-2
lang: de
title: Azure Firewall und sichere Hubs bereitstellen und verwalten
summary: Azure Firewall-Regeltypen, Bereitstellungsvarianten und Richtlinienbereiche auswählen und anschließend Routing und Verwaltung mit Firewall
  Manager überprüfen.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/firewall/overview
  title: Azure Firewall overview (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Firewall is a cloud-native, intelligent network firewall security service
  - It's a fully stateful firewall as a service
  - 'Azure Firewall is available in three SKUs: Basic, Standard, and Premium'
- url: https://learn.microsoft.com/en-us/azure/firewall/tutorial-firewall-deploy-portal
  title: Deploy and configure Azure Firewall using the Azure portal (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - create a simplified single virtual network with two subnets
  - Configure an application rule to allow access to www.google.com
  - The www.google.com request should succeed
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
Ein regionaler Versicherer verlagert eine Schadenanwendungsanwendung nach Azure. Die Sicherheitsanforderungen umfassen ausgehende Inspektion, kontrollierte eingehende Veröffentlichung und ein Richtlinienmodell, das zentral überprüft werden kann. Das Netzwerkteam verfügt über ein Hub-VNet und mehrere Workload-Spokes. Die Regeln liegen jedoch derzeit in separaten Appliances, und Änderungstickets lassen sich nur schwer prüfen. In dieser Lektion wird ein unterstütztes Azure-Firewall-Design ausgewählt und die Richtlinie im passenden Bereich angewendet.
:::

## Was Sie wissen müssen

### Firewallrolle und Datenverkehrspfade

Azure Firewall ist ein verwalteter, zustandsbehafteter Netzwerksicherheitsdienst. Er filtert Datenverkehr anhand konfigurierter Netzwerk-, Anwendungs- und Bedrohungsinformationsregeln. Bei der zustandsbehafteten Inspektion werden Rückpakete für eine zugelassene Verbindung als Teil dieses Datenflusses nachverfolgt. Azure Firewall ist keine Hostfirewall. Wird sie in einem Hub platziert, bedeutet das nicht automatisch, dass jedes Paket eines Spokes durch sie geleitet wird. Routen müssen den vorgesehenen Datenverkehr zur Firewall führen, und die Firewall muss Regeln enthalten, die den Datenfluss zulassen.

Teilen Sie die Anforderungen in Datenverkehrsklassen auf, bevor Sie Regeln auswählen. Netzwerkregeln gleichen Adress-, Protokoll- und Portbedingungen ab. Anwendungsregeln unterstützen ausgehendes HTTP, HTTPS und andere unterstützte Anwendungsprotokolle anhand von Zielen wie vollständig qualifizierten Domänennamen. NAT-Regeln übersetzen eingehende Ziele. Diese Regeltypen beantworten unterschiedliche Fragen. Eine Netzwerkregel eignet sich für eine feste private Adresse und einen Port. Eine Anwendungsregel ist klarer, wenn in der Anforderung ein genehmigter Dienstendpunkt genannt wird. Verwenden Sie keine allgemein gefasste Netzwerkfreigabe, nur weil sie schnell erstellt ist.

Azure Firewall-Richtlinien bieten einen wiederverwendbaren Ort zur Verwaltung von Regelauflistungen und Einstellungen. Eine Richtlinie kann einer Firewall zugeordnet werden und von einer übergeordneten Richtlinie erben. So lassen sich eine zentrale Basisrichtlinie und eine engere regionale Richtlinie einrichten. Regelauflistungsgruppen strukturieren die Verwaltung und legen Prioritäten fest. Innerhalb einer Auflistung bestimmen die Reihenfolge der Regeln und die Aktion, ob Datenverkehr zugelassen oder verweigert wird. Überprüfen Sie die effektive Richtlinie und ihre Vererbung, wenn eine lokale Änderung scheinbar keine Wirkung hat. Azure Firewall Manager koordiniert Richtlinien und Bereitstellungen über Firewalls und sichere virtuelle Hubs hinweg. Die Firewall führt die Inspektion durch. Manager ist die Verwaltungsebene zur Organisation von Bereitstellungen und Richtlinien.

### Bereitstellungsvariante auswählen

Bei einem Hub-and-Spoke-Design wird eine Firewall üblicherweise im Hub platziert und ausgehender Datenverkehr aus den Spokes über benutzerdefinierte Routen dorthin geleitet. Der Hub benötigt das dokumentierte AzureFirewallSubnet, dessen Adressbereich die Bereitstellungsanforderungen der ausgewählten Firewallkonfiguration erfüllen muss. Halten Sie Workload-Subnetze vom Firewallsubnetz getrennt. Für bestimmte Verwaltungskonfigurationen kann ein dediziertes Verwaltungssubnetz erforderlich sein. Prüfen Sie vor der Genehmigung eines Adressplans die aktuellen Größen- und SKU-Anforderungen auf der Bereitstellungsseite.

Die SKU-Auswahl richtet sich nach den benötigten Funktionen und dem Datenverkehrsprofil. Vergleichen Sie die verfügbaren Funktionen, das Skalierungsverhalten, die Verfügbarkeitsanforderungen und das Betriebsmodell mit den Projektanforderungen. Gehen Sie nicht davon aus, dass jede Firewallfunktion in jeder SKU verfügbar ist oder dass eine Funktionsauswahl ohne Folgen für die Bereitstellung geändert werden kann. Prüfen Sie vor der Auswahl für eine Produktionsumgebung den aktuellen SKU-Vergleich von Microsoft. Firewall Manager kann Azure Firewall auch als gesicherten virtuellen Hub in einem Azure Virtual WAN-Hub bereitstellen. Diese Architektur wird über die Workflows von Virtual WAN und Manager verwaltet. Der virtuelle Hub wird dabei nicht wie ein gewöhnliches VNet-Subnetz behandelt.

### Richtlinienbereich und Betriebskontrolle

Verwenden Sie eine übergeordnete Richtlinie für Kontrollen, die einheitlich gelten müssen, etwa genehmigte ausgehende Ziele oder Einstellungen für Bedrohungsinformationen. Verknüpfen Sie eine untergeordnete Richtlinie, wenn eine Region zusätzliche Workload-spezifische Regeln benötigt. Dokumentieren Sie für jede Regelauflistungsgruppe die verantwortliche Person, die Priorität sowie das Ticket oder den Dienst, der die Regel begründet. Eine zentrale Richtlinie verringert Abweichungen, ersetzt jedoch weder die Routenprüfung noch die Diagnose oder das Änderungsmanagement.

Firewallprotokolle und -metriken sind wichtige Betriebsnachweise. Senden Sie Diagnosedaten an ein unterstütztes Ziel wie Log Analytics, wenn Untersuchungen und Warnungen dies erfordern. Prüfen Sie, ob die Diagnosekategorien und das Ziel aktiviert sind. Eine erfolgreiche Bereitstellung allein beweist weder, dass der Datenverkehrspfad durch die Firewall führt, noch, dass das Betriebsteam einen verweigerten Datenfluss sehen kann.

### Gängige Optionen vergleichen

| Anforderung | Geeignete Steuerung | Grund |
| --- | --- | --- |
| Einem Workload in einem Spoke Zugriff auf einen einzelnen privaten Dienstport erlauben | Netzwerkregel | Beim Ziel handelt es sich um eine Adresse und einen Transportport |
| Ausgehenden Datenverkehr zu benannten Webdiensten erlauben | Anwendungsregel | Die Richtlinie kann Ziele anhand von Anwendungsnamen festlegen |
| Einen Dienst über übersetzte eingehende Adressen veröffentlichen | NAT-Regel | Die Zieladresse oder der Zielport wird übersetzt |
| Eine Basisrichtlinie auf mehrere verwaltete Firewalls anwenden | Firewall-Richtlinie mit Manager | Die zentrale Richtlinienverwaltung ermöglicht eine einheitliche Administration |
| Datenverkehr in einem Virtual-WAN-Hub inspizieren | Bereitstellung als sicherer virtueller Hub | Die Firewall ist in die Virtual-WAN-Hubarchitektur integriert |

## So funktioniert es in der Praxis

Ein Änderungsticket fordert, dass der Claims-Spoke eine Anbieter-API über HTTPS erreicht und eine zentrale Basisrichtlinie weiterhin gilt. Das Netzwerkteam prüft zuerst, ob die Route des Spokes den standardmäßigen Internetdatenverkehr an die Hub-Firewall sendet. Anschließend erstellt es eine Richtlinie oder wählt eine vorhandene aus, fügt eine eng begrenzte Anwendungsregel hinzu, ordnet die Richtlinie zu und testet den tatsächlichen Pfad.

Das folgende Azure-CLI-Beispiel veranschaulicht, wie eine Richtlinie und eine Regelauflistungsgruppe erstellt werden. Ressourcennamen und Befehlsparameter sollten mit der installierten Version des Azure-CLI-Moduls abgeglichen werden, die in der Änderungsumgebung verwendet wird. Im Beispiel wird eine Anwendungsregel für ein benanntes HTTPS-Ziel verwendet, anstatt beliebigen ausgehenden TCP-Datenverkehr zu öffnen.

```bash
az network firewall policy create \
  --resource-group rg-network \
  --name claims-policy \
  --location eastus

az network firewall policy rule-collection-group create \
  --resource-group rg-network \
  --policy-name claims-policy \
  --name claims-egress \
  --priority 300
```

Fügen Sie im Portal oder in einer vorlagengerechten Bereitstellungsvorlage der Gruppe eine Anwendungsregelauflistung mit einer Zulassen-Aktion hinzu. Legen Sie als Quelladresse das Claims-Subnetz, als Protokoll HTTPS auf Port 443 und als Ziel den FQDN der Anbieter-API fest. Ordnen Sie die resultierende Richtlinie der Firewall zu. Das Beispiel erfindet absichtlich keinen Hostnamen des Anbieters. Die für das Ticket verantwortliche Person muss den exakten Endpunkt angeben, und das Anwendungsteam muss bestätigen, ob Umleitungen oder sekundäre Endpunkte verwendet werden.

Gehen Sie bei der Überprüfung in dieser Reihenfolge vor:

1. Prüfen Sie die effektive Routingtabelle auf einer Netzwerkschnittstelle eines Claims-Workloads. Vergewissern Sie sich, dass die Standardroute oder das benötigte spezifischere Präfix auf die private IP-Adresse der Firewall verweist.
2. Bestätigen Sie, dass die Firewall-Richtlinie der vorgesehenen Firewall zugeordnet ist und sich die Regel in der erwarteten Regelauflistungsgruppe befindet.
3. Prüfen Sie, ob das Quellsubnetz mit der tatsächlichen Workloadadresse und der Zielhostname mit der Anwendungsanforderung übereinstimmt.
4. Überprüfen Sie die Firewalldiagnosedaten für den Testzeitraum. Ein protokolliertes Verweigern kann auf eine Abweichung in der Richtlinie hinweisen. Fehlt ein Protokolleintrag, kann dies bedeuten, dass die Route die Firewall umgeht oder die Diagnose nicht konfiguriert ist.
5. Testen Sie die Anwendungsauflösung und TLS getrennt. Ein von der Firewall zugelassener Datenfluss beweist nicht, dass DNS, Zertifikate oder der Remotedienst fehlerfrei funktionieren.

Bei einem sicheren Virtual-WAN-Hub unterscheidet sich der Ablauf. Erstellen Sie einen virtuellen Hub oder wählen Sie einen vorhandenen aus, aktivieren Sie die Funktion für den gesicherten Hub über Firewall Manager, wählen Sie die Firewall-Bereitstellungseinstellungen aus und ordnen Sie eine Richtlinie zu. Konfigurieren Sie anschließend die Routingabsicht oder das Hub-Routing so, dass die gewünschten Datenverkehrsklassen durch die Inspektion geleitet werden. Bestätigen Sie, welcher Datenverkehr durch den gesicherten Hub geleitet wird und welcher lokal bleibt. So vermeiden Sie die falsche Annahme, dass allein die Zuordnung einer Richtlinie alle Routen ändert.

### Beispielprüfung von Firewall-Nachweisen

Eine Route zur Firewall ist nur ein Teil des Nachweises. Prüfen Sie die effektive Route der Arbeitslast-NIC für das genaue Ziel und bestätigen Sie, dass der nächste Hop auf die vorgesehene Firewall zeigt. Prüfen Sie dann, ob die Firewall der erwarteten Richtlinie zugeordnet ist und ob Regelsammlungsgruppe und Prioritäten aktiv sind. Eine Regel kann in einer Richtlinienversion korrekt sein, aber wirkungslos bleiben, wenn diese Richtlinie nicht der Firewall zugeordnet ist, die den Datenverkehr empfängt. Bestätigen Sie die Quelladresse und den Ziel-FQDN der Anwendungsanfrage einschließlich aller dokumentierten Weiterleitungen oder zusätzlichen Hostnamen.

Verwenden Sie ein kurzes, kontrolliertes Testfenster und vergleichen Sie den Zeitpunkt der Arbeitslastanfrage mit den Firewall-Diagnosedaten. Erscheint eine Verweigerung, halten Sie die Regel und den genauen Fluss fest, bevor Sie eine gezielte Änderung beantragen. Erscheint kein Ereignis, prüfen Sie, ob die Diagnosedaten die relevanten Kategorien abdecken und ob die Route tatsächlich durch die Firewall führte. Testen Sie nach jeder genehmigten Änderung denselben Hostnamen erneut und prüfen Sie sowohl das Netzwerkereignis als auch die Anwendungsantwort. Ein zugelassenes Firewall-Ereignis beweist nicht, dass DNS, TLS oder der Anbieterdienst funktioniert hat.
:::predict Das Claims-Subnetz hat eine Route zur Hub-Firewall. Seine HTTPS-Anfrage an eine Anbieter-API läuft jedoch in eine Zeitüberschreitung und im Firewallprotokoll erscheint kein Verweigerungsereignis. Was sollte die für die Änderung zuständige Person vor einer Lockerung der Regel prüfen?
Bestätigen Sie die effektive Route für die Quelle, die Zuordnung der Firewall-Richtlinie, die Diagnoseeinstellungen sowie den genauen Zielhostname und das Protokoll der Anwendungsregel. Ein fehlender Verweigerungseintrag kann bedeuten, dass der Datenverkehr die Firewall umgangen hat oder die Diagnosedaten das Testintervall nicht abdecken. Vergleichen Sie eine zeitlich erfasste Anfrage mit Firewall- und Anwendungsprotokollen, bevor Sie die Richtlinie ändern. Ersetzen Sie eine Vorgabe mit benanntem Ziel nicht durch einen breit gefassten ausgehenden TCP-Zugriff.
:::

:::warning Häufige Fehler
- **Annehmen, dass eine Firewall-Bereitstellung Datenverkehr automatisch durch die Firewall leitet.** Prüfen Sie für jeden vorgesehenen Datenfluss die effektiven Routen und die Hub-Routingkonfiguration.
- **Eine Netzwerkregel für jedes Webziel verwenden.** Bevorzugen Sie eine Anwendungsregel, wenn die Richtlinie benannte Webdienste betrifft und das Protokoll unterstützt wird.
- **Workloadressourcen im Firewallsubnetz platzieren.** Halten Sie das erforderliche Firewallsubnetz dediziert und prüfen Sie die Adressgröße anhand der aktuellen Bereitstellungsrichtlinien.
- **Eine untergeordnete Richtlinie ändern, ohne die Vererbung zu prüfen.** Überprüfen Sie vor einer Regeländerung die Kette aus übergeordneter und untergeordneter Richtlinie sowie die effektive Priorität.
- **Manager mit der Datenebene verwechseln.** Firewall Manager organisiert und verwaltet Bereitstellungen. Azure Firewall wertet den Datenverkehr aus.
- **Annehmen, dass eine erfolgreiche Verbindung die Inspektion bestätigt.** Prüfen Sie Routen und Protokolle. Ein Workload kann ein Ziel über einen Umgehungspfad erreichen.
:::

:::exam-lens Prüfungsschwerpunkte
- Eine Datenverkehrsanforderung einer Netzwerk-, Anwendungs- oder NAT-Regel zuordnen.
- Eine unterstützte Firewall-SKU anhand dokumentierter Funktionen und Bereitstellungsanforderungen auswählen.
- Die Zuständigkeiten von Firewall-Richtlinie und Firewall Manager unterscheiden.
- Einen Hub-and-Spoke-Routenpfad beschreiben, der Datenverkehr durch Azure Firewall leitet.
- Erkennen, dass sichere Virtual-WAN-Hubs die passende Bereitstellungs- und Routingkonfiguration benötigen.
:::

## Zusammenfassung

- Azure Firewall ist ein verwalteter, zustandsbehafteter Netzwerksicherheitsdienst.
- Routen bestimmen, ob Datenverkehr zur Inspektion die Firewall erreicht.
- Netzwerk-, Anwendungs- und NAT-Regeln decken unterschiedliche Abgleichs- und Übersetzungsanforderungen ab.
- Die Firewall-Richtlinie speichert Regeln und Einstellungen. Firewall Manager koordiniert die Verwaltung.
- Für einen sicheren Virtual-WAN-Hub sind die passende Firewall-Richtlinie und Routingkonfiguration erforderlich.
- Überprüfen Sie effektive Routen, Richtlinienbereich, Diagnosedaten und Anwendungsverhalten getrennt voneinander.
