---
id: itil-l-1.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.1]
lang: fr
title: "Concepts de gestion des produits et des services"
summary: "Définissez produit, service et gestion des produits et des services en termes opérationnels clairs."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Digital product and service management concepts", "value creation"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["A shared understanding of how value is defined and delivered", "Measurable performance and informed decision-making"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cas de revue de gouvernance exécutive
Un responsable de centre de services ouvre une revue trimestrielle après que trois départements ont décrit la même plateforme de paie en termes incompatibles. L'ingénierie la qualifie de produit parce qu'elle développe et déploie du code. Le support la qualifie de service parce que les employés en dépendent à chaque cycle de paie. La finance demande pourquoi les licences logicielles relèvent d'un budget tandis que les astreintes relèvent d'un autre. Votre objectif est d'établir un vocabulaire opérationnel commun reliant ce qui est construit, la valeur perçue par les consommateurs et le responsable des décisions sur tout le cycle de vie, de la création au retrait.
:::

## Distinguer produit, service, résultat et ressources

Dans ITIL Foundation (Version 5), la gestion des produits et des services numériques repose sur une compréhension partagée de la manière dont la valeur est définie et délivrée entre les équipes :

- **Produit** : une offre tangible ou numérique qu'une organisation met à disposition, comme une application de paie, un environnement cloud géré ou un ordinateur portable d'entreprise. Un produit est une configuration de ressources créée ou acquise pour être proposée à des consommateurs. À lui seul, un binaire logiciel non configuré ou un compte cloud non provisionné reste inactif sans produire de résultats métier quotidiens.
- **Service** : un moyen de délivrer de la valeur aux consommateurs en facilitant les résultats qu'ils souhaitent atteindre sans leur imposer de posséder ni de gérer tous les coûts et risques opérationnels sous-jacents (par exemple, support de paie, administration des accès, exploitation de l'hébergement et reprise sur incident). Le consommateur s'appuie sur le service afin que les spécialistes de paie se concentrent sur l'exactitude des versements et les règles légales plutôt que sur les correctifs de base de données ou le basculement serveur.
- **Résultat (Outcome)** : le résultat concret qui importe réellement au consommateur (salariés payés exactement le jour de paie, déclarations fiscales transmises sans erreur et traces d'audit accessibles sur demande). Les résultats relèvent des objectifs métier du consommateur, tandis que la disponibilité technique ou les fonctionnalités déployées sont des **extrants (outputs)** produits par le fournisseur.
- **Ressources** : intrants limités consommés ou mobilisés durant la gestion, incluant les personnes, le budget, les locaux, les fournisseurs, la technologie et des informations fiables. Chaque changement, rotation de support et renouvellement de licence puise dans ce volume limité ; les contraintes de capacité et de financement doivent donc orienter les décisions dès le premier jour.

De nombreuses offres réelles associent biens et services. Un ordinateur portable est un bien physique, tandis que le déploiement d'image, les correctifs de sécurité, le remplacement sous garantie et l'assistance du centre de services sont les services connexes qui maintiennent la productivité de l'employé. De la même façon, la plateforme de paie associe un produit logiciel (moteur de calcul, barèmes fiscaux, écrans de rapport) à des services continus (tests de mise en production, provisionnement des identités, surveillance du cycle de paie et reprise urgente sur incident). Séparer ce qui est construit de ce qui le maintient utilisable évite que l'ingénierie et le support dialoguent sans se comprendre.

| Couche de gouvernance | Exemple sur la plateforme de paie | Question clé de gestion |
|---|---|---|
| Produit | Application de paie, module de reporting, environnement hébergé | Quelle configuration exacte a été construite ou achetée ? |
| Service | Support du cycle de paie, gestion des accès, reprise sur incident | Quelle capacité continue protège le consommateur à chaque cycle ? |
| Résultat | Personnel payé avec exactitude et ponctualité | Quelle valeur est compromise si cela échoue ? |
| Ressource | Heures d'ingénierie spécialisée, frais fournisseurs, fiabilité des données RH | Quels intrants rares limitent la prestation et génèrent des coûts ? |

### Relier les choix de construction, les coûts opérationnels et le risque consommateur

Lorsque l'ingénierie évalue une fonctionnalité de paie uniquement comme une livraison produit, la charge cachée de support passe facilement inaperçue. Supposez que l'ingénierie déploie un nouvel écran d'export fiscal sans validation automatique ni messages d'erreur clairs. La liste de lancement est au vert parce que le code compile et passe les tests unitaires. Pourtant, à chaque paie mensuelle, les gestionnaires subissent des échecs cryptiques d'export, ouvrent 40 tickets urgents et passent 30 heures à réconcilier des fichiers CSV à la main. Ces 30 heures et les déclarations retardées font pleinement partie du coût et du risque réels de l'offre.

Financer ensemble licences et support sous une vue unifiée du cycle de vie oblige les équipes à peser les raccourcis de développement face à l'effort opérationnel durable. Investir deux jours supplémentaires dans la validation de saisie et les procédures d'exploitation lors de la construction peut éviter des centaines d'heures de support sur les trois années suivantes. Inversement, maintenir un ancien module de paie uniquement parce que sa licence est déjà payée ignore la hausse des heures d'ingénierie, le risque réglementaire et l'épuisement des équipes nécessaires pour le soutenir à chaque échéance.

## Gestion complète du cycle de vie et création de valeur mesurable

La gestion des produits et des services couvre tout le cycle de vie : décider quoi développer ou acquérir, concevoir et assurer la transition, exploiter et supporter en usage réel, mesurer la performance, améliorer en continu, puis retirer ou remplacer lorsque la valeur diminue. Traiter le jour de lancement comme la ligne d'arrivée laisse l'offre sans financement clair pour les mises à niveau, la conformité ou le décommissionnement final.

Pour gouverner rigoureusement tout le cycle de vie, chaque étape répond à une question concrète avant d'avancer :
1. **Concept et financement** : Quel résultat consommateur justifie de mobiliser ici des personnes et un budget limités, et quelles alternatives ont été écartées ?
2. **Conception et construction ou acquisition** : La conception inclut-elle l'opérabilité (supervision, contrôle d'accès, sauvegarde, procédures d'exploitation) en plus des fonctionnalités ?
3. **Transition et exploitation en production** : Les équipes de support sont-elles formées, les flux de données vérifiés et les seuils d'escalade actifs avant que les consommateurs ne dépendent de l'offre ?
4. **Mesure et amélioration continue** : La ponctualité du résultat, le coût par cycle de paie, le risque opérationnel et l'expérience utilisateur confirment-ils le maintien de la valeur ?
5. **Retrait ou remplacement** : Lorsque la charge de maintenance, le risque fournisseur ou les écarts réglementaires dépassent les bénéfices, comment archiver les historiques de paie et migrer les utilisateurs proprement ?

```oca-walkthrough
{
  "id": "itil-l-1-1-lifecycle",
  "mode": "flow",
  "platform": "ITIL (Version 5) Value Lifecycle",
  "title": "Comment la gestion des produits et des services relie les choix de construction à la valeur continue",
  "caption": "La création de valeur exige des résultats mesurables et une responsabilité claire du concept au retrait, pas seulement au lancement.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    { "id": "plan", "role": "Décider", "label": "Périmètre et ressources" },
    { "id": "build", "role": "Créer", "label": "Livraison produit" },
    { "id": "run", "role": "Exploiter", "label": "Fourniture du service" },
    { "id": "eval", "role": "Gouverner", "label": "Mesurer et retirer" }
  ],
  "edges": [
    { "from": "plan", "to": "build", "label": "budget et propriétaire" },
    { "from": "build", "to": "run", "label": "transition" },
    { "from": "run", "to": "eval", "label": "métriques de résultat" }
  ],
  "steps": [
    {
      "label": "1. Nommer résultat, propriétaire et ressources rares dès le départ",
      "note": "Documentez effectifs, frais fournisseurs et résultats cibles avant de construire afin d'éviter des plans supposant du temps illimité.",
      "activeNodes": ["plan"],
      "states": { "plan": "Propriétaire et budget fixés" },
      "badge": "Évite les transferts de support non financés"
    },
    {
      "label": "2. Livrer le produit et assurer sa transition vers le service actif",
      "note": "Une construction peu coûteuse dépourvue de supervision ou de procédures engendre des années de support coûteux après le lancement.",
      "activeNodes": ["build", "run"],
      "activeEdge": "build->run",
      "states": { "build": "Application publiée", "run": "Support actif" },
      "badge": "Le produit n'a de valeur que dans le cadre du service continu"
    },
    {
      "label": "3. Mesurer les résultats et décider poursuivre, améliorer ou retirer",
      "note": "Appuyez-vous sur une performance mesurable (coût, risque, expérience utilisateur et résultat) pour gouverner l'offre sur toute sa durée de vie.",
      "activeNodes": ["run", "eval"],
      "activeEdge": "run->eval",
      "states": { "eval": "Revue trimestrielle" },
      "badge": "La valeur se prouve par les résultats, non par les applaudissements au lancement"
    }
  ]
}
```

## Scénario interactif de décision : gouverner la revue de paie

Parcourez la réunion trimestrielle de gouvernance ci-dessous. Choisissez l'action de gestion qui aligne le mieux produit, service, ressources et responsabilité sur le cycle de vie.

```oca-lab
{
  "id": "itil-l-1-1-branch",
  "type": "branch",
  "title": "Résoudre la séparation de responsabilité entre produit et service de paie",
  "prompt": "Prenez deux décisions de gouvernance consécutives pour établir une valeur mesurable et une responsabilité claire du cycle de vie.",
  "trademark": "Illustrative management scenario. ITIL is a registered trademark of PeopleCert.",
  "start": "n1",
  "nodes": {
    "n1": {
      "prompt": "Étape 1 : L'ingénierie soutient que, comme l'application de paie a été lancée dans les temps avec zéro défaut de mise en production, son travail de gestion est terminé. Le support signale 40 tickets urgents à chaque cycle de paie. Que doit proposer le responsable du centre de services ?",
      "choices": [
        {
          "label": "Définir une fiche de service partagée reliant livraisons produit, support continu, ressources rares et résultat du jour de paie sous un propriétaire désigné",
          "outcome": "Gouvernance solide du cycle de vie",
          "verdict": "best",
          "explain": "La gestion des produits et des services couvre ensemble construction, exploitation, amélioration et retrait. Relier les livraisons au coût de support continu et au résultat consommateur met fin à la coupure entre build et run.",
          "next": "n2"
        },
        {
          "label": "Approuver un silo budgétaire séparé pour que l'ingénierie suive les métriques de lancement et que le support suive le volume de tickets indépendamment",
          "outcome": "Renforce les silos organisationnels",
          "verdict": "avoid",
          "explain": "Séparer les métriques de construction des résultats opérationnels masque le coût réel de lancements rapides qui génèrent une lourde charge de support récurrent."
        }
      ]
    },
    "n2": {
      "prompt": "Étape 2 : Six mois plus tard, le volume d'utilisation est élevé car chaque salarié doit se connecter pour ses bulletins, mais les contournements manuels coûtent 30 heures par mois et menacent les déclarations légales. La finance demande si la plateforme délivre une forte valeur. Comment le propriétaire doit-il répondre ?",
      "choices": [
        {
          "label": "Rapporter que le fort volume de connexions prouve une forte valeur et reporter les changements à l'an prochain",
          "outcome": "Confond usage obligatoire et valeur",
          "verdict": "avoid",
          "explain": "La popularité ou l'usage contraint ne prouvent pas la valeur. La hausse des coûts opérationnels, la peine manuelle et le risque de non-conformité montrent une valeur en déclin."
        },
        {
          "label": "Présenter des preuves mesurables de résultat, coût, risque et heures d'équipe pour déclencher une décision d'amélioration ou de remplacement",
          "outcome": "Décision de cycle de vie fondée sur des preuves",
          "verdict": "best",
          "explain": "ITIL Version 5 met l'accent sur la performance mesurable et la prise de décision éclairée sur le coût, le risque, l'expérience et la durabilité pour décider de poursuivre, améliorer ou retirer."
        }
      ]
    }
  }
}
```

## Structurer un enregistrement de gestion partagé unique

Pour aligner ingénierie, support et finance sur une même offre, tenez un enregistrement concis et auditable plutôt qu'une longue présentation :

```text
offre : plateforme de paie
produit : application de paie, module de reporting, environnement d’hébergement
service : support des cycles de paie, administration des accès, rétablissement après incident
résultat : salariés payés correctement à la date prévue
ressources : rotation de support de 0.5 ETP, frais de licence fournisseur, qualité du flux RH
responsable de décision : responsable du service de paie
prochaine revue du cycle de vie : fin du trimestre
```

Cet enregistrement unique permet à la finance de suivre licences et charge humaine ensemble, donne au support une vision nette du résultat protégé par ses astreintes et désigne qui détient l'autorité d'investir dans des correctifs ou de retirer l'offre lorsque le risque dépasse la valeur.

### Mener la revue trimestrielle de paie avec des preuves vérifiables

Lors de la revue trimestrielle de gouvernance, le propriétaire du service de paie vérifie la fiche partagée au regard de quatre contrôles factuels plutôt que de se fier à des impressions optimistes :

1. **Vérification du résultat** : Contrôlez si tous les cycles de paie planifiés ont clôturé avec exactitude le jour prévu et si les déclarations légales ont respecté les échéances sans ajustements manuels d'urgence.
2. **Réconciliation des ressources et des coûts** : Additionnez licences fournisseur, hébergement cloud, 0,5 ETP d'astreinte support et les 30 heures mensuelles de contournements manuels des gestionnaires de paie pour connaître le coût réel par cycle.
3. **Inspection du risque et de la résilience** : Passez en revue les quasi-incidents, dépendances non corrigées et points de défaillance uniques liés aux connaissances au sein de l'équipe d'astreinte.
4. **Contrôle de l'expérience et des contournements** : Interrogez directement les gestionnaires de paie pour repérer les tableurs parallèles ou plaintes répétées que masquent les courbes de disponibilité.

Si les contournements manuels restent au-dessus du seuil pendant deux trimestres consécutifs ou si le risque réglementaire augmente, le propriétaire utilise ces preuves pour financer une automatisation ciblée ou planifier un remplacement ordonné, en consignant la décision, l'impact budgétaire et la prochaine date de revue dans la fiche partagée.

### Différencier des options d'examen proches sur itil-1.1

Les scénarios d'examen portant sur cet objectif testent souvent votre capacité à distinguer **extrants** et **résultats**, ainsi que **projets ponctuels de lancement** et **gestion complète du cycle de vie**. Lorsque deux options semblent constructives, passez-les au crible de trois critères :
- Si une option porte sur la livraison du code dans les délais tandis que l'autre relie les choix de conception à la capacité réelle de support et au résultat du jour de paie, retenez l'option cycle de vie.
- Si une option cite le nombre de connexions, la vélocité ou 99,95 % de disponibilité serveur comme preuve de valeur tandis que l'autre compare l'atteinte du résultat face au coût, au risque et à l'expérience, retenez l'option valeur mesurable.
- Si une option considère les heures d'ingénierie interne comme gratuites puisque les salaires sont déjà versés tandis que l'autre compte le temps des équipes comme une ressource limitée, retenez l'option attentive aux ressources.

:::predict Anticipez avant de vérifier : une application affiche 99,95 % de disponibilité et 10 000 connexions quotidiennes, mais exige des contournements manuels permanents pour éviter des erreurs de facturation. Cette forte disponibilité prouve-t-elle que le service délivre une forte valeur ?
Non. La disponibilité mesure un extrant technique du produit, et le volume de connexions peut simplement refléter une utilisation obligatoire. La valeur dépend de la capacité du consommateur à obtenir le résultat souhaité à un coût, un risque et une expérience acceptables.
:::

:::warning Antipatrons d'audit et d'examen en gouvernance de service
- **Confondre produit et service** : un logiciel sain peut échouer en tant que service si le support, la gestion des accès ou la reprise défaillent.
- **Arrêter la responsabilité à la mise en production** : la gestion du cycle de vie continue durant l'exploitation, l'amélioration et le retrait final.
- **Omettre les ressources rares** : les plans qui ignorent la capacité des équipes, les coûts fournisseurs ou la qualité de l'information cèdent sous la charge réelle.
- **Prendre le volume d'usage pour de la valeur** : des utilisateurs captifs génèrent un trafic élevé même lorsque l'offre reste coûteuse et source d'erreurs.
- **Laisser la responsabilité décisionnelle diluée entre comités** : la collaboration est utile, mais un propriétaire nommé doit assumer le maintien, l'évolution ou le retrait.
:::

:::exam-lens Points de décision de l'objectif itil-1.1 d'ITIL Foundation (Version 5)
- Classez avec précision les exemples en produit, service, résultat et ressource avant de sélectionner une réponse.
- Privilégiez les réponses reflétant la gestion de bout en bout du cycle de vie (du concept au retrait) par rapport aux jalons ponctuels de lancement.
- Reconnaissez que la décision éclairée s'appuie sur une performance mesurable en termes de résultat, coût, risque et expérience, et non de popularité.
- Préférez les options qui intègrent explicitement des ressources limitées et une responsabilité de décision désignée.
:::
