---
id: az700-l-connectivity-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-3
lang: fr
title: Appairages ExpressRoute, passerelles et opérations de routage
summary: Configurez les appairages du circuit et la connexion de la passerelle, puis analysez les routes, le chiffrement et la détection des défaillances.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Create and configure an ExpressRoute gateway
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-circuit-peerings
  title: ExpressRoute circuits and routing domains
  checked: '2026-12-12'
  expect:
  - Each peering consists of a pair of independent BGP sessions
  - An ExpressRoute circuit can have one or both peerings enabled
  - Each circuit has a fixed bandwidth
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-howto-linkvnet-portal-resource-manager
  title: Connect a VNet to an ExpressRoute circuit
  checked: '2026-12-12'
  expect:
  - Ensure that Azure private peering gets configured
  - link a virtual network to Azure ExpressRoute circuits
- url: https://learn.microsoft.com/en-us/cli/azure/network/express-route?view=azure-cli-latest
  title: Azure CLI ExpressRoute reference
  checked: '2026-12-12'
  expect:
  - Get the details of an express route peering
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
Une entreprise manufacturière dispose d’un circuit ExpressRoute actif, mais son nouveau réseau virtuel Azure ne peut pas communiquer avec le réseau de l’usine. Le circuit est indiqué comme provisionné, tandis que le fournisseur confirme que l’appairage privé est actif. L’ingénieur doit vérifier le chemin par couches, confirmer la connexion de la passerelle du réseau virtuel et corriger l’annonce des routes sans modifier le routage sans rapport avec les services publics Microsoft.
:::

## Ce qu’il faut savoir

### Les appairages sont des domaines de routage distincts

Un circuit ExpressRoute peut activer l’appairage privé Azure, l’appairage Microsoft, ou les deux. L’appairage privé transporte les routes des réseaux virtuels Azure privés connectés par l’intermédiaire d’une passerelle ExpressRoute. L’appairage Microsoft est destiné aux services publics Microsoft pris en charge. Chaque appairage comporte des sessions BGP redondantes. Le bon fonctionnement de la ressource de circuit ne prouve pas à lui seul que l’appairage approprié est configuré ni que les routes sont échangées.

Traitez les appairages comme des éléments de conception distincts. Pour l’appairage privé, planifiez les sous-réseaux côté client et côté Azure nécessaires à sa configuration, les valeurs ASN, les informations VLAN fournies par le fournisseur et les adresses BGP. Pour l’appairage Microsoft, vérifiez les services pris en charge, les exigences relatives aux préfixes publics et les filtres de routes dans les recommandations Microsoft à jour. Évitez d’annoncer un vaste ensemble de routes internes sur l’appairage des services publics Microsoft.

### Une passerelle relie un réseau virtuel à l’appairage privé

Le réseau virtuel a besoin d’une passerelle de réseau virtuel ExpressRoute et d’un objet de connexion qui relie cette passerelle au circuit. Le circuit et le réseau virtuel peuvent se trouver dans des abonnements distincts si les autorisations et la configuration requises sont en place. Le fournisseur de connectivité doit avoir activé le circuit et l’appairage privé doit être configuré avant que la connexion soit utile.

Le choix de la passerelle relève de la capacité et des fonctionnalités. Consultez les recommandations actuelles concernant les références SKU de passerelle pour le débit, la mise à l’échelle et l’éligibilité à FastPath. Un circuit de plus grande capacité ne permet pas automatiquement à une petite passerelle de transporter le même débit. Le plafond de bout en bout dépend notamment du circuit, de la passerelle, du fournisseur, de l’équipement de périphérie du client et des caractéristiques de la charge de travail. Utilisez des mesures et les recommandations publiées sur les références SKU, plutôt que d’assimiler la bande passante du circuit au débit de l’application.

### Les annonces de routes déterminent l’accessibilité

BGP échange dynamiquement les préfixes. L’équipement de périphérie du client annonce les routes locales à Microsoft, et Azure annonce les préfixes éligibles du réseau virtuel au client. Une route peut être absente parce que le réseau n’a pas été annoncé, que le réseau virtuel n’est pas connecté, que les espaces d’adressage se chevauchent ou qu’un filtre de routes intermédiaire l’a rejetée. Une route peut également exister, mais être supplantée par une route plus spécifique ou prioritaire.

Planifiez les préfixes annoncés avant de créer la connexion. Limitez l’ensemble de routes au strict nécessaire pour l’activité. Vérifiez les routes effectives et les routes apprises des deux côtés lorsque ces informations sont disponibles. Si une route manque, comparez le préfixe attendu à la table BGP réelle et à l’état de la connexion Azure. Ne commencez pas par modifier la référence SKU de la passerelle si la route n’a jamais été annoncée.

### Le chiffrement et BFD sont des contrôles supplémentaires

ExpressRoute fournit une connectivité privée, mais un transport privé ne signifie pas en soi que le trafic est chiffré de bout en bout. Si la stratégie exige le chiffrement, concevez une couche de superposition telle qu’IPsec sur la connexion privée et confirmez les configurations prises en charge aux deux extrémités. Cette couche consomme des ressources et peut modifier la MTU effective. Testez donc les paquets volumineux et le comportement des applications. Ne dites pas que le circuit est chiffré simplement parce qu’il évite l’Internet public.

La détection bidirectionnelle du transfert (BFD) permet de détecter les défaillances du chemin de transfert entre des pairs pris en charge plus rapidement que les temporisateurs BGP ordinaires de maintien de session. Elle doit être prise en charge et configurée sur l’ensemble du chemin concerné. BFD ne répare pas un circuit en panne, et un protocole de détection ne garantit pas la reprise de l’application. La convergence des routes, la capacité de secours et le comportement des nouvelles tentatives de la charge de travail doivent toujours être testés.

### Diagnostiquez la connexion dans l’ordre

Effectuez une vérification par couches : état de provisionnement du circuit chez le fournisseur, état du circuit Azure, état de l’appairage prévu, état de la session BGP, échange des routes, provisionnement de la passerelle, état de la connexion au réseau virtuel, routes effectives, puis contrôles de sécurité et comportement d’écoute de l’application. Cet ordre permet de distinguer un problème de plan de contrôle d’un problème de plan de données ou d’application.

| Symptôme | Premier élément à examiner | Couche probable |
| --- | --- | --- |
| Le circuit n’est pas provisionné | État du provisionnement chez le fournisseur et correspondance de la clé de service | Remise par le fournisseur |
| L’appairage est hors service | VLAN, ASN, adresses BGP et état de la session | Configuration de l’appairage |
| BGP est actif, mais le sous-réseau est inaccessible | Préfixes annoncés et routes effectives | Routage |
| Le circuit et les routes semblent opérationnels, mais le réseau virtuel est déconnecté | État de provisionnement de la passerelle et de la connexion | Connexion de la passerelle Azure |
| Le trafic léger fonctionne, mais les transferts volumineux se bloquent | MTU, fragmentation et comportement de la couche de superposition | Transfert des paquets |
| Le basculement dépasse la durée cible | Prise en charge de BFD, convergence des routes et chemin de secours | Opérations de résilience |

## Fonctionnement en pratique

Lors de la panne à l’usine, l’ingénieur consigne le préfixe du réseau virtuel en échec et une destination locale qui fonctionne. Il vérifie la ressource de circuit et confirme que le fournisseur a terminé le provisionnement. Il examine ensuite l’appairage privé et vérifie que les deux sessions BGP sont établies. La table des préfixes annoncés par le routeur client doit inclure les plages de l’usine, et Azure doit apprendre les routes prévues.

L’ingénieur vérifie ensuite que le réseau virtuel dispose d’une passerelle ExpressRoute et que sa connexion référence le bon circuit. Il s’assure que l’espace d’adressage du réseau virtuel ne chevauche pas les préfixes de l’usine. Sur une machine virtuelle de test, les routes effectives indiquent si le préfixe local attendu pointe vers la passerelle du réseau virtuel. Les règles de sécurité réseau et les paramètres du pare-feu de l’hôte ne sont vérifiés qu’une fois la route confirmée.

La demande de modification doit préciser la route attendue avant et après la correction :

```text
Destination : 10.80.0.0/16
Prochain saut attendu dans Azure : passerelle de réseau virtuel
Annonce attendue : périphérie client vers peering privé
Validation : route apprise par BGP, route effective de la VM, test TCP applicatif
Retour arrière : restaurer le filtre de préfixes approuvé précédent et revérifier la table BGP
```

Les préfixes ci-dessus sont des exemples. Ils doivent correspondre au plan d’adressage attribué à l’organisation. Si le chiffrement est requis, l’équipe réseau documente séparément les points de terminaison des tunnels, les algorithmes, la rotation des clés et les tests MTU, conformément à la conception Microsoft prise en charge. L’opérateur teste BFD et le basculement du circuit pendant une fenêtre planifiée, en mesurant la perte de routes et la reprise de l’application, au lieu de supposer qu’un indicateur BGP vert prouve le succès.

### Inspecter un appairage privé avec Azure CLI

Après avoir sélectionné le bon abonnement, interrogez l’état de l’appairage sans modifier la configuration :

```bash
az network express-route peering show \
  --circuit-name er-primary \
  --name AzurePrivatePeering \
  --resource-group rg-network \
  --output json
```

Utilisez l’état et les détails des préfixes retournés avec les données BGP des deux équipements réseau de périphérie. Cette requête ne peut pas prouver que le trafic de l’application dispose d’un chemin de retour valide.

### Cas pratique : conserver la route défaillante dans le chemin de peering privé

Le rapport du fournisseur confirme le circuit et le peering privé, mais le nouveau VNet ne peut pas joindre l'usine. Commencez par l'état de la connexion VNet, le déploiement de la passerelle et la route effective vers le préfixe de l'usine. Comparez le préfixe annoncé par le centre de données à celui appris par Azure, puis vérifiez l'annonce de retour pour la plage du VNet. Une route peut être absente, plus spécifique que prévu ou filtrée à une limite. Consignez les préfixes source et destination exacts ainsi que le prochain saut avant de modifier la configuration. N'incluez pas le peering public Microsoft dans ce diagnostic, car le chemin touché est privé ; le modifier ne corrigerait pas une passerelle VNet ou une route privée manquante et pourrait perturber des services sans rapport. Après une correction ciblée, vérifiez les deux sens depuis des points de terminaison représentatifs et confirmez que le routage des services publics reste inchangé. Le ticket doit consigner les routes apprises et le résultat du test afin que l'intégration de futurs VNet puisse réutiliser ces vérifications.

:::predict ExpressRoute est provisionné et le peering privé est actif, mais un nouveau VNet ne peut pas joindre l'usine ; les routes des services publics Microsoft sans rapport doivent rester inchangées. Que doit tracer l'ingénieur ?
Vérifiez la connexion de la passerelle ExpressRoute du VNet, le sous-réseau de passerelle et les annonces de routes du peering privé, puis inspectez les routes effectives dans les deux sens. Corrigez uniquement le chemin de préfixe privé manquant et retestez la destination de l'usine ; ne modifiez pas le peering Microsoft pour ce problème de joignabilité privée.
:::

:::warning Pièges fréquents
- Considérer l’appairage privé et l’appairage Microsoft comme interchangeables. Vérifiez la classe de trafic spécifiée par l’exigence.
- Supposer qu’un circuit actif signifie qu’un réseau virtuel est connecté. Vérifiez l’objet de passerelle et de connexion.
- Annoncer des préfixes incorrects ou qui se chevauchent. Comparez les tables BGP et les routes effectives avec IPAM.
- Choisir une passerelle uniquement en fonction de la bande passante du circuit. Évaluez séparément la capacité de la passerelle et les prérequis de FastPath.
- Affirmer qu’ExpressRoute chiffre les données par défaut. Ajoutez et validez une conception de chiffrement lorsque la stratégie l’exige.
- Considérer BFD comme une solution de résilience à lui seul. Il détecte les défaillances, mais le routage alternatif et la reprise de l’application restent nécessaires.
:::

:::exam-lens Points clés de l’examen
- Choisir l’appairage privé, l’appairage Microsoft ou les deux selon les exigences de la charge de travail.
- Connecter un réseau virtuel au moyen d’une passerelle et d’une connexion ExpressRoute.
- Recommander les annonces de routes et diagnostiquer les chemins manquants.
- Déterminer quand le chiffrement ou BFD est nécessaire et ce que chacun apporte.
- Distinguer les défaillances du fournisseur, du circuit, de l’appairage, de la passerelle, du routage et de la sécurité.
:::

## Résumé

- Les appairages sont des domaines de routage BGP distincts, chacun avec sa propre configuration.
- L’accès privé d’un réseau virtuel exige l’appairage privé et une connexion de passerelle.
- Les routes doivent être annoncées, apprises et sélectionnées sur l’ensemble du chemin.
- Le chiffrement exige une conception explicite prise en charge lorsqu’il est obligatoire.
- BFD peut améliorer la détection des défaillances, mais ne fournit pas de chemin alternatif.
- Dépannez dans l’ordre, de l’état du fournisseur au comportement de l’application.
