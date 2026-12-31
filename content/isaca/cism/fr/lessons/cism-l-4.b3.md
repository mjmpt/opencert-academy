---
id: cism-l-4.b3
exam: cism
lang: fr
title: Confiner les incidents sans étendre le préjudice métier
summary: Choisir des actions opportunes et proportionnées qui limitent la propagation et préservent les services et preuves essentiels.
---

## Limiter la propagation tout en préservant l’exploitation essentielle

Le confinement empêche un incident de se propager ou de causer davantage de préjudice. C’est une décision de gestion immédiate prise dans l’incertitude. Les options peuvent consister à isoler un hôte, désactiver un compte, restreindre un parcours réseau, bloquer un service ou renforcer la surveillance. Le choix dépend de la menace, des preuves, de l’impact métier, de la sécurité et de l’autorité.

Un poste de travail est touché dans l’usine et le responsable des opérations demande la déconnexion de tout le réseau. Cela peut arrêter les communications, mais aussi interrompre des contrôles de production ou de sécurité. L’équipe de sécurité détermine rapidement le rôle du poste, le comportement observé, les connexions et les signes de propagation. Le commandant d’incident se coordonne avec les responsables des opérations et de la sécurité avant de choisir le périmètre.

Le confinement est opportun et proportionné. Un retard peut aggraver le préjudice. Une action trop large peut provoquer une panne ou détruire des preuves. Utilisez les actions préapprouvées lorsqu’elles conviennent. Escaladez si l’impact dépasse l’autorité de l’intervenant ou si les risques de sécurité et de production exigent une décision exécutive.

## Choisir un niveau de confinement adapté

Le confinement peut être local ou étendu. On peut isoler un seul terminal qui ne soutient pas de processus critique. Une identité compromise peut être désactivée ou restreinte. Un parcours réseau malveillant peut être bloqué. Un site entier peut nécessiter une isolation si les preuves montrent une large propagation et si le risque justifie l’interruption.

| Option | Avantage potentiel | Risque à examiner |
| --- | --- | --- |
| Isoler un hôte | Limite la propagation locale | Peut interrompre une fonction de production ou détruire des preuves |
| Restreindre un compte | Empêche l’usage abusif des identifiants | Peut bloquer une identité utilisateur ou de service critique |
| Bloquer un parcours réseau | Empêche les communications | Peut toucher du trafic métier sans rapport |
| Isoler un site | Peut limiter une large propagation | Peut perturber sécurité, production et reprise |
| Renforcer la surveillance | Maintient le service et recueille des preuves | Peut laisser l’activité continuer si la menace est active |

Avant d’agir, identifiez les effets attendus, le retour arrière, l’autorisation et la vérification. Pour une action urgente, utilisez la voie d’urgence documentée et consignez le motif. La réussite d’une commande ne prouve pas l’efficacité du confinement. Vérifiez le comportement observé et l’état du service.

## Préserver les preuves pendant le confinement

Le confinement peut modifier les systèmes. L’isolation change l’état réseau. La désactivation d’un compte peut toucher les sessions. Une réinstallation peut effacer des artefacts. Coordonnez-vous avec l’équipe d’enquête pour préserver les preuves pertinentes lorsque c’est possible. Ne retardez pas une mesure critique uniquement pour recueillir tous les artefacts, mais consignez ce qui a changé et quand.

Pour le poste de l’usine, recueillez si possible et sans risque les alertes, processus, connexions et heures utiles avant l’isolation, selon la décision du responsable d’incident. Consignez l’identité de l’appareil, son propriétaire, son emplacement et l’action. Si la sécurité de production est menacée, confinez d’abord et préservez ce qui reste après stabilisation.

Utilisez un dossier de cas pour les approbations et résultats. Indiquez qui a demandé l’action, qui l’a autorisée, le périmètre touché, les preuves utilisées et la vérification faite ensuite. Cela soutient la revue et aide les équipes à lever sans risque les restrictions provisoires.

## Coordonner les propriétaires métier et techniques

Le confinement exige une expertise technique et un contexte métier. Les intervenants sécurité comprennent les indicateurs et comportements de menace. Les opérations connaissent les dépendances des processus. Les propriétaires évaluent les effets sur les clients et la production. Le juridique ou la vie privée peut guider les preuves et la communication.

Ne confondez pas la consultation avec une raison de retarder inutilement l’action. Établissez les contacts et actions préapprouvées à l’avance. Si une action immédiate relève de l’autorité déléguée, intervenez puis informez les propriétaires selon le plan. Si la décision dépasse le seuil, escaladez avec des options claires et l’urgence.

L’usine peut posséder une voie d’isolation segmentée sûre qui bloque le poste tout en préservant les communications requises du contrôleur. Les opérations confirment la dépendance. La sécurité examine les indicateurs. Le commandant d’incident autorise une action limitée et fixe une heure de revue.

## Vérifier et adapter

Après le confinement, vérifiez l’arrêt de l’activité, l’impact éventuel sur d’autres systèmes et la sécurité d’exploitation du service. Surveillez les parcours alternatifs et nouveaux indicateurs. Mettez à jour le périmètre selon les preuves.

Si la première action ne suffit pas, élargissez ou modifiez le confinement. Si elle cause un effet imprévu, utilisez le retour arrière ou un autre contrôle. Consignez le motif de la décision modifiée. Le plan permet une nouvelle évaluation au lieu de considérer le premier choix comme définitif.

Les restrictions temporaires ont un propriétaire et une condition de fin. Ne laissez pas indéfiniment un compte isolé ou un parcours bloqué sans revue. Avant la levée du confinement, le responsable d’incident se coordonne avec la reprise et les propriétaires métier. Confirmez que la menace est traitée et que les accès peuvent être rétablis sans risque.

## Appliquer la perspective de l’examen

Pour confiner un incident, évaluez la propagation, les preuves, l’impact sur le service, la sécurité et l’autorité. Choisissez l’action efficace la plus limitée qui réduit le préjudice et préserve le fonctionnement essentiel, sauf si les preuves justifient des mesures plus larges. Documentez la décision et vérifiez le résultat.

Une bonne réponse n’isole pas tout un environnement sur la seule base d’une alerte. Elle n’attend pas non plus une certitude parfaite lorsqu’un préjudice crédible est en cours. Elle est proportionnée, coordonnée et adaptée à mesure que les preuves évoluent.

:::brief Isolation de l’usine
Le responsable d’incident confirme l’isolation d’un poste au moyen d’un contrôle segmenté qui préserve la surveillance de production. L’équipe vérifie les systèmes voisins, consigne l’action et fixe une condition de revue. Une isolation réseau plus large reste disponible si les preuves montrent une propagation.
:::

## Préparer les choix de confinement avant l’événement

Les équipes peuvent définir à l’avance des choix de confinement pour les services courants. Un guide peut indiquer quel compte désactiver rapidement, quel segment isoler et quelles actions exigent l’approbation du propriétaire du service. Définissez les limites et conditions de retour arrière. Les intervenants gagnent en rapidité sans recevoir une autorité illimitée.

Examinez les choix avec les responsables des opérations et de la sécurité. Un hôte apparemment ordinaire peut soutenir la surveillance de production ou les communications d’urgence. Tenez un inventaire d’actifs exact et identifiez les dépendances critiques. Si le propriétaire n’est pas clair, le processus offre une voie d’escalade rapide au lieu de privilégier par défaut un arrêt général.

Après le confinement, rapprochez les changements temporaires. Supprimez les comptes d’urgence, rétablissez les parcours approuvés et ne clôturez les exceptions qu’après compréhension de la menace et de l’état du service. Le dossier de confinement désigne le propriétaire qui approuve le retour à la normale et les preuves examinées.

## Exemple guidé : confiner un compte fournisseur

Un compte fournisseur commence à interroger des dossiers clients depuis un sous-réseau d’assistance. Le compte sert à un traitement par lots ; le désactiver immédiatement pourrait interrompre le traitement des commandes. Le chef d’incident demande les journaux récents d’authentification, de requêtes et de tâches, pendant que le propriétaire du service confirme la dépendance opérationnelle.

L’équipe constate deux sessions : l’une depuis la passerelle d’assistance approuvée, l’autre depuis une nouvelle adresse. Elle préserve les traces des deux sessions, bloque la nouvelle adresse sur la passerelle et révoque uniquement la session suspecte. Elle contacte le fournisseur par la voie de secours prévue au contrat. Elle ne suppose pas que toute action est sûre parce qu’elle vient de la passerelle approuvée.

Le propriétaire du service confirme que le traitement par lots peut continuer avec une identité limitée à la lecture pendant l’enquête du fournisseur. La sécurité surveille le compte et vérifie si la session suspecte a consulté des dossiers hors de son périmètre. L’exploitation confirme que les commandes continuent après le changement.

La décision de confinement consigne l’autorité, le périmètre, l’effet attendu sur le service et l’heure de réexamen. Si la session suspecte revient ou si la voie restreinte échoue, l’étape préautorisée consiste à suspendre l’identité fournisseur et à faire remonter l’impact sur le service.
