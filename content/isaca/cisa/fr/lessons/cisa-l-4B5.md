---
id: cisa-l-4B5
exam: cisa
lang: fr
title: Évaluer la planification de reprise après sinistre
summary: Une panne d’hébergement déclenche un guide de reprise, mais les identifiants de récupération dépendent du service
  d’identité indisponible et le chemin d’accès alternatif n’a jamais été exercé.
---
:::brief Scénario opérationnel
Une panne d’hébergement déclenche le guide de reprise. Les équipes découvrent que les identifiants dépendent du service d’identité indisponible et que personne n’a exercé l’accès alternatif. Le chef d’incident doit choisir entre attendre, utiliser des identifiants d’urgence ou rétablir d’abord un autre service.
:::

## Définir le périmètre de reprise

Un plan de reprise après sinistre organise la restauration des systèmes d’information et capacités de soutien après une perturbation. Il reflète priorités métier, cibles approuvées, dépendances et stratégies disponibles. Il ne promet pas le rétablissement instantané de chaque service, mais définit les rôles, l’ordre, les procédures, communications et validations pour les scénarios couverts.

Identifier systèmes, installations, données, fournisseurs et équipes concernés. Relier chaque service technologique aux activités métier soutenues. Vérifier la couverture de l’infrastructure, des applications, de l’identité, du réseau, des outils de sécurité, des données et composants tiers. Un guide très détaillé peut oublier un accès privilégié, une licence, le DNS ou une communication externe.

Dans la panne d’hébergement, le service d’identité est aussi une dépendance du processus de reprise. L’auditeur vérifie si l’accès d’urgence est conçu, protégé, disponible et testé. Une procédure reposant sur l’authentification normale pendant la panne de ce service crée une dépendance circulaire.

## Examiner l’autorité et l’ordre de reprise

Les plans définissent qui déclare un sinistre, coordonne, approuve les décisions et reprend un rôle si une personne manque. Identifier remplaçants et contacts. Vérifier l’autorité d’activer l’environnement secondaire, accepter un service réduit, solliciter un fournisseur et revenir à la normale.

La séquence suit l’impact métier et les dépendances techniques. Certains services de base doivent précéder les applications, avec justification. Vérifier la connaissance de l’ordre, des prérequis et de la coordination des travaux parallèles. Des guides contradictoires peuvent entraîner une restauration dangereuse sur des données incohérentes.

Le plan précise les rapports et escalades de reprise. Les décideurs ont besoin d’un état clair des services touchés, écarts aux cibles, contraintes et choix. Distinguer faits confirmés et estimations. Un tableau d’infrastructure omettant la validation métier peut faire déclarer le service rétabli trop tôt.

## Examiner les capacités et accès alternatifs

Évaluer la stratégie de reprise de chaque composant critique. L’environnement alternatif peut être un site, une région infonuagique, un fournisseur ou une reconstruction. Vérifier capacité, configuration, accès, réseau, données et soutien fournisseur. S’assurer qu’il est assez indépendant du scénario, en tenant compte du coût et de la complexité d’entretien.

Les comptes et identifiants d’urgence nécessitent une attention particulière. Examiner création, garde, approbation, surveillance, renouvellement et revue après usage. Ils sont accessibles aux intervenants autorisés lorsque les services normaux échouent, sans être exposés largement ou stockés uniquement dans le système protégé. La voie de reprise conserve l’attribution et les preuves.

Considérer clés de chiffrement, certificats, sauvegardes de configuration, artefacts de compilation, licences et outils de terminaux. Un serveur restauré peut ne pas servir les utilisateurs si le certificat est expiré ou la route externe absente. Inventorier les prérequis et tester leur accès depuis l’environnement de reprise.

## Valider les procédures et les données

Les procédures sont exactes, ordonnées et utilisables. Examiner commandes et étapes de console, puis tester sous contrôle. Les guides identifient entrées, résultats attendus, erreurs, décisions et retours arrière. Une procédure d’ancien environnement peut échouer après une modification d’architecture.

La restauration choisit un point de reprise et valide l’intégrité. Déterminer comment éviter d’écraser des données saines, rapprocher les transactions et coordonner les systèmes dépendants. Une réplique peut être récente mais corrompue; une sauvegarde valide peut demander un long transfert. La direction comprend ces compromis.

La reprise inclut des tests de bout en bout : démarrage, identité, intégrations, cohérence des dossiers, surveillance et transactions métier prioritaires. Employer des données et contrôles sûrs pour ne pas toucher les clients. Définir le responsable d’acceptation et les preuves.

## Exercer et maintenir le plan

Les exercices testent objectifs et hypothèses réalistes. Restauration d’un composant, bascule ou scénario coordonné révèlent des faiblesses différentes. Examiner périmètre, participants, contraintes, durée, problèmes et actions. Si une bascule réelle est trop risquée, une discussion teste autorité et dépendances, mais ses limites sont explicites.

Dans ce scénario, simuler la perte de l’identité normale et tester l’accès d’urgence contrôlé. Vérifier journaux et séquence de restauration. La seule présence d’un secret scellé ne prouve pas sa récupération et son usage sous pression.

Mettre à jour les plans après tests, incidents et changements importants. Vérifier responsables, calendrier, versions, distribution et retrait des copies périmées. Un changement fournisseur ou migration de région entraîne une revue du plan et des contacts. Les constats ont responsables, échéances et preuves de clôture.

| Preuve de reprise | Vérification | Limite à considérer |
| --- | --- | --- |
| Guide | Étapes, prérequis, responsable | Un document à jour reste peut-être non testé |
| Dossier de bascule | Voie alternative exécutée | Validation des transactions métier possiblement absente |
| Restauration | Données récupérées et chargées | Ne prouve pas le fonctionnement des dépendances |
| Revue d’accès urgent | Identifiants gouvernés | Ne prouve pas leur disponibilité en panne |
| Actions d’exercice | Lacunes attribuées | La clôture exige une preuve d’efficacité |

## Conclure sur la récupérabilité

Combiner revue, observations, preuves techniques, exercices, données fournisseur et validation métier. Confirmer l’adéquation des procédures à l’architecture et l’approbation des cibles. Rapporter précisément hypothèses non étayées, dépendances manquantes et capacités non testées. Un seul test d’infrastructure ne prouve pas la reprise globale.

Pour la panne, la direction règle la dépendance d’identité et démontre l’accès alternatif. Elle valide la séquence et conserve les preuves d’usage d’urgence. Recommander des identifiants indépendants, des procédures contrôlées et un exercice prouvant accès et reprise métier.

## Maîtriser le retour à l’exploitation normale

Le plan explique comment juger l’environnement principal sûr. La décision dépend de l’élimination de la cause, du rapprochement des données, de la revue de sécurité, de la capacité, de la surveillance et de l’acceptation métier. Un retour trop tôt peut réintroduire le défaut ou répartir des transactions entre environnements. Un usage prolongé du site alternatif peut dépasser sa capacité ou créer des problèmes de licence et soutien.

Examiner la conservation des changements effectués en mode alternatif. Identifier copie faisant autorité, heure limite, responsable de rapprochement et résolution des conflits. Échantillonner un exercice ou incident en mode réduit. Vérifier l’approbateur du retour, les validations et les risques non résolus consignés.

:::exam-lens Tester le chemin pendant une panne
Évaluer périmètre, autorité, séquence, capacité alternative, dépendances, accès, intégrité, validation et suivi des exercices. Le plan doit rester utilisable lorsque les services habituels sont indisponibles.
:::
