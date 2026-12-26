---
id: az700-l-security-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-3
lang: fr
title: Concevoir et configurer des stratégies WAF Azure
summary: Placer les stratégies WAF au bon point d’application HTTP, ajuster les règles gérées et personnalisées, et passer de la détection à la
  prévention en s’appuyant sur les journaux.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/networking/design-guide/web-application-firewall
  title: Web Application Firewall for Azure networks (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - A WAF policy is a standalone Azure resource that contains
  - Deploy WAF as a policy attached to either Azure Application Gateway
  - WAF operates only at Layer 7 and understands HTTP semantics
- url: https://learn.microsoft.com/en-us/azure/web-application-firewall/afds/waf-front-door-policy-settings
  title: Policy settings for Web Application Firewall in Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - A web application firewall (WAF) policy allows you to control access
  - the WAF doesn't take any actions other than to monitor and log
  - the WAF takes the specified action if a request matches a rule
- url: https://learn.microsoft.com/en-us/azure/web-application-firewall/ag/create-waf-policy-ag
  title: Create Web Application Firewall policies for Application Gateway (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - All new Web Application Firewall's WAF settings
  - In Detection mode, WAF doesn't block any requests
  - matching rules defined in the Microsoft Managed Rulesets you selected are blocked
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
Une entreprise de vente au détail exploite une boutique publique via Azure Front Door et une application de commande régionale derrière Application Gateway. Un examen de sécurité exige des protections gérées contre les attaques Web courantes, mais l’équipe applicative utilise des paramètres de requête personnalisés susceptibles de provoquer des faux positifs. Elle doit choisir le bon emplacement WAF, ajuster le comportement de la stratégie en toute sécurité et associer les stratégies à l’écouteur ou au point de terminaison prévu.
:::

## Ce que vous devez savoir

### Ce qu’évalue un WAF

Un pare-feu d’applications Web inspecte les requêtes HTTP afin de détecter les motifs associés aux attaques de la couche applicative. Les stratégies Azure WAF définissent le mode de fonctionnement, les ensembles de règles gérées, les règles personnalisées et les exclusions. Les règles gérées fournissent une logique de détection maintenue par le fournisseur pour les menaces courantes. Les règles personnalisées expriment des conditions propres à l’application, comme des restrictions d’adresses IP sources ou des attributs de requête. Les exclusions empêchent l’inspection de composants de requête sélectionnés par certaines règles gérées lorsqu’un faux positif confirmé affecte le trafic légitime.

Une exclusion est une exception ciblée, pas un moyen de désactiver globalement la protection. Identifiez la règle exacte, la variable de correspondance et le sélecteur à l’origine du faux positif. Confirmez que l’application a réellement besoin de l’entrée exclue. Limitez l’exception à la stratégie applicable la plus restreinte et consignez sa raison. Des exclusions trop larges peuvent masquer du contenu malveillant dans des champs qui doivent toujours être inspectés.

### Emplacement de Front Door et d’Application Gateway

Azure Front Door est un service Edge mondial adapté aux applications exposées à Internet qui nécessitent un point d’entrée HTTP mondial et une distribution en périphérie. Selon la portée de la stratégie, sa stratégie WAF est associée à des ressources Front Door, comme un domaine ou un point de terminaison de route. Application Gateway est un service régional de distribution d’applications, et son WAF protège le trafic qui transite par cette passerelle. Sa stratégie WAF peut être associée à la portée de la passerelle, de l’écouteur ou de la règle basée sur le chemin. La portée détermine quelles requêtes héritent de la stratégie.

Choisissez l’emplacement WAF qui correspond au chemin réel des requêtes. Si les utilisateurs passent par Front Door avant d’atteindre une origine Application Gateway, les deux services peuvent faire partie du chemin, mais chaque stratégie protège le trafic à son propre point d’application. Ne considérez pas une stratégie WAF comme un filtre réseau indépendant qui protège un serveur principal auquel les utilisateurs peuvent accéder par une autre route non protégée. Lorsque l’architecture exige une inspection, restreignez les chemins alternatifs.

### Modes de détection et de prévention

Le mode détection évalue les requêtes et consigne les correspondances sans les bloquer. Utilisez-le pendant l’ajustement initial ou pour examiner un faux positif suspecté. Il ne fournit pas de protection active. Le mode prévention applique l’action configurée aux requêtes correspondantes, ce qui inclut généralement le blocage et la journalisation. Planifiez une transition contrôlée : observez le trafic réel, examinez les journaux, ne modifiez que les exclusions ou paramètres de règle justifiés, puis activez la prévention avec un suivi et un plan de retour arrière.

Ne déduisez pas qu’une stratégie protège le trafic au seul motif qu’elle existe. Elle doit être activée, associée à la bonne portée de ressource et placée sur le chemin du trafic. Confirmez la configuration des paramètres de diagnostic et consultez la destination appropriée des journaux WAF. Une stratégie en mode détection peut signaler des correspondances semblables à des attaques tout en laissant la requête atteindre l’application. Ce comportement est utile pendant l’ajustement, mais ne répond pas à une exigence de blocage de ces requêtes.

### Ensembles de règles gérées et règles personnalisées

Les ensembles de règles gérées et leurs versions disponibles dépendent du produit et du niveau WAF. Consultez la documentation actuelle du produit avant de choisir un ensemble de règles. Un ensemble plus récent peut améliorer la couverture, mais aussi modifier les correspondances et augmenter les faux positifs. Mettez les changements d’ensemble de règles à l’essai en mode détection, examinez les journaux et testez des comportements représentatifs de l’application avant de passer en mode prévention.

Les règles gérées et les règles personnalisées remplissent des fonctions différentes. Les règles gérées détectent des motifs d’attaque connus dans les composants des requêtes. Les règles personnalisées codifient des politiques locales, par exemple autoriser une plage connue d’un partenaire ou bloquer une méthode interdite. Leur ordre d’évaluation et leur action sont importants. Selon le produit et la sémantique des règles, une autorisation personnalisée peut influer sur l’application des inspections suivantes. Consultez la documentation des règles propres à Front Door ou à Application Gateway au lieu de supposer qu’une règle portant le même nom se comporte de façon identique dans les deux produits.

### Comparer les décisions de stratégie

| Besoin | WAF Front Door | WAF Application Gateway |
| --- | --- | --- |
| Protéger un point d’entrée HTTP mondial | Associer la stratégie à la portée Front Door qui reçoit le domaine ou la route | Ne constitue pas le point d’application Edge mondial |
| Protéger un écouteur de passerelle régional | Peut inspecter le trafic plus tôt à la périphérie, mais ne remplace pas la portée de la passerelle | Associer la stratégie à la portée requise de la passerelle, de l’écouteur ou du chemin |
| Observer les faux positifs possibles | Le mode détection consigne les correspondances et autorise les requêtes | Le mode détection consigne les correspondances et autorise les requêtes |
| Bloquer les requêtes correspondantes | Le mode prévention applique les actions configurées | Le mode prévention applique les actions configurées |
| Exempter un champ de requête dont le besoin est confirmé | Configurer une exclusion ciblée dans la stratégie | Configurer une exclusion ciblée dans la stratégie |

## Fonctionnement en pratique

L’équipe de la boutique commence par une stratégie WAF Front Door en mode détection. L’API de commande derrière Application Gateway possède sa propre stratégie, car l’écouteur régional est également un point d’entrée direct pour le trafic de partenaires approuvés. L’équipe de sécurité repère un argument de requête nommé `searchText` qui déclenche une règle gérée pour un format de requête hérité documenté.

Dans le portail, créez la stratégie pour le produit approprié, sélectionnez un ensemble de règles gérées adapté et pris en charge par le niveau déployé, puis commencez en mode détection. Associez la stratégie Front Door au domaine ou à la route Front Door visés. Pour Application Gateway, sélectionnez la passerelle, l’écouteur ou la règle de chemin qui traite réellement la requête. Évitez d’appliquer au niveau de l’écouteur une stratégie destinée à un hôte sans rapport dont les exigences diffèrent.

Un cycle d’ajustement sûr suit ces étapes :

1. Faites passer le trafic normal de la boutique et de l’API par le point d’application WAF. Vérifiez que l’origine n’est pas accessible par un chemin public imprévu.
2. Activez les journaux de diagnostic et consignez, pour chaque événement signalé, l’heure, le chemin de la requête, la règle correspondante, l’action et la portée de la stratégie.
3. Reproduisez la requête légitime dans un environnement de test et confirmez quel composant précis de la requête a déclenché la correspondance.
4. Ajoutez une exclusion ciblée pour la variable et le sélecteur exacts uniquement si l’application en a besoin. N’exemptez pas toute la chaîne de requête pour faire disparaître une seule correspondance.
5. Testez à nouveau la requête légitime ainsi que des requêtes représentatives de celles utilisées dans des attaques. Un test qui confirme uniquement la requête métier peut ne pas révéler un contournement élargi.
6. Passez en mode prévention lorsque les responsables acceptent les éléments des journaux et les exclusions. Surveillez les requêtes bloquées et conservez une procédure de retour arrière.

Une stratégie Application Gateway peut être créée dans le portail ou au moyen de ressources ARM/Bicep. Une déclaration de ressource simplifiée illustre le principe d’association. En production, les valeurs telles que le type et la version de l’ensemble de règles doivent correspondre aux valeurs prises en charge pour la passerelle déployée.

```bicep
resource wafPolicy 'Microsoft.Network/ApplicationGatewayWebApplicationFirewallPolicies@2023-09-01' = {
  name: 'storefront-waf'
  location: resourceGroup().location
  properties: {
    policySettings: {
      state: 'Enabled'
      mode: 'Detection'
    }
  }
}
```

Cette ressource de stratégie doit encore comporter une configuration de règles gérées et être associée à la portée Application Gateway prévue. Avant le déploiement, vérifiez la version de l’API et le schéma dans la documentation Microsoft actuelle. Une déclaration de stratégie incomplète ne constitue pas une configuration WAF prête pour la production.

Lorsqu’une requête est bloquée après le passage en mode prévention, établissez la correspondance entre la requête du client, le journal WAF et la règle correspondante. Si l’événement est légitime, identifiez le changement d’ajustement sûr le plus ciblé. S’il est malveillant, maintenez le blocage et utilisez le journal comme élément de preuve pour l’incident. Examinez séparément la réponse de l’application, car une réponse 403 peut également provenir de l’autorisation applicative ou d’un autre proxy.

### Revue du réglage WAF

Gardez les preuves de requête précises : produit, écouteur ou route, source, heure, chemin de requête, règle correspondante, action et composant nommé dans le journal. Front Door et Application Gateway peuvent tous deux inspecter une requête ; identifiez donc le point d'application qui a généré l'événement. Une réponse réussie en périphérie ne prouve pas que la passerelle régionale ait accepté la même requête, et l'exclusion d'une stratégie ne s'applique pas à une autre.

Le mode Detection aide le propriétaire à observer les correspondances pendant le réglage, mais ne les bloque pas. Le mode Prevention peut bloquer une requête légitime si une règle gérée interprète un champ propre à l'application comme suspect. Reproduisez la requête dans un environnement de test, déterminez si l'application a besoin du champ et limitez toute exception au sélecteur et à la stratégie les plus précis. Testez ensuite une requête métier normale et une requête représentative de type attaque. Faites examiner le résultat par les responsables applicatif et sécurité avant de promouvoir la modification. Si les preuves ne confirment pas un faux positif, conservez la protection et examinez plutôt le comportement de l'application.
:::predict Une stratégie WAF Application Gateway en mode Prevention bloque un webhook partenaire, tandis que les requêtes Front Door vers la vitrine réussissent. Le journal WAF nomme une règle gérée et un champ de requête précis. Que doit vérifier l'opérateur avant de modifier la stratégie ?
Confirmez que la requête est passée par l'écouteur Application Gateway prévu, inspectez la règle et le champ correspondants, puis reproduisez le webhook légitime dans un environnement contrôlé. Si l'application a besoin de ce champ, envisagez seulement une exclusion étroite pour la variable et le sélecteur confirmés, puis retestez les requêtes légitimes et de type attaque. Gardez les preuves Front Door séparées, car les stratégies protègent des points d'application différents. Ne désactivez pas globalement l'ensemble de règles gérées pour rétablir une requête.
:::

```oca-lab
{
  "id": "az700-waf-false-positive-scope",
  "type": "branch",
  "title": "Régler un faux positif WAF sans affaiblir la stratégie",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "En mode Detection, le journal WAF Application Gateway montre une correspondance de règle gérée sur `searchText` pour un webhook partenaire valide. Que doit faire le propriétaire de la stratégie avant d'activer Prevention ?",
      "choices": [
        {
          "label": "Reproduire la requête valide, confirmer le champ nécessaire et tester une exclusion étroite ainsi que des requêtes de type attaque.",
          "verdict": "best",
          "outcome": "Le propriétaire peut corriger le conflit applicatif confirmé tout en vérifiant que les motifs malveillants restent détectables.",
          "explain": "Les exclusions doivent cibler la variable et le sélecteur confirmés les plus précis. Validez le trafic métier et des entrées représentatives de type attaque avant de changer l'application.",
          "next": "second"
        },
        {
          "label": "Désactiver l'ensemble de règles gérées parce qu'une requête valide a correspondu.",
          "verdict": "avoid",
          "outcome": "La modification supprime des protections plus larges sans établir que tout trafic correspondant est sûr.",
          "explain": "Un faux positif isolé ne justifie pas la désactivation de détections gérées sans rapport. Reproduisez la requête et identifiez d'abord la règle et la variable exactes."
        }
      ]
    },
    "second": {
      "prompt": "L'exclusion a été testée. Que faut-il vérifier avant de déclarer que le WAF protège la vitrine et la route partenaire ?",
      "choices": [
        {
          "label": "Se fier au nom de la ressource de stratégie et à une réponse réussie de la vitrine pour prouver les deux routes.",
          "verdict": "avoid",
          "outcome": "La route partenaire peut rester sans protection même si la requête de la vitrine réussit.",
          "explain": "L'existence d'une stratégie ne prouve pas son association ni son application sur chaque chemin. Validez chaque périmètre produit et les preuves de requête correspondantes."
        },
        {
          "label": "Vérifier l'association de stratégie aux périmètres réels de Front Door et Application Gateway, puis confirmer qu'aucun chemin direct non prévu ne contourne l'inspection.",
          "verdict": "best",
          "outcome": "La revue vérifie que chaque chemin de requête atteint la stratégie prévue pour son point d'application.",
          "explain": "Une stratégie WAF protège uniquement le trafic qui atteint son périmètre associé. Vérifiez la route et l'écouteur réels et testez tout autre chemin vers l'origine."
        }
      ]
    }
  }
}
```

:::warning Pièges courants
- **Laisser une stratégie de production en mode détection.** Le mode détection signale les correspondances, mais autorise les requêtes. Passez en mode prévention lorsque l’ajustement est terminé et que l’exigence de blocage est active.
- **Créer une stratégie sans l’associer.** Vérifiez la portée de la stratégie sur le point de terminaison Front Door ou l’écouteur et la route Application Gateway réellement utilisés.
- **Supposer que la stratégie Edge protège l’accès direct à l’origine.** Examinez les autres routes publiques et fermez celles qui contournent le point d’application prévu.
- **Ajouter une exclusion large pour un seul faux positif.** Exemptez uniquement le composant de requête exact et la règle validée.
- **Reprendre le choix d’un ensemble de règles d’un produit à l’autre sans vérifier la prise en charge.** Confirmez le niveau, le produit et la version actuelle de l’ensemble de règles.
- **Considérer qu’une requête bloquée prouve que le WAF en est la cause.** Avant de modifier la configuration, faites correspondre les horodatages, la stratégie, la règle et les journaux de diagnostic.
:::

:::exam-lens Points clés pour l’examen
- Choisir l’emplacement WAF de Front Door ou d’Application Gateway en fonction de l’architecture du trafic.
- Distinguer le mode détection du mode prévention et préciser leur effet sur les requêtes.
- Configurer une stratégie avec des règles gérées, des règles personnalisées et des exclusions de portée limitée.
- Choisir la portée d’association de stratégie adaptée aux domaines, passerelles, écouteurs ou chemins.
- Diagnostiquer un faux positif à partir des journaux WAF avant d’ajuster la stratégie.
:::

## Résumé

- Les stratégies WAF définissent le mode, les règles et les exclusions.
- Le mode détection observe et consigne. Le mode prévention applique les actions configurées.
- Front Door et Application Gateway protègent des points différents d’un chemin HTTP.
- La portée d’association d’une stratégie détermine quelles requêtes sont protégées.
- Ajustez les faux positifs à partir d’éléments probants et au moyen d’exclusions ciblées.
- Vérifiez que les chemins directs vers l’origine ne contournent pas le WAF prévu.
