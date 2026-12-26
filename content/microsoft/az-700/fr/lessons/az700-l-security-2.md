---
id: az700-l-security-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-2
lang: fr
title: Déployer et gérer Azure Firewall et sécuriser les hubs
summary: Choisir les types de règles Azure Firewall, les architectures de déploiement et les portées des stratégies, puis valider le routage et
  la gestion avec Firewall Manager.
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

:::brief Scénario
Un assureur régional migre une application de gestion des sinistres vers Azure. La sécurité exige l’inspection du trafic sortant, la publication contrôlée du trafic entrant et un modèle de stratégie pouvant être examiné de manière centralisée. L’équipe réseau dispose d’un réseau virtuel hub et de plusieurs spokes de charge de travail, mais les règles résident actuellement dans des appliances distinctes et les tickets de modification sont difficiles à auditer. Cette leçon sélectionne une architecture Azure Firewall prise en charge et applique une stratégie à la portée appropriée.
:::

## Ce qu’il faut savoir

### Rôle du pare-feu et chemins du trafic

Azure Firewall est un service de sécurité réseau géré avec état. Il filtre le trafic selon les règles réseau, applicatives et de renseignement sur les menaces configurées. L’inspection avec état signifie que les paquets de retour d’une connexion autorisée sont suivis comme faisant partie de ce flux. Ce n’est pas un pare-feu hôte, et son placement dans un hub ne force pas automatiquement tous les paquets des spokes à le traverser. Les routes doivent diriger le trafic prévu vers le pare-feu, et celui-ci doit disposer de règles autorisant le flux.

Séparez les exigences par classes de trafic avant de choisir les règles. Les règles réseau correspondent aux conditions d’adresse, de protocole et de port. Les règles applicatives prennent en charge le trafic HTTP, HTTPS et d’autres protocoles applicatifs pris en charge en sortie, au moyen de destinations telles que des noms de domaine complets. Les règles NAT traduisent les destinations entrantes. Ces types de règles répondent à des besoins différents. Une règle réseau convient à une adresse privée et à un port fixes. Une règle applicative est plus claire lorsque l’exigence nomme un point de terminaison de service approuvé. N’utilisez pas une règle d’autorisation réseau trop large sous prétexte qu’elle est rapide à rédiger.

Les stratégies Azure Firewall offrent un emplacement réutilisable pour gérer les collections de règles et les paramètres. Une stratégie peut être associée à un pare-feu et hériter d’une stratégie parente, ce qui permet d’établir une base centrale et une stratégie régionale plus ciblée. Les groupes de collections de règles définissent une organisation administrative et des priorités. Dans une collection, l’ordre des règles et l’action déterminent si le trafic est autorisé ou refusé. Examinez la stratégie effective et son héritage lorsqu’une modification locale semble sans effet. Azure Firewall Manager coordonne les stratégies et les déploiements sur plusieurs pare-feu et hubs virtuels sécurisés. Le pare-feu effectue l’inspection. Manager est le plan de gestion qui organise les déploiements et les stratégies.

### Choisir l’architecture de déploiement

Une architecture hub et spoke place généralement un pare-feu dans le hub et dirige le trafic sortant des spokes vers celui-ci à l’aide de routes définies par l’utilisateur. Le hub doit comporter le sous-réseau documenté AzureFirewallSubnet, et sa plage d’adresses doit respecter les exigences de déploiement de la configuration de pare-feu sélectionnée. Gardez les sous-réseaux des charges de travail séparés du sous-réseau du pare-feu. Certaines configurations de gestion peuvent nécessiter un sous-réseau de gestion dédié. Avant d’approuver un plan d’adressage, validez les exigences de dimensionnement et de SKU en vigueur sur la page de déploiement.

Le choix du SKU dépend des fonctionnalités requises et du profil de trafic. Comparez les fonctionnalités disponibles, le comportement de mise à l’échelle, les besoins de disponibilité et le modèle opérationnel aux exigences du projet. Ne supposez pas que toutes les fonctionnalités du pare-feu existent dans chaque SKU, ni qu’un choix de fonctionnalités peut être modifié sans conséquences sur le déploiement. Consultez la comparaison actuelle des SKU de Microsoft avant de faire un choix pour la production. Firewall Manager peut également déployer Azure Firewall dans un hub Azure Virtual WAN sous la forme d’un hub virtuel sécurisé. Cette architecture est gérée par les flux de travail de Virtual WAN et de Manager. Le hub virtuel ne doit pas être traité comme un sous-réseau VNet ordinaire.

### Portée des stratégies et contrôle opérationnel

Utilisez une stratégie parente pour les contrôles qui doivent s’appliquer de manière cohérente, comme les destinations sortantes approuvées ou les paramètres de renseignement sur les menaces. Associez une stratégie enfant lorsqu’une région a besoin de règles supplémentaires propres à ses charges de travail. Documentez le propriétaire de chaque groupe de collections de règles, sa priorité et le ticket ou le service qui le justifie. Une stratégie centrale réduit les écarts, mais ne remplace ni l’examen des routes, ni les diagnostics, ni le contrôle des modifications.

Les journaux et les métriques du pare-feu constituent des éléments de preuve opérationnels importants. Envoyez les données de diagnostic vers une destination prise en charge, comme Log Analytics, lorsque les enquêtes et les alertes le nécessitent. Vérifiez que les catégories de diagnostic et la destination sont activées. La réussite d’un déploiement ne prouve pas à elle seule que le chemin de routage traverse le pare-feu ou qu’un flux refusé est visible par l’équipe des opérations.

### Comparer les choix courants

| Exigence | Contrôle approprié | Justification |
| --- | --- | --- |
| Autoriser une charge de travail d’un spoke à accéder à un port de service privé précis | Règle réseau | La destination est une adresse et un port de transport |
| Autoriser le trafic sortant vers des services Web nommés | Règle applicative | La stratégie peut exprimer les noms des applications de destination |
| Publier un service au moyen d’une adresse entrante traduite | Règle NAT | L’adresse ou le port de destination est traduit |
| Appliquer une base à plusieurs pare-feu gérés | Firewall Policy avec Manager | La gestion centralisée des stratégies favorise une administration cohérente |
| Inspecter le trafic dans un hub Virtual WAN | Déploiement d’un hub virtuel sécurisé | Le pare-feu est intégré à l’architecture de hub Virtual WAN |

## Fonctionnement en pratique

Un ticket de modification demande que le spoke de gestion des sinistres accède à l’API d’un fournisseur via HTTPS, tout en maintenant une base centrale. L’équipe réseau confirme d’abord que la route du spoke envoie le trafic Internet par défaut vers le pare-feu du hub. Elle crée ou sélectionne ensuite une stratégie, ajoute une règle applicative de portée restreinte, associe la stratégie et teste le chemin réel.

L’exemple Azure CLI suivant illustre la création d’une stratégie et d’un groupe de collections de règles. Vérifiez les noms des ressources et les paramètres de commande par rapport à la version du module Azure CLI installée dans l’environnement de modification. L’exemple utilise une règle applicative pour une destination HTTPS nommée au lieu d’ouvrir arbitrairement le trafic TCP sortant.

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

Dans le portail ou dans un modèle de déploiement correspondant à la version utilisée, ajoutez au groupe une collection de règles applicatives avec une action d’autorisation, une adresse source correspondant au sous-réseau de gestion des sinistres, le protocole HTTPS sur le port 443 et le nom de domaine complet de l’API du fournisseur. Associez la stratégie obtenue au pare-feu. L’exemple n’invente volontairement pas le nom d’hôte du fournisseur. Le responsable du ticket doit fournir le point de terminaison exact, et l’équipe applicative doit confirmer si des redirections ou des points de terminaison secondaires sont utilisés.

Suivez ces étapes de validation dans l’ordre :

1. Examinez la table de routage effective sur une interface de charge de travail dédiée aux sinistres. Vérifiez que la route par défaut ou le préfixe requis plus spécifique pointe vers l’adresse IP privée du pare-feu.
2. Confirmez que la stratégie de pare-feu est associée au pare-feu prévu et que la règle se trouve dans le groupe de collections attendu.
3. Vérifiez que le sous-réseau source correspond à l’adresse réelle de la charge de travail et que le nom d’hôte de destination correspond à la requête de l’application.
4. Examinez les diagnostics du pare-feu pour la période de test. Un refus journalisé peut révéler une incohérence de stratégie. L’absence de journal peut indiquer que la route contourne le pare-feu ou que les diagnostics ne sont pas configurés.
5. Testez séparément la résolution de l’application et TLS. Un flux autorisé par le pare-feu ne garantit pas que DNS, les certificats ou le service distant fonctionnent correctement.

Pour un hub Virtual WAN sécurisé, le flux de travail est différent. Créez ou sélectionnez le hub virtuel, activez la fonctionnalité de hub sécurisé avec Firewall Manager, choisissez les paramètres de déploiement du pare-feu, associez une stratégie, puis configurez l’intention de routage ou le routage du hub afin que les classes de trafic souhaitées traversent l’inspection. Confirmez quels trafics sont acheminés par le hub sécurisé et lesquels restent locaux. Cela évite de supposer à tort que la simple association d’une stratégie modifie toutes les routes.

### Revue des preuves du pare-feu

Une route vers le pare-feu ne constitue qu'une partie des preuves. Vérifiez la route effective de l'interface réseau de la charge de travail vers la destination exacte et confirmez que le prochain saut pointe vers le pare-feu prévu. Vérifiez ensuite que le pare-feu est associé à la stratégie attendue et que le groupe de collections de règles et ses priorités sont actifs. Une règle correcte dans une stratégie brouillon reste sans effet si cette stratégie n'est pas associée au pare-feu qui reçoit le trafic. Confirmez l'adresse source et le FQDN de destination de la requête applicative, y compris toute redirection documentée ou tout nom d'hôte secondaire.

Utilisez une fenêtre de test courte et contrôlée et comparez l'heure de la requête de la charge de travail aux diagnostics du pare-feu. Si un refus apparaît, consignez la règle et le flux exact avant de demander une modification ciblée. Si aucun événement n'apparaît, vérifiez que les diagnostics couvrent les catégories pertinentes et que la route a bien traversé le pare-feu. Après toute modification approuvée, retestez le même nom d'hôte et inspectez l'événement réseau ainsi que la réponse applicative. Un événement autorisé du pare-feu ne prouve pas que DNS, TLS ou le service fournisseur a réussi.
:::predict Le sous-réseau des sinistres a une route vers le pare-feu du hub, mais sa requête HTTPS vers une API fournisseur expire sans événement de refus dans les journaux du pare-feu. Que doit vérifier le responsable du changement avant d'élargir la règle ?
Confirmez la route effective de la source, l'association de la stratégie pare-feu, les paramètres de diagnostic et le nom d'hôte et protocole exacts de destination de la règle applicative. L'absence de refus peut indiquer que le trafic contourne le pare-feu ou que les diagnostics ne couvrent pas l'intervalle de test. Comparez une requête horodatée aux journaux du pare-feu et de l'application avant de modifier la stratégie. Ne remplacez pas une exigence de destination nommée par un accès TCP sortant général.
:::

:::warning Pièges courants
- **Considérer que le déploiement d’un pare-feu insère automatiquement le trafic dans son chemin.** Vérifiez les routes effectives et la configuration de routage du hub pour chaque flux prévu.
- **Utiliser une règle réseau pour chaque destination Web.** Préférez une règle applicative lorsque la stratégie concerne des services Web nommés et que le protocole est pris en charge.
- **Placer des ressources de charge de travail dans le sous-réseau du pare-feu.** Réservez le sous-réseau requis au pare-feu et vérifiez le dimensionnement des adresses conformément aux instructions de déploiement en vigueur.
- **Modifier une stratégie enfant sans vérifier l’héritage.** Examinez la chaîne des stratégies parentes et enfants ainsi que la priorité effective avant de modifier une règle.
- **Confondre Manager avec le plan de données.** Firewall Manager organise et gère les déploiements. Azure Firewall évalue le trafic.
- **Supposer qu’une connectivité réussie prouve l’inspection.** Vérifiez les routes et les journaux. Une charge de travail peut atteindre une destination en empruntant un chemin de contournement.
:::

:::exam-lens Points clés pour l’examen
- Associer une exigence de trafic à une règle réseau, applicative ou NAT.
- Choisir un SKU de pare-feu pris en charge en fonction des fonctionnalités documentées et des besoins de déploiement.
- Distinguer les responsabilités de Firewall Policy de celles de Firewall Manager.
- Décrire un chemin de routage hub et spoke qui envoie le trafic via Azure Firewall.
- Comprendre que les hubs Virtual WAN sécurisés exigent une configuration de déploiement et de routage appropriée.
:::

## Résumé

- Azure Firewall est un service de sécurité réseau géré avec état.
- Les routes déterminent si le trafic atteint le pare-feu pour y être inspecté.
- Les règles réseau, applicatives et NAT répondent à des besoins différents de correspondance et de traduction.
- Firewall Policy stocke les règles et les paramètres. Firewall Manager coordonne la gestion.
- Un hub Virtual WAN sécurisé nécessite la stratégie de pare-feu et la configuration de routage appropriées.
- Validez séparément les routes effectives, la portée des stratégies, les diagnostics et le comportement de l’application.
