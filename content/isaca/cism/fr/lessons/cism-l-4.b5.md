---
id: cism-l-4.b5
exam: cism
lang: fr
title: Éliminer la cause de l’incident et restaurer des opérations fiables
summary: Retirer la cause, valider les sources de reprise et rétablir le service dans des conditions contrôlées.
---

## L’élimination doit traiter la cause

L’élimination retire la menace et les conditions qui lui ont permis d’agir. La reprise restaure services et informations à un état acceptable. Supprimer un processus suspect ne suffit pas si l’attaquant peut réutiliser les mêmes identifiants ou vulnérabilité. Restaurer une sauvegarde non vérifiée peut réintroduire la menace en production.

L’outil distant a disparu, mais le parcours d’accès reste ouvert. L’équipe détermine comment l’outil a été installé, quelle identité ou vulnérabilité l’a permis et si une persistance existe. Les propriétaires de service coordonnent la correction avec les intervenants sécurité. Le responsable d’incident veille à inclure les systèmes et identifiants associés dans le périmètre.

Ne revenez pas à l’exploitation normale avant d’avoir assez confiance dans l’environnement. Une certitude parfaite n’est pas nécessaire. Il faut une justification documentée, des sources de reprise fiables, des mesures testées et une surveillance des indicateurs résiduels. Le propriétaire du risque comprend l’incertitude restante.

## Valider les sources de reprise

Identifiez les sauvegardes, images, configurations et versions logicielles utilisables pour la restauration. Vérifiez leur intégrité, provenance, ancienneté et protection. Déterminez si l’attaquant a pu les modifier ou atteindre les systèmes de sauvegarde. Utilisez une vérification distincte si possible.

La réussite d’une tâche de sauvegarde ne prouve pas que le point de restauration est sain ou utilisable. Testez la restauration dans un environnement contrôlé. Comparez la configuration aux bases approuvées. Analysez les artefacts pertinents. Examinez les heures et changements autour de l’incident. Documentez les vérifications et incertitudes restantes.

| Source de reprise | Question de validation | Preuve |
| --- | --- | --- |
| Données de sauvegarde | Sont-elles complètes et d’un point acceptable ? | Test de restauration et résultat d’intégrité |
| Image système | Contient-elle une configuration connue comme dangereuse ? | Comparaison à la référence et inspection |
| Identifiants | Des clés ou jetons ont-ils pu être compromis ? | Dossier de rotation et revue d’accès |
| Paquet applicatif | La version est-elle fiable et actuelle ? | Vérification de source et publication |
| Configuration | Préserve-t-elle les contrôles approuvés ? | Dossier de changement et revue sécurité |

## Retirer les accès et mécanismes persistants

Le confinement limite la propagation. L’élimination traite la persistance et la cause. Révoquez les identifiants et jetons compromis, fermez le parcours exploité, corrigez ou reconfigurez les systèmes touchés et examinez les accès associés. Appliquez les changements sans créer une nouvelle panne ni laisser ouverte une voie alternative.

Recherchez les activités associées dans les sources d’identité, terminaux, réseau et applications. Si les journaux sont incomplets, signalez la limite et augmentez la surveillance après restauration. Ne vous fiez pas à un seul scan antivirus pour prouver la disparition de la menace.

Coordonnez-vous avec les fournisseurs qui contrôlent une partie de l’environnement. Confirmez qui effectue la correction, quelles preuves le client recevra et comment le propriétaire valide le résultat. La déclaration « corrigé » d’un fournisseur est soutenue par des faits au périmètre clair et une vérification ultérieure.

## Restaurer selon une séquence contrôlée

Utilisez le plan de reprise qui tient compte des dépendances. Restaurez les services fondamentaux, validez les accès et configurations puis mettez en ligne applications et flux métier. Conservez les restrictions temporaires jusqu’à l’approbation du responsable d’incident et du propriétaire de service. Ne reconnectez pas un système restauré à un parcours réseau potentiellement compromis avant validation.

Définissez les critères d’acceptation : transactions de service réussies, données valides, restrictions d’accès attendues, surveillance active et absence d’indicateurs de menace connus. Ils correspondent au risque et au service. Les propriétaires métier déterminent si les opérations répondent à leurs besoins. La sécurité confirme les mesures et la compréhension des problèmes non résolus.

Si le service ne peut revenir complètement, définissez le mode réduit. Expliquez les fonctions indisponibles, qui accepte l’impact et le moment de réévaluation. Les responsables de continuité peuvent gérer le travail manuel jusqu’à la restauration. Rapprochez les dossiers produits pendant l’exploitation de rechange.

## Surveiller après le retour

La surveillance après reprise est renforcée si une incertitude subsiste. Repérez la réapparition d’accès, les comportements inhabituels, changements de configuration et échecs de contrôle. Attribuez un propriétaire à la revue d’alertes et définissez les conditions d’escalade. Le renforcement a une durée ou un déclencheur de revue lié à l’incident, pas une simple étiquette arbitraire.

Suivez les corrections, preuves et risques résiduels. Un service rétabli peut garder des constats ouverts. Le propriétaire du risque décide si ces constats sont acceptables ou exigent un traitement supplémentaire. La disponibilité du service n’équivaut pas à la résolution de l’incident.

Retirez les identifiants, routes, comptes et exceptions temporaires lorsque leur nécessité prend fin. Rapprochez les changements d’urgence du processus de configuration normal. Mettez à jour l’inventaire et les guides pour refléter l’état restauré.

## Appliquer la perspective de l’examen

Pour une question de reprise, vérifiez que la cause et la persistance ont été traitées, que les sources de reprise sont fiables et que le service métier a été validé. Restaurez selon l’ordre des dépendances et surveillez l’exposition non résolue.

La meilleure réponse ne restaure pas une image non vérifiée et ne clôture pas l’incident dès la disparition d’un processus. Elle confirme l’intégrité des données et du service, attribue le risque résiduel et ne retire les mesures temporaires qu’après revue autorisée.

:::brief Retour contrôlé
L’équipe fait tourner les identifiants exposés, ferme le parcours d’accès et valide une sauvegarde dans un environnement isolé. Elle restaure le service par étapes, teste des transactions représentatives et maintient une surveillance renforcée jusqu’à confirmation des conditions de sortie convenues par le responsable d’incident.
:::

## Décider quand la surveillance renforcée peut cesser

Définissez les critères de sortie avant le retour aux contrôles normaux. Ils peuvent inclure la fermeture des parcours de persistance connus, la validation des identifiants, une exploitation stable et l’absence de nouveaux indicateurs liés pendant une période d’observation définie. Le responsable d’incident et le propriétaire de service conviennent des preuves et de l’autorité.

Une période calme ne prouve pas la disparition de la menace. Vérifiez si la télémétrie est complète et si l’attaquant a pu utiliser un parcours non surveillé. Si la visibilité est limitée, maintenez une revue ciblée ou expliquez l’acceptation de cette incertitude. Évitez une durée fixe qui ignore le périmètre.

Après cette période, revenez progressivement à la surveillance courante si nécessaire. Informez les propriétaires des constats résiduels et retirez délibérément les restrictions temporaires. Consignez le motif de transition pour que la revue post-incident puisse évaluer la décision.

## Exemple guidé : valider une restauration fiable

Un rançongiciel chiffre le service de commandes et atteint un compte d’administration partagé. L’équipe de réponse isole les hôtes concernés et préserve les journaux. Les équipes de reprise repèrent une sauvegarde antérieure à la première connexion suspecte, mais le système de sauvegarde partage des identifiants avec la production. Le point de restauration reste considéré comme non fiable tant que sa provenance et ses accès ne sont pas validés.

Dans un environnement de reprise isolé, l’équipe analyse l’image, compare sa configuration à la base approuvée et renouvelle les secrets susceptibles d’avoir été exposés. Elle restaure les services d’identité avant l’application de commandes, puis teste des commandes représentatives, les rôles d’accès et les totaux de transaction. Le propriétaire du service compare les dossiers opérationnels au dernier point de rapprochement connu comme sain.

Une alerte apparaît depuis un sous-réseau de reprise pendant le test. Le chef d’incident suspend la remise en service, préserve l’alerte et découvre qu’un agent de test a conservé un ancien jeton. L’équipe retire ce jeton et répète la validation. Le service n’est pas déclaré rétabli simplement parce que la base démarre ou que l’image passe son contrôle d’intégrité.

L’accès en production reprend après l’acceptation des résultats par le propriétaire du service et la confirmation par la sécurité que la voie de reprise est surveillée. Le dossier d’incident conserve l’incertitude restante et les critères de fin de la surveillance renforcée.
