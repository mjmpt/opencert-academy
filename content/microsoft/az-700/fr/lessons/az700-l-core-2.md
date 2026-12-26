---
id: az700-l-core-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-2
lang: fr
title: Configurer la résolution de noms des réseaux virtuels et les zones DNS
summary: Choisir le DNS fourni par Azure ou un DNS personnalisé pour un réseau virtuel, configurer le comportement de résolution des noms et utiliser
  des zones DNS publiques et privées pour l’espace de noms approprié.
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

:::brief Scénario
Une entreprise de vente au détail migre une couche Web et une base de données vers un nouveau réseau virtuel spoke. Les serveurs Web peuvent résoudre les sites publics, mais pas le nom privé de la base de données. Les utilisateurs des agences dépendent toujours d’un serveur DNS local pour les noms internes. Vous devez concevoir une résolution de noms qui fonctionne dans Azure et au-delà de la frontière hybride.
:::

## Ce que vous devez savoir

### Le DNS est une dépendance distincte de l’accessibilité IP

Une route fonctionnelle ne garantit pas qu’une application puisse trouver sa destination. La résolution des noms convertit un nom tel que `orders-db.internal.example` en adresse. Un client peut disposer d’une connectivité réseau et échouer malgré tout parce qu’il interroge le mauvais résolveur, n’a pas de lien vers la zone ou reçoit un enregistrement associé au mauvais point de terminaison.

Par défaut, les machines virtuelles Azure utilisent le DNS fourni par Azure pour la résolution des noms. Ce DNS peut résoudre les noms d’hôtes au sein d’un réseau virtuel ainsi que les noms publics. Le résolveur de la plateforme Azure utilise l’adresse spéciale 168.63.129.16. Cette adresse est une adresse IP virtuelle de la plateforme, et non l’adresse normale d’une machine virtuelle à placer dans un sous-réseau. La résolution des noms fournie par Azure est pratique pour les scénarios VNet de base, mais elle ne rend pas automatiquement accessibles aux charges de travail Azure les zones privées arbitraires hébergées sur site.

Un réseau virtuel peut utiliser le DNS fourni par Azure ou des adresses IP de serveurs DNS personnalisés. La configuration DNS du réseau virtuel s’applique aux machines virtuelles qu’il contient. Lorsqu’elle change, les machines virtuelles existantes peuvent nécessiter le renouvellement du bail DHCP ou un redémarrage avant d’utiliser la nouvelle configuration du résolveur. Les nouvelles machines virtuelles reçoivent ce paramètre lors de leur configuration réseau. Traitez ce changement comme une mise à jour qui affecte les clients, et non comme une simple modification de propriété dans le portail.

### Choisir le DNS fourni par Azure ou un DNS personnalisé

Utilisez le DNS fourni par Azure lorsque les charges de travail ont besoin d’une résolution simple des noms d’hôtes du réseau virtuel et des noms publics, sans exigence d’interroger une plateforme DNS d’entreprise centrale. Utilisez un DNS personnalisé lorsque l’organisation a besoin d’un transfert conditionnel spécifique, d’espaces de noms intégrés à un annuaire, d’un filtrage ou d’une stratégie de résolution centralisée. Un résolveur personnalisé peut être une machine virtuelle serveur DNS, un serveur local accessible par une connexion réseau ou Azure DNS Private Resolver.

Lorsqu’un réseau virtuel utilise des serveurs DNS personnalisés, ceux-ci doivent être accessibles et configurés pour résoudre tous les espaces de noms nécessaires. Un serveur qui ne connaît que les zones d’entreprise peut empêcher la résolution des noms publics s’il ne transfère pas les zones inconnues vers un résolveur récursif approprié. De même, un résolveur qui connaît les noms publics, mais pas les zones privées Azure, ne permet pas aux applications de trouver les adresses des services privés. Documentez le chemin des requêtes pour chaque espace de noms.

### Zones DNS publiques

Les zones publiques Azure DNS hébergent des enregistrements faisant autorité, publiés dans le système DNS public. La création d’une zone publique dans Azure ne délègue pas à elle seule un domaine à Azure. Le bureau d’enregistrement du domaine ou la zone DNS parente doit diriger ses enregistrements de serveurs de noms vers les serveurs de noms attribués à la zone Azure DNS. Tant que cette délégation n’existe pas, les résolveurs externes peuvent continuer à interroger l’ancien fournisseur faisant autorité.

Un enregistrement public doit diriger les clients vers le point de terminaison public prévu. Pour un service doté d’une interface publique stable, un enregistrement A ou AAAA peut référencer une adresse. Dans certains cas pris en charge, un jeu d’enregistrements alias peut référencer des ressources Azure et éviter une adresse codée en dur. Les enregistrements DNS ne créent pas la ressource cible et n’accordent pas l’accès réseau. Le point de terminaison doit exister, accepter le trafic et utiliser un certificat correspondant au nom d’hôte demandé lorsque TLS est utilisé.

### Zones DNS privées et liens vers les réseaux virtuels

Les zones Azure Private DNS fournissent une résolution de noms dans les réseaux virtuels liés, sans exposer leurs enregistrements dans la hiérarchie DNS publique. Une zone privée est utile pour la découverte de services entre charges de travail privées et pour associer un nom de service privé à l’adresse d’un point de terminaison privé. Une zone privée doit être liée à un réseau virtuel avant que les machines virtuelles de ce réseau puissent résoudre ses enregistrements avec le DNS fourni par Azure.

Une zone DNS privée peut être liée à plusieurs réseaux virtuels, y compris à des réseaux virtuels dans différents abonnements lorsque les autorisations et la configuration le permettent. Le lien VNet définit la portée de la résolution. Il n’établit pas d’appairage entre réseaux virtuels, ne crée pas de routes et n’autorise pas les connexions applicatives. Une machine virtuelle peut résoudre un nom privé, mais ne pas parvenir à atteindre l’adresse s’il n’existe aucun chemin réseau ou aucune autorisation de pare-feu.

L’inscription automatique est une propriété d’un lien vers une zone privée qui permet d’inscrire automatiquement les enregistrements de machines virtuelles prises en charge. Ce n’est pas un mécanisme général d’inscription pour toutes les ressources Azure. Une zone privée utilisée pour le DNS des points de terminaison privés suit son propre modèle d’intégration. N’activez pas l’inscription automatique simplement parce qu’une zone est privée. Suivez les noms de zone et les modèles de liaison documentés pour le service afin d’éviter les conflits d’enregistrements.

### Comprendre le chemin de résolution

Pour une machine virtuelle Azure qui utilise le DNS fourni par Azure, une requête portant sur le nom d’une zone privée reçoit une réponse si la zone concernée est liée au réseau virtuel et si l’enregistrement existe. Si le réseau virtuel utilise un DNS personnalisé, les clients envoient la requête à ce serveur. Le serveur personnalisé doit alors disposer d’un chemin de transfert ou d’hébergement pour résoudre l’espace de noms privé Azure. Le lien vers la zone privée ne redirige pas automatiquement les requêtes provenant d’un serveur DNS personnalisé quelconque.

Une architecture DNS nécessite souvent plusieurs espaces de noms : des enregistrements publics pour les clients, des enregistrements privés pour les points de terminaison de services internes et des enregistrements d’entreprise gérés sur site. Déterminez quel résolveur fait autorité pour chaque zone et quel résolveur transfère les requêtes à un autre. Évitez de créer la même zone privée indépendamment à plusieurs endroits avec des enregistrements incohérents. Des copies faisant autorité qui se contredisent renvoient des réponses différentes selon le chemin du client.

### Comparer les types de zones et les choix de résolveurs

| Option | Visibilité et rôle | Cas d’usage courant |
| --- | --- | --- |
| DNS fourni par Azure | Résolveur de la plateforme Azure pour les requêtes de noms du réseau virtuel et les requêtes publiques | Charges de travail Azure de base sans stratégie personnalisée |
| Serveur DNS personnalisé | Résolveur choisi par l’organisation et configuré sur le réseau virtuel | Zones d’entreprise, transfert conditionnel ou contrôles centralisés |
| Zone publique Azure DNS | Enregistrements publics faisant autorité après configuration de la délégation | Enregistrements de domaines accessibles depuis Internet |
| Zone Azure Private DNS | Enregistrements privés visibles par les réseaux virtuels liés | Noms internes et enregistrements de points de terminaison privés |
| DNS Private Resolver | Points de terminaison gérés pour le transfert DNS entrant et sortant | Résolution hybride sans exploiter de machines virtuelles DNS |

## Fonctionnement pratique

L’équipe de vente au détail choisit une zone privée nommée `internal.example` pour les enregistrements des charges de travail et la lie au réseau virtuel de l’application. Le DNS fourni par Azure reste configuré pour le réseau virtuel. L’équipe crée un enregistrement A pour `orders-db.internal.example` qui pointe vers l’adresse privée de la base de données, puis le valide depuis une machine virtuelle du réseau virtuel lié. Elle vérifie séparément qu’une route et une règle de sécurité réseau autorisent l’application à se connecter à cette adresse.

Un lien VNet peut être créé avec Azure CLI. L’exemple suppose que les deux ressources existent déjà et que l’opérateur a l’autorisation de lier le réseau virtuel à la zone.

```bash
az network private-dns link vnet create \
  --resource-group rg-dns-prod \
  --zone-name internal.example \
  --name link-app-east \
  --virtual-network vnet-app-east \
  --registration-enabled false
```

Le choix `registration-enabled` est délibéré. La zone sert aux enregistrements de l’application et des points de terminaison privés, et non à l’inscription automatique des noms d’hôtes des machines virtuelles. L’administrateur DNS crée ou gère ensuite les jeux d’enregistrements nécessaires selon le processus documenté pour la zone. Depuis une machine virtuelle Azure, un test utilise `nslookup orders-db.internal.example` et vérifie l’enregistrement renvoyé ainsi que le résolveur qui a répondu.

Pour les utilisateurs des agences, l’organisation ne peut pas supposer que le lien d’une zone privée au réseau virtuel Azure modifie le comportement du DNS sur site. La conception doit fournir un chemin de transfert, présenté dans la leçon suivante avec Azure DNS Private Resolver. Lors du déploiement, effectuez des tests depuis chaque catégorie de client : une machine virtuelle Azure utilisant le DNS fourni par Azure, une machine virtuelle utilisant la configuration DNS personnalisée actuelle et un poste de travail sur site. Une résolution réussie depuis un client ne prouve pas que les autres chemins de requête sont configurés.

Pour un domaine public destiné aux clients, l’équipe héberge la zone publique dans Azure DNS uniquement après avoir coordonné la délégation des serveurs de noms faisant autorité. Elle vérifie l’enregistrement public depuis un résolveur externe et s’assure que le point de terminaison cible et le certificat TLS sont prêts. Les enregistrements privés et publics peuvent utiliser des noms apparentés, mais l’équipe traite leurs zones faisant autorité et leur visibilité pour les clients comme des décisions de conception distinctes.

:::predict Le niveau Web résout les noms publics, mais une VM du nouveau spoke ne résout pas `orders-db.internal.example` ; la base de données a l'adresse privée `10.22.4.10`. Que doit d'abord vérifier le responsable DNS ?

Confirmez que la zone DNS privée `internal.example` contient l'enregistrement A prévu et qu'elle est liée au VNet applicatif. Résolvez le nom depuis une VM de ce VNet lié, puis vérifiez séparément le routage et la sécurité réseau si l'adresse privée retournée n'est pas joignable. La résolution d'un nom public ne prouve pas l'existence de l'enregistrement de zone privée ni de la liaison VNet.
:::

```oca-lab
{
  "id": "az700-core2-private-dns-v1",
  "type": "branch",
  "title": "Séparer la résolution de noms privée de la joignabilité",
  "start": "record",
  "nodes": {
    "record": {
      "prompt": "Les noms publics sont résolus depuis le spoke, mais pas `orders-db.internal.example`. Quelle vérification DNS faut-il effectuer en premier ?",
      "choices": [
        {
          "label": "Vérifier l'enregistrement A dans `internal.example`, confirmer que la zone est liée au VNet applicatif et tester la résolution depuis ce VNet.",
          "verdict": "best",
          "outcome": "Le résultat indique si la VM peut recevoir l'adresse privée prévue de la base de données.",
          "explain": "Un enregistrement de zone privée est visible d'un VNet via la liaison appropriée ; la réussite du DNS public ne prouve pas que la configuration privée existe.",
          "next": "path"
        },
        {
          "label": "Remplacer la conception DNS du VNet par un enregistrement public pour la base de données privée.",
          "verdict": "avoid",
          "outcome": "La modification exposerait une mauvaise conception de résolution de noms et ne rendrait pas la zone privée visible.",
          "explain": "Le scénario exige une résolution privée pour une adresse privée de base de données."
        }
      ]
    },
    "path": {
      "prompt": "La VM liée résout maintenant le nom en `10.22.4.10`, mais la connexion applicative échoue toujours. Quels éléments l'équipe doit-elle examiner ensuite ?",
      "choices": [
        {
          "label": "Ajouter une autre copie du même enregistrement A avant de vérifier le chemin réseau.",
          "verdict": "avoid",
          "outcome": "Le doublon d'enregistrement ne résout pas l'échec de connexion à l'adresse obtenue.",
          "explain": "Une fois l'adresse attendue résolue, la question restante concerne la joignabilité réseau, pas des données DNS en double."
        },
        {
          "label": "Examiner la route effective et la règle de sécurité réseau applicable au flux application-base de données.",
          "verdict": "best",
          "outcome": "L'équipe peut distinguer une réussite DNS d'une défaillance de connectivité distincte.",
          "explain": "Une réponse privée correcte ne prouve ni l'existence d'une route autorisée ni celle d'une connexion TCP."
        }
      ]
    }
  }
}
```

:::warning Erreurs fréquentes
- Supposer que la configuration DNS crée des routes. La résolution renvoie une adresse. Les routes et les règles de pare-feu déterminent toujours si le client peut l’atteindre.
- Modifier le paramètre de serveur DNS d’un réseau virtuel en s’attendant à ce que toutes les machines virtuelles en cours d’exécution changent immédiatement. Prévoyez un renouvellement DHCP ou un redémarrage de la machine virtuelle, selon le cas.
- Lier une zone DNS privée et s’attendre à ce qu’un serveur DNS personnalisé l’interroge automatiquement. Configurez un chemin de transfert pour les clients qui utilisent des résolveurs personnalisés.
- Créer une zone publique sans mettre à jour la délégation du domaine parent ou du bureau d’enregistrement. La zone ne fait pas autorité sur Internet tant que la délégation n’est pas configurée.
- Activer l’inscription automatique d’une zone privée pour un cas qui nécessite des enregistrements de service explicites. Utilisez le comportement d’inscription adapté à l’objectif de la zone.
- Supposer que le DNS fourni par Azure résout tous les espaces de noms privés de l’entreprise. Prévoyez une solution de transfert personnalisée ou gérée pour ces zones.
:::

:::exam-lens Points clés pour l’examen
- Choisir le DNS fourni par Azure ou un DNS personnalisé selon les sources de noms et les exigences de stratégie.
- Distinguer les zones publiques faisant autorité des zones privées liées aux réseaux virtuels.
- Déterminer ce qu’un lien VNet fait et ne fait pas.
- Réserver l’inscription automatique aux scénarios pris en charge d’inscription de machines virtuelles.
- Suivre le chemin du résolveur lorsque les clients Azure et sur site ont besoin des mêmes noms privés.
:::

## Résumé

- La résolution des noms est une dépendance distincte du routage réseau.
- Le DNS fourni par Azure est le résolveur VNet par défaut. Un DNS personnalisé nécessite un chemin de requête complet.
- Les zones DNS publiques nécessitent la délégation du domaine pour faire autorité à l’extérieur.
- Les zones DNS privées se résolvent par l’intermédiaire des réseaux virtuels liés et restent distinctes du DNS public.
- Les liens de zone ne créent pas de connectivité et ne reconfigurent pas les serveurs DNS personnalisés arbitraires.
- Après tout changement DNS, testez la résolution depuis chaque chemin client.
