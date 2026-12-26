---
id: az700-l-delivery-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-1
lang: fr
title: Utiliser Traffic Manager et Gateway Load Balancer pour des chemins de distribution distincts
summary: Choisissez la sélection des points de terminaison DNS pour les applications globales et le chaînage transparent d’appliances pour l’inspection
  en ligne, puis planifiez le comportement de la surveillance et du basculement.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/traffic-manager/traffic-manager-routing-methods
  title: Traffic Manager routing methods (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Each Traffic Manager profile applies one routing method
  - determines which endpoint to return in the DNS response
  - Priority routing when you want to use
  - Weighted traffic-routing method allows you to distribute traffic evenly
- url: https://learn.microsoft.com/en-us/azure/load-balancer/gateway-overview
  title: Gateway Load Balancer (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - designed for high performance and high availability scenarios
  - high availability scenarios with third-party Network Virtual Appliances
  - provides the bump-in-the-wire technology you need to
  - maintains flow stickiness to a specific instance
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
Une entreprise de médias exploite deux plateformes web régionales et souhaite migrer de manière contrôlée son centre de données vers Azure. Séparément, son équipe de sécurité doit inspecter le trafic d’une application publique au moyen d’une appliance de pare-feu tierce, sans modifier les itinéraires de l’application. Ces demandes ressemblent à de l’équilibrage de charge, mais elles nécessitent deux mécanismes différents : la sélection des réponses DNS et le chaînage transparent d’appliances réseau.
:::

## Ce que vous devez savoir

### Traffic Manager renvoie des réponses DNS

Azure Traffic Manager est un service de distribution du trafic basé sur DNS. Un client résout le nom d’un profil, et la réponse DNS identifie un point de terminaison. Traffic Manager ne se trouve pas sur le chemin des paquets et ne sert pas de proxy pour la session HTTP ou TCP qui suit. Une fois que le client dispose de l’adresse du point de terminaison, il se connecte directement à ce service. Cette distinction est importante pour les points de terminaison privés, TLS, la mise en cache et les attentes liées au basculement. Une décision DNS peut influencer une nouvelle connexion, mais elle ne peut pas transférer une session TCP établie vers une autre région.

Un profil utilise une seule méthode de routage à la fois. La méthode Priorité renvoie le point de terminaison sain ayant la priorité la plus élevée, ce qui convient au basculement actif-passif. La sélection pondérée renvoie les points de terminaison selon les pondérations configurées et permet un déploiement progressif ou une réorientation du trafic. La méthode Performances choisit un point de terminaison en fonction de l’emplacement de la requête DNS et des régions Azure configurées. La méthode Géographique associe les emplacements des requêtes à des points de terminaison pour répondre aux exigences de localisation ou de résidence des données. La méthode Multivaleur renvoie plusieurs points de terminaison IP sains, tandis que la méthode Sous-réseau associe des plages d’adresses IP sources à des points de terminaison sélectionnés. Les profils imbriqués permettent de combiner des méthodes lorsque l’emploi d’une seule méthode ne suffit pas.

La mise en cache DNS influe sur la distribution observée. Les résolveurs récursifs et les appareils clients mettent les réponses en cache selon le comportement du TTL DNS. Un profil pondéré ne signifie pas que chaque requête HTTP fait l’objet d’un échantillonnage indépendant. Une petite population utilisant un même résolveur récursif peut donc observer une distribution différente des pondérations configurées. Planifiez les mesures en fonction des réponses DNS et du comportement réel des clients, et évitez de promettre un pourcentage précis de requêtes lorsque la mise en cache et les connexions de longue durée influent sur les résultats.

La surveillance des points de terminaison vérifie un protocole et un port configurés, ainsi qu’un chemin pour HTTP ou HTTPS. Un point de terminaison dégradé est exclu des réponses, et une autre option disponible est renvoyée selon la méthode du profil. La surveillance HTTPS vérifie qu’un certificat est présent, mais ne valide ni sa chaîne de confiance ni son nom d’hôte. La réussite d’une sonde d’intégrité ne prouve pas que le parcours complet de l’utilisateur fonctionne. Choisissez un point de terminaison léger qui représente l’état de préparation du service et vérifiez que les règles de pare-feu autorisent la source de surveillance.

### Gateway Load Balancer chaîne les appliances

Gateway Load Balancer intègre des appliances virtuelles réseau tierces prises en charge au chemin du trafic. Les rôles courants comprennent l’inspection par pare-feu, la prévention des intrusions, l’analyse des paquets ou la mise en miroir du trafic. La ressource consommatrice fait référence à un frontend Gateway Load Balancer. Ce chaînage envoie le trafic à travers la couche d’appliances sans obliger les équipes applicatives à ajouter un itinéraire défini par l’utilisateur pour Gateway Load Balancer lui-même.

Le service préserve la symétrie des flux en associant chaque flux à une instance d’appliance spécifique. C’est important, car de nombreux pare-feu avec état s’attendent à ce que les deux directions d’une conversation traversent la même instance. Gateway Load Balancer utilise l’encapsulation VXLAN entre le service et le pool d’appliances. L’appliance virtuelle réseau doit être conçue pour les interfaces de tunnel et le comportement de trafic pris en charge. Le chaînage n’est pas simplement une autre règle d’équilibrage de charge frontend, et il n’inspecte pas à lui seul le contenu des applications. L’appliance virtuelle réseau sélectionnée fournit la fonction d’inspection.

Gateway Load Balancer diffère d’un Load Balancer régional ou interrégional. Son rôle est l’insertion de service pour les appliances virtuelles réseau. Il diffère aussi d’Application Gateway, qui est un proxy inverse sensible au protocole HTTP et capable de router en fonction de l’hôte ou du chemin. Ne choisissez pas Gateway Load Balancer pour répartir une charge de travail web entre plusieurs régions, et ne choisissez pas Traffic Manager pour obliger chaque paquet à traverser une appliance transparente en ligne.

### Comparer les services

| Besoin | Service | Point de décision |
| --- | --- | --- |
| Sélectionner un point de terminaison régional pour un client DNS | Traffic Manager | Méthode de routage et intégrité du point de terminaison |
| Répartir les flux TCP ou UDP entre des backends régionaux | Load Balancer | Frontend, règle, pool et sonde |
| Insérer en ligne une appliance virtuelle réseau tierce prise en charge | Gateway Load Balancer | Chaînage côté consommateur et prise en charge du tunnel par l’appliance |
| Router HTTPS selon le nom d’hôte ou le chemin URL | Application Gateway | Écouteur et règle de routage des requêtes |
| Rediriger les nouveaux utilisateurs lors d’une panne régionale | Traffic Manager ou LB interrégional | Sélection DNS ou frontend global de couche 4 |

## Fonctionnement en pratique

L’entreprise utilise `east.contoso.example` et `west.contoso.example` comme points de terminaison web publics. Pendant la migration, elle souhaite que 10 percent des réponses DNS dirigent les utilisateurs vers le point de terminaison Azure, le reste étant dirigé vers le centre de données existant. L’opérateur crée un profil pondéré avec les deux points de terminaison activés et vérifiés, attribue des pondérations correspondant à la préférence de réponse prévue et configure les vérifications d’intégrité sur un chemin d’état de préparation stable. L’équipe compare ensuite les réponses DNS de plusieurs résolveurs récursifs avant d’augmenter la part d’Azure.

Pour une maintenance planifiée, l’équipe peut plutôt utiliser un profil Priorité. Le point de terminaison de production reçoit la priorité la plus élevée, et la sauvegarde reçoit la priorité suivante. La surveillance des points de terminaison est activée afin qu’un point de terminaison principal dégradé ne soit pas renvoyé pour les nouvelles requêtes DNS. Le plan de modification tient compte des réponses mises en cache : les utilisateurs peuvent continuer à se connecter à un point de terminaison précédemment renvoyé jusqu’à ce que leur résolveur actualise l’enregistrement. Réduire un TTL peut aider lors des transitions à venir, mais les modifications doivent être effectuées suffisamment tôt pour que les valeurs déjà mises en cache expirent.

L’équipe de la plateforme de sécurité déploie un groupe de machines virtuelles identiques d’appliances virtuelles réseau et un Gateway Load Balancer. Le frontend de l’application publique est configuré pour être chaîné au frontend Gateway Load Balancer. L’équipe des appliances vérifie que ses instances gèrent le trafic encapsulé requis, préservent les informations sources attendues et font passer les deux directions par la même instance d’appliance. Un test contrôlé envoie un flux connu, confirme son inspection dans la télémétrie de l’appliance et vérifie que la réponse de l’application revient par le chemin symétrique.

Le transfert opérationnel précise qui est responsable de chaque signal d’intégrité. Le propriétaire de l’application gère le point de terminaison d’état de préparation. L’équipe réseau contrôle la configuration du profil DNS et la surveillance des points de terminaison. L’équipe de sécurité gère la capacité des appliances, les mises à jour des signatures et les décisions de stratégie d’autorisation ou de blocage en cas de défaillance dans le produit du fournisseur. Ces limites évitent de confondre une vérification d’intégrité DNS avec la preuve qu’un pare-feu en ligne fonctionne correctement.

:::predict Un profil Traffic Manager pondéré doit envoyer une faible part des réponses DNS vers un nouveau point de terminaison Azure, mais un bureau de test continue d’atteindre l’ancien centre de données. Le point de terminaison est sain. Que faut-il vérifier avant de modifier les pondérations ?
Vérifiez les réponses DNS reçues par plusieurs résolveurs récursifs, ainsi que le TTL et l’état du cache observés par les clients du bureau. Traffic Manager renvoie les informations des points de terminaison dans DNS ; il ne relaie pas chaque requête et ne redistribue pas les sessions existantes. Un résolveur desservant de nombreux clients peut conserver une réponse précédente. Un point de terminaison sain et des pondérations configurées ne garantissent donc pas que chaque requête ou bureau reçoive immédiatement la part prévue. Confirmez que la méthode du profil, l’état du point de terminaison et la configuration de surveillance sont corrects, puis comparez les réponses DNS fraîches aux connexions client réelles. Pour une maintenance régionale, tenez compte des réponses en cache et des connexions existantes dans la fenêtre de changement. Ne modifiez les pondérations qu’après avoir déterminé si l’écart vient du cache DNS, de l’emplacement du résolveur ou du choix du point de terminaison.
:::
```oca-lab
{
  "id": "az700-delivery1b-dns-routing-v1",
  "type": "branch",
  "title": "Vérifier la sélection du trafic DNS",
  "start": "answers",
  "nodes": {
    "answers": {
      "prompt": "Un profil Traffic Manager pondéré est sain, mais plusieurs clients de bureau atteignent encore l’ancien point de terminaison. Que faut-il comparer en premier ?",
      "choices": [
        {
          "label": "Comparer les réponses DNS et le comportement TTL des résolveurs du bureau.",
          "verdict": "best",
          "outcome": "L’équipe peut identifier des réponses mises en cache ou inégalement distribuées par les résolveurs.",
          "explain": "Traffic Manager renvoie des réponses DNS et le cache du résolveur influence la distribution observée.",
          "next": "failover"
        },
        {
          "label": "Modifier la règle backend du Load Balancer pour forcer chaque requête vers Azure.",
          "verdict": "avoid",
          "outcome": "Un paramètre de chemin réseau est modifié sans traiter la sélection DNS.",
          "explain": "Traffic Manager ne relaie pas la connexion qui suit."
        }
      ]
    },
    "failover": {
      "prompt": "Le point de terminaison principal est maintenant signalé comme dégradé. Que doit expliquer le responsable du changement aux utilisateurs sur le délai de basculement ?",
      "choices": [
        {
          "label": "Les nouvelles réponses DNS peuvent privilégier l’alternative saine, tandis que les réponses en cache et les sessions existantes peuvent persister.",
          "verdict": "best",
          "outcome": "Le plan de maintenance tient compte des caches des résolveurs et des connexions actives.",
          "explain": "La sélection DNS influe sur les résolutions et connexions ultérieures, pas sur une session déjà établie."
        },
        {
          "label": "Toutes les sessions TCP actives basculent immédiatement vers la sauvegarde.",
          "verdict": "avoid",
          "outcome": "Le plan promet une migration des paquets que DNS n’effectue pas.",
          "explain": "Traffic Manager ne se trouve pas sur le chemin des paquets."
        }
      ]
    }
  }
}
```

:::warning Pièges courants
- Traiter Traffic Manager comme un proxy inverse. Il renvoie des réponses DNS ; les clients se connectent directement aux points de terminaison.
- S’attendre à ce que le routage pondéré contrôle chaque requête. La mise en cache DNS et les sessions persistantes influent sur les parts observées.
- Utiliser la surveillance HTTPS comme validation de certificat. Microsoft indique que la sonde vérifie la présence du certificat, pas sa validité.
- Supposer que le basculement DNS déplace les connexions actives. Il influence la sélection des points de terminaison pour les requêtes DNS et les connexions ultérieures.
- Choisir Gateway Load Balancer pour une distribution régionale générique au lieu de l’insertion transparente d’appliances virtuelles réseau.
- Faire contourner l’appliance avec état à une direction du trafic. Validez la symétrie des flux et l’intégrité de l’appliance avant le chaînage en production.
:::

:::exam-lens Points clés de l’examen
- Distinguer la sélection de points de terminaison basée sur DNS du proxy de paquets et de la distribution de couche 4.
- Associer les méthodes de routage Priorité, Pondérée, Performances, Géographique, Multivaleur et Sous-réseau aux exigences.
- Tenir compte de la surveillance des points de terminaison et de la mise en cache DNS lors de la description du basculement.
- Identifier Gateway Load Balancer comme un service d’insertion transparente pour les appliances virtuelles réseau tierces.
- Reconnaître les exigences de symétrie des appliances et de tunnel VXLAN dans une conception Gateway Load Balancer.
:::

## Résumé

- Traffic Manager choisit le point de terminaison qui apparaît dans les réponses DNS.
- Un profil possède une seule méthode de routage ; les profils imbriqués permettent de combiner des comportements.
- La surveillance de l’intégrité et la mise en cache DNS influent sur les délais de basculement et la distribution observée.
- Gateway Load Balancer chaîne les appliances prises en charge dans le chemin du trafic.
- L’inspection avec état exige des flux symétriques et une configuration du tunnel adaptée à l’appliance.
- Choisissez le service en fonction de l’emplacement de la décision : DNS, couche 4, HTTP ou chemin d’appliance en ligne.
