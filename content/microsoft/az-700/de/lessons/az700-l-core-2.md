---
id: az700-l-core-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-2
lang: de
title: DNS-Namensauflösung und DNS-Zonen für VNet konfigurieren
summary: Azure-DNS oder benutzerdefiniertes DNS für ein VNet auswählen, das Verhalten der Namensauflösung konfigurieren und öffentliche sowie
  private DNS-Zonen für den passenden Namensraum verwenden.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-networks-name-resolution-for-vms-and-role-instances
  title: Azure Virtual Network name resolution (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure virtual networks support multiple name resolution methods
- url: https://learn.microsoft.com/en-us/azure/dns/private-dns-overview
  title: Azure Private DNS overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure Private DNS manages and resolves domain names in the virtual network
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
Ein Einzelhandelsunternehmen verlagert eine Webebene und eine Datenbank in ein neues Spoke-VNet. Die Webserver können öffentliche Websites auflösen, aber nicht den privaten Namen der Datenbank. Die Benutzer in den Zweigstellen sind weiterhin auf einen lokalen DNS-Server für interne Namen angewiesen. Sie benötigen ein Namensauflösungsdesign, das innerhalb von Azure und über die Hybridgrenze hinweg funktioniert.
:::

## Was Sie wissen müssen

### DNS ist eine eigene Abhängigkeit neben der IP-Erreichbarkeit

Eine erfolgreiche Route garantiert nicht, dass eine Anwendung ihr Ziel finden kann. Die Namensauflösung übersetzt einen Namen wie `orders-db.internal.example` in eine Adresse. Ein Client kann über eine Netzwerkverbindung verfügen und trotzdem scheitern, weil er den falschen Resolver abfragt, keine Zonenverknüpfung besteht oder er einen Datensatz für den falschen Endpunkt erhält.

Standardmäßig verwenden Azure-VMs Azure-DNS für die Namensauflösung. Azure-DNS kann Hostnamen innerhalb eines VNets und öffentliche Namen auflösen. Der Azure-Plattformresolver verwendet die spezielle Adresse 168.63.129.16. Diese Adresse ist eine virtuelle IP der Plattform und keine normale VM-Adresse, die einem Subnetz zugewiesen werden sollte. Die Azure-Namensauflösung ist für einfache VNet-Szenarien praktisch, macht jedoch beliebige private lokale Zonen nicht automatisch für Azure-Workloads sichtbar.

Ein VNet kann Azure-DNS oder IP-Adressen benutzerdefinierter DNS-Server verwenden. Die DNS-Serverkonfiguration gilt für die VMs im VNet. Wenn sich die DNS-Einstellung des VNets ändert, müssen bestehende VMs möglicherweise ihre DHCP-Lease erneuern oder neu gestartet werden, bevor sie die neue Resolverkonfiguration verwenden. Neue VMs erhalten die Einstellung während der Netzwerkkonfiguration. Planen Sie die Änderung als Aktualisierung mit Auswirkungen auf Clients und nicht als reine Änderung einer Portaleigenschaft.

### Azure-DNS oder benutzerdefiniertes DNS auswählen

Verwenden Sie Azure-DNS, wenn Workloads eine einfache VNet-Hostnamensauflösung und die Auflösung öffentlicher Namen benötigen und keine Abfrage einer zentralen Unternehmens-DNS-Plattform erforderlich ist. Verwenden Sie benutzerdefiniertes DNS, wenn das Unternehmen bestimmte bedingte Weiterleitungen, integrierte Verzeichnisnamensräume, Filterung oder eine zentralisierte Resolverrichtlinie benötigt. Ein benutzerdefinierter Resolver kann ein DNS-Server auf einer VM, ein über eine Verbindung erreichbarer lokaler Server oder Azure DNS Private Resolver sein.

Wenn ein VNet benutzerdefinierte DNS-Server verwendet, müssen diese Server erreichbar und so konfiguriert sein, dass sie alle benötigten Namensräume auflösen. Ein Server, der nur Unternehmenszonen kennt, kann öffentliche Abfragen beeinträchtigen, wenn er unbekannte Zonen nicht an einen geeigneten rekursiven Resolver weiterleitet. Ebenso können Anwendungen private Dienstadressen nicht finden, wenn ein Resolver zwar öffentliche Namen, aber keine privaten Azure-Zonen kennt. Dokumentieren Sie den Abfragepfad für jeden Namensraum.

### Öffentliche DNS-Zonen

Öffentliche Azure-DNS-Zonen hosten autoritative Datensätze, die im öffentlichen DNS-System veröffentlicht werden. Eine öffentliche Zone in Azure zu erstellen, delegiert eine Domäne nicht automatisch an Azure. Die Domänenregistrierungsstelle oder die übergeordnete DNS-Zone muss ihre Nameserverdatensätze auf die Nameserver verweisen lassen, die der Azure-DNS-Zone zugewiesen sind. Bis diese Delegierung eingerichtet ist, fragen externe Resolver möglicherweise weiterhin den vorherigen autoritativen Anbieter ab.

Ein öffentlicher Datensatz sollte Clients zum vorgesehenen öffentlichen Endpunkt leiten. Bei einem Dienst mit stabilem öffentlichem Frontend kann ein A- oder AAAA-Datensatz auf eine Adresse verweisen. Ein Alias-Datensatzsatz kann auf unterstützte Azure-Ressourcen verweisen und in unterstützten Fällen eine fest codierte Adresse vermeiden. DNS-Datensätze erstellen weder die Zielressource noch gewähren sie Netzwerkzugriff. Der Endpunkt muss vorhanden sein, den Datenverkehr annehmen und bei Verwendung von TLS ein Zertifikat besitzen, das dem angeforderten Hostnamen entspricht.

### Private DNS-Zonen und VNet-Verknüpfungen

Private Azure-DNS-Zonen ermöglichen die Namensauflösung innerhalb verknüpfter virtueller Netzwerke, ohne diese Datensätze in der öffentlichen DNS-Hierarchie offenzulegen. Eine private Zone eignet sich zur Diensterkennung zwischen privaten Workloads und dazu, einen privaten Dienstnamen einer privaten Endpunktadresse zuzuordnen. Eine private Zone muss mit einem VNet verknüpft sein, bevor VMs in diesem VNet Datensätze daraus über Azure-DNS auflösen können.

Eine private DNS-Zone kann mit mehreren VNets verknüpft werden, auch mit VNets in verschiedenen Abonnements, sofern Berechtigungen und Konfiguration dies zulassen. Die VNet-Verknüpfung legt den Geltungsbereich der Namensauflösung fest. Sie führt kein VNet-Peering durch, erstellt keine Routen und autorisiert keine Anwendungsverbindungen. Eine VM kann einen privaten Namen auflösen, aber die Adresse trotzdem nicht erreichen, wenn kein Netzwerkpfad oder keine Firewallberechtigung vorhanden ist.

Die automatische Registrierung ist eine Eigenschaft einer privaten Zonenverknüpfung, mit der unterstützte VM-Datensätze automatisch registriert werden können. Sie ist kein allgemeiner Registrierungsmechanismus für alle Azure-Ressourcen. Für eine private Zone, die für Private Endpoint DNS verwendet wird, gilt ein eigenes Integrationsmuster. Aktivieren Sie die automatische Registrierung nicht allein deshalb, weil eine Zone privat ist. Befolgen Sie die dokumentierten Zonennamen und Verknüpfungsmuster des Dienstes, um widersprüchliche Datensätze zu vermeiden.

### Den Auflösungspfad verstehen

Bei einer Azure-VM, die Azure-DNS verwendet, wird eine Abfrage für einen privaten Zonennamen beantwortet, wenn die betreffende Zone mit dem VNet verknüpft ist und der Datensatz vorhanden ist. Verwendet das VNet benutzerdefiniertes DNS, senden Clients die Abfrage stattdessen an diesen Server. Der benutzerdefinierte Server benötigt dann einen Weiterleitungs- oder Hostingpfad, um den privaten Azure-Namensraum aufzulösen. Durch die Verknüpfung der privaten Zone werden Abfragen eines beliebigen benutzerdefinierten DNS-Servers nicht automatisch umgeleitet.

Eine DNS-Architektur benötigt oft mehr als einen Namensraum: öffentliche Datensätze für Kunden, private Datensätze für interne Dienstendpunkte und lokal verwaltete Unternehmensdatensätze. Legen Sie fest, welcher Resolver für jede Zone autoritativ ist und welcher Resolver an einen anderen weiterleitet. Vermeiden Sie es, dieselbe private Zone an mehreren Stellen unabhängig mit inkonsistenten Datensätzen zu erstellen. Widersprüchliche autoritative Kopien liefern je nach Clientpfad unterschiedliche Antworten.

### Zonentypen und Resolveroptionen vergleichen

| Option | Sichtbarkeit und Rolle | Typischer Anwendungsfall |
| --- | --- | --- |
| Azure-DNS | Azure-Plattformresolver für VNet- und öffentliche Namensabfragen | Einfache Azure-Workloads ohne benutzerdefinierte Richtlinien |
| Benutzerdefinierter DNS-Server | Vom Unternehmen ausgewählter und für das VNet konfigurierter Resolver | Unternehmenszonen, bedingte Weiterleitung oder zentrale Kontrollen |
| Öffentliche Azure-DNS-Zone | Autoritative öffentliche Datensätze nach Einrichtung der Delegierung | Datensätze für internetseitig erreichbare Domänen |
| Private Azure-DNS-Zone | Private Datensätze, die über verknüpfte VNets sichtbar sind | Interne Namen und Datensätze privater Endpunkte |
| DNS Private Resolver | Verwaltete eingehende und ausgehende DNS-Weiterleitungsendpunkte | Hybride Namensauflösung ohne Betrieb von DNS-VMs |

## So funktioniert es in der Praxis

Das Einzelhandelsteam wählt eine private Zone namens `internal.example` für Workload-Datensätze aus und verknüpft sie mit dem Anwendungs-VNet. Azure-DNS bleibt für das VNet konfiguriert. Das Team erstellt einen A-Datensatz für `orders-db.internal.example`, der auf die private Adresse der Datenbank verweist, und überprüft ihn von einer VM im verknüpften VNet aus. Zusätzlich bestätigt es, dass eine Route und eine Netzwerksicherheitsregel der Anwendung die Verbindung zu dieser Adresse erlauben.

Eine VNet-Verknüpfung lässt sich mit Azure CLI erstellen. Das Beispiel setzt voraus, dass beide Ressourcen bereits vorhanden sind und der Betreiber berechtigt ist, das VNet mit der Zone zu verknüpfen.

```bash
az network private-dns link vnet create \
  --resource-group rg-dns-prod \
  --zone-name internal.example \
  --name link-app-east \
  --virtual-network vnet-app-east \
  --registration-enabled false
```

Die Auswahl `registration-enabled` ist beabsichtigt. Die Zone wird für Anwendungsdatensätze und Datensätze privater Endpunkte verwendet, nicht für die automatische Registrierung von VM-Hostnamen. Anschließend erstellt oder verwaltet der DNS-Administrator die erforderlichen Datensatzsätze nach dem dokumentierten Zonenverfahren. Ein Test von einer Azure-VM verwendet `nslookup orders-db.internal.example` und überprüft sowohl den zurückgegebenen Datensatz als auch den antwortenden Resolver.

Für Benutzer in Zweigstellen kann das Unternehmen nicht davon ausgehen, dass die Verknüpfung einer privaten Zone mit dem Azure-VNet das lokale DNS-Verhalten ändert. Das Design muss einen Weiterleitungspfad bereitstellen. Die nächste Lektion behandelt dies mit Azure DNS Private Resolver. Testen Sie während der Einführung jede Clientklasse: eine Azure-VM mit Azure-DNS, eine VM mit der aktuellen benutzerdefinierten DNS-Einstellung und eine lokale Arbeitsstation. Eine erfolgreiche Abfrage von einem Client beweist nicht, dass die anderen Abfragepfade konfiguriert sind.

Für eine öffentliche Kundendomäne hostet das Team die öffentliche Zone erst dann in Azure DNS, wenn die Delegierung der autoritativen Nameserver abgestimmt ist. Es überprüft den öffentlichen Datensatz über einen externen Resolver und stellt sicher, dass der Zielendpunkt und das TLS-Zertifikat bereit sind. Private und öffentliche Datensätze können verwandte Namen verwenden, aber das Team behandelt ihre autoritativen Zonen und die Sichtbarkeit für Clients als getrennte Designentscheidungen.

:::predict Die Webschicht löst öffentliche Namen auf, aber eine VM im neuen Spoke kann `orders-db.internal.example` nicht auflösen. Die Datenbank hat die private Adresse `10.22.4.10`. Was sollte die DNS-verantwortliche Person zuerst prüfen?

Bestätigen Sie, dass die private DNS-Zone `internal.example` den vorgesehenen A-Eintrag enthält und mit dem Anwendungs-VNet verknüpft ist. Lösen Sie den Namen von einer VM in diesem verknüpften VNet auf. Prüfen Sie anschließend Routing und Netzwerksicherheit getrennt, falls die zurückgegebene private Adresse nicht erreichbar ist. Eine erfolgreiche öffentliche Namensauflösung belegt weder den Zoneneintrag noch die VNet-Verknüpfung.
:::

```oca-lab
{
  "id": "az700-core2-private-dns-v1",
  "type": "branch",
  "title": "Private Namensauflösung und Erreichbarkeit getrennt prüfen",
  "start": "record",
  "nodes": {
    "record": {
      "prompt": "Öffentliche Namen werden vom Spoke aufgelöst, aber `orders-db.internal.example` nicht. Welche DNS-Prüfung ist der beste erste Schritt?",
      "choices": [
        {
          "label": "Prüfen Sie den A-Eintrag in `internal.example`, bestätigen Sie die Verknüpfung der Zone mit dem Anwendungs-VNet und testen Sie dort die Auflösung.",
          "verdict": "best",
          "outcome": "Das Ergebnis zeigt, ob die VM die vorgesehene private Datenbankadresse erhält.",
          "explain": "Ein Eintrag in einer privaten Zone ist für ein VNet über die passende Verknüpfung sichtbar. Eine erfolgreiche öffentliche DNS-Auflösung beweist nicht, dass die private Konfiguration vorhanden ist.",
          "next": "path"
        },
        {
          "label": "Ersetzen Sie das VNet-DNS-Konzept durch einen öffentlichen Eintrag für die private Datenbank.",
          "verdict": "avoid",
          "outcome": "Die Änderung würde das falsche Namensauflösungskonzept offenlegen und die Sichtbarkeit der privaten Zone nicht herstellen.",
          "explain": "Das Szenario erfordert private Namensauflösung für eine private Datenbankadresse."
        }
      ]
    },
    "path": {
      "prompt": "Die verknüpfte VM löst den Namen nun in `10.22.4.10` auf, aber die Anwendungsverbindung schlägt weiterhin fehl. Welche Nachweise sollte das Team als Nächstes prüfen?",
      "choices": [
        {
          "label": "Fügen Sie eine weitere Kopie desselben A-Eintrags hinzu, bevor Sie den Netzwerkpfad prüfen.",
          "verdict": "avoid",
          "outcome": "Der doppelte Eintrag behebt die fehlgeschlagene Verbindung zur aufgelösten Adresse nicht.",
          "explain": "Sobald die erwartete Adresse aufgelöst wird, geht es um die Netzwerkerreichbarkeit und nicht um doppelte DNS-Daten."
        },
        {
          "label": "Prüfen Sie die effektive Route und die zutreffende Netzwerksicherheitsregel für den Datenfluss von der Anwendung zur Datenbank.",
          "verdict": "best",
          "outcome": "Das Team kann einen DNS-Erfolg von einem getrennten Verbindungsfehler unterscheiden.",
          "explain": "Eine korrekte private Antwort belegt weder eine zulässige Route noch eine TCP-Verbindung."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- Annehmen, dass die DNS-Konfiguration Routen erstellt. Die Namensauflösung gibt eine Adresse zurück. Routing und Firewallregeln bestimmen weiterhin, ob der Client sie erreichen kann.
- Eine DNS-Servereinstellung des VNets ändern und erwarten, dass sich jede laufende VM sofort umstellt. Planen Sie je nach Bedarf eine DHCP-Aktualisierung oder einen VM-Neustart ein.
- Eine private DNS-Zone verknüpfen und erwarten, dass ein benutzerdefinierter DNS-Server sie automatisch abfragt. Konfigurieren Sie einen Weiterleitungspfad für Clients, die benutzerdefinierte Resolver verwenden.
- Eine öffentliche Zone erstellen, ohne die Delegierung bei der übergeordneten Zone oder Registrierungsstelle zu aktualisieren. Die Zone ist erst nach der Delegierung im Internet autoritativ.
- Die automatische Registrierung einer privaten Zone für einen Anwendungsfall aktivieren, der explizite Dienstdatensätze erfordert. Verwenden Sie das Registrierungsverhalten, das dem Zweck der Zone entspricht.
- Annehmen, dass Azure-DNS alle privaten Unternehmensnamensräume auflöst. Richten Sie für diese Zonen einen benutzerdefinierten oder verwalteten Weiterleitungspfad ein.
:::

:::exam-lens Prüfungsschwerpunkte
- Azure-DNS oder benutzerdefiniertes DNS anhand der Namensquellen und Richtlinienanforderungen auswählen.
- Öffentliche autoritative Zonen von privaten, mit VNets verknüpften Zonen unterscheiden.
- Erkennen, was eine VNet-Verknüpfung bewirkt und was nicht.
- Automatische Registrierung nur für unterstützte Szenarien zur VM-Registrierung auswählen.
- Den Resolverpfad nachvollziehen, wenn Azure- und lokale Clients dieselben privaten Namen benötigen.
:::

## Zusammenfassung

- Die Namensauflösung ist eine unabhängige Abhängigkeit neben dem Netzwerk-Routing.
- Azure-DNS ist der Standardresolver für VNets. Für benutzerdefiniertes DNS ist ein vollständiger Abfragepfad erforderlich.
- Öffentliche DNS-Zonen benötigen eine Domänendelegierung, um extern autoritativ zu werden.
- Private DNS-Zonen werden über verknüpfte VNets aufgelöst und bleiben vom öffentlichen DNS getrennt.
- Zonenverknüpfungen schaffen keine Konnektivität und konfigurieren beliebige benutzerdefinierte DNS-Server nicht neu.
- Überprüfen Sie die Namensauflösung nach jeder DNS-Änderung über jeden Clientpfad.
