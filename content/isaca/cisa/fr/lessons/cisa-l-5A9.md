---
id: cisa-l-5A9
exam: cisa
lang: fr
title: Évaluer la sécurité mobile, sans fil et IdO
summary: Un capteur de terrain utilise le réseau sans fil et un ancien identifiant partagé. Son responsable ignore si le fournisseur
  fournit encore des correctifs ou si l’appareil peut être isolé.
---
:::brief Scénario opérationnel
Un capteur de terrain utilise une connexion sans fil et un ancien identifiant partagé. Son responsable ne sait pas si le fournisseur publie encore des correctifs ni si l’appareil peut être isolé. Le capteur soutient un processus métier, mais ne figure pas dans l’inventaire central des terminaux.
:::

## Comprendre les risques mobiles et sans fil

Les appareils mobiles, sans fil et de l’Internet des objets (IdO) étendent les systèmes d’information au-delà des postes et serveurs traditionnels. Ils peuvent être transportables, exposés physiquement, gérés par un fournisseur, connectés par intermittence ou difficiles à mettre à jour. Leur sécurité dépend de l’appareil, de l’application, du réseau, de la gestion, des données et de l’environnement physique.

Identifier la population et la fonction des appareils : téléphones, tablettes, équipements de terrain, capteurs, caméras, contrôleurs, objets connectés et produits traitant ou transmettant des données métier. Déterminer responsables, lieux, connexions et activités dépendantes. Les appareils inconnus peuvent échapper aux correctifs et à la surveillance.

Le capteur manque à l’inventaire. Suivre achat, déploiement, inscription réseau, soutien fournisseur et flux de données. Déterminer ses effets possibles sur sécurité, opérations, renseignements client ou systèmes. Sa petite taille n’implique pas un faible risque si sa compromission modifie des mesures ou ouvre un passage vers un réseau de confiance.

## Évaluer la gestion des appareils mobiles

Examiner inscription, propriété, configuration, applications, chiffrement, authentification, accès distant, mises à jour et réponse à la perte. Distinguer appareil de l’organisation et appareil personnel, car attentes de gestion et confidentialité diffèrent. Confirmer la connaissance des règles par les utilisateurs et documenter les exceptions.

La gestion identifie l’état de conformité et permet une réponse proportionnée. Vérifier la détection des appareils périmés, systèmes non soutenus, terminaux modifiés ou profils de gestion manquants. Déterminer les changements lors d’une perte, d’un départ ou d’une fin de contrat fournisseur.

Évaluer la séparation des données métier et personnelles si pertinente. Examiner portée et approbation d’effacement distant, sauvegardes, stockage local et accès au soutien. Réduire l’exposition tout en respectant les exigences de confidentialité et de travail. Un agent installé ne suffit pas à prouver la gestion effective de l’appareil.

## Examiner l’accès sans fil et la segmentation

Cartographier réseaux sans fil, points d’accès, authentification, invités, accès administratifs et connexions aux ressources câblées. Confirmer la séparation des réseaux métier, invités, technologie opérationnelle et appareils selon le risque. Tester des chemins représentatifs ou examiner des preuves techniques.

Examiner l’attribution, modification et révocation des identifiants réseau et appareils. Les identifiants partagés nuisent à l’attribution et au retrait sélectif. Déterminer si les appareils anciens peuvent utiliser une authentification renforcée ou s’il existe des restrictions et une surveillance compensatoires. Un nom de réseau caché ou un site éloigné ne constitue pas une protection suffisante.

La surveillance sans fil repère selon le contexte les points d’accès inconnus, connexions inhabituelles et violations. Identifier les réviseurs et réponses possibles. Les sites de terrain peuvent avoir peu de bande passante ou une connexion intermittente; les lacunes de surveillance centrale nécessitent des mesures pratiques.

## Évaluer le cycle de vie IdO et le soutien fournisseur

Les appareils IdO ont souvent une longue durée et des moyens de mise à jour limités. Examiner exigences d’achat, configuration soutenue, diffusion des mises à jour, avis de vulnérabilité, fin de soutien et plan de remplacement. Identifier les responsables du micrologiciel et les tests et déploiements des mises à jour.

Examiner l’identité de l’appareil, paramètres par défaut, identifiants, interfaces, ports, services et administration distante. Déterminer si chaque appareil est identifiable et si les fonctions inutiles sont désactivées. Examiner la configuration réelle ou une preuve fiable, pas seulement la brochure produit.

Les dépendances fournisseur peuvent inclure tableaux de bord infonuagiques, applications mobiles, serveurs de mise à jour, traitement des données et accès au soutien. Examiner contrats et architecture pour l’usage des données, avis, accès, conservation et fin de service. Un service fournisseur peut être un point unique ou un chemin vers les systèmes internes. Surveiller et retirer ses accès.

| Risque d’appareil | Preuve | Question d’audit |
| --- | --- | --- |
| Inventaire | Achats, réseau, gestion | Le responsable connaît-il tous les appareils connectés? |
| Identité | Identifiants et attribution | L’activité peut-elle être reliée à un appareil précis? |
| Correctifs | Avis fournisseur et déploiements | Que se passe-t-il à la fin du soutien? |
| Réseau | Segmentation et tests | L’appareil peut-il atteindre des systèmes sans rapport? |
| Réponse | Isolement et remplacement | Peut-on contenir un appareil compromis? |

## Tester le scénario du capteur

Suivre identité, segment réseau, destinations, sensibilité des données et fonction opérationnelle du capteur. Examiner les identifiants et la possibilité de mise à jour fournisseur. Vérifier la journalisation des changements et l’isolement sans interruption dangereuse du processus.

Si l’appareil ne peut être mis à jour, déterminer si la direction accepte le risque et applique des mesures compensatoires : chemin réseau restreint, passerelle surveillée ou plan de remplacement. Vérifier leur fonctionnement. Une exception écrite sans échéance ni responsable ne règle pas l’exposition.

Évaluer la validation des mesures avant leur utilisation métier. L’appareil peut transmettre des valeurs plausibles mais manipulées. Comparer lectures, maintenance et décisions en aval au besoin. Inclure la préservation des preuves et le rétablissement de mesures fiables dans la procédure d’incident.

## Formuler une conclusion fondée sur le risque

Combiner preuves d’inventaire, configuration, réseau sans fil, gestion des terminaux, fournisseur et opérations. Distinguer limites techniques, défaillances de contrôle et décisions de gestion. Indiquer si responsabilité et soutien sont clairs, si les accès sont limités et si surveillance et réponse agissent à temps.

Les recommandations peuvent attribuer l’inventaire, remplacer les identifiants partagés si possible, restreindre le réseau, vérifier le soutien et définir isolement et remplacement. Le suivi teste l’appareil et ses connexions réelles et confirme que le responsable métier comprend le risque résiduel.

## Planifier la fin de vie des appareils

Évaluer le soutien dès l’achat et pendant l’exploitation. Consigner engagements fournisseur, voie de mise à jour, durée prévue et déclencheur de remplacement. Définir comment les responsables apprennent la fin de soutien d’un modèle ou micrologiciel. Pour un appareil non actualisable, documenter acceptation, restrictions, surveillance et budget de retrait ou remplacement.

Tester l’isolement sans interruption métier dangereuse. Identifier qui peut déconnecter l’appareil, les processus dépendants et la validation des données après reconnexion. Si une panne peut affecter la sécurité ou la production, l’exercice inclut escalade fournisseur et mesures ou procédures manuelles alternatives.

:::exam-lens Inclure les terminaux non traditionnels
Évaluer gestion mobile, accès sans fil, identité, soutien de cycle de vie, dépendances fournisseur, surveillance et confinement. Un appareil appartient à la frontière de sécurité s’il traite des données ou se connecte à un service métier.
:::
