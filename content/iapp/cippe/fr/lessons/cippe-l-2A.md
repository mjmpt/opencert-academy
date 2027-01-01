---
id: cippe-l-2A
exam: cippe
lang: fr
title: "Données à caractère personnel, données sensibles et catégories particulières"
summary: "Définit les données à caractère personnel et l’identifiabilité au titre de l’article 4, distingue les données anonymes des données pseudonymisées et explique les catégories particulières de l’article 9 ainsi que les données relatives aux infractions de l’article 10."
review:
  expert: { by: "Hermes French technical review AI", date: "2027-01-01" }
  second: { by: "Hermes French editorial review AI", date: "2027-01-01" }
status: published
---

:::brief Revue des données de fidélité de Helio Retail

Helio Retail gère un programme de fidélité dans 40 magasins et une boutique en ligne. Lors d’une revue de fournisseur, l’équipe vie privée reçoit un export marketing qui remplace l’adresse électronique de chaque client par un hachage avec clé, conserve le numéro de carte de fidélité et ajoute une colonne indiquant si le client a demandé un gâteau d’anniversaire sans gluten. Le responsable du CRM affirme que l’export est anonyme puisque les adresses électroniques ont disparu. Le responsable des opérations des magasins demande si une liste distincte des employés qui se sont inscrits à la clinique de vaccination contre la grippe de l’entreprise constitue des données RH ordinaires. Les deux réponses dépendent de ce qui compte comme données à caractère personnel, de ce qui compte comme données de catégories particulières et de la place des données relatives aux infractions pénales.

:::

## L’article 4 comme point de départ : les données qui concernent une personne

Le RGPD s’applique aux données à caractère personnel. L’article 4, paragraphe 1, les définit comme toute information se rapportant à une personne physique identifiée ou identifiable, la personne concernée. Un nom est évident, mais un numéro de carte de fidélité, un identifiant d’appareil, une adresse IP ou un historique de localisation peuvent aussi désigner une personne. La définition couvre également des éléments propres à l’identité physique, génétique, mentale, économique, culturelle ou sociale d’une personne, de sorte qu’un code postal, un intitulé de poste et un historique d’achats peuvent identifier quelqu’un alors qu’aucun nom n’apparaît.

La question est de savoir si une personne peut être identifiée, directement ou indirectement. Une fiche CRM nominative est un cas direct. Des relevés de compteur rattachables à un foyer et aux personnes qui y vivent constituent un cas indirect.

Le considérant 26 ajoute le test pratique : il faut tenir compte de tous les moyens raisonnablement susceptibles d’être utilisés, par le responsable du traitement ou par un autre, pour identifier la personne directement ou indirectement. Ce test examine des facteurs objectifs comme le coût, le temps et la technologie disponible. L’identifiabilité dépend du contexte. Un jeu de données difficile à réidentifier aujourd’hui peut ne plus l’être après l’apparition d’une nouvelle source de données.

## Données anonymes, données pseudonymisées et l’espace entre les deux

Le RGPD ne s’applique pas aux informations anonymes : les informations qui ne se rapportent pas à une personne identifiée ou identifiable, ou les données à caractère personnel rendues anonymes de telle manière que la personne n’est plus identifiable. Une véritable anonymisation est un seuil élevé.

La pseudonymisation est différente. L’article 4, paragraphe 5, la décrit comme le traitement de données à caractère personnel de telle façon que celles-ci ne puissent plus être attribuées à une personne concernée précise sans avoir recours à des informations supplémentaires, ces informations supplémentaires étant conservées séparément et protégées par des mesures techniques et organisationnelles. Les données pseudonymisées restent des données à caractère personnel. Le considérant 26 traite les données pouvant être attribuées à une personne au moyen d’informations supplémentaires comme des informations sur une personne identifiable.

| Jeu de données | Toujours des données à caractère personnel ? | Pourquoi | Traitement |
|---|---|---|---|
| Nom, adresse et historique de commandes d’un client | Oui | Identification directe | Toutes les obligations du RGPD |
| Identifiant de fidélité et hachage d’adresse électronique avec clé, clé conservée séparément | Oui | La clé permet la réidentification | Pseudonymisé, le RGPD s’applique |
| Totaux agrégés par magasin, petites cellules supprimées | Non, si réellement anonyme | Aucune personne ne peut être isolée | Hors du champ du RGPD, examiner la méthode |

L’export de Helio se situe dans la deuxième ligne. Supprimer l’adresse électronique modifie le profil de risque, pas le statut juridique du fichier tant que la clé existe et que le numéro de fidélité désigne un compte.

## Les catégories particulières au titre de l’article 9

L’article 9, paragraphe 1, interdit le traitement des catégories particulières de données à caractère personnel, sauf si une condition de l’article 9, paragraphe 2, s’applique. La liste est fixe. Elle couvre les informations révélant l’origine raciale ou ethnique, les opinions politiques, les convictions religieuses ou philosophiques et l’appartenance syndicale. Elle couvre aussi les données génétiques, les données biométriques utilisées pour une identification unique, les données concernant la santé et les données concernant la vie sexuelle ou l’orientation sexuelle d’une personne. Le guide du CEPD pour les petites entreprises qualifie ces catégories de données sensibles et traite la règle comme une interdiction, non comme un choix libre.

La catégorie dépend de ce que les données révèlent, pas de la raison de leur collecte. Une préférence alimentaire notée « sans porc » dans un système de cantine peut révéler une conviction religieuse. Un justificatif d’absence pour maladie révèle l’état de santé. Une photographie n’est pas une donnée biométrique en soi ; elle devient une donnée biométrique au sens de l’article 4, paragraphe 14, lorsqu’un traitement technique spécifique permet ou confirme l’identification unique, comme une empreinte de reconnaissance faciale. Les données concernant la santé au sens de l’article 4, paragraphe 15, couvrent la santé physique ou mentale, y compris les soins, lorsqu’elles révèlent l’état de santé.

L’article 9, paragraphe 2, énumère les conditions qui lèvent l’interdiction :

1. Consentement explicite pour des finalités déterminées, sauf si la loi interdit cette voie.
2. Obligations en matière d’emploi ou de protection sociale prévues par la loi ou une convention collective avec des garanties.
3. Intérêts vitaux lorsque la personne ne peut pas consentir.
4. Activités légitimes d’un organisme à but non lucratif poursuivant un objectif politique, philosophique, religieux ou syndical, pour ses membres et contacts réguliers.
5. Données manifestement rendues publiques par la personne concernée.
6. Constatation, exercice ou défense de droits en justice ou procédures devant les tribunaux.
7. Intérêt public important fondé sur la loi avec des garanties.
8. Médecine du travail, diagnostic, soins ou gestion des systèmes de santé, en vertu de la loi ou d’un contrat avec un professionnel de la santé soumis au secret professionnel.
9. Intérêt pour la santé publique fondé sur la loi avec des garanties.
10. Archivage, recherche ou statistiques au titre de l’article 89, paragraphe 1, avec des garanties.

Plusieurs conditions dépendent de la loi, et l’article 9, paragraphe 4, permet aux États membres d’ajouter des conditions pour les données génétiques, biométriques et concernant la santé. Un même traitement peut être autorisé dans un pays et restreint dans un autre ; vérifiez donc le droit national.

## Condamnations pénales et infractions : l’article 10

L’article 10 couvre les données à caractère personnel relatives aux condamnations pénales et aux infractions, ou aux mesures de sûreté connexes. Il ne crée pas une interdiction générale assortie d’une liste d’exceptions comme l’article 9. Il encadre le canal. Le traitement fondé sur l’article 6, paragraphe 1, ne peut être effectué que sous le contrôle d’une autorité publique, ou lorsque le droit de l’Union ou le droit d’un État membre l’autorise et prévoit des garanties appropriées pour les droits et libertés des personnes concernées. Un registre complet des condamnations pénales ne peut être tenu que sous le contrôle d’une autorité publique.

Pour un employeur ou un détaillant, c’est une porte étroite. Demander à un candidat d’obtenir un extrait de casier judiciaire et de remettre le résultat n’est pas automatiquement licite. Un processus de vérification a besoin d’une base juridique dans le droit de l’État membre et de garanties appropriées, et l’employeur doit collecter seulement ce que le poste exige.

## Une séquence de décision appliquée à Helio

Utilisez les questions dans l’ordre.

1. Une personne peut-elle être identifiée au moyen de moyens raisonnablement susceptibles d’être utilisés ? Si non, le RGPD ne s’applique pas. Documentez le test et révisez-le lorsque les données ou la technologie changent.
2. Les données sont-elles pseudonymisées plutôt qu’anonymes ? Si oui, elles restent dans le champ et la clé devient une mesure de sécurité.
3. Les données révèlent-elles une catégorie particulière au titre de l’article 9, paragraphe 1 ? Si oui, identifiez une base juridique de l’article 6 et une condition de l’article 9, paragraphe 2, et vérifiez le droit national.
4. Les données concernent-elles des condamnations pénales ou des infractions au titre de l’article 10 ? Si oui, confirmez la voie de l’autorité publique ou la loi qui l’autorise avec des garanties.
5. Appliquez les principes : limitation des finalités, minimisation des données, exactitude, limitation de la conservation et sécurité. Pour l’export de Helio, la note sur le gâteau peut révéler une préoccupation de santé et constitue une donnée de santé de catégorie particulière si elle révèle l’état de santé de la personne ; le numéro de fidélité maintient le fichier comme donnée à caractère personnel et la liste de vaccination exige une condition de l’article 9, paragraphe 2, comme la médecine du travail ou, lorsque le droit national le permet, les garanties du droit du travail.

La colonne sur le gâteau montre la minimisation des données en pratique. Un indicateur « gâteau d’anniversaire demandé » suffit ; une note indiquant « sans gluten » révèle une préoccupation de santé et fait entrer l’export dans l’article 9.

:::warning Le hachage n’est pas une anonymisation

Un hachage ou un jeton remplace un identifiant direct par une valeur. Si l’organisation conserve une clé, une table de correspondance ou un autre jeu de données permettant d’associer le jeton à une personne, les données sont pseudonymisées et restent des données à caractère personnel. Traitez la clé comme un actif distinct à accès contrôlé, avec sa propre durée de conservation. Si la clé est détruite, réévaluez si les données restantes peuvent encore être reliées par des combinaisons d’attributs. Ne qualifiez pas un fichier d’anonyme dans un contrat, une notice de confidentialité ou un questionnaire fournisseur sans que cette réévaluation soit consignée.

:::

## Lire correctement les frontières

| Question | Catégorie particulière de l’article 9 | Données relatives aux infractions de l’article 10 |
|---|---|---|
| Structure | Interdiction, puis conditions au paragraphe 2 de l’article 9 | Encadrement du canal par une autorité publique ou une loi d’autorisation |
| Exemples | Santé, empreintes biométriques, religion, appartenance syndicale | Condamnations, infractions, mesures de sûreté |
| Étape supplémentaire | Base de l’article 6 et condition de l’article 9, paragraphe 2, et vérification du droit au titre du paragraphe 4 de l’article 9 | Confirmer l’autorité ou la loi avec des garanties |
| Responsable habituel | RH, équipes cliniques, DPO | Sécurité, RH, fonctions réglementées |

Les catégories peuvent se recouper dans un même fichier. Un journal d’incident de sécurité peut contenir des détails de santé sur une personne blessée et des notes sur un rapport de police. Traitez chaque élément selon sa propre règle.

:::exam-lens Séparer le champ, la catégorie et la condition

Cet objectif vous demande de distinguer le champ, la catégorie et la condition. Le champ : l’information est-elle des données à caractère personnel, ou a-t-elle été anonymisée ? La catégorie : s’agit-il de données à caractère personnel ordinaires, de données de catégories particulières au titre de l’article 9 ou de données relatives aux infractions au titre de l’article 10 ? La condition : quelle base de l’article 6 et, le cas échéant, quelle condition de l’article 9, paragraphe 2, s’applique ? Les confusions courantes consistent à traiter un hachage comme anonyme, à traiter tout fait sensible comme une catégorie particulière, à oublier que l’article 9 est une interdiction plutôt qu’un menu et à supposer que le consentement seul résout une question de l’article 10. Procédez dans cet ordre : déterminez si l’information est une donnée à caractère personnel, vérifiez si l’article 9 ou l’article 10 s’applique, puis choisissez la base juridique et la condition pertinentes.

:::
