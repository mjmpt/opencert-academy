# Politique de confidentialité : édition navigateur

Version 2026-12-26. Cette politique couvre l'édition navigateur d'OpenCert Academy, la version du site qui fonctionne dans votre navigateur et conserve votre progression sur votre propre appareil.

> **En bref.**
>
> - Il n'y a **pas de compte** ni de connexion. Si vous choisissez un pseudonyme, il reste dans ce navigateur.
> - Votre **progression reste dans votre navigateur**, sur votre appareil. Elle ne nous est jamais envoyée et nous ne pouvons pas la voir.
> - **Pas de publicité, pas de mesure d'audience, pas de pistage, pas de cookies, pas de scripts tiers.**
> - Le site est hébergé sur **GitHub Pages**. Comme tout hébergeur web, GitHub reçoit votre adresse IP lorsque votre navigateur charge une page (section 4).
> - Vous pouvez **enregistrer, transférer et supprimer** votre progression vous-même, à tout moment, sur la page Ma progression.

## 1. Qui gère le site

OpenCert Academy est un projet open source. Le site est un ensemble de fichiers simples publiés depuis le dépôt du projet sur GitHub. Il n'y a derrière ni serveur à nous, ni base de données, ni système de comptes.

## 2. Ce qui reste sur votre appareil

Le site conserve quelques éléments dans le stockage de votre navigateur. Ils restent sur votre appareil et ne sont jamais envoyés ni à nous ni à quiconque.

| Élément | Contenu | Durée |
|---|---|---|
| `oca:progress` | Les leçons marquées comme terminées, vos examens blancs (questions affichées, vos réponses, score, dates), le dernier cours étudié et la date de votre dernière sauvegarde dans un fichier. Plans d’étude, parcours, historique des révisions, travaux pratiques et projets terminés, favoris et notes | Jusqu'à ce que vous l'effaciez |
| `oca:labs` | Identifiants des travaux pratiques terminés et dates de fin | Jusqu'à ce que vous les effaciez |
| `oca:sim:<id>` | Où vous en êtes dans un examen blanc non terminé, pour qu'un rechargement ne fasse rien perdre | Jusqu'à la fin de l'examen, et 2 jours au plus |
| `oca:nickname`, `oca:rail` | Pseudonyme facultatif et disposition du menu latéral | Jusqu'à ce que vous les effaciez |
| `oca:theme`, `oca:lang` | L'apparence et la langue choisies | Jusqu'à ce que vous les effaciez |
| `oca:persist` | Si le navigateur a accepté de conserver le stockage du site | Jusqu'à ce que vous l'effaciez |
| `oca:risk` | Que l'avertissement sur le stockage a déjà été affiché dans cet onglet | Jusqu'à la fermeture de l'onglet |
| `oca-pages`, `oca-assets` | Des copies de pages, de fichiers de questions, de polices et d'images, pour que le site et les cours enregistrés pour une utilisation hors ligne s'ouvrent sans connexion | Jusqu'à ce que vous les effaciez ou que le site les remplace par des copies plus récentes |

Le site demande à votre navigateur de conserver ce stockage de façon permanente (« stockage persistant »). C'est votre navigateur qui décide, et il peut tout de même l'effacer, par exemple dans une fenêtre de navigation privée ou lorsque vous effacez vos données de navigation.

## 3. Le fichier de sauvegarde

Sur la page Ma progression, vous pouvez enregistrer votre progression dans un fichier (`opencert-progress-<date>.json`) et le recharger dans un autre navigateur ou sur un autre appareil. Le fichier est créé par votre navigateur et enregistré là où vous le choisissez. Il n'est jamais envoyé en ligne. Toute personne qui possède le fichier peut lire votre progression : conservez-le comme n'importe quel autre fichier personnel.

Le fichier contient vos favoris et vos notes. Votre pseudonyme et les réponses à un examen blanc en cours restent dans le navigateur d’origine.

## 4. Hébergement : GitHub Pages

Le site est servi par GitHub Pages, un service de GitHub, Inc. Lorsque votre navigateur demande une page, GitHub reçoit la requête, y compris votre adresse IP et le texte user-agent de votre navigateur. GitHub indique qu'il enregistre l'adresse IP des visiteurs des sites GitHub Pages à des fins de sécurité. GitHub traite ces données selon sa propre déclaration de confidentialité (docs.github.com, « GitHub General Privacy Statement »). Nous ne recevons pas ces journaux et nous n'utilisons aucun service de mesure d'audience, ni de GitHub ni de qui que ce soit.

Le service worker qui permet d'utiliser le site hors ligne lit uniquement les fichiers de ce site. Le site ne charge rien depuis d'autres domaines : polices, images et scripts viennent tous de la même adresse.

## 5. Liens et signalements de problèmes

Les leçons renvoient à la documentation des éditeurs (par exemple des pages Microsoft, AWS ou Cisco). Ces sites ont leurs propres politiques de confidentialité.

Les liens « Signaler un problème » ouvrent un nouveau ticket (issue) dans le dépôt du projet sur GitHub, avec la question ou la leçon déjà indiquée. Rien n'est envoyé tant que vous n'avez pas soumis le ticket vous-même, connecté à votre propre compte GitHub. Les tickets sont publics : n'y mettez pas de données personnelles. La déclaration de confidentialité de GitHub s'y applique.

## 6. Données que nous ne collectons pas

Nous ne collectons et ne conservons aucune donnée personnelle vous concernant. Donc pas de compte, pas d'adresse e-mail, pas d'adresse IP, pas de statistiques d'utilisation, pas de cookies et pas d'empreinte du navigateur. Nous ne vendons pas de données, n'affichons pas de publicité et n'utilisons pas vos données pour entraîner des modèles d'intelligence artificielle.

## 7. Vos choix et vos droits

Comme nous ne détenons aucune donnée personnelle vous concernant, nous n'avons rien à vous communiquer, à corriger ou à supprimer. Tout ce que le site conserve se trouve sur votre appareil, sous votre contrôle :

- **La consulter et la transférer** : enregistrez un fichier de sauvegarde sur la page Ma progression.
- **La supprimer** : utilisez « Effacer la progression » sur la page Ma progression, ou effacez les données du site dans les paramètres de votre navigateur.
- **La garder** : enregistrez régulièrement un fichier de sauvegarde. Effacer les données du navigateur supprime définitivement votre progression si vous n'avez pas de sauvegarde.

Pour les données que GitHub détient sur votre visite, contactez GitHub comme indiqué dans sa déclaration de confidentialité. Vous pouvez aussi saisir à tout moment votre autorité de protection des données (en France, la CNIL).

## 8. Enfants

Les cours préparent à des certifications informatiques professionnelles. Le site ne collecte de données sur personne, quel que soit son âge.

## 9. Modifications de cette politique

Si l'édition navigateur commence à traiter des données d'une nouvelle manière, nous mettrons d'abord cette politique à jour. La version indiquée en haut montre la politique en vigueur.

## 10. Questions

Posez vos questions sur cette politique dans le dépôt du projet sur GitHub (le lien « Signaler un problème » en bas de chaque page). Les tickets sont publics : n'y mettez pas de données personnelles.
