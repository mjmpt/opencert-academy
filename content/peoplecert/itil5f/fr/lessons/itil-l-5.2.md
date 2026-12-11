---
id: itil-l-5.2
exam: itil5f
lang: fr
title: "Cartographie et gestion des flux de valeur"
summary: "Expliquez l'objectif de la cartographie et de la gestion, leur relation et les éléments d'une carte utile."
---

## Scénario

Une équipe de sortie d'hôpital dessine son flux sur un tableau blanc après un hiver d'attentes de chariots. L'image montre douze étapes et trois files, mais personne n'enregistre les temps, les responsables ou l'endroit où les résumés de sortie reviennent pour correction. Deux mois plus tard, l'affiche est périmée et les attentes siègent à un autre endroit. La responsable des opérations reprend le travail correctement : cartographiez l'état actuel avec des temps d'étapes mesurés, convenez de l'état futur, puis gérez le flux chaque semaine au regard des métriques de flux pour que la carte reste un outil de travail au lieu d'une décoration murale.

## Ce qu'il faut savoir

### La cartographie rend le flux visible et mesurable

La cartographie des flux de valeur enregistre les étapes qu'une demande suit, les files entre les étapes, les transferts et le temps que chaque étape prend ou attend. Une bonne carte mesure le temps de travail séparément du temps d'attente, car les attentes dominent en général le temps de flux et se cachent dans les transferts. Elle marque aussi les boucles de reprise, où une information manquante renvoie le travail en arrière. L'objectif est la qualité de la décision : l'effort d'amélioration va à la contrainte mesurée au lieu de la plainte la plus bruyante.

Jugez une carte selon que les temps, les files et les responsables sont enregistrés. Un schéma de cases sans mesures est une opinion, et non une carte de l'état actuel.

### La gestion garde le flux en amélioration après la carte

La gestion des flux de valeur est la discipline continue qui revoit les métriques de flux, supprime les blocages et ajuste le flux à mesure que la demande et la capacité changent. La cartographie répond à la question où en sommes-nous maintenant et où voulons-nous aller. La gestion répond à la manière dont le flux performe cette semaine, à ce qui a changé et à la contrainte à attaquer ensuite. Les équipes qui cartographient une fois et ne gèrent jamais regardent en général la contrainte migrer vers une nouvelle étape pendant que leurs améliorations ciblent l'ancienne.

Choisissez le langage de gestion lorsqu'un scénario implique des revues hebdomadaires, des goulots qui migrent ou une carte qui a cessé de correspondre au réel.

### Éléments d'une carte utile de flux de valeur

Une carte utilisable montre l'événement déclencheur, chaque étape en séquence, le responsable de chaque étape, les tailles de file ou les temps d'attente, les temps de travail, les transferts et leurs taux d'échec, et la mesure de résultat à la fin. Elle marque les étapes habilitantes et les fournisseurs externes avec le même soin que les étapes internes. Les dates et les sources de données comptent, car une carte dessinée de mémoire en janvier trompe les décisions de juin. Le dernier élément est le jeu de mesures : temps de flux, débit, taux de reprise et qualité du résultat.

Lorsqu'une option d'examen liste des éléments de carte, préférez le jeu complet : étapes, responsables, attentes, transferts, reprises et métriques de résultat, chacun lié à une source de données.

### La conception de l'état futur suit la contrainte mesurée

Après la mesure de l'état actuel, l'équipe conçoit un état futur qui attaque le bloc de contrainte, le protège par des critères d'entrée et des limites de travail et énonce le gain attendu de temps de flux. De petits changements réversibles testés sur le flux réel battent les grandes refontes dessinées en atelier. Chaque changement de l'état futur reçoit un responsable et une date de revue, ce qui convertit la carte d'analyse en gestion. Le cas de la sortie d'hôpital ne s'est amélioré que lorsque la qualité du résumé à l'étape du service a été mesurée et corrigée, en coupant les retours qui remplissaient à nouveau la file.

Reliez chaque affirmation de l'état futur à une valeur mesurée de l'état actuel. Les bénéfices non mesurés sont des espoirs, et les réponses d'examen récompensent rarement les espoirs plutôt que la preuve.

La vérification exige une observation nouvelle, et non le souvenir du changement qui vient d'être fait. Rouvrez l'enregistrement du ticket pour le flux de sortie d'hôpital et comparez, dans les mêmes champs, la valeur avant, l'action menée et la valeur après. Vérifiez aussi la persistance, et pas seulement le résultat immédiat : un paramètre enregistré au mauvais endroit, un rôle attribué au mauvais groupe ou un document lié au mauvais enregistrement de service passera un examen rapide et échouera au prochain audit ou au prochain incident. Regardez aussi les éléments voisins. Si un enregistrement fournisseur a changé, confirmez que l'enregistrement du consommateur de service pointe toujours vers le contrat en vigueur. Si une carte de flux de valeur a changé, confirmez que le responsable et les nombres d'étapes actuels correspondent toujours au tableau de l'équipe. Si un guide de pratique a été mis à jour, confirmez que la procédure locale pointe vers la nouvelle version, et non vers une copie téléchargée que plus personne ne possède. Enregistrez la source exacte consultée, la date et le champ qui a prouvé le succès, afin qu'un relecteur puisse répéter le contrôle sans vous demander de vous reconnecter. Cette habitude transforme une réponse plausible en preuve, et c'est la preuve que récompensent les options d'examen lorsque deux choix semblent utiles mais qu'un seul correspond à l'objectif, au périmètre et à la contrainte énoncés.

## Comment cela fonctionne en pratique

Construisez une carte de l'état actuel pour la sortie d'hôpital, puis concevez et gérez l'état futur.

1. Parcourez vingt sorties récentes de bout en bout et chronométrez chaque étape et chaque file à partir des enregistrements système.
2. Ajoutez les responsables, les nombres d'échecs de transfert et les raisons de retour à chaque étape de la carte.
3. Publiez l'état actuel avec le temps de flux réparti en temps de travail et temps d'attente par étape.
4. Concevez l'état futur autour du plus grand bloc d'attente, avec des critères d'entrée pour cette étape.
5. Attribuez la propriété du flux et une revue hebdomadaire qui suit le temps de flux, le débit et les reprises.
6. Mettez à jour la carte après chaque changement afin que la prochaine décision sur la contrainte utilise des mesures fraîches.

```text
trigger: decision to discharge
steps: summary, pharmacy, transport, bed release (owners recorded)
measure per step: work minutes, queue minutes, bounce back rate
outcome measures: total flow time, discharges per day, readmission watch
review: weekly, stream owner accountable
```

Remarquez comment les éléments transforment une affiche en instrument. Les responsables rendent les étapes actionnables, les mesures d'attente exposent la vraie contrainte et le rythme hebdomadaire de gestion garde la carte honnête à mesure que la contrainte bouge. La relation compte pour l'examen : la cartographie diagnostique, la gestion soutient. Les scénarios qui louent un exercice ponctuel de cartographie sans jamais revoir le flux décrivent une gestion incomplète des flux de valeur.

| Élément de la carte | Quoi enregistrer | Question à laquelle il répond |
|---|---|---|
| Étapes et responsables | Séquence plus équipe ou fournisseur responsable | Où va le travail, et qui possède chaque étape ? |
| Temps et files | Temps de travail, temps d'attente, taille de file par étape | Où le temps de flux s'accumule-t-il réellement ? |
| Transferts et reprises | Nombres d'échecs et raisons de retour | Où la qualité fuit-elle entre les étapes ? |
| Mesures de résultat | Temps de flux, débit, qualité du résultat | Le flux s'améliore-t-il pour le consommateur ? |

## Pièges courants

- **Dessiner des étapes sans mesures.** Le temps de flux se cache dans les attentes, donc des cartes non mesurées égarent l'effort.
- **Cartographier une fois et ne jamais gérer.** Les contraintes migrent, donc l'affiche décrit bientôt le trimestre dernier.
- **Moyenner les pics.** Le comportement des files aux heures chargées décide du temps de flux, et non les moyennes tranquilles.
- **Tout refondre à la fois.** Testez les changements à la contrainte mesurée, apprenez, puis étendez.
- **Laisser les fournisseurs hors de la carte.** Les transferts externes fixent de vraies attentes et de vrais taux de retour.

## Points clés de l'examen

- Énoncez l'objectif de la cartographie des flux de valeur : une visibilité mesurée du flux.
- Énoncez l'objectif de la gestion des flux de valeur : une revue et un ajustement durables du flux.
- Listez les éléments de la carte et associez chaque élément à la décision qu'il soutient.
- Préférez la suppression mesurée de la contrainte aux exhortations générales à travailler plus vite.

## Résumé

- le flux de sortie d'hôpital Partez du résultat énoncé, nommez le responsable et vérifiez l'enregistrement qui prouve le résultat.
- **La cartographie rend le flux visible et mesurable** : La cartographie des flux de valeur enregistre les étapes qu'une demande suit, les files entre les étapes, les transferts et le temps que chaque étape prend ou attend.
- **La gestion garde le flux en amélioration après la carte** : La gestion des flux de valeur est la discipline continue qui revoit les métriques de flux, supprime les blocages et ajuste le flux à mesure que la demande et la capacité changent.
- **Éléments d'une carte utile de flux de valeur** : Une carte utilisable montre l'événement déclencheur, chaque étape en séquence, le responsable de chaque étape, les tailles de file ou les temps d'attente, les temps de travail, les transferts et leurs taux d'échec, et la mesure de résultat à la fin.
- **La conception de l'état futur suit la contrainte mesurée** : Après la mesure de l'état actuel, l'équipe conçoit un état futur qui attaque le bloc de contrainte, le protège par des critères d'entrée et des limites de travail et énonce le gain attendu de temps de flux.
- Fermez le ticket seulement lorsqu'un contrôle nouveau correspond à l'objectif et que la preuve est écrite dans l'enregistrement.
