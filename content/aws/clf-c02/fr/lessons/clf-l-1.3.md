---
id: clf-l-1.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.3]
lang: fr
title: "Planifier une migration : l'AWS CAF et les stratégies de migration"
summary: "Les bénéfices de la migration vers AWS, les six perspectives de l'AWS CAF, les sept stratégies de migration courantes, et les services qui déplacent les serveurs, les bases de données et les grands volumes de données."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/overview-aws-cloud-adoption-framework/welcome.html
    title: "An Overview of the AWS Cloud Adoption Framework (AWS whitepaper)"
    checked: 2026-11-24
    expect: ["AWS Cloud Adoption Framework (AWS CAF)"]
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/large-migration-guide/migration-strategies.html
    title: "Migration strategies (AWS Prescriptive Guidance)"
    checked: 2026-11-24
    expect: ["Rehost", "Replatform", "Refactor", "Retire", "Retain", "Relocate", "Repurchase"]
  - url: https://docs.aws.amazon.com/mgn/latest/ug/what-is-application-migration-service.html
    title: "What is AWS Transform MGN? (AWS documentation)"
    checked: 2026-12-24
    expect: ["continuous block-level replication"]
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/transitioning-from-vmware-to-the-aws-cloud/introduction.html
    title: "Transitioning from VMware to the AWS Cloud (AWS Prescriptive Guidance)"
    checked: 2026-12-24
    expect: ["no longer resold by AWS", "available through Broadcom"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Plan de sortie du centre de données en 18 mois
Un groupe hospitalier doit libérer un centre de données vieillissant de 220 serveurs avant l’expiration du bail dans 18 mois. Son parc comprend 60 VM VMware, 92 applications Java Linux internes, 24 serveurs PostgreSQL autogérés, d’anciens progiciels de messagerie et RH, 6 systèmes de laboratoire reliés au matériel des cliniques et 18 serveurs oubliés sans connexion depuis deux ans. Une sortie fluide exige l’alignement organisationnel de l’AWS Cloud Adoption Framework (AWS CAF), une stratégie parmi les 7 R pour chaque application et les services de migration AWS adaptés.
:::

## Ce qu'il faut savoir

### Pourquoi migrer

L'examen vous demande de comprendre les bénéfices du passage à AWS, et pas seulement la mécanique. AWS cite des bénéfices de l'adoption du cloud comme la réduction du risque métier, une meilleure performance environnementale, sociale et de gouvernance (ESG), une hausse du chiffre d'affaires et une meilleure efficacité opérationnelle. Dans le cas de l'hôpital, la fin du contrat du centre de données est le déclencheur, mais le cas d'affaires repose sur une livraison plus rapide des nouveaux services aux patients, moins de pannes et moins de temps du personnel consacré au matériel.

### Le cadre d'adoption du cloud AWS (AWS CAF)

L'**AWS CAF** organise les recommandations AWS pour une transformation vers le cloud en **six perspectives**. Chaque perspective regroupe des capacités et a ses propres parties prenantes. Une migration qui ne planifie que le volet technique bute en général sur le budget, les compétences ou la gouvernance.

| Perspective | Parties prenantes | Préoccupation type |
|---|---|---|
| **Métier** | DG, DAF, responsables métier | Dépenses cloud liées aux résultats métier |
| **Personnes** | RH, responsables d'équipe, personnel | Formation, nouveaux rôles, culture et conduite du changement |
| **Gouvernance** | DSI, chefs de programme, responsables des risques | Portefeuille, budget, suivi des bénéfices, risques et conformité |
| **Plateforme** | Architectes, ingénieurs | Zone d'atterrissage, réseau, environnements, modèles |
| **Sécurité** | RSSI, équipe sécurité | Identité, détection, protection des données, réponse aux incidents |
| **Exploitation** | Équipes d'exploitation et de support | Supervision, gestion des incidents, correctifs, capacité |

Les perspectives Métier, Personnes et Gouvernance sont les capacités métier. Les perspectives Plateforme, Sécurité et Exploitation sont les capacités techniques. Le CAF décrit aussi des domaines de transformation (technologie, processus, organisation et produit) et une série de phases : envisager, aligner, lancer et étendre.

### Les sept stratégies de migration

Les recommandations prescriptives d'AWS listent sept stratégies de migration courantes, souvent appelées les 7 R. Vous en choisissez une par application, après avoir examiné sa valeur, son coût et son risque.

| Stratégie | Ce qui se passe | Effort habituel |
|---|---|---|
| **Rehost** (lift and shift) | Déplacer le serveur tel quel vers Amazon EC2 | Faible ; le chemin le plus rapide |
| **Relocate** | Déplacer un environnement VMware complet vers VMware Cloud on AWS, sans modifier les VM | Faible |
| **Replatform** (lift and reshape) | Apporter de petites modifications pour utiliser un service managé, par exemple une base de données sur Amazon RDS | Moyen |
| **Refactor** (re-architect) | Repenser l'application pour utiliser des fonctions natives du cloud, comme le sans serveur ou les conteneurs | Élevé ; le plus grand bénéfice à long terme |
| **Repurchase** (drop and shop) | Remplacer l'application par un produit SaaS | Moyen ; la licence et les données sont déplacées |
| **Retain** (revisit) | La garder en l'état pour l'instant, souvent à cause d'une dépendance ou d'un investissement récent | Aucun pour l'instant |
| **Retire** | L'éteindre parce que plus personne n'en a besoin | Le plus faible ; économie immédiate |

### Services qui déplacent les charges de travail et les données

- **AWS Transform MGN** (anciennement AWS Application Migration Service) réalise une réplication continue au niveau des blocs des serveurs source vers AWS. Vous lancez des instances de test, les vérifiez, puis basculez. C'est le service principal pour le rehost. Les anciens supports de révision utilisent l'ancien nom.
- **AWS Database Migration Service (AWS DMS)** déplace des bases de données avec une indisponibilité minimale, entre des moteurs identiques ou différents. La source reste en ligne pendant le déplacement.
- **AWS DataSync** copie les données de fichiers sur le réseau, depuis un stockage sur site vers des services de stockage AWS comme Amazon S3 et Amazon EFS.

## Comment cela fonctionne en pratique

Le responsable de la migration lance un exercice de découverte et classe les 220 serveurs dans une feuille de portefeuille.

```text
Portefeuille d'applications (220 serveurs)

Catégorie    Nombre  Exemples                          Outil
Retire         18   Anciens serveurs de reporting, sans connexions   aucun, archiver les données d'abord
Retain          6   Système de test lié à des appareils locaux       reste, réexaminer en année 2
Relocate       60   Cluster VMware (petites VM)                      VMware Cloud on AWS
Rehost         92   Applications Java internes sous Linux            AWS Transform MGN
Replatform     24   Serveurs PostgreSQL auto-gérés                   Amazon RDS, AWS DMS
Repurchase     12   Anciens logiciels de messagerie et de RH         produits SaaS
Refactor        8   API de prise de rendez-vous                      refonte serverless, phase 2

Plan par vagues
  Vague 1 : retirer (libère des licences et de l'espace en baie)
  Vague 2 : rehéberger et déplacer (respecte la date limite du contrat)
  Vague 3 : replateformer et racheter
  Vague 4 : refactoriser après la sortie du datacenter
```

### Bascule d'un serveur réhébergé

Pour chaque serveur Java, l'équipe installe l'agent de réplication. AWS Transform MGN copie en continu les disques vers une zone de transit dans le compte cible. L'équipe lance une instance de test, vérifie l'application, et planifie la bascule dans une fenêtre de changement. Au moment de la bascule, la réplication rattrape son retard, l'équipe lance l'instance finale, met à jour le DNS et garde le serveur source éteint mais intact pendant une période de retour arrière.

### Couvrir le volet humain

Dans la perspective Personnes, les RH et les responsables d'équipe planifient la formation du personnel d'exploitation avant la vague 2. La perspective Gouvernance fixe un budget par vague et un bénéfice à suivre, par exemple les heures gagnées sur les correctifs. La perspective Sécurité définit la structure des comptes et la journalisation avant le premier déplacement de serveur. C'est ce que voulait dire le DSI par « pas seulement des serveurs ».

## Pièges courants

- **Réhéberger tout par défaut.** Le rehost est rapide, mais certaines applications gagnent davantage à être retirées ou remplacées.
- **Confondre relocate et rehost.** Relocate déplace un parc VMware complet vers VMware Cloud on AWS sans toucher aux VM. Rehost déplace des serveurs individuels vers EC2.
- **Ne planifier que les perspectives techniques.** Une formation oubliée et un budget sans responsable bloquent les migrations aussi souvent que les problèmes techniques.
- **Mélanger les services de migration.** La réplication de serveurs relève d'AWS Transform MGN. Les bases de données relèvent d'AWS DMS. Les données de fichiers transférées sur le réseau relèvent d'AWS DataSync.
- **Oublier retain.** Garder une application sur site pour l'instant est une décision valable, à condition de la documenter.

## Points clés de l'examen

- Nommer les six perspectives de l'AWS CAF et distinguer les perspectives métier des perspectives techniques.
- Associer une courte description à l'une des sept stratégies de migration.
- Reconnaître les bénéfices de l'adoption du cloud cités par AWS, comme un risque métier plus faible et une meilleure efficacité opérationnelle.
- Choisir le bon service pour déplacer des serveurs, des bases de données ou des données de fichiers.
- Savoir que la perspective Personnes couvre la formation, les rôles et la conduite du changement.

## Résumé

- L'AWS CAF regroupe les recommandations d'adoption en six perspectives : métier, personnes, gouvernance, plateforme, sécurité et exploitation.
- Les sept stratégies sont rehost, relocate, replatform, refactor, repurchase, retain et retire.
- Chaque application reçoit sa propre stratégie, après examen de sa valeur, de l'effort et du risque.
- AWS Transform MGN réhéberge les serveurs par réplication continue au niveau des blocs ; AWS DMS déplace les bases de données avec peu d'indisponibilité.
- Un plan de migration couvre les personnes, le budget et la gouvernance, en plus des serveurs.

## Préparer une bascule réversible avec des preuves

Inventoriez dépendances, propriétaire, classification des données, interruption autorisée et seuil de retour arrière. Déplacer un environnement VMware tel quel vers VMware Cloud on AWS est Relocate; déplacer une VM vers EC2 est Rehost. Déplacer une base auto-gérée vers RDS sans changer le moteur ni le code peut relever de Replatform selon le changement réel. Répétez la migration, comparez les données, mesurez le délai de bascule et la santé applicative. En cas d’échec, gardez la source comme système de référence.
:::predict Avant de vérifier: déplacer un cluster VMware sans changer les invités vers VMware Cloud on AWS, puis une base MySQL auto-gérée vers RDS, correspond à quelles stratégies?
Le premier est **Relocate**. Le second est généralement **Replatform** si le passage au service RDS géré constitue le changement.
:::
:::warning Pièges de migration
- Ne confondez pas Rehost vers EC2 et Relocate d’un environnement virtualisé.
- Validez données et reprise avant le changement DNS.
:::
:::exam-lens CLF-C02 objective clf-1.3
Associez AWS CAF, les 7R et les services de migration aux preuves de bascule.
:::
