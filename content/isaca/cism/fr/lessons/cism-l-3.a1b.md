---
id: cism-l-3.a1b
exam: cism
lang: fr
title: Appliquer une architecture de sécurité en couches pendant le cycle de vie d’un service
summary: Coordonner identités, protection de l’information, surveillance et reprise afin que les contrôles se renforcent.
---

## Concevoir des couches autour d’un objectif commun

L’architecture de sécurité en couches utilise plusieurs mesures pour gérer un risque pendant le cycle de vie du service. Les couches doivent fonctionner ensemble. La séparation réseau limite les parcours, les contrôles d’identité déterminent qui ou quoi peut agir, le traitement des données protège l’information, la surveillance fournit des preuves et la reprise restaure un service fiable. Ajouter des couches n’améliore pas automatiquement la sécurité si elles se contredisent ou n’ont pas de propriétaire.

La plateforme de recherche comporte des zones réseau distinctes, mais permet encore des exports locaux et utilise des identités de service partagées. Il s’agit de problèmes de conception à plusieurs couches. La topologie réseau ne règle ni le traitement des données ni la responsabilité des charges de travail. L’université définit le flux de recherche approuvé, puis conçoit des contrôles qui le soutiennent de l’ingestion à l’analyse et l’export.

Commencez par l’objectif : permettre les études approuvées tout en protégeant les informations et en limitant les usages non autorisés. Identifiez les catégories de données, les rôles de projet, les responsabilités des partenaires et les dépendances du service. Les propriétaires métier et de la vie privée définissent les finalités permises. L’architecture de sécurité traduit ces décisions en frontières techniques et responsabilités de contrôle.

## Établir l’identité des utilisateurs et des charges de travail

Les chercheurs ont besoin d’identités liées aux projets et rôles approuvés. Leurs accès correspondent à leur finalité et à leur durée. Les responsables de projet peuvent approuver l’adhésion à l’étude, tandis que les propriétaires des données approuvent l’accès aux jeux sensibles. Un service central peut prendre en charge l’authentification, mais chaque application a toujours besoin d’une autorisation adaptée.

Les charges de travail ont aussi besoin d’identités. Un pipeline de données utilise une identité de service dédiée, limitée aux permissions nécessaires. Des identifiants partagés compliquent la détermination du pipeline qui a consulté ou modifié les données. Les procédures de propriété, de rotation, de surveillance et de révocation correspondent au service.

L’administration privilégiée est séparée de la recherche ordinaire. Limitez les personnes qui peuvent modifier les politiques d’accès, déplacer les jeux de données ou altérer les journaux. Consignez les actions administratives et examinez les exceptions. Si un projet exige un accès d’urgence, définissez qui peut l’approuver et quelles preuves sont conservées.

## Protéger les données à chaque frontière

Suivez chaque jeu de données à travers la collecte, la validation, le stockage, le calcul, l’export, la sauvegarde et la suppression. Identifiez les endroits où des copies sont créées et les personnes qui y accèdent. Un stockage central protégé n’aide pas si les exports locaux ne sont pas contrôlés. Définissez les environnements d’analyse approuvés et les conditions de sortie des résultats.

La conception des contrôles tient compte des données et de leur finalité. Les options peuvent inclure des espaces de projet isolés, une revue approuvée des exports, le chiffrement, la revue des accès et la journalisation. L’organisation teste que les contrôles permettent la recherche légitime et empêchent les usages sans lien. Si une analyse exige une copie locale, définissez les conditions, la durée et les preuves de suppression.

Dans la mesure du possible, la classification accompagne les données. Si les systèmes en aval ne peuvent conserver les étiquettes, utilisez des contrôles de processus et une revue par le propriétaire. Les résultats dérivés peuvent toujours révéler des informations sensibles. Le propriétaire des données décide si un résultat peut être partagé, avec l’avis des fonctions juridiques et de protection de la vie privée si nécessaire.

| Couche | Question de conception pour la plateforme de recherche | Preuve |
| --- | --- | --- |
| Identité | Quel rôle de projet autorise cette opération ? | Correspondance des rôles approuvée et dossier d’accès |
| Charge de travail | Quelle identité de pipeline lit ou écrit les données ? | Inventaire des comptes de service et journal d’activité |
| Données | Où les dossiers et résultats dérivés peuvent-ils circuler ? | Carte des flux et décisions d’export |
| Surveillance | Qui examine les accès et exports sensibles ? | Règles d’alerte et dossiers de revue |
| Reprise | Peut-on restaurer un espace de projet sain ? | Test de reprise et contrôle d’intégrité |

## Faire en sorte que les contrôles se renforcent

Une règle d’accès forte peut être contournée par un parcours d’export qui évite la revue. Une exigence de journalisation peut échouer si des identités de service sont partagées. Un plan de reprise peut restaurer une ancienne liste d’accès. Examinez les couches comme un système et cherchez les lacunes à leurs intersections.

Par exemple, l’université peut exiger l’adhésion approuvée à un projet, fournir un espace d’analyse contrôlé et transmettre les exports externes au propriétaire des données. Les journaux associent chaque action à une identité utilisateur ou de charge de travail. La reprise restaure les données et permissions depuis des sources fiables, puis valide les accès du projet avant de reprendre le travail.

La force des contrôles correspond à l’impact du service. Un petit jeu de données public n’exige peut-être pas les mêmes restrictions que des données d’étude identifiables. Évitez d’imposer le parcours le plus strict à chaque projet si cela pousse à contourner les règles. L’architecture propose des modèles approuvés pour différents niveaux de risque.

## Surveiller et reprendre l’architecture

La surveillance couvre les parcours et décisions importants. Examinez les accès sensibles, les changements de privilèges, les opérations des pipelines, les approbations d’export et les activités inhabituelles. Définissez qui examine les alertes et les actions à suivre. Un journal que personne ne sait interpréter ne constitue pas une couche de surveillance efficace.

La reprise inclut les identités, les données, la configuration et le flux de recherche. Vérifiez que la plateforme peut restaurer un espace sain et empêcher le retour de comptes obsolètes. Confirmez si les sauvegardes incluent des exports temporaires ou des identifiants de service. Déterminez qui accepte l’état restauré.

Les changements de données, partenariats, finalités de recherche ou infrastructures peuvent invalider les hypothèses d’architecture. Réexaminez la conception lors de l’arrivée d’un nouveau jeu de données, de l’expansion d’un projet, d’un changement de fournisseur ou d’un incident révélant un contournement. Maintenez des schémas avec un périmètre et des propriétaires à jour.

## Appliquer la perspective de l’examen

Lorsqu’une architecture comporte une couche solide mais une lacune persistante, suivez le parcours complet. Examinez l’identité utilisateur et de charge de travail, les mouvements de données, la surveillance, la reprise et les responsabilités. Les contrôles soutiennent le flux métier approuvé et répondent au risque réel.

La meilleure conception évite les contournements incontrôlés en rendant les parcours approuvés utilisables. Elle attribue les rôles aux frontières et vérifie que les contrôles fonctionnent ensemble. Un schéma réseau seul ne prouve pas que l’information est correctement traitée.

:::brief Conception des exports
L’université remplace les identifiants de pipeline partagés par des identités de charge de travail nommées, conserve l’analyse dans des espaces de projet et soumet les exports externes à la revue du propriétaire. Un exercice de reprise vérifie l’intégrité du jeu de données et les règles d’accès restaurées avant la reprise de la recherche.
:::

## Valider les interactions entre contrôles sur un cas représentatif

Choisissez un cas de recherche comprenant un utilisateur, une charge de travail, un jeu de données, un export et un événement de reprise. Suivez-le à travers les contrôles conçus. Confirmez que l’adhésion au projet autorise le bon espace, que l’identité du pipeline ne lit que les données requises, que le processus d’export consigne la décision du propriétaire et que les journaux relient les actions à une personne ou une charge de travail.

Demandez ce qui se passe si une couche échoue. Si le service d’identité est indisponible, un administrateur peut-il utiliser un parcours d’urgence sans créer un compte partagé non consigné ? Si la journalisation s’arrête, faut-il suspendre les exports ou les mettre en attente ? Si un espace est restauré, comment les adhésions au projet sont-elles vérifiées ? Les réponses sont documentées et testées.

Examinez les résultats avec un propriétaire de recherche, pas uniquement avec les équipes technologiques. Une conception sûre qui rend l’analyse approuvée impossible risque de créer des contournements informels. Le propriétaire indique si le flux soutient la finalité de recherche et où un autre modèle de contrôle est nécessaire. La sécurité aide à concevoir ce modèle et confirme que le risque résiduel reste dans les limites approuvées.
