---
id: az700-l-delivery-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-2
lang: fr
title: Construire des écouteurs, des pools, des sondes et des règles de routage Application Gateway
summary: Relier les écouteurs destinés aux clients aux paramètres HTTP et aux pools de backends sains à l’aide de règles de base ou fondées sur
  le chemin, avec une conception réfléchie de la mise à l’échelle et des sondes.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/application-gateway/how-application-gateway-works
  title: How an application gateway works (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - application gateway accepts incoming traffic on one or more listeners
  - request routing rule that's associated with the listener
  - route requests to different backend pools based on the URL path
  - health of the server is determined by a health probe
- url: https://learn.microsoft.com/en-us/azure/application-gateway/application-gateway-probe-overview
  title: Health monitoring overview for Azure Application Gateway (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - monitors the health of all the servers
  - automatically stops sending traffic to any server
  - default probe uses the port number
  - Custom Probes to configure them your way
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
Un portail régional d’assurance déplace son site client et son API de sinistres derrière une seule instance Application Gateway. Le nom d’hôte public doit servir le site, `/claims/*` doit atteindre un pool d’API distinct, et les instances non saines ne doivent plus recevoir de nouvelles requêtes. Une analyse de capacité pose également la question du choix entre dimensionner manuellement un nombre fixe d’instances ou laisser la passerelle effectuer une mise à l’échelle automatique selon l’évolution du volume de sinistres.
:::

## Ce que vous devez savoir

### Application Gateway est un point d’entrée qui comprend HTTP

Application Gateway fonctionne au niveau de la couche application pour le trafic HTTP et HTTPS. Elle accepte une connexion client sur une adresse IP frontend et un écouteur, évalue la règle de routage de la requête, puis la transmet à un pool de backends au moyen de paramètres de backend. Elle peut choisir un pool en fonction de l’écouteur seul ou, pour le routage fondé sur le chemin, en fonction du chemin de l’URL de la requête. Contrairement à Azure Load Balancer, la passerelle comprend les informations d’hôte et de chemin HTTP. Elle est régionale ; une architecture mondiale multirégion nécessite donc une couche de routage global supplémentaire.

Le chemin de la requête peut être décrit ainsi : client, IP frontend, écouteur, règle de routage, pool de backends, paramètre de backend et serveur backend. Les sondes d’intégrité déterminent quels serveurs peuvent recevoir du trafic. Une incohérence à n’importe quelle étape peut se manifester par une erreur générique de la passerelle. Par exemple, un écouteur peut accepter le nom d’hôte attendu alors que le paramètre de backend envoie un en-tête d’hôte différent, ce qui conduit l’application à rejeter la requête. Diagnostiquez chaque étape au lieu de modifier le pool de backends à l’aveugle.

### Écouteurs et règles

Un écouteur associe l’IP frontend, le port, le protocole et, pour les écouteurs fondés sur l’hôte, un nom d’hôte. Un écouteur de base accepte le trafic sans rechercher un nom d’hôte précis. Un écouteur multisite prend en charge plusieurs sites fondés sur l’hôte partageant les mêmes adresses et ports frontend. Les écouteurs HTTPS associent également un certificat pour la terminaison TLS. Vérifiez que le DNS résout le nom d’hôte prévu vers le frontend de la passerelle et que les noms du certificat couvrent l’hôte présenté par les clients.

Une règle de routage de base envoie toutes les requêtes associées à son écouteur vers un seul pool de backends. Une règle fondée sur le chemin associe des modèles de chemin d’URL à différents pools, par exemple `/claims/*` à une API et `/` à un niveau web. La correspondance de chemin utilise le chemin de l’URL, et non les paramètres de requête. Planifiez la priorité des règles et la correspondance des écouteurs afin qu’un écouteur ou un chemin général ne capture pas le trafic destiné à une route plus précise. Les redirections et les réécritures sont des actions distinctes qui ont leur propre configuration.

### Pools, paramètres et sondes de backends

Les pools de backends désignent des cibles telles que des machines virtuelles, des groupes identiques ou des points de terminaison de service pris en charge. Les paramètres de backend décrivent la manière dont Application Gateway se connecte à ces cibles, notamment le protocole, le port, le comportement d’affinité fondée sur les cookies, le drainage des connexions, le délai d’expiration des requêtes et le comportement du nom d’hôte. Un backend peut être sain au niveau transport alors que l’application renvoie une erreur. Utilisez donc une sonde personnalisée si la vérification par défaut ne reflète pas l’état de préparation.

La sonde par défaut utilise le port et le comportement prédéfini associés aux paramètres de backend. Une sonde personnalisée permet de définir le protocole, le chemin, l’hôte, l’intervalle, le délai d’expiration, le seuil d’état non sain et la plage de codes d’état acceptés. Le chemin doit renvoyer une réponse qui indique que le serveur est prêt pour la charge de travail acheminée. Si l’application héberge plusieurs sites, définissez l’hôte de la sonde afin que le site prévu réponde. Application Gateway cesse d’envoyer du trafic à un serveur qu’elle considère comme non sain et reprend lorsqu’elle le détecte de nouveau comme sain.

### Choix de capacité

La capacité manuelle utilise un nombre d’instances choisi. Elle fournit une empreinte planifiée fixe, mais l’équipe doit estimer la demande de pointe et effectuer la mise à l’échelle avant que le trafic n’augmente. La mise à l’échelle automatique ajuste la capacité des instances dans les limites minimales et maximales configurées. Elle réduit le besoin de prévoir chaque pic de trafic, mais le sous-réseau doit disposer d’assez d’adresses et la mise à l’échelle prend du temps. La prise en charge des zones, la disponibilité régionale, la référence SKU de la passerelle et les paramètres de capacité doivent être vérifiés ensemble. La mise à l’échelle automatique ne supprime pas la nécessité de planifier la capacité ni celle de mettre à l’échelle les backends.

| Option de conception | Utile lorsque | Point de vigilance opérationnel |
| --- | --- | --- |
| Écouteur et règle de base | Un seul site et un seul comportement de backend | Toutes les requêtes utilisent le pool et les paramètres associés |
| Écouteur multisite | Plusieurs noms d’hôte partagent un frontend | La correspondance des hôtes et les noms des certificats doivent être cohérents |
| Routage fondé sur le chemin | Un nom d’hôte sert plusieurs niveaux applicatifs | Les modèles ne doivent pas se chevaucher de façon inattendue |
| Sonde par défaut | Le backend utilise la réponse par défaut attendue | Elle peut ne pas refléter l’état de préparation de l’application |
| Sonde personnalisée | Le contrôle de l’hôte, du chemin ou du comportement de réponse est nécessaire | Les règles réseau doivent autoriser le trafic des sondes |
| Capacité manuelle | La demande est stable et délibérément fixe | Les opérateurs gèrent les changements d’échelle et la marge de capacité |
| Mise à l’échelle automatique | La demande varie et une élasticité encadrée est nécessaire | L’espace d’adressage du sous-réseau et les limites de mise à l’échelle continuent de restreindre la croissance |

## Fonctionnement en pratique

Le portail utilise `portal.fabrikam.example` pour le site client et `api.fabrikam.example` pour les sinistres. Les deux noms résolvent vers un frontend public, mais l’équipe choisit des écouteurs fondés sur l’hôte, car les certificats et le comportement des requêtes diffèrent. L’écouteur du portail route `/claims/*` vers `pool-claims` ; les autres chemins du portail vont vers `pool-web`. Le nom d’hôte de l’API utilise un écouteur distinct et une règle de base vers `pool-claims`.

Le service des sinistres écoute sur HTTPS 443 et exige le nom d’hôte d’origine. Le paramètre de backend utilise HTTPS et configure le comportement d’hôte approprié. L’équipe installe la chaîne de certificats attendue par le backend et vérifie que la passerelle peut résoudre les cibles du pool. Une sonde personnalisée demande `/ready` avec le nom d’hôte des sinistres. Elle n’accepte que la plage de réponses saines documentée pour le service, et les règles du sous-réseau backend autorisent le trafic provenant du sous-réseau Application Gateway.

Le modèle de configuration ressemble à ceci :

```text
frontal :      IP publique, TCP 443
écouteur :      HTTPS, hôte api.fabrikam.example, certificat api-cert
règle :          basic, écouteur api-listener
pool backend :  pool-claims, instances du service des demandes
backend :       HTTPS 443, hôte api.fabrikam.example
sonde :         HTTPS /ready, hôte api.fabrikam.example
```

Il s’agit d’un schéma de révision, pas d’une transcription CLI déployable. Avant de modifier la passerelle en production, l’ingénieur confirme le nom d’hôte de l’écouteur, le port frontend, l’association du certificat, le protocole backend, l’hôte de la sonde et les membres du pool dans le portail ou le modèle de déploiement. Il effectue des tests depuis un client externe et consulte l’état d’intégrité des backends dans la vue de surveillance de la passerelle. Un échec de négociation TLS oriente vers la configuration du certificat ou du protocole de l’écouteur. Un écouteur sain avec tous les backends non sains oriente vers le chemin ou l’hôte de la sonde, le port, le certificat, la résolution de noms ou l’accès réseau.

La demande du niveau web est prévisible en semaine, tandis que le trafic des sinistres connaît de fortes pointes après des phénomènes météorologiques majeurs. L’équipe choisit la mise à l’échelle automatique dans des limites minimales et maximales examinées, plutôt que d’attribuer un nombre fixe fondé sur la moyenne. Elle réserve la capacité du sous-réseau nécessaire à l’empreinte maximale de la passerelle et vérifie que le backend peut être mis à l’échelle à un rythme compatible. Un test de charge valide l’itinéraire complet et consigne la latence, le nombre de backends sains et le comportement de mise à l’échelle.

Pour le déploiement, l’équipe ajoute un nouvel écouteur et une nouvelle règle en parallèle de l’itinéraire existant. Une fois que le nouveau nom d’hôte a passé les vérifications du certificat et de l’intégrité, le DNS est modifié pendant la fenêtre approuvée. Le retour arrière rétablit le DNS vers le point de terminaison existant et ne supprime la nouvelle règle qu’après examen des connexions et des journaux. L’équipe évite de modifier les paramètres de backend partagés par les anciennes et les nouvelles règles pendant la bascule, car cela pourrait changer les deux chemins.

:::predict Un nouvel écouteur `api.fabrikam.example` possède un certificat valide et accepte le HTTPS externe, mais le backend des demandes est déclaré défectueux alors que sa VM fonctionne. Quels paramètres faut-il comparer avant d’augmenter la capacité de la passerelle ?
Comparez le paramètre backend et la sonde personnalisée pour le protocole, le port, le nom d’hôte, le chemin et la réponse attendue ; confirmez ensuite la résolution de noms et l’accès réseau depuis le sous-réseau Application Gateway. Le backend écoute sur HTTPS 443 et exige le nom d’hôte de l’API ; une sonde utilisant un nom par défaut ou un chemin racine sans rapport peut donc échouer même si le processus fonctionne. Vérifiez le certificat backend, la réponse du service à `/ready` et les règles du sous-réseau autorisant le trafic de sonde. Augmenter la capacité ne corrige pas un nom d’hôte, un certificat ou un contrôle de disponibilité incohérent. Après correction précise, vérifiez l’état sain du backend et une vraie requête via l’écouteur avant d’ajuster les limites de capacité.
:::

:::warning Pièges courants
- Utiliser Load Balancer lorsque l’exigence dépend de l’hôte HTTP ou du chemin de l’URL.
- Créer un écouteur sans vérifier que le DNS et le nom d’hôte du certificat correspondent.
- Supposer qu’un membre du pool de backends est sain parce que sa machine virtuelle est en cours d’exécution.
- Sonder la page racine lorsque le backend exige un en-tête d’hôte ou un chemin d’état de préparation.
- Laisser un modèle de chemin général masquer une route d’application plus précise.
- Activer la mise à l’échelle automatique sans espace d’adressage suffisant dans le sous-réseau ni capacité backend suffisante.
:::

:::exam-lens Points clés de l’examen
- Retracer la relation entre le frontend, l’écouteur, la règle de routage, les paramètres de backend, le pool et la sonde.
- Choisir entre écouteurs de base et multisite, ainsi qu’entre routage de base et routage fondé sur le chemin.
- Diagnostiquer les backends non sains en vérifiant le protocole, l’hôte, le port et le chemin de la sonde, ainsi que l’accès réseau.
- Comparer le nombre manuel d’instances à la mise à l’échelle automatique en tenant compte des contraintes de capacité et de sous-réseau.
- Distinguer les responsabilités régionales d’Application Gateway de la sélection globale du trafic.
:::

## Résumé

- Application Gateway route les requêtes HTTP et HTTPS au moyen d’écouteurs et de règles de routage.
- Un écouteur correspond au trafic frontend, tandis qu’une règle sélectionne le comportement du backend.
- Les règles fondées sur le chemin sélectionnent les pools selon le chemin de l’URL, et non selon la chaîne de requête.
- Les paramètres de backend et les sondes doivent refléter la façon dont l’application répond réellement.
- Les choix entre capacité manuelle et mise à l’échelle automatique nécessitent tous deux une marge de capacité et la planification du sous-réseau.
- Diagnostiquez le chemin de la requête composant par composant.
