---
id: clf-l-2.4
exam: clf-c02
lang: fr
title: "Services de sécurité : Shield, WAF, GuardDuty, Inspector, Security Hub et où trouver de l'aide"
summary: "Quel service AWS bloque les attaques, lequel détecte les menaces, lequel trouve les vulnérabilités ou les données sensibles, comment s'articulent les contrôles réseau, et où se trouvent les conseils et les produits de sécurité."
---

## Scénario

Une billetterie en ligne traverse une mauvaise semaine. Le mardi, un afflux de trafic frappe le site pendant la vente d'un grand concert. Le mercredi, ses journaux montrent des appels d'API venant d'une plage d'adresses IP connue pour ses attaques, avec une clé d'accès qui ne devrait servir que depuis le bureau. Le jeudi, une analyse signale une bibliothèque obsolète présentant une vulnérabilité connue sur deux instances EC2. Le vendredi, le RSSI demande au responsable des opérations un plan : quel service AWS traite chaque problème, comment l'équipe voit tous les constats au même endroit, et où obtenir de l'aide la prochaine fois.

## Ce qu'il faut savoir

### Protéger, détecter, trouver, réagir

Les services de sécurité d'AWS se répartissent en quelques groupes. Apprendre d'abord le groupe permet de repérer plus facilement la bonne réponse.

| Groupe | Question | Services |
|---|---|---|
| **Protéger** | Comment bloquer les attaques avant qu'elles n'atteignent l'application ? | AWS Shield, AWS WAF, AWS Firewall Manager, groupes de sécurité, listes de contrôle d'accès réseau |
| **Détecter** | Se passe-t-il quelque chose de suspect en ce moment ? | Amazon GuardDuty |
| **Trouver les faiblesses** | Qu'est-ce qui, dans notre environnement, est vulnérable ou exposé ? | Amazon Inspector, Amazon Macie, AWS Trusted Advisor |
| **Agréger** | Où voit-on tout ensemble ? | AWS Security Hub |
| **Investiguer** | Qu'est-ce qui a causé ce constat ? | Amazon Detective |

### AWS Shield

**AWS Shield** protège contre les attaques par déni de service distribué (DDoS). **Shield Standard** est automatique et inclus sans surcoût pour tous les clients AWS. Il défend contre les attaques les plus courantes de la couche réseau et de la couche transport, sur des services comme Amazon CloudFront et Amazon Route 53. **Shield Advanced** est un service payant qui ajoute une détection et une atténuation plus poussées, une visibilité sur les attaques, l'accès à l'équipe de réponse AWS Shield et une protection contre les surcoûts liés à la montée en charge provoquée par une attaque.

### AWS WAF

**AWS WAF** est un pare-feu d'application web. Vous écrivez des règles, ou utilisez des groupes de règles gérés, qui inspectent les requêtes HTTP et HTTPS et les autorisent, les bloquent ou les comptent. Les règles peuvent stopper des attaques courantes comme l'injection SQL et le cross-site scripting, limiter le débit des requêtes, bloquer les robots malveillants ou filtrer par pays. WAF s'exécute sur des ressources comme les distributions Amazon CloudFront, les Application Load Balancers et les API Amazon API Gateway. Shield arrête les inondations ; WAF filtre les requêtes selon leur contenu.

### Amazon GuardDuty

**Amazon GuardDuty** est un service de détection des menaces. Il analyse des sources de données comme les événements AWS CloudTrail, les VPC Flow Logs et les journaux DNS, et s'appuie sur du renseignement sur les menaces et sur l'apprentissage automatique pour émettre des constats. Par exemple : des appels d'API depuis une adresse IP malveillante connue, une instance qui communique avec un pool de minage de cryptomonnaies, ou des identifiants utilisés depuis un lieu inhabituel. On l'active Région par Région, sans agent à installer pour les sources de données principales.

### Amazon Inspector

**Amazon Inspector** est un service automatisé de gestion des vulnérabilités. Il analyse les instances Amazon EC2, les images de conteneurs dans Amazon ECR et les fonctions AWS Lambda à la recherche de vulnérabilités logicielles connues et d'expositions réseau non prévues, puis attribue un score à chaque constat. Il relance l'analyse lorsque de nouvelles vulnérabilités sont publiées.

### Amazon Macie et Amazon Detective

- **Amazon Macie** découvre les données sensibles, comme les informations personnelles, dans Amazon S3, et signale les buckets publics ou non chiffrés.
- **Amazon Detective** aide à investiguer la cause profonde d'un constat en construisant un graphe des activités liées.

### AWS Security Hub

**AWS Security Hub** offre une vue de votre posture de sécurité sur l'ensemble des comptes. Il rassemble les constats de GuardDuty, Inspector, Macie et des outils partenaires en un seul endroit, et exécute des contrôles automatisés selon des normes de sécurité et des bonnes pratiques. C'est là que le responsable des opérations voit réunis les quatre jours de la mauvaise semaine.

### Contrôles au niveau réseau

- **Les groupes de sécurité** sont des pare-feux à états sur les instances et les interfaces réseau, avec des règles d'autorisation uniquement.
- **Les listes de contrôle d'accès réseau** sont des règles sans état sur les sous-réseaux, avec des règles d'autorisation et de refus.
- **AWS Firewall Manager** applique des règles WAF, des protections Shield Advanced et des politiques de groupes de sécurité sur de nombreux comptes d'une organisation.

### Où trouver de l'aide en sécurité

- **AWS Trusted Advisor** inspecte votre environnement et recommande des changements pour réduire les coûts, améliorer la disponibilité et les performances, ou combler des lacunes de sécurité, comme des ports ouverts ou un utilisateur root sans MFA. Tous les contrôles exigent Business Support+ ou une offre supérieure ; l'offre Basic donne accès à un ensemble de base.
- **AWS Marketplace** référence des produits de sécurité tiers, comme des pare-feux et des protections des terminaux, que vous pouvez acheter et déployer sur AWS.
- **La documentation AWS**, le **AWS Knowledge Center**, le **AWS Security Center** et le **AWS Security Blog** fournissent des recommandations officielles et des exemples.

## Comment cela fonctionne en pratique

Le responsable des opérations rédige le plan sous forme de tableau de problèmes et de contrôles, puis décrit les étapes de mise en place.

```text
Problème                       Service             Action
Mardi : afflux de trafic        Shield Standard     déjà actif, automatique
                                Shield Advanced     évaluer pour les jours de soldes
                                AWS WAF             règle basée sur le débit sur CloudFront
Mercredi : appels d'IP suspectes GuardDuty           activer dans toutes les Régions utilisées
                                IAM                 faire tourner la clé, passer à un rôle
Jeudi : bibliothèque vulnérable Inspector           activer l'analyse EC2 et ECR
                                Systems Manager     correctif lors de la prochaine fenêtre de changement
Vendredi : vue unique           Security Hub        activer, ajouter GuardDuty et Inspector
```

### Activer la détection

Depuis la CLI, l'équipe active GuardDuty dans la Région principale :

```text
aws guardduty create-detector --enable --region eu-west-1
```

Les constats apparaissent dans la console GuardDuty avec une gravité, la ressource concernée et une action recommandée. Security Hub les affiche ensuite avec les constats d'Inspector.

### Une règle de débit dans AWS WAF

L'équipe ajoute une règle basée sur le débit à la liste de contrôle web de la distribution CloudFront : bloquer toute adresse IP unique qui envoie plus d'un nombre défini de requêtes sur une fenêtre de cinq minutes. Les fans légitimes sont réparties sur de nombreuses adresses, elles passent donc, alors qu'une source unique et bruyante est bloquée.

### Réagir au constat GuardDuty

La clé d'accès mentionnée dans le constat est désactivée immédiatement, et CloudTrail est vérifié pour chaque appel effectué avec elle. Le script qui utilisait cette clé passe sur un rôle IAM, si bien qu'il ne reste aucune clé de longue durée à voler.

## Pièges courants

- **Choisir WAF pour un DDoS volumétrique.** Shield traite les DDoS ; WAF filtre les requêtes selon leur contenu et leur débit. Les deux fonctionnent ensemble.
- **Confondre GuardDuty et Inspector.** GuardDuty détecte les menaces actives à partir des journaux. Inspector trouve les vulnérabilités logicielles et les expositions.
- **Croire que Shield Standard coûte plus cher.** Il est automatique et inclus pour tous les clients. Shield Advanced est l'offre payante.
- **Utiliser Macie pour les vulnérabilités.** Macie trouve les données sensibles dans S3 ; Inspector trouve les vulnérabilités.
- **Activer un service dans une seule Région.** GuardDuty et Security Hub sont régionaux ; activez-les là où vous exécutez vos charges de travail.

## Points clés de l'examen

- Associer une menace au bon service : DDoS à Shield, filtrage des requêtes à WAF, détection des menaces à GuardDuty, vulnérabilités à Inspector.
- Connaître la différence entre Shield Standard et Shield Advanced.
- Reconnaître Security Hub comme la vue centrale des constats et des contrôles de posture.
- Identifier où trouver les informations de sécurité : Trusted Advisor, Knowledge Center, Security Center, documentation, Marketplace.
- Placer les groupes de sécurité et les listes de contrôle d'accès réseau parmi les contrôles au niveau réseau.

## Résumé

- Shield protège contre les DDoS ; Standard est gratuit et automatique, Advanced ajoute une aide à la réponse et une protection des coûts.
- WAF filtre les requêtes web avec des règles sur CloudFront, les équilibreurs de charge et API Gateway.
- GuardDuty détecte les menaces à partir des journaux ; Inspector trouve les vulnérabilités ; Macie trouve les données sensibles.
- Security Hub regroupe les constats et vérifie la posture selon des normes.
- Trusted Advisor, la documentation AWS et Marketplace sont les principaux lieux d'aide et de produits de sécurité.
