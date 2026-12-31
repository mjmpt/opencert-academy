---
id: cism-l-2.b2
exam: cism
lang: fr
title: Distinguer la responsabilité du risque de l’exploitation du contrôle
summary: Attribuer une responsabilité métier identifiable et séparer les décisions de risque, l’exécution des contrôles et la revue des preuves.
---

## Nommer le décideur

La responsabilité du risque correspond à la responsabilité des décisions relatives à l’exposition. La responsabilité de contrôle porte sur la conception, l’exploitation ou la maintenance d’une mesure de protection. La responsabilité des preuves concerne la production ou la conservation des dossiers qui montrent le fonctionnement de la mesure. Ces responsabilités sont liées, mais ne doivent pas être fondues dans une attribution vague.

Dans le cas de la base de données, l’ingénierie de sécurité peut maintenir les normes d’accès. L’équipe produit peut exploiter l’application et approuver les rôles utilisateur ordinaires. L’exploitation des bases de données peut gérer les autorisations techniques. Un dirigeant produit peut assumer les conséquences métier de l’exposition. Un auditeur ou évaluateur peut examiner les preuves. Si le dossier indique uniquement que « l’informatique est responsable de la sécurité de la base », personne ne sait qui accepte le risque ou doit corriger une défaillance opérationnelle.

Désignez un propriétaire du risque responsable pour chaque risque ou groupe de risques défini. Il doit comprendre le service, avoir l’autorité de choisir un traitement dans certaines limites et recevoir des rapports utiles. Il n’a pas à exécuter chaque contrôle. Les opérateurs ont besoin de responsabilités et de voies d’escalade claires. Un propriétaire du risque sans pouvoir de décision n’est qu’un titre, pas un contrôle de gouvernance.

## Séparer les niveaux de responsabilité

Un modèle pratique répond à quatre questions. Qui décide si l’entreprise peut accepter l’exposition ? Qui conçoit et maintient le contrôle ? Qui l’exécute au quotidien ? Qui vérifie l’exactitude du contrôle et des dossiers de risque ? Certaines organisations cumulent les rôles en raison de leur taille, mais elles repèrent les conflits et ajoutent des revues si nécessaire.

| Travail | Exemple de rôle | Limite de responsabilité |
| --- | --- | --- |
| Décision de risque | Dirigeant produit | Accepte ou oriente le traitement selon la délégation accordée |
| Conception du contrôle | Architecte sécurité | Recommande la mesure et documente l’intention de conception |
| Exploitation du contrôle | Administrateur de base de données | Applique les autorisations et consigne les changements |
| Validation des preuves | Évaluateur du contrôle ou réviseur indépendant | Teste le périmètre et les preuves d’exploitation |
| Processus métier | Propriétaire produit | Confirme les utilisateurs légitimes et l’impact sur le service |

Une personne peut parfois posséder à la fois le processus métier et la décision de risque. Cela ne rend pas automatiquement l’organisation incorrecte. Il faut prendre en compte l’impact, l’indépendance nécessaire et le mode de revue de la décision. Pour les actions sensibles ou à fort impact, une seconde approbation ou un contrôle indépendant peut convenir.

## Définir les responsabilités au bon niveau

La responsabilité correspond au périmètre du risque. Le propriétaire d’un système peut gérer une base de données précise. Le propriétaire métier contrôle le processus qui l’utilise. Un dirigeant peut posséder un risque d’entreprise qui traverse plusieurs services. Évitez d’attribuer un risque à un rôle qui ne peut influer sur ses causes ou ses conséquences.

Pour les contrôles partagés, désignez le propriétaire du contrôle et chaque opérateur participant. Un service d’identité central peut fournir l’authentification, les équipes produit définissent les rôles applicatifs et les responsables hiérarchiques approuvent les accès. L’énoncé du contrôle précise la partie exploitée par chaque propriétaire. Sinon, chaque équipe peut supposer que l’autre répond d’une défaillance dans le processus d’arrivée ou de départ d’un employé.

La responsabilité du risque doit survivre aux réorganisations. Rattachez les dossiers aux rôles et fonctions métier, avec un délégataire actuel désigné si nécessaire. Au départ d’un propriétaire, transmettez le risque à une autorité provisoire et mettez à jour le registre. Un nom sans rôle ni voie de succession peut rapidement devenir obsolète.

## Traiter les exceptions et les désaccords

Une exception est une décision d’exploiter un service hors d’une exigence approuvée selon des conditions définies. Elle indique le demandeur, le motif métier, le système touché, la lacune de contrôle, les mesures de protection, le risque résiduel, l’approbateur, la durée et le déclencheur de revue. L’opérateur du contrôle décrit la faisabilité. Le propriétaire du risque décide si l’exposition est acceptable dans le cadre de son autorité.

Si l’équipe produit et l’ingénierie de sécurité ne sont pas d’accord, commencez par établir les faits. L’exigence de contrôle manque-t-elle de clarté ? La conception actuelle échoue-t-elle ? L’exception proposée est-elle nécessaire à un processus métier ? Existe-t-il d’autres solutions ? La direction de la sécurité peut faciliter une comparaison structurée. Le propriétaire responsable prend la décision de risque ou l’escalade.

N’attribuez pas un risque à une boîte aux lettres commune, à un fournisseur ou à un comité sans rôle responsable clairement désigné. Un groupe peut conseiller ou approuver collectivement sous une gouvernance formelle. Les dossiers indiquent quand même qui a convoqué la décision, quelle autorité s’appliquait et comment les actions de suivi sont attribuées. « Le comité en est propriétaire » ne suffit pas si personne ne surveille l’exposition entre les réunions.

## Intégrer les preuves au modèle de responsabilité

Les propriétaires ont besoin d’information pour décider. Définissez les rapports et preuves qu’ils reçoivent, leur fréquence et les conditions d’escalade immédiate. Un propriétaire du risque ne devrait pas apprendre l’échec d’un contrôle lors de la seule revue annuelle. Le propriétaire du contrôle doit avoir assez d’autorité et de ressources pour corriger les lacunes. L’évaluateur a besoin d’un accès limité et sûr.

Le dossier du contrôle de base peut indiquer les preuves attendues de revue des accès, les journaux de changement, les approbations d’exception, les résultats des tests et l’état des corrections. Chaque source de preuve a un dépositaire et une durée de conservation. Si les preuves sont indisponibles, distinguez ce fait d’une défaillance de contrôle confirmée. Le propriétaire peut alors choisir un nouveau test, améliorer la collecte ou traiter l’incertitude comme un problème.

Vérifiez les responsabilités avec des échantillons. Choisissez une exception à haut risque et suivez-la de la demande à l’approbation, la mise en œuvre, la surveillance et la clôture. Vérifiez que le propriétaire désigné a compris l’exposition résiduelle. Confirmez que l’opérateur a appliqué la mesure et que les preuves ont été examinées. Un ticket fermé ne démontre pas à lui seul que la responsabilité du risque a fonctionné.

## Rendre les responsabilités visibles au quotidien

Les droits de décision apparaissent dans les flux de travail, pas seulement dans les documents de gouvernance. Les formulaires de demande orientent les exceptions selon le niveau de risque. Les procédures de changement exigent l’approbation métier correcte. Les tableaux de bord affichent les propriétaires responsables et les actions en retard. Les plans d’incident indiquent qui déclare la gravité et qui autorise la communication. Le flux conserve le motif de la décision.

Testez le modèle avec des situations réalistes. Que se passe-t-il si le propriétaire désigné est indisponible ? Si le risque traverse deux produits ? Si un prestataire externe exploite le contrôle ? Si le contrôle échoue en dehors des heures ouvrables ? Le modèle permet d’agir à temps tout en préservant l’autorité. Les délégations suppléantes ont un périmètre et une durée documentés.

N’utilisez pas une matrice RACI comme seule preuve de gouvernance opérationnelle. Elle peut clarifier les rôles, mais les équipes doivent la comprendre et la suivre. Interrogez les propriétaires, examinez les dossiers, observez les transmissions et testez les exceptions. Si la mise en œuvre diffère de la matrice, déterminez si le processus est mauvais, si la matrice est périmée ou si le comportement doit changer.

## Appliquer la perspective de l’examen

Lorsqu’un scénario confond l’opérateur d’un contrôle et la personne qui accepte le risque, séparez ces rôles. Identifiez le propriétaire métier autorisé, l’opérateur du contrôle et le réviseur des preuves. Un fournisseur peut exécuter une tâche de service, mais l’organisation garde un propriétaire interne de ses risques et obligations.

Une réponse solide nomme la responsabilité, définit les limites et donne au décideur accès aux preuves. Si le problème dépasse l’autorité ou concerne plusieurs unités métier, escaladez-le selon la voie de gouvernance établie. Ne corrigez pas une lacune de responsabilité en attribuant tous les risques à la sécurité.

:::brief Dossier d’exception
Le dirigeant produit est désigné propriétaire du risque. L’ingénierie de sécurité maintient la norme d’accès, l’exploitation des bases consigne les changements d’autorisation et un réviseur distinct échantillonne les exceptions. Le flux transmet les exceptions à fort impact au délégataire exécutif et consigne les dates de revue.
:::
