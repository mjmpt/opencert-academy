---
id: itil-l-1.5b
exam: itil5f
lang: fr
title: "Clients, utilisateurs, parrains et partenaires"
summary: "Distinguez client, utilisateur, parrain et partenaire dans les décisions de relation de service."
---

## Scénario

Une université introduit un service de calcul pour la recherche, utilisé par des doctorants, acheté par les budgets des facultés, parrainé par le vice-président délégué et exploité avec un partenaire cloud externe. Un changement de quota de stockage ravit le parrain, irrite les utilisateurs intensifs et enfreint une clause de support du partenaire que personne n'a lue à voix haute. Le responsable de service doit séparer qui paie, qui utilise, qui décide et qui approvisionne, car la revue d'incident continue de mélanger ces voix en une réunion irritée sans décision responsable.

## Ce qu'il faut savoir

### Client, utilisateur et parrain jouent des rôles différents

L'utilisateur consomme le service directement et en éprouve la qualité au niveau de la tâche. Le client est l'organisation ou le groupe qui sélectionne et finance le service et qui juge la valeur au niveau budgétaire. Le parrain défend l'investissement et porte la responsabilité organisationnelle de la décision d'aller de l'avant. Une personne peut tenir les trois rôles dans un petit contexte, mais les grandes organisations les séparent, et les scénarios d'examen exploitent délibérément cette séparation.

Demandez quel jugement le scénario décrit. Une plainte d'utilisateur sur la rapidité et une préoccupation du client sur le coût total peuvent être toutes deux valides tout en pointant vers des actions différentes.

### Partenaires et approvisionneurs soutiennent selon des termes différents

Un approvisionneur fournit des biens ou des services selon un contrat avec des livrables définis. Un partenaire travaille dans une relation collaborative plus proche vers un résultat partagé, souvent avec une planification conjointe et un risque partagé. La distinction affecte l'escalade, la transparence et les droits de changement. Traiter un partenaire comme un approvisionneur distant perd la résolution conjointe de problèmes, tandis que traiter un approvisionneur comme un partenaire peut créer des engagements que personne n'a financés.

Lisez le langage contractuel du scénario pour y trouver des indices. Des livrables définis et des pénalités signalent des termes d'approvisionneur. Des objectifs conjoints et une planification partagée signalent des termes de partenaire. La bonne action suit le type de relation réel.

### L'accent mis sur les rôles change au fil du cycle de vie

Les mêmes personnes tiennent les rôles de parrain, de client et d'utilisateur, mais l'accent change dans le temps. Pendant l'investissement, le parrain et le client dominent les décisions de financement et d'exigences. Pendant l'exploitation, les utilisateurs dominent par l'expérience, l'adoption et le retour. Les partenaires et les approvisionneurs siègent dans leurs propres positions contractuelles tout au long. La gestion des relations adapte ses forums et ses mesures à l'accent actuel au lieu de traiter la relation comme fixée à la date de signature.

Associez le rôle dominant à l'étape du cycle de vie. Les questions de financement appartiennent aux parrains, les questions de valeur quotidienne appartiennent aux utilisateurs.

### L'influence d'achat n'est pas l'expérience d'usage

Les parrains et les clients façonnent la demande, le financement et les critères d'acceptation. Les utilisateurs façonnent la valeur par la pratique quotidienne et le retour. Une décision qui plaît au parrain tout en brisant les tâches des utilisateurs resurgira plus tard sous forme de contournements, d'achats cachés ou d'une faible adoption. La gestion des relations collecte donc les preuves des deux niveaux et rend les arbitrages explicites lorsqu'ils sont en conflit, au lieu de laisser le détenteur de budget le plus bruyant régler les questions d'expérience.

Lorsque la satisfaction du parrain et l'expérience de l'utilisateur entrent en conflit, cherchez l'option qui fait remonter les deux mesures et attribue l'arbitrage au responsable. Passer les utilisateurs sous silence en douceur accumule un échec d'adoption.

La vérification exige une observation nouvelle, et non le souvenir du changement qui vient d'être fait. Rouvrez l'enregistrement du ticket pour l'enregistrement des parties prenantes du calcul pour la recherche et comparez, dans les mêmes champs, la valeur avant, l'action menée et la valeur après. Vérifiez aussi la persistance, et pas seulement le résultat immédiat : un paramètre enregistré au mauvais endroit, un rôle attribué au mauvais groupe ou un document lié au mauvais enregistrement de service passera un examen rapide et échouera au prochain audit ou au prochain incident. Regardez aussi les éléments voisins. Si un enregistrement fournisseur a changé, confirmez que l'enregistrement du consommateur de service pointe toujours vers le contrat en vigueur. Si une carte de flux de valeur a changé, confirmez que le responsable et les nombres d'étapes actuels correspondent toujours au tableau de l'équipe. Si un guide de pratique a été mis à jour, confirmez que la procédure locale pointe vers la nouvelle version, et non vers une copie téléchargée que plus personne ne possède. Enregistrez la source exacte consultée, la date et le champ qui a prouvé le succès, afin qu'un relecteur puisse répéter le contrôle sans vous demander de vous reconnecter. Cette habitude transforme une réponse plausible en preuve, et c'est la preuve que récompensent les options d'examen lorsque deux choix semblent utiles mais qu'un seul correspond à l'objectif, au périmètre et à la contrainte énoncés.

## Comment cela fonctionne en pratique

Préparez l'enregistrement de décision des parties prenantes pour le changement de quota de stockage, afin que chaque rôle parle en son propre nom.

1. Enregistrez l'impact sur les utilisateurs en termes de tâche, avec les groupes touchés et le comportement de contournement.
2. Enregistrez l'effet sur le coût du client et la justification du parrain en termes budgétaires.
3. Énoncez la clause du partenaire touchée par le changement et le consentement ou l'avis qu'elle exige.
4. Attribuez la décision d'arbitrage au responsable de service nommé, avec la visibilité du parrain.
5. Choisissez des mesures d'atténuation pour les utilisateurs avant la date du changement, et non après le pic des plaintes.
6. Publiez l'enregistrement afin que les revues ultérieures voient quel jugement de rôle a motivé la décision.

```text
users: doctoral candidates, task impact listed
customer: faculties, cost effect listed
sponsor: deputy vice chancellor, rationale recorded
partner: cloud provider, clause checked
decision owner: research service owner
```

L'enregistrement empêche le mélange des rôles pendant une revue tendue. La satisfaction du parrain reste une preuve réelle, mais elle ne peut pas annuler l'échec de tâche des utilisateurs par son volume. Les termes du partenaire sont lus avant que les engagements ne durcissent. Le responsable peut maintenant arbitrer ouvertement et financer l'atténuation pendant que les utilisateurs font encore confiance au service.

| Rôle | Juge selon | Droit de décision typique |
|---|---|---|
| Utilisateur | Réussite de la tâche et expérience | Signale, adopte, contourne |
| Client | Valeur du résultat face au coût | Sélectionne et finance le service |
| Parrain | Adéquation stratégique et responsabilité | Défend l'investissement |
| Partenaire | Termes du résultat conjoint | Consentement selon les termes du partenariat |

## Pièges courants

- **Laisser le payeur parler au nom des utilisateurs.** L'approbation budgétaire ne prouve pas la réussite quotidienne des tâches.
- **Laisser les utilisateurs fixer seuls les arbitrages budgétaires.** L'expérience compte, mais les choix de financement appartiennent aux rôles clients.
- **Ignorer les clauses du partenaire.** Les termes collaboratifs contiennent toujours des règles contraignantes d'avis et de consentement.
- **Fusionner parrain et responsable.** Le parrainage finance la décision, tandis que le responsable de service porte le risque opérationnel.
- **Cacher les conflits.** Les arbitrages non enregistrés reviennent plus tard comme un échec d'adoption et des dépenses cachées.

## Points clés de l'examen

- Séparez utilisateur, client, parrain et approvisionneur ou partenaire avant de peser les preuves.
- Associez chaque jugement du scénario au rôle autorisé à le porter.
- Faites remonter explicitement les conflits entre parrain et utilisateurs et attribuez le responsable de l'arbitrage.
- Vérifiez les termes de partenariat ou d'approvisionnement avant de promettre des dates de changement.

## Résumé

- l'enregistrement des parties prenantes du calcul pour la recherche Partez du résultat énoncé, nommez le responsable et vérifiez l'enregistrement qui prouve le résultat.
- **Client, utilisateur et parrain jouent des rôles différents** : L'utilisateur consomme le service directement et en éprouve la qualité au niveau de la tâche.
- **Partenaires et approvisionneurs soutiennent selon des termes différents** : Un approvisionneur fournit des biens ou des services selon un contrat avec des livrables définis.
- **L'accent mis sur les rôles change au fil du cycle de vie** : Les mêmes personnes tiennent les rôles de parrain, de client et d'utilisateur, mais l'accent change dans le temps.
- **L'influence d'achat n'est pas l'expérience d'usage** : Les parrains et les clients façonnent la demande, le financement et les critères d'acceptation.
- Fermez le ticket seulement lorsqu'un contrôle nouveau correspond à l'objectif et que la preuve est écrite dans l'enregistrement.
