---
id: az700-l-core-4
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-4
lang: fr
title: Diagnostiquer et surveiller l’état du réseau Azure
summary: Choisissez les diagnostics de Network Watcher, Connection Monitor et les insights réseau selon l’étendue et la durée du problème réseau.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/network-watcher/network-watcher-overview
  title: Azure Network Watcher overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - provides a suite of tools to monitor, diagnose, view metrics
- url: https://learn.microsoft.com/en-us/azure/network-watcher/network-insights-overview
  title: Azure Monitor Network Insights (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - It also provides access to network monitoring capabilities like Connection monitor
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
Une équipe chargée d’une plateforme de vente au détail reçoit des signalements indiquant que les machines virtuelles de paiement d’une région ne parviennent par intermittence pas à joindre un point de terminaison de paiement. Le service d’assistance dispose de captures d’écran montrant un indicateur d’intégrité vert pour les machines virtuelles, mais d’aucune preuve concernant la perte de paquets, la sélection de route ou le composant réseau responsable. Le responsable des opérations demande une méthode de diagnostic reproductible et une vue de surveillance capable de détecter le prochain incident.
:::

## Ce qu’il faut savoir

### Distinguer les diagnostics ponctuels de la surveillance continue

Azure Network Watcher fournit des fonctionnalités de diagnostic et de surveillance réseau pour les ressources de réseau virtuel Azure. Ses outils répondent à des questions ciblées concernant un flux ou une interface spécifique. Azure Monitor collecte et présente les données de télémétrie opérationnelle, tandis que les insights réseau présentent l’état des ressources, la connectivité et le contexte du trafic dans le portail Azure. L’examen attend de vous que vous choisissiez l’outil adapté au symptôme, et non que vous considériez toutes les vues de surveillance comme interchangeables.

IP flow verify évalue la décision d’un NSG pour une interface et un tuple de paquets spécifiés, notamment la source, la destination, le protocole et les ports. Il peut nommer la règle à l’origine de la décision. Il ne peut pas prouver que l’application de destination est à l’écoute ni qu’une appliance de pare-feu autorise le flux. Le diagnostic Next hop détermine la cible de routage qu’Azure utilisera pour une destination depuis une interface de machine virtuelle. Utilisez-le pour distinguer un chemin vers Internet, une passerelle, une NVA ou une cible inaccessible.

Connection troubleshoot teste la connectivité d’une machine virtuelle Azure vers une cible. Il peut aider à identifier une défaillance de connectivité sur le chemin testé. Connection Monitor assure une surveillance continue entre des points de terminaison configurés et indique des mesures telles que la perte de paquets et la latence. C’est l’outil le mieux adapté lorsqu’il faut observer une connexion au fil du temps et détecter une dégradation, plutôt que d’exécuter un diagnostic ponctuel au moment d’un ticket.

Packet capture enregistre le trafic réseau pour permettre une analyse approfondie des protocoles lorsque les diagnostics plus simples n’expliquent pas une défaillance. Cette capture peut contenir des données sensibles. Limitez donc son étendue, sa durée et les accès conformément à la procédure de gestion des incidents de l’organisation. Un journal de flux fournit des métadonnées sur les flux réseau pour une analyse ultérieure et l’étude des tendances. Il ne s’agit pas d’une capture de paquets et il ne contient pas les charges utiles des applications.

### Utiliser les insights réseau pour obtenir le contexte des ressources

Les insights réseau regroupent des vues des ressources réseau et des informations sur leur connectivité ou leur trafic. Une vue de topologie peut aider un opérateur à comprendre les relations entre les ressources et les régions. Cette vue est une aide opérationnelle, et ne remplace pas la vérification des routes effectives ou des stratégies de sécurité. Si une visualisation suggère un chemin, confirmez la route et la stratégie sur les ressources qui acheminent ou filtrent réellement les paquets.

L’état du réseau, les métriques des ressources, les résultats des diagnostics et les journaux couvrent des périodes différentes. Un signal d’intégrité peut indiquer l’état de la plateforme ou d’une ressource. Une métrique peut montrer une variation du débit ou du comportement des connexions. Un outil de diagnostic teste un flux spécifié. Un journal consigne des événements ou des métadonnées de flux au fil du temps. Avant de tirer des conclusions à partir de plusieurs vues, faites correspondre leurs horodatages et identifiants de ressources.

Azure Monitor for Networks et Network Watcher se complètent. Network Watcher fournit des diagnostics réseau ciblés et la surveillance des connexions. Azure Monitor fournit une analyse plus générale des métriques et des journaux, ainsi que des alertes. Les insights réseau peuvent fournir une visualisation au niveau des ressources. Choisissez le signal le plus direct pour l’incident, puis utilisez la surveillance centralisée pour détecter les récurrences et alerter l’équipe responsable.

### Élaborer une séquence de diagnostic utile

Commencez par définir précisément les cinq éléments du flux, le cas échéant : adresse source, port source, adresse de destination, port de destination et protocole. Déterminez si la résolution de noms est en cause en testant l’adresse de destination résolue. Vérifiez la route effective de l’interface source. Si la route est correcte, testez les règles de sécurité. Si le paquet est autorisé et acheminé, examinez les journaux du pare-feu ou de la NVA, puis vérifiez que le service de destination est à l’écoute. Testez également le chemin retour.

La qualité d’un résultat de diagnostic dépend de celle des données d’entrée. IP flow verify ne peut signaler une décision de NSG que pour l’interface et le sens du flux spécifiés. Un test vers une adresse IP ne teste pas le DNS. Un point de terminaison Connection Monitor utilisant un nom d’hôte peut inclure la résolution de noms, selon sa configuration et le comportement de l’agent. Consignez si la cible était une adresse IP ou un nom de domaine complet afin que les comparaisons ultérieures soient valides.

## Fonctionnement en pratique

La machine virtuelle de paiement se trouvant à 10.70.2.8 se connecte à une API de paiement située à 198.51.100.40 sur le port TCP 443. L’opérateur confirme d’abord que l’application a résolu l’adresse de point de terminaison attendue. Dans Network Watcher, l’ingénieur exécute IP flow verify sur la carte réseau de la machine virtuelle, avec le sens sortant, le protocole TCP, l’adresse locale 10.70.2.8, le port local 51000, l’adresse distante 198.51.100.40 et le port distant 443. Si l’outil identifie un refus par un NSG, l’équipe examine la règle nommée et sa priorité avant de modifier la stratégie.

Ensuite, l’opérateur utilise Next hop pour 198.51.100.40. Si le résultat indique une appliance virtuelle, l’équipe vérifie la route et les journaux de la NVA. Si le résultat indique Internet, l’équipe vérifie la conception de sortie attendue et la stratégie de trafic sortant. Si le prochain saut est inattendu, examinez la table de routage du sous-réseau et les routes effectives avant de modifier le NSG. Une règle de sécurité ne peut pas corriger une route erronée.

Pour assurer une observation continue, l’équipe crée un test Connection Monitor depuis des machines virtuelles représentatives de l’application vers le point de terminaison de paiement. Ce test suit l’accessibilité et les performances au fil du temps. L’équipe choisit la fréquence des tests et le seuil d’alerte en fonction de son objectif de service, puis transmet les alertes au groupe d’astreinte. La réussite d’un test ponctuel de courte durée ne doit pas clore un incident si la défaillance signalée est intermittente.

Un compte rendu d’incident utile comprend la source du test, la cible, le protocole, le port, la période, le résultat de routage, le résultat NSG, le graphique de surveillance et toute référence à un journal de NVA. Ces éléments permettent à un second ingénieur de reproduire le diagnostic. Ils permettent également de distinguer une défaillance du chemin réseau d’une panne du service de paiement ou d’une modification DNS.

| Outil ou vue | Question principale | Éléments de preuve typiques |
| --- | --- | --- |
| IP flow verify | Une règle NSG a-t-elle autorisé ou refusé ce flux ? | Décision et règle correspondante |
| Next hop | Où Azure a-t-ilchemine cette destination ? | Type et adresse du prochain saut sélectionné |
| Connection troubleshoot | Cette source peut-elle joindre la cible spécifiée maintenant ? | Évaluation de la connectivité et indices sur le problème |
| Connection Monitor | La connectivité reste-t-elle saine au fil du temps ? | Accessibilité, latence, perte de paquets et vue du chemin |
| Network insights | Quels éléments de contexte sur les ressources et la topologie peuvent aider à expliquer le problème ? | Vue des ressources, topologie et points d’accès aux diagnostics |
| Packet capture | Quels paquets sont présents sur l’interface sélectionnée ? | Capture au niveau du protocole pour une analyse ciblée |

:::predict La VM de caisse signale des échecs TCP 443 intermittents, IP flow verify autorise le tuple sortant indiqué et Next hop sélectionne l’appliance virtuelle attendue. Quels éléments l’équipe doit-elle recueillir ensuite pour distinguer un problème de chemin passager d’une panne applicative ?
Exécutez Connection Monitor depuis des VM de caisse représentatives vers le point de terminaison de paiement pendant une période d’observation utile, puis corrélez ses résultats d’accessibilité, de latence et de perte de paquets avec les journaux de l’appliance et les horodatages de l’application. La décision NSG autorisée et la route attendue réduisent les possibilités, mais ne prouvent ni que l’appliance a transmis le flux ni que le service de paiement a répondu. Un seul résultat positif de Connection troubleshoot n’exclut pas non plus une perte intermittente. Conservez le même point de terminaison et protocole, notez si vous utilisez un nom d’hôte ou une adresse et comparez la même période dans les journaux de surveillance et de service. Si le chemin est stable mais que les erreurs applicatives persistent, le propriétaire de l’application peut examiner l’écoute ou l’état des dépendances. Si la dégradation coïncide avec des événements de l’appliance, l’équipe réseau dispose d’un problème de chemin ciblé à examiner.
:::

:::warning Pièges courants
- Utiliser IP flow verify pour prouver l’intégrité de bout en bout de l’application. L’outil indique la décision d’une règle de sécurité, pas l’état du service à l’écoute.
- Exécuter Next hop lorsque le problème est un refus par un NSG. L’outil indique le routage, pas l’évaluation des règles.
- Utiliser un seul test Connection troubleshoot pour un problème intermittent. Configurez une surveillance continue pour effectuer des observations répétées.
- Considérer une visualisation de la topologie comme une preuve de la route sélectionnée. Confirmez les routes effectives sur l’interface source.
- Confondre les journaux de flux et Packet capture. Les enregistrements de flux sont des métadonnées et n’affichent pas les charges utiles des applications.
- Comparer des données de surveillance portant sur des périodes ou des cibles différentes. Faites correspondre le point de terminaison, le protocole et l’horodatage avant de corréler les données.
:::

:::exam-lens Points clés pour l’examen
- Associez IP flow verify aux questions sur l’autorisation ou le refus par un NSG.
- Associez Next hop aux questions sur la sélection de route.
- Distinguez les tests de dépannage ponctuels des tests continus de Connection Monitor.
- Utilisez les insights réseau pour le contexte de la topologie et des ressources, puis vérifiez directement la route et la stratégie.
- Choisissez Packet capture lorsqu’il faut des preuves au niveau du protocole et limitez l’étendue de la capture.
:::

## Résumé

- Les outils de Network Watcher examinent des questions spécifiques de connectivité et de routage.
- Connection Monitor est conçu pour la surveillance continue des points de terminaison.
- Les insights réseau fournissent aux opérateurs le contexte des ressources et de la topologie.
- Les métriques, les journaux de flux, les diagnostics et les captures de paquets constituent des éléments de preuve différents.
- Une investigation reproductible consigne les points de terminaison, le protocole, l’heure, le routage et les résultats liés à la sécurité.
