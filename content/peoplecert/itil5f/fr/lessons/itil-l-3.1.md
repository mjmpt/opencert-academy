---
id: itil-l-3.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.1]
lang: fr
title: "Le cycle de vie des produits et des services"
summary: "Expliquez le cycle de vie, ses étapes et son usage itératif dans les décisions de gestion."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revue du cycle de vie de la plateforme de transport
Une autorité de transport public exploite une plateforme d'information voyageurs née cinq ans plus tôt comme petit pilote urbain. Aujourd'hui, horaires de bus en temps réel, alertes de perturbation, liens billettiques et notices d'accessibilité proviennent de quatre fournisseurs différents, mais personne ne peut dire quelle étape du cycle de vie gouverne chaque capacité. Les mises à jour d'horaires exigent des publications hebdomadaires rapides, tandis que l'accessibilité et les contrats fournisseurs exigent une assurance approfondie. Sans **cycle de vie des produits et des services** partagé ni boucles claires d'itération, chaque mise en production ordinaire prend des allures de crise improvisée.
:::

## Comment fonctionne itérativement le cycle de vie des produits et des services

Dans ITIL Foundation (Version 5), le **cycle de vie des produits et des services** couvre chaque étape depuis la découverte d'un besoin consommateur jusqu'à la conception, l'acquisition/construction, la transition, l'exploitation/fourniture/support, l'amélioration continue et le retrait final. Point essentiel, le cycle de vie **n'est pas un tapis roulant figé à sens unique** : les retours de l'exploitation réelle rebouclent de façon itérative vers découverte, conception et construction.

```oca-walkthrough
{
  "id": "itil-l-3-1-lifecycle-flow",
  "mode": "flow",
  "platform": "ITIL (Version 5) Product and Service Lifecycle",
  "title": "Étapes itératives à travers le cycle de vie des produits et des services",
  "caption": "Les étapes se chevauchent et itèrent selon les retours opérationnels et le risque plutôt que de s'enchaîner une seule fois en ligne droite figée.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    { "id": "disc", "role": "Étape 1", "label": "Découvrir et Concevoir" },
    { "id": "build", "role": "Étape 2", "label": "Acquérir et Construire" },
    { "id": "trans", "role": "Étape 3", "label": "Transition" },
    { "id": "ops", "role": "Étape 4", "label": "Exploiter, Délivrer et Supporter" },
    { "id": "ret", "role": "Étape 5", "label": "Améliorer ou Retirer" }
  ],
  "edges": [
    { "from": "disc", "to": "build", "label": "périmètre validé" },
    { "from": "build", "to": "trans", "label": "version opérable" },
    { "from": "trans", "to": "ops", "label": "jalon de préparation" },
    { "from": "ops", "to": "ret", "label": "preuves en production" }
  ],
  "steps": [
    {
      "label": "1. Découvrir la demande réelle et cadrer les contraintes",
      "note": "Validez la demande voyageurs, les lois d'accessibilité et le périmètre budgétaire avant d'engager des dépenses d'ingénierie ou d'achat.",
      "activeNodes": ["disc"],
      "states": { "disc": "Demande et conception fixées" },
      "badge": "Des mesures d'étape inadaptées produisent de mauvaises approbations"
    },
    {
      "label": "2. Acquérir ou construire des incréments opérables",
      "note": "Développez les flux horaires ou achetez des modules partenaires avec supervision, procédures et critères de retour arrière dès le premier jour.",
      "activeNodes": ["disc", "build"],
      "activeEdge": "disc->build",
      "states": { "build": "Incrément construit" },
      "badge": "Les projets s'achèvent ; la responsabilité de cycle de vie continue"
    },
    {
      "label": "3. Assurer la transition sûre vers l'usage en production",
      "note": "Adaptez la vitesse d'assurance au risque : contrôles automatisés rapides pour les mises à jour hebdomadaires réversibles ; jalons approfondis pour accessibilité ou contrats.",
      "activeNodes": ["build", "trans", "ops"],
      "activeEdge": "trans->ops",
      "states": { "trans": "Jalon franchi", "ops": "Service en production" },
      "badge": "Le rythme d'itération correspond à la réversibilité et au risque"
    },
    {
      "label": "4. Utiliser les retours réels pour itérer ou retirer les canaux doublons",
      "note": "Les preuves d'exploitation retournent vers Découvrir/Concevoir pour amélioration ou déclenchent le retrait planifié d'anciens canaux redondants.",
      "activeNodes": ["ops", "ret"],
      "activeEdge": "ops->ret",
      "states": { "ret": "Itérer ou retirer" },
      "badge": "Retirer les canaux redondants réduit les coûts et la confusion"
    }
  ]
}
```

## Adapter le rythme d'itération au risque et à la réversibilité

Itérer ne signifie pas contourner la gouvernance ni précipiter des changements risqués sans tests. Cela signifie choisir la durée de cycle, la profondeur de preuve et le circuit de validation justes pour chaque catégorie de travail au sein d'un cadre continu de service. Dans la revue de la plateforme transport, soumettre les mises à jour hebdomadaires d'horaires au même comité d'achat de huit semaines qu'un changement de fournisseur billettique gaspille la capacité de gouvernance et retarde l'information voyageurs. Inversement, déployer une refonte majeure d'accessibilité sans tests lecteur d'écran expose l'autorité au risque juridique et exclut des usagers.

Trois critères pratiques déterminent la bonne cadence d'itération pour tout changement du cycle de vie :
1. **Réversibilité** : L'équipe peut-elle annuler un import d'horaires en cinq minutes sans corrompre les dossiers voyageurs, ou la modification touche-t-elle du matériel physique ou des contrats engageants ?
2. **Conséquence d'un échec** : Une erreur perturbe-t-elle brièvement un affichage d'arrêt de bus, ou rompt-elle la conformité légale d'accessibilité ou la perception des titres sur tout le réseau ?
3. **Vitesse de retour** : À quelle vitesse l'usage réel indique-t-il si le changement a aidé ? Les clics sur alertes voyageurs arrivent en quelques heures, alors que la fiabilité d'un fournisseur prend des semaines à vérifier.

Ajuster le poids de gouvernance à ces trois critères garde agiles les mises à jour rapides tout en réservant les jalons approfondis aux évolutions à fort enjeu.

| Étape du cycle de vie | Décision type | Preuve centrale exigée | Exemple de rythme d'itération |
|---|---|---|---|
| **Découvrir et Concevoir** | La demande est-elle réelle ? Quel résultat et quelles limites ? | Données d'usage, obligations légales, faisabilité, exclusions | Revisité en continu au fil des tendances de support |
| **Acquérir et Construire** | Faire, acheter ou s'associer ? Est-ce opérable ? | Coût total de cycle de vie, tests, procédures, plan de repli | Petites livraisons hebdomadaires pour flux horaires réversibles |
| **Transition** | Personnes, données, support et partenaires sont-ils prêts ? | Jalons de préparation, données réconciliées, centre formé | Contrôles automatisés légers pour faible risque ; jalon complet pour risque élevé |
| **Exploiter, Délivrer et Supporter** | Les voyageurs obtiennent-ils le résultat chaque jour ? | Ponctualité des résultats, exactitude des alertes, tendances incidents | Supervision quotidienne avec retour structuré vers la conception |
| **Améliorer et Retirer** | Affiner, remplacer ou décommissionner ? | Preuves valeur face coût/risque, plan d'avis consommateurs | Retrait planifié d'anciens canaux SMS redondants |

## La propriété du cycle de vie survit aux projets temporaires

Les projets ont une date de fin fixe ; les produits et services fonctionnent pendant des années. Lorsqu'une équipe projet se dissout aussitôt après la mise en production en remettant un service non documenté à l'exploitation, des **services orphelins** apparaissent : personne ne porte les dépendances vieillissantes, l'accumulation de contournements ni le retrait futur. À l'autorité des transports, quatre fournisseurs ont empilé des flux d'alerte concurrents précisément parce que d'anciens projets de lancement avaient clos sans transférer la responsabilité continue à un propriétaire nommé.

Désigner un **propriétaire de service** comptable sur toutes les étapes garantit la continuité depuis le concept initial, à travers des années d'itérations, jusqu'au retrait ordonné.

### Gouverner la plateforme de transport sur les cinq étapes

Pour mettre fin aux livraisons improvisées dans l'urgence, le propriétaire de la plateforme établit une carte légère de cycle de vie couvrant chaque flux actif et chaque fournisseur :

```text
Registre de gouvernance du cycle de vie de la plateforme de transport :
- Responsable de service : responsable du service d’information voyageurs (redevabilité entre fournisseurs)
- Boucle rapide (hebdomadaire) : flux d’horaires -> contrôle automatisé du schéma et du retour arrière -> transition -> production
- Boucle avec jalon (changement majeur) : évolutions d’accessibilité ou de contrat fournisseur -> découvrir/concevoir -> contrôle complet de préparation
- Boucle de retour : thèmes du support et journaux d’alertes manquées revus toutes les deux semaines et versés au backlog de conception
- Retrait : flux d’alertes SMS hérité en double à décommissionner au T3 après avis aux utilisateurs
```

Chaque revue trimestrielle contrôle deux indicateurs concrets : si les livraisons hebdomadaires d'horaires sont restées dans les garde-fous automatisés sans repli d'urgence, et si les anciens canaux redondants ont réellement fermé dans les délais au lieu de continuer à consommer des redevances fournisseur.

### Éviter le double écueil des plans figés et de la vitesse sans maîtrise

Les équipes adoptant un cycle de vie itératif tombent fréquemment dans l'une de deux erreurs opposées :
- **Cycle en cascade déguisé en gouvernance** : Traiter Découvrir, Concevoir, Acquérir/Construire, Transition et Exploiter comme un tunnel unique empêche les enseignements de production découverts six mois après lancement de revenir proprement au backlog de conception. Le terrain bricole alors des contournements sur des formats figés.
- **Vitesse incontrôlée déguisée en agilité** : Contourner les contrôles de Transition et les tests d'accessibilité sous prétexte « qu'on publie chaque semaine » transforme des itérations rapides en incidents voyageurs récurrents. Réversibilité et gravité doivent dicter l'assurance : validation automatique de schéma et retour arrière en cinq minutes suffisent aux horaires hebdomadaires, tandis que audits d'accessibilité, alignement multi-fournisseurs et changements de contrat exigent des jalons complets.

### Gérer le retrait planifié comme étape à part entière

Laisser tourner indéfiniment d'anciens canaux doublons constitue l'une des fuites de valeur les plus discrètes en exploitation numérique. À l'autorité de transport, conserver un vieux canal d'alerte SMS en parallèle de la plateforme unifiée force l'exploitation à mettre à jour deux systèmes lors de chaque intempérie, double les factures fournisseurs et sème le doute quand deux canaux affichent des horaires contradictoires. Le retrait planifié applique la même discipline que le lancement : vérifier les métriques de migration des usagers, publier des préavis de fermeture, archiver les journaux réglementaires, résilier les licences fournisseurs, s'assurer que les rapports aval n'interrogent plus d'anciens points d'accès et vérifier qu'il ne subsiste aucune dépendance orpheline.

### Différencier des options d'examen proches sur itil-3.1

Les scénarios d'examen sur le cycle de vie opposent des processus linéaires rigides à une gouvernance itérative proportionnée au risque :
- Rejetez les réponses traitant le cycle de vie comme une ligne droite unique où Découvrir et Concevoir s'arrêtent définitivement le jour du lancement.
- Rejetez les réponses imposant des comités lourds identiques aux mises à jour routinières réversibles ou supprimant l'assurance sur les évolutions réglementaires à haut risque.
- Préférez les réponses qui maintiennent une **propriété nominative du cycle de vie** au-delà des projets initiaux, réinjectent les retours d'exploitation réelle dans la conception et pilotent un **retrait ordonné** lorsque la valeur décline.

:::predict Anticipez avant de vérifier : un responsable transport propose de faire passer chaque actualisation hebdomadaire des horaires de bus devant exactement le même comité de gouvernance de 8 semaines que le remplacement d'un fournisseur billettique à plusieurs millions. Quel principe du cycle de vie est enfreint ?
**Adapter le rythme d'itération au risque et à la réversibilité.** Les mises à jour hebdomadaires d'horaires sont fréquentes, peu risquées et facilement réversibles ; elles relèvent donc d'une boucle itérative rapide et standardisée. L'assurance lourde sur plusieurs semaines doit être réservée aux changements risqués et difficiles à annuler comme l'accessibilité majeure ou les contrats fournisseurs.
:::

:::warning Idées reçues courantes sur le cycle de vie
- **Prendre le cycle de vie pour une cascade en un passage** : les preuves d'exploitation réelle bouclent régulièrement vers découverte, conception et construction.
- **Imposer une vitesse unique à tout changement** : les évolutions réglementaires critiques exigent plus d'assurance que des données routinières réversibles.
- **Dissoudre la responsabilité à la clôture du projet de lancement** : les services orphelins accumulent du coût caché et ne sont jamais retirés proprement.
- **Négliger le retrait** : laisser actifs d'anciens canaux doublons gaspille le budget fournisseurs et désoriente les usagers.
:::

:::exam-lens Points de contrôle de l'objectif itil-3.1 d'ITIL Foundation (Version 5)
- Situez tout scénario dans l'**étape exacte du cycle de vie** (Découvrir, Concevoir, Acquérir/Construire, Transition, Exploiter/Délivrer/Supporter, Améliorer/Retirer) avant de choisir mesures ou validations.
- Maîtrisez la **progression itérative** : les étapes se répètent par cycles pilotés par les retours et dimensionnés selon **risque, rapidité de retour et coût de réversibilité**.
- Maintenez une **propriété nominative du cycle de vie** et des **critères explicites de retrait** rattachés à l'offre bien après la fin des projets initiaux.
:::
