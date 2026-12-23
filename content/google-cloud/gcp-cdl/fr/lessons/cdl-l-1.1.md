---
id: cdl-l-1.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-1.1]
lang: fr
title: "Pourquoi le cloud change la façon dont les entreprises travaillent"
summary: "Termes clés (cloud, IA agentique, infrastructure, transformation numérique, open source, standard ouvert), avantages qui motivent une migration, obstacles et risques, et ce qui distingue Google Cloud."
origin: ai-draft
sources:
  - url: https://cloud.google.com/learn/what-is-cloud-computing
    title: "What is cloud computing? (Google Cloud)"
    checked: 2026-11-24
    expect: ["cloud computing"]
  - url: https://cloud.google.com/learn/what-is-digital-transformation
    title: "What is digital transformation? (Google Cloud)"
    checked: 2026-11-24
    expect: ["digital transformation"]
  - url: https://cloud.google.com/discover/what-is-agentic-ai
    title: "What is agentic AI? (Google Cloud)"
    checked: 2026-11-24
    expect: ["agentic AI"]
  - url: https://services.google.com/fh/files/misc/cloud_digital_leader_exam_guide_english.pdf
    title: "Cloud Digital Leader certification exam guide (Google Cloud, launched 2026-08-12)"
    checked: 2026-11-24
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Ticket du conseil : renouveler le bail du centre de données ou moderniser ?
Une compagnie d'assurance régionale exploite son système principal de gestion des sinistres dans un centre de colocation loué. Le contrat du matériel arrive à échéance dans dix-huit mois. Chaque nouvelle fonctionnalité numérique demandée par les équipes produit attend presque un trimestre le temps d'acheter et de câbler les serveurs. Pendant ce temps, un assureur concurrent lance une application mobile qui règle les petits accrochages en une journée après analyse des photos envoyées par les clients. Lors de la revue trimestrielle, le conseil demande directement au directeur informatique : « Devons-nous renouveler le bail du centre de données ou passer au cloud, et quelle valeur métier mesurable allons-nous obtenir ? »
:::

## Le vocabulaire de base pour parler du cloud en termes métier

Pour répondre clairement aux dirigeants, il faut maîtriser le vocabulaire métier plutôt que de commencer par les caractéristiques des serveurs :

- **Cloud computing** (informatique en nuage) : accès à la demande à des ressources informatiques, comme des serveurs, du stockage, des bases de données, des réseaux, des outils d'analyse et des services d'IA, fournis par Internet. La facturation suit la consommation au lieu d'imposer l'achat anticipé de matériel.
- **Infrastructure** : fondation physique et virtuelle des applications. Elle comprend les centres de données, les serveurs, le stockage, le refroidissement, l'alimentation et les réseaux de fibre. Dans le cloud, le fournisseur possède et entretient le matériel physique. Le client consomme de la capacité en tant que service.
- **Transformation numérique** : usage des technologies numériques modernes pour remodeler les processus métier, la culture de l'organisation et les produits destinés aux clients. Déplacer une ancienne machine virtuelle vers une région cloud est une migration. Repenser la déclaration d'un sinistre pour qu'un assuré reçoive en quelques minutes une proposition vérifiée à partir de photos relève de la transformation numérique.
- **IA agentique** : systèmes d'IA capables de poursuivre des objectifs en plusieurs étapes avec une autonomie encadrée. Un agent planifie des étapes, utilise des outils et des API approuvés, évalue les réponses et transmet les cas ambigus à un membre du personnel pour examen et validation.
- **Open source** (code source ouvert) : logiciel dont le code est publié sous une licence permettant de l'examiner, de l'utiliser, de le modifier et de le redistribuer. Kubernetes, PostgreSQL et TensorFlow en sont des exemples.
- **Standard ouvert** : spécification technique documentée publiquement qu'un fournisseur peut mettre en œuvre pour permettre l'interopérabilité entre systèmes indépendants. SQL, HTTP et les images de conteneurs OCI en sont des exemples.

## Avantages métier, moteurs de migration et obstacles réels

Les organisations migrent quand plusieurs **moteurs métier** se rejoignent : les clients attendent des expériences mobiles immédiates, des concurrents agiles livrent souvent de nouvelles fonctionnalités, le volume de données dépasse la capacité des baies historiques, l'IA ouvre de nouveaux services ou les contrats de matériel arrivent à échéance.

| Avantage du cloud | Résultat métier concret |
|---|---|
| Évolutivité | Augmenter la capacité en quelques minutes quand une tempête fait bondir les déclarations, puis la réduire |
| Rentabilité | Payer la capacité consommée au lieu de laisser inutilisé le matériel dimensionné pour le pic |
| Agilité et rapidité | Tester de nouveaux produits en quelques jours, sans attendre les devis ou la livraison de matériel |
| Flexibilité | Choisir entre plusieurs régions, services gérés, moteurs open source et options tarifaires |
| Sécurité renforcée | Bénéficier de l'expertise de sécurité du fournisseur, du chiffrement par défaut et de contrôles de posture gérés |
| Portée mondiale et haute disponibilité | Se rapprocher des clients dans plusieurs pays et résister à une panne isolée de centre de données |
| Informations tirées des données | Regrouper des dossiers cloisonnés pour l'analyse et l'IA à l'échelle de l'organisation |
| Valeur stratégique et concentration | Rediriger le travail informatique vers l'innovation visible par les clients plutôt que vers le remplacement de disques et l'installation de serveurs |

Le dernier avantage pèse beaucoup dans une décision de direction. Les assurés choisissent rarement une compagnie parce qu'elle entretient bien ses racks. Ils veulent un règlement rapide, exact et transparent.

Un responsable réaliste anticipe aussi les **obstacles à l'adoption** avant de migrer la première charge de travail :

- **Lacunes de compétences** : l'équipe connaît la virtualisation et le stockage existants, mais pas IAM, l'infrastructure as code ou les services gérés.
- **Dépendances des applications historiques** : un mainframe ou une application étroitement couplée ne se déplace pas toujours simplement.
- **Culture et inquiétude sur les rôles** : les équipes hésitent quand elles passent de la maintenance matérielle à la gouvernance de plateformes automatisées.
- **Responsabilité des coûts floue** : sans budgets, étiquettes et alertes de facturation, des équipes autonomes peuvent créer des factures mensuelles inattendues.
- **Sécurité, conformité et résidence des données** : les équipes juridiques et d'audit demandent des réponses vérifiées sur le chiffrement, les limites d'accès et le lieu de stockage.

Ne pas agir a aussi un **coût d'opportunité**. Retarder la modernisation immobilise le capital dans des serveurs qui se déprécient, ralentit les mises en production face à des concurrents natifs du cloud, complique le recrutement d'ingénieurs habitués aux outils modernes et bloque des projets d'IA qui demandent des ressources élastiques et des données réunies.

:::predict Le conseil affirme que « déplacer nos VM de gestion des sinistres dans Google Cloud achève notre transformation numérique ». Que faut-il répondre ?
Précisez que **la migration est une étape et la transformation est le résultat métier**. Réhéberger les mêmes VM change le propriétaire du centre de données, mais accélère peu le règlement des sinistres. L'équipe doit adopter des bases de données gérées, des API pilotées par événements, des analyses unifiées et des flux assistés par l'IA pour repenser réellement l'expérience client.
:::

## Ce qui distingue Google Cloud pour les entreprises

Quand les dirigeants comparent les grands fournisseurs cloud, l'examen Cloud Digital Leader met en avant six éléments distinctifs de Google Cloud :

- **Innovation en IA d'entreprise** : modèles de Google, dont Gemini, issus de décennies de recherche fondamentale en IA, avec des plateformes de développement et des outils d'ancrage en contexte pour l'entreprise.
- **Ouverture et interopérabilité** : engagement envers l'open source, Google ayant créé Kubernetes, les standards ouverts et les outils hybrides et multicloud qui réduisent le risque d'enfermement propriétaire.
- **AI Hypercomputer** : architecture de supercalcul intégrée qui associe des TPU personnalisés, des GPU haut de gamme, des piles logicielles optimisées et plusieurs options de consommation pour l'entraînement et l'inférence à grande échelle.
- **Plateforme de données prête pour l'IA** : BigQuery et les services unifiés de gouvernance des données relient données par lots, flux et données non structurées aux analyses et aux modèles d'IA.
- **Infrastructure conçue pour la sécurité** : puces de sécurité personnalisées, chiffrement par défaut, Google Threat Intelligence et Security Command Center protègent les charges de travail à plusieurs niveaux.
- **Réseau privé mondial de fibre** : l'un des plus grands réseaux privés relie les régions et les points de présence en périphérie pour fournir une latence faible et un débit régulier.

## Présenter la décision à chaque partie prenante

Un responsable cloud traduit un même plan de modernisation en indicateurs adaptés à chaque dirigeant :

```text
Note au conseil : décision sur le bail du centre de données, plan par phases sur 18 mois

Objectif 1 : lancer l'application mobile de sinistres avec photos dans 6 mois
  Avantage cloud : agilité et rapidité (services gérés, aucun délai matériel)
Objectif 2 : absorber les pics de déclarations après une tempête
  Avantage cloud : évolutivité (mise à l'échelle automatique, puis réduction)
Objectif 3 : automatiser le tri des dommages avec validation humaine
  Avantage cloud : informations tirées des données et modèles d'IA Google Cloud
Objectif 4 : supprimer les pics d'achat de matériel tous les 5 ans
  Avantage cloud : rentabilité (paiement à la consommation, CapEx vers OpEx)

Obstacles et responsables désignés :
  Lacune de compétences    -> RH et IT : formations et parcours de certification
  Mainframe historique    -> Architecture : conservation provisoire, réexamen en année 2
  Gouvernance des coûts   -> Finance et FinOps : budgets, étiquettes et alertes dès le premier jour
  Résidence des données   -> Juridique : approuver les régions avant toute copie
```

Chaque dirigeant entend ainsi les résultats liés à son mandat. Le directeur financier suit les dépenses irrégulières de matériel et leur remplacement par des coûts d'exploitation prévisibles. Le responsable des sinistres suit le délai de paiement. Le RSSI suit le chiffrement, les journaux d'audit et le contrôle IAM centralisé. Relier la proposition à des résultats mesurables, comme le délai de traitement, la disponibilité en période de pointe et le coût par contrat, obtient un soutien plus durable qu'un débat sur les serveurs. Des revues trimestrielles permettent aux équipes métier et informatique de mesurer ensemble les progrès.

:::warning Ne confondez pas open source et standard ouvert
**Open source** désigne du code source publié sous une licence qui permet son utilisation, son examen et sa modification, par exemple Kubernetes. Un **standard ouvert** est une spécification publique que différents fournisseurs peuvent implémenter, par exemple SQL ou HTTP. L'IA agentique ne supprime pas la responsabilité humaine. Maintenez une supervision pour les sinistres réglementés, les paiements et les décisions à fort impact.
:::

:::exam-lens Ce que l'examen Cloud Digital Leader évalue sur cdl-1.1
Attendez-vous à des scénarios métier demandant de définir **transformation numérique**, **IA agentique**, **open source** et **standard ouvert**, de relier des problèmes d'entreprise (pics de trafic, lancements lents, données cloisonnées) à un **avantage du cloud**, de reconnaître le **risque de l'inaction** et de distinguer les éléments propres à **Google Cloud** : AI Hypercomputer, ouverture, données et IA unifiées, réseau privé mondial et infrastructure conçue pour la sécurité.
:::
