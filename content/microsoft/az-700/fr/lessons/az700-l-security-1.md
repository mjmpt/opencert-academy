---
id: az700-l-security-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-1
lang: fr
title: Appliquer et dépanner les contrôles de sécurité réseau Azure
summary: Utilisez les NSG et les ASG pour filtrer le trafic des charges de travail, diagnostiquer les décisions avec la vérification du flux IP
  et choisir les capacités de sécurité de Bastion et de VNet Manager selon les besoins.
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

:::brief Scénario
Une société de logiciels possède trois niveaux d’application répartis sur plusieurs réseaux virtuels Azure. Un nouveau déploiement place des machines virtuelles Web et API dans des sous-réseaux différents, et le contrôle d’intégrité de l’API échoue après une modification du groupe de sécurité réseau. L’équipe de sécurité souhaite également que les administrateurs puissent se connecter aux machines Linux et Windows sans laisser ouverts des ports de gestion publics. Vous devez localiser la règle de blocage, corriger la stratégie de trafic et décrire quels contrôles s’appliquent localement et centralement.
:::

## Ce qu’il faut savoir

### Les groupes de sécurité réseau filtrent les flux

Un groupe de sécurité réseau (NSG) contient des règles de sécurité entrantes et sortantes. Une règle correspond aux propriétés du trafic, telles que la source, la destination, le protocole, la plage de ports, la direction et l’action d’accès. La priorité détermine l’ordre d’évaluation. Une priorité numérique plus basse est évaluée avant une priorité numérique plus élevée. Dès qu’une règle correspondante détermine l’action, les règles suivantes ne la remplacent pas. Par conséquent, une règle d’autorisation précise placée après une règle de refus plus générale peut ne jamais être évaluée.

Azure fournit des règles par défaut dans un NSG. Les règles personnalisées peuvent prendre le pas sur ces valeurs par défaut si leurs priorités sont évaluées en premier. Examinez l’ensemble des règles effectives plutôt que les seules entrées personnalisées de la ressource. Les NSG peuvent être associés à un sous-réseau et à une interface réseau. Lorsque les deux niveaux s’appliquent, le trafic doit passer les contrôles concernés aux deux endroits. Une autorisation à un niveau n’annule pas un refus à un autre niveau.

Le comportement avec état est important lors de l’analyse d’un flux. Si une connexion entrante est autorisée, le trafic de réponse pour cette connexion est traité comme faisant partie du flux établi. Ne déduisez pas que chaque direction inverse nécessite une règle entrante générale correspondante. Pour les nouvelles connexions initiées dans la direction inverse, évaluez séparément les règles de cette direction.

### Les groupes de sécurité des applications associent les règles aux rôles

Un groupe de sécurité des applications (ASG) permet de référencer les interfaces réseau des machines virtuelles par rôle applicatif dans les règles NSG. Au lieu de répéter des adresses IP privées susceptibles de changer dans plusieurs règles, placez les interfaces dans des groupes tels que `asg-web` et `asg-api`, puis utilisez ces groupes comme sources ou destinations dans les règles prises en charge. Une règle peut exprimer que les charges de travail Web peuvent accéder aux charges de travail API sur le port de l’application, tandis que le reste du trafic entrant demeure refusé.

Les ASG ne sont pas des pare-feu autonomes. Ce sont des références de regroupement utilisées par les règles NSG. Ils simplifient les stratégies pour les charges de travail évolutives ou mises à l’échelle, mais les interfaces réseau et les règles doivent toujours être correctement configurées. Vérifiez que les interfaces sont associées aux ASG prévus et que la règle utilise la bonne direction et le bon port de destination.

Pour le déploiement, créez le NSG, ajoutez les règles entrantes ou sortantes approuvées, puis associez le NSG au sous-réseau ou à l’interface réseau prévu. Ajoutez des interfaces réseau à un ASG uniquement si elles appartiennent au même réseau virtuel que les interfaces déjà présentes dans le groupe. Référencez ensuite le groupe dans une règle NSG. Vérifiez l’association de la règle et l’appartenance des interfaces. Une règle correctement rédigée n’a aucun effet sur une machine virtuelle qui se trouve hors de sa portée ou qui n’appartient pas à l’ASG référencé.

### Diagnostiquer avant de modifier les règles

La vérification du flux IP dans Network Watcher évalue un flux donné de type cinquplet par rapport à la configuration de sécurité réseau effective d’une machine virtuelle. Vous indiquez la direction, le protocole, les adresses locale et distante ainsi que les ports. Le résultat indique si le trafic testé est autorisé ou refusé et identifie la règle responsable. Il s’agit d’un diagnostic ponctuel pour la machine virtuelle et le flux fournis. Cela ne prouve pas que l’application est opérationnelle, que la résolution de noms a réussi ou qu’un processus est à l’écoute.

Les règles de sécurité effectives affichent les règles appliquées à une interface réseau après combinaison par Azure des associations NSG concernées et des règles par défaut. Utilisez-les lorsque vous devez examiner l’ensemble complet des règles. L’outil de dépannage des connexions de Network Watcher peut aider à diagnostiquer plus largement l’accessibilité. Pour conserver des enregistrements du trafic, utilisez les journaux de flux de réseau virtuel. Vous pouvez cibler un réseau virtuel, un sous-réseau ou une interface réseau, et choisir un compte de stockage pour les enregistrements. Le fournisseur de ressources Microsoft.Insights doit être inscrit pour activer la journalisation. Un enregistrement de flux fournit des faits sur le trafic réseau et des informations d’évaluation utiles pour localiser les flux inattendus ou refusés. Interprétez ensemble l’heure, les adresses source et de destination, les ports, le protocole, la direction et le contexte de la décision. Utilisez l’enregistrement pour étudier les tendances ou confirmer le trafic observé, et non à la place d’un test de la décision NSG actuelle avec la vérification du flux IP.

Dans le portail, le parcours est Network Watcher, Logs, Flow logs, Create. Sélectionnez Virtual network comme type de journal, choisissez la cible, sélectionnez le compte de stockage, configurez la rétention si cette option est disponible, vérifiez les paramètres, puis créez le journal. Le retrait des journaux de flux NSG est prévu pour le 30 septembre 2027. Microsoft documente la migration vers les journaux de flux de réseau virtuel. Les nouvelles conceptions doivent donc utiliser la capacité actuelle de journalisation des flux VNet lorsqu’elle répond au besoin de surveillance.

### Bastion modifie le chemin d’accès administratif

Azure Bastion fournit aux machines virtuelles un accès depuis un navigateur ou un client natif via leurs adresses IP privées. L’administrateur se connecte au service Bastion, qui atteint la machine virtuelle cible au sein du réseau virtuel. Cela évite d’attribuer une adresse IP publique à chaque machine virtuelle et d’exposer directement SSH ou RDP à Internet. Le NSG et le routage de la machine virtuelle doivent toujours autoriser le flux de gestion prévu entre Bastion et la machine virtuelle. Bastion ne supprime pas la nécessité d’appliquer le principe du moindre privilège aux identités, d’accorder les autorisations appropriées ou de configurer les charges de travail de manière sécurisée.

Gardez les rôles distincts : Bastion est un service de connectivité administrative, et non un équilibreur de charge applicatif général ni un remplacement du NSG. Il fournit un chemin d’accès contrôlé aux administrateurs. Utilisez les NSG pour régir les flux réseau et les contrôles d’identité pour déterminer qui peut lancer une session Bastion.

### Les règles d’administration de sécurité de VNet Manager fournissent une stratégie centrale

Azure Virtual Network Manager peut appliquer des règles d’administration de sécurité à des groupes de réseaux sélectionnés. Ces règles sont évaluées avant les règles NSG et prennent en charge les actions Allow, Always Allow et Deny. Une action Deny interrompt le flux avant l’évaluation du NSG. Always Allow autorise le flux et interrompt l’évaluation des règles NSG suivantes. Allow transmet le trafic à l’évaluation NSG, où un NSG peut encore le refuser. Leur rôle est d’appliquer une stratégie centrale sur les périmètres réseau gérés. Les NSG restent utiles pour le filtrage propre aux charges de travail. Si une règle centrale refuse un flux, une autorisation NSG locale ne peut pas permettre à ce flux d’aboutir.

| Besoin | Contrôle principal | Ce qu’il évalue ou fournit | Indice de diagnostic |
| --- | --- | --- | --- |
| Autoriser un port entre les niveaux de charge de travail | NSG, éventuellement avec des ASG | Propriétés du flux et groupes par rôle applicatif | La vérification du flux IP identifie une règle correspondante |
| Éviter de gérer des listes d’adresses IP de machines virtuelles dans les règles par niveau | ASG référencés par les règles NSG | Appartenance des interfaces réseau aux groupes applicatifs | Inspecter l’appartenance aux ASG et les règles effectives |
| Refuser centralement le trafic entre des réseaux virtuels gérés | Règle d’administration de sécurité VNet Manager | Stratégie centrale avant l’évaluation NSG | Vérifier le périmètre et l’action de la règle d’administration |
| Sécuriser l’accès administratif à une machine virtuelle | Azure Bastion et contrôles réseau de la machine virtuelle | Chemin de session vers l’adresse privée de la machine virtuelle | Vérifier la configuration de Bastion et les règles côté machine virtuelle |
| Examiner les règles appliquées à une interface de machine virtuelle | Règles de sécurité effectives | Règles combinées de tous les NSG applicables | Comparer la liste effective aux associations prévues |

## Fonctionnement en pratique

Supposons que `vm-web-01` à l’adresse `10.20.1.4` doive appeler `vm-api-01` à l’adresse `10.20.2.5` sur TCP 8443. La stratégie NSG doit autoriser ce flux précis et refuser le trafic entrant sans rapport avec celui-ci. Avant toute modification, déterminez si le NSG est associé au sous-réseau de l’API, à l’interface réseau de l’API ou aux deux. Examinez les règles effectives de l’interface réseau de l’API et consignez les règles d’administration de sécurité de VNet Manager qui couvrent son groupe réseau.

Dans le portail, ouvrez Network Watcher, choisissez IP flow verify, sélectionnez la machine virtuelle API et son interface réseau, puis indiquez la direction entrante, TCP, l’adresse IP locale `10.20.2.5`, le port local `8443`, l’adresse IP distante `10.20.1.4` et le port source client utilisé pour le test. Le résultat nomme la règle qui a autorisé ou refusé le flux. Si une règle de refus est signalée, comparez sa priorité et son périmètre au besoin approuvé de communication entre le Web et l’API. N’ajoutez pas une autorisation générale depuis `VirtualNetwork` ou `Internet` dans le seul but de faire réussir la sonde.

Une règle NSG peut utiliser des ASG pour représenter la relation entre les niveaux. Par exemple, une règle entrante côté API peut définir `asg-web` comme source et `asg-api` comme destination, avec TCP et le port de destination 8443. Les interfaces doivent appartenir à ces groupes. Si la règle utilise plutôt des adresses explicites, documentez la procédure de mise à jour lors des changements d’adresses. Maintenez une politique distincte de refus pour toutes les autres sources, conformément à la politique de l’organisation.

Après la modification de règle approuvée, relancez la vérification du flux IP pour le même tuple. Testez ensuite le chemin réel de l’application. Vérifiez que le DNS résout le nom de l’API en l’adresse prévue, que le processus API est à l’écoute sur 8443, et que les pare-feu de l’hôte et l’autorisation de l’application permettent la requête. La vérification du flux IP répond uniquement à la question de l’évaluation de sécurité réseau Azure pour les valeurs saisies. Elle ne confirme pas que le service est sain.

Pour une session de gestion, déployez ou utilisez Azure Bastion dans la conception du réseau virtuel cible. Un utilisateur sélectionne la machine virtuelle et s’y connecte par Bastion à l’aide de son adresse privée. Supprimez les adresses IP publiques inutiles et les règles de gestion directe depuis Internet uniquement après avoir confirmé le chemin Bastion et les exigences d’accès opérationnel. Si VNet Manager applique une règle de refus permanent au flux de gestion, examinez cette stratégie centrale avant de modifier le NSG de la machine virtuelle. Une modification du NSG local ne peut pas remplacer un refus central évalué en premier.

### Un ordre de dépannage rigoureux

1. Confirmez les adresses source et de destination, le protocole, les ports et la direction du flux applicatif en échec.
2. Exécutez la vérification du flux IP sur la machine virtuelle cible et consignez le nom de la règle ainsi que son action.
3. Examinez les règles de sécurité effectives et les associations NSG du sous-réseau et de l’interface réseau.
4. Vérifiez si une règle d’administration de sécurité VNet Manager s’applique avant les règles NSG.
5. Modifiez uniquement la règle qui entre en conflit avec le besoin de communication approuvé.
6. Testez de nouveau le flux exact, puis validez le DNS, le routage, le pare-feu de l’hôte, le processus à l’écoute et l’autorisation de l’application.

Cet ordre relie le diagnostic à la connexion réelle. Il évite aussi d’ajouter des règles pour du trafic sans rapport avec celui-ci ou de confondre une décision d’autorisation réseau avec le bon fonctionnement d’une application.

:::predict IP flow verify indique que le flux API est autorisé par son NSG, mais le paquet n'atteint pas le service. Le VNet appartient à un groupe réseau avec des règles de sécurité gérées centralement. Que doit inspecter l'ingénieur avant de modifier le NSG ?
Examinez le périmètre et l'action de la règle d'administration de sécurité VNet Manager applicable, puis comparez les règles effectives de l'interface API au flux prévu. Un refus central est évalué avant les règles NSG ; une autorisation locale ne peut pas le remplacer. Si l'évaluation de sécurité autorise le flux, poursuivez avec le routage, le pare-feu de l'hôte, l'écouteur et l'application. Conservez le tuple exact et le résultat au lieu d'ajouter une règle NSG générale.
:::

:::warning Pièges fréquents
- **Lire les priorités à l’envers.** Les priorités NSG ayant les valeurs numériques les plus basses sont évaluées en premier. Vérifiez l’ordre effectif des règles avant d’en insérer une nouvelle.
- **N’examiner qu’un seul NSG.** Les associations au sous-réseau et à l’interface réseau peuvent toutes deux influer sur un flux. Examinez les règles effectives sur l’interface cible.
- **Utiliser les ASG comme des pare-feu autonomes.** Les ASG fournissent uniquement des références de groupes applicatifs pour les règles. Créez ou mettez à jour les règles NSG qui les utilisent.
- **Supposer que la vérification du flux IP teste l’application.** Elle vérifie la décision de sécurité Azure pour le flux fourni. Vérifiez séparément le DNS, le routage, le pare-feu de l’hôte et l’état du service.
- **Ouvrir SSH ou RDP à Internet par commodité.** Préférez Bastion ou un chemin de gestion privé approuvé et ne conservez que les flux nécessaires.
- **Essayer de remplacer une stratégie centrale par une autorisation NSG.** Les règles d’administration de sécurité de VNet Manager sont évaluées avant les NSG. Vérifiez leur périmètre et leur action.
- **Concevoir une nouvelle télémétrie autour des journaux de flux NSG en cours de retrait.** Vérifiez le retrait annoncé pour le 30 septembre 2027 et évaluez les journaux de flux VNet pour les nouvelles conceptions.
:::

:::exam-lens Points clés de l’examen
- Déterminez quelle règle NSG correspond à un flux en fonction de sa direction, de ses adresses, de son protocole, de son port et de sa priorité.
- Utilisez les ASG pour exprimer les relations entre les charges de travail sans coder en dur l’adresse de chaque machine virtuelle.
- Interprétez la vérification du flux IP et les règles de sécurité effectives sans les considérer comme des tests de l’état de l’application.
- Choisissez Bastion pour fournir un accès administratif sans exposer directement les machines virtuelles à la gestion publique.
- Sachez que les règles d’administration de sécurité de VNet Manager sont évaluées avant les règles NSG.
- Tenez compte du retrait des journaux de flux NSG lors du choix des capacités de surveillance.
:::

## Résumé

- Les NSG filtrent les flux réseau entrants et sortants au moyen de règles hiérarchisées par priorité.
- Les ASG permettent aux règles NSG de référencer les interfaces réseau par rôle applicatif.
- La vérification du flux IP identifie la règle d’autorisation ou de refus correspondante pour un flux testé.
- Les règles effectives révèlent la stratégie NSG appliquée à une interface réseau.
- Bastion fournit une connectivité administrative aux adresses privées des machines virtuelles.
- Les règles d’administration de sécurité de VNet Manager s’appliquent centralement avant les NSG.
- Le retrait des journaux de flux NSG est prévu pour le 30 septembre 2027.
