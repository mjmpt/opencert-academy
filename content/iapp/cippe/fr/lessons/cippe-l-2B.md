---
id: cippe-l-2B
exam: cippe
lang: fr
title: "Sécurité du traitement : l’article 32 en pratique"
summary: "Explique comment l’article 32 fixe une norme de sécurité fondée sur le risque, comment ses quatre facteurs légaux orientent le choix des mesures, et comment un responsable du traitement consigne et défend ces choix."
review:
  expert: { by: "Hermes French technical review AI", date: "2027-01-01" }
  second: { by: "Hermes French editorial review AI", date: "2027-01-01" }
status: published
---

:::brief Incident dans la salle serveurs de Marlow Logistics

Un mardi matin, l’équipe informatique de Marlow Logistics découvre une note de rançon sur le serveur de fichiers qui contient les scans de permis de conduire et les feuilles de tournée des livreurs. Une sauvegarde nocturne existe, mais sa clé de chiffrement était stockée sur le même serveur, et le dernier test de restauration remonte à un an. Avant la réunion du conseil d’administration, le directeur des opérations demande si l’article 32 a été respecté et quelles preuves montrent que les mesures étaient appropriées. La réponse ne peut pas être une liste de produits. Elle doit relier les données, les menaces et les décisions prises avant l’incident.

:::

## Ce que l’article 32 exige, et ce qu’il n’exige pas

L’article 32(1) du RGPD impose au responsable du traitement et au sous-traitant de mettre en place des garanties techniques et organisationnelles appropriées qui assurent un niveau de sécurité adapté au risque. Ce n’est pas une liste de contrôle figée. Le règlement n’oblige pas chaque organisation à acheter les mêmes outils ni à obtenir la même certification. Il fixe une norme d’adéquation et confie à l’organisation le soin de démontrer comment ses mesures la respectent.

Deux mots portent beaucoup de poids. « Appropriées » relie la mesure au risque. « Techniques et organisationnelles » signifie que la réponse n’est jamais uniquement logicielle. Le guide du CEPD pour les petites entreprises dit la même chose : les responsables du traitement et les sous-traitants doivent adapter leurs mesures aux circonstances, en tenant compte de la technologie actuelle et du risque pour les personnes. Une petite clinique et une banque nationale peuvent toutes deux être conformes tout en exploitant des programmes très différents.

L’article 32 s’impose aussi directement aux sous-traitants. Contrairement à certaines obligations qui pèsent uniquement sur le responsable du traitement, l’obligation de sécurité est rédigée pour les deux acteurs. Un sous-traitant qui héberge des données de paie doit mettre en œuvre ses propres mesures et aider le responsable du traitement à satisfaire l’article 32, une obligation renforcée par l’article 28(3)(c) et (f). L’article 32 met aussi en œuvre le principe d’intégrité et de confidentialité de l’article 5(1)(f) et côtoie l’obligation de l’article 24 d’assurer et de démontrer la conformité.

## Les quatre facteurs du calcul du risque

L’article 32(1) énumère les éléments de la décision. Lisez-les comme des questions :

1. État de l’art : que permettent les normes actuelles et la technologie disponible, et que considèrent comme référence les organisations comparables ?
2. Coûts de mise en œuvre : combien coûterait la mesure en argent, en temps et en perturbation ?
3. Nature, portée, contexte et finalités : quelles données sont concernées, en quelle quantité, dans quel cadre et pourquoi ?
4. Risque dont la probabilité et la gravité varient pour les droits et libertés des personnes : que pourrait-il mal se passer, quelle est la probabilité, et quel serait l’impact pour les personnes ?

Le quatrième facteur se réduit souvent à un score de risque informatique. L’article 32(2) précise les risques à peser : données détruites, perdues ou modifiées, ou divulguées ou consultées sans autorisation, que ce soit accidentellement ou illicitement, et que les données soient transmises, stockées ou traitées d’une autre manière. Une panne de disponibilité qui empêche des cliniciens d’accéder à un dossier patient est un défaut de sécurité même si aucun attaquant n’a lu le fichier.

Une comparaison travaillée montre comment les facteurs font varier la réponse. Une équipe marketing détient 40 000 adresses e-mail dans un outil de newsletter hébergé. Un hôpital détient 400 000 dossiers patients sur un système d’imagerie avec accès de support à distance. L’hôpital fait face à une gravité plus élevée parce que des données de santé et une disponibilité critique pour la sécurité sont en jeu ; il a donc besoin d’un niveau de référence plus élevé pour le contrôle d’accès, la surveillance, le chiffrement au repos et une restauration testée. L’équipe marketing a toujours besoin de contrôle d’accès, de correctifs et d’une sauvegarde, mais une revue par le conseil d’une panne de newsletter de 20 minutes serait du temps perdu. Consignez le raisonnement, pas seulement la conclusion.

## Les mesures citées par l’article 32

L’article 32(1) donne quatre exemples, présentés comme appropriés plutôt que comme obligatoires dans tous les cas :

- La pseudonymisation et le chiffrement des données à caractère personnel.
- La capacité d’assurer en permanence la confidentialité, l’intégrité, la disponibilité et la résilience des systèmes et services de traitement.
- La capacité de rétablir rapidement l’accès aux données à caractère personnel et leur disponibilité après un incident physique ou technique.
- Une procédure qui teste, évalue et analyse à intervalles réguliers l’efficacité des mesures techniques et organisationnelles.

La liste n’est pas exhaustive, et les termes « le cas échéant » gardent cette approche fondée sur le risque. Elle offre à un auditeur un cadre utile. Pour chaque exemple, demandez ce que fait l’organisation et comment elle sait que la mesure fonctionne. Un chiffrement au repos sans gestion des clés est une réponse partielle. Une sauvegarde sans test de restauration est un espoir, pas un contrôle. Les tests réguliers couvrent les tests d’intrusion, les exercices sur table, les exercices de restauration, les revues des accès et l’échantillonnage des contrôles.

L’article 32(3) ajoute un rôle limité pour les instruments externes : suivre un code de conduite approuvé au titre de l’article 40 ou détenir une certification approuvée au titre de l’article 42 peut servir d’élément pour montrer que l’article 32(1) est respecté. Un élément, pas un substitut. Un certificat encadré ne répond pas à un constat selon lequel la base de données de production partage un mot de passe administrateur.

L’article 32(4) concerne les personnes. Le responsable du traitement et le sous-traitant doivent prendre des mesures pour que toute personne agissant sous leur autorité et ayant accès aux données à caractère personnel ne les traite que sur instruction, sauf obligation contraire du droit de l’Union ou d’un État membre. Cela couvre le personnel, les contractants et les administrateurs temporaires. Le guide du CEPD recommande des identifiants uniques, une authentification forte, un accès limité aux besoins de chaque rôle, la suppression rapide des comptes des partants et des revues régulières des autorisations.

## Du principe à la preuve : un registre des décisions de sécurité

Un dossier défendable au titre de l’article 32 est court et précis. Pour une activité de traitement, notez le risque, la mesure, le responsable et la preuve. Le tableau ci-dessous montre le schéma pour les dossiers de chauffeurs de Marlow.

| Risque pour les personnes | Mesure retenue | Preuve conservée |
|---|---|---|
| Accès non autorisé aux scans de permis | Accès fondé sur les rôles, authentification forte, chiffrement au repos | Matrice des accès, journal de rotation des clés, revue trimestrielle |
| Perte des dossiers après rançongiciel | Sauvegarde chiffrée hors ligne, coffre de clés séparé | Rapport d’exercice de restauration avec date et durée |
| Réutilisation par le personnel de comptes administrateurs partagés | Comptes uniques, coffre d’accès privilégiés | Export de l’annuaire et approbations d’exceptions |
| Modification non détectée des feuilles de tournée | Surveillance de l’intégrité des fichiers et alertes de modification | Configuration des alertes et tickets échantillonnés |

La séquence qui rend le dossier crédible est la suivante :

1. Décrire le traitement et les catégories de données dans le registre de l’article 30.
2. Identifier les menaces pertinentes pour ces données, y compris la disponibilité et l’intégrité autant que la divulgation.
3. Choisir des mesures qui répondent aux risques les plus élevés et noter pourquoi les risques plus faibles acceptent un contrôle plus léger.
4. Consigner le responsable et la date de revue.
5. Tester la mesure et conserver le résultat.
6. Revoir la décision lorsque le traitement, le fournisseur ou la menace change.

Si le conseil demande si l’article 32 a été respecté, ce dossier permet au responsable de la protection des données de répondre avec des décisions et des résultats de tests. Sans lui, l’organisation ne peut décrire que des intentions.

## Les mesures organisationnelles comptent autant que les outils

Le guide du CEPD répartit ses conseils entre mesures organisationnelles et techniques. Le volet organisationnel comprend des sessions de sensibilisation pour le personnel qui manipule des données à caractère personnel, des procédures opérationnelles écrites tenues à jour, une politique de sécurité interne à force obligatoire, un schéma de classification de l’information, des clauses de confidentialité dans les contrats de travail et fournisseurs, et des audits de sécurité périodiques qui aboutissent à un plan d’action porté au niveau dirigeant. Aucune de ces mesures n’exige un budget important. Toutes sont fréquemment le contrôle qui défaillit lors d’un incident.

Les mesures techniques du même guide couvrent des postes de travail durcis, les correctifs, le verrouillage des sessions, les pare-feu, le contrôle des accès aux locaux, l’authentification multifacteur et des profils d’autorisation documentés. Le guide traite aussi la pseudonymisation, le chiffrement, l’anonymisation, le télétravail et le BYOD comme des situations exigeant des choix spécifiques. Les données pseudonymisées restent des données à caractère personnel et relèvent du RGPD. Des données correctement anonymisées n’en relèvent pas, mais l’organisation doit pouvoir montrer que la réidentification n’est pas raisonnablement probable.

:::warning Une liste de contrôle sans justification par le risque

Une organisation qui adopte chaque point d’une liste de contrôle de sécurité générique peut encore manquer à l’article 32 si les mesures ne correspondent pas à ses risques. La liste répond à la question de savoir si l’outil a été acheté, pas si le niveau de sécurité est approprié. Les auditeurs demandent pourquoi un contrôle existe, quel risque il traite et comment son efficacité est testée. Conservez la justification à côté du contrôle, et supprimez les contrôles qui ne répondent plus à un risque réel.

:::

:::exam-lens Ce que l’objectif 2B vous demande de distinguer

Évaluez chaque mesure au regard de l’article 32 : son adéquation au risque, l’état de l’art, les coûts de mise en œuvre, ainsi que la nature, la portée, le contexte et les finalités du traitement. Distinguez la norme fondée sur le risque d’une liste de contrôle figée : la question est de savoir si la mesure est appropriée au risque, à l’état de l’art et au coût, pas si un produit nommé est présent. Les confusions courantes consistent à traiter l’article 32 comme propre au responsable du traitement, à traiter un code de conduite ou une certification comme une preuve complète plutôt qu’un élément, et à lire « techniques et organisationnelles » comme « techniques seulement ». Testez tout outil universel contre les quatre facteurs de l’article 32(1).

:::

## Clôturer le ticket Marlow

La correction de Marlow n’est pas un achat unique. L’équipe restaure depuis une copie hors ligne, déplace les clés hors du serveur de fichiers, teste une restauration et consigne le résultat, supprime les comptes administrateurs partagés et ajoute les dossiers de chauffeurs à la prochaine revue des accès. Le conseil reçoit un dossier de décision d’une page : risques, mesures, preuves et lacune restante. C’est un niveau de sécurité approprié, et ce qu’un auditeur peut vérifier.
