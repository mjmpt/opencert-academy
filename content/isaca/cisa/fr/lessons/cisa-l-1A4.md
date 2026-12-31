---
id: cisa-l-1A4
exam: cisa
lang: fr
title: Évaluer les contrôles selon leur objectif, portée et dépendances
summary: Un prêteur en ligne s’appuie sur des règles automatisées d’admissibilité, une file manuelle d’exceptions et un rapprochement
  nocturne. L’équipe d’audit doit déterminer ce que chaque contrôle cherche à prévenir ou détecter, et si les contrôles fonctionnent
  ensemble.
---
:::brief Scénario opérationnel
Un prêteur en ligne s’appuie sur des règles automatisées d’admissibilité, une file manuelle d’exceptions et un rapprochement nocturne. L’équipe d’audit doit déterminer ce que chaque contrôle cherche à prévenir ou détecter, et si les contrôles fonctionnent ensemble.
:::

## Identifier le risque traité par un contrôle

Un contrôle est une politique, un processus, une configuration ou une activité qui modifie la probabilité ou l’impact d’un événement indésirable. L’auditeur commence par le risque et l’objectif, puis évalue si le contrôle y répond. Le nom du contrôle ne prouve pas qu’il fonctionne. Une « double approbation » peut sembler solide, mais elle apporte peu si une même personne peut approuver les deux étapes ou si le système autorise une dérogation non documentée.

Les règles d’admissibilité automatisées du prêteur peuvent empêcher certaines demandes inadmissibles d’avancer. La file manuelle des exceptions peut acheminer les cas inhabituels à un réviseur autorisé. Un rapprochement nocturne peut détecter les écarts entre les demandes approuvées et les prêts financés. Ces contrôles ont des objectifs différents et interviennent à des étapes différentes. L’audit doit établir leurs dépendances mutuelles.

Les catégories de contrôle aident à organiser l’analyse. Elles ne remplacent pas la compréhension du système, du processus métier et des preuves. Un contrôle préventif peut ne pas empêcher l’événement. Un contrôle de détection peut relever le problème trop tard. Un contrôle correctif peut restaurer le service sans traiter la cause. L’auditeur évalue la conception et le fonctionnement de chaque contrôle selon le risque précis.

:::brief L’exception qui a contourné la règle
Pendant une livraison, un développeur modifie le seuil d’admissibilité. La règle automatisée bloque toujours les demandes ordinaires, mais une dérogation d’urgence peut financer un prêt sans passer par la file manuelle. Le rapprochement quotidien signale l’écart le lendemain matin. La règle préventive ne constitue qu’une partie de la conception. L’auditeur doit tester l’autorisation des dérogations, l’acheminement vers la file, l’exhaustivité du rapprochement et la rapidité d’enquête sur les exceptions.
:::

## Classer un contrôle selon son rôle

Les contrôles préventifs visent à empêcher une action indésirable avant qu’elle ne survienne. Ils comprennent les restrictions d’accès, approbations requises, validations de saisie et barrières physiques. Les contrôles détectifs repèrent un événement ou une condition pendant ou après sa survenue. Il peut s’agir de rapprochements, alertes de surveillance, rapports d’exception ou revues indépendantes. Les contrôles correctifs rétablissent ou améliorent une situation après la détection d’un problème, par exemple la restauration d’une sauvegarde, la révocation d’un accès incorrect ou la réparation d’une configuration défectueuse.

Un même contrôle peut servir plusieurs objectifs. Une alerte peut détecter un changement et déclencher une réponse préventive si elle bloque une opération dangereuse. Un rapprochement détecte un écart et participe à la correction lorsque le personnel enquête et répare les dossiers source. Classez les contrôles selon leur comportement réel et les preuves, pas seulement selon une étiquette fixe.

On peut aussi distinguer les contrôles administratifs, techniques et physiques. Les contrôles administratifs comprennent les politiques, approbations, formations et responsabilités attribuées. Les contrôles techniques comprennent l’authentification, le chiffrement, la validation, la journalisation et les règles de processus automatisées. Les contrôles physiques incluent les serrures, barrières, capteurs environnementaux et badges. Un processus complet combine souvent ces catégories. Une salle serveur sécurisée ne garantit pas que les administrateurs de bases de données aient des accès adaptés. Un accès logique solide n’empêche pas une personne non autorisée d’entrer dans un bâtiment et de manipuler l’équipement.

Une autre distinction utile sépare les contrôles généraux des contrôles d’application ou de processus. Les contrôles généraux soutiennent le fonctionnement fiable de la technologie sur plusieurs systèmes. Ils peuvent inclure l’administration des accès, la gestion des changements, les sauvegardes et les opérations de traitement. Les contrôles d’application interviennent dans une transaction ou un système donné. Ils peuvent valider des champs, appliquer des règles métier, ordonner un flux de travail ou rapprocher les résultats. Un processus général de changement faible peut nuire à la fiabilité d’un contrôle applicatif pourtant bien conçu.

## Examiner la conception avant le fonctionnement

La conception permet de demander si le contrôle, une fois mis en œuvre comme prévu, peut traiter le risque. La mise en œuvre vérifie sa présence dans l’environnement concerné. L’efficacité opérationnelle établit s’il a fonctionné de manière cohérente pendant la période. Ce sont des questions distinctes. Une politique documentée peut décrire une approbation adéquate alors que le système ne l’applique pas. Une règle configurée peut bloquer une transaction de test alors que les utilisateurs de production disposent d’un contournement non documenté.

Pour le prêteur, les tests de conception retracent le risque de financement non autorisé jusqu’aux contrôles censés le limiter. Déterminez qui peut modifier les seuils, qui peut invoquer une dérogation, quelles preuves sont requises pour les exceptions et quels rapprochements doivent repérer les financements sans correspondance. Vérifiez la couverture de tous les canaux, y compris les intégrations API, les traitements par lots et les ajustements manuels.

Les tests de mise en œuvre peuvent examiner la configuration, les rôles, le flux de travail et les procédures en vigueur. Ils confirment la présence du contrôle en production ou précisent clairement si l’examen ne portait que sur un environnement de test. Les tests de fonctionnement examinent les preuves de la période d’audit. Une démonstration réussie aujourd’hui ne prouve pas comment le contrôle fonctionnait six mois plus tôt.

## Évaluer les contrôles manuels et automatisés

Les contrôles automatisés appliquent des règles de manière cohérente et traitent de gros volumes. Leur fiabilité dépend de l’intégrité des entrées, d’une configuration correcte, de changements autorisés et des composants technologiques dont ils dépendent. Un contrôle automatique de seuil peut être contourné par un opérateur privilégié. Il peut s’appuyer sur une classification client périmée ou être modifié dans le cadre d’une livraison non testée.

Les contrôles manuels reposent sur des personnes qui effectuent une revue ou une approbation. Ils peuvent tenir compte d’un contexte qu’un logiciel ne comprend pas, mais varient selon le réviseur, la charge de travail et la formation. Une revue manuelle des exceptions exige des critères clairs, une autorité attribuée, des preuves de revue et une escalade des cas inhabituels. Une signature seule ne démontre pas que le réviseur a examiné les informations pertinentes.

Pour un contrôle automatisé, examinez qui peut le modifier, comment les changements sont autorisés et comment l’équipe vérifie la configuration déployée. Pour un contrôle manuel, examinez les preuves d’exécution et l’accès du réviseur aux informations nécessaires. Dans les deux cas, considérez la séparation des tâches, l’exhaustivité de la population, les exceptions et le suivi de performance.

| Objectif du contrôle | Exemple chez le prêteur | Preuves à examiner | Mode de défaillance possible |
| --- | --- | --- | --- |
| Préventif | La règle bloque une demande interdite | Spécification approuvée, configuration de production, dossier de changement | Dérogation non autorisée ou entrée périmée |
| Détectif | Le rapprochement compare prêts approuvés et financés | Populations d’entrée complètes, résultat, tickets d’exception | Dossiers manquants ou écarts non examinés |
| Correctif | Le personnel annule un financement incorrect et corrige la cause | Approbation d’annulation, enquête, changement correctif | Annulation sans traitement de la cause |
| Administratif | La politique désigne les approbateurs d’exception | Politique actuelle, attribution des rôles, preuve de communication | Responsabilité floue ou ignorée |
| Technique | Le flux par rôle restreint l’accès de dérogation | Configuration d’accès, membres des rôles, journaux d’activité | Privilège excessif ou comptes partagés |
| Physique | Un accès restreint protège les opérations de paiement | Registres d’entrée, processus visiteurs, revue des accès | Badge partagé ou escorte visiteur inefficace |

## Tester l’ensemble des contrôles, pas seulement une étiquette

Les contrôles peuvent former un ensemble. Un contrôle préventif réduit la probabilité d’un événement, un contrôle détectif relève les défaillances et une mesure corrective limite le préjudice persistant. L’ensemble nécessite tout de même un responsable et une voie d’escalade clairs. Si le rapprochement quotidien détecte un écart sans propriétaire de l’alerte, le contrôle peut exister techniquement sans fonctionner dans les opérations.

Examinez les contrôles complémentaires. Un système d’accès privilégié peut imposer une connexion forte et journaliser les changements administratifs. La connexion appuie l’autorisation; le journal soutient la détection et la responsabilité. Si le compte est partagé, les deux contrôles perdent de la valeur, car le journal risque de ne pas identifier la personne. L’auditeur comprend cette dépendance et teste le lien avec l’identité, au lieu de confirmer seulement que la journalisation est activée.

Les contrôles compensatoires peuvent réduire l’exposition lorsqu’un contrôle privilégié est impraticable. Une petite exploitation ne dispose pas toujours de personnel distinct pour chaque approbation. Une revue quotidienne indépendante et documentée peut compenser cette limite si elle est opportune, fondée sur des preuves et effectuée par une personne ayant l’autorité appropriée. Dire que « quelqu’un regarde » ne suffit pas. Déterminez les dossiers examinés, les exceptions enquêtées et les preuves d’achèvement.

## Juger l’efficacité selon le risque et les preuves

Ne comptez pas les contrôles sans tenir compte de leur couverture. Quatre contrôles faibles peuvent protéger moins qu’un contrôle bien conçu accompagné d’une surveillance fiable. À l’inverse, un contrôle unique peut être un point de défaillance critique sans vérification indépendante. Considérez les conséquences d’un échec, la solidité des preuves, la fréquence d’exécution et la couverture complète de la population.

Avant un test, définissez ce qui constitue une exécution réussie. Pour un contrôle d’approbation, identifiez l’approbateur valide, le moment, les détails de la transaction et les preuves requises. Pour une règle automatisée, définissez le comportement attendu et la configuration pertinente. Pour un rapprochement, précisez les populations source complètes, la tolérance, le responsable de revue et le traitement des exceptions. Des critères clairs rendent les résultats reproductibles et réduisent les biais rétrospectifs.

Si une exception apparaît, examinez-en la cause et l’étendue. Une seule dérogation peut révéler un besoin de formation, une lacune de conception, un contournement délibéré ou un processus d’urgence. Déterminez s’il s’agit d’un cas isolé ou d’une tendance. Comparez les journaux, tickets et approbations associés. Ne généralisez pas à partir d’un événement avant que la population et l’échantillonnage ne soutiennent la conclusion.

## Revue détaillée du changement de livraison

L’équipe peut retracer la modification du seuil dans l’ensemble des contrôles. Comparez d’abord la demande de changement à une exigence métier approuvée. Examinez ensuite le ticket, les tests, l’approbation et le dossier de déploiement en production. Vérifiez qui pouvait modifier le seuil et si la valeur configurée correspond à la valeur approuvée. Sélectionnez des demandes autour de la période de livraison pour déterminer si la règle a fonctionné comme prévu.

Pour la file manuelle, identifiez la population complète des exceptions et échantillonnez des cas. Confirmez que le réviseur désigné avait l’autorité requise et que la revue a eu lieu avant le financement. Examinez l’escalade des décisions inhabituelles. Pour le rapprochement, comparez les populations d’entrée aux dossiers source, inspectez les éléments sans correspondance et vérifiez que les responsables les ont étudiés et résolus. Enfin, évaluez si l’ensemble des contrôles protège rapidement et si une dérogation peut contourner le dispositif.

Cette démarche évite une conclusion étroite telle que « la règle d’admissibilité est activée ». La vraie question d’audit est de savoir si la règle et les contrôles associés limitent les financements non autorisés, repèrent les exceptions et déclenchent leur correction. Le rapport présente les preuves et les limites, telles que des journaux historiques incomplets ou l’impossibilité de confirmer la population entière.

## Ce que cet objectif vous demande de reconnaître

Lorsqu’un scénario nomme un contrôle, classez son objectif puis vérifiez que la conception et les preuves correspondent à cet objectif. Recherchez les dépendances et les contournements. Distinguez une politique d’un mécanisme configuré, un mécanisme configuré d’une preuve de fonctionnement, et une alerte d’une enquête terminée. La meilleure réponse relie le contrôle au risque et précise les preuves nécessaires à l’évaluation.

:::exam-lens Suivre le contrôle de la conception au résultat
Privilégiez les réponses qui identifient le risque, l’objectif du contrôle, les preuves de fonctionnement et les protections associées. Une étiquette ou une capture de configuration ne suffit généralement pas à soutenir une conclusion large.
:::
