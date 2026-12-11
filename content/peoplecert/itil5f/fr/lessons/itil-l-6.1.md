---
id: itil-l-6.1
exam: itil5f
lang: fr
title: "L'IA et le cycle de vie des produits et des services"
summary: "Définissez l'IA, la maturité de l'IA, l'IA générative et l'IA agentique, et expliquez la manière dont l'IA assiste le travail du cycle de vie et l'automatisation."
---

## Scénario

Un détaillant pilote un copilote de support qui résume les incidents, rédige des articles de connaissances et suggère des causes probables à partir d'enregistrements passés. Les premiers résultats améliorent la qualité de la première réponse, mais le même outil écrit aussi des réponses fausses et assurées dans les tickets lorsque les enregistrements sous-jacents sont minces. Le responsable de service crée des règles pour les endroits où l'IA peut rédiger, où elle peut agir et où une personne doit décider. La leçon est pratique : l'IA assiste les activités du cycle de vie à des endroits précis, et la valeur dépend de la qualité des données, de la conception de la surveillance et de la maturité d'usage, et non du seul modèle.

## Ce qu'il faut savoir

### Termes centraux de l'IA utilisés dans ITIL (Version 5)

L'intelligence artificielle couvre les systèmes qui accomplissent des tâches qui évoluent avec le contexte, comme classer un ticket, prédire un échec ou résumer un enregistrement. L'IA générative produit du nouveau contenu comme du texte rédigé, du code ou des résumés à partir de modèles dans les données d'entraînement. L'IA agentique va plus loin : les agents planifient des actions en plusieurs étapes, appellent des outils et poursuivent un objectif avec une direction humaine limitée par étape. La maturité de l'IA décrit la fiabilité avec laquelle une organisation utilise ces capacités, de l'expérimentation à l'usage courant gouverné. Garder les quatre termes séparés empêche les scénarios d'attribuer à un générateur de brouillons une action autonome.

Associez le terme à la capacité du scénario. Rédiger du texte relève du génératif. Enchaîner des appels d'outils vers un objectif relève de l'agentique. La fiabilité d'un usage courant relève de la maturité.

### Où l'IA assiste les activités du cycle de vie

L'IA peut assister la découverte en regroupant la demande et en repérant des modèles émergents dans les tickets et le retour. Dans la conception, elle peut résumer des options et modéliser des impacts. Pendant la construction et la transition, elle peut rédiger du contenu, des tests et des notes de publication pour une revue humaine. Dans l'exploitation, elle peut trier, corréler des événements et prédire une dégradation avant que les consommateurs ne la remarquent. La fourniture et le support gagnent grâce à des copilotes qui assemblent le contexte pour les agents. Chaque assistance garde un humain nommé responsable de la décision qui affecte les consommateurs, les contrats ou les enregistrements.

Pour chaque activité du cycle de vie, nommez l'assistance de l'IA et la décision humaine qui reste. Les assistances préparent la preuve et les brouillons. Les personnes possèdent les engagements et les exceptions.

### Automatisation avec des garde-fous, et non une abdication

L'IA mobilisée dans la chaîne de valeur fonctionne le mieux à l'intérieur de garde-fous conçus : des sources de données approuvées, des seuils de confiance, des files de revue pour les extrants à faible confiance et des traces d'audit des invites, des sources et des actions. L'automatisation doit commencer là où les erreurs coûtent peu et sont réversibles, comme le résumé, puis s'étendre à mesure que la preuve grandit. Le cas du détaillant a écrit de faux résumés dans les enregistrements, car les brouillons entraient dans les tickets officiels sans seuils de revue. Les garde-fous ont converti le même outil, d'un passif en une assistance mesurée avec des contrôles de qualité par échantillonnage.

Préférez les options qui associent l'automatisation à des seuils, à une revue et à un audit. Écartez les options qui suppriment la surveillance humaine des décisions affectant les consommateurs.

### La maturité de l'IA grandit par un usage courant gouverné

Un usage immature de l'IA expérimente outil par outil sans règles partagées de données, sans mesures de qualité et sans responsable. Un usage qui mûrit standardise les outils approuvés, forme le personnel, mesure l'exactitude et le temps gagné et renvoie les erreurs vers la qualité des données et des invites. À une maturité supérieure, les assistances de l'IA font partie de flux de valeur normaux avec des responsables, des métriques et des parcours d'incident lorsque l'assistance elle-même échoue. La maturité est donc une propriété organisationnelle, et non une version de modèle. Acheter un modèle plus fort ne saute pas le travail de gouvernance et de données.

Jugez les affirmations de maturité à la preuve de standards, de mesures et de propriété. Un succès de pilote seul ne prouve pas un usage courant mature.

La vérification exige une observation nouvelle, et non le souvenir du changement qui vient d'être fait. Rouvrez l'enregistrement du ticket pour le copilote de support du commerce de détail et comparez, dans les mêmes champs, la valeur avant, l'action menée et la valeur après. Vérifiez aussi la persistance, et pas seulement le résultat immédiat : un paramètre enregistré au mauvais endroit, un rôle attribué au mauvais groupe ou un document lié au mauvais enregistrement de service passera un examen rapide et échouera au prochain audit ou au prochain incident. Regardez aussi les éléments voisins. Si un enregistrement fournisseur a changé, confirmez que l'enregistrement du consommateur de service pointe toujours vers le contrat en vigueur. Si une carte de flux de valeur a changé, confirmez que le responsable et les nombres d'étapes actuels correspondent toujours au tableau de l'équipe. Si un guide de pratique a été mis à jour, confirmez que la procédure locale pointe vers la nouvelle version, et non vers une copie téléchargée que plus personne ne possède. Enregistrez la source exacte consultée, la date et le champ qui a prouvé le succès, afin qu'un relecteur puisse répéter le contrôle sans vous demander de vous reconnecter. Cette habitude transforme une réponse plausible en preuve, et c'est la preuve que récompensent les options d'examen lorsque deux choix semblent utiles mais qu'un seul correspond à l'objectif, au périmètre et à la contrainte énoncés.

## Comment cela fonctionne en pratique

Fixez des garde-fous pour un copilote de support entre les activités du cycle de vie dans une exploitation de service de détail.

1. Inventoriez les endroits où le copilote rédige, résume, classe ou agit, activité par activité.
2. Fixez des seuils de confiance : acceptez automatiquement seulement des extrants réversibles à faible risque, et mettez le reste en file de revue.
3. Exigez des liens de sources dans chaque brouillon, afin que les agents puissent vérifier ou écarter la suggestion rapidement.
4. Échantillonnez chaque semaine l'extrant revu pour son exactitude, et consignez les erreurs selon leurs causes de qualité des données.
5. Étendez l'automatisation étape par étape à mesure que l'exactitude échantillonnée et le temps gagné tiennent.
6. Donnez au copilote un responsable, un parcours d'incident et un interrupteur d'arrêt détenu par une personne nommée.

```text
assist: ticket summary draft (source linked)
auto-accept: low risk, high confidence, reversible
review queue: low confidence or consumer affecting
measure: accuracy sample, minutes saved, error causes
guardrail: owner, audit log, kill switch
```

Le modèle à retenir est assistance, seuil, preuve. L'IA gagne un périmètre plus large par une performance mesurée à l'intérieur de garde-fous, activité par activité. Ce modèle protège aussi la chaîne de valeur : l'exploitation et le support gagnent en vitesse grâce au résumé et au triage, tandis que la responsabilité reste chez des personnes nommées pour les décisions qui changent les enregistrements, les engagements ou les résultats des consommateurs.

| Activité du cycle de vie | Exemple d'assistance de l'IA | Contrôle humain qui reste |
|---|---|---|
| Découvrir | Regrouper la demande et repérer des modèles émergents d'échec | Choisir les modèles qui deviennent un travail financé |
| Concevoir et construire | Rédiger des spécifications, des tests et des notes de publication | Approuver le contenu avant qu'il ne devienne officiel |
| Exploiter et soutenir | Trier, corréler des événements, résumer des enregistrements | Posséder les décisions des consommateurs et les exceptions |

## Pièges courants

- **Attribuer des décisions à des brouillons.** L'extrant génératif propose. Les personnes responsables disposent.
- **Automatiser avant de mesurer.** Une automatisation non mesurée met les erreurs à l'échelle aussi efficacement que les gains.
- **Sauter les liens de sources.** Des brouillons invérifiables ralentissent les agents et empoisonnent les enregistrements.
- **Appeler un pilote un usage mature.** La maturité exige des standards, des mesures et des responsables, et non des démonstrations.
- **Laisser les agents écrire des enregistrements officiels sans contrôle.** Les traces d'audit et les seuils empêchent une corruption silencieuse.

## Points clés de l'examen

- Définissez IA, IA générative, IA agentique et maturité de l'IA sans mélanger leurs périmètres.
- Placez une assistance de l'IA dans la bonne activité du cycle de vie et nommez la décision humaine restante.
- Sélectionnez les garde-fous : seuils, files de revue, liens de sources et traces d'audit.
- Jugez la maturité à un usage courant gouverné et à des résultats mesurés, et non aux achats d'outils.

## Résumé

- le copilote de support du commerce de détail Partez du résultat énoncé, nommez le responsable et vérifiez l'enregistrement qui prouve le résultat.
- **Termes centraux de l'IA utilisés dans ITIL (Version 5)** : L'intelligence artificielle couvre les systèmes qui accomplissent des tâches qui évoluent avec le contexte, comme classer un ticket, prédire un échec ou résumer un enregistrement.
- **Où l'IA assiste les activités du cycle de vie** : L'IA peut assister la découverte en regroupant la demande et en repérant des modèles émergents dans les tickets et le retour.
- **Automatisation avec des garde-fous, et non une abdication** : L'IA mobilisée dans la chaîne de valeur fonctionne le mieux à l'intérieur de garde-fous conçus : des sources de données approuvées, des seuils de confiance, des files de revue pour les extrants à faible confiance et des traces d'audit des invites, des sources et des actions.
- **La maturité de l'IA grandit par un usage courant gouverné** : Un usage immature de l'IA expérimente outil par outil sans règles partagées de données, sans mesures de qualité et sans responsable.
- Fermez le ticket seulement lorsqu'un contrôle nouveau correspond à l'objectif et que la preuve est écrite dans l'enregistrement.
