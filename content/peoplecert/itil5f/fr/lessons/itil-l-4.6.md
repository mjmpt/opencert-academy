---
id: itil-l-4.6
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-4.6]
lang: fr
title: "Le modèle d'amélioration continue"
summary: "Expliquer le modèle d'amélioration continue et son rôle dans tout le système de valeur."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["continual improvement model's step-by-step approach", "Continual improvement"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["Alignment between governance, practices and continual improvement", "Holistic thinking across people, technology and partners"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cycle de défaillances récurrentes chez un distributeur télécom
Un distributeur télécom lance chaque automne une grande offensive ponctuelle « d'excellence de service ». Les équipes s'agitent pour corriger la plainte exécutive la plus bruyante, déclarent victoire au lancement et se dispersent. Six mois plus tard, exactement les mêmes échecs de paiement et d'activation reviennent parce que personne n'a mesuré de référence initiale, vérifié si les métriques réelles avaient bougé ni assumé la pérennisation des gains. Remplacer les sursauts annuels par une **amélioration continue** permanente suppose d'appliquer le **modèle d'amélioration continue ITIL** comme une boucle fermée et répétitive dans tout le système de valeur.
:::

## Parcourir les sept étapes du modèle d'amélioration continue

Le **modèle d'amélioration continue ITIL** fournit une séquence structurée et répétable qui s'adapte d'une simple file de centre de services jusqu'à une transformation d'entreprise :

```oca-walkthrough
{
  "id": "itil-l-4-6-ci-model",
  "mode": "flow",
  "platform": "ITIL (Version 5) Continual Improvement Model",
  "title": "La boucle en sept étapes d'amélioration continue, de la vision au maintien de l'élan",
  "caption": "L'amélioration part d'une vision stratégique et d'une base de référence honnête, vérifie les progrès réels face aux cibles et ancre les acquis dans le quotidien avant d'ouvrir le cycle suivant.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    { "id": "vis", "role": "Étape 1", "label": "Quelle est la vision ?" },
    { "id": "now", "role": "Étape 2", "label": "Où sommes-nous ?" },
    { "id": "tgt", "role": "Étape 3", "label": "Où voulons-nous être ?" },
    { "id": "plan", "role": "Étapes 4-5", "label": "Planifier et agir" },
    { "id": "chk", "role": "Étapes 6-7", "label": "Vérifier et pérenniser" }
  ],
  "edges": [
    { "from": "vis", "to": "now", "label": "aligner les buts" },
    { "from": "now", "to": "tgt", "label": "écart de base" },
    { "from": "tgt", "to": "plan", "label": "actions assignées" },
    { "from": "plan", "to": "chk", "label": "contrôle réel -> itérer" }
  ],
  "steps": [
    {
      "label": "1. Clarifier l'intention stratégique (Quelle est la vision ?)",
      "note": "Reliez directement l'amélioration à la vision, à la mission, aux objectifs et à la valeur pour les parties prenantes afin que des réglages locaux ne nuisent pas à la stratégie globale.",
      "activeNodes": ["vis"],
      "states": { "vis": "Vision alignée" },
      "badge": "Évite de courir aveuglément après la plainte la plus forte"
    },
    {
      "label": "2. Mesurer une référence honnête (Où sommes-nous maintenant ?)",
      "note": "Réalisez des évaluations objectives de référence sur les résultats, coûts, risques et expérience actuels avant de rien changer ; sans référence, aucun progrès n'est démontrable.",
      "activeNodes": ["vis", "now"],
      "activeEdge": "vis->now",
      "states": { "now": "Référence mesurée" },
      "badge": "Sans référence les avis ne prouvent pas de progrès"
    },
    {
      "label": "3. Fixer des états cibles mesurables (Où voulons-nous être ?)",
      "note": "Définissez des cibles concrètes et mesurables (CSF et KPI) ainsi qu'un horizon réaliste traduisant une véritable amélioration de valeur.",
      "activeNodes": ["now", "tgt"],
      "activeEdge": "now->tgt",
      "states": { "tgt": "Cible mesurable" },
      "badge": "Les cibles sont des hypothèses explicites à tester"
    },
    {
      "label": "4. Bâtir le plan et passer à l'action (Étapes 4 et 5)",
      "note": "Priorisez des actions précises avec propriétaires nommés et financement, puis exécutez par itérations via les pratiques normales de gouvernance et de changement.",
      "activeNodes": ["tgt", "plan"],
      "activeEdge": "tgt->plan",
      "states": { "plan": "Exécution itérative" },
      "badge": "La date de lancement seule ne prouve aucune amélioration"
    },
    {
      "label": "5. Vérifier les résultats et maintenir l'élan (Étapes 6 et 7)",
      "note": "Comparez les métriques réelles après changement à la référence (Sommes-nous arrivés ?). Ancrez les gains vérifiés dans les procédures courantes ou révisez cibles et actions en alimentant le cycle suivant (Comment garder l'élan ?).",
      "activeNodes": ["plan", "chk"],
      "activeEdge": "plan->chk",
      "states": { "chk": "Vérifié et pérennisé" },
      "badge": "Boucle le cycle pour éviter le retour des pannes"
    }
  ]
}
```

## Pourquoi la discipline de référence et la vérification honnête comptent

Deux points de contrôle séparent une véritable amélioration continue du théâtre annuel d'amélioration :

| Jalon du modèle | Ce que font les équipes disciplinées | Ce qui casse lorsqu'on l'omet |
|---|---|---|
| **Étape 2 : Référence (`Où sommes-nous maintenant ?`)** | Capturent des métriques actuelles datées et vérifiables (temps de rétablissement, taux de défauts, plaintes, coût) | Les équipes débattent sans fin après lancement pour savoir si la performance s'est vraiment améliorée |
| **Étape 6 : Vérification (`Sommes-nous arrivés ?`)** | Mesurent la performance en production après stabilisation et comparent objectivement à la référence et à la cible | Les équipes fêtent la mise en production alors que les pannes clients continuent à l'identique |
| **Étape 7 : Élan (`Comment garder l'élan ?`)** | Inscrivent les changements vérifiés dans les procédures standard, diffusent les acquis et consignent les écarts restants dans le **registre d'amélioration continue (CIR)** | Les anciennes habitudes reviennent en six mois dès que l'équipe projet se dissout |

Il arrive que l'**Étape 6 (`Sommes-nous arrivés ?`)** révèle que la cible initiale manquait de réalisme ou a été dépassée par de nouvelles conditions de marché. Réviser la cible explicitement sur base de preuves documentées constitue une adaptation disciplinée, tandis que déplacer les poteaux en silence sans consigner la comparaison enfreint le modèle.

### Faire parcourir les sept étapes à la panne de paiement télécom

Pour remplacer les coups de feu d'automne par un progrès régulier, le propriétaire du service retail télécom fait traverser chaque étape du modèle d'amélioration continue à un problème précis, les échecs répétés de paiement et d'activation SIM :
1. **Quelle est la vision ?** : s'aligner sur la stratégie retail de commandes en libre-service fiables afin que les clients activent leurs cartes SIM sans saturer l'assistance.
2. **Où sommes-nous maintenant ?** : mesurer deux semaines de télémétrie réelle avant de toucher au code : 11,4 % d'échecs au paiement, 38 % d'activations dépassant deux heures et 620 appels hebdomadaires dus à des codes d'erreur ambigus.
3. **Où voulons-nous être ?** : fixer une cible mesurable à 90 jours : ramener les échecs de paiement sous 3 %, activer 98 % des commandes en moins de 15 minutes et diviser par deux les appels liés au provisionnement sans accroître la fraude.
4. **Comment y arriver ?** : prioriser trois actions concrètes dans le **registre d'amélioration continue (CIR)** (corriger la validation d'adresse, clarifier les messages de nouvel essai de paiement et automatiser les alertes d'état), chacune dotée d'un propriétaire nommé et d'une fenêtre de changement.
5. **Agir** : déployer les trois correctifs de manière itérative via des fenêtres standard d'habilitation des changements, en échantillonnant les journaux d'erreurs après chaque livraison plutôt que d'attendre une grosse sortie d'automne.
6. **Sommes-nous arrivés ?** : mesurer le trafic réel quatre semaines après changement. Les échecs au paiement tombent à 2,7 % et les appels d'activation chutent de 54 %, prouvant le gain face à la référence datée de l'Étape 2.
7. **Comment garder l'élan ?** : mettre à jour la procédure de support encaissement et les tests de non-régression automatisés, partager le résultat vérifié avec les opérations retail et promouvoir l'élément suivant le plus prioritaire du CIR (frictions sur la vérification de changement de SIM).

## L'amélioration continue opère dans tout le système de valeur

L'amélioration continue n'est pas une équipe isolée. Chaque composant du système de valeur ITIL (gouvernance, activités de la chaîne de valeur, pratiques de gestion et services) alimente un **registre d'amélioration continue (CIR)** priorisé, doté de propriétaires nommés et d'une cadence de revue, assurant un progrès incrémental régulier plutôt que des crises ponctuelles.

Pour éviter que le **CIR** devienne une liste de vœux oubliée, tenez une brève revue bimensuelle vérifiant trois questions simples :
- Quels éléments actifs du CIR ont progressé durant ce cycle vers leur cible mesurable d'Étape 3 ?
- Quels changements terminés demandent encore une vérification d'Étape 6 face à leur référence d'Étape 2 avant clôture ?
- Quelles tendances émergentes d'incidents, constats d'audit ou plaintes clients méritent d'entrer comme nouvelles priorités au CIR ?

### Empêcher le retour des « campagnes d'amélioration » d'automne

Pourquoi les offensives épisodiques d'amélioration s'essoufflent-elles en six mois ? Parce que des groupes ponctuels contournent la responsabilité opérationnelle normale, ne mettent jamais à jour les procédures standard et se dissolvent juste après le lancement. À l'inverse, ancrer l'Étape 7 (**Comment garder l'élan ?**) exige d'installer trois habitudes durables dans l'exploitation quotidienne :
1. **Standardiser les changements vérifiés dans les procédures courantes** : une fois les échecs de paiement tombés à 2,7 %, actualisez les tests de régression CI/CD automatisés, les scripts de support et les règles de validation partenaires afin qu'aucune livraison future ne réintroduise l'ancien bogue de validation d'adresse.
2. **Publier ouvertement les preuves avant et après** : montrer la référence d'Étape 2 à côté de la baisse vérifiée d'appels en Étape 6 renforce la crédibilité auprès de la direction et encourage le terrain à soumettre des idées pratiques au CIR.
3. **Retirer honnêtement les entrées périmées du CIR** : si les priorités évoluent ou qu'une action s'avère inefficace à l'Étape 6, clôturez ou recadrez l'entrée en consignant le motif plutôt que d'encombrer le registre d'éléments obsolètes.

### Relier l'amélioration continue aux pratiques quotidiennes de service

Notez que l'amélioration continue ne fonctionne jamais comme un atelier trimestriel déconnecté. La gestion des incidents fournit les volumes de pannes répétées, la gestion des problèmes apporte les tendances de causes racines, l'habilitation des changements sécurise les fenêtres de mise en production et la gestion des niveaux de service remonte le vécu consommateur. Ensemble, ces entrées ancrent le **registre d'amélioration continue** dans la réalité opérationnelle vivante plutôt que dans des suppositions de direction.

:::predict Anticipez avant de vérifier : une équipe télécom saute la mesure de référence des erreurs d'activation pour gagner deux semaines, déploie un nouvel écran de commande et proclame une « avancée majeure » parce que le personnel trouve le nouveau formulaire plus lisible. Quelles deux étapes du modèle d'amélioration continue ont été enfreintes ?
**L'Étape 2 (`Où sommes-nous maintenant ?`, mesure de référence)** et l'**Étape 6 (`Sommes-nous arrivés ?`, vérification objective après changement par rapport à la référence et à la cible).** Des impressions subjectives le jour du lancement ne prouvent jamais une amélioration mesurable sans preuves comparatives avant et après.
:::

:::exam-lens Points de décision de l'objectif itil-4.6 d'ITIL Foundation (Version 5)
- Connaissez les **sept étapes** du modèle d'amélioration continue dans l'ordre exact :
  1. *Quelle est la vision ?*
  2. *Où sommes-nous maintenant ?*
  3. *Où voulons-nous être ?*
  4. *Comment y arriver ?*
  5. *Agir*
  6. *Sommes-nous arrivés ?*
  7. *Comment garder l'élan ?*
- Exigez des **preuves de référence** avant les changements et une **comparaison vérifiée des résultats réels** après les changements plutôt que des célébrations au lancement.
- Utilisez un **registre d'amélioration continue (CIR)** entretenu avec propriétaires nommés et rythme régulier de revue pour pérenniser les gains sur tout le système de valeur.

### Différencier des options d'examen proches sur itil-4.6

Les questions d'examen sur le modèle d'amélioration continue vérifient l'ordre exact des étapes et la rigueur de la preuve :
- Rejetez les options sautant directement d'une plainte à la solution (`Agir`) sans clarifier l'alignement stratégique (**Étape 1**) ni mesurer une **référence** objective (**Étape 2**).
- Rejetez les options déclarant l'amélioration achevée le jour de mise en production ou sur des impressions subjectives ; exigez une mesure postérieure comparée à la référence initiale (**Étape 6 : Sommes-nous arrivés ?**).
- Préférez les options qui intègrent les acquis vérifiés dans les standards quotidiens et alimentent le cycle suivant via un **registre d'amélioration continue** priorisé (**Étape 7 : Comment garder l'élan ?**).
:::
