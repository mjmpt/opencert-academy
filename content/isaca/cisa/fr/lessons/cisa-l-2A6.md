---
id: cisa-l-2A6
exam: cisa
lang: fr
title: Auditer la confidentialité pendant le cycle de vie de l’information
summary: Un réseau de santé ajoute un service de rendez-vous en ligne qui recueille coordonnées, préférences médicales et
  localisation. L’audit examine but, accès, conservation, fournisseur et demandes de confidentialité.
---
:::brief Scénario opérationnel
Un réseau de santé ajoute un service de rendez-vous qui recueille coordonnées, préférences médicales et localisation. L’audit examine but, accès, conservation, usage fournisseur et traitement des demandes de confidentialité.
:::

## La confidentialité couvre tout le cycle des données

Un programme de confidentialité gouverne collecte, usage, partage, conservation et destruction des données personnelles. Il relie objectifs métier, obligations juridiques et contractuelles, risques, systèmes, fournisseurs et attentes individuelles. La confidentialité ne se limite pas à un avis Web ou à la sécurité du stockage.

Le service recueille coordonnées, préférences et localisation. Déterminer le besoin de chaque champ, son usage, ses utilisateurs, son parcours et sa date de suppression ou dépersonnalisation. Vérifier ce que le système collecte réellement plutôt que de s’en remettre à la description du produit.

:::brief Un champ ajouté par commodité
L’équipe ajoute une localisation précise pour trouver une clinique proche. Le champ est aussi envoyé à un fournisseur d’analyse sans justification du besoin d’exactitude. Suivre collecte et divulgation, établir but et fondement approuvé, puis tester les limites d’accès et de conservation. Une fonction commode ne justifie pas à elle seule l’usage des données.
:::

## Établir le but et l’autorité

Définir le but métier de la collecte et les obligations applicables. Les exigences dépendent de la personne, du lieu, du service, de l’entité et du contexte. L’auditeur ne déduit pas le droit de mémoire générale. Les spécialistes juridique et confidentialité interprètent les exigences; l’audit évalue gouvernance, contrôles et preuves.

Le but est assez précis pour guider collecte et usage. « Améliorer le service » n’explique peut-être pas le besoin de préférences médicales ou d’historique de localisation. Le responsable décrit la contribution de chaque champ, son caractère facultatif et l’effet d’un refus. Toute réutilisation ultérieure est revue au lieu d’élargir silencieusement le but.

Relier les buts au comportement système. Comparer évaluation de confidentialité, exigences produit, avis, formulaires, schéma, API et paramètres fournisseur. Si la documentation limite la localisation à la recherche de clinique, mais que l’analyse garde les coordonnées exactes, enquêter. Une intention écrite ne prouve pas l’application réelle.

## Minimiser les données et limiter les accès

La minimisation consiste à recueillir et garder l’information adaptée au but. Elle n’implique pas de supprimer des dossiers utiles sans tenir compte du service et des exigences. Justifier les champs sensibles et définir durée ou règle de conservation.

Examiner les accès selon rôle et but. Un agent de rendez-vous peut avoir besoin des détails, mais pas des exports analytiques. Le fournisseur reçoit les champs nécessaires. Les accès privilégiés sont approuvés et surveillés. Tester leur correspondance aux fonctions et le traitement des transferts et départs.

La protection suit les copies et environnements. La base de production peut être contrôlée alors que les tests contiennent des exports patients. Les analystes peuvent télécharger des fichiers localement; les fournisseurs garder des journaux après suppression du dossier principal. Cartographier les flux et protections.

| Étape | Question de confidentialité | Preuve à examiner |
| --- | --- | --- |
| Collecte | Chaque champ a-t-il un but défini? | Exigences, formulaires, schéma, avis |
| Usage | L’information reste-t-elle dans le but approuvé? | Logique applicative, analyse, accès |
| Partage | Destinataires et champs sont-ils justifiés? | Contrats, API, configuration fournisseur |
| Conservation | Une durée ou règle est-elle définie? | Calendrier, suppression, exceptions |
| Destruction | Suppression ou dépersonnalisation est-elle vérifiable? | Journaux, attestations, échantillons |
| Demandes | Les demandes individuelles sont-elles traitées? | Dossiers, identité, réponse |

## Évaluer les risques avant un changement

Inclure les besoins d’accessibilité et les attentes raisonnables des personnes concernées. Les mécanismes de consentement ou de préférence doivent correspondre à la pratique réelle. Vérifier également si une fonction peut être fournie sans recueillir le champ sensible.

Un nouveau service, champ, fournisseur ou usage secondaire crée des risques. Évaluer personnes touchées, sensibilité, préjudices possibles, flux, accès, conservation et protections. La forme de l’analyse varie, mais elle guide conception et approbation avant le lancement.

Suivre une nouvelle fonction dans la gouvernance des changements : analyse de confidentialité, approbation, flux, tests et décision de livraison. Vérifier l’acceptation autorisée des risques ouverts et le réexamen des hypothèses après mise en œuvre. Une localisation moins précise peut atteindre le but avec moins d’exposition.

Le risque ne se limite pas à une fuite. Des données incorrectes affectent le service rendu; une conservation excessive accroît l’exposition; un usage opaque mine la confiance. Évaluer les types de préjudice, pas seulement la possibilité d’attaque externe.

## Examiner transparence et demandes individuelles

Les personnes reçoivent des renseignements compréhensibles sur les pratiques pertinentes. Comparer les avis aux flux et pratiques fournisseur. Un avis exact à sa publication devient périmé après une nouvelle fonction.

Selon les exigences, l’organisation peut devoir permettre accès, correction, suppression ou autres mesures. Le programme achemine la demande, vérifie l’identité, localise les dossiers, applique la procédure et consigne réponse ou exception justifiée. Ne pas supposer que la base centrale contient toutes les copies : journaux, sauvegardes, fournisseurs et exports peuvent subsister.

Échantillonner des demandes terminées. Suivre réception, identité, périmètre, recherche système, coordination fournisseur, réponse et clôture. Vérifier le délai et le destinataire. Un ticket fermé ne prouve pas l’exécution. Pour un refus, examiner fondement et approbation.

## Gouverner les fournisseurs de services

Pour le traitement fournisseur, définir par entente les usages, accès, protections, conservation, avis d’incident et suppression. Comparer clauses au service et aux flux réels. Un rapport général ne couvre pas forcément une fonction ou configuration client précise.

Identifier les fournisseurs et sous-traitants qui reçoivent des données. La surveillance comprend diligences, contrat, assurance, incidents et sortie. Vérifier qu’elle suit le risque et que des preuves peuvent être obtenues.

Pour le fournisseur d’analyse, examiner champs, but, accès, conservation et contrat. Déterminer si la localisation précise est nécessaire et si le service peut fonctionner avec moins de détails. Si la suppression ne peut être confirmée, rapporter la limite et son effet.

## Traiter incidents et exceptions

Les incidents de confidentialité incluent accès non autorisé, erreur de destinataire, collecte excessive, perte, divulgation ou demande non traitée. Les rôles identifient, évaluent, contiennent, enquêtent et communiquent. Les spécialistes valident obligations et délais de notification.

Documenter les exceptions avec but, périmètre, responsable, protections, approbation, date de revue et expiration. Un export temporaire de migration ne devient pas une copie permanente non gérée. Quand le but change, réévaluer collecte, accès et conservation.

## Vérifier l’apprentissage du programme

La surveillance utilise tendances d’incident, délais de demandes, exceptions, défauts de conservation et changements fournisseur. Comparer incidents déclarés aux tickets et alertes sécurité. Vérifier si plaintes ou incidents modifient conception ou formation. Un ticket fermé ne prouve pas la correction; tester l’action et un cas ultérieur si le risque le justifie.

## Rapporter ce que les preuves établissent

Relier le constat à un flux, but, obligation et contrôle précis. Indiquer s’il touche collecte, usage, accès, partage, conservation, demandes ou suppression. Ne pas affirmer une violation juridique sans analyse qualifiée. Décrire prudemment les effets et protéger les détails.

Les recommandations peuvent clarifier responsabilité, imposer revue des fonctions, réduire des champs, améliorer la surveillance fournisseur ou vérifier la suppression. La direction choisit et accepte le risque dans ses pouvoirs. Le suivi teste le comportement et les dossiers réels, pas seulement une politique révisée.

## Vérifier suppression et dépersonnalisation

Supprimer peut aller au-delà d’effacer une ligne de la base principale. Des sauvegardes, index, exports et dossiers fournisseur peuvent subsister. Définir les systèmes concernés et les preuves de réalisation. Une tâche consigne ses échecs et les attribue. Pour la dépersonnalisation, vérifier si d’autres données conservées permettent encore le rapprochement. Le mot « anonyme » ne prouve pas l’impossibilité de réidentification.

## Ce que cet objectif évalue

Rechercher une gouvernance de tout le cycle. La meilleure réponse identifie but, périmètre, flux, responsable, protections et preuves. Un avis, contrôle d’accès ou contrat fournisseur seul ne démontre pas l’efficacité du programme entier.

:::exam-lens Suivre l’information de la collecte à la destruction
Vérifier pourquoi l’information est recueillie, comment elle circule et sert, qui y accède et le traitement des demandes et durées. Limiter la conclusion aux systèmes et périodes examinés.
:::
