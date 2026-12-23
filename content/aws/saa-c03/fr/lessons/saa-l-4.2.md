---
id: saa-l-4.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.2]
lang: fr
title: "Calcul optimisé pour les coûts : options d'achat, Spot, Savings Plans et dimensionnement"
summary: "Choisissez une option d'achat EC2 selon la demande mesurée et distinguez un engagement tarifaire d'une garantie de capacité."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/plan-types.html
    title: "AWS Savings Plans types"
    checked: 2026-12-23
    expect: ["compute savings plans", "ec2 instance savings plans", "fargate"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/ce-sp-usingPR.html
    title: "Using the Savings Plans utilization report"
    checked: 2026-12-23
    expect: ["utilization", "commitment"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ce/get-savings-plans-utilization.html
    title: "AWS CLI reference: get-savings-plans-utilization"
    checked: 2026-12-23
    expect: ["--time-period", "usedcommitment"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/spot-instance-termination-notices.html
    title: "Spot Instance interruption notices"
    checked: 2026-12-23
    expect: ["two minutes", "hibernation"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-reserved-instances.html
    title: "Reserved Instances for Amazon EC2 overview"
    checked: 2026-12-23
    expect: ["billing discount", "reserved instances"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-capacity-reservations.html
    title: "Amazon EC2 On-Demand Capacity Reservations"
    checked: 2026-12-23
    expect: ["availability zone", "capacity reservation"]
  - url: https://docs.aws.amazon.com/compute-optimizer/latest/ug/what-is-compute-optimizer.html
    title: "What is AWS Compute Optimizer?"
    checked: 2026-12-23
    expect: ["recommendations", "utilization metrics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Trois charges de calcul apparaissent sur la même facture
Un éditeur fait tourner un parc Web EC2 toute la semaine, ajoute des travailleurs pendant le lancement de livres et exécute des rendus qui peuvent reprendre depuis un point de contrôle. Son parc de préproduction tourne aussi la nuit alors que personne ne l'utilise. L'équipe finance demande quels coûts peuvent faire l'objet d'un engagement et lesquels peuvent diminuer avec la demande. Le ticket d'exploitation exige la preuve que le trafic de lancement et l'échéance du rendu restent respectés après tout changement.
:::

## Mesurer la demande de référence avant de changer le mode d'achat

Pour chaque charge, répertoriez l'utilisation par heure et par mois. Séparez le calcul admissible et stable de l'utilisation variable. Examinez les recommandations d'AWS Compute Optimizer et les données CloudWatch pour repérer les ressources surdimensionnées. Vérifiez toujours les métriques et la période d'observation. Une instance dont la moyenne mensuelle est basse peut être correctement dimensionnée si elle sert une pointe récurrente qui ne dure qu'une heure. Pour mesurer la pointe, collectez la latence, le débit et la pression sur les ressources avec le vrai mélange de requêtes. Dimensionnez d'abord la charge pour que l'engagement proposé couvre les ressources que l'équipe prévoit de conserver.

Si le parc de préproduction ne sert que pendant les heures de travail planifiées, examinez les heures de démarrage et d'arrêt automatiques et nommez la personne responsable des exceptions. Arrêter une instance EC2 peut suspendre le coût de calcul de cette instance, mais d'autres ressources, comme les volumes EBS, restent facturées. La préproduction peut encore avoir besoin d'un traitement ou d'un test nocturne. Vérifiez que le calendrier laisse passer ces charges, documentez le fuseau horaire et confirmez que le test critique peut finir à temps. Examinez séparément le stockage orphelin et les autres ressources.

| Demande ou contrainte | Option | Vérification |
|---|---|---|
| Calcul incertain ou de courte durée | On-Demand | Utilisation horaire réelle et éventuelle apparition d'une base récurrente |
| Dépense prévisible malgré les changements de famille d'instances ou de région | Compute Savings Plans | Dépenses admissibles et utilisation vis-à-vis de l'engagement horaire |
| Utilisation stable d'une famille EC2 dans une région | EC2 Instance Savings Plans | Portée des instances correspondantes et effet d'une migration prévue sur la base |
| Configurations correspondantes avec un engagement EC2 existant | Reserved Instance EC2 adaptée | Attributs de facturation et portée régionale ou zonale |
| Travailleurs tolérant les interruptions | Instances EC2 Spot | Reprise depuis les points de contrôle et diversité de capacité |
| Capacité garantie pour des attributs EC2 donnés dans une AZ | On-Demand Capacity Reservation correspondante | Capacité disponible, placement et exigences de reprise |

## Distinguer la remise de la réservation de capacité

Compute Savings Plans couvrent une utilisation EC2, Fargate et Lambda admissible dans le cadre d'un engagement de dépense horaire pendant la durée choisie. EC2 Instance Savings Plans sont limités à une famille d'instances et une région sélectionnées. Un plan applique des tarifs réduits lorsque ses conditions correspondent à l'utilisation. Si l'utilisation admissible baisse, la partie inutilisée de l'engagement reste un coût. Commencez le modèle avec la base que l'éditeur prévoit de conserver pendant les heures de faible demande, puis comparez ce qui serait facturé au tarif On-Demand pendant un lancement. Incluez dans la prévision un éventuel changement de famille ou de région.

Les Savings Plans appliquent des tarifs à l'utilisation admissible. Réservez séparément de la capacité réelle dans une AZ si l'éditeur doit pouvoir lancer une configuration EC2 précise pendant une reprise. Une On-Demand Capacity Reservation est un mécanisme de capacité défini par des attributs d'instance. Une EC2 Zonal Reserved Instance peut inclure une réservation de capacité pour sa portée correspondante. Une Regional Reserved Instance apporte un avantage de facturation sans réserver de capacité dans une AZ spécifique. Avant d'utiliser un mécanisme pour satisfaire l'objectif d'un autre, confirmez les engagements actuels du compte, les exigences de disponibilité et les règles de correspondance des instances.

Dans un calcul d'entraînement, supposons que l'équipe envisage un engagement horaire de 10 unités monétaires et en utilise 9,8 au tarif Savings Plans pendant une heure. L'utilisation atteint 98 %. Ce chiffre n'indique pas la proportion de l'utilisation admissible totale qui a obtenu une remise. La couverture répond à cette autre question. Une forte utilisation de l'engagement peut coexister avec beaucoup d'utilisation admissible facturée au tarif On-Demand. Suivez les deux rapports et conservez les hypothèses par charge avec l'estimation. L'équipe peut choisir une base d'engagement plus faible et accepter volontairement que les pointes ne soient pas couvertes.

## Consulter l'utilisation sur une période de rapport réelle

Le [guide d'utilisation des Savings Plans](https://docs.aws.amazon.com/savingsplans/latest/userguide/ce-sp-usingPR.html) explique le calcul du pourcentage. La [référence AWS CLI sur l'utilisation](https://docs.aws.amazon.com/cli/latest/reference/ce/get-savings-plans-utilization.html) décrit la période et les champs renvoyés. La requête en lecture seule ci-dessous projette les valeurs agrégées d'une période de rapport d'entraînement. Utilisez un compte de rapport des coûts et un profil autorisé pour Cost Explorer. Remplacez les bornes par une période terminée comprise dans l'historique accepté par l'API. La date de début est incluse et celle de fin est exclue.

```bash
aws ce get-savings-plans-utilization \
  --time-period Start=2026-12-01,End=2026-12-08 \
  --query 'Total.Utilization.{Used:UsedCommitment,Unused:UnusedCommitment,Percent:UtilizationPercentage}' \
  --output json
```

Consignez si les données du compte choisi incluent d'autres équipes et tous les services AWS concernés. Un agrégat peut sembler sain alors que la charge Web a diminué et que la consommation d'un autre service absorbe le reste. Pour cette revue, identifiez ce que l'engagement couvre effectivement et si cette consommation devrait persister. Comparez des périodes successives avec un périmètre de rapport identique. La requête de l'exercice lit les valeurs. Elle ne crée, n'achète ni ne modifie aucun engagement tarifaire.

## Répéter une interruption Spot et mesurer le coût par résultat

Utilisez Spot pour les travaux de rendu qui peuvent s'arrêter puis reprendre. Stockez les points de contrôle dans un stockage durable et vérifiez qu'une instance de remplacement peut les lire. Lorsque la planification le permet, préférez plusieurs types d'instances compatibles et groupes de capacité afin qu'une interruption dans un groupe ne bloque pas toute la file. EC2 envoie normalement un avis deux minutes avant l'arrêt ou la résiliation d'une instance Spot. Si le comportement choisi est l'hibernation, celle-ci commence immédiatement. La stratégie de points de contrôle ne doit donc pas dépendre de la réception d'un avertissement à temps.

Pour un essai d'entraînement, simulez la perte d'un travailleur à mi-parcours d'un encodage. Vérifiez que le travailleur suivant restaure le dernier point de contrôle et produit le même résultat final que le traitement exécuté sans interruption. Mesurez le travail à refaire et l'attente avant qu'un autre travailleur soit disponible. Un tarif unitaire inférieur reste un mauvais choix si des reprises répétées rendent l'échéance impossible. Conservez une capacité stable adaptée aux requêtes ou travaux qui ne tolèrent pas les interruptions.

Pour migrer vers AWS Graviton, testez l'architecture applicative et les dépendances de compilation avant d'estimer les économies. Pour migrer vers Lambda ou Fargate, comparez le temps réel ou la durée, les ressources, le nombre de requêtes et les besoins en capacité pour une charge identique. Incluez les objectifs de service et les fenêtres de changement. Une estimation de coût est utile si elle peut être comparée à une charge représentative terminée et à sa consommation correspondante.

:::exam-lens Faire correspondre l'utilisation prévisible, les interruptions et la capacité
Comparez l'utilisation stable réelle à l'engagement commercial. Utilisez Spot quand le travail peut reprendre et mesurez ce comportement. Si le scénario exige une capacité AWS dans une AZ précise, vérifiez explicitement le mécanisme de garantie de capacité approprié.
:::

## Vérifier les achats selon les dates contractuelles

Notez la date de sortie de l'application actuelle, toute migration prévue et la date à laquelle l'équipe finance compte approuver l'achat. Prévoyez l'utilisation couverte pendant le chevauchement. Recalculez l'utilisation attendue après la disparition de l'ancien environnement afin qu'une pointe temporaire de migration ne motive pas un engagement pluriannuel. Notez les besoins qui nécessitent encore une réservation de capacité même si l'engagement financier change.
