---
id: clf-l-4.3
exam: clf-c02
lang: fr
title: "Ressources techniques et offres AWS Support"
summary: "Les offres AWS Support actuelles, Trusted Advisor et AWS Health, les partenaires et AWS Marketplace, où trouver la documentation et les réponses de la communauté, et comment signaler un abus."
---

## Scénario

Une chaîne de magasins de détail exploite son système de caisse sur AWS. Le mois dernier, un problème de base de données à 3 h du matin a dû attendre le matin, car l'entreprise n'avait que l'offre Basic et personne chez AWS n'a pu être joint pour un dossier technique. Les magasins ont perdu quatre heures de paiements par carte. Le CTO veut désormais une aide technique en continu pour la production, un interlocuteur nommé chez AWS pour les revues d'architecture avant la saison des fêtes, un moyen de voir les incidents côté AWS qui touchent les ressources de l'entreprise, et une liste des endroits où les ingénieurs doivent chercher avant d'ouvrir un dossier. Le responsable cloud reçoit le ticket.

## Ce qu'il faut savoir

### Offres AWS Support (gamme actuelle)

| Offre | Principales fonctionnalités |
|---|---|
| **Basic** | Incluse pour chaque compte. Aide sur le compte et la facturation, hausses de quotas de service, documentation, livres blancs, AWS re:Post, vérifications de base de Trusted Advisor, AWS Health Dashboard |
| **AWS Business Support+** | Assistance technique 24 h/24 et 7 j/7, avec une aide assistée par l'IA qui connaît votre environnement, et accès aux ingénieurs AWS. Ensemble complet des vérifications Trusted Advisor |
| **AWS Enterprise Support** | Tout ce qui précède, plus un **gestionnaire de compte technique (TAM)** désigné, une réponse plus rapide pour les dossiers critiques pour l'activité, et AWS Security Incident Response inclus |
| **AWS Unified Operations** | Le niveau le plus élevé, pour les opérations critiques avec l'engagement le plus étroit |

AWS a annoncé que les anciennes offres **Developer**, **Business** et **Enterprise On-Ramp** prendront fin le 1er janvier 2027. Les supports d'étude plus anciens qui citent ces offres sont dépassés pour les nouveaux clients.

### Choisir une offre

| Besoin | Offre la moins chère qui convient |
|---|---|
| Questions de facturation et hausses de quotas uniquement | Basic |
| Dossiers techniques 24 h/24 et 7 j/7 pour la production | Business Support+ |
| Un TAM désigné et des revues proactives | Enterprise Support |
| Opérations critiques avec l'engagement le plus étroit | Unified Operations |

### AWS Trusted Advisor

**AWS Trusted Advisor** inspecte votre environnement AWS et formule des recommandations lorsqu'il existe des occasions d'économiser de l'argent, d'améliorer la disponibilité et les performances du système, ou de combler des failles de sécurité. Les catégories comprennent l'optimisation des coûts, les performances, la sécurité, la tolérance aux pannes, les limites de service (quotas) et l'excellence opérationnelle. Basic inclut un ensemble de vérifications de base ; Business Support+ et les offres supérieures donnent accès à toutes les vérifications et permettent de les utiliser via l'API AWS Support.

### AWS Health

**AWS Health** donne une visibilité continue sur l'état de vos ressources et des services AWS que vous utilisez. Le **AWS Health Dashboard** affiche les événements qui touchent votre compte, comme une panne dans une AZ, une maintenance planifiée ou une action requise, ainsi que l'état général des services. L'**API AWS Health** permet d'automatiser les réactions, par exemple en envoyant les événements vers Amazon EventBridge, puis vers un canal de discussion.

### Trouver des réponses avant d'ouvrir un dossier

| Ressource | Ce qu'elle propose |
|---|---|
| **Documentation AWS** et **livres blancs** | Référence officielle pour chaque service, et conseils d'architecture |
| **AWS Prescriptive Guidance** | Stratégies, guides et modèles éprouvés pour les migrations et les architectures |
| **AWS Knowledge Center** | Réponses aux questions de support les plus fréquentes |
| **AWS re:Post** | Questions et réponses de la communauté, avec la participation d'experts AWS |
| **Blogs AWS** et **AWS Skill Builder** | Actualités, exemples et formations |

### Partenaires et Marketplace

- Le **AWS Partner Network (APN)** comprend les **intégrateurs de systèmes**, des partenaires de conseil qui conçoivent, migrent et exploitent les charges de travail, et les **éditeurs de logiciels indépendants (ISV)** qui vendent des logiciels fonctionnant sur AWS ou s'y intégrant. Les partenaires bénéficient de formations, de certifications et d'autres avantages.
- **AWS Marketplace** est un catalogue numérique sélectionné de logiciels, de données et de services tiers que vous pouvez trouver, acheter, déployer et gérer sur AWS. Les frais apparaissent sur votre facture AWS, et la plateforme propose des outils de gestion des coûts, de gouvernance et de droits.
- **AWS Professional Services** et les **architectes de solutions AWS** sont les experts propres d'AWS pour les projets plus importants et les conseils de conception.

### Signaler un abus

Si des ressources AWS servent à un abus, comme le spam, le balayage de ports, le déni de service ou des contenus illégaux, vous le signalez à l'équipe **AWS Trust and Safety**, que les ressources vous appartiennent ou qu'elles appartiennent à un autre client.

## Comment cela fonctionne en pratique

Le responsable cloud rédige la décision de support.

```text
Exigence                                 Réponse
Assistance technique 24h/24 et 7j/7 pour le paiement   AWS Business Support+ (minimum)
Interlocuteur nommé pour les revues d'architecture     AWS Enterprise Support (TAM)
Incidents côté AWS sur nos ressources    AWS Health Dashboard, événements vers EventBridge
Contrôles de santé sur coûts, sécurité, limites  Trusted Advisor, contrôles complets avec offre payante
Décision : Enterprise Support sur le compte de production
```

### Ouvrir un dossier à 3 h du matin

Avec la nouvelle offre, l'ingénieur d'astreinte ouvre le **Support Center**, choisit l'assistance technique, le service (Amazon RDS) et la gravité qui correspond à l'impact sur la production. Le dossier peut aussi être ouvert depuis la CLI :

```text
aws support create-case --subject "RDS checkout DB unreachable" --service-code amazon-rds --severity-code urgent --category-code connectivity --communication-body "Production checkout database not accepting connections since 03:05 UTC."
```

L'API AWS Support utilisée par cette commande exige une offre de support payante.

### Router les événements AWS Health

L'équipe crée une règle EventBridge qui filtre les événements AWS Health pour RDS et EC2 et les envoie vers une rubrique SNS du canal d'astreinte. Quand AWS planifie une maintenance sur un hôte de base de données, l'équipe le voit plusieurs jours à l'avance, au lieu de le découvrir pendant un incident.

### La liste de premiers réflexes des ingénieurs

Avant d'ouvrir un dossier, les ingénieurs consultent le AWS Health Dashboard pour un événement côté AWS, puis le Knowledge Center et la documentation AWS pour le message d'erreur, puis re:Post. La revue d'architecture des fêtes est réservée avec le TAM, qui organise aussi une revue des constats de Trusted Advisor.

## Pièges courants

- **Attendre des dossiers techniques avec Basic.** Basic couvre l'aide sur le compte et la facturation ; le support technique exige une offre payante.
- **Attendre un TAM avec Business Support+.** Un TAM désigné est inclus à partir d'Enterprise Support.
- **Utiliser d'anciens noms d'offres.** Developer, Business et Enterprise On-Ramp prennent fin ; apprenez la gamme actuelle.
- **Confondre Trusted Advisor et AWS Health.** Trusted Advisor vérifie votre configuration ; AWS Health signale les événements AWS qui vous touchent.
- **Signaler un abus uniquement par un dossier de support.** Les signalements d'abus vont à l'équipe AWS Trust and Safety.

## Points clés de l'examen

- Comparer les offres AWS Support actuelles et choisir la moins chère qui répond à un besoin.
- Savoir ce que vérifie Trusted Advisor et quelles offres donnent accès à l'ensemble complet.
- Reconnaître le AWS Health Dashboard et l'API AWS Health pour les événements qui touchent vos ressources.
- Identifier la documentation, Prescriptive Guidance, Knowledge Center et re:Post comme ressources d'autoassistance.
- Expliquer les rôles de l'APN, des intégrateurs de systèmes, des ISV, d'AWS Marketplace et de l'équipe Trust and Safety.

## Résumé

- Offres actuelles : Basic, Business Support+, Enterprise Support et Unified Operations.
- Business Support+ ajoute l'assistance technique 24 h/24 et 7 j/7 ; Enterprise Support ajoute un TAM désigné.
- Trusted Advisor recommande des changements pour les coûts, les performances, la sécurité, la tolérance aux pannes et les limites.
- AWS Health affiche les événements AWS qui touchent votre compte et peut alimenter l'automatisation.
- Les partenaires, Marketplace, la documentation, re:Post et l'équipe Trust and Safety complètent les ressources.
