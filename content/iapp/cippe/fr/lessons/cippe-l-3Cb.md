---
id: cippe-l-3Cb
exam: cippe
lang: fr
title: "Notices de confidentialité : notices en couches, icônes et contrôle des versions"
summary: "S’appuie sur les règles de contenu et de calendrier des articles 13 et 14 présentées dans la leçon sur la transparence, et porte sur la conception des notices de confidentialité : notices en couches, icônes normalisées, invites au bon moment, mises à jour et contrôle des versions."
review:
  expert: { by: "Hermes French technical review AI", date: "2027-01-01" }
  second: { by: "Hermes French editorial review AI", date: "2027-01-01" }
status: published
---

:::brief Une application de stationnement refait sa notice

ParkLine exploite une application mobile qui permet aux conducteurs de payer le stationnement en voirie dans quatre villes. L’application collecte la localisation lorsqu’elle est ouverte, les données de carte de paiement, la plaque d’immatriculation et, sur Android, l’identifiant publicitaire de l’appareil. La notice de confidentialité actuelle est un écran unique de texte juridique dense derrière un lien sur la page de confirmation de paiement. L’équipe produit reconstruit le parcours d’inscription et demande à l’équipe vie privée une notice qui passera la revue de la boutique d’applications, satisfera l’article 12 et résistera à une question d’une autorité de contrôle. L’équipe veut aussi savoir s’il faut une notice ou plusieurs.

:::

## À quoi sert une notice

Une notice de confidentialité est la face publique de l’article 12. Elle ne remplace ni la base juridique, ni les mesures de sécurité, ni le registre des activités de traitement. Elle indique à la personne ce que le responsable du traitement fera des données, avant ou au moment de la collecte, dans un langage qu’elle peut comprendre. La page de la Commission sur les droits décrit le droit d’être informé comme le droit d’obtenir des informations sur le traitement des données à caractère personnel, et énumère les éléments que la personne doit recevoir.

Une application mobile peut aussi être soumise aux exigences de divulgation et de revue propres à chaque plateforme. Vérifiez séparément les règles actuelles de chaque boutique ; ces divulgations ne remplacent pas la notice exigée par le RGPD. Une notice qui mentionne « analytics » alors qu’un kit de développement logiciel envoie des identifiants publicitaires peut échouer à la revue de la plateforme et à l’article 12.

Une notice doit aussi servir de preuve. Lorsqu’une plainte arrive, la question porte souvent sur ce que la personne a vu au moment de la collecte, pas sur ce que dit la notice aujourd’hui. C’est pourquoi la conception, la version et la date appartiennent au même fichier que le texte.

## Où se trouvent les règles de contenu

La liste complète des articles 13 et 14, les déclencheurs de délai et la règle d’un mois sont exposés dans la leçon sur la transparence (cippe-l-3C). Cette leçon s’appuie sur ces éléments et ne répète pas les listes. Retenez trois points pour le travail de conception.

Premièrement, la collecte directe au titre de l’article 13 et la collecte indirecte au titre de l’article 14 n’ont pas le même contenu. L’article 14 ajoute la source des données et les catégories de données, tandis que l’article 13 ajoute l’élément relatif à l’exigence légale ou contractuelle. Deuxièmement, le calendrier fait partie de la conception : une notice sur un reçu après paiement est tardive pour une collecte directe. Troisièmement, un détail est facile à manquer lorsqu’un transfert est décrit. L’article 13(1)(f) traite un transfert fondé sur le second alinéa de l’article 49(1) de la même manière qu’un transfert au titre de l’article 46 ou 47, la notice doit donc aussi mentionner les garanties applicables à cette voie.

Un concepteur qui copie un modèle générique sans vérifier quel article s’applique manquera ces différences. Le modèle peut aussi porter une liste de destinataires issue d’un autre produit, et c’est ainsi qu’une notice finit par décrire un sous-traitant que l’application n’utilise plus.

## Notices en couches : ce qui figure dans la première couche

Le RGPD n’utilise pas le terme notice en couches. L’article 12(1) demande des informations sous une forme concise, transparente, intelligible et facilement accessible, et l’article 12(7) permet des icônes normalisées pour donner un aperçu facilement visible, intelligible et clairement lisible du traitement envisagé. En pratique, une première couche courte suivie d’une notice complète répond mieux à ces termes qu’une longue page unique, car le lecteur voit l’essentiel au moment de la décision et peut ouvrir le détail s’il le souhaite.

Une première couche pour une application de stationnement pourrait contenir :

| Élément de la première couche | Exemple pour ParkLine | Pourquoi il figure ici |
|---|---|---|
| Qui est responsable | ParkLine Ltd, avec une adresse de contact et les coordonnées du DPO le cas échéant | La personne sait à qui s’adresser |
| Finalités principales | Gestion des sessions de stationnement, paiement et reçus | La raison pour laquelle la personne utilise l’application |
| Finalités facultatives | Marketing et mesure publicitaire, avec un choix distinct | La personne peut refuser sans perdre le service |
| Bases juridiques | Contrat pour la session de stationnement ; consentement distinct et valable pour la publicité lorsqu’il est requis, sous réserve des règles ePrivacy applicables | La base détermine les droits applicables |
| Destinataires principaux | Prestataire de paiement, partenaires de contrôle du stationnement | La personne s’attend à certains partages et doit voir les autres |
| Transferts | Si les données quittent l’EEE et l’outil utilisé | Un transfert est un point de décision pour le lecteur |
| Droits et réclamation | Liste courte des droits et l’autorité de contrôle | La personne sait ce qu’elle peut demander |
| Lien | Notice complète et voie de contact | Le détail est à un geste |

Une première couche doit être autoportante pour la décision que la personne prend sur cet écran. Elle ne doit pas être un résumé commercial qui omet un destinataire ou un transfert susceptible d’intéresser la personne. Si la première couche indique que la localisation sert à gérer les sessions de stationnement, elle ne doit pas cacher que le même signal alimente la mesure publicitaire. Le test consiste à savoir si un lecteur peut répondre qui contrôle les données, pourquoi elles sont collectées, qui les reçoit et quel choix il a sans ouvrir le texte intégral.

La notice complète porte ensuite les critères de conservation, les catégories de destinataires, les garanties pour les transferts, le droit de retirer le consentement, la déclaration sur la prise de décision automatisée et la source des données reçues de partenaires. Conservez un texte approuvé unique et utilisez-le pour préparer l’application, le site web et le script du service client afin que leurs informations restent cohérentes.

Certaines organisations utilisent plus de deux couches, par exemple une invite courte, un résumé d’une page et la notice complète. Plus de couches peuvent aider si chaque couche est cohérente et si la dernière est complète. Elles échouent lorsque les couches se contredisent ou lorsqu’une couche sert à enfouir un élément qui appartient à la première couche. Conservez un texte maître et générez chaque couche à partir de lui, afin qu’un changement de destinataire ou de finalité atteigne toutes les versions.

## Icônes et invites au bon moment

L’article 12(7) permet à un responsable du traitement de combiner les informations des articles 13 et 14 avec des icônes normalisées. Lorsque les icônes sont présentées par voie électronique, elles doivent être lisibles par machine. Une icône est un résumé, pas un substitut : la notice écrite doit toujours exister et rester complète.

Une icône doit aussi être claire sans légende. Un cadenas, une épingle de localisation ou une horloge peuvent suggérer la sécurité, la localisation ou la conservation, mais leur sens dépend du contexte et de la notice écrite. Si l’icône est ambiguë ou sert seulement de décoration, elle n’ajoute rien et peut prêter à confusion. L’article 12(7) permet aux icônes de donner un aperçu ; il ne retire aucun élément de l’article 13 du texte écrit. L’article 12(8) donne à la Commission le pouvoir d’adopter des actes délégués sur les informations présentées par des icônes normalisées, vérifiez donc le texte en vigueur avant de considérer un symbole comme définitif.

Les invites au bon moment sont un autre dispositif. Une invite demande la localisation ou le consentement publicitaire lorsque la fonctionnalité en a besoin pour la première fois, plutôt que dans un ensemble à l’installation. Ce modèle sert le critère d’intelligibilité de l’article 12 et les règles de consentement en même temps, car la personne voit la demande dans son contexte. L’invite ne supprime pas l’obligation de fournir les informations de l’article 13 ; elle déplace l’explication au moment où elle a un sens.

Une invite ne doit pas être un piège. Si l’application demande la localisation lorsque l’utilisateur touche une session de stationnement, l’invite doit expliquer pourquoi la fonctionnalité en a besoin et ce qui se passe si l’utilisateur refuse. Une invite qui apparaît au premier lancement avant que la personne ait vu le service, ou qui bloque la fonction principale jusqu’à ce que la personne accepte la publicité facultative, échoue au test du choix libre. Gardez les chemins d’acceptation et de refus aussi faciles à trouver l’un que l’autre, et enregistrez la version de l’invite que la personne a vue.

## Mises à jour et contrôle des versions

Une notice doit être revue lorsqu’une finalité, un destinataire, un sous-traitant ou un transfert change. Les articles 13(3) et 14(4) exigent expressément des informations sur une nouvelle finalité avant le début du traitement ultérieur. Pour les autres changements, vérifiez si la notice existante reste exacte et si une autre obligation applicable impose une mise à jour ou une communication préalable. Conservez les versions précédentes avec leurs dates, car une plainte ou un audit peut demander ce que la personne a vu au moment de la collecte. Si l’application affiche un identifiant de version de la notice dans l’écran des paramètres, le support peut répondre à cette question sans recherche.

Un registre de version simple comporte cinq champs : le numéro de version, la date de mise en ligne de la version, l’auteur ou l’approbateur, la finalité ou le destinataire qui a changé, et le chemin vers la copie archivée. Le registre doit renvoyer au texte signé et à l’écran ou au courriel qui l’a diffusé. Lorsqu’une finalité change, informez la personne de la nouvelle finalité avant le début du traitement ultérieur. Pour les autres changements substantiels, déterminez si des informations actualisées ou une communication préalable sont requises. Un changement cosmétique, comme une faute de frappe corrigée, peut ne pas exiger une nouvelle notification, mais il exige encore une nouvelle version si le sens peut changer.

Surveillez les écarts entre la notice et les systèmes qui l’alimentent. Un nouveau kit d’analyse, un nouveau prestataire de support ou un nouveau sous-traitant de paie peuvent modifier les destinataires sans que personne ne modifie la notice. Ajoutez la revue de la notice au processus de changement pour les nouveaux fournisseurs et les nouvelles fonctionnalités, pas seulement à la revue annuelle de la vie privée. La revue de travail ci-dessous en fait une courte liste de contrôle.

:::predict L’équipe ParkLine propose de placer le texte complet de l’article 13 dans une fenêtre modale au premier lancement, avec un seul bouton « continuer ». Est-ce suffisant ?

Pas à lui seul. Une fenêtre modale peut présenter une notice complète au titre de l’article 13, mais l’équipe doit veiller à ce qu’elle soit claire, accessible et fournie au moment de la collecte. Un bouton « continuer » ne peut pas servir de consentement à la publicité facultative. Lorsque le consentement est requis au titre du RGPD ou des règles ePrivacy applicables, demandez-le séparément et expliquez le choix dans son contexte.

:::

## Une revue de travail de la notice ParkLine

1. Lisez la notice comme un conducteur, pas comme un juriste. Pouvez-vous dire qui contrôle les données, pourquoi la localisation est collectée et combien de temps le reçu est conservé après une seule lecture ?
2. Associez chaque finalité de la notice à une base juridique du registre des activités de traitement. Une finalité sans base est un constat avant même la publication de la notice.
3. Vérifiez les destinataires par rapport à l’inventaire des kits de développement logiciel. Un identifiant publicitaire envoyé à un courtier est un destinataire que la notice doit couvrir.
4. Vérifiez la section des transferts. Si le prestataire d’analyse stocke des données en dehors de l’EEE, la notice doit le dire et nommer l’outil ou la décision d’adéquation.
5. Vérifiez la mention de conservation. « Aussi longtemps que nécessaire » n’est un critère que si la notice explique aussi comment le responsable du traitement décide.
6. Vérifiez les finalités facultatives. Le marketing et la mesure publicitaire exigent un choix distinct, et lorsque le consentement est la base, la notice doit expliquer le droit de retrait.
7. Vérifiez la première couche par rapport à la notice complète. Chaque finalité, destinataire et transfert de la première couche doit correspondre au texte intégral.
8. Consignez la version, la date et la personne qui l’a approuvée.

:::exam-lens Distinguer le contenu, le calendrier et la conception

Cet objectif vous demande de distinguer ce qui doit être dit, quand cela doit être dit et comment cela est présenté. Les règles de contenu et de calendrier sont exposées dans cippe-l-3C ; les décisions de conception sont au cœur de cette leçon. La décision de contenu repose sur la différence entre l’article 13 et l’article 14 : la source des données et les catégories de données relèvent de la collecte indirecte, tandis que l’élément relatif à l’exigence légale ou contractuelle relève de la collecte directe. La décision de calendrier repose sur le déclencheur le plus précoce : la collecte pour l’article 13, et pour l’article 14 le plus précoce entre un mois, la première communication ou la première divulgation. La décision de conception repose sur l’article 12(1) et 12(7) : un langage concis, intelligible et facilement accessible et des icônes facultatives. Les confusions fréquentes consistent à traiter une notice en couches comme une obligation légale plutôt que comme une technique de conception, à supposer qu’une notice peut être raccourcie en supprimant la base juridique, et à oublier qu’un changement de finalité exige une information avant le début du nouveau traitement.

:::
