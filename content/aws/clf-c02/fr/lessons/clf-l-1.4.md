---
id: clf-l-1.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.4]
lang: fr
title: "Économie du cloud : coût fixe ou variable, licences et dimensionnement juste"
summary: "Ce qui change dans le budget après le passage à AWS, les coûts qui disparaissent, l'effet des choix de licence sur la facture, et pourquoi le dimensionnement juste, l'automatisation et les services managés font économiser de l'argent."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/how-aws-pricing-works/key-principles.html
    title: "Key principles (How AWS Pricing Works whitepaper)"
    checked: 2026-11-24
    expect: ["three fundamental drivers of cost with aws: compute, storage, and outbound data transfer"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/six-advantages-of-cloud-computing.html
    title: "Six advantages of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["Trade fixed expense for variable expense"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-purchasing-options.html
    title: "Amazon EC2 billing and purchasing options (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Dedicated Hosts"]
  - url: https://docs.aws.amazon.com/pricing-calculator/latest/userguide/what-is-pricing-calculator.html
    title: "What is AWS Pricing Calculator? (AWS Pricing Calculator User Guide)"
    checked: 2026-12-24
    expect: ["cost estimates"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/dedicated-hosts-overview.html
    title: "Amazon EC2 Dedicated Hosts and license eligibility (AWS documentation)"
    checked: 2026-12-24
    expect: ["per-socket, per-core, or per-VM", "subject to your license terms"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Défi de TCO sur cinq ans présenté par la directrice financière
Un fabricant compare son budget matériel sur site sur cinq ans à une estimation AWS Pricing Calculator. La directrice financière soupçonne que l’estimation cloud oublie des coûts et demande si les licences de base de données par cœur existantes peuvent être transférées sur AWS. Une réponse financière honnête compare le coût total de possession (TCO), explique les trois facteurs fondamentaux du coût AWS, distingue BYOL de License Included et applique le right-sizing et l’automatisation.
:::

## Ce qu'il faut savoir

### Coût fixe et coût variable

- **Coût fixe (sur site)** : vous achetez le matériel d'avance et le payez, que vous l'utilisiez ou non. Vous dimensionnez pour le pic attendu, plus une marge, si bien qu'une partie de la capacité reste inactive la plupart de l'année.
- **Coût variable (AWS)** : vous payez à la seconde, à l'heure, à la requête ou au Go ce que vous utilisez. Si l'usage baisse, la facture baisse.

Les coûts fixes sont souvent des **dépenses d'investissement (CapEx)** : des actifs achetés puis amortis sur plusieurs années. Les coûts du cloud sont généralement des **dépenses d'exploitation (OpEx)** : payées à l'usage, sur le budget de fonctionnement. Ce changement modifie la manière dont la finance planifie, car la facture suit désormais l'activité de l'entreprise.

### Ce qui fait varier la facture AWS

Le livre blanc How AWS Pricing Works identifie trois moteurs fondamentaux du coût : le **calcul**, le **stockage** et le **transfert de données sortant**. Le transfert de données entrant depuis Internet n'est en général pas facturé. Les données envoyées vers Internet sont facturées au Go. La plupart des autres frais sont des variantes de ces trois éléments, comme les requêtes vers une API ou le débit provisionné d'une base de données.

### Coût total de possession

Une comparaison équitable porte sur le **coût total de possession (TCO)**. Sur site, beaucoup de coûts n'apparaissent jamais dans le devis des serveurs :

| Poste de coût | Sur site | Sur AWS |
|---|---|---|
| Matériel serveur et stockage | Acheté d'avance, renouvelé tous les quelques ans | Inclus dans le prix à l'heure ou au Go |
| Espace en centre de données, électricité, refroidissement | Loyer et factures d'énergie | Inclus |
| Sécurité physique | Gardiennage, badges, caméras | Inclus (responsabilité d'AWS) |
| Contrats de maintenance du matériel | Annuels | Inutiles |
| Temps du personnel pour le montage en baie, le câblage, les remplacements de disques | Réel mais souvent caché | Passe à des tâches à plus forte valeur |
| Licences logicielles | Achetées séparément | Apportées par vous ou incluses |
| Correctifs du système d'exploitation, travail sur les applications | Votre personnel | Toujours à vous sur EC2 ; moins avec les services managés |

Le temps du personnel est le poste le plus souvent oublié. Si deux ingénieurs passent la moitié de leur semaine sur le matériel, cela représente un salaire à temps plein que l'estimation AWS ne montre pas comme une économie, sauf si quelqu'un le note.

### Stratégies de licence

- **Apporter votre propre licence (BYOL)** : vous utilisez sur AWS des licences que vous possédez déjà, si les conditions de la licence le permettent. Certaines licences sont liées aux sockets ou aux cœurs physiques. Les **Dedicated Hosts** vous donnent un serveur physique réservé à votre usage, avec la visibilité des sockets et des cœurs, ce qui aide à respecter ces conditions.
- **Licence incluse** : le prix à l'heure comprend déjà la licence, par exemple Windows Server sur Amazon EC2 ou certains moteurs de base de données sur Amazon RDS. Vous n'avez plus à suivre le nombre de licences, et vous ne payez que pendant que la ressource tourne.

Laquelle est la moins chère dépend des licences que vous possédez déjà et de leurs conditions. L'examen attend que vous sachiez que les deux options existent et pourquoi les Dedicated Hosts comptent pour le BYOL.

### Dimensionnement juste

Le **dimensionnement juste** consiste à faire correspondre la taille et le type des ressources à la charge de travail réelle. Un serveur qui utilise 8 pour cent de son processeur en moyenne sur une grande instance gaspille la plus grande partie de ce que vous payez. Dans le cloud, vous pouvez changer le type d'instance avec un arrêt et un démarrage, si bien que le dimensionnement juste est une tâche courante et non un projet matériel. AWS Compute Optimizer et les recommandations d'AWS Cost Explorer signalent les instances plus grandes que leur charge ne le justifie.

### Automatisation et services managés

- **L'automatisation** fait économiser de l'argent en éteignant les ressources que personne n'utilise. Des environnements de développement arrêtés à 19 heures et redémarrés à 7 heures tournent environ la moitié des heures de la semaine.
- **L'infrastructure as code** avec AWS CloudFormation permet de supprimer un environnement de test complet après un projet, puis de le reconstruire plus tard, sans le payer entre-temps.
- **Les services managés**, comme Amazon RDS, Amazon ECS sur AWS Fargate ou AWS Lambda, retirent de votre équipe les correctifs, les sauvegardes et la gestion des serveurs. Le prix à l'heure peut être plus élevé qu'une instance EC2 nue, mais le coût total est souvent plus bas une fois le temps du personnel compté.

## Comment cela fonctionne en pratique

Le responsable informatique refait la comparaison pour que les deux côtés comptent les mêmes choses.

```text
Five-year comparison (planning units, not list prices)

On premises
  Hardware refresh (year 1)          400
  Storage array (year 1)             150
  Power, cooling, space (5 years)    250
  Maintenance contracts (5 years)    100
  Staff time on hardware (5 years)   300
  Total                             1200

AWS (after right-sizing)
  Compute, steady workloads          380
  Compute, dev/test (stopped nights)  90
  Storage                            140
  Outbound data transfer              60
  Managed database (patching moved)  180
  Total                              850

Not in either total: application support staff (same on both sides)
```

### Étapes qui gardent le chiffre AWS honnête

1. **Mesurer avant de dimensionner.** L'équipe recueille quatre semaines de données de processeur et de mémoire sur les serveurs actuels. La plupart tournent sous 20 pour cent, si bien que l'estimation AWS utilise des types d'instance plus petits qu'une copie à l'identique.
2. **Séparer l'usage constant de l'usage variable.** Les serveurs ERP tournent chaque heure et sont de bons candidats à un Savings Plan plus tard. Les serveurs de test reçoivent un calendrier d'arrêt.
3. **Décider de la licence produit par produit.** Les licences de base de données sont facturées par cœur. L'équipe compare donc le BYOL sur Dedicated Hosts avec Amazon RDS en licence incluse. Les licences de système d'exploitation passent en licence incluse.
4. **Compter les données sortantes.** L'entreprise envoie chaque jour des plans aux fournisseurs. L'estimation intègre donc le transfert de données sortant, que le premier brouillon avait oublié.
5. **Revoir chaque mois.** Après la migration, Cost Explorer et Compute Optimizer sont contrôlés chaque mois, et chaque ressource inactive a un responsable qui doit l'expliquer ou la supprimer.

## Pièges courants

- **Comparer le devis d'un serveur avec une estimation AWS.** Comparez le coût total de possession : l'espace, l'électricité, la maintenance et le temps du personnel doivent figurer côté sur site.
- **Copier les tailles de serveurs à l'identique.** Les serveurs sur site sont dimensionnés pour le pic et la croissance ; mesurez l'usage réel et dimensionnez juste.
- **Oublier le transfert de données sortant.** L'entrant est en général gratuit ; le sortant vers Internet est un facteur de coût.
- **Supposer que le BYOL est toujours moins cher.** Certaines licences exigent des Dedicated Hosts ou ont des conditions cloud ; la licence incluse peut être plus simple et moins chère.
- **Laisser tourner les environnements hors production toute la nuit.** Planifier et supprimer les environnements inutilisés est l'une des économies les plus faciles à réaliser.

## Points clés de l'examen

- Expliquer la différence entre coût fixe et coût variable, et le passage de CapEx à OpEx.
- Identifier les coûts qui disparaissent ou se déplacent après une migration, y compris les coûts du centre de données et du personnel matériel.
- Connaître les trois principaux moteurs de coût : le calcul, le stockage et le transfert de données sortant.
- Reconnaître le BYOL, la licence incluse et le rôle des Dedicated Hosts pour les licences par socket ou par cœur.
- Décrire comment le dimensionnement juste, l'automatisation et les services managés réduisent les coûts.

## Résumé

- Sur site, le coût est surtout fixe et payé d'avance ; AWS fonctionne avec un coût variable, payé à l'usage.
- Le calcul, le stockage et le transfert de données sortant déterminent la plus grande part d'une facture AWS.
- Une comparaison équitable compte le coût total de possession, y compris le temps du personnel.
- Le BYOL et la licence incluse sont deux options ; les Dedicated Hosts prennent en charge les licences par socket.
- Le dimensionnement juste, les calendriers, l'infrastructure as code et les services managés gardent la facture alignée sur l'usage réel.

## Construire une estimation à partir d’hypothèses explicites

Comparez cinq années avec le même périmètre: calcul, stockage, sauvegarde, transfert, support, licences, personnel et sortie du centre de données. Séparez usage moyen, pointe, inactivité et croissance. Pricing Calculator produit une estimation, pas une facture garantie.

N’engagez qu’une base d’usage stable mesurée. Suivez utilisation, couverture et coûts résiduels. Une licence liée aux sockets/cœurs peut nécessiter un Dedicated Host; vérifiez le contrat et ne supposez pas qu’un Dedicated Instance offre la même visibilité physique.
:::predict Avant de vérifier: une licence base de données impose un lien aux sockets et cœurs physiques. Quelle option EC2 examiner pour BYOL?
Les **Dedicated Hosts**, sous réserve du contrat et des conditions AWS.
:::
:::warning Pièges économiques
- AWS ne garantit pas une réduction automatique des coûts.
- Un engagement de calcul n’est pas un plafond de facture.
:::
:::exam-lens CLF-C02 objective clf-1.4
Comparez TCO, licences, usage stable et coûts hors calcul avant un engagement.
:::
