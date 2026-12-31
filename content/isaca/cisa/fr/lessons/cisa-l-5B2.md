---
id: cisa-l-5B2
exam: cisa
lang: fr
title: Analyser les méthodes d’attaque des systèmes d’information
summary: Après la compromission de la boîte d’un fournisseur, plusieurs comptes clients font l’objet de réinitialisations
  inhabituelles. L’équipe se concentre uniquement sur les alertes de logiciels malveillants des portables employés.
---
:::brief Scénario opérationnel
Après la compromission de la boîte d’un fournisseur, plusieurs comptes clients font l’objet de réinitialisations inhabituelles. L’équipe ne cartographie pas l’accès du fournisseur au flux d’identité client et se concentre sur les logiciels malveillants des portables. L’organisation doit évaluer les voies d’attaque plausibles et les preuves à recueillir.
:::

## Penser en voies d’attaque plutôt qu’en étiquettes isolées

Les attaques mobilisent personnes, processus, technologies et relations de confiance pour atteindre un objectif. L’auditeur comprend les méthodes pertinentes afin d’évaluer les risques et tester les contrôles, sans enseigner les étapes d’exploitation. Il détermine comment des actifs peuvent être exposés, quelles protections devraient détecter ou limiter l’activité et si l’organisation sait répondre.

Commencer par les actifs, sources de menace, vulnérabilités et impacts possibles. Les attaquants cherchent un gain financier, une perturbation, de l’espionnage ou un accès non autorisé. La source peut être externe, interne, criminelle, un fournisseur compromis ou une activité automatisée. Une vulnérabilité peut être technique, procédurale ou humaine. L’analyse relie ces éléments à une voie plausible et à une conséquence métier.

Le cas du fournisseur élargit l’analyse au-delà des logiciels malveillants. Une boîte compromise peut servir à demander une réinitialisation, manipuler le personnel ou abuser d’un flux de confiance. Cartographier droits du fournisseur, preuve d’identité, communications clients et récupération de comptes. Déterminer quelles preuves montreraient son implication.

## Reconnaître les catégories de méthodes

Les attaques d’identifiants visent l’authentification par vol, réutilisation, hameçonnage, manipulation ou abus de récupération. Évaluer preuve d’identité, authentification multifacteur, limites, surveillance, approbation de récupération et notification. Des contrôles de connexion renforcés peuvent être contournés par une récupération faible ou un soutien trop confiant.

Les logiciels malveillants arrivent par pièces jointes, téléchargements, logiciels compromis ou supports amovibles. Évaluer prévention, contrôle des applications, correctifs, détection, surveillance et réponse. Toutes les intrusions ne nécessitent pas de logiciel malveillant. Les attaques d’identité et infonuagiques peuvent utiliser des interfaces légitimes et des identifiants valides.

L’exploitation peut viser logiciels non corrigés, configuration faible, services exposés ou composant fournisseur vulnérable. Examiner découverte, correction fondée sur le risque, tests, protections et exceptions. Un score seul ne détermine pas la priorité : exposition, possibilité d’exploitation, données et criticité comptent.

L’ingénierie sociale pousse les personnes à divulguer, approuver ou contourner un contrôle. Évaluer vérification d’identité, paiements et réinitialisations, sensibilisation, rappels et escalades. Un initié peut utiliser un accès autorisé à un but interdit; gouvernance et surveillance restent essentielles.

Les méthodes de déni et perturbation visent capacité, dépendances, fournisseurs ou opérations. Examiner résilience, limites de débit, service alternatif, coordination et communications client. Une compromission de chaîne d’approvisionnement touche logiciels, services gérés, mises à jour ou flux de confiance. Cartographier dépendances et limites d’assurance.

## Relier les méthodes aux preuves

Construire une hypothèse testable. Pour des réinitialisations inhabituelles, relever comptes, canaux, heures, signes d’identité, approbateurs, lieux source et activités suivantes. Préserver les preuves selon les procédures d’incident et juridiques. Comparer journaux de courriel fournisseur, tickets, authentification, avis client et changements d’accès.

Séparer faits et suppositions. La proximité temporelle entre compromission et réinitialisations ne prouve pas la causalité. Vérifier l’exhaustivité des journaux et leur capacité d’attribution. Un compte partagé de soutien peut empêcher d’identifier l’acteur. Signaler clairement cette limite et recommander une meilleure traçabilité si nécessaire.

Évaluer les contrôles selon la voie plausible. L’organisation a-t-elle vérifié le demandeur par un canal indépendant? Les réinitialisations inhabituelles ont-elles déclenché une alerte? Le fournisseur accédait-il aux données d’identité? Les comptes touchés ont-ils été protégés? Chaque test se relie à une politique, un risque et des preuves.

| Élément de voie d’attaque | Preuve d’audit | Question de contrôle |
| --- | --- | --- |
| Point d’entrée | Accès fournisseur, courriel, terminaux | Les identités externes sont-elles gouvernées et surveillées? |
| Changement d’identité | Demande et approbation de réinitialisation | L’identité est-elle vérifiée indépendamment? |
| Privilèges et accès | Changements de rôles et comptes | Les changements importants sont-ils revus? |
| Détection | Alertes et triage | Les tendances inhabituelles sont-elles enquêtées? |
| Impact et reprise | Dossiers clients et corrections | L’exposition est-elle contenue et le service rétabli? |

## Évaluer les protections guidées par les menaces

Les contrôles répondent à des scénarios plausibles plutôt que d’être des éléments isolés de liste. Comparer évaluations, renseignement sur les menaces, architecture, accès, surveillance, formation, fournisseurs et plans de réponse. Déterminer comment la direction adapte les contrôles aux méthodes et dépendances changeantes.

Le renseignement aide à prioriser, mais peut être incomplet ou générique. Examiner la pertinence pour les actifs et expositions. Un abonnement à un flux ne prouve pas son usage. Chercher des cas où un signal a entraîné une décision, détection, correction ou communication.

Les intervenants ont des procédures et pouvoirs adaptés à différents types d’attaque. Une compromission d’identifiants peut exiger confinement, révocation de sessions, protection client, coordination fournisseur et préservation de preuve. Une réponse aux logiciels malveillants ne couvre pas toutes les attaques d’identité ou de chaîne d’approvisionnement. Les exercices testent les rôles et flux d’information transversaux.

## Formuler un jugement d’audit

L’auditeur ne prédit pas chaque geste d’attaquant. Il détermine si l’organisation recense des méthodes plausibles, comprend l’exposition, applique des protections, détecte les activités suspectes et répond efficacement. Examiner conception et fonctionnement, et vérifier les affirmations par dossiers ou essais contrôlés.

Dans ce scénario, se concentrer sur le fournisseur et le flux de réinitialisation, puis vérifier si l’organisation confirme ou exclut un abus. Si les preuves sont insuffisantes, signaler la lacune de processus ou journalisation, sans affirmer une compromission. Les recommandations peuvent améliorer vérification indépendante, portée des comptes fournisseur, corrélation des événements et exercices coordonnés.

## Employer des scénarios pour valider les hypothèses défensives

Un exercice de table peut tester si les équipes reconnaissent une attaque traversant une frontière de confiance. Présenter un compte fournisseur compromis, une réinitialisation inattendue et une transaction ultérieure. Demander quelles preuves recueillir, qui agit et quand escalader. Observer si les équipes se limitent à une alerte ou corrèlent identité, courriel, application et fournisseur.

Ne pas révéler de vrais secrets ni exécuter des actions de production non contrôlées. Définir objectif et limites, employer des comptes synthétiques si possible et consigner décisions et hypothèses. Comparer les résultats aux guides réels et attribuer des corrections. L’exercice peut révéler une lacune même sans activité malveillante constatée.

## Distinguer une technique de l’attribution

Des acteurs ou processus ordinaires peuvent produire un comportement semblable. Une adresse IP, un agent utilisateur ou une famille de logiciels ne prouve pas à lui seul l’auteur ou le motif. Corroborer indicateurs techniques, comptes, terminaux, fournisseur et dossiers métier. Indiquer le degré de confiance et d’autres explications possibles. Les décisions de confinement tiennent compte de l’incertitude et du préjudice potentiel.

:::exam-lens Relier menace, faiblesse et effet métier
Évaluer voies plausibles, vulnérabilités, contrôles, détection, preuves et réponse. Relier méthodes techniques ou humaines aux actifs et résultats métier exposés.
:::
