---
id: az700-l-security-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-1
lang: de
title: Azure-Netzwerksicherheitskontrollen anwenden und Fehler beheben
summary: Mit NSGs und ASGs Workload-Datenverkehr filtern, Entscheidungen mit IP flow verify diagnostizieren und Sicherheitsfunktionen von Bastion
  und VNet Manager passend auswählen.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/network-security-groups-overview
  title: Azure network security groups overview (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - A network security group contains security rules
  - lower numbers have higher priority
  - Rules are processed in priority order
- url: https://learn.microsoft.com/en-us/azure/virtual-network/application-security-groups
  title: Application security groups (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - network interfaces assigned to an application security group
  - group virtual machines and define network security policies based on those groups
- url: https://learn.microsoft.com/en-us/azure/network-watcher/diagnose-vm-network-traffic-filtering-problem
  title: Diagnose a virtual machine network traffic filtering problem (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - Using the IP flow verify results, you determine the security rule
  - effective security rules for a network interface to determine
- url: https://learn.microsoft.com/en-us/azure/bastion/bastion-overview
  title: What is Azure Bastion? (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - supports all VMs in the virtual network using private IP addresses
  - your virtual machines don't need a public IP address
- url: https://learn.microsoft.com/en-us/azure/network-watcher/vnet-flow-logs-manage
  title: Manage Virtual Network Flow Logs (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - Create a flow log for your virtual network, subnet, or network interface
  - This flow log is saved in an Azure storage account
- url: https://learn.microsoft.com/en-us/azure/network-watcher/vnet-flow-logs-overview
  title: Virtual Network Flow Logs overview (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - log information about IP traffic flowing through a virtual network
  - Virtual network flow logs are a feature of Azure Network Watcher
- url: https://learn.microsoft.com/en-us/azure/virtual-network-manager/concept-security-admins
  title: Security admin rules in Azure Virtual Network Manager (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - security admin rules have a higher priority than NSGs
  - are evaluated before NSG rules
  - traffic evaluation terminates after the security admin rule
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
Ein Softwareunternehmen betreibt drei Anwendungsebenen über mehrere virtuelle Azure-Netzwerke hinweg. Bei einer neuen Bereitstellung liegen Web- und API-VMs in unterschiedlichen Subnetzen, und nach einer Änderung an einer Netzwerksicherheitsgruppe schlägt die API-Zustandsprüfung fehl. Das Sicherheitsteam möchte außerdem, dass Administratoren eine Verbindung zu Linux- und Windows-Computern herstellen können, ohne öffentliche Verwaltungsports offenzulassen. Sie müssen die blockierende Regel finden, die Datenverkehrsrichtlinie korrigieren und beschreiben, welche Kontrollen lokal und zentral gelten.
:::

## Was Sie wissen müssen

### Netzwerksicherheitsgruppen filtern Datenflüsse

Eine Netzwerksicherheitsgruppe (NSG) enthält eingehende und ausgehende Sicherheitsregeln. Eine Regel gleicht Eigenschaften des Datenverkehrs ab, etwa Quelle, Ziel, Protokoll, Portbereich, Richtung und Zugriffsaktion. Die Priorität bestimmt die Auswertungsreihenfolge. Eine niedrigere numerische Priorität wird vor einer höheren numerischen Priorität ausgewertet. Sobald eine passende Regel die Aktion bestimmt, setzen spätere Regeln sie nicht außer Kraft. Daher wird eine eng gefasste Zulassungsregel, die nach einer umfassenderen Ablehnungsregel platziert ist, möglicherweise nie erreicht.

Azure stellt Standardregeln in einer NSG bereit. Benutzerdefinierte Regeln können Vorrang vor diesen Standardregeln haben, wenn ihre Prioritäten zuerst ausgewertet werden. Prüfen Sie den effektiven Regelsatz, statt nur die benutzerdefinierten Einträge in der Ressource zu betrachten. NSGs können einem Subnetz und einer Netzwerkschnittstelle zugeordnet werden. Wenn beide Ebenen gelten, muss der Datenverkehr die relevanten Kontrollen an beiden Stellen passieren. Eine Zulassung auf einer Ebene hebt eine Ablehnung auf einer anderen Ebene nicht auf.

Bei der Analyse eines Datenflusses ist das zustandsbehaftete Verhalten wichtig. Wird eine eingehende Verbindung zugelassen, wird der Antwortdatenverkehr für diese Verbindung als Teil des bestehenden Datenflusses behandelt. Schließen Sie daraus nicht, dass jede Gegenrichtung eine passende umfassende eingehende Regel benötigt. Für neue Verbindungen, die in Gegenrichtung initiiert werden, müssen die Regeln für diese Richtung separat ausgewertet werden.

### Anwendungssicherheitsgruppen ordnen Regeln den Rollen zu

Mit einer Anwendungssicherheitsgruppe (ASG) können Sie in NSG-Regeln auf Netzwerkschnittstellen virtueller Computer anhand ihrer Anwendungsrolle verweisen. Statt wechselnde private IP-Adressen in mehreren Regeln zu wiederholen, fügen Sie die Schnittstellen Gruppen wie `asg-web` und `asg-api` hinzu und verwenden diese Gruppen dann als Quellen oder Ziele in unterstützten Regeln. Eine Regel kann festlegen, dass Web-Workloads API-Workloads am Anwendungsport erreichen dürfen, während anderer eingehender Datenverkehr weiterhin abgelehnt wird.

ASGs sind keine eigenständigen Firewalls. Sie dienen als Gruppenverweise, die von NSG-Regeln verwendet werden. Sie vereinfachen Richtlinien für wechselnde oder horizontal skalierte Workloads, aber Netzwerkschnittstellen und Regeln müssen weiterhin korrekt konfiguriert sein. Bestätigen Sie, dass die Schnittstellen den vorgesehenen ASGs zugeordnet sind und die Regel die richtige Richtung und den richtigen Zielport verwendet.

Erstellen Sie für die Bereitstellung die NSG, fügen Sie die genehmigten eingehenden oder ausgehenden Regeln hinzu und ordnen Sie die NSG dann dem vorgesehenen Subnetz oder der Netzwerkschnittstelle zu. Fügen Sie Netzwerkschnittstellen nur dann einer ASG hinzu, wenn sie sich im selben virtuellen Netzwerk wie die vorhandenen Schnittstellen der Gruppe befinden. Verweisen Sie anschließend in einer NSG-Regel auf die Gruppe. Prüfen Sie sowohl die Zuordnung der Regel als auch die Gruppenmitgliedschaft der Schnittstellen. Eine korrekt formulierte Regel hat keine Wirkung auf eine VM, die außerhalb ihres Geltungsbereichs liegt oder nicht Mitglied der referenzierten ASG ist.

### Vor Änderungen an Regeln erst diagnostizieren

IP flow verify in Network Watcher wertet einen bestimmten Datenfluss nach Art eines Fünf-Tupels anhand der effektiven Netzwerksicherheitskonfiguration für einen virtuellen Computer aus. Sie geben Richtung, Protokoll, lokale und entfernte Adressen sowie Ports an. Das Ergebnis zeigt an, ob der getestete Datenverkehr zugelassen oder abgelehnt wird, und nennt die verantwortliche Regel. Es handelt sich um eine punktuelle Diagnose für die angegebene VM und den angegebenen Datenfluss. Sie beweist weder den Zustand der Anwendung noch eine erfolgreiche Namensauflösung oder das Vorhandensein eines lauschenden Prozesses.

Effektive Sicherheitsregeln zeigen die Regeln, die auf eine Netzwerkschnittstelle angewendet werden, nachdem Azure die relevanten NSG-Zuordnungen und Standardregeln zusammengeführt hat. Verwenden Sie diese Ansicht, wenn Sie den vollständigen Regelsatz prüfen müssen. Die Verbindungstests in Network Watcher können bei einer umfassenderen Erreichbarkeitsdiagnose helfen. Für laufende Datenverkehrsaufzeichnungen verwenden Sie Virtual Network flow logs. Als Ziel können Sie ein virtuelles Netzwerk, ein Subnetz oder eine Netzwerkschnittstelle festlegen und ein Speicherkonto für die Aufzeichnungen auswählen. Für die Protokollierung muss der Ressourcenanbieter Microsoft.Insights registriert sein. Ein Datenflussdatensatz liefert Fakten zum Netzwerkverkehr und Auswertungsinformationen, mit denen sich unerwartete oder abgelehnte Datenflüsse finden lassen. Betrachten Sie Zeit, Quell- und Zieladressen, Ports, Protokoll, Richtung und Entscheidungskontext gemeinsam. Verwenden Sie den Datensatz zur Untersuchung von Trends oder zur Bestätigung des beobachteten Datenverkehrs, nicht als Ersatz für einen Test der aktuellen NSG-Entscheidung mit IP flow verify.

Der Portalablauf lautet: Network Watcher, Logs, Flow logs, Create. Wählen Sie als Protokolltyp Virtual network, legen Sie das Ziel und das Speicherkonto fest, konfigurieren Sie gegebenenfalls die Aufbewahrungsdauer, überprüfen Sie die Angaben und erstellen Sie das Protokoll. Die Außerbetriebnahme von NSG flow logs ist für den 30. September 2027 geplant. Microsoft dokumentiert die Migration zu Virtual Network flow logs. Neue Designs sollten daher die aktuelle VNet-Datenflussprotokollierung verwenden, sofern sie die Überwachungsanforderungen erfüllt.

### Bastion ändert den Verwaltungszugriffspfad

Azure Bastion ermöglicht den Zugriff auf virtuelle Computer über den Browser oder einen nativen Client anhand ihrer privaten IP-Adressen. Der Administrator stellt eine Verbindung mit dem Bastion-Dienst her, der das Ziel innerhalb des virtuellen Netzwerks erreicht. Dadurch muss jeder VM keine öffentliche IP-Adresse zugewiesen werden, und SSH oder RDP muss nicht direkt dem Internet ausgesetzt werden. Die NSG und das Routing der VM müssen den vorgesehenen Verwaltungsdatenfluss von Bastion zur VM weiterhin zulassen. Bastion macht Identitäten mit geringsten Berechtigungen, passende Autorisierung oder eine sichere Workload-Konfiguration nicht überflüssig.

Behalten Sie die Rollen im Blick: Bastion ist ein Verwaltungsverbindungsdienst, kein allgemeiner Anwendungs-Load Balancer und kein Ersatz für eine NSG. Der Dienst bietet Administratoren einen kontrollierten Zugriffspfad. Verwenden Sie NSGs, um Netzwerkdatenflüsse zu steuern, und Identitätskontrollen, um festzulegen, wer eine Bastion-Sitzung starten darf.

### Sicherheitsregeln für VNet Manager ermöglichen zentrale Richtlinien

Azure Virtual Network Manager kann Sicherheitsregeln für Administratoren auf ausgewählte Netzwerkgruppen anwenden. Diese Regeln werden vor NSG-Regeln ausgewertet und unterstützen die Aktionen Allow, Always Allow und Deny. Deny beendet den Datenfluss vor der NSG-Auswertung. Always Allow lässt den Datenfluss zu und beendet die weitere NSG-Auswertung. Allow übergibt den Datenverkehr an die NSG-Auswertung, in der eine NSG ihn weiterhin ablehnen kann. Diese Regeln dienen der zentralen Durchsetzung in verwalteten Netzwerkbereichen. NSGs bleiben für die workloadbezogene Filterung nützlich. Wenn eine zentrale Regel einen Datenfluss ablehnt, kann eine lokale NSG-Zulassung diesen Datenfluss nicht erfolgreich machen.

| Anforderung | Primäre Kontrolle | Auswertung oder bereitgestellte Funktion | Diagnosehinweis |
| --- | --- | --- | --- |
| Einen Port zwischen Workload-Ebenen zulassen | NSG, optional mit ASGs | Datenflusseigenschaften und Anwendungsrollengruppen | IP flow verify identifiziert eine passende Regel |
| VM-IP-Listen in Regeln für Ebenen vermeiden | ASGs, auf die NSG-Regeln verweisen | Mitgliedschaft von Netzwerkschnittstellen in Anwendungsgruppen | ASG-Mitgliedschaft und effektive Regeln prüfen |
| Zentrale Ablehnung über verwaltete virtuelle Netzwerke hinweg | Sicherheitsregel für Administratoren im VNet Manager | Zentrale Richtlinie vor der NSG-Auswertung | Geltungsbereich und Aktion der Administratorregel prüfen |
| Sicheren Administratorzugriff auf eine VM ermöglichen | Azure Bastion und Netzwerkkontrollen der VM | Sitzungspfad zur privaten Adresse der VM | Bastion-Konfiguration und Regeln auf VM-Seite prüfen |
| Auf einer VM-Schnittstelle angewendete Regeln prüfen | Effektive Sicherheitsregeln | Zusammengeführte Regeln aus den anwendbaren NSGs | Effektive Liste mit den erwarteten Zuordnungen vergleichen |

## So funktioniert es in der Praxis

Angenommen, `vm-web-01` unter `10.20.1.4` muss `vm-api-01` unter `10.20.2.5` über TCP 8443 aufrufen. Die NSG-Richtlinie sollte diesen spezifischen Datenfluss zulassen und nicht zugehörigen eingehenden Datenverkehr ablehnen. Ermitteln Sie vor einer Änderung, ob die NSG dem API-Subnetz, der API-NIC oder beiden zugeordnet ist. Prüfen Sie die effektiven Regeln für die API-NIC und erfassen Sie alle Sicherheitsregeln für Administratoren im VNet Manager, die für deren Netzwerkgruppe gelten.

Öffnen Sie im Portal Network Watcher, wählen Sie IP flow verify und dann den API-Computer sowie dessen Netzwerkschnittstelle aus. Geben Sie anschließend die Richtung inbound, TCP, die lokale IP-Adresse `10.20.2.5`, den lokalen Port `8443`, die entfernte IP-Adresse `10.20.1.4` und den für den Test verwendeten Client-Quellport ein. Im Ergebnis wird die Regel genannt, die den Datenfluss zugelassen oder abgelehnt hat. Wenn eine Ablehnungsregel gemeldet wird, vergleichen Sie deren Priorität und Geltungsbereich mit der genehmigten Anforderung für die Verbindung von Web zu API. Fügen Sie nicht einfach eine umfassende Zulassung von `VirtualNetwork` oder `Internet` hinzu, nur um die Prüfung erfolgreich zu machen.

Eine NSG-Regel kann ASGs verwenden, um die Beziehung zwischen Ebenen abzubilden. Eine eingehende Regel auf der API-Seite kann beispielsweise `asg-web` als Quelle und `asg-api` als Ziel festlegen, zusammen mit TCP und dem Zielport 8443. Die Schnittstellen müssen Mitglied dieser Gruppen sein. Verwendet die Regel stattdessen explizite Adressen, dokumentieren Sie, wie Änderungen an den Adressen gepflegt werden. Behalten Sie für alle anderen Quellen gemäß den Richtlinien der Organisation eine separate Ablehnungsvorgabe bei.

Führen Sie nach der genehmigten Regeländerung IP flow verify mit demselben Tupel erneut aus. Testen Sie anschließend den tatsächlichen Anwendungspfad. Bestätigen Sie, dass DNS den API-Namen in die vorgesehene Adresse auflöst, der API-Prozess auf 8443 lauscht und Host-Firewalls sowie Anwendungsautorisierung die Anfrage zulassen. IP flow verify beantwortet nur die Auswertung der Netzwerksicherheit in Azure für die angegebenen Eingaben. Das Tool weist nicht nach, dass der Dienst fehlerfrei ist.

Stellen Sie für eine Verwaltungssitzung Azure Bastion in der Zielarchitektur des virtuellen Netzwerks bereit oder verwenden Sie eine bestehende Instanz. Ein Benutzer wählt die VM aus und stellt über Bastion anhand der privaten Adresse der VM eine Verbindung her. Entfernen Sie unnötige öffentliche IP-Adressen und direkte Verwaltungsregeln für den Internetzugriff erst, nachdem Sie den Bastion-Pfad und die betrieblichen Zugriffsanforderungen bestätigt haben. Wenn der VNet Manager eine Always-Deny-Regel auf den Verwaltungsdatenfluss anwendet, prüfen Sie diese zentrale Richtlinie, bevor Sie die NSG der VM ändern. Eine lokale NSG-Änderung kann eine zuerst ausgewertete zentrale Ablehnung nicht außer Kraft setzen.

### Eine strukturierte Reihenfolge zur Fehlerbehebung

1. Bestätigen Sie Quell- und Zieladressen, Protokoll, Ports und Richtung des fehlerhaften Anwendungsdatenflusses.
2. Führen Sie IP flow verify für die Ziel-VM aus und halten Sie die benannte Regel sowie die Aktion fest.
3. Prüfen Sie die effektiven Sicherheitsregeln und die NSG-Zuordnungen für Subnetz und NIC.
4. Prüfen Sie, ob eine Sicherheitsregel für Administratoren im VNet Manager vor den NSG-Regeln gilt.
5. Ändern Sie nur die Regel, die der genehmigten Kommunikationsanforderung widerspricht.
6. Testen Sie den exakten Datenfluss erneut und überprüfen Sie anschließend DNS, Routing, Host-Firewall, lauschenden Prozess und Anwendungsautorisierung.

Diese Reihenfolge bindet die Diagnose an die tatsächliche Verbindung. Sie verhindert außerdem, dass Regeln für nicht zugehörigen Datenverkehr hinzugefügt werden oder eine Netzwerkzulassung mit einer fehlerfrei laufenden Anwendung verwechselt wird.

:::predict IP flow verify meldet, dass die NSG den API-Fluss zulässt. Das Paket erreicht den Dienst dennoch nicht. Das VNet gehört zu einer Netzwerkgruppe mit zentral verwalteten Sicherheitsregeln. Was sollte die Fachkraft prüfen, bevor sie die NSG ändert?
Prüfen Sie den Geltungsbereich und die Aktion der zutreffenden Sicherheitsadministratorregel in VNet Manager. Vergleichen Sie dann die effektiven Sicherheitsregeln an der API-Schnittstelle mit dem vorgesehenen Fluss. Eine zentrale Verweigerung wird vor den NSG-Regeln ausgewertet und kann durch eine lokale Zulassung nicht aufgehoben werden. Erlaubt die Sicherheitsauswertung den Fluss, prüfen Sie anschließend Route, Host-Firewall, Listener und Anwendung. Bewahren Sie das genaue Tupel und Ergebnis auf, statt eine weit gefasste NSG-Regel hinzuzufügen.
:::

:::warning Häufige Stolperfallen
- **Prioritäten falsch herum lesen.** Niedrigere numerische NSG-Prioritäten werden zuerst ausgewertet. Prüfen Sie vor dem Einfügen einer neuen Regel die Reihenfolge der effektiven Regeln.
- **Nur eine NSG betrachten.** Zuordnungen auf Subnetz- und NIC-Ebene können sich beide auf einen Datenfluss auswirken. Prüfen Sie die effektiven Regeln auf der Zielschnittstelle.
- **ASGs wie eigenständige Firewalls verwenden.** ASGs stellen für Regeln lediglich Verweise auf Anwendungsgruppen bereit. Erstellen oder aktualisieren Sie NSG-Regeln, die diese Gruppen verwenden.
- **Annehmen, IP flow verify teste die Anwendung.** Das Tool prüft die Sicherheitsentscheidung in Azure für den angegebenen Datenfluss. Prüfen Sie DNS, Routing, Host-Firewall und Dienstzustand separat.
- **SSH oder RDP der Einfachheit halber dem Internet öffnen.** Bevorzugen Sie Bastion oder einen genehmigten privaten Verwaltungspfad und lassen Sie nur erforderliche Datenflüsse zu.
- **Versuchen, eine zentrale Richtlinie mit einer NSG-Zulassung außer Kraft zu setzen.** Sicherheitsregeln für Administratoren im VNet Manager werden vor NSGs ausgewertet. Prüfen Sie ihren Geltungsbereich und ihre Aktion.
- **Neue Telemetrie auf Basis auslaufender NSG flow logs entwerfen.** Berücksichtigen Sie die angekündigte Außerbetriebnahme am 30. September 2027 und prüfen Sie VNet flow logs für neue Designs.
:::

:::exam-lens Prüfungsschwerpunkte
- Ermitteln, welche NSG-Regel anhand von Richtung, Adressen, Protokoll, Port und Priorität zu einem Datenfluss passt.
- ASGs verwenden, um Beziehungen zwischen Workloads auszudrücken, ohne jede VM-Adresse fest zu hinterlegen.
- IP flow verify und effektive Sicherheitsregeln richtig interpretieren und nicht als Tests des Anwendungszustands behandeln.
- Bastion auswählen, um Administratorzugriff ohne direkte öffentliche Verwaltungsexposition der VMs bereitzustellen.
- Erkennen, dass Sicherheitsregeln für Administratoren im VNet Manager vor NSG-Regeln ausgewertet werden.
- Die Außerbetriebnahme der NSG flow logs bei der Auswahl von Überwachungsfunktionen berücksichtigen.
:::

## Zusammenfassung

- NSGs filtern eingehende und ausgehende Netzwerkdatenflüsse anhand priorisierter Regeln.
- ASGs ermöglichen NSG-Regeln, auf Netzwerkschnittstellen anhand ihrer Anwendungsrolle zu verweisen.
- IP flow verify identifiziert für einen getesteten Datenfluss die passende Zulassungs- oder Ablehnungsregel.
- Effektive Regeln zeigen die auf eine Netzwerkschnittstelle angewendete NSG-Richtlinie.
- Bastion ermöglicht Administratorverbindungen zu privaten VM-Adressen.
- Sicherheitsregeln für Administratoren im VNet Manager gelten zentral vor NSGs.
- Für NSG flow logs ist der 30. September 2027 als Außerbetriebnahmedatum dokumentiert.
