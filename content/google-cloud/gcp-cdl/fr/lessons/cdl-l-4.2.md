---
id: cdl-l-4.2
exam: gcp-cdl
lang: fr
title: "Calcul sur Google Cloud : Compute Engine, GKE, Cloud Run et Cloud Run functions"
summary: "La valeur métier de l'exécution de machines virtuelles sur Compute Engine, de conteneurs sur GKE et de code serverless sur Cloud Run et Cloud Run functions, et la façon de choisir entre eux."
---

## Scénario

Une entreprise de médias exploite un site d'actualités, un service de transcodage vidéo et une série de petits scripts qui redimensionnent les images lorsque les éditeurs les téléversent. Le trafic est multiplié par dix quand une grande actualité éclate. L'équipe plateforme passe la moitié de sa semaine à appliquer des correctifs aux serveurs et à redimensionner les clusters à la main. Lors d'une revue post-incident, après le ralentissement du site pendant la soirée électorale, le responsable de l'ingénierie écrit : « Nous avons besoin de la bonne option de calcul pour chaque travail, et il faut qu'elle passe à l'échelle sans que nous ayons à intervenir. »

## Ce qu'il faut savoir

### Compute Engine : machines virtuelles sur l'infrastructure de Google

**Compute Engine** vous permet de créer et d'exécuter des machines virtuelles sur l'infrastructure de Google. Vous choisissez le type de machine (CPU, mémoire, GPU), l'image du système d'exploitation, les disques et le réseau.

Valeur métier :

- **Contrôle et compatibilité** : exécuter presque tous les logiciels, y compris les applications commerciales qui exigent un système d'exploitation précis.
- **Migration rapide** : rehoster des serveurs existants avec peu de modifications.
- **Choix des types de machines**, des petites VM à usage général aux machines optimisées pour la mémoire ou pour les accélérateurs.
- **Tarification flexible** : à la demande, remises d'engagement d'usage pour les charges stables, et Spot VM pour les travaux interruptibles.
- **Mise à l'échelle et résilience** grâce aux groupes d'instances gérés, à l'autoscaling et à l'équilibrage de charge.

Le compromis : vous gérez le système d'exploitation, les correctifs et une grande partie de la conception de la mise à l'échelle.

### GKE : Kubernetes géré pour les conteneurs

**Google Kubernetes Engine (GKE)** est le service Kubernetes géré de Google. Kubernetes est né chez Google, et GKE exécute le plan de contrôle à votre place. GKE propose deux modes :

- **Autopilot** : Google gère les nœuds, la mise à l'échelle et une grande partie de la configuration de sécurité. Vous déployez les charges de travail et payez les ressources qu'elles demandent.
- **Standard** : vous gérez les pools de nœuds et avez davantage de contrôle sur la configuration.

Valeur métier : les conteneurs fonctionnent partout de la même façon, de nombreux services partagent efficacement l'infrastructure, les déploiements et les retours arrière sont rapides, et la plateforme se met à l'échelle et se répare toute seule. GKE convient aux organisations qui exécutent de nombreux services conteneurisés ou qui ont besoin de la portabilité Kubernetes.

### Cloud Run : conteneurs serverless

**Cloud Run** est une plateforme serverless entièrement gérée pour exécuter des conteneurs. Vous déployez une image de conteneur ou du code source ; Cloud Run lui attribue un point d'accès HTTPS, la met à l'échelle en fonction des requêtes, et peut descendre à zéro lorsqu'il n'y a pas de trafic.

Valeur métier : pas de serveurs ni de clusters à gérer, paiement à l'usage, déploiement rapide et mise à l'échelle automatique pour un trafic irrégulier. Il convient aux applications web, aux API et aux travaux en arrière-plan empaquetés sous forme de conteneurs.

### Cloud Run functions : code piloté par les événements

**Cloud Run functions** (anciennement Cloud Functions) exécute de petits morceaux de code en réponse à des événements ou à des requêtes HTTP, comme l'arrivée d'un fichier dans un bucket Cloud Storage ou un message sur un topic Pub/Sub. Vous écrivez une fonction ; Google la construit et l'exécute sur Cloud Run.

Valeur métier : très peu à gérer, rapidité pour construire la logique de liaison et les automatisations, et coût lié aux événements réels.

### Choisir

| Option | Vous gérez | Mise à l'échelle | Idéal pour |
|---|---|---|---|
| Compute Engine | OS, logiciels, conception de la mise à l'échelle | Avec des groupes d'instances | Applications historiques et commerciales, contrôle total, matériel spécial |
| GKE | Les charges de travail (Autopilot) ou aussi les nœuds (Standard) | Pods et nœuds | De nombreux services conteneurisés, portabilité Kubernetes |
| Cloud Run | Conteneur ou code source | Automatiquement, y compris jusqu'à zéro | Applications web et API en conteneurs, trafic irrégulier |
| Cloud Run functions | Une fonction | Par événement | Code de liaison et automatisations pilotées par les événements |

Règle pratique : choisissez l'option la plus gérée qui répond au besoin technique. Ne passez aux VM que si vous avez besoin de contrôle.

### Mise à l'échelle et facturation pour chaque option

Chaque option se met à l'échelle et se facture différemment, et cela décide souvent du choix. Compute Engine facture le temps de VM pendant que la VM tourne, qu'elle soit occupée ou non ; une VM inactive coûte donc de l'argent. Les groupes d'instances gérés peuvent ajouter et retirer des VM, mais il y a toujours un minimum. GKE Autopilot facture les ressources demandées par vos charges de travail, et Standard facture les nœuds que vous exécutez. Cloud Run facture les ressources utilisées pendant le traitement des requêtes (ou le temps d'instance si vous le choisissez), et peut descendre à zéro ; un service sans trafic la nuit coûte donc peu. Cloud Run functions facture par invocation et par temps de calcul. Pour les charges qui ont de longues périodes calmes et de courts pics, les options serverless sont en général les moins chères. Pour les charges stables et lourdes qui tournent toute la journée, les VM ou GKE avec des remises d'engagement d'usage peuvent coûter moins cher. Les dirigeants doivent demander le profil de trafic avant d'approuver une plateforme.

### Portabilité

Les conteneurs sont le fil conducteur. Une image de conteneur construite pour Cloud Run peut aussi tourner sur GKE, et inversement, car les deux utilisent des images de conteneurs standard. Cela garde les options ouvertes : une équipe peut commencer sur Cloud Run et passer à GKE plus tard si elle a besoin de plus de contrôle.

## Comment cela fonctionne en pratique

Le responsable de l'ingénierie affecte chaque charge de travail.

```text
Charge de travail           Aujourd'hui          Cible                 Raison
Site d'actualités (sans état) 6 VM, mise à l'échelle manuelle Cloud Run     pics x10, descente à zéro la nuit
Transcodage vidéo           4 grosses VM         GKE Autopilot         nombreux travaux de conteneurs en parallèle
Redimensionnement à l'envoi cron sur VM          Cloud Run functions   déclencheur : objet Cloud Storage finalisé
Serveur publicitaire sous licence 2 VM (OS éditeur) Compute Engine     l'éditeur ne certifie que son image d'OS
```

### Soirée électorale, à nouveau

Lors du prochain grand événement, Cloud Run ajoute des instances en quelques secondes quand les requêtes augmentent, puis les retire quand le trafic baisse. Le service de transcodage met les travaux en file d'attente, que GKE exécute dans des conteneurs en parallèle. Chaque téléversement d'image déclenche une fonction qui écrit les miniatures, sans serveur qui attend inactif. Seul le serveur publicitaire tourne encore sur des VM, dans un groupe d'instances géré avec autoscaling.

### Ce que gagne l'équipe

Les correctifs se réduisent aux deux VM du serveur publicitaire. La facture suit le trafic au lieu de la capacité de pointe. Les mises en production deviennent des déploiements de conteneurs qui peuvent revenir en arrière en quelques minutes. L'équipe consacre désormais son temps aux fonctionnalités produit.

## Pièges courants

- **Utiliser des VM pour tout.** De nombreuses charges web fonctionnent mieux et moins cher sur Cloud Run.
- **Choisir GKE pour une petite application.** Kubernetes ajoute des concepts ; Cloud Run peut suffire.
- **Oublier que la descente à zéro a un coût.** La première requête après une période d'inactivité peut être plus lente ; définissez un nombre minimal d'instances si cela compte.
- **Considérer les fonctions comme une plateforme applicative complète.** Les fonctions conviennent aux petites tâches pilotées par les événements ; les services plus importants relèvent de Cloud Run ou de GKE.
- **Ignorer les licences.** Certains logiciels commerciaux ne sont pris en charge que sur des VM précises.

## Points clés de l'examen

- Expliquer la valeur métier de Compute Engine pour exécuter des VM.
- Expliquer la valeur métier de GKE pour déployer et gérer des conteneurs, y compris Autopilot.
- Expliquer la valeur métier du serverless avec Cloud Run et Cloud Run functions.
- Choisir l'option de calcul qui correspond au besoin de contrôle, au profil de trafic et à l'effort de l'équipe.

## Résumé

- Compute Engine : des VM avec un contrôle total et une tarification flexible.
- GKE : Kubernetes géré ; Autopilot gère les nœuds pour vous.
- Cloud Run : conteneurs serverless qui se mettent à l'échelle avec les requêtes, jusqu'à zéro.
- Cloud Run functions : code piloté par les événements, avec une gestion minimale.
- Choisissez l'option la plus gérée qui répond encore à l'exigence.
