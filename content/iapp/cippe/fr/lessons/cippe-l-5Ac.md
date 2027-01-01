---
id: cippe-l-5Ac
exam: cippe
lang: fr
title: "BYOD, comités d'entreprise et lancement d'alerte"
summary: "Explique comment concevoir un programme d'utilisation d'appareils personnels qui sépare les données personnelles et professionnelles, comment les comités d'entreprise et les représentants des salariés s'insèrent dans la décision, et comment exploiter un canal d'alerte qui protège l'identité de l'auteur du signalement."
review:
  expert: { by: "Hermes French technical review AI", date: "2027-01-01" }
  second: { by: "Hermes French editorial review AI", date: "2027-01-01" }
status: published
---

:::brief La revue des appareils mobiles et de la ligne d'alerte de Lumen Retail

Lumen Retail permet à 600 salariés du siège et à 120 responsables régionaux d'utiliser des téléphones personnels pour les courriels professionnels, les validations et les visites de magasins. L'équipe IT veut une gestion des appareils mobiles capable de lire les identifiants de l'appareil, les applications installées et la localisation, et d'effacer tout le téléphone en cas de perte. Par ailleurs, l'équipe conformité lance une ligne d'alerte et demande si les signalements peuvent être stockés dans le même système de dossiers que les réclamations RH. Le comité d'entreprise a demandé une présentation des deux projets.

:::

## Pourquoi le BYOD est une décision de protection des données

L'utilisation d'appareils personnels (BYOD) ressemble à un projet d'économies informatiques et se comporte comme un projet de protection des données. L'employeur gagne en souplesse et réduit le coût du matériel. Le salarié utilise un appareil familier et évite de porter deux téléphones. Le risque de conformité arrive lorsque les courriels professionnels, les dossiers clients et les jetons de validation côtoient les photos personnelles, les messages privés, les applications bancaires et les calendriers familiaux sur un même téléphone.

L'employeur est généralement le responsable du traitement pour les données de travail. Le salarié qui traite ces données sur un téléphone personnel n'est pas un sous-traitant. Un salarié agissant sous l'autorité de l'employeur relève de l'article 29, pas de l'article 28. L'article 5(2) rend le responsable du traitement chargé de démontrer la conformité, et l'article 32 exige des mesures techniques et organisationnelles appropriées. Une politique qui dit que les salariés doivent garder leur téléphone en sécurité n'est pas une mesure. Le chiffrement, le verrouillage de l'écran, la séparation en conteneur, les contrôles d'accès et la suppression à distance des données de travail sont des mesures.

La question de la base juridique exige une réponse claire. Pour les applications de travail que le salarié doit utiliser pour faire son métier, le contrat ou les intérêts légitimes sont plus réalistes que le consentement. Le consentement dans une relation de travail est fragile pour les mêmes raisons que dans tout autre processus RH : le salarié peut se sentir incapable de refuser. Les orientations de la Commission indiquent que le consentement n'est pas libre lorsqu'il existe un déséquilibre manifeste, et le guide du CEPD pour les petites entreprises indique que le consentement doit être libre, spécifique, éclairé et univoque. Si le salarié peut choisir entre un téléphone d'entreprise et un téléphone personnel, le choix est meilleur, mais la voie de l'appareil personnel exige tout de même une base juridique pour le traitement lui-même.

La minimisation des données guide la conception. L'employeur n'a pas besoin du carnet d'adresses personnel du salarié, de sa photothèque ni de ses applications personnelles installées. Il a besoin de savoir que l'appareil respecte la norme de sécurité, que le conteneur de travail est chiffré et que les données de travail peuvent être supprimées lorsque la personne part. Ne collectez que ce qui soutient ces objectifs.

## Concevoir la séparation : profil professionnel et effacement sélectif

La conception technique doit rendre la frontière entre données professionnelles et personnelles visible des deux côtés. Un conteneur ou un profil professionnel place les applications et données de travail dans un espace géré que l'employeur peut contrôler, tandis que les applications et fichiers personnels restent à l'extérieur. Le tableau compare les approches courantes.

| Choix de conception | Approche faible | Meilleure approche |
|---|---|---|
| Gestion des appareils | Accès administrateur complet aux applications, fichiers et localisation | Profil professionnel qui gère uniquement les applications et données de travail |
| Effacement en cas de perte | Effacement à distance de tout le téléphone | Effacement sélectif du conteneur de travail, expliqué à l'avance |
| Inventaire des applications | Collecter la liste complète des applications installées | Collecter uniquement les applications de travail gérées et la version du système d'exploitation |
| Surveillance | Lire les messages personnels ou la navigation personnelle | Journaliser l'accès dans le conteneur de travail uniquement |
| Usage personnel | Interdire tout usage personnel ou l'ignorer | Autoriser l'usage personnel hors du conteneur selon une politique claire |
| Départ | Laisser les données de travail sur l'appareil | Supprimer le compte professionnel et confirmer la suppression |

La politique doit indiquer en langage clair ce que l'IT peut voir et faire. Les salariés doivent savoir qu'un téléphone perdu déclenchera la suppression des courriels et fichiers professionnels, et que les photos et messages personnels ne seront pas touchés par un effacement sélectif. Si l'organisation ne peut pas garantir techniquement un effacement sélectif, elle doit le dire avant l'enregistrement de l'appareil plutôt que de découvrir la limite après un vol.

D'autres contrôles appartiennent à la norme : version minimale du système d'exploitation, verrouillage de l'écran, chiffrement, authentification multifacteur pour les applications de travail, liste d'applications approuvées, blocage du copier-coller entre le conteneur et le côté personnel, désactivation des sauvegardes locales des données de travail, et règle imposant de signaler un appareil perdu ou volé dans un délai fixé. Le délai est un choix de politique, pas une échéance légale.

La politique a aussi besoin d'une procédure de sortie. Le dernier jour travaillé, supprimez le compte professionnel, confirmez que le conteneur a disparu, récupérez les biens de l'entreprise et dites au salarié sortant ce qui reste sur l'appareil. Conservez une trace de la suppression. Si le salarié a installé une application de travail qui stocke des données localement hors du conteneur, l'organisation a une lacune à corriger.

## Associer les comités d'entreprise et les représentants des salariés

Les comités d'entreprise et les organismes représentatifs des salariés similaires se situent dans une couche juridique différente du RGPD. Leurs droits viennent du droit national du travail et des conventions collectives. Dans certains États membres, ils ont un droit d'information ; dans d'autres, ils doivent être consultés avant l'introduction d'une technologie de surveillance, et dans certains ils disposent d'un droit de codécision qui équivaut à une approbation. Le RGPD ne crée pas ces droits, et un accord du comité d'entreprise ne fournit pas à lui seul une base juridique au sens de l'article 6.

L'article 88 laisse aux États membres la possibilité d'adopter des règles plus spécifiques pour les traitements liés à l'emploi par la loi ou par convention collective. Sa liste comprend le recrutement, l'exécution du contrat, la gestion et l'organisation du travail, l'égalité et la diversité, la santé et la sécurité, la protection des biens de l'employeur ou des clients, les droits et avantages liés à l'emploi et la fin de la relation de travail. L'article 88(2) exige que ces règles comprennent des mesures appropriées et spécifiques protégeant la dignité humaine, les intérêts légitimes et les droits fondamentaux, en particulier en ce qui concerne la transparence, les transferts au sein d'un groupe et les systèmes de surveillance sur le lieu de travail.

Pour un déploiement BYOD, la séquence pratique consiste à briefer le comité d'entreprise tôt, à partager l'analyse d'impact et le projet de politique, à expliquer pourquoi les contrôles choisis sont proportionnés et quelles solutions de rechange ont été rejetées, et à consigner les retours et les modifications apportées. Il en va de même pour le suivi de localisation sur les téléphones personnels, les agents de gestion des appareils, les systèmes de ligne d'alerte et tout outil de surveillance. Une consultation tardive transforme souvent un projet technique en conflit de confiance.

La variation nationale est réelle. Un comité d'entreprise peut avoir un droit légal de codécider l'introduction d'un logiciel de surveillance dans un pays et seulement un droit d'information dans un autre. Vérifiez le droit local et la convention collective applicable. Dans les pays sans comité d'entreprise, les représentants des salariés ou les syndicats peuvent encore avoir des droits de consultation. Le DPO peut conseiller sur l'évaluation de protection des données, mais le DPO ne remplace pas l'organisme représentatif des salariés.

## Le lancement d'alerte : un traitement à haut risque

Un canal d'alerte collecte des signalements relatifs à la fraude, à la corruption, aux défaillances de sécurité, au harcèlement, à la discrimination, aux violations de données et aux représailles. Les signalements contiennent souvent des données de catégorie particulière sur l'auteur du signalement, la personne mise en cause ou les témoins. La santé, les convictions religieuses, l'appartenance syndicale, l'orientation sexuelle et des allégations d'infraction pénale peuvent tous apparaître dans un même courriel. Cela fait du canal un traitement à haut risque qui mérite une conception documentée.

La base juridique d'une ligne d'alerte privée est généralement les intérêts légitimes de l'article 6(1)(f), étayés par une évaluation de mise en balance qui reconnaît l'attente de confidentialité de l'auteur du signalement et les droits de la personne mise en cause. Lorsque le droit sectoriel impose un canal de signalement, l'obligation légale de l'article 6(1)(c) peut s'appliquer. Un organisme public peut s'appuyer sur la mission d'intérêt public ou l'obligation légale. Si un signalement contient des données de catégorie particulière, l'organisation a besoin d'une condition de l'article 9. Selon le droit national, les possibilités sont la condition relative aux demandes en justice de l'article 9(2)(f) ou la condition d'intérêt public important de l'article 9(2)(g) avec une loi à l'appui, et parfois la condition liée à l'emploi de l'article 9(2)(b). Les données relatives aux infractions pénales dans un signalement font aussi intervenir l'article 10.

Les règles de l'Union sur la protection des personnes qui signalent des violations du droit de l'Union, la directive (UE) 2019/1937, fixent des normes minimales pour les canaux de signalement internes, la protection contre les représailles et la confidentialité de l'identité de l'auteur du signalement. Les États membres l'ont mise en œuvre dans leur droit national, et les détails diffèrent : seuils d'organisations devant disposer d'un canal, organismes qui reçoivent les signalements, délais de retour et exceptions pour les services juridiques ou de sécurité. Vérifiez la mise en œuvre nationale plutôt que de supposer que le seul texte de la directive suffit.

## Protéger l'identité et traiter les signalements

La protection de l'identité est une exigence de conception, pas une promesse dans une politique. Un auteur de signalement n'utilisera pas un canal qui transmet le signalement au responsable hiérarchique mis en cause. Utilisez un système de gestion des dossiers distinct du dossier RH général, restreignez l'accès à des enquêteurs nommés, attribuez une référence de dossier au lieu d'utiliser le nom de l'auteur dans les objets des messages, et tenez un journal des personnes qui ont ouvert le dossier. Si un signalement est anonyme, acceptez-le et évaluez ce qui peut être instruit.

Les vérifications des conflits d'intérêts comptent. Un signalement visant un directeur financier ne peut pas être traité par son adjoint. Décidez à l'avance qui prend le relais lorsque le destinataire habituel est mis en cause ou lié au signalement. Des enquêteurs indépendants, ou un prestataire externe pour les dossiers sensibles, peuvent réduire le risque.

La séquence de traitement doit être écrite :

1. Recevoir le signalement par le canal confidentiel et en accuser réception conformément aux règles nationales.
2. Effectuer une vérification des conflits et désigner un enquêteur qui n'est pas mis en cause dans le signalement.
3. Trier le risque immédiat : sécurité, destruction de preuves, préjudice en cours ou infraction pénale.
4. Planifier l'enquête, collecter uniquement les preuves pertinentes et interroger les témoins selon le besoin d'en connaître.
5. Tenir l'auteur du signalement informé de l'avancement lorsque la loi l'exige et que la confidentialité le permet.
6. Décider du résultat, prendre les mesures correctives et consigner les motifs.
7. Clore le dossier, fixer une durée de conservation et supprimer le dossier à l'échéance.
8. Présenter des statistiques au conseil d'administration et au comité d'entreprise sans identifier les personnes.

La personne mise en cause dans un signalement a aussi des droits. Les demandes d'accès, de rectification et d'effacement doivent être traitées au titre du RGPD, mais le droit national peut restreindre ces droits pendant une enquête, et la divulgation de l'identité de l'auteur du signalement peut être refusée lorsque la confidentialité est protégée. Mettez en balance le droit à un processus équitable et la promesse de confidentialité, et prenez un avis juridique avant de divulguer des identités.

## Relier les trois sujets chez Lumen Retail

Lumen peut mener les deux projets sur une même voie de gouvernance sans fusionner les systèmes.

1. Cartographier les appareils et les rôles. Décider que l'employeur est responsable du traitement pour les données de travail dans le conteneur et que l'IT ne collectera pas les listes d'applications personnelles.
2. Choisir un outil de gestion des appareils en conteneur avec effacement sélectif. Fixer une courte conservation pour les journaux de conformité des appareils.
3. Rédiger la politique BYOD et une notice aux salariés qui explique ce que l'IT peut voir, ce qu'un effacement supprime et comment signaler un téléphone perdu.
4. Réaliser une analyse d'impact pour l'outil de gestion des appareils et pour toute fonction de localisation utilisée par les responsables régionaux.
5. Briefer le comité d'entreprise avec le résumé de l'évaluation, consigner ses questions et modifier la politique lorsque le retour identifie un risque réel.
6. Concevoir la ligne d'alerte dans un système de dossiers distinct avec des enquêteurs nommés, une règle de conflit, un accès chiffré et une durée de conservation.
7. Former les responsables à reconnaître un signalement, à le transmettre au canal et à éviter de l'instruire eux-mêmes.
8. Réviser les deux systèmes après six mois, à l'aide des journaux d'accès, des réclamations et des statistiques de dossiers.

Le résultat n'est pas un risque nul. C'est un ensemble de choix documentés : l'IT voit le conteneur de travail et l'état de conformité, le salarié garde les données personnelles hors de portée de l'employeur, le comité d'entreprise dispose d'une trace de la consultation, et la ligne d'alerte protège l'identité de l'auteur du signalement par des contrôles d'accès qui peuvent être testés.

:::exam-lens Séparer les questions d'appareil, de représentation et de signalement

Cet objectif vous demande de séparer trois décisions qui arrivent souvent dans un même projet : ce que l'employeur peut voir sur un appareil personnel, ce dont les représentants des salariés sont en droit de discuter, et comment un signalement de faute est protégé. Les questions BYOD portent sur la minimisation des données, la transparence, l'effacement sélectif et les mesures de sécurité. Les questions de comité d'entreprise portent sur le droit national du travail et les conventions collectives, pas sur la base juridique du RGPD. Les questions de lancement d'alerte portent sur une base juridique, les conditions des articles 9 et 10 lorsque le signalement contient des faits sensibles, la confidentialité de l'auteur et les contrôles d'accès. Les confusions courantes incluent de traiter l'approbation du comité d'entreprise comme une base juridique, de supposer que le consentement d'un salarié à l'effacement complet du téléphone est libre, et de placer les dossiers de la ligne d'alerte dans le même système que les dossiers RH ordinaires.

:::

:::warning Une ligne d'alerte qui identifie l'auteur du signalement

Un canal d'alerte échoue si l'identité de l'auteur du signalement est visible par la personne mise en cause ou par le responsable hiérarchique qui administre la boîte de réception. Gardez le dossier dans un système distinct avec des accès fondés sur les rôles, utilisez une référence de dossier au lieu d'un nom lorsque c'est possible et consignez qui a ouvert le fichier. Si le droit national exige une divulgation pendant une enquête, prenez un avis juridique et documentez la décision. Ne promettez la confidentialité que dans la mesure où l'organisation peut réellement l'assurer.

:::
