---
id: az700-l-delivery-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-3
lang: fr
title: Sécuriser les origines de Front Door avec Private Link
summary: Utilisez Private Link de Front Door Premium pour les origines prises en charge, obtenez l’approbation, vérifiez TLS et l’état de santé,
  et empêchez tout contournement direct de l’origine.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/frontdoor/private-link
  title: Secure your origin with Private Link in Azure Front Door Premium (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door Premium can connect to your origin using Private Link
  - You must approve the private endpoint connection before traffic can pass
  - After you enable an origin for Private Link and approve
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-origin
  title: How to configure an origin for Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Before you can create an Azure Front Door origin
  - With this value you can set primary, secondary, and backup origins
  - Assign weights to your origins to determine how traffic gets distributed
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-overview
  title: Azure Front Door overview (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door is an advanced content delivery network
  - Azure Front Door provides efficient content delivery through global
  - Terminate SSL offload at the edge and use integrated certificate management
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
L’équipe de sécurité n’approuve Front Door pour un portail client que si l’application web ne dispose d’aucun chemin d’accès entrant public. Le nom d’hôte actuel d’App Service accepte les requêtes directes, ce qui permettrait à un appelant de contourner les règles de Front Door. L’équipe a choisi Front Door Premium et vous demande de connecter l’origine à l’aide de Private Link, puis de prouver que la connexion privée est approuvée et que le nom d’hôte public ne peut pas servir à contourner la périphérie.
:::

## Ce que vous devez savoir

### Une origine privée modifie la limite de confiance

Un point de terminaison public de Front Door et une origine privée desservent des côtés différents de la connexion. Les clients continuent d’accéder à Front Door par sa périphérie publique. Front Door Premium établit une connexion privée à une origine prise en charge via Azure Private Link. L’origine n’a pas besoin d’accepter du trafic applicatif public arbitraire pour que le chemin via Front Door fonctionne. Cela peut réduire la surface d’attaque exposée et maintenir le trafic d’origine sur le réseau principal Microsoft, mais ne remplace pas l’authentification ni l’autorisation de l’application.

L’intégration de l’origine suit un processus entre fournisseur et consommateur. Front Door demande une connexion Private Link pour l’origine. La ressource cible reçoit une demande de connexion de point de terminaison privé qui doit atteindre l’état approuvé. Tant que l’approbation et le provisionnement ne sont pas terminés, la route peut signaler des erreurs d’origine même si le profil et la configuration de la route semblent corrects. L’approbation est une décision de sécurité explicite. Le propriétaire du service doit vérifier le profil demandeur et la ressource avant d’accepter une demande inattendue.

La prise en charge de Private Link dépend du type d’origine et de la disponibilité régionale. La configuration du groupe d’origines identifie l’emplacement Private Link et les détails de la ressource cible requis par l’intégration prise en charge. Ne copiez pas une configuration provenant d’un type de ressource sans rapport. Consultez la documentation actuelle de Front Door pour connaître la cible exacte prise en charge, qu’il s’agisse d’App Service, de Storage ou d’un autre service, ainsi que ses contraintes régionales. Un point de terminaison privé connecté à un service dans un autre contexte n’est pas automatiquement équivalent à la connexion d’origine gérée par Front Door.

### Configurez l’origine avec soin

Une origine Front Door comporte un nom d’hôte principal et un en-tête d’hôte d’origine. Le nom d’hôte indique où Front Door établit la connexion. L’en-tête d’hôte indique à l’application quel site ou locataire doit traiter la requête. La validation du nom de sujet TLS vérifie que le certificat de l’origine correspond à l’hôte attendu. Ces valeurs sont souvent identiques, mais le routage personnalisé de l’application peut exiger un en-tête d’hôte différent. Consignez les deux valeurs dans le plan de modification et effectuez des tests avec le propriétaire de l’application.

Lorsque vous activez Private Link pour une origine, sélectionnez la cible et la région prises en charge, enregistrez la configuration, puis attendez la demande de connexion correspondante sur la cible. Un administrateur disposant des autorisations nécessaires sur la ressource l’examine et l’approuve. Front Door provisionne ensuite le chemin privé géré. Considérez cette séquence comme asynchrone. Une configuration d’origine enregistrée ne prouve pas qu’une connexion est approuvée, et une connexion approuvée ne prouve pas que l’application répond correctement.

Les sondes d’intégrité de l’origine doivent atteindre le serveur principal via le chemin d’origine configuré. Une sonde qui utilise un en-tête d’hôte ou un chemin rejeté par l’application peut marquer l’origine comme non saine. À l’inverse, une réponse générique provenant d’une page par défaut peut produire un faux positif. Créez un chemin de disponibilité qui renvoie un état de réussite explicite uniquement lorsque l’instance peut servir la charge de travail prévue. Si l’application dépend de services régionaux, évitez qu’une défaillance d’une seule dépendance régionale marque toutes les origines comme non saines, sauf si c’est le signal de basculement souhaité.

### Empêchez le contournement

Private Link protège le chemin entre Front Door et l’origine, mais les paramètres d’accès au réseau public de l’origine font toujours partie de la conception. Pour une origine App Service, configurez ses restrictions d’accès ou les contrôles réseau pris en charge afin que les appelants ne puissent pas utiliser le nom d’hôte public de l’application comme chemin alternatif. Vérifiez ce point en envoyant une requête depuis un réseau autre que Front Door. Le résultat attendu doit respecter la stratégie, généralement en refusant la connexion directe. Ne faites pas le test en désactivant tout accès à l’origine avant l’approbation de la connexion gérée par Front Door, car cela peut provoquer une fausse panne pendant la configuration.

Clarifiez les rôles DNS. Le DNS public du nom d’hôte client pointe vers Front Door. Le nom d’hôte App Service peut toujours être résolu publiquement, même si l’accès à l’application est restreint. La résolution de noms ne donne pas accès au service. La validation de sécurité doit tester à la fois la résolution et une tentative de connexion. Pour une origine privée, vérifiez l’état de santé de Front Door et le comportement de l’application via le nom d’hôte client, puis testez l’accès direct à l’origine depuis un client externe.

Procédez par étapes. Créez le profil et l’origine Front Door dans un environnement hors production, lancez et approuvez la connexion, vérifiez l’état de santé de l’origine et testez la route publique. Appliquez ensuite les restrictions à l’origine et répétez les tests positifs et négatifs. Pendant la mise en production, surveillez l’approbation de la connexion, l’état de santé, l’état TLS et les journaux de l’application. Gardez un plan de retour arrière qui rétablit la route ou la stratégie d’origine précédente sans laisser indéfiniment une origine largement ouverte au public.

### Comparez les options de protection des origines

| Exigence | Choix | Ce que cela permet |
| --- | --- | --- |
| L’origine peut rester publique, mais ne doit accepter que le trafic Front Door | Contrôles de restriction d’origine pris en charge | Filtre les requêtes directes selon l’approche Front Door documentée |
| L’origine doit disposer d’une connexion réseau privée depuis Front Door | Origine Private Link Premium | Utilise une connexion privée approuvée pour les types d’origine pris en charge |
| TLS du serveur principal doit valider l’identité du service | Protocole HTTPS pour l’origine et validation du certificat | Protège et authentifie la liaison vers l’origine |
| L’application a plusieurs régions | Groupe d’origines avec sondes et priorité ou pondération | Contrôle l’admissibilité selon l’état de santé, la répartition ou le basculement |
| L’application doit rejeter les requêtes directes | Contrôles d’accès réseau de l’origine et test négatif | Empêche de contourner le point d’entrée prévu à l’aide d’un nom d’hôte public |

## Fonctionnement pratique

Un ticket de modification concerne `app-prod` en Europe de l’Ouest. L’application dessert `portal.contoso.example` via Front Door. Le profil Front Door est Premium, car l’exigence de sécurité impose un accès privé à l’origine. L’ingénieur crée un groupe d’origines et configure l’origine App Service avec la cible Private Link documentée et une région Private Link prise en charge. Il active HTTPS vers le serveur principal et consigne l’en-tête d’hôte d’origine utilisé par l’application.

Le propriétaire du profil enregistre l’origine. Le propriétaire d’App Service examine la connexion de point de terminaison privé en attente sur la ressource cible et confirme que la demande correspond au profil Front Door et à l’environnement approuvés. Il l’approuve. L’ingénieur réseau attend que l’état de la connexion et du provisionnement de l’origine se stabilise, puis vérifie l’état de santé du groupe d’origines. Si l’état de santé est mauvais, l’ingénieur compare le protocole de sonde configuré, le chemin, l’en-tête d’hôte et la réponse avec un test direct de disponibilité de l’application. Il ne commence pas par assouplir les restrictions d’accès.

Ensuite, l’ingénieur configure la route client et y associe le domaine personnalisé validé. L’enregistrement DNS public dirige le trafic client vers Front Door. HTTPS est requis entre le client et Front Door, ainsi qu’entre Front Door et l’origine. L’ingénieur teste le chemin normal et une tentative intentionnelle d’accès direct à l’origine depuis un réseau externe contrôlé. La requête directe doit être refusée, tandis que la requête via Front Door renvoie la page attendue et que la requête transférée apparaît dans les journaux de l’application.

Une petite matrice de requêtes aide à éviter une validation ambiguë :

```text
Vérification 1 : https://portal.contoso.example/ via Front Door -> résultat attendu 200
Vérification 2 : nom d’hôte public App Service depuis un client externe -> refus attendu
Vérification 3 : sonde de santé de l’origine Front Door -> état sain attendu
Vérification 4 : requête HTTP vers le nom d’hôte client -> redirection HTTPS attendue
```

Le rapport de test comprend l’horodatage, le réseau source, le nom d’hôte, l’état et l’état de santé de Front Door. Un code d’état seul ne suffit pas si une page d’erreur personnalisée masque une défaillance de l’origine. Comparez les en-têtes de réponse et les journaux de l’application. Si le test 1 échoue et que le test 3 indique un état de santé mauvais, examinez la connectivité de l’origine, l’approbation, les paramètres de sonde et TLS. Si le test 3 indique un état de santé correct, mais que le test 1 renvoie le mauvais site, examinez l’en-tête d’hôte et l’association du domaine à la route. Si le test 2 réussit de manière inattendue, la restriction de l’origine est incomplète, même si le chemin client principal fonctionne.

En cas de panne, vérifiez si la connexion est toujours approuvée et provisionnée avant de recréer des ressources. La recréation d’une origine peut générer une autre connexion en attente et laisser des approbations obsolètes. Consignez l’identité de l’origine approuvée dans le dossier de modification et utilisez l’état de connexion du service comme preuve. Évitez de supprimer une connexion fonctionnelle pendant la réponse à un incident, sauf si le plan d’intervention l’exige.

:::predict Une connexion Front Door Private Link est approuvée et la sonde d'origine est saine, mais un test externe vers le nom d'hôte public App Service renvoie toujours la page de l'application. L'origine est-elle protégée comme prévu ?
Non. Le bon fonctionnement du chemin Front Door ne prouve pas que l'accès direct à l'origine est bloqué. Examinez les restrictions d'accès App Service ou les contrôles réseau pris en charge, puis répétez une requête positive via le nom d'hôte client et une requête négative depuis un réseau externe. Conservez les deux résultats avec la source, l'heure, l'hôte et l'état de santé de l'origine. Maintenez l'authentification applicative, car un chemin privé vers l'origine n'est pas un contrôle d'autorisation utilisateur.
:::

:::warning Pièges courants
- Supposer qu’une configuration d’origine Front Door enregistrée est déjà connectée. Attendez l’approbation de la connexion sur la cible et la fin du provisionnement.
- Considérer Private Link comme un pare-feu d’application. Maintenez les contrôles d’identité et d’autorisation de l’application.
- Laisser ouvert un chemin d’accès public à l’origine après le fonctionnement de la route privée. Testez l’accès direct depuis l’extérieur du chemin Front Door.
- Confondre le nom d’hôte de l’origine, le nom du certificat et l’en-tête d’hôte HTTP. Validez TLS et le routage de l’application séparément.
- Choisir un chemin de santé que l’application ne dessert pas avec l’en-tête d’hôte réellement utilisé. Testez la requête de sonde telle qu’elle est configurée.
- Utiliser une région ou un type d’origine sans vérifier la prise en charge actuelle. Confirmez l’intégration documentée avant la fenêtre de modification.
:::

:::exam-lens Points clés de l’examen
- Reconnaître Front Door Premium comme le niveau pertinent pour les scénarios d’origine Private Link pris en charge.
- Retracer la séquence asynchrone de demande, d’approbation et de provisionnement d’une origine privée.
- Distinguer le nom d’hôte de l’origine, l’en-tête d’hôte, le comportement des sondes et la validation du certificat TLS.
- Sécuriser l’origine contre le contournement direct tout en préservant le chemin Front Door.
- Diagnostiquer les origines non saines en vérifiant l’approbation de la connexion, les sondes d’intégrité, l’association de la route et TLS vers le serveur principal.
:::

## Résumé

- Private Link de Front Door fournit un chemin privé entre la périphérie et une origine prise en charge.
- La ressource cible doit approuver la connexion avant que la route puisse s’y fier.
- La connectivité privée ne remplace ni l’authentification de l’application ni les restrictions d’accès à l’origine.
- Validez séparément le nom d’hôte de l’origine, l’en-tête d’hôte, la sonde et les paramètres TLS.
- Testez la route Front Door attendue ainsi qu’une requête directe non autorisée vers l’origine.
