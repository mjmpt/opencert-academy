---
id: cdl-l-1.1
exam: gcp-cdl
lang: fr
title: "Pourquoi le cloud change la façon dont les entreprises travaillent"
summary: "Termes clés (cloud, IA agentique, infrastructure, transformation numérique, open source, standard ouvert), avantages qui motivent une migration, obstacles et risques, et ce qui distingue Google Cloud."
---

## Scénario

Une compagnie d'assurance régionale exécute son système de gestion des sinistres dans un centre de données loué. Le bail du matériel prend fin dans dix-huit mois. Chaque nouvelle idée de produit de l'entreprise demande un trimestre pour obtenir des serveurs. Un concurrent vient de lancer une application mobile de gestion des sinistres qui règle les petits sinistres en une journée, grâce à l'IA qui lit les photos des dégâts sur les véhicules. Lors de la revue trimestrielle, le conseil d'administration pose une question directe au directeur informatique : « Renouvelons-nous le bail du centre de données ou passons-nous au cloud, et qu'est-ce que nous y gagnons concrètement ? »

Le directeur informatique doit répondre en termes métier, et non en spécifications de serveurs. C'est ce que teste cet objectif : vous devez expliquer pourquoi le cloud change la façon dont une entreprise travaille, quels mots on utilise pour le désigner, ce qui freine son adoption et pourquoi une organisation pourrait choisir Google Cloud.

## Ce qu'il faut savoir

### Les termes essentiels

- **Cloud** (informatique en nuage) : accès à la demande à des ressources informatiques via Internet, comme des serveurs, du stockage, des bases de données, des réseaux, des logiciels et des services d'IA. Vous louez de la capacité auprès d'un fournisseur et vous payez ce que vous utilisez, au lieu d'acheter et d'exploiter vous-même le matériel.
- **Infrastructure** : le socle physique et virtuel sur lequel les applications fonctionnent. Centres de données, serveurs, stockage, réseaux, alimentation électrique et refroidissement. Dans le cloud, le fournisseur possède et exploite la couche physique, et vous la consommez sous forme de service.
- **Transformation numérique** : utilisation des technologies numériques modernes pour changer la façon dont une organisation travaille et apporte de la valeur à ses clients. Il ne s'agit pas seulement de déplacer des serveurs. Elle modifie les processus, la culture et les produits. Une banque qui permet à ses clients d'ouvrir un compte depuis leur téléphone en cinq minutes a transformé un processus, et pas seulement son matériel.
- **IA agentique** : systèmes d'IA capables de poursuivre un objectif avec une certaine autonomie. Un agent peut planifier des étapes, appeler des outils et d'autres systèmes, et agir selon les résultats, sous supervision humaine. Un agent de sinistres pourrait lire une photo, vérifier la police d'assurance, rédiger une décision et transmettre les cas particuliers à un expert humain.
- **Open source** (logiciel libre) : logiciel dont le code source est publié sous une licence qui permet à chacun de l'utiliser, de l'étudier, de le modifier et de le partager. Kubernetes, TensorFlow et PostgreSQL en sont des exemples.
- **Standard ouvert** : spécification publique que tout éditeur peut implémenter, comme SQL, HTTP ou le format des images de conteneurs. Les standards ouverts permettent aux produits de différents éditeurs de fonctionner ensemble.

### Pourquoi les organisations migrent : les avantages

Le guide de l'examen énumère les avantages que l'on attend du cloud. Apprenez-les comme un ensemble, et sachez relier chacun d'eux à un besoin métier.

| Avantage | Ce que cela signifie pour l'entreprise |
|---|---|
| Évolutivité | Ajouter ou retirer des capacités en quelques minutes quand la demande change, par exemple lors d'une tempête qui triple le nombre de sinistres |
| Rentabilité | Payer selon l'usage au lieu d'acheter pour le pic de charge ; pas de matériel inutilisé |
| Agilité et rapidité | Les équipes testent des idées en quelques jours car elles n'attendent pas de matériel |
| Flexibilité | Choisir parmi de nombreux services, régions et modèles tarifaires |
| Sécurité renforcée | Profiter des grandes équipes de sécurité du fournisseur, du chiffrement par défaut et de contrôles gérés |
| Portée mondiale et haute disponibilité | Opérer au plus près des clients dans de nombreuses régions et survivre à la perte d'une zone |
| Informations tirées des données | Combiner les données sur une seule plateforme et les analyser à grande échelle, y compris avec l'IA |
| Valeur stratégique et concentration | Les équipes consacrent leur temps aux produits que voient les clients, au lieu d'appliquer des correctifs aux serveurs |

La dernière ligne compte le plus pour les dirigeants. Exploiter un centre de données n'est que rarement ce qui rend une assurance différente. Régler les sinistres plus vite, si.

### Moteurs et obstacles

Les **moteurs** sont les forces qui poussent une organisation à changer. Les clients attendent un service numérique et instantané. Les concurrents et les nouveaux entrants vont vite. Les volumes de données augmentent et l'IA ouvre de nouvelles possibilités. Le matériel arrive en fin de vie, et les baux et contrats de support prennent fin.

Les **obstacles** sont ce qui ralentit le changement. Les plus courants sont :

- Les lacunes de compétences : le personnel connaît l'ancienne plateforme, pas la nouvelle.
- Les applications héritées, difficiles à déplacer ou à modifier.
- La culture et la peur du changement, y compris l'inquiétude sur les rôles professionnels.
- Des responsabilités floues sur les coûts du cloud, qui mènent à des factures surprises.
- Des questions de sécurité, de conformité et de résidence des données auxquelles personne n'a encore répondu.

### Le risque de ne pas adopter le cloud

Ne rien faire a aussi un coût. Une organisation qui reste en place peut prendre du retard sur des concurrents qui livrent plus vite, investir des capitaux dans du matériel qui vieillit, avoir plus de mal à recruter des personnes qui veulent des outils modernes, et rater les opportunités liées aux données et à l'IA qui demandent une capacité de calcul élastique. L'examen peut décrire une entreprise qui tarde et demander quel est le risque métier. La réponse est en général une perte de compétitivité et d'agilité, et non une panne technique.

### Les différenciateurs de Google Cloud

Le guide cite plusieurs éléments qui distinguent Google Cloud :

- **IA de pointe** : les propres modèles de Google, comme Gemini, et des décennies de recherche en IA.
- **Ouverture et interopérabilité** : prise en charge de l'open source (Kubernetes est né chez Google), des standards ouverts et des produits multicloud, pour éviter l'enfermement propriétaire chez un seul fournisseur.
- **AI Hypercomputer** : un système intégré de matériel (GPU et TPU de Google), de logiciels et de modèles de consommation conçu pour les charges de travail d'IA.
- **Plateforme de données prête pour l'IA** : BigQuery et les services associés, qui réunissent données et IA.
- **Sécurité** : une infrastructure et des services conçus dès l'origine pour la sécurité, comme Google Threat Intelligence et Security Command Center.
- **Réseau mondial** : le réseau privé de fibre optique de Google, qui relie ses régions et ses points de présence en périphérie.

## Comment cela fonctionne en pratique

Le directeur informatique rédige une note de synthèse d'une page pour le conseil. Elle relie chaque objectif métier à un avantage du cloud et nomme les obstacles, chacun avec un responsable.

```text
Note au conseil : décision sur le bail du centre de données
Objectif 1 : lancer une application mobile de sinistres dans 6 mois
  Avantage : agilité et rapidité (services gérés, pas d'attente de matériel)
Objectif 2 : absorber les pics de sinistres après les tempêtes
  Avantage : évolutivité (monter en charge en minutes, redescendre ensuite)
Objectif 3 : utiliser l'IA pour évaluer les sinistres avec photos
  Avantage : informations tirées des données, modèles d'IA de Google
Objectif 4 : ne plus acheter de matériel tous les 5 ans
  Avantage : rentabilité (paiement à l'usage, CapEx -> OpEx)
Obstacles et responsables
  Lacune de compétences  -> RH + IT : plan de formation, certifications
  Mainframe hérité       -> Architecture : conserver pour l'instant, revoir en année 2
  Maîtrise des coûts     -> Finance : budgets et alertes dès le premier jour
  Résidence des données  -> Juridique : confirmer les régions autorisées
Recommandation : ne pas renouveler ; migrer par phases sur 18 mois
```

### Parler à chaque public

Le même projet n'apparaît pas de la même façon à chaque partie prenante. Le directeur financier se soucie de dépenses prévisibles et de la fin des gros achats de matériel. Le responsable des sinistres veut régler plus vite. Le RSSI veut savoir qui peut accéder aux données clients. Un bon responsable cloud explique l'avantage dans les termes de chacun. C'est la compétence centrale que vérifie l'examen Cloud Digital Leader.

### La transformation va au-delà de la migration

Déplacer le système de sinistres vers des machines virtuelles dans Google Cloud réduit une partie des coûts matériels. Cela ne change pas la vitesse de règlement des sinistres. La transformation se produit quand l'assureur utilise des bases de données gérées, des outils d'analyse et l'IA pour repenser le processus de sinistres lui-même. Gardez cette différence à l'esprit : la migration est une étape, la transformation est le résultat.

## Pièges courants

- **Considérer la transformation numérique comme un projet matériel.** Déplacer des serveurs ne change guère la façon dont l'entreprise sert ses clients. Liez le déplacement à une évolution du processus ou du produit.
- **Confondre open source et standard ouvert.** L'open source est du code publié que l'on peut modifier. Un standard ouvert est une spécification publiée que tout éditeur peut implémenter.
- **Ne citer que le coût comme avantage.** Les économies sont réelles, mais souvent plus faibles que les gains en rapidité, en échelle et en informations. Les dirigeants réagissent aux résultats métier.
- **Négliger la culture et les compétences.** Beaucoup de programmes cloud échouent parce que les personnes n'ont pas été formées ou n'ont pas fait confiance au changement. Prévoyez formation et communication.
- **Supposer que l'IA agentique signifie l'absence d'humains.** Les agents agissent avec une certaine autonomie, mais les organisations gardent des personnes dans la boucle pour la supervision et pour les décisions à fort impact.

## Points clés de l'examen

- Définir en termes simples cloud, infrastructure, transformation numérique, IA agentique, open source et standard ouvert.
- Associer un besoin métier (pics de charge, rapidité, clients mondiaux, analyse) à l'avantage du cloud qui y répond.
- Reconnaître les moteurs et obstacles courants, ainsi que le risque métier de ne pas adopter le cloud.
- Citer les différenciateurs de Google Cloud, comme l'IA, l'ouverture, AI Hypercomputer, une plateforme de données prête pour l'IA, la sécurité et le réseau mondial.

## Résumé

- Le cloud computing est un calcul à la demande via Internet, payé à l'usage.
- La transformation numérique change les processus et les produits ; la migration n'est qu'une étape.
- Les avantages incluent l'évolutivité, la rentabilité, l'agilité, la flexibilité, la sécurité, la portée mondiale et les informations.
- Les obstacles incluent les compétences, les systèmes hérités, la culture, la responsabilité des coûts et les questions de conformité.
- Ne pas migrer comporte aussi un risque : prendre du retard sur les concurrents.
- Google Cloud se distingue par son IA, son ouverture, AI Hypercomputer, sa plateforme de données, sa sécurité et son réseau.
