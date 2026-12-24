---
id: pmp-l-prc-8
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-8]
lang: fr
title: "Planifier et gérer le calendrier : construire et mettre en base de référence"
summary: "Préparer le calendrier pour l'approche choisie, estimer les tâches et mettre le plan en base de référence."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["180 questions", "4 hours", "Business Environment 26%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "PMP exam update and domain weights (PMI)"
    checked: 2026-12-12
    expect: ["Business Environment"]
  - url: https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701
    title: "Scheduling 101 (PMI)"
    checked: 2026-12-24
    expect: ["critical path"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scénario du projet
L’autorité portuaire prépare l’agrandissement d’un terminal : travaux civils, achat de grues et nouveau système d’exploitation. Les travaux civils dépendent des marées et de fenêtres météo. La fabrication des grues est prévue sur 30 semaines. L’équipe logicielle livre par incréments agiles, mais doit participer à des dates fixes de mise en service. La ou le gestionnaire de programme doit réunir ces rythmes dans un échéancier cohérent, estimer les activités à partir de données, coordonner les opérations portuaires et le projet de dragage voisin, puis établir une référence honnête pour mesurer les écarts.
:::

## Construire et établir la référence de l’échéancier

### Préparer l’échéancier selon l’approche de développement

**Chaque composant doit garder un rythme adapté à son approche.** Les travaux civils suivent un réseau prédictif avec contraintes de marée et de météo. Les grues sont planifiées à rebours depuis les jalons de fabrication et le long délai d’approvisionnement. Le logiciel est découpé en incréments, arrimés aux dates d’intégration, sans prétendre que le périmètre des fonctions est fixe des trimestres à l’avance. La cohérence hybride se joue aux interfaces : les événements d’intégration s’alignent sur la livraison des grues et la disponibilité du quai. Un seul échéancier réunit ces rythmes, avec des détails proches à court terme et des jalons plus larges à long terme. Uniformiser le niveau de détail gaspille l’effort sur les fonctions logicielles lointaines et protège insuffisamment les travaux météo à dates rigides.

Jugez la préparation selon l’adéquation du rythme de chaque composant et l’alignement de ses interfaces sur les dates de référence.

### Estimer avec des références, l’historique et trois points

**Une estimation importante doit montrer sa base.** Combinez durées, dépendances, jalons et, si pertinent, points de récit, en vous appuyant sur l’historique et des références comparables. L’équipe compare le montage des grues à deux terminaux semblables. Lorsque l’incertitude est large, utilisez trois points. Pour une activité estimée à 10 semaines au mieux, 14 semaines le plus probable et 18 au pire, le calcul est (10 + 4 × 14 + 18) / 6 = 14 semaines. Les taux historiques d’interruption dus aux marées ajustent les durées civiles au lieu de laisser la météo comme réserve verbale. Notez la base de chaque estimation pour distinguer plus tard une erreur d’estimation, un retard d’exécution ou une modification de périmètre. Ces causes appellent des réponses différentes.

Jugez les estimations selon la présence, pour chaque activité importante, de la base historique et des trois valeurs lorsque l’incertitude le justifie.

### Les dépendances et la coordination révèlent les contraintes réelles

**Le réseau doit inclure les dépendances externes.** Il faut la remise du chenal par le projet de dragage, les fermetures de quai décidées par les opérations portuaires et les déviations de services publics gérées par la ville. Les réunions de coordination confirment les fenêtres avant de figer un réseau fondé sur de simples souhaits. Le montage attend la livraison des grues et le renforcement du quai, mené en parallèle. Dans la référence, les deux prédécesseurs se terminent en semaine 36. Un retard sur l’une de ces branches peut donc repousser le montage. Désignez un responsable pour chaque branche et suivez les deux dates. Une dépendance confirmée tôt devient un risque surveillé avec un responsable, pas une surprise tardive.

Jugez le réseau selon la présence d’un responsable et d’une date confirmée par le propriétaire de chaque dépendance externe.

### Établir la référence qui permettra de mesurer les écarts

**La référence fixe les dates approuvées auxquelles l’exécution sera comparée.** Obtenez l’accord des parties prenantes sur les jalons et la propriété des marges, puis versionnez les dates de livraison des grues, de disponibilité du quai et d’intégration logicielle. Transmettez-les aux opérations et au projet voisin. Le plan de gestion de l’échéancier précise ensuite la fréquence des mises à jour, les seuils de variance et le processus de changement. Sans référence, chaque discussion de prévision renégocie la promesse. Avec une référence, le retard est un écart mesurable avec une cause; la consommation de marge est visible et les options de rattrapage peuvent être chiffrées par rapport à l’engagement initial.

Jugez la référence selon que les jalons approuvés sont versionnés, partagés avec les dépendants et protégés par le contrôle des changements.

## Cartographier le chemin critique et les jalons

Construisez et établissez la référence du terminal en intégrant travaux civils, grues et incréments logiciels.

1. Choisissez un rythme adapté à chaque approche, détaillé à court terme et sous forme de jalons plus loin.
2. Estimez les activités importantes avec l’historique et trois points lorsque l’incertitude est forte.
3. Inscrivez la remise du dragage, les fermetures de quai et les déviations de services avec responsables et dates confirmées.
4. Suivez la chaîne des grues pour repérer le prédécesseur déterminant et concentrer la contingence.
5. Convenez des jalons et de la propriété des marges, puis versionnez la référence.
6. Publiez le plan de gestion : cadence de mise à jour, seuils et procédure de changement.

```text
extrait de la référence d’échéancier
travaux civils du quai : réseau prédictif, fenêtres de marée, jalon semaine 40
grues : fabrication terminée en semaine 30, transport terminé en semaine 36
renforcement du quai en parallèle : quai prêt en semaine 36
montage des semaines 36 à 42, puis mise en service jusqu’en semaine 44
porte de mise en service : semaine 48, partagée avec les opérations portuaires
logiciel : incréments de 3 semaines, intégration semaine 44
exemple trois points : (10 + 4 × 14 + 18) / 6 = 14 semaines
référence version 1.0, projet de dragage voisin avisé
```

L’extrait montre un hybride dans un seul artefact. Le détail logiciel reste proche dans le temps, mais son intégration est alignée sur la chaîne des grues. Les données du calcul à trois points sont inscrites, donc les 14 semaines pourront être examinées quand les résultats réels arriveront. Avertir le projet de dragage au moment de la référence transforme la coordination en dépendance gérée.

| Composant | Rythme | Ancrage |
|---|---|---|
| Travaux civils | Réseau prédictif | Jalon marée, semaine 40 |
| Grues | Jalons d’approvisionnement | Grues livrées et quai prêt, semaine 36 |
| Logiciel | Incréments de 3 semaines | Intégration, semaine 44 |

## Pièges à surveiller pendant la livraison

- **Même niveau de détail partout.** Le logiciel lointain est surplanifié et les travaux météo insuffisamment protégés.
- **Estimations sans base.** Il devient impossible de diagnostiquer la variance ou de choisir une reprise utile.
- **Dépendances externes présumées.** Une date de remise non confirmée devient une surprise critique.
- **Contingence répartie uniformément.** Il faut protéger les prédécesseurs déterminants, pas attribuer une part égale à chaque activité.
- **Absence de référence.** Le retard reste une opinion faute de date fixe à comparer.

:::predict L’activité C a six jours de **marge totale** et deux jours de **marge libre**. Elle prend quatre jours de retard. La date de fin du projet se déplace-t-elle ?
Non. Le retard reste dans les six jours de marge totale, donc il ne modifie pas la fin du projet. Il dépasse toutefois les deux jours de marge libre et retarde son successeur immédiat de deux jours.
:::

:::warning Surveiller aussi les chemins presque critiques
Un chemin ne disposant que d’un ou deux jours de marge peut devenir critique après un léger retard fournisseur. Suivez chemins à marge nulle et presque critiques à chaque cycle de rapport.
:::

### Vérifier la logique des dépendances et des marges

Avant de publier une référence, comparez les durées optimistes aux données historiques de l’équipe et utilisez trois estimations quand l’incertitude est élevée. Vérifiez que délais, avances, jalons fournisseur et fenêtres réglementaires figurent explicitement dans le réseau. Le chemin critique calculé doit refléter les contraintes opérationnelles réelles.

### Vérification rapide des contextes prédictif, agile et hybride

Un calendrier prédictif met en évidence séquence et jalons; une équipe agile suit des incréments et critères d’acceptation; un mode hybride relie ces vues aux interfaces fixes. Gardez une définition commune des jalons, propriétaires et dates, sans imposer le même détail à toutes les activités.

### Fermer la décision de marge sans déplacer la mauvaise date

La personne qui planifie le réseau calcule les marges, et le propriétaire de l’activité confirme la fin réelle. Consignez séparément les six jours de marge totale et les deux jours de marge libre avant d’approuver une récupération. Un retard de quatre jours consomme les deux jours de marge libre; le successeur immédiat est donc prévu deux jours plus tard. Mais ce retard reste dans la marge totale de six jours, laissant deux jours, et ne modifie pas la fin du projet selon la logique donnée. Mettez à jour la prévision du successeur, recalculez le chemin et avisez son responsable. Ne déclarez pas le projet en retard de quatre jours.

La preuve d’acceptation est un extrait daté montrant référence et prévision, les deux marges, les quatre jours de variance et la nouvelle date du successeur. La personne qui planifie inscrit le calcul; le propriétaire de l’activité valide le réalisé et la durée restante; le propriétaire du successeur confirme l’effet sur le transfert. Avant de publier l’état, vérifiez les autres chemins et contraintes, car une autre dépendance ou une logique modifiée peut changer la prévision de fin. Cette distinction correspond aussi au cas du terminal de la leçon 8b : les 10 jours ouvrables de marge réseau du transport des grues et les 10 jours avant la porte ne sont pas la même mesure. La mise à jour hebdomadaire conserve la référence, montre la marge consommée et ne lance une action de reprise que si le calcul menace le jalon approuvé.

:::exam-lens Ce que l’ECO de juillet 2026 évalue
- Préparer des rythmes d’échéancier adaptés aux approches et réunis dans un même artefact.
- Estimer avec références et historique, en conservant les valeurs à trois points.
- Confirmer les dépendances externes avec responsables et dates avant la référence.
- Protéger les jalons approuvés par contrôle de changement et plan de gestion.
:::
