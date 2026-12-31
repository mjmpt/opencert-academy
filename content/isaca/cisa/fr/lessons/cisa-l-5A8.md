---
id: cisa-l-5A8
exam: cisa
lang: fr
title: Auditer les environnements infonuagiques et virtualisés
summary: Une équipe croit que son fournisseur sécurise la plateforme hébergée, mais l’accès public au stockage et des rôles
  administrateur non revus exposent des dossiers clients au-delà du périmètre prévu.
---
:::brief Scénario opérationnel
Une équipe croit que son fournisseur sécurise la plateforme hébergée. L’accès public au stockage et des rôles administrateur non revus exposent des dossiers clients au-delà du périmètre prévu. Le contrat cite les contrôles du fournisseur, tandis que l’équipe applicative pense que la configuration lui appartient.
:::

## Définir le service et la frontière des responsabilités

Les environnements infonuagiques et virtualisés modifient le provisionnement, l’exploitation et le partage de l’infrastructure. Identifier le modèle de service, déploiement, actifs, données, identités, interfaces et responsabilités. Les étiquettes « public » ou « privé » ne révèlent pas à elles seules la partie qui applique chaque contrôle.

Documenter les responsabilités partagées pour le service concerné. Déterminer qui gère installations physiques, hyperviseurs, systèmes, réseaux, identités, code applicatif, données, configuration et réponse aux incidents. Elles varient selon le service d’infrastructure, plateforme ou logiciel et l’offre fournisseur. Comparer contrats et documentation à l’architecture réelle.

Dans le scénario, l’accès au stockage et les rôles administrateur peuvent être configurés par le client même si le fournisseur exploite la plateforme. Vérifier la configuration et le contrat. Ne pas supposer qu’un rapport d’assurance fournisseur couvre l’identité client, la classification des données ou les politiques d’accès.

## Examiner gouvernance et architecture

Tenir un inventaire pertinent des comptes infonuagiques, abonnements, tenants, régions, projets, machines virtuelles, conteneurs, services gérés, stockages et connexions réseau. Attribuer des responsables métier et techniques. Comparer registres centraux aux consoles fournisseur, facturation, dépôts d’infrastructure sous forme de code et observations réseau. Les ressources inconnues ou abandonnées restent exposées et coûtent de l’argent.

Examiner l’approbation des nouveaux services et changements. Les modèles et l’infrastructure sous forme de code améliorent la cohérence, mais nécessitent contrôle source, revue, tests, droits de déploiement et détection de dérive. Comparer configuration prévue et état déployé. Les changements urgents dans la console peuvent diverger des modèles approuvés sans trace.

Évaluer frontières réseau et de confiance. Examiner points d’accès publics, règles d’entrée et sortie, connectivité privée, accès administratif, séparation des charges et services partagés. Réseaux virtuels et conteneurs isolent logiquement, mais vérifier l’application réelle des restrictions et hypothèses entre tenants. Les interfaces de gestion ne sont accessibles que par voies approuvées.

## Évaluer identité, données et charges de travail

Les identités infonuagiques peuvent donner des droits étendus sur plusieurs ressources. Examiner rôles administratifs, groupes, identités de service, accès fédérés et actions privilégiées. Vérifier leur approbation, moindre privilège, surveillance et retrait rapide. Comparer le fournisseur d’identité aux permissions de plateformes et applications.

La protection des données couvre classification, lieu, accès, chiffrement, clés, sauvegarde, conservation et suppression. Suivre des renseignements de leur création au stockage et partage. Confirmer l’approbation des accès publics et la détection des expositions imprévues. Vérifier si les journaux montrent auteur et heure d’un changement d’accès.

Machines virtuelles, conteneurs et charges gérées nécessitent images sûres, correctifs, configuration, traitement des vulnérabilités et surveillance d’exécution. Examiner création, analyse, approbation et actualisation des images de base. Déterminer le stockage des secrets et les privilèges inutiles. Un conteneur éphémère peut tout de même accéder à des données précieuses ou exécuter du code malveillant.

## Examiner la surveillance et la résilience

Selon les risques, surveiller événements du plan de contrôle, configuration des ressources, comportement des charges, activité d’identité et résultats de service. Examiner couverture, conservation, accès, seuils d’alerte, responsables de réponse et intégration aux incidents. Les journaux natifs sont utiles, mais l’organisation doit accéder aux preuves et les conserver assez longtemps.

Évaluer la réponse aux incidents à travers la frontière client-fournisseur. Contrats et procédures précisent avis, accès aux preuves, autorité de confinement et communication. Tester l’identification du compte ou de la région touchée et la partie pouvant agir. Une page d’état fournisseur ne dit pas nécessairement si une charge client est compromise.

Examiner la sauvegarde et reprise entre régions ou fournisseurs le cas échéant. Réplication, instantanés et garanties de durabilité ne remplacent pas une validation de restauration. Vérifier disponibilité des identifiants, réseaux, capacité et dépendances applicatives si le compte ou plan de contrôle principal est touché. Examiner portabilité et sortie des services essentiels.

| Domaine d’assurance infonuagique | Preuve | Question d’audit |
| --- | --- | --- |
| Responsabilités | Contrat, modèle, matrice des contrôles | Qui configure et exploite chaque protection? |
| Inventaire | Dossiers fournisseur et responsables | Les ressources inconnues ou inactives sont-elles détectées? |
| Identité | Rôles, approbations, journaux | Les changements privilégiés sont-ils attribuables et revus? |
| Configuration | Modèles et état déployé | Exposition publique et dérive sont-elles détectées? |
| Résilience | Restauration et plan de sortie | L’organisation récupère-t-elle hors exploitation normale? |

## Tester le stockage exposé

Identifier la ressource, classification, paramètre public, historique d’accès et responsable. Déterminer si l’exposition provient d’un défaut, changement, rôle hérité ou incompréhension des responsabilités. Examiner chronologie et alertes. Établir la capacité et obligation du fournisseur ou client de modifier le paramètre.

Échantillonner des stockages comparables pour voir si le problème est isolé. Comparer politique et configuration déployée et vérifier l’actualité des exceptions. Évaluer si les données ont été consultées en distinguant accès confirmé et exposition sans preuve d’accès. Préserver les dossiers selon la procédure d’incident.

La conclusion décrit l’écart de responsabilité, faiblesse de configuration et risque client. Les recommandations peuvent clarifier les responsabilités, imposer des modèles approuvés, détecter les accès publics, revoir les privilèges et tester la réponse. Le suivi vérifie configuration et preuves réelles du fournisseur.

## Rapprocher les preuves d’identité et de configuration

Sélectionner une identité infonuagique privilégiée et suivre responsable, source, permissions, approbation, activité et revue. Comparer rôles fournisseur au groupe d’annuaire et au flux d’accès de l’organisation. Vérifier l’expiration des droits temporaires et la visibilité des changements d’urgence. Évaluer les droits effectifs, car rôles et politiques imbriqués peuvent les étendre.

Comparer les versions du dépôt de modèles à des ressources déployées. Examiner les alertes de dérive et exceptions. Déterminer si les équipes corrigent l’écart, modifient le modèle ou acceptent une variation documentée. Pour un changement d’urgence en console, vérifier la revue ultérieure et la prévention d’un retour automatique qui annulerait une correction essentielle.

## Examiner l’isolation des tenants et la récupération de compte

Déterminer si les frontières administratives séparent développement, test et production et si une charge compromise pourrait toucher d’autres projets. Examiner rôles intercomptes, images partagées, pipelines et réseaux de gestion. Tester des restrictions représentatives par des preuves autorisées. Pour un service géré, établir les assurances disponibles sur l’isolation.

Examiner la récupération d’un compte infonuagique après compromission admin. Elle peut dépendre du courriel, de l’identité fédérée, des contacts de facturation ou du soutien fournisseur. Confirmer que les contacts d’urgence sont actuels, protégés et connus des intervenants. Exercer le parcours sans modifier la production pour établir autorité et communications sous pression.

:::exam-lens Tester les contrôles configurés à travers la frontière
Évaluer responsabilités, inventaire, identité, données, charges, surveillance et reprise. L’assurance fournisseur et la configuration client s’examinent ensemble pour le service infonuagique concerné.
:::
