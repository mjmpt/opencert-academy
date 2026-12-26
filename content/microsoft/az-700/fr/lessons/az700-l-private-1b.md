---
id: az700-l-private-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-private-1
lang: fr
title: Intégrer des points de terminaison privés avec DNS et des réseaux hybrides
summary: Planifier le DNS privé, le transfert des requêtes vers un résolveur, les routes et l’accès depuis le réseau local aux points de terminaison
  privés tout en conservant les noms d’hôte des services.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/private-link/private-endpoint-dns
  title: Azure Private Endpoint DNS configuration (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - correctly configure your DNS settings to resolve the private endpoint IP address
  - A private DNS zone can be linked to your virtual network
  - DNS resolution and access control are independent
- url: https://learn.microsoft.com/en-us/azure/private-link/private-endpoint-overview
  title: What is a private endpoint? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - network interface that uses a private IP address
  - connections can be established in a single direction only
  - On-premises environments that use VPN or Express Route
- url: https://learn.microsoft.com/en-us/azure/private-link/private-link-overview
  title: What is Azure Private Link? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Private Link enables you to access Azure PaaS Services
  - the service travels the Microsoft backbone network
  - Access services running in Azure from on-premises over ExpressRoute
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
Un fabricant a un point de terminaison privé pour un compte Azure Storage dans son VNet de production. Un système de build sur site accède à Azure via le peering privé ExpressRoute, mais le nom d’hôte du stockage se résout toujours en adresse publique depuis le réseau de build. L’équipe de sécurité bloque l’accès public. Les builds échouent donc malgré une connectivité fonctionnelle au VNet. Vous devez corriger la résolution DNS et vérifier l’ensemble du chemin depuis le réseau sur site, sans modifier les chaînes de connexion de l’application.
:::

## Ce que vous devez savoir

### La connectivité d’un point de terminaison privé comporte deux plans

Le point de terminaison crée une interface IP privée dans un sous-réseau et la connecte à un service Azure pris en charge ou à un service Private Link. Le chemin réseau transporte les paquets vers cette adresse. Le DNS indique au client quelle adresse utiliser pour le nom d’hôte du service. Les deux doivent être corrects. Un client peut disposer d’une route valide vers l’adresse IP privée et échouer quand même parce qu’il résout l’adresse publique du service. À l’inverse, le DNS peut renvoyer l’adresse privée alors qu’une route manquante ou un chemin réseau bloqué empêche la connexion.

Pour de nombreux services Azure, les applications continuent d’utiliser le même nom FQDN public du service. Le DNS public renvoie une chaîne CNAME, et une zone DNS privée remplace la résolution dans les réseaux virtuels liés afin que la chaîne aboutisse à l’adresse du point de terminaison privé. Cela préserve les chaînes de connexion de l’application et la validation du nom d’hôte TLS. Ne remplacez pas le nom d’hôte du service par une adresse IP dans la configuration de l’application. Le certificat du service est émis pour le nom d’hôte, pas pour l’adresse privée.

La zone DNS privée doit utiliser le nom de zone propre au service indiqué dans la documentation Microsoft. Un groupe de zones sur le point de terminaison privé peut maintenir l’association entre le point de terminaison et l’enregistrement DNS. Lier la zone à un VNet permet aux clients qui utilisent la résolution DNS Azure de ce VNet de recevoir l’enregistrement privé. La carte réseau du point de terminaison contient le FQDN et les détails de l’adresse privée nécessaires pour vérifier l’enregistrement. Une entrée dans le fichier hosts est utile pour un test ciblé, mais ne constitue pas une conception DNS de production.

### Planifier le DNS pour les clients hybrides

Les clients sur site n’interrogent pas automatiquement une zone DNS privée Azure. La requête DNS doit parvenir à un chemin de résolution capable de répondre à partir de la zone Azure liée. Une approche consiste à utiliser Azure DNS Private Resolver avec un point de terminaison entrant dans un VNet accessible via VPN ou ExpressRoute. Le DNS sur site transfère conditionnellement le suffixe DNS privé du service vers l’adresse IP du point de terminaison entrant du résolveur. Une autre conception prise en charge utilise des serveurs DNS dans Azure capables de résoudre la zone privée. L’architecture doit inclure à la fois le chemin des requêtes et le chemin des données.

Ciblez précisément le transfert. Un redirecteur conditionnel pour la zone Private Link du service doit pointer vers le résolveur Azure qui peut consulter la zone liée. Ne transférez pas toutes les requêtes DNS publiques vers un résolveur isolé, sauf si l’architecture DNS prend explicitement en charge la récursion et la résolution publique. Évitez de remplacer une zone publique encore nécessaire à d’autres points de terminaison sans prévoir le transfert de ces enregistrements. Une surcharge trop large peut empêcher des clients sans rapport de résoudre correctement le service.

La résolution DNS et l’autorisation sont indépendantes. Une recherche publique peut révéler un CNAME vers un espace de noms Private Link, mais elle ne révèle pas l’adresse du point de terminaison privé et n’accorde pas l’accès au service. Le service peut rejeter une connexion parce que l’accès réseau public est désactivé, qu’un pare-feu exclut le demandeur, qu’un point de terminaison privé n’est pas approuvé ou que l’identité de l’application n’a pas les autorisations requises. Diagnostiquez la couche en échec au lieu de traiter le DNS comme un contrôle d’accès.

### Chemin réseau depuis le site

Pour l’accès hybride, le réseau client doit disposer d’une route vers l’adresse IP du point de terminaison privé via le VNet Azure connecté. VPN ou ExpressRoute fournit le transport, tandis que la publication des routes, les routes définies par l’utilisateur et les règles de pare-feu déterminent l’accessibilité. Les VNets appairés peuvent fournir un transit uniquement si la conception le prend en charge. L’appairage ne permet pas automatiquement un transit quelconque via un autre VNet. Vérifiez la route effective depuis le réseau client et confirmez que les règles de sécurité autorisent la destination et le port du service.

Un point de terminaison privé utilise une adresse IP du sous-réseau de son VNet. Prévoyez une plage d’adresses accessible et sans chevauchement avec les réseaux sur site. S’il existe plusieurs points de terminaison, veillez à ce que leurs adresses se trouvent dans le préfixe du VNet publié et vérifiez que le routage n’envoie pas la destination vers un autre site. Un test de connexion depuis une machine virtuelle Azure dans le même VNet ne prouve pas qu’un client sur site dispose de la même route ou de la même réponse DNS.

Il faut comprendre les stratégies des points de terminaison privés et les contrôles réseau du sous-réseau et du service concernés. Le point de terminaison fournit une connectivité privée, mais les paramètres d’accès réseau du service et l’approbation de la connexion du point de terminaison restent importants. Un point de terminaison public désactivé est compatible avec un accès privé réussi, une fois que le point de terminaison privé, le DNS, la route et l’autorisation de l’application sont correctement configurés.

### Résoudre les problèmes par couche

Commencez par le FQDN exact du service utilisé par l’application. Interrogez-le depuis l’hôte sur site concerné et consignez la chaîne CNAME complète ainsi que l’adresse finale. Comparez cette réponse à l’adresse de la carte réseau du point de terminaison privé. Si une adresse publique est renvoyée, examinez le transfert conditionnel, l’accessibilité du résolveur, l’état de liaison de la zone privée et l’enregistrement du groupe de zones. Ne commencez pas par ajouter une entrée d’hôte statique qui masque le problème sous-jacent du résolveur.

Si le nom se résout en privé, testez la route et le transport. Confirmez que la table de routage sur site contient le sous-réseau du point de terminaison privé via la connexion Azure. Vérifiez les pare-feu et les NSG, le cas échéant. Testez ensuite le port du service cible et examinez l’état de la connexion du point de terminaison. Enfin, testez l’authentification et l’autorisation du service en utilisant le nom d’hôte habituel. Cette séquence distingue les défaillances DNS, de routage, d’approbation du point de terminaison, de stratégie réseau du service et d’identité.

| Symptôme | Couche probable | Première vérification |
| --- | --- | --- |
| L’hôte se résout en adresse IP publique | Transfert DNS ou liaison de zone | Interroger le client concerné et examiner le redirecteur conditionnel |
| L’hôte se résout en adresse IP privée, délai d’attente | Route ou filtrage réseau | Route effective, chemin VPN ou ExpressRoute et règles de pare-feu |
| La connexion TCP aboutit, mais le service renvoie un refus | Approbation du point de terminaison, stratégie du service ou identité | État de la connexion, pare-feu du service et autorisations de l’application |
| Incompatibilité du nom TLS | L’application utilise une adresse IP ou un nom d’hôte incorrect | Rétablir le FQDN du service et vérifier le nom du certificat |
| La machine virtuelle Azure fonctionne, mais pas le réseau sur site | DNS ou routage hybride | Comparer la réponse du résolveur et la route depuis le réseau sur site |

## Fonctionnement en pratique

Le système de build se connecte à `stbuild01.blob.core.windows.net`. Le point de terminaison privé se trouve dans le sous-réseau `snet-private` du `vnet-prod`. Le point de terminaison possède une adresse privée dans `10.50.8.0/24`. La zone DNS privée propre au service est liée à `vnet-prod`, et le groupe de zones DNS du point de terminaison crée l’enregistrement attendu. La machine virtuelle Azure dans ce VNet résout le nom d’hôte du stockage vers l’adresse du point de terminaison privé.

L’équipe DNS déploie un point de terminaison entrant Azure DNS Private Resolver dans un sous-réseau de résolution accessible. Elle consigne son adresse IP privée et confirme qu’elle est accessible depuis le site via le peering privé ExpressRoute. Le DNS sur site ajoute un redirecteur conditionnel pour le suffixe Private Link concerné vers ce point de terminaison entrant. L’équipe ne lui transfère pas tous les noms Internet. Après la réplication, l’hôte de build interroge le serveur DNS configuré et confirme que le résultat est l’adresse IP privée du point de terminaison.

L’équipe réseau vérifie que le préfixe du sous-réseau du point de terminaison privé est publié ou autrement routé vers le centre de données et qu’il ne chevauche pas une autre plage sur site. Le pare-feu autorise le sous-réseau de build à accéder au service de stockage via le protocole et le port documentés. La connexion au point de terminaison privé est approuvée, et la stratégie réseau du compte de stockage est configurée pour l’accès privé prévu. L’outil de build continue d’utiliser le nom d’hôte de stockage d’origine, ce qui préserve la validation TLS.

La validation consigne chaque étape :

```text
nslookup stbuild01.blob.core.windows.net
# Confirmer que la réponse finale est l’adresse du point de terminaison privé.

tracert 10.50.8.12
# Confirmer que le chemin entre dans la route privée Azure attendue.

curl -I https://stbuild01.blob.core.windows.net/
# Confirmer que le service répond via le nom d’hôte et la stratégie.
```

Les commandes sont des exemples de diagnostic. L’API Storage peut renvoyer une réponse d’autorisation pour une requête non authentifiée, même si le DNS et le transport fonctionnent. Cette réponse diffère d’un délai d’attente ou d’une erreur de résolution de nom. Consignez dans le ticket de changement le résolveur, l’adresse renvoyée, le résultat TCP, l’approbation du point de terminaison et le résultat lié à l’identité de l’application. Si le DNS est correct mais que la route échoue, contactez le responsable du chemin réseau. Si le transport fonctionne mais que le service refuse l’accès, vérifiez le pare-feu du service, l’état de la connexion du point de terminaison et les autorisations de l’identité.

:::predict Un client hybride peut acheminer le trafic vers le sous-réseau du point de terminaison privé, mais `nslookup` du service de stockage retourne toujours une adresse publique depuis le résolveur sur site. Que doit vérifier ensuite l'équipe réseau ?
Suivez le chemin DNS du client sur site via son résolveur et ses règles de transfert configurés jusqu'aux données DNS privées Azure. Confirmez que les enregistrements de zone privée et les liens de résolveur sont visibles pour ce client, puis comparez avec une requête depuis le VNet connecté. Une route vers le point de terminaison privé ne force pas la résolution privée du nom de service. Ne codez pas en dur l'IP du point de terminaison au lieu d'utiliser la conception de résolution de noms prise en charge.
:::

:::warning Pièges courants
- Supposer qu’une zone DNS privée de VNet est automatiquement visible depuis le DNS sur site. Configurez un résolveur accessible et le transfert conditionnel.
- Inscrire en dur l’adresse IP privée dans une application. Conservez le nom d’hôte du service pour TLS et le routage du service.
- Considérer un CNAME public comme la preuve que le trafic emprunte le chemin public du service. Suivez toute la chaîne de résolution et examinez la réponse finale.
- Considérer une résolution DNS réussie comme une autorisation. Vérifiez séparément l’approbation du point de terminaison, la stratégie réseau du service et l’identité.
- Effectuer des tests uniquement depuis une machine virtuelle Azure. Répétez les tests DNS et de routage depuis le réseau client sur site réel.
- Remplacer une zone DNS publique active par une zone privée sans tenir compte des autres enregistrements et clients.
:::

:::exam-lens Points clés pour l’examen
- Planifier les liaisons de zones DNS privées et les groupes de zones pour résoudre les noms des points de terminaison.
- Connecter le DNS sur site aux zones privées Azure via un résolveur pris en charge et un transfert conditionnel.
- Suivre la route du client hybride jusqu’à l’adresse du point de terminaison privé via VPN ou ExpressRoute.
- Distinguer une défaillance DNS, une défaillance de route, l’approbation du point de terminaison, le pare-feu du service et un refus lié à l’identité.
- Conserver le FQDN du service afin que TLS et le comportement de connexion de l’application restent valides.
:::

## Résumé

- Un point de terminaison privé a besoin à la fois d’une route réseau privée et d’une réponse DNS correcte.
- Les zones DNS privées fournissent l’adresse privée tandis que les clients conservent le FQDN normal du service.
- Les clients sur site ont besoin d’un transfert DNS vers un résolveur Azure capable de consulter la zone liée.
- VPN ou ExpressRoute, les routes et les règles de pare-feu acheminent le trafic vers le sous-réseau du point de terminaison.
- La résolution de nom n’approuve pas le point de terminaison et n’autorise pas l’accès aux données.
