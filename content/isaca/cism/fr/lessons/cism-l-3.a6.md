---
id: cism-l-3.a6
exam: cism
lang: fr
title: Choisir des contrôles adaptés au risque et au service
summary: Choisir des mesures selon le risque, l’impact métier, les obligations, l’utilisabilité et la capacité d’exploitation.
---

## Partir de l’objectif du contrôle

Un contrôle est une mesure de protection ou un processus qui contribue à gérer le risque. Le choix commence par le scénario de risque et le résultat visé. « Déployer une authentification renforcée » est une méthode proposée. « Réduire les accès non autorisés aux comptes tout en maintenant un parcours d’inscription assistée utilisable et approuvé » est un objectif évaluable.

Le portail a reçu des signalements de prise de contrôle de comptes, mais le personnel sait aussi que certains demandeurs ont besoin d’aide. Le propriétaire du service décrit le processus métier et les utilisateurs touchés. La sécurité évalue les parcours d’attaque et les mesures possibles. Les équipes d’accessibilité, de vie privée et d’exploitation examinent l’impact. Un contrôle qui bloque les demandeurs légitimes peut réduire un risque tout en créant un autre problème métier et d’équité.

Vérifiez les obligations, l’appétit pour le risque, la criticité du service, les contrôles actuels, l’architecture et les capacités du personnel. Si une exigence juridique ou contractuelle impose un résultat de contrôle, identifiez-la avant de comparer les options. Si sa mise en œuvre reste flexible, évaluez les mesures qui atteignent le résultat avec un effet opérationnel acceptable.

## Comparer les contrôles possibles

Les contrôles peuvent prévenir, détecter, traiter ou permettre de reprendre après un risque. Ils peuvent être techniques, procéduraux, physiques ou de gestion. Une conception en couches convient souvent mieux qu’une mesure unique. Pour la prise de contrôle de comptes, les options peuvent inclure une vérification renforcée pour les changements à haut risque, une vérification assistée par le personnel, la surveillance d’activités inhabituelles et des procédures claires de récupération. Chaque option a des coûts et des modes d’échec.

| Option | Avantage sur le risque | Question opérationnelle |
| --- | --- | --- |
| Vérification renforcée pour les actions risquées | Accroît l’assurance là où l’exposition est élevée | Le service détecte-t-il fiablement les actions à risque ? |
| Parcours de vérification assisté par le personnel | Aide les demandeurs qui en ont besoin | Comment le personnel est-il autorisé et l’activité consignée ? |
| Limitation du débit et surveillance | Peut limiter l’abus et révéler des tendances | Qui examine les alertes et agit ? |
| Changements au processus de récupération | Réduit la persistance des prises de contrôle | Les utilisateurs légitimes récupèrent-ils rapidement l’accès ? |

Ce ne sont pas des recommandations universelles. L’organisation teste les mesures adaptées à son architecture et à ses utilisateurs. Une vérification renforcée peut convenir à une modification sensible du profil, mais être pénible à chaque visite. Un parcours par le personnel peut exiger formation et surveillance. La surveillance ne détecte des tendances que si les données sont fiables et la capacité de réponse suffisante.

## Concevoir pour l’ensemble du processus

Les contrôles interagissent. Un contrôle de connexion plus fort échoue si la récupération de compte est faible. Un signal de fraude n’est utile que si le personnel sait comment réagir. Une exigence d’approbation peut ralentir le service s’il n’y a pas d’approbateur suppléant. Cartographiez l’ensemble du parcours utilisateur, inscription, changements, soutien, récupération et exceptions compris.

Pour l’inscription assistée, définissez ce que le personnel peut consulter et modifier, comment il vérifie un demandeur et comment l’interaction est consignée. Distinguez le rôle du personnel de l’identité du demandeur. Limitez les accès aux informations nécessaires. Vérifiez si le personnel peut contourner des contrôles ou créer des comptes sans seconde vérification.

Tenez compte de l’accessibilité et de la continuité opérationnelle. Proposez si possible une méthode équivalente pour réaliser les étapes requises. Testez le processus avec les utilisateurs et le personnel qui l’exécutent. Un contrôle ne doit pas créer un contournement caché où les personnes partagent des identifiants ou stockent des informations hors des systèmes approuvés.

## Évaluer les preuves de conception

Avant un déploiement large, testez une conception représentative. Définissez des scénarios comprenant un utilisateur légitime, un attaquant, un cas d’assistance, une panne de service et la récupération d’un compte. Observez si le contrôle bloque ou détecte le comportement visé, préserve le service nécessaire et consigne les preuves.

Les tests incluent des cas négatifs. Un utilisateur peut-il contourner la vérification en changeant le canal de récupération ? Un agent peut-il consulter des dossiers sans lien ? Une panne empêche-t-elle tout le monde d’avancer ? Les alertes arrivent-elles à un propriétaire ? Ces questions révèlent des lacunes de conception qu’une démonstration réussie du parcours normal ne montre pas.

Un pilote à périmètre limité peut réduire l’incertitude. Précisez les utilisateurs et données concernés, les mesures recueillies, la personne autorisée à arrêter le pilote et la méthode d’évaluation. Un pilote ne dispense pas des obligations. Protégez ses données et tenez le propriétaire du risque informé.

## Équilibrer efficacité et charge

Un contrôle peut être efficace, mais coûteux ou perturbateur. Comparez la réduction attendue du risque au coût de mise en œuvre et d’exploitation. Incluez la formation, le volume de soutien, les faux positifs, les coûts fournisseurs, la maintenance et la reprise. L’option la moins chère peut créer un travail ingérable. L’option technique la plus forte peut dépasser l’appétit pour le risque et empêcher le service d’accomplir sa mission.

Exposez explicitement le risque résiduel. Si un contrôle réduit les accès non autorisés sans empêcher chaque prise de contrôle, indiquez ce qui reste et la réponse supplémentaire prévue. Le propriétaire métier accepte le risque résiduel dans les limites déléguées. La sécurité conseille et surveille. Si le risque dépasse l’autorité, faites remonter les options.

Ne choisissez pas uniquement des contrôles familiers ou inclus dans un produit. Confirmez que le contrôle proposé s’applique au système et à la menace concernés. Le nom d’une fonction fournisseur n’est pas un plan de mise en œuvre. Définissez la configuration, le propriétaire, les preuves et la réponse opérationnelle.

## Gouverner les choix et changements

Consignez la raison du choix et les solutions envisagées. Indiquez le scénario de risque, le résultat visé, le périmètre, le propriétaire, les dépendances, les preuves attendues et les exceptions. Les futurs responsables comprendront pourquoi la mesure existe et quelles conditions la rendraient inadaptée.

Réexaminez les contrôles lorsque les menaces, utilisateurs, services, obligations ou l’architecture évoluent. Le portail peut ajouter un groupe de demandeurs ou un fournisseur d’identité. Un contrôle conçu pour l’ancien processus peut ne plus couvrir le parcours. Les incidents importants et échecs de test déclenchent aussi une revue.

Après la mise en œuvre, mesurez l’efficacité opérationnelle. Choisissez la bonne population et période. Surveillez les usages abusifs et l’impact sur le service. Si le contrôle génère trop d’appels au soutien, examinez la conception et les instructions. Ne retirez pas une mesure sur la seule base de son inconvénient ; testez d’autres conceptions et risques.

## Appliquer la perspective de l’examen

Pour choisir ou concevoir un contrôle, reliez la réponse au risque et à l’objectif métier. Examinez l’efficacité, la faisabilité, l’impact utilisateur, les dépendances et les preuves. Le contrôle doit être adapté au risque et durable à exploiter.

La meilleure réponse examine tout le processus et vérifie les résultats. Elle évite de déployer l’option la plus restrictive sans évaluer l’impact métier, et évite de laisser une exposition importante sans traitement parce qu’un contrôle est gênant. Nommez le propriétaire et définissez la revue.

:::brief Pilote du portail
Le portail teste la vérification renforcée pour les changements sensibles de compte et conserve une solution assistée par le personnel pour les demandeurs qui en ont besoin. Le pilote mesure les signes de prise de contrôle, les taux d’achèvement, les exceptions du personnel et la charge de soutien. Le propriétaire métier examine les résultats avant l’extension.
:::

## Relier le choix du contrôle aux responsabilités

Un contrôle peut échouer même si sa conception est solide lorsqu’aucune équipe n’a le pouvoir ou le temps de l’exploiter. Pour chaque mesure choisie, nommez le propriétaire métier, l’opérateur, le réviseur et le contact d’escalade. Précisez qui approuve les changements et quelles preuves soutiennent la revue. Pour le portail, le propriétaire du service peut posséder le résultat utilisateur, l’équipe d’identité maintenir l’authentification et les responsables du soutien examiner les sessions assistées. Ces rôles figurent dans la procédure d’exploitation et les rapports de service. Si une équipe ne peut pas assumer la responsabilité attribuée, résolvez la lacune de ressources avant de compter sur le contrôle. Une mesure qui n’existe que dans un plan de projet ne réduit pas l’exposition quotidienne.

## Exemple guidé : attribuer la responsabilité du contrôle

Un réseau de cliniques déploie une authentification renforcée après une acquisition. L’équipe d’identité configure le contrôle, les responsables des cliniques déterminent qui a besoin d’un accès assisté et le propriétaire du service répond du parcours patient. Pendant le pilote, le centre d’assistance ne respecte pas le délai de revue, car aucun superviseur n’est chargé de vérifier les sessions assistées. L’équipe de sécurité consigne cette lacune opérationnelle au lieu de déclarer le contrôle achevé parce que la configuration est activée. Le propriétaire du service désigne un superviseur et un suppléant, puis fixe une fréquence de revue. Un échantillon vérifie la justification métier, l’identité de l’utilisateur et le résultat consigné pour chaque session. Si les effectifs restent insuffisants, le propriétaire du risque doit approuver une exception limitée, avec échéance et surveillance provisoire. Le contrôle n’est accepté qu’après preuve que les rôles peuvent le faire fonctionner en routine et pendant une panne.
