---
id: cism-l-4.a4
exam: cism
lang: fr
title: Ordonner la reprise après sinistre selon les dépendances des services
summary: Restaurer la technologie selon une séquence validée qui respecte les priorités métier et protège l’intégrité des données.
---

## Restaurer un service, pas un composant

La reprise après sinistre restaure les services technologiques et informationnels après une interruption. Le démarrage réussi d’un serveur ne prouve pas qu’un service métier est utilisable. La reprise dépend des données, identités, réseaux, applications, fournisseurs, personnes et processus. Le plan décrit l’ordre et les critères de validation pour rétablir le service en sécurité.

L’entreprise de logistique peut restaurer sa base de données, mais l’entrepôt ne peut l’utiliser sans identité et DNS. Les connexions aux transporteurs peuvent être nécessaires aux expéditions. La base n’est qu’un composant d’une chaîne de services. Les responsables de reprise ont besoin d’une carte des dépendances et de l’architecture à jour.

Commencez par les priorités métier issues de l’analyse d’impact. Identifiez les services à rétablir, leur séquence et les exigences d’intégrité des données. Les équipes techniques estiment les étapes et dépendances de restauration. Les propriétaires métier définissent les critères d’acceptation. La sécurité examine les accès, preuves et hypothèses de menace pendant la reprise.

## Construire une séquence tenant compte des dépendances

Cartographiez les dépendances techniques et opérationnelles. Un service peut exiger le routage, la résolution de noms, l’identité, les secrets, le stockage, l’intergiciel, les bases de données, les applications, les interfaces et les services externes. Identifiez les composants partagés et les parcours alternatifs. Documentez la séquence attendue et l’équipe responsable.

Une séquence de reprise indique les prérequis, actions, validations, retours arrière et escalades. Si l’interface transporteur est indisponible, l’entreprise peut avoir besoin d’un processus d’expédition provisoire. Si l’identité est compromise, restaurer le même annuaire sans validation peut réintroduire la menace. Le plan explique comment décider si l’environnement de reprise est fiable.

| Étape de reprise | Exemple logistique | Validation |
| --- | --- | --- |
| Établir un accès fiable | Restaurer l’identité et les contrôles d’administration | Confirmer les rôles autorisés et la journalisation |
| Restaurer les données essentielles | Récupérer la base à un point approuvé | Vérifier l’intégrité et le rapprochement requis |
| Démarrer le parcours applicatif | Restaurer l’API et l’interface d’entrepôt | Tester un flux de commande représentatif |
| Reconnecter le service externe | Valider l’intégration transporteur | Confirmer l’échange authentifié et les accusés de réception |
| Reprendre l’activité | Rouvrir le travail aux équipes d’entrepôt | Le propriétaire accepte le service et le plan d’arriéré |

Ne supposez pas que tous les systèmes peuvent être restaurés en parallèle. Les dépendances partagées peuvent être surchargées ou indisponibles. Des démarrages parallèles peuvent produire des données incohérentes ou des configurations conflictuelles. Le responsable de reprise coordonne la séquence et tient un registre de décisions.

## Protéger les actifs de reprise et les identifiants

Les sauvegardes et environnements de reprise sont des cibles de grande valeur. Limitez les accès administratifs, surveillez l’utilisation et protégez l’intégrité des sauvegardes. Les identifiants de reprise sont disponibles au besoin sans être exposés par les parcours de production ordinaires. Testez les accès dans des conditions contrôlées.

Vérifiez que le périmètre et la conservation des sauvegardes respectent les besoins métier. Un travail réussi ne prouve ni la capture des bonnes données ni leur restaurabilité. Testez périodiquement la restauration. Pour les services sensibles, vérifiez l’exhaustivité des dossiers restaurés et l’exactitude des contrôles d’accès.

Un site de reprise peut dériver de la configuration approuvée. Comparez-le à l’architecture et appliquez les changements selon des procédures contrôlées. Si une crise exige des changements d’urgence, consignez-les puis rapprochez l’état ensuite. Ne laissez pas d’identifiants ou de routes provisoires actifs après le retour du service.

## Coordonner décisions techniques et métier

Les plans nomment le responsable de reprise, les propriétaires techniques et métier, les fournisseurs et les rôles d’escalade. L’équipe technique signale la disponibilité des composants. Le propriétaire métier décide si le service restauré permet une exploitation acceptable. Le responsable d’incident peut coordonner si la perturbation vient d’un événement de sécurité.

Définissez les objectifs de reprise et leur mesure. Précisez l’événement qui démarre le chronomètre, la frontière du service et la définition de « rétabli ». Une base en ligne n’équivaut pas à un traitement des commandes disponible. Si une cible est manquée, indiquez la cause et l’impact métier résiduel.

Le plan explique le rapprochement des données métier produites pendant l’exploitation de rechange. Un entrepôt peut utiliser une fiche d’expédition temporaire hors ligne. Au retour, rapprochez ces entrées pour éviter les envois en double ou les commandes perdues. Attribuez à un propriétaire l’approbation du rapprochement et la conservation des preuves.

## Exercer et améliorer le plan

Un exercice teste les dépendances, rôles, intégrité des données, services externes et acceptation métier. Un exercice sur table teste les décisions et la séquence. Une restauration technique teste une sauvegarde. Un exercice complet valide le service de bout en bout. Choisissez le type selon l’affirmation que vous voulez démontrer.

L’entreprise teste le parcours de l’identité à la base, à l’entrepôt et à l’échange avec le transporteur. Si un environnement de test du transporteur est utilisé, indiquez les hypothèses de production qui restent non testées. Consignez le délai, les échecs, les solutions, les vérifications de données et les décisions. Même un test réussi indique ses limites.

Attribuez les actions d’exercice et leurs échéances. Recommencez les tests des corrections importantes et mettez à jour la séquence. Réexaminez-la après un changement d’infrastructure, fournisseur, architecture ou activité. Un guide fondé sur d’anciens noms DNS ou des employés partis n’est pas un plan de reprise.

## Appliquer la perspective de l’examen

Pour une question de reprise après sinistre, suivez le service métier à travers ses dépendances et son ordre de reprise. Vérifiez l’intégrité des données, la fiabilité des accès, les interfaces et l’acceptation métier. Une sauvegarde ou le démarrage d’un composant ne suffit pas à démontrer la reprise.

La meilleure réponse tient compte des dépendances et a été testée. Elle coordonne la restauration technique avec les priorités métier et la réponse aux incidents. Elle consigne les changements d’urgence et confirme le rapprochement des accès temporaires et processus de rechange après le retour du service.

:::brief Test de reprise des expéditions
L’équipe restaure d’abord l’identité, valide les accès administratifs, puis restaure la base et l’application. Elle teste une commande d’entrepôt et son accusé transporteur avant l’acceptation du service par le propriétaire métier. Les fiches temporaires d’expédition sont rapprochées et les identifiants d’urgence supprimés.
:::

## Gérer les conflits de reprise et les retours arrière

Une reprise peut échouer à mi-parcours. La base peut être restaurée alors que l’application est indisponible, ou un fournisseur peut rejeter les connexions de l’environnement de reprise. Définissez comment le responsable suspend, revient en arrière ou choisit un autre parcours. Le retour arrière ne doit pas écraser les données créées pendant la reprise. Consignez clairement la décision et l’état de chaque composant.

L’entreprise définit un point de contrôle avant la reconnexion des appareils d’entrepôt. Elle teste un petit nombre de transactions et les compare aux dossiers attendus. Si les résultats sont incohérents, elle suspend l’expansion et enquête. Le propriétaire métier sait ce qui a été validé et les fonctions toujours indisponibles.

Les environnements de reprise nécessitent une maintenance continue. Les correctifs et dérives de configuration peuvent rendre un système de secours inutilisable ou dangereux. Désignez les propriétaires chargés d’examiner l’état de préparation, les accès, la capacité et les accords fournisseurs entre les exercices. Si l’environnement change, retestez le parcours concerné au lieu de vous fier à un ancien résultat.

## Confirmer l’intégrité des données et l’acceptation du propriétaire

Un système restauré est vérifié pour son exhaustivité, sa cohérence et ses accès autorisés. Comparez les dossiers à des transactions connues ou à des sources fiables. Examinez les changements effectués pendant la panne. Si le système accepte des transactions, mais perd le lien entre commandes et avis transporteurs, le service métier n’est pas prêt.

Le responsable de reprise consigne les résultats et limites des tests. Le propriétaire métier accepte que le service restauré soutienne l’activité convenue. Si seule une fonction réduite est disponible, documentez ce qui reste indisponible et qui approuve l’état provisoire. Cela évite de confondre disponibilité technique et rétablissement complet du service.
