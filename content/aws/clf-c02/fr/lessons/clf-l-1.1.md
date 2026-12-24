---
id: clf-l-1.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.1]
lang: fr
title: "Pourquoi les entreprises migrent vers AWS : les six avantages du cloud computing"
summary: "Dépense variable, économies d'échelle, fin des estimations de capacité, rapidité, fin de l'entretien des centres de données et portée mondiale, ainsi que haute disponibilité, élasticité et agilité, chacun lié à une décision réelle."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/six-advantages-of-cloud-computing.html
    title: "Six advantages of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["Trade fixed expense for variable expense", "economies of scale", "Stop guessing capacity", "Go global in minutes"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-instance-lifecycle.html
    title: "Amazon EC2 instance state changes (Amazon EC2 User Guide)"
    checked: 2026-12-24
    expect: ["Billing by instance state", "Charges are incurred for the storage of any Amazon EBS volumes"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-regions-availability-zones.html
    title: "Regions and Zones (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Availability Zones"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Renouvellement du matériel : décision financière
Un détaillant régional exploite sa boutique en ligne sur six serveurs vieillissants dans une baie de colocation louée. Chaque vente de novembre, le paiement expire sous la charge maximale ; en février, ces mêmes serveurs restent à 10 % d’utilisation CPU. Avant de signer un devis de renouvellement sur quatre ans, la directrice financière demande un aperçu clair des six avantages du cloud computing AWS et des mesures concrètes permettant de vérifier si la migration crée une valeur commerciale réelle.
:::

## Ce qu'il faut savoir

### Les six avantages en un tableau

AWS décrit six avantages du cloud computing dans son livre blanc de présentation. L'examen attend de vous que vous associiez chacun d'eux à une situation professionnelle. Apprenez-les donc comme des décisions, et non comme des slogans.

| Avantage | Ce que cela signifie concrètement | Exemple du détaillant |
|---|---|---|
| **Remplacer une dépense fixe par une dépense variable** | Pas d'achat initial de serveurs. Vous payez ce que vous utilisez, au moment où vous l'utilisez | Aucun devis de serveur à signer ; la facture suit le trafic |
| **Profiter des économies d'échelle massives** | AWS achète et exploite à une échelle qu'aucune entreprise isolée n'atteint, donc le prix unitaire est plus bas | La puissance de calcul par heure coûte moins que ce que le détaillant pourrait la construire lui-même |
| **Ne plus deviner la capacité** | Ajouter ou retirer de la capacité en quelques minutes au lieu d'acheter pour le pic | Fini le dimensionnement de six serveurs pour un seul mois par an |
| **Gagner en rapidité et en agilité** | Les nouvelles ressources se créent en quelques clics ou d'une seule commande | Une copie de test de la boutique pour la nouvelle fonction de recherche, le jour même |
| **Ne plus dépenser pour faire tourner et entretenir des centres de données** | Le temps du personnel passe du montage des baies et du câblage à un travail que les clients remarquent | Les deux personnes qui remplacent les disques travaillent désormais sur la boutique |
| **Être mondial en quelques minutes** | Déployer dans les Régions AWS du monde entier en quelques clics | Une vitrine pour des clients d'un autre pays, sans contrat de centre de données là-bas |

### Remplacer une dépense fixe par une dépense variable

Sur site, le détaillant paie six serveurs que la boutique vende un article ou dix mille. C'est une **dépense fixe**, et souvent une **dépense d'investissement (CapEx)** : de l'argent dépensé d'avance pour des actifs qui perdent de la valeur. Sur AWS, la boutique paie à la seconde ou à l'heure les instances qui tournent, au Go pour le stockage, et au Go pour les données envoyées vers l'extérieur. C'est une **dépense variable**, généralement comptabilisée comme une **dépense d'exploitation (OpEx)**. Quand le trafic baisse en février, la facture baisse aussi. Quand une expérience échoue, l'équipe supprime les ressources et cesse de payer.

### Profiter des économies d'échelle massives

AWS exploite des millions de serveurs pour des centaines de milliers de clients. Acheter du matériel, de l'énergie et de la capacité réseau à cette échelle réduit le coût unitaire, et AWS a fait baisser ses prix au fil du temps. Le détaillant ne peut pas négocier ce genre de prix pour six serveurs. Notez ce que cet avantage n'est pas : il ne s'agit pas de consommer moins de ressources. C'est le dimensionnement juste, une notion distincte, traitée dans la leçon sur l'économie du cloud.

### Ne plus deviner la capacité

Quand vous achetez du matériel, vous devinez. Si vous surestimez, vous payez des serveurs inactifs en février. Si vous sous-estimez, le paiement expire en novembre. Dans le cloud, vous pouvez commencer petit et ajouter de la capacité quand vous en avez besoin, souvent automatiquement. C'est l'avantage qui répond aux deux pannes de la période des fêtes subies par le détaillant.

### Gagner en rapidité et en agilité

Un nouveau serveur sur site demande un bon de commande, une livraison, un montage en baie, un câblage et l'installation d'un système d'exploitation. Cela peut prendre des semaines. Sur AWS, le même serveur est prêt en quelques minutes. Comme les ressources sont peu coûteuses à créer et à supprimer, les équipes testent davantage d'idées. Une expérience ratée coûte quelques heures de calcul, et non un serveur qui reste dans un coin pendant quatre ans.

### Ne plus dépenser pour faire tourner et entretenir des centres de données

Exploiter un centre de données suppose de l'électricité, du refroidissement, de la sécurité physique, des pièces de rechange et du personnel d'astreinte pour remplacer un disque défaillant. AWS prend en charge ce travail. Le personnel du détaillant peut consacrer son temps au produit, à la rapidité de la boutique et à ses clients. AWS appelle cela se concentrer sur le travail qui différencie votre entreprise.

### Être mondial en quelques minutes

AWS possède des Régions sur plusieurs continents. Chaque Région comprend plusieurs **zones de disponibilité**, c'est-à-dire des sites isolés, avec leur propre alimentation électrique et leur propre réseau. Une entreprise peut déployer la même application dans une autre Région pour servir les utilisateurs de cette zone avec une latence plus faible, sans signer de bail à l'étranger.

### Haute disponibilité, élasticité et agilité

L'énoncé de tâche de l'examen cite trois bénéfices liés. Ils se ressemblent, il faut donc bien les comparer.

| Bénéfice | Question à laquelle il répond | Comment AWS le fournit |
|---|---|---|
| **Haute disponibilité** | La charge de travail continue-t-elle de tourner quand un composant tombe en panne ? | Des copies dans plus d'une zone de disponibilité, des équilibreurs de charge qui n'envoient le trafic qu'aux serveurs en bonne santé |
| **Élasticité** | La capacité suit-elle la demande automatiquement, à la hausse comme à la baisse ? | Amazon EC2 Auto Scaling ajoute des instances au pic, puis les retire ensuite |
| **Agilité** | En combien de temps passe-t-on de l'idée à un test en fonctionnement ? | Ressources à la demande, services managés, infrastructure as code |

La **scalabilité** est proche de l'élasticité. Un système scalable peut croître pour absorber plus de charge. Un système élastique croît et décroît tout seul quand la charge change. Tout système élastique est scalable, mais un système que vous agrandissez à la main une fois par an est scalable sans être élastique.

## Comment cela fonctionne en pratique

Le responsable informatique rédige pour la directrice financière une comparaison d'une page. Les chiffres sont des unités de planification, et non des prix, si bien que la comparaison reste valable quand les prix changent.

```text
Offre AWS du détaillant (une Région, deux Availability Zones) :
- Niveau web initial : 2 instances EC2 (1 par AZ) derrière Elastic Load Balancing
- Pointe de novembre : Auto Scaling monte jusqu’à 8 instances, puis revient à 2 en janvier
- Base de données : RDS Multi-AZ managé avec basculement automatique vers le standby
- Indicateurs mesurables : coût mensuel par commande | minutes d’indisponibilité du paiement | délai de création de préproduction | heures consacrées au matériel = 0
```

### Associer chaque ligne à un avantage

- Aucun devis initial et une facture qui suit le trafic : **remplacer une dépense fixe par une dépense variable**.
- Deux serveurs la plupart de l'année et huit en novembre : **ne plus deviner la capacité**, rendu possible par **l'élasticité**.
- Un serveur dans chacune des deux zones de disponibilité et un réplica de base de données en veille : **haute disponibilité**. Si une zone a un problème, l'autre maintient la boutique ouverte.
- Une copie de préproduction de la boutique construite à partir d'un modèle en quelques minutes : **rapidité et agilité**.
- Aucun remplacement de disque ni visite en baie : **ne plus dépenser pour faire tourner des centres de données**.

### Vérifier la présence mondiale

Le responsable informatique montre à la directrice comment se présentent les Régions et les zones depuis un compte. Dans la console de gestion AWS, le sélecteur de Région dans la barre supérieure liste les Régions. Depuis un terminal :

```bash
aws ec2 describe-availability-zones --region eu-west-1 --query "AvailabilityZones[].ZoneName"
```

La commande liste les noms des zones d'une Région. Chacune est un domaine de panne distinct que la boutique peut utiliser.

### Ce qu'il faut mesurer après la migration

La directrice financière a demandé des résultats mesurables. Le responsable informatique s'engage sur quatre chiffres pour la première année : le coût mensuel par commande, les minutes d'indisponibilité du paiement, le temps nécessaire pour créer un environnement de test et les heures de personnel consacrées au matériel. Chaque chiffre se rattache à un seul avantage. Le bilan dans douze mois sera donc une comparaison, et non une opinion.

## Pièges courants

- **Confondre les économies d'échelle avec les économies obtenues en consommant moins.** Les économies d'échelle sont les prix unitaires plus bas d'AWS. Éteindre les serveurs inactifs relève du dimensionnement juste, qui est votre propre travail.
- **Mélanger élasticité et haute disponibilité.** L'élasticité suit la demande. La haute disponibilité survit aux pannes. Une architecture peut avoir l'une sans l'autre.
- **Supposer que le cloud est toujours moins cher.** Un serveur laissé en marche à pleine taille toute l'année peut coûter plus que prévu. L'avantage est de pouvoir adapter le coût à l'usage, et non que le coût baisse de lui-même.
- **Penser qu'un seul serveur dans le cloud est hautement disponible.** La haute disponibilité vient de votre architecture, par exemple des copies dans deux zones de disponibilité, et non du mot cloud.
- **Traiter « être mondial » comme un transfert des données à l'étranger par défaut.** Les données restent dans la Région que vous choisissez. Être mondial est une option, et non une copie automatique.

## Points clés de l'examen

- Associer un énoncé professionnel à l'un des six avantages, par exemple « aucun investissement initial » à une dépense variable.
- Distinguer élasticité, scalabilité, haute disponibilité et agilité dans un bref scénario.
- Reconnaître que les économies d'échelle font baisser les prix d'AWS, tandis que le dimensionnement juste réduit votre propre gaspillage.
- Expliquer simplement le passage de CapEx à OpEx.
- Savoir que les zones de disponibilité sont la brique de base de la haute disponibilité au sein d'une Région.

## Résumé

- AWS cite six avantages : dépense variable, économies d'échelle, fin des estimations de capacité, rapidité et agilité, fin de l'entretien des centres de données et portée mondiale.
- La dépense variable signifie payer ce qui tourne, généralement comme une dépense d'exploitation.
- L'élasticité modifie la capacité selon la demande, automatiquement. La haute disponibilité maintient une charge de travail en marche malgré les pannes.
- L'agilité est le court délai entre une idée et une expérience en fonctionnement, avec un faible coût en cas d'échec.
- Les Régions et les zones de disponibilité rendent possibles la portée mondiale et la haute disponibilité, mais votre architecture doit les utiliser.

## Prouver l’élasticité sans la confondre avec la portée mondiale

Une journée normale sert 1 200 requêtes de paiement par minute avec deux instances et un p95 inférieur à 450 ms. Une campagne prévoit 4 800 requêtes par minute pendant trois heures. Une charge contrôlée vérifie si la capacité devient saine avant de dépasser l’objectif de latence, puis si elle diminue lorsque la demande retombe. Cette hausse par quatre est une hypothèse, pas une promesse de capacité. CPU, mémoire, connexions base de données et cache peuvent devenir le goulot d’étranglement. Consignez le nombre initial et final d’instances, le délai de mise à l’échelle, les paiements échoués et le p95. L’objectif dépend du détaillant, pas des valeurs par défaut AWS. Les coûts des volumes EBS, licences et transferts peuvent persister après l’arrêt du calcul.
:::predict Avant de vérifier: un serveur web unique déplacé vers AWS garantit-il haute disponibilité et réplication mondiale?
Non. La haute disponibilité demande plusieurs Availability Zones; la réplication inter-Région doit être configurée explicitement.
:::
:::warning Pièges cloud
- Économies d’échelle AWS et right-sizing client sont différents.
- L’élasticité ajuste automatiquement la capacité; la haute disponibilité résiste aux défaillances.
- Une capacité de pointe allumée toute l’année peut coûter plus cher.
:::
:::exam-lens CLF-C02 Domain 1 (clf-1.1)
Associez les six avantages AWS et distinguez haute disponibilité, élasticité, évolutivité et agilité.
:::
