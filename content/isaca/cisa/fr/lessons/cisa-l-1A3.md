---
id: cisa-l-1A3
exam: cisa
lang: fr
title: Construire un plan d'audit fondé sur le risque et les éléments probants
summary: Une coopérative de crédit dispose de peu d'heures d'audit, vient de lancer un service d'ouverture de compte en ligne
  et doit revoir un ancien système de rapports. La responsable doit choisir les travaux prioritaires et justifier ce choix.
---
:::brief Scénario opérationnel
Une coopérative de crédit dispose de peu d'heures d'audit, vient de lancer un service d'ouverture de compte en ligne et doit revoir un ancien système de rapports. La responsable d'audit doit décider quel sujet examiner en premier et expliquer pourquoi ces travaux sont utiles.
:::

## Pourquoi le risque oriente le plan d'audit

Un plan d'audit est un choix raisonné sur l'emploi de ressources d'assurance limitées. Un calendrier qui répète celui de l'année précédente peut manquer un nouveau service, un changement majeur ou une menace émergente. La planification fondée sur le risque part des objectifs de l'organisation et examine comment la technologie pourrait empêcher leur réalisation. Elle tient ensuite compte des éléments disponibles, des contrôles, des constats antérieurs et du coût d'un retard.

Le risque ne se limite pas à une vulnérabilité de sécurité. Il comprend la possibilité qu'un processus échoue, que les informations soient inexactes, qu'une obligation ne soit pas respectée ou qu'un service ne réponde plus aux besoins. Un système techniquement sécurisé peut produire des rapports financiers erronés. Un processus maîtrisé peut devenir risqué après une fusion qui modifie les chemins d'accès et les responsabilités. Le plan doit considérer les conséquences métier, pas seulement l'étiquette technologique.

Dans la coopérative, le nouveau service traite des données d'identité et influe sur l'accueil des clients. L'ancien système de rapports peut aussi être important si les dirigeants utilisent ses chiffres pour des décisions financières ou réglementaires. La responsable doit comparer l'exposition et l'incertitude des deux sujets. Il ne faut pas placer automatiquement la technologie récente avant l'ancienne.

:::brief Comparer le service nouveau et le rapport ancien
Le service de compte en ligne vient d'être lancé et dépend d'un composant d'identité fourni par un tiers. La direction affirme que les tests de mise en production ont réussi, mais l'équipe n'a pas examiné le modèle d'accès du fournisseur ni le traitement des écarts d'identité. Le système de rapports est ancien, mais la finance rapproche ses résultats et aucun changement important n'a eu lieu cette année. Un plan fondé sur le risque peut donner la priorité au nouveau service parce que des contrôles et dépendances importants n'ont pas été vérifiés. Il doit expliquer le report du système de rapports et préciser quel événement déclencherait un examen anticipé.
:::

## Définir le périmètre de planification

Avant de classer les travaux, identifiez les systèmes, processus, sites, fournisseurs et informations qui soutiennent les objectifs importants. Consultez la stratégie métier, l'inventaire des systèmes, les cartes d'architecture, le registre des risques, les incidents, les projets, les fournisseurs, les constats antérieurs, les obligations et les responsables. Aucune source n'est complète. L'inventaire peut ignorer les feuilles de calcul gérées par des employés. Le registre des risques peut ne pas refléter une réorganisation récente.

Définissez l'horizon de planification et recueillez les faits sur les changements. Un nouveau service, une acquisition, une migration cloud, un correctif majeur, un changement de direction, une nouvelle loi ou un incident non résolu peuvent modifier le risque. Un contrôle efficace l'année passée peut ne pas couvrir une nouvelle intégration. Un processus auparavant géré par une équipe centrale peut désormais dépendre d'administrateurs locaux. Le plan doit décrire l'environnement actuel et rendre visibles les hypothèses incertaines.

L'univers d'audit est un modèle, pas un résultat d'assurance. La présence d'un système dans une liste ne prouve ni son existence telle que décrite, ni la compréhension de ses risques par le propriétaire. Pendant la planification, validez les entrées importantes avec plusieurs sources. Pour une plateforme de comptes critique, comparez le schéma d'architecture aux contrats d'achat, à la configuration du fournisseur d'identité et à un entretien avec le responsable de service. Un écart peut modifier le périmètre et la priorité.

## Évaluer le risque avec le contexte et les éléments disponibles

NIST SP 800-30 présente l'évaluation du risque comme un moyen de fournir aux dirigeants les informations nécessaires pour choisir une réponse aux risques identifiés. L'audit peut utiliser cette démarche pour organiser son plan tout en distinguant les décisions de gestion de l'évaluation indépendante. La direction est propriétaire du risque métier et décide de sa réponse. L'audit évalue si le processus et les contrôles conviennent et si l'exposition résiduelle est comprise.

Pour chaque mission possible, considérez l'impact métier d'un échec, la vraisemblance de l'événement, les contrôles existants, les changements d'environnement et l'incertitude restante. Selon le cas, incluez les effets financiers, l'interruption de service, l'atteinte à la vie privée, les décisions erronées, les conséquences contractuelles et l'exposition réglementaire. N'attribuez pas de score numérique sans méthode définie et reproductible. Un chiffre faussement précis peut masquer des hypothèses fragiles.

Les sources n'ont pas toutes la même force. Un dossier d'incident récent montre un échec avéré. Une modification de conception peut révéler une faiblesse avant tout incident. La préoccupation d'un responsable peut suggérer une piste, mais doit être corroborée. Un audit précédent sans constat est pertinent, sans garantir l'efficacité actuelle. Demandez si le système, les menaces, les propriétaires ou les critères ont changé depuis les travaux précédents.

La responsable doit consigner les raisons de la priorité. Par exemple, le service est nouveau, le fournisseur exploite le composant d'identité, une discordance peut ouvrir un compte incorrectement et le flux d'exception n'a pas fait l'objet d'un examen indépendant. Cette justification est plus utile que la simple mention « risque élevé ». Elle permet de contester les hypothèses et de mettre à jour le plan lorsque les faits évoluent.

## Hiérarchiser sans transformer le plan en concours de scores

Une liste classée facilite la comparaison, mais un score ne doit pas décider seul. Deux missions peuvent avoir le même résultat numérique alors que l'une répond à une obligation et l'autre à une amélioration facultative. Un événement peu vraisemblable peut mériter une attention si son impact serait grave. Un service critique peut disposer de contrôles solides et d'une surveillance mature. Cela réduit le risque résiduel, sans supprimer le besoin de supervision.

| Dimension | Question de planification | Exemple d'élément |
| --- | --- | --- |
| Effet sur les objectifs | Quel service, décision ou engagement dépend du sujet? | Cartes de service, rapports financiers, analyse d'impact |
| Changements et exposition | Qu'est-ce qui a changé et qui peut accéder au système? | Dossiers de projet, chemins d'accès, dépendances fournisseur |
| Incertitude sur les contrôles | Quelle preuve montre que les contrôles sont adaptés et fonctionnent? | Constats précédents, surveillance, exceptions, tests indépendants |
| Calendrier et contraintes | Quand peut-on intervenir et quel événement rend le délai coûteux? | Mise en production, renouvellement contractuel, traitement saisonnier |

La direction d'audit doit aussi examiner la couverture globale. Revoir sans cesse les systèmes faciles d'accès peut laisser de côté les sujets complexes. Un plan équilibré peut combiner un examen approfondi d'un service risqué, un travail ciblé sur un problème connu et un échantillon plus réduit de sujets moins prioritaires. L'objectif est une couverture justifiée, pas le même nombre d'heures pour chaque système.

## Définir le périmètre de la mission retenue

Après la sélection, définissez un périmètre qui répond à la préoccupation de planification. Pour le service de comptes, le sujet n'est pas simplement « sécurité bancaire en ligne ». Il peut s'agir de vérifier les contrôles d'identité lors de l'ouverture, les accès privilégiés du fournisseur et le traitement des exceptions. Précisez les systèmes et fournisseurs inclus, la période, les lieux ou segments clients exclus et les critères applicables.

Transformez la préoccupation en objectifs d'audit. « Vérifier que les discordances d'identité sont résolues avant l'activation du compte » est vérifiable. La phrase indique une population, un point de décision et des éléments à examiner. « S'assurer que l'accueil est sécurisé » est trop général et ne définit pas la réussite.

Planifiez des procédures capables de répondre à chaque objectif. Inspectez la configuration et les enregistrements d'accès. Suivez un échantillon depuis la demande client jusqu'à la décision d'activation. Comparez les exceptions aux justificatifs. Interrogez l'opérateur sur les dérogations puis confirmez ses explications avec les journaux ou l'historique du flux. Si le propriétaire ne fournit pas une population fiable, définissez comment en établir l'exhaustivité avant l'échantillonnage.

Estimez les compétences, le temps et les accès nécessaires. Un composant géré par un fournisseur peut nécessiter un droit contractuel ou un rapport d'audit. Une intégration d'identité complexe peut exiger un spécialiste technique. Si les éléments nécessaires sont inaccessibles, consignez tôt la contrainte et cherchez une procédure alternative. Ne promettez pas une assurance que les éléments disponibles ne peuvent étayer.

## Mettre à jour le plan lorsque le risque change

Un plan annuel n'est pas figé. Un nouvel incident, une acquisition urgente, une migration majeure ou une nouvelle exigence peut justifier de réordonner les travaux approuvés. Un suivi peut être nécessaire lorsqu'un constat important reste ouvert. Documentez les changements afin que les responsables comprennent pourquoi un travail a été ajouté, reporté ou réduit.

Utilisez des déclencheurs concrets. Si le contrat du fournisseur d'identité change ou si un incident d'accès grave survient, réexaminez le service de comptes. Si le système de rapports est migré, l'ancien faible niveau de changement ne s'applique plus. Si une autorité modifie une exigence, vérifiez l'effet sur les critères et la période de l'audit.

Consignez les reports, leurs raisons et leurs responsables. « Reporté faute de capacité » ne suffit pas. Précisez le risque accepté par l'organisation, la personne qui a approuvé le report, la surveillance restante et la condition de réexamen. L'audit présente l'exposition et les options. Il ne doit pas supposer silencieusement que la direction a accepté le risque.

## Documenter la décision de planification

Pour chaque mission envisagée, conservez une note concise sur l'objectif, la préoccupation de risque, les sources, la justification du classement, les travaux antérieurs, le périmètre, les destinataires, les compétences, le calendrier, les dépendances et les limites. Reliez la proposition aux objectifs de l'organisation. Cette trace aide la direction à comprendre le plan et à réagir lorsque les priorités changent.

Le plan alimente la gouvernance, mais ne la remplace pas. Les dirigeants déterminent les ressources disponibles et le niveau de risque acceptable. La direction d'audit explique ce que le plan couvre et où subsistent des lacunes. Si le conseil approuve un plan qui omet un sujet important, la lacune doit rester visible. La longueur du plan et le nombre de revues programmées ne prouvent pas son exhaustivité.

## Ce que cet objectif évalue

Dans un scénario, distinguez la priorité fondée sur le risque de la récence ou de la facilité. Identifiez l'objectif métier, le changement significatif, l'incertitude des contrôles et les éléments qui étayent la préoccupation. Choisissez ensuite un périmètre et des procédures capables de répondre à une question précise. Une bonne planification rend visibles les hypothèses, les reports et les limites des éléments. Elle ne confond pas l'acceptation du risque par la direction avec la conclusion de l'audit.

:::exam-lens Choisir les travaux qui réduisent une incertitude importante
Privilégiez un plan fondé sur des faits actuels et les conséquences pour l'organisation. La priorité n'est pas toujours la technologie la plus récente ni le système au nom le plus inquiétant. Recherchez un objectif important, une exposition plausible et un contrôle pour lequel un travail indépendant peut produire des éléments utiles.
:::
