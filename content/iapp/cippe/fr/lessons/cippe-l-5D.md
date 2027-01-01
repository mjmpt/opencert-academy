---
id: cippe-l-5D
exam: cippe
lang: fr
title: "Informatique en nuage et chaînes de sous-traitants"
summary: "Explique les rôles de responsable du traitement et de sous-traitant dans les services en nuage, le contrat de l'article 28 et les règles sur les sous-traitants ultérieurs, les obligations de sécurité et de notification de violation au titre de l'article 32, les transferts internationaux de données en nuage et la cartographie des flux de données d'un fournisseur."
review:
  expert: { by: "Hermes French technical review AI", date: "2027-01-01" }
  second: { by: "Hermes French editorial review AI", date: "2027-01-01" }
status: published
---

:::brief La migration vers le nuage d'Elmsworth Health

Elmsworth Health exploite trois hôpitaux et migre son système de rendez-vous vers un fournisseur de logiciel en tant que service. Le fournisseur stocke les données dans un État membre, mais sa société mère aux États-Unis assure le support d'ingénierie et peut accéder à distance aux systèmes de production. Le fournisseur fait appel à trois sous-traitants ultérieurs pour les sauvegardes, la messagerie et l'analyse. L'équipe achats détient un certificat ISO 27001 et un contrat standard qui autorise les sous-traitants ultérieurs sans préavis. Le délégué à la protection des données (DPO) demande qui est responsable du traitement, quelles clauses de l'article 28 manquent et comment l'accès du support est couvert.

:::

## Les rôles dans un service en nuage

L'article 4, paragraphe 7 définit le responsable du traitement comme la partie qui détermine les finalités et les moyens du traitement, seule ou conjointement avec d'autres. L'article 4, paragraphe 8 définit le sous-traitant comme la partie qui traite des données à caractère personnel pour le compte du responsable du traitement. Dans un dispositif en nuage, les qualifications du contrat sont un point de départ, pas la réponse. Les lignes directrices 07/2020 du CEPD, qui expliquent les concepts de responsable du traitement et de sous-traitant au titre du RGPD, demandent d'examiner les décisions factuelles : qui choisit pourquoi les données sont traitées, et qui choisit comment.

Un fournisseur détient souvent plusieurs rôles. Il est sous-traitant pour le contenu du client qu'il héberge sur instructions. Il est responsable du traitement pour ses propres données de compte, de facturation, de prévention de la fraude et de télémétrie de service. Il peut être responsable conjoint avec le client pour une fonctionnalité où tous deux déterminent la finalité et les moyens. Au titre de l'article 28, paragraphe 10, un sous-traitant qui dépasse les instructions et détermine les finalités et les moyens d'une activité de traitement devient responsable du traitement pour cette activité.

Les modèles de service en nuage modifient la répartition technique, pas le critère juridique. Dans l'infrastructure en tant que service, le client contrôle généralement le système d'exploitation et l'application. Dans le logiciel en tant que service, le fournisseur contrôle une plus grande partie de la pile. Dans chaque modèle, consignez le rôle pour chaque ensemble de données et chaque finalité, car un contrat peut couvrir plusieurs activités de traitement avec des rôles différents.

## Ce que l'article 28 exige dans le contrat

L'article 28, paragraphe 1 exige que le responsable du traitement ne fasse appel qu'à des sous-traitants qui présentent des garanties suffisantes pour mettre en œuvre des mesures techniques et organisationnelles appropriées. L'article 28, paragraphe 3 exige un contrat écrit, y compris sous forme électronique, qui précise l'objet et la durée, la nature et la finalité du traitement, le type de données à caractère personnel et les catégories de personnes concernées, ainsi que les obligations et les droits du responsable du traitement.

Le même paragraphe énumère les clauses qui donnent sa substance au contrat. Le sous-traitant doit traiter les données uniquement sur instruction documentée du responsable du traitement, y compris pour les transferts vers des pays tiers. Il doit garantir la confidentialité des personnes autorisées. Il doit prendre toutes les mesures exigées par l'article 32. Il doit respecter les règles applicables au recours à un autre sous-traitant. Il doit aider le responsable du traitement à répondre aux demandes de droits des personnes concernées. Il doit aider à respecter les obligations des articles 32 à 36, qui couvrent la sécurité, la notification des violations, les analyses d'impact et la consultation préalable. À la fin du service, il doit supprimer ou renvoyer les données au choix du responsable du traitement et supprimer les copies existantes, sauf si la loi exige leur conservation. Il doit mettre à disposition les informations nécessaires pour démontrer la conformité et permettre les audits et inspections. Il doit aussi informer immédiatement le responsable du traitement si une instruction lui paraît enfreindre le RGPD.

Les paragraphes 6 à 8 de l'article 28 permettent au contrat d'utiliser des clauses contractuelles types adoptées par la Commission ou une autorité de contrôle. Ces clauses sont un modèle pour les obligations de l'article 28, pas un substitut à la vérification du fonctionnement réel du service.

## Sous-traitants ultérieurs et chaîne de responsabilité

L'article 28, paragraphe 2 interdit à un sous-traitant de faire appel à un autre sous-traitant sans autorisation écrite préalable, spécifique ou générale, du responsable du traitement. Lorsque l'autorisation est générale, le sous-traitant doit informer le responsable du traitement de toute modification prévue qui ajoute ou remplace un sous-traitant ultérieur, en lui donnant la possibilité de s'y opposer. L'article 28, paragraphe 4 exige que les mêmes obligations de protection des données s'imposent au sous-traitant ultérieur par contrat. Il maintient aussi le sous-traitant initial entièrement responsable envers le responsable du traitement de l'exécution du sous-traitant ultérieur.

Cette règle de responsabilité explique pourquoi une liste de sous-traitants ultérieurs est un document vivant. Un fournisseur qui ajoute des sous-traitants ultérieurs d'analyse ou de support sans préavis peut modifier le profil de risque du service, les lieux d'accès aux données et l'analyse des transferts. La bonne pratique consiste à exiger une liste à jour, un délai de préavis en cas de changement, un droit d'opposition et de sortie, et une clause imposant les mêmes obligations qui reprend les clauses de l'article 28. Si un sous-traitant ultérieur se trouve dans un pays tiers, il a aussi besoin d'un mécanisme de transfert, et le responsable du traitement doit le voir.

## Sécurité et gestion des violations

L'article 32 s'applique au responsable du traitement comme au sous-traitant. Le niveau de sécurité dépend de l'état de l'art, du coût des mesures, de la nature et de la portée du traitement, de son contexte et de ses finalités, et du risque pour les personnes concernées. Les deux parties doivent mettre en œuvre des mesures techniques et organisationnelles appropriées pour atteindre ce niveau. L'article cite la pseudonymisation et le chiffrement, la capacité à garantir de façon permanente la confidentialité, l'intégrité, la disponibilité et la résilience, la capacité à rétablir l'accès après un incident, et un processus de test et d'évaluation réguliers des mesures.

Le guide du CEPD pour les petites entreprises ajoute que les responsables du traitement et les sous-traitants doivent adapter les mesures au contexte. Un fournisseur de sauvegardes pour un hôpital a besoin de contrôles différents de ceux d'un outil de newsletter. Le contrat doit préciser qui fait quoi : contrôle des accès, journalisation, gestion des vulnérabilités, gestion des clés de chiffrement, restauration des sauvegardes et communication des incidents.

L'article 33, paragraphe 2 donne au sous-traitant une obligation spécifique : dès qu'il prend connaissance d'une violation de données à caractère personnel, il doit en informer le responsable du traitement sans délai. Le responsable du traitement décide ensuite s'il notifie l'autorité de contrôle, dans les 72 heures lorsque c'est possible et sauf si la violation est peu susceptible d'engendrer un risque, et s'il communique avec les personnes concernées au titre de l'article 34. Le contrat doit définir le canal de notification, le contenu de la notification et l'aide que le sous-traitant apportera.

## Transferts dans un dispositif en nuage

Le chapitre V du RGPD s'applique à tout transfert de données à caractère personnel en cours de traitement vers un pays tiers ou une organisation internationale. Un transfert n'est pas seulement une copie d'une base de données envoyée à l'étranger. L'accès à distance depuis un pays tiers à des données conservées dans l'UE peut constituer un transfert, question que le CEPD traite dans ses lignes directrices 05/2021 sur l'articulation entre l'article 3 et le chapitre V.

Les outils de transfert sont superposés. L'article 45 autorise un transfert lorsque la Commission a décidé qu'un pays tiers, un territoire ou un secteur assure un niveau de protection adéquat. L'article 46 autorise un transfert avec des garanties appropriées et des droits et voies de recours exécutoires pour les personnes concernées, y compris des clauses contractuelles types de protection des données et des règles d'entreprise contraignantes. Les dérogations de l'article 49 s'appliquent à des situations spécifiques et ne sont pas conçues pour des transferts courants et répétitifs. Le guide du CEPD pour les petites entreprises décrit les trois voies : transferts sur la base d'une décision d'adéquation, de garanties appropriées ou de dérogations.

Pour les services en nuage, l'analyse doit couvrir les lieux de stockage, l'accès du support, les sous-traitants ultérieurs et les transferts ultérieurs. Lorsque les garanties dépendent du droit du pays de destination, les recommandations 01/2020 du CEPD sur les mesures qui complètent les outils de transfert demandent une évaluation du droit du pays tiers et, si nécessaire, des mesures supplémentaires. Un chiffrement fort avec des clés conservées dans l'UE peut faire partie de cette analyse ; ce n'est pas une réponse universelle pour des données qui doivent rester lisibles pendant le traitement.

## Lire les conditions du fournisseur

Le tableau répertorie les clauses à vérifier dans un contrat de service en nuage et les signaux d'alerte qui appellent une question complémentaire.

| Clause | À vérifier | Signal d'alerte |
|---|---|---|
| Rôle | Quelle partie détermine la finalité et les moyens pour chaque ensemble de données | Le contrat qualifie le fournisseur de sous-traitant pour tout |
| Sous-traitants ultérieurs | Liste à jour, préavis de changement, droit d'opposition, clause imposant les mêmes obligations | Autorisation générale sans préavis ni liste |
| Localisation | Stockage, sauvegardes, accès du support et pays d'accès à distance | Région indiquée seulement pour le stockage principal |
| Sécurité | Mesures de l'article 32, tests, gestion des clés, journalisation | Certificat seul, sans description des contrôles |
| Violation | Notification au responsable du traitement sans délai, contenu, coopération | Notification dans un long délai fixe ou seulement après évaluation |
| Suppression | Renvoi ou suppression à la fin, sauvegardes et copies | Données conservées pour l'analyse du fournisseur |
| Audit | Informations, audits et inspections, rapports | Aucun droit d'audit au-delà d'un certificat public |
| Transferts | Mécanisme pour chaque accès depuis un pays tiers, clauses de transfert ultérieur | Clauses types signées mais sans analyse des transferts |

## Cartographier les flux de données d'Elmsworth Health

1. Lister chaque ensemble de données du service : dossiers patients, historique des rendez-vous, tickets de support, journaux, sauvegardes et contacts de facturation. Nommer la finalité de chacun.
2. Attribuer le rôle pour chaque finalité. Elmsworth Health est responsable du traitement pour les dossiers patients ; le fournisseur est sous-traitant pour l'hébergement et responsable du traitement pour sa propre facturation et sa télémétrie de service.
3. Lister les sous-traitants ultérieurs, leurs fonctions et leurs pays. Vérifier que le contrat les autorise et prévoit un préavis en cas de changement.
4. Comparer le contrat avec l'article 28, paragraphe 3. Ajouter toute clause manquante sur les instructions, la confidentialité, la sécurité, l'aide aux droits, le support en cas de violation, la suppression, l'audit ou le transfert.
5. Vérifier le mécanisme de transfert pour le stockage, les sauvegardes, l'accès du support et chaque sous-traitant ultérieur. Documenter l'évaluation et toute mesure supplémentaire.
6. Vérifier les clauses de sécurité et de violation au regard de l'article 32 et de l'article 33, paragraphe 2. Confirmer qui surveille, qui notifie et à quelle vitesse.
7. Planifier la sortie : format de renvoi, suppression des copies principales et de sauvegarde, accompagnement de la transition et preuve de la suppression.
8. Fixer les déclencheurs de revue : nouveau sous-traitant ultérieur, nouveau pays, nouvelle catégorie de données, nouvelle fonctionnalité qui change le rôle.

## Rôle, contrat et transfert sont des tests distincts

:::predict Un fournisseur en nuage fait appel à un sous-traitant ultérieur dans un pays tiers, et ce sous-traitant perd une bande de sauvegarde. Le fournisseur indique à l'hôpital que le sous-traitant ultérieur est responsable et que l'hôpital doit le poursuivre. Est-ce exact ?

Non. L'article 28, paragraphe 4 exige que le fournisseur impose les mêmes obligations au sous-traitant ultérieur, et il maintient le fournisseur entièrement responsable envers le responsable du traitement de l'exécution du sous-traitant ultérieur. L'hôpital peut se tourner vers le fournisseur. L'hôpital conserve ses propres obligations : il lui fallait un mécanisme de transfert licite pour l'accès depuis le pays tiers, et il aurait dû autoriser le sous-traitant ultérieur ou recevoir un préavis correct du changement.

:::

:::warning Un certificat ne clôt pas le dossier

Un certificat ISO 27001 ou une déclaration du fournisseur selon laquelle il est conforme au RGPD est la preuve d'un système de gestion ou d'une position, pas la preuve que ce traitement est licite. Le responsable du traitement a encore besoin d'un contrat de l'article 28 contenant les clauses requises, d'une évaluation des rôles pour chaque ensemble de données, d'une analyse des transferts pour chaque accès depuis un pays tiers et d'une trace des mesures de sécurité. Classez le certificat comme un élément parmi d'autres et répondez séparément aux questions de l'article 28.

:::

:::exam-lens Séparer le rôle, le contrat et le transfert

Cet objectif vous demande de séparer trois tests. Rôle : qui détermine la finalité et les moyens pour cet ensemble de données, et un sous-traitant peut-il devenir responsable du traitement en dépassant les instructions ? Contrat : l'écrit de l'article 28, paragraphe 3 contient-il les clauses obligatoires, et comment les sous-traitants ultérieurs sont-ils autorisés, informés et liés ? Transfert : chaque stockage ou accès dans un pays tiers dispose-t-il d'une voie au titre des articles 45, 46 ou 49, et le contrat la couvre-t-il ? Les confusions courantes consistent à traiter la qualification du contrat comme décisive, à supposer que la faute d'un sous-traitant ultérieur met fin à la responsabilité du fournisseur, à traiter un certificat comme une conformité et à ignorer l'accès à distance du support depuis un pays tiers. Dans un scénario, cartographiez le flux de données, puis appliquez chaque test au maillon qu'il régit.

:::
