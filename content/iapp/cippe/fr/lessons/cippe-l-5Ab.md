---
id: cippe-l-5Ab
exam: cippe
lang: fr
title: "Surveillance du lieu de travail et prévention des pertes de données"
summary: "Montre comment séparer la surveillance de sécurité de la surveillance du lieu de travail, appliquer le test de proportionnalité du RGPD et les règles de confidentialité de la directive ePrivacy, et documenter une évaluation de la surveillance avant la mise en service d'un outil."
review:
  expert: { by: "Hermes French technical review AI", date: "2027-01-01" }
  second: { by: "Hermes French editorial review AI", date: "2027-01-01" }
status: published
---

:::brief Le projet pilote de prévention des pertes de données de Halden Manufacturing

Halden Manufacturing exploite trois usines et un centre de services partagés. Après un incident évité de peu où un fichier de conception a été copié sur une clé USB personnelle, l'équipe de sécurité propose un outil de prévention des pertes de données qui analyse chaque pièce jointe de courriel, journalise chaque copie de fichier et prend des captures d'écran lorsqu'un mot-clé apparaît. L'outil fonctionnerait sur les ordinateurs portables du bureau et les terminaux d'atelier. Le comité d'entreprise a demandé la finalité, la base juridique, qui lit les alertes et combien de temps les captures d'écran sont conservées. Le pilote doit démarrer dans quatre semaines.

:::

## À quoi sert la surveillance, et ce qu'elle ne doit pas devenir

La surveillance de sécurité existe pour détecter un risque défini : des données qui quittent le réseau, un logiciel malveillant, un accès non autorisé, un usage abusif de comptes à privilèges ou le vol de conceptions et de listes de clients. Un outil de prévention des pertes de données peut bien servir cette finalité lorsque ses règles correspondent au risque et que sa sortie va à un enquêteur nommé. Le même outil devient une surveillance lorsqu'il enregistre tout, conserve le contenu indéfiniment et alimente les évaluations de performance.

Les principes du RGPD à l'article 5 posent le cadre. Les données à caractère personnel doivent être traitées de manière licite, loyale et transparente. Elles doivent être collectées pour des finalités déterminées, explicites et légitimes, limitées à ce qui est nécessaire, conservées seulement le temps requis et protégées par une sécurité appropriée. La loyauté est le principe qui échoue en premier dans les projets de surveillance, car les salariés apprennent souvent l'existence d'un outil par un collègue plutôt que par leur employeur.

La dérive fonctionnelle est le risque pratique. Une règle conçue pour repérer une grille tarifaire divulguée commence à signaler des bulletins syndicaux. Une capture d'écran prise sur une alerte de fraude finit dans un dossier disciplinaire sur les présences. L'organisation doit consigner par écrit les usages autorisés des données de surveillance et faire dépendre tout second usage d'une nouvelle évaluation, pas d'une modification discrète de la configuration de l'outil.

## Les bases juridiques de la surveillance

Le consentement du salarié est rarement une base fiable pour la surveillance. Les orientations de la Commission citent la relation entre l'employeur et le salarié comme exemple de déséquilibre manifeste, et le guide du CEPD pour les petites entreprises indique que les salariés ne sont en principe pas en mesure de consentir librement au traitement de leur employeur. Un formulaire de consentement joint au déploiement d'ordinateurs portables ne règle pas ce problème.

Pour un employeur privé, les intérêts légitimes de l'article 6(1)(f) constituent la base habituelle. Ils exigent une évaluation documentée. L'intérêt doit être réel et licite, par exemple protéger la propriété intellectuelle ou prévenir la fraude. Le traitement doit être nécessaire, ce qui signifie qu'un contrôle moins intrusif ne suffira pas. L'étape de mise en balance doit peser les attentes raisonnables du salarié, la sensibilité des données, l'étendue et la durée de la surveillance, et les conséquences pour le salarié.

L'obligation légale de l'article 6(1)(c) peut couvrir la journalisation exigée par des règles sectorielles, comme les registres qu'une entreprise réglementée doit conserver ou les contrôles de sécurité imposés dans une usine. Identifiez la loi précise et le document qu'elle demande. Le contrat de l'article 6(1)(b) convient rarement à la surveillance, car observer un salarié n'est pas nécessaire à l'exécution du contrat de travail. Les employeurs du secteur public peuvent s'appuyer sur la mission d'intérêt public de l'article 6(1)(e) lorsque la loi le prévoit.

Des données de catégorie particulière peuvent apparaître dans la sortie de la surveillance. Une capture d'écran peut montrer un rendez-vous médical, une pratique religieuse ou un message syndical. Une alerte de prévention des pertes de données peut citer les informations de santé d'un client. Évitez de capturer ces éléments lorsque c'est possible et ne les traitez pas davantage sans condition de l'article 9. La conception la plus sûre garde le contenu hors du journal tant qu'une alerte n'est pas confirmée.

## La proportionnalité en pratique : concevoir le contrôle

La proportionnalité est une décision de conception, pas un paragraphe rédigé après la configuration de l'outil. Le tableau compare des contrôles courants et les questions à poser avant de les activer.

| Contrôle | Finalité de sécurité | Données collectées | Question de proportionnalité |
|---|---|---|---|
| Analyse des pièces jointes de courriel | Empêcher la sortie de données par courriel | Expéditeur, destinataire, nom de fichier, correspondance de règle | L'outil peut-il agir d'abord sur les métadonnées et n'ouvrir le contenu qu'en cas d'alerte confirmée ? |
| Blocage des ports USB | Empêcher la copie sur support amovible | Identifiant de l'appareil, nom de fichier, heure | Des exceptions approuvées sont-elles disponibles pour un travail légitime ? |
| Filtrage web | Bloquer les logiciels malveillants et les contenus illégaux | URL, utilisateur, heure | L'organisation bloque-t-elle des catégories ou journalise-t-elle chaque page visitée ? |
| Capture d'écran sur alerte | Enquêter sur une action à haut risque | Capture de la fenêtre active | La capture est-elle déclenchée par une règle étroite plutôt que par un enregistrement continu ? |
| Journaux de badges et de portes | Sécurité physique | Numéro de badge, porte, heure | Le journal est-il examiné sous forme agrégée sauf pendant une enquête ? |
| Tableau de bord de productivité | Mesurer le rendement | Utilisation des applications, temps d'inactivité, frappes clavier | L'outil est-il nécessaire au poste, ou s'agit-il d'une surveillance des performances ? |

L'option la moins intrusive qui répond au risque est celle à choisir. Bloquer un transfert de fichier est moins intrusif qu'enregistrer chaque écran. Enregistrer les métadonnées est moins intrusif que lire le contenu des messages. Agréger les alertes par équipe est moins intrusif que classer les individus. Une enquête ciblée après un soupçon précis est moins intrusive qu'une surveillance continue de tous.

La conception des accès compte autant que la collecte des données. Nommez les enquêteurs, limitez la file d'attente à eux, exigez un second relecteur avant d'ouvrir un contenu, journalisez chaque accès à une capture d'écran ou à un message, et gardez les données de surveillance hors du dossier RH général. La conservation doit être courte et liée à la finalité : le temps d'enquêter sur une alerte et de clore un dossier, puis la suppression. Un délai par défaut de trente jours est un choix de politique, pas une règle légale ; la raison de cette durée appartient à l'évaluation.

## La couche ePrivacy pour les communications

La directive ePrivacy ajoute une règle distincte pour les communications. L'article 5 exige que les États membres garantissent la confidentialité des communications et des données de trafic associées sur les réseaux de communications publics et les services de communications électroniques accessibles au public. Il interdit l'écoute, l'interception, le stockage ou toute autre interception ou surveillance des communications et des données de trafic associées par quiconque autre que les utilisateurs, sans le consentement de ceux-ci, sauf autorisation légale conformément à l'article 15(1).

La question de savoir si les systèmes de courriel et de téléphonie propres à un employeur relèvent de cette relation de fournisseur dépend du droit national qui a transposé la directive. De nombreux États membres appliquent les règles de confidentialité aux communications de l'employeur également. Ne supposez pas que la propriété du serveur de messagerie donne à l'employeur les mains libres pour lire les boîtes aux lettres. Vérifiez la loi nationale de transposition et toute règle sectorielle avant de surveiller le contenu des courriels, les enregistrements d'appels ou le trafic de messagerie.

L'article 5(3) de la directive couvre le stockage d'informations ou l'accès à des informations stockées dans l'équipement terminal, comme un ordinateur portable, un téléphone ou un terminal d'atelier. Un agent de gestion des appareils, une extension de navigateur ou un cache local peuvent relever de cette règle, qui exige une information claire et complète et le droit de refuser, sauf pour le stockage strictement nécessaire à la transmission d'une communication ou à la fourniture d'un service explicitement demandé par l'utilisateur. Déployer un agent sur les appareils des salariés exige donc à la fois une base RGPD et une vérification de la règle sur l'équipement terminal.

L'article 15(1) permet aux États membres d'adopter des mesures législatives qui restreignent la portée de la règle de confidentialité lorsque la restriction est nécessaire, appropriée et proportionnée dans une société démocratique pour sauvegarder la sécurité nationale, la défense, la sécurité publique, ou pour la prévention, l'investigation, la détection et la poursuite des infractions pénales. Le droit national varie. Pour un employeur, la question pratique est de savoir si le droit national du travail ou des communications permet la surveillance précise, et quelle consultation ou approbation il exige.

## Dire aux salariés ce qui se passe

La transparence n'est pas une page de l'intranet que personne ne lit. Les salariés doivent comprendre ce qui est surveillé, pourquoi, comment les données sont utilisées, qui peut les voir et combien de temps elles sont conservées. L'article 13 du RGPD fixe le contenu pour les données collectées auprès de la personne : l'identité du responsable du traitement, les finalités et la base juridique, les destinataires, la conservation, les droits et toute prise de décision automatisée. L'article 14 ajoute les catégories de données à caractère personnel et la source lorsque les données viennent d'un tiers. L'article 5(1)(a) ajoute la norme de loyauté, ce qui signifie que la notice doit être intelligible pour les personnes concernées.

Une notice utilisable répond à des questions concrètes. Le contenu des courriels est-il lu, ou seulement les pièces jointes qui déclenchent une règle ? L'outil enregistre-t-il chaque site web, ou seulement les catégories bloquées ? Un responsable peut-il voir l'historique des alertes d'une personne ? Que se passe-t-il si une alerte est un faux positif ? Qui décide si une alerte va aux RH ? Les salariés doivent aussi savoir comment demander l'accès à leurs données et comment introduire une réclamation.

Le moment compte. Publiez la notice avant le début du pilote, informez les chefs d'équipe et fournissez un court résumé en complément de la politique complète. Mettez la notice à jour lorsqu'une règle change ou qu'un nouvel outil est ajouté. Si un comité d'entreprise ou un organisme représentatif des salariés dispose d'un droit d'information ou de consultation en vertu du droit national ou d'une convention collective, associez-le tôt, partagez l'évaluation et consignez les questions et les réponses.

Des tiers apparaissent aussi dans les données de surveillance. Un courriel analysé peut contenir les coordonnées bancaires d'un client ou les informations de santé d'un candidat. Un enregistrement d'appel capture les deux côtés de la conversation. La notice destinée aux clients et aux partenaires peut devoir être mise à jour lorsque l'enregistrement des appels ou l'analyse des courriels commence, et la durée de conservation de ces enregistrements doit couvrir à la fois le RGPD et les règles sectorielles.

## Évaluer la surveillance avant la mise en service

Une analyse d'impact relative à la protection des données (AIPD) est le bon véhicule pour un nouveau système de surveillance. L'article 35(1) s'applique lorsqu'un traitement, en particulier s'il recourt à de nouvelles technologies, est susceptible d'engendrer un risque élevé pour les droits et libertés des personnes. La surveillance systématique des salariés peut atteindre ce seuil, et l'article 35(3) énumère des cas précis comme le traitement à grande échelle de catégories particulières et la surveillance systématique, à grande échelle, d'une zone accessible au public. Même lorsqu'un cas énuméré ne correspond pas, le test général du risque élevé doit être documenté.

L'évaluation doit couvrir la séquence suivante :

1. Décrire l'opération de surveillance : l'outil, les règles, les données capturées, les appareils et les personnes concernées.
2. Énoncer le risque de sécurité et la finalité, y compris ce qui se passerait sans le contrôle.
3. Cartographier le flux de données : où les données sont collectées, stockées, examinées, partagées avec un fournisseur et supprimées.
4. Identifier la base juridique et toute condition ePrivacy ou de droit national du travail.
5. Tester la nécessité et la proportionnalité : lister les solutions moins intrusives envisagées et pourquoi elles ont été rejetées.
6. Évaluer les risques pour les salariés et les tiers, y compris l'exposition de catégories particulières, les faux positifs et la dérive fonctionnelle.
7. Définir les garanties : rôles d'accès, révision, conservation, transparence, formation et voie de réclamation.
8. Consigner la décision, l'approbateur, le résultat de la consultation et une date de révision.

Si l'évaluation laisse un risque élevé résiduel que les garanties ne peuvent pas réduire, l'article 36 exige une consultation préalable de l'autorité de contrôle avant le début du traitement. Cette étape est rare, mais l'évaluation doit indiquer explicitement si le risque résiduel est acceptable.

## Traiter les alertes et les enquêtes

Le processus d'enquête est l'endroit où un outil proportionné peut encore devenir disproportionné. Triez les alertes selon la gravité de la règle. Un transfert à haut risque confirmé est confié à un enquêteur nommé ; une correspondance de mot-clé à faible confiance est vérifiée et close. Ne laissez pas les enquêteurs parcourir la file par curiosité. Consignez qui a ouvert quelle alerte, quand et pourquoi.

Gardez l'enquête de sécurité séparée de tout processus RH ou disciplinaire. L'équipe de sécurité établit ce qui s'est passé ; les RH décident des conséquences sur l'emploi selon leur propre politique et le droit national. Si des preuves sont conservées, consignez la raison, la durée et l'approbateur, et supprimez-les lorsque l'affaire est close. Ne réutilisez pas les données de prévention des pertes de données pour la gestion des performances ou le suivi des présences sans une nouvelle évaluation.

Les mesures techniques et organisationnelles s'appliquent au système de surveillance lui-même. Le guide du CEPD pour les petites entreprises demande aux responsables du traitement et aux sous-traitants de mettre en place des mesures techniques et organisationnelles appropriées qui atteignent un niveau de sécurité adapté au contexte. Pour une plateforme de prévention des pertes de données, cela signifie un stockage chiffré, des accès fondés sur les rôles, des pistes d'audit, un support fournisseur sécurisé et un contrat avec le fournisseur en tant que sous-traitant au titre de l'article 28. Si le fournisseur héberge ou assure le support de l'outil hors de l'EEE, vérifiez la voie de transfert avant le pilote.

Enfin, révisez la surveillance chaque année. Examinez les règles qui se sont déclenchées, le taux de faux positifs, les données conservées, le journal des accès et toute réclamation. Supprimez les règles qui ne servent plus la finalité. Un système de surveillance qui n'est jamais révisé tend à grossir.

:::exam-lens Séparer la surveillance de sécurité de la surveillance des personnes

Cet objectif vous demande de séparer un contrôle de sécurité de la surveillance du lieu de travail et de nommer l'instrument qui gouverne chaque couche. Le RGPD couvre le traitement des données à caractère personnel des salariés : finalité, base juridique, proportionnalité, transparence et analyse d'impact. La directive ePrivacy et sa mise en œuvre nationale couvrent la confidentialité des communications et l'accès à l'équipement terminal. L'article 88 et le droit national du travail ajoutent des conditions propres au lieu de travail et des droits de consultation. Les confusions courantes sont de supposer que l'employeur possède le serveur de messagerie et peut tout lire, de traiter le consentement comme la base habituelle, de juger un outil proportionné parce qu'il s'agit d'un contrôle de sécurité, et d'oublier qu'une capture d'écran peut contenir des données de catégorie particulière d'un tiers. Un scénario peut demander la première étape manquante, qui est généralement une finalité documentée et un test de proportionnalité avant la mise en service de l'outil.

:::

:::predict Une équipe de sécurité veut enregistrer en continu l'écran de chaque salarié pour pouvoir examiner tout incident après coup. La finalité annoncée est la prévention des pertes de données. Le contrôle est-il proportionné ?

Non. L'enregistrement continu des écrans capture bien plus que ce que le risque exige, y compris des messages personnels, des informations de santé et un travail sans rapport. Une conception proportionnée bloque ou signale des actions à haut risque précises, conserve les métadonnées lorsque c'est possible, n'examine le contenu qu'en cas d'alerte confirmée et limite l'accès à des enquêteurs nommés. L'équipe doit consigner pourquoi les options moins intrusives ont été rejetées et fixer une courte durée de conservation pour tout contenu capturé.

:::
