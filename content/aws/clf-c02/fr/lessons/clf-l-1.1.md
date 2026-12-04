---
id: clf-l-1.1
exam: clf-c02
lang: fr
title: "Pourquoi les entreprises migrent vers AWS : les six avantages du cloud computing"
summary: "Dépense variable, économies d'échelle, fin des estimations de capacité, rapidité, fin de l'entretien des centres de données et portée mondiale, ainsi que haute disponibilité, élasticité et agilité, chacun lié à une décision réelle."
---

## Scénario

Un détaillant régional fait tourner sa boutique en ligne sur six serveurs installés dans une baie louée. Chaque année en novembre, la boutique ralentit pendant la vente des fêtes, et deux fois l'an dernier, la page de paiement a expiré pendant une heure. Chaque février, les mêmes serveurs tournent à 10 pour cent de leur charge. Le bail de la baie et un renouvellement du matériel arrivent tous deux l'année prochaine, et le devis du fournisseur pour de nouveaux serveurs est sur le bureau de la directrice financière. Elle ouvre un ticket pour le responsable informatique : « Avant de signer ce devis, dites-moi simplement ce qui change si la boutique passe sur AWS, et lesquels de ces changements nous pouvons mesurer. »

Le responsable informatique doit répondre avec les bénéfices que décrit AWS lui-même, relier chacun d'eux à une ligne du budget ou à un incident passé, et éviter de promettre des choses que le cloud ne fait pas tout seul.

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
Today (on premises)
  Servers bought for peak:          6
  Average use outside November:     10 percent
  Hardware refresh every 4 years:   1 quote, paid up front
  Staff time on hardware:           about 1 day per week

Proposed (AWS, single Region, two Availability Zones)
  Baseline web servers:             2 (one per Availability Zone)
  November peak:                    up to 8, added by Auto Scaling
  Database:                         managed, with a standby in the second zone
  Up-front hardware cost:           none
  Staff time on hardware:           none

What finance will see
  Monthly bill rises in November, falls from January
  No refresh quote in year 4
```

### Associer chaque ligne à un avantage

- Aucun devis initial et une facture qui suit le trafic : **remplacer une dépense fixe par une dépense variable**.
- Deux serveurs la plupart de l'année et huit en novembre : **ne plus deviner la capacité**, rendu possible par **l'élasticité**.
- Un serveur dans chacune des deux zones de disponibilité et un réplica de base de données en veille : **haute disponibilité**. Si une zone a un problème, l'autre maintient la boutique ouverte.
- Une copie de préproduction de la boutique construite à partir d'un modèle en quelques minutes : **rapidité et agilité**.
- Aucun remplacement de disque ni visite en baie : **ne plus dépenser pour faire tourner des centres de données**.

### Vérifier la présence mondiale

Le responsable informatique montre à la directrice comment se présentent les Régions et les zones depuis un compte. Dans la console de gestion AWS, le sélecteur de Région dans la barre supérieure liste les Régions. Depuis un terminal :

```text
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
