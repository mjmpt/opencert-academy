---
id: saa-l-1.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: fr
title: "Conception VPC sécurisée : sous-réseaux, security groups, network ACL, NAT et endpoints"
summary: "Concevez un VPC à trois niveaux et vérifiez les chemins de communication approuvés séparément des chemins réseau qui doivent rester bloqués."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/route-table-options.html
    title: "Example VPC routing options"
    checked: 2026-12-23
    expect: ["internet gateway", "private subnet"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
    title: "Control AWS resource traffic using security groups"
    checked: 2026-12-23
    expect: ["stateful", "security group"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
    title: "Control subnet traffic with network ACLs"
    checked: 2026-12-23
    expect: ["stateless", "lowest numbered"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html
    title: "Regional NAT gateways for automatic multi-AZ expansion"
    checked: 2026-12-23
    expect: ["regional nat gateway", "availability zone"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/gateway-endpoints.html
    title: "Gateway endpoints"
    checked: 2026-12-23
    expect: ["gateway endpoint", "dynamodb"]
  - url: https://docs.aws.amazon.com/vpc/latest/reachability/what-is-reachability-analyzer.html
    title: "What is Reachability Analyzer?"
    checked: 2026-12-23
    expect: ["reachability analyzer", "configuration analysis tool"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-network-insights-analyses.html
    title: "AWS CLI reference: describe-network-insights-analyses"
    checked: 2026-12-23
    expect: ["networkpathfound", "eni_sg_rules_mismatch"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Une application de reporting migre vers des sous-réseaux privés
Un détaillant remplace un serveur unique par un Application Load Balancer public, des cibles applicatives privées et un niveau PostgreSQL isolé. Le ticket de changement autorise les clients à atteindre uniquement l'équilibreur de charge. Les cibles applicatives doivent joindre la base de données et S3. Un opérateur doit prouver que le flux approuvé fonctionne et que l'accès direct aux ressources privées d'application et de base de données reste restreint.
:::

## Définissez les chemins réseau attendus avant d'écrire les règles

Créez des sous-réseaux distincts pour l'équilibreur de charge, l'application et la base de données dans les AZ nécessaires à l'objectif de disponibilité. Un sous-réseau public possède une route vers un internet gateway pour le trafic internet. L'accès internet dépend aussi de l'adressage et des règles réseau. Placez-y uniquement les ressources exigeant ce chemin public. Les cibles applicatives peuvent utiliser des adresses IP privées derrière l'ALB. Un sous-réseau de base de données peut utiliser une table de routage isolée lorsqu'il nécessite une connectivité interne au VPC sans chemin internet général.

| Source | Destination | Ce que la conception autorise |
|---|---|---|
| Clients | Listener public de l'ALB | Le point d'entrée HTTPS de l'application |
| ALB | Cibles applicatives | Le trafic attendu de l'application et des contrôles de santé |
| Cibles applicatives | Endpoint PostgreSQL | Le listener de base de données depuis le niveau applicatif approuvé |
| Cibles applicatives | S3 | Les opérations d'objets requises via l'endpoint prévu et avec un rôle limité |
| Opérateur de reporting | Interface d'administration | Une méthode d'accès approuvée utilisant des permissions courtes et auditées |

Utilisez les security groups pour décrire le trafic attendu entre les niveaux. Un security group de base de données peut autoriser le listener PostgreSQL requis depuis le security group attribué à l'application. Cela évite de mettre à jour la règle de base de données à chaque changement d'instance dans les sous-réseaux privés. Vérifiez le protocole et le port du service dans le ticket avant d'ajouter la règle. Examinez aussi les règles sortantes côté source. Lorsque le trafic est autorisé, le suivi de connexion du security group autorise le trafic de réponse correspondant. Pour une network ACL de sous-réseau, le trafic de retour exige toujours des règles dans la direction appropriée car l'ACL est sans état.

## Gardez les rôles de sous-réseau et de ressource distincts

Une network ACL évalue des règles ordonnées à la limite du sous-réseau. Utilisez des numéros de règle plus petits pour les cas à évaluer en premier et vérifiez la première règle correspondante dans les deux directions. La réponse à une connexion client utilise des ports différents du port d'écoute du service. Si vous utilisez des ACL personnalisées, tenez compte du chemin de réponse attendu par les clients. Un security group combine les règles d'autorisation applicables à la ressource et suit le trafic correspondant. La conception peut combiner les deux, avec une politique de sous-réseau cohérente et des permissions de ressource précises entre groupes.

Supposons que l'application puisse ouvrir une connexion base de données depuis une AZ mais pas depuis une autre. Comparez les security groups sources, les ACL de sous-réseau et les associations de routage dans les deux AZ. Vérifiez qui possède l'endpoint de base de données et quel sous-réseau héberge le nœud d'écriture actuel. Si le refus provient d'une liste blanche documentée de la base de données, mettez uniquement à jour le groupe applicatif ou la politique de sous-réseau prévus. Élargir toutes les règles entrantes peut faire fonctionner la requête tout en exposant des services sans rapport. Conservez une trace claire du chemin précis ayant nécessité une correction.

## Choisissez un chemin de service privé ou une sortie contrôlée

Un gateway endpoint peut acheminer le trafic depuis un VPC vers des services pris en charge tels que S3 et DynamoDB sans nécessiter de NAT gateway pour ce trafic. Associez-le aux tables de routage de sous-réseau pertinentes et confirmez que le processus utilise la Région et l'endpoint de service applicables. La charge de travail a toujours besoin de permissions IAM et de ressource. Utilisez un interface endpoint lorsqu'il s'agit de la méthode d'accès privée prise en charge pour un autre service. Confirmez les interfaces réseau de l'endpoint, le comportement DNS, les appelants autorisés et toute politique d'endpoint applicable. Un réseau connecté ne prouve pas le droit de lire un objet.

Pour les connexions IPv4 sortantes vers internet, évaluez une conception NAT gateway zonale ou un Regional NAT gateway éligible. Veillez à ce que les AZ survivantes conservent un chemin de sortie approuvé en cas de panne. Une instance privée peut alors initier du trafic vers un service externe approuvé sans nécessiter d'adresse publique entrante. Pour une charge de travail nécessitant uniquement un accès IPv6 sortant, examinez le routage egress-only internet gateway pour son sous-réseau IPv6 et ses règles réseau. Une base de données sans dépendance internet peut rester isolée. Donnez à chaque niveau applicatif la sortie précise dont il a besoin et vérifiez les services dépendants plutôt que d'ajouter automatiquement une route par défaut large.

## Inspectez un résultat Reachability Analyzer approuvé

L'[exemple Reachability Analyzer d'AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-network-insights-analyses.html#examples) distingue une analyse terminée avec succès d'un chemin joignable. Son résultat d'exemple utilise `ENI_SG_RULES_MISMATCH` lorsque les règles du security group sélectionné n'autorisent pas le port spécifié. L'adaptation suivante en lecture seule interroge une analyse pour un chemin sandbox, tel qu'une interface applicative de test vers une interface de base de données de formation. Remplacez l'ID d'analyse illustratif. Utilisez la Région dans laquelle l'analyse a été exécutée.

```bash
aws ec2 describe-network-insights-analyses --region eu-west-1 \
  --network-insights-analysis-ids nia-02207aa13eb480c7a \
  --query 'NetworkInsightsAnalyses[0].{Status:Status,PathFound:NetworkPathFound,Explanations:Explanations[].ExplanationCode}' \
  --output json
```

Cette projection illustrative montre que l'analyse est terminée et que son chemin modélisé est bloqué. Elle n'indique pas l'état du listener de base de données ni le résultat d'une requête SQL authentifiée.

```json
{"Status":"succeeded","PathFound":false,"Explanations":["ENI_SG_RULES_MISMATCH"]}
```

Poursuivez en inspectant le security group concerné et comparez-le au ticket. Reachability Analyzer modélise le chemin configuré. Effectuez une vérification applicative distincte depuis la cible de test approuvée après le changement de politique. Une connexion réussie exige à la fois un chemin réseau et un service fonctionnel et autorisé. Consignez la source et la destination analysées, le protocole choisi et le résultat d'une connexion applicative normale. Utilisez un second test négatif approuvé pour confirmer que le sous-réseau public ne peut pas ouvrir de session directe vers la base de données. Testez les deux tout en préservant la limite d'échec attendue.

:::exam-lens Distinguez routage, filtrage du trafic et accès applicatif
Les tables de routage choisissent un saut suivant. Les security groups et network ACL contrôlent le trafic dans des périmètres distincts et traitent le trafic de retour différemment. Les chemins d'endpoint et les politiques IAM répondent à des décisions séparées concernant l'accès à un service et les actions qu'un principal peut effectuer une fois atteint.
:::

## Testez le chemin de retour pendant la répétition

Consignez une source, une destination, un protocole et un port de destination pour chaque test positif. Incluez le chemin de réponse client dans la revue des contrôles de sous-réseau sans état. Un flux aller sain avec une réponse abandonnée ressemble à un service injoignable côté client. Un endpoint privé et une application active peuvent coexister alors qu'un contrôle de sous-réseau empêche encore la requête attendue d'aboutir.

Testez la connexion depuis l'instance applicative choisie après l'analyse de configuration. Vérifiez que la négociation TLS réussit avec le nom d'hôte de service prévu et que l'application reçoit la réponse attendue pour une requête de formation autorisée. Si l'application rencontre une erreur d'autorisation, vérifiez l'identité et les politiques d'endpoint. Si elle subit un délai d'attente expiré, examinez la résolution DNS et le chemin réseau consigné pour cette source. Conservez un test de la route bloquée entre la périphérie et la base de données dans le journal de changement.

Pour le déploiement, modifiez un niveau à la fois et conservez les règles précédentes revues disponibles. Vérifiez les requêtes et l'état de santé des cibles de l'équilibreur après chaque changement. Une configuration fonctionnant dans une AZ peut encore échouer lorsqu'une requête est traitée dans une autre AZ avec une association de sous-réseau différente.
