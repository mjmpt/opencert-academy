---
id: cisa-l-4A5
exam: cisa
lang: fr
title: Évaluer les risques du Shadow IT et de l’informatique utilisateur
summary: Une équipe commerciale utilise un tableur infonuagique et un compte d’automatisation personnel pour calculer des
  rabais clients. Aucun responsable n’est désigné, mais les résultats sont importés dans la facturation.
---
:::brief Scénario opérationnel
Une équipe commerciale utilise un tableur infonuagique et un compte d’automatisation personnel pour calculer des rabais clients. Aucun responsable n’est désigné, mais les résultats sont importés dans la facturation.
:::

## Les outils informels peuvent devenir des systèmes essentiels

Le Shadow IT désigne la technologie acquise ou utilisée sans la surveillance habituelle de l’organisation. L’informatique utilisateur finale comprend les tableurs, bases de données, scripts et autres outils créés ou maintenus par le personnel métier. Ils répondent rapidement à de vrais besoins, mais peuvent traiter des données ou décisions importantes sans contrôles fiables.

Le tableur de l’équipe calcule les rabais clients et alimente la facturation. Une erreur de formule peut modifier les revenus ou montants facturés. Un lien de partage trop large peut exposer des renseignements clients. Un compte d’automatisation personnel peut cesser de fonctionner au départ de son propriétaire. L’audit évalue l’usage, les données, utilisateurs, dépendances et effets métier de l’outil.

:::brief Une formule change avant la clôture mensuelle
Un employé ajoute un nouveau palier de rabais juste avant la clôture de la facturation. Le changement n’est pas revu indépendamment et le fichier importé ne comporte aucun identifiant de version. L’auditeur détermine qui a autorisé la règle, si elle a été testée, comment les erreurs sont repérées et si la facturation peut retracer le calcul source.
:::

## Découvrir les outils autrement que par les inventaires

Une technologie non approuvée peut manquer au catalogue d’applications. La rechercher dans les achats et notes de frais, listes de comptes infonuagiques, découvertes réseau, journaux d’identité, flux de données, entretiens et signalements de contournements métier. Il faut repérer les outils pouvant affecter de façon importante les opérations ou l’information, sans interdire tout outil local.

Demander où le personnel stocke des données, automatise des tâches, crée des rapports et échange des fichiers. Remonter d’un résultat métier important à sa source. Si la facturation importe un fichier de rabais, déterminer quel processus et outil l’ont créé et qui peut en modifier la logique. Un contrôle en aval peut dépendre d’un tableur inconnu.

La découverte respecte la confidentialité et les autorisations. Employer des méthodes de surveillance approuvées. Éviter la collecte de renseignements personnels sans lien avec l’audit. Documenter la source et la fiabilité des données, car une facture infonuagique ou un journal réseau ne révèle pas forcément la fonction métier.

## Évaluer l’importance métier et les risques

Évaluer les effets d’un outil utilisateur sur les rapports financiers, décisions clients, opérations, confidentialité, sécurité et conformité. Examiner la sensibilité des données, le volume, la complexité, le nombre d’utilisateurs, le degré d’automatisation et la possibilité de reproduire les résultats. Un petit tableur est risqué s’il décide d’un paiement important ou d’un rapport réglementaire.

Déterminer si l’outil est une commodité ou un système de référence. Vérifier qui s’y fie et les conséquences de son indisponibilité ou d’une erreur. Si un tableur calcule les rabais, examiner si les modalités source sont à jour et si les résultats sont rapprochés aux accords clients approuvés.

Repérer la dépendance à une seule personne. Une base créée par un utilisateur peut avoir un seul mainteneur et des formules non documentées. En son absence, le personnel peut ne pas savoir corriger les erreurs ou récupérer les données. Désigner un responsable et conserver une documentation suffisante.

| Domaine de risque | Question d’audit | Preuve |
| --- | --- | --- |
| Responsabilité | Qui autorise l’usage et accepte le risque? | Attribution, approbation métier |
| Logique | Les formules et scripts sont-ils exacts et contrôlés? | Historique, revue indépendante, tests |
| Données | L’information est-elle classifiée et protégée? | Partage, liste d’accès, conservation |
| Résultats | Le système en aval valide-t-il les sorties? | Rapprochement, contrôles d’import, exceptions |
| Continuité | L’outil peut-il être soutenu et récupéré? | Documentation, sauvegardes, remplaçant |
| Changements | Les mises à jour importantes sont-elles revues avant usage? | Journal, approbation, validation |

## Concevoir des contrôles compensatoires

Remplacer un outil local par une application d’entreprise peut prendre du temps et coûter cher. La direction peut réduire le risque grâce à des contrôles compensatoires pendant l’étude d’une solution durable. Les contrôles doivent être proportionnés à l’impact et testables.

Pour un tableur essentiel, prévoir restriction d’accès, verrouillage des cellules de calcul, revue indépendante des formules, gestion de versions, validation des entrées, responsabilité documentée et rapprochement des sorties. Il doit être difficile de modifier la logique sans détection. Un mot de passe seul ne prouve pas l’exactitude et n’empêche pas un utilisateur autorisé de se tromper.

Pour les imports automatisés, valider la structure, la source, les totaux et la gestion des doublons. Limiter les personnes autorisées à soumettre des fichiers et approuver les exceptions. Conserver le calcul source et le résultat importé afin qu’un réviseur retrace la facturation. Pour un contrôle manuel, définir l’autorité, le moment, les preuves et le suivi.

## Évaluer l’accès et le traitement des données

Examiner les personnes ayant accès à l’outil, données, formules, scripts et sorties. Un paramètre de partage infonuagique peut donner accès hors de l’équipe prévue. Les comptes personnels empêchent parfois l’organisation de révoquer les accès ou de conserver les dossiers métier. Vérifier conformité des identités, partages et stockages aux exigences.

Vérifier si l’outil contient des données personnelles, financières ou confidentielles. Déterminer leur sauvegarde, conservation et suppression. Si elles sont copiées vers un compte personnel ou un service grand public, évaluer où elles sont traitées et qui peut les consulter.

## Tester la logique et les contrôles en aval

Sélectionner des calculs normaux, limites et exceptionnels. Refaire le calcul à partir des modalités approuvées. Comparer les résultats attendus aux sorties du tableur et examiner les modifications des formules ou scripts. Pour un outil automatisé, revoir les flux, erreurs et droits des comptes.

Suivre ensuite les sorties jusqu’à la facturation. Confirmer que le système destinataire valide champs, totaux, identité source et approbation. Si la facturation accepte tout fichier téléversé, une lacune de contrôle existe même si le tableur est exact aujourd’hui. Tester la détection des modifications et l’examen des exceptions.

Ne pas traiter chaque tableur comme non fiable. Le but est de comprendre le risque et les contrôles. Un outil maîtrisé, documenté et revu de façon indépendante peut convenir à un usage limité. La conclusion reflète les preuves, l’importance et la fonction métier.

## Examiner le calcul des rabais

L’auditeur obtient la politique actuelle et sélectionne des clients de l’import de facturation. Il suit les modalités dans les contrats source, recalcule les rabais et compare les résultats au tableur. Il examine les modifications de formules, les revues et la validation des totaux d’import.

L’outil n’a aucun responsable et utilise un compte d’automatisation personnel. L’équipe vérifie si l’organisation peut retirer les accès, récupérer le fichier et attribuer les actions automatisées. Elle évalue si une revue compensatoire temporaire peut réduire le risque pendant la planification d’une solution soutenue. Le rapport décrit l’exposition et les preuves, sans déclarer tout EUC inacceptable.

## Ce que cet objectif évalue

Rechercher la découverte, l’impact métier, la responsabilité, le contrôle de logique, la protection des données, la continuité et la validation en aval. La meilleure réponse évalue l’effet d’un outil informel sur un résultat métier et l’efficacité des protections compensatoires.

:::exam-lens Suivre la sortie de l’outil dans le processus métier
Choisir la réponse qui identifie l’outil, évalue sa logique et ses données et teste le contrôle dépendant de ses résultats. Une technologie non approuvée importe lorsqu’elle crée un risque important ou contourne une surveillance requise.
:::
