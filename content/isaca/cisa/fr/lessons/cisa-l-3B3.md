---
id: cisa-l-3B3
exam: cisa
lang: fr
title: Maîtriser la migration du système et la conversion des données
summary: Un assureur régional transfère les dossiers de police vers une nouvelle plateforme. La migration porte sur les données
  clients, les images de documents, les rôles d’accès et les interfaces de facturation et de sinistres.
---
:::brief Scénario opérationnel
Un assureur régional transfère les dossiers de police vers une nouvelle plateforme. La migration porte sur les données clients, les images de documents, les rôles d’accès et les interfaces de facturation et de sinistres.
:::

## La migration modifie les activités et les contrôles

Une migration transfère systèmes, données, services ou infrastructures vers un nouvel état. Elle peut modifier le sens des données, les accès, les interfaces, les performances et les responsabilités de soutien. Le plan définit ce qui est transféré, le calendrier, les validations et la conduite à tenir si la cible est incomplète.

L’assureur déplace des polices, images, rôles d’accès et interfaces de facturation et de sinistres. Un transfert de fichiers réussi ne prouve pas que les dossiers sont complets, lisibles, correctement liés ou protégés. L’audit détermine si l’organisation a défini les ensembles source et cible, les règles de transformation, le rapprochement, le traitement des erreurs et l’acceptation métier.

:::brief Les nombres concordent, mais les polices sont mal liées
Le rapport de migration indique le même nombre de dossiers à la source et à la cible. Un échantillon révèle que certains documents sont associés au mauvais numéro de police. Le nombre de lignes ne suffit pas. L’équipe teste l’intégrité des relations, les champs clés et les usages en aval, puis évalue les conséquences sur la couverture, les sinistres et le service client.
:::

## Définir le périmètre et les responsabilités

Identifier les systèmes, jeux de données, emplacements, interfaces, utilisateurs, fournisseurs et processus métier touchés. Désigner les responsables de la source, de la transformation, de la cible, de l’acceptation et du retour arrière. Une migration peut mobiliser plusieurs équipes. Des responsabilités claires évitent que chacune suppose qu’une autre validera le résultat.

Le responsable métier définit les résultats acceptables. Les équipes techniques déplacent les données et configurent l’infrastructure, mais le personnel métier détermine si les dossiers permettent les opérations de police et de sinistres. Les responsables sécurité et confidentialité examinent les accès et le traitement des données. L’exploitation prend en charge le soutien et la surveillance après bascule. L’audit vérifie la coordination de ces rôles.

Inventorier les types de données et les dépendances. Une police peut référencer des clients, garanties, documents, paiements et historiques de sinistres. Les interfaces peuvent employer des codes ou identifiants qui changent dans le système cible. Cartographier les relations avant la conversion et repérer les données impossibles à transférer automatiquement.

## Valider la qualité source et les règles de conversion

Avant la migration, évaluer l’exhaustivité, l’exactitude, les doublons, les valeurs périmées et les erreurs non résolues. Déterminer quelle source fait autorité pour chaque champ. En présence de problèmes de qualité, décider s’il faut corriger les données avant conversion ou les conserver avec un traitement documenté.

Les règles de conversion doivent être approuvées et testables. Documenter les correspondances de champs, traductions de codes, formats de date, arrondis, valeurs nulles, résolution des doublons et relations. Une transformation peut conserver le nombre de dossiers tout en changeant leur sens. Tester les champs et relations essentiels, pas seulement le transfert.

Protéger les données pendant l’extraction, le transfert, la préparation et l’importation. Limiter les accès, employer des méthodes autorisées, consigner les manipulations et supprimer les copies temporaires devenues inutiles. Si des données de production servent aux tests, confirmer la pertinence des protections de confidentialité et de sécurité.

## Rapprocher la source et la cible

Le rapprochement compare les données source et cible pour relever les dossiers manquants, altérés, dupliqués ou mal liés. Utiliser des totaux et nombres de contrôle au besoin, puis tester des attributs et relations clés. Un total révèle des lignes manquantes, pas des valeurs incorrectes. Un échantillon teste les attributs, mais peut manquer une erreur systématique de règle de conversion.

Examiner les files d’exception et les preuves de correction. Déterminer qui étudie les erreurs, comment les corrections sont approuvées et si la cible fait l’objet d’un nouveau rapprochement. Un fichier marqué « chargé » peut contenir des lignes rejetées ou des échecs partiels. Examiner les journaux et comparer les erreurs aux dossiers métier.

| Contrôle de migration | Résultat attendu | Preuve |
| --- | --- | --- |
| Évaluation de la source | Les données initiales sont comprises et autorisées | Inventaire, rapports qualité, approbation du responsable |
| Correspondances | La transformation préserve le sens attendu | Définitions, règles, cas de test |
| Transfert | Les données restent protégées et attribuables | Journaux, accès, sommes de contrôle le cas échéant |
| Rapprochement | Les ensembles et valeurs source et cible sont comparés | Totaux, attributs échantillonnés, exceptions |
| Acceptation | Les responsables métier approuvent un résultat exploitable | Critères, approbation, limites non résolues |
| Retour arrière | L’organisation peut réagir à une bascule échouée | Plan, test de restauration, décision consignée |

## Planifier le déploiement de l’infrastructure

Le déploiement comprend calcul, stockage, réseau, identité, surveillance et reprise nécessaires au service. Les références et approbations de conception doivent être prêtes avant la production. Vérifier la conformité de la configuration, de la capacité et des paramètres de sécurité à la conception approuvée.

Vérifier des dépendances comme la résolution de noms, les certificats, la connectivité, la synchronisation horaire, les sauvegardes, la surveillance et les accès. Un système peut réussir ses tests applicatifs sans contrôles opérationnels. Pour une plateforme infonuagique ou fournisseur, déterminer la répartition des responsabilités et les preuves accessibles à l’organisation.

L’ordre de déploiement compte. L’infrastructure doit être prête avant la conversion et la bascule métier. Le plan comprend les vérifications préalables, les étapes, les validations, les communications et les critères de retour arrière. Une modification tardive d’infrastructure peut exiger de nouveaux tests applicatifs ou de contrôle.

## Choisir les critères de bascule et de retour arrière

La bascule peut être totale, par unité métier ou progressive. Chaque option comporte des risques. Une migration globale réduit la période de fonctionnement parallèle, mais crée une fenêtre d’échec plus large. Une migration par phases permet d’apprendre, mais peut répartir utilisateurs et données entre les systèmes. La décision suit les dépendances et besoins métier.

Définir une bascule réussie. Les critères peuvent inclure la conversion complète, les totaux rapprochés, les relations vérifiées, les interfaces opérationnelles, les accès appropriés, la surveillance et l’acceptation métier. Fixer des seuils objectifs si possible. En cas d’échec d’un critère essentiel, préciser qui peut arrêter ou inverser le processus.

Le retour arrière doit tenir compte des nouvelles transactions créées après la bascule. Restaurer simplement l’ancien serveur risque de perdre ou dupliquer des données. Le plan explique comment conserver, rejouer ou rapprocher ces transactions. Tester la méthode ou documenter pourquoi elle ne peut pas être testée entièrement.

## Examiner la migration de l’assureur

L’auditeur suit des données de police depuis l’extraction source jusqu’à la transformation, au chargement cible et à leur utilisation pour la facturation. L’équipe examine les correspondances, journaux de conversion, dossiers rejetés, rapprochements et acceptation métier. Elle vérifie séparément les liens documentaires et rôles d’accès, car les totaux ne prouvent pas ces détails.

L’équipe de migration déclare un chargement de 100 %, mais l’audit trouve des références documentaires sans correspondance. Il détermine si le problème touche un produit ou toutes les polices. Il vérifie si le personnel des sinistres peut identifier les bons documents et si les corrections sont approuvées. Le rapport indique la population, le test, l’effet et la limite non résolue, sans prétendre que toute la migration a échoué.

## Ce que cet objectif évalue

Rechercher un périmètre défini, des responsables redevables, des règles de transformation approuvées, un rapprochement complet, un transfert protégé, une préparation opérationnelle et un retour arrière réaliste. Le nombre de fichiers transférés ne suffit pas à démontrer que l’activité peut s’appuyer sur les données migrées.

:::exam-lens Tester le sens, les relations et la reprise
Choisir la réponse qui valide les données converties selon des critères métier, vérifie les interfaces et les accès et confirme la réaction possible à une bascule échouée. Le déplacement de fichiers n’équivaut pas à une migration maîtrisée.
:::
