---
id: clf-l-2.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.4]
lang: fr
title: "Services de sécurité : Shield, WAF, GuardDuty, Inspector, Security Hub et où trouver de l'aide"
summary: "Quel service AWS bloque les attaques, lequel détecte les menaces, lequel trouve les vulnérabilités ou les données sensibles, comment s'articulent les contrôles réseau, et où se trouvent les conseils et les produits de sécurité."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/shield-chapter.html
    title: "AWS Shield (AWS documentation)"
    checked: 2026-11-24
    expect: ["DDoS"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
    title: "AWS WAF (AWS documentation)"
    checked: 2026-11-24
    expect: ["web application firewall"]
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty? (AWS documentation)"
    checked: 2026-11-24
    expect: ["threat detection"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "What is Amazon Inspector? (AWS documentation)"
    checked: 2026-11-24
    expect: ["vulnerability", "Amazon EC2 instances", "container images in Amazon ECR", "Lambda functions"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
    title: "What is AWS Security Hub? (AWS documentation)"
    checked: 2026-11-24
    expect: ["security posture"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor (AWS Support User Guide)"
    checked: 2026-11-24
    expect: ["close security gaps"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-are-securityhub-services.html
    title: "What are Security Hub and Security Hub CSPM?"
    checked: 2026-12-24
    expect: ["Security Hub CSPM", "Security Hub", "GuardDuty", "Inspector"]
  - url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
    title: "What is Amazon Macie?"
    checked: 2026-12-24
    expect: ["sensitive data", "Amazon S3"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Plan de réponse après une mauvaise semaine
Une billetterie en ligne traverse trois journées difficiles. Mardi, une attaque DDoS volumétrique survient pendant une vente de concert. Mercredi, les journaux révèlent des identifiants divulgués utilisés depuis une adresse IP malveillante. Jeudi, une bibliothèque vulnérable obsolète apparaît sur deux serveurs web EC2. L’équipe doit choisir le service de protection, de détection, d’analyse ou d’agrégation adapté et conserver des éléments de preuve sûrs.
:::

## De la protection en périphérie à la visibilité centralisée

```oca-walkthrough
{
  "id": "clf-l-2-4-security-pipeline",
  "mode": "flow",
  "platform": "AWS Layered Security Architecture",
  "title": "Associer DDoS, attaques web, menaces actives et CVE aux services AWS adaptés",
  "caption": "Shield absorbe les inondations DDoS, WAF filtre le trafic HTTP malveillant, GuardDuty détecte les menaces actives dans les journaux, Inspector analyse les vulnérabilités logicielles et Security Hub agrège les constats.",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    {
      "id": "sh",
      "role": "Protection DDoS",
      "label": "AWS Shield"
    },
    {
      "id": "waf",
      "role": "Filtre HTTP L7",
      "label": "AWS WAF"
    },
    {
      "id": "gd",
      "role": "Détection des menaces",
      "label": "Amazon GuardDuty"
    },
    {
      "id": "insp",
      "role": "Analyse CVE",
      "label": "Amazon Inspector"
    },
    {
      "id": "hub",
      "role": "Vue centralisée",
      "label": "AWS Security Hub"
    }
  ],
  "edges": [
    {
      "from": "sh",
      "to": "waf",
      "label": "trafic L3/L4 sain"
    },
    {
      "from": "waf",
      "to": "gd",
      "label": "journaux d’exécution"
    },
    {
      "from": "gd",
      "to": "hub",
      "label": "constats de menace"
    },
    {
      "from": "insp",
      "to": "hub",
      "label": "constats CVE"
    }
  ],
  "steps": [
    {
      "label": "1. Absorber les attaques DDoS volumétriques à la périphérie (AWS Shield)",
      "note": "Shield Standard est automatique et gratuit pour tous les comptes AWS. Il protège les couches L3/L4 sur CloudFront et Route 53. Shield Advanced est payant et ajoute des mesures d’atténuation, l’accès à Shield Response Team (SRT) et une protection contre certains coûts de montée en charge DDoS.",
      "activeNodes": [
        "sh"
      ],
      "states": {
        "sh": "DDoS atténué"
      },
      "badge": "Shield absorbe les attaques volumétriques ; WAF inspecte les requêtes HTTP."
    },
    {
      "label": "2. Filtrer les requêtes HTTP malveillantes et les bots (AWS WAF)",
      "note": "Associé à CloudFront, Application Load Balancer ou API Gateway, AWS WAF peut bloquer l’injection SQL, XSS, bots malveillants, trafic géobloqué et adresses IP de scraping à débit élevé.",
      "activeNodes": [
        "sh",
        "waf"
      ],
      "activeEdge": "sh->waf",
      "states": {
        "waf": "Règles SQLi et débit"
      },
      "badge": "AWS Firewall Manager aide à appliquer les règles WAF/Shield dans AWS Organizations."
    },
    {
      "label": "3. Détecter les compromissions actives à partir des journaux (Amazon GuardDuty)",
      "note": "GuardDuty analyse CloudTrail, VPC Flow Logs et les journaux DNS avec du renseignement sur les menaces et du machine learning. Il peut signaler des clés compromises, du minage de cryptomonnaie ou des adresses IP malveillantes sans agent principal à installer.",
      "activeNodes": [
        "gd"
      ],
      "states": {
        "gd": "Clé volée signalée"
      },
      "badge": "GuardDuty est régional : activez-le dans chaque Région utilisée."
    },
    {
      "label": "4. Analyser EC2, les images ECR et Lambda à la recherche de CVE (Amazon Inspector)",
      "note": "Inspector analyse en continu les instances EC2, images de conteneur ECR et fonctions Lambda prises en charge pour détecter les vulnérabilités connues et expositions réseau involontaires. Une nouvelle CVE peut déclencher une nouvelle analyse.",
      "activeNodes": [
        "insp"
      ],
      "states": {
        "insp": "CVE dans une bibliothèque obsolète"
      },
      "badge": "Pour découvrir des données personnelles sensibles dans S3, associez Amazon Macie."
    },
    {
      "label": "5. Agréger les constats et l’état de sécurité (AWS Security Hub)",
      "note": "Security Hub rassemble les constats de GuardDuty, Inspector, Macie et d’outils partenaires dans une vue intercomptes comparée aux normes de sécurité. Amazon Detective aide à examiner les causes.",
      "activeNodes": [
        "gd",
        "insp",
        "hub"
      ],
      "activeEdge": "insp->hub",
      "states": {
        "hub": "Vue de sécurité unifiée"
      },
      "badge": "Les alertes dispersées deviennent une file d’actions avec des priorités."
    }
  ]
}
```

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

Problème                       Service             Action
Mardi : afflux de trafic        Shield Standard     déjà actif, automatique
                                Shield Advanced     évaluer pour les jours de soldes
                                AWS WAF             règle basée sur le débit sur CloudFront
Mercredi : appels d'IP suspectes GuardDuty           activer dans toutes les Régions utilisées
                                IAM                 faire tourner la clé, passer à un rôle
Jeudi : bibliothèque vulnérable Inspector           activer l'analyse EC2 et ECR
                                Systems Manager     correctif lors de la prochaine fenêtre de changement
Vendredi : vue unique           Security Hub        activer, ajouter GuardDuty et Inspector

### Activer la détection

Depuis la CLI, l'équipe active GuardDuty dans la Région principale :

```bash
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

:::predict Avant de vérifier : quel service repère automatiquement les bibliothèques obsolètes avec des CVE sur EC2 et les images ECR, et lequel découvre des données d’identité sensibles exposées dans des buckets S3 ?
Amazon Inspector analyse les vulnérabilités logicielles sur EC2, ECR et Lambda. Amazon Macie découvre des données sensibles dans Amazon S3 et aide à examiner la posture d’accès des buckets.
:::
:::warning Confusions fréquentes entre services de sécurité
- Shield atténue les attaques DDoS ; WAF filtre les requêtes HTTP/HTTPS et applique les règles de débit.
- GuardDuty détecte les menaces actives dans les signaux et journaux ; Inspector analyse les vulnérabilités logicielles et l’exposition réseau.
- Shield Standard est automatique et gratuit ; Shield Advanced est l’offre payante avec des capacités supplémentaires.
:::
:::exam-lens CLF-C02 Domaine 2 (clf-2.4), repères d’examen
DDoS : Shield. SQLi, XSS et limitation de débit : WAF. Menace active dans les journaux : GuardDuty. CVE EC2/ECR/Lambda : Inspector. Données sensibles S3 : Macie. Investigation : Detective. Agrégation : Security Hub. Trusted Advisor formule des recommandations ; Marketplace propose des produits tiers.
:::
