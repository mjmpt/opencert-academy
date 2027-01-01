---
id: cippe-l-4Bb
exam: cippe
lang: fr
title: "Protection des données dès la conception et par défaut"
summary: "Explique l'article 25 et les lignes directrices 4/2019 du CEPD, distingue les mesures de conception des paramètres par défaut protecteurs et déroule un examen de conception produit qui teste ce qui se passe lorsque l'utilisateur ne change rien."
review:
  expert: { by: "Hermes French technical review AI", date: "2027-01-01" }
  second: { by: "Hermes French editorial review AI", date: "2027-01-01" }
status: published
---

:::brief Application de réservation de Trellis Health

Trellis Health exploite 12 cliniques et lance une application de réservation de patients. Dans la première version, les nouveaux profils de patients sont visibles par les autres patients par défaut, l'application maintient le suivi de localisation activé après l'enregistrement et les messages marketing sont présélectionnés. Le chef de produit indique que l'équipe ajoutera une déclaration de confidentialité au lancement et une page de paramètres dans la prochaine version. Le délégué à la protection des données demande un examen de conception avant le pilote, car les paramètres par défaut décident déjà de la quantité de données collectées et de qui peut les voir.

:::

## L'article 25, paragraphe 1 : intégrer des garanties dès la conception

L'article 25, paragraphe 1, exige du responsable du traitement qu'il mette en œuvre des mesures techniques et organisationnelles appropriées, telles que la pseudonymisation, conçues pour rendre effectifs les principes de protection des données. Les mesures doivent être intégrées dès la détermination des moyens du traitement et au moment du traitement. L'obligation n'est pas satisfaite par un document rédigé après le lancement.

Les facteurs de l'article 25, paragraphe 1, sont l'état de la technique, le coût de la mise en œuvre, la nature, la portée, le contexte et les finalités du traitement, ainsi que les risques de probabilité et de gravité variables pour les personnes. Une application de réservation qui traite des données de santé a besoin de contrôles plus solides qu'un calendrier public d'événements. Les mesures devraient mettre en œuvre des principes tels que la minimisation des données et intégrer des garanties dans le traitement afin que les exigences du règlement soient satisfaites.

Les lignes directrices 4/2019 du CEPD sur l'article 25 expliquent que la protection des données dès la conception porte sur la manière dont le responsable du traitement choisit l'architecture, les processus et les paramètres. La pseudonymisation, les contrôles d'accès, les bases de données séparées, la suppression automatique et des modèles de données clairs sont des choix de conception. La décision de collecter un champ ou non en est aussi un.

## L'article 25, paragraphe 2 : par défaut, seulement le nécessaire

L'article 25, paragraphe 2, traite de ce qui se passe lorsque la personne ne fait rien. Le responsable du traitement doit mettre en œuvre des mesures pour que, par défaut, seules soient traitées les données à caractère personnel nécessaires à chaque finalité spécifique. Cela s'applique à la quantité de données collectées, à l'étendue du traitement, à la durée de conservation et à l'accessibilité. En particulier, par défaut, les données à caractère personnel ne doivent pas être rendues accessibles à un nombre indéterminé de personnes sans l'intervention de la personne concernée.

C'est là que de nombreux examens de produits trouvent le vrai problème. Une page de paramètres qui permet à un patient de masquer son profil ne satisfait pas l'article 25, paragraphe 2, si le profil est public jusqu'à ce que le patient agisse. Le paramètre par défaut doit être protecteur. Le suivi de localisation doit s'arrêter lorsqu'il n'est plus nécessaire, les choix marketing doivent être décochés et la conservation doit suivre un calendrier plutôt qu'un nettoyage manuel.

Les paramètres par défaut influent aussi sur la sécurité et l'accès. Un portail du personnel qui montre chaque dossier de patient à chaque agent d'accueil jusqu'à ce que quelqu'un modifie un rôle n'est pas une protection des données par défaut. L'accès fondé sur les rôles, les champs minimaux nécessaires et de courtes durées de conservation par défaut sont des mesures de conception qui s'appliquent sans action de l'utilisateur.

## Ce qu'attendent les lignes directrices 4/2019 du CEPD

Les lignes directrices 4/2019 du CEPD traitent l'article 25 comme une obligation continue sur tout le cycle de vie. Les responsables du traitement devraient agir dès la conception, avant le début du traitement, et continuer à examiner lorsque le traitement ou le risque change. Les lignes directrices relient l'article 25 au principe de responsabilité : le responsable du traitement doit pouvoir montrer pourquoi une mesure a été choisie et comment elle fonctionne.

Deux distinctions comptent. Dès la conception concerne la capacité du système : ce qu'il peut collecter, relier, divulguer ou conserver. Par défaut concerne la configuration réelle que rencontre l'utilisateur : ce qui est collecté, visible et conservé lorsqu'aucun choix n'est fait. Un système bien conçu peut malgré tout échouer par défaut si les paramètres livrés sont permissifs.

L'article 25, paragraphe 3, permet d'utiliser un mécanisme de certification approuvé au titre de l'article 42 comme élément de preuve de la conformité avec l'article 25, paragraphes 1 et 2. La certification ne remplace pas l'évaluation propre du responsable du traitement. Elle ajoute une preuve.

## Un tableau d'examen de conception pour Trellis

Le tableau transforme la première version en décisions concrètes. Chaque ligne indique le principe en jeu et la modification requise avant le pilote.

| Fonctionnalité | Paramètre par défaut de la première version | Principe en jeu | Modification requise |
|---|---|---|---|
| Visibilité du profil patient | Visible par tous les patients | Minimisation des données, confidentialité | Privé par défaut, partage activé sur accord pour chaque contact |
| Suivi de localisation | Activé après l'enregistrement | Minimisation des données, limitation de la conservation | Demander au moment utile, arrêter après le rendez-vous, conservation courte |
| Messages marketing | Présélectionnés | Équité, consentement | Décochés, choix distinct des messages de service |
| Historique des rendez-vous | Conservé indéfiniment | Limitation de la conservation | Calendrier de conservation avec suppression automatisée |
| SDK d'analyse | Collecte les contacts et les identifiants d'appareil | Minimisation des données | Retirer l'accès aux contacts, minimiser les identifiants |

La première ligne est l'échec le plus clair. Un patient qui n'ouvre jamais la page de paramètres n'a pas choisi de partager des informations de santé avec d'autres patients. La correction n'est pas une meilleure information ; c'est un paramètre par défaut différent. La même logique s'applique au SDK d'analyse : si l'application n'a pas besoin de la liste de contacts pour prendre un rendez-vous, la conception ne devrait pas la demander.

## Mesures techniques et organisationnelles

Le guide du CEPD pour les petites entreprises sur la sécurisation des données à caractère personnel décrit la sécurité comme des mesures techniques et organisationnelles appropriées qui assurent un niveau de sécurité adapté au risque, en fonction du contexte, de l'état de la technique et du risque pour les personnes. L'article 25 utilise un ensemble de facteurs similaire pour la conception.

Les mesures techniques comprennent le chiffrement, la pseudonymisation, le contrôle d'accès, la journalisation, la sauvegarde et la suppression automatisée. Les mesures organisationnelles comprennent les politiques, la formation, la responsabilité claire des paramètres, le contrôle des changements et l'examen des fournisseurs. Un examen de conception devrait vérifier les deux. Une base de données chiffrée avec un compte administrateur partagé permet encore un accès excessif. Une politique d'accès stricte sans journalisation ne peut pas montrer qui a consulté un dossier.

## Prouver les décisions de conception

Le responsable du traitement doit démontrer que les mesures ont été choisies délibérément et fonctionnent toujours. Les preuves utiles comprennent le dossier de conception, l'inventaire des données de la fonctionnalité, l'avis du DPO, toute AIPD, la configuration de référence, les résultats des tests sur un compte neuf et le journal des changements des versions ultérieures.

Testez les paramètres par défaut, pas seulement la page de paramètres. Créez un nouveau compte patient, ne changez rien et consignez ce qui est visible, collecté et conservé. Répétez le test après chaque version qui touche aux autorisations ou à la conservation. Si une certification est utilisée au titre de l'article 25, paragraphe 3, conservez la déclaration de périmètre et vérifiez que les fonctionnalités certifiées correspondent à la version en production.

:::predict Une application de clinique permet aux patients de choisir qui peut voir les détails de leur rendez-vous. Par défaut, le paramètre est « visible par tous les patients ». Un patient n'ouvre jamais la page de paramètres. La conception respecte-t-elle l'article 25, paragraphe 2 ?

Non. Par défaut, les données à caractère personnel ne devraient pas être accessibles à un nombre indéterminé de personnes sans l'intervention de la personne concernée. Le silence du patient n'est pas une intervention. Le paramètre par défaut devrait être privé, le partage n'étant disponible qu'après un choix délibéré.

:::

## Séquence de décision pratique pour Trellis

1. Listez les données que la fonctionnalité collecte, la finalité de chaque champ et qui peut les voir. Retirez les champs qui ne sont pas nécessaires à la réservation ou aux soins.
2. Définissez les paramètres par défaut : profil privé, localisation désactivée sauf nécessité, marketing désactivé, conservation la plus courte possible.
3. Ajoutez des contrôles techniques : accès fondé sur les rôles, chiffrement, journalisation d'audit et suppression automatisée.
4. Testez un nouveau compte sans toucher aux paramètres et consignez ce qui se passe.
5. Rédigez le dossier de conception : principe, mesure choisie, raison, responsable et date de réexamen.
6. Rouvrez l'examen avant toute version qui ajoute une source de données, un destinataire ou une nouvelle finalité.

:::exam-lens Conception, paramètres par défaut et preuve

Cet objectif vous demande de séparer la protection dès la conception de la protection par défaut et de repérer quand un paramètre, et non une politique, crée le problème. Dès la conception porte sur la manière dont le système est construit et sur les principes que les mesures mettent en œuvre. Par défaut porte sur ce qui se passe lorsque l'utilisateur ne fait rien : combien de données sont collectées, combien de temps elles sont conservées et qui peut les voir. Les confusions fréquentes consistent à considérer une déclaration de confidentialité ou une page de paramètres comme un substitut à un paramètre par défaut protecteur, à supposer que le consentement corrige une collecte excessive et à traiter l'article 25 comme une tâche ponctuelle de lancement. Un scénario peut vous donner une décision produit et demander quelle modification satisfait l'article 25 ; choisissez la modification du système ou du paramètre par défaut, pas la modification de la formulation.

:::
