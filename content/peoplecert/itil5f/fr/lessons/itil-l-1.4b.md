---
id: itil-l-1.4b
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.4]
lang: fr
title: "La cocréation de valeur en pratique"
summary: "Appliquez la cocréation de valeur à l'usage du service, aux retours d'expérience et aux décisions conjointes d'amélioration."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Discover how value is co-created", "Value co-creation", "Digital product and service management concepts", "value creation"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Crise annuelle d'inscription aux avantages sociaux
Chaque année, pendant la première semaine d'inscription aux avantages sociaux, les anomalies de prélèvement sur paie explosent. Les coordinateurs RH copient des listes d'employés périmées depuis d'anciens tableurs, les managers valident des changements de couverture après l'heure limite et les salariés reçoivent trois messages ambigus par e-mail, les poussant à renvoyer des choix en double par inquiétude. Le fournisseur IT a optimisé deux fois les performances de la base de données sans faire baisser le taux d'erreur. Mettre la cocréation de valeur en pratique impose d'établir un rythme opérationnel conjoint fondé sur des engagements observables du consommateur, des confirmations sans équivoque et des boucles rapides de retour partagé.
:::

## Intégrer la pratique du consommateur dans le service

La cocréation de valeur échoue lorsque les obligations du consommateur restent vagues (« merci d'envoyer des données propres en avance »). Les semaines de campagne chargées reviennent toujours aux rythmes formalisés ou aux vieilles habitudes. Lorsque les anomalies de prélèvement atteignent 14 % pendant la semaine d'inscription, ajouter de la capacité serveur ou presser le support IT de clore plus vite les tickets ne traite qu'un seul versant de la relation. Opérationnaliser la cocréation exige de rendre les **responsabilités du consommateur** aussi concrètes, datées et observables que les niveaux de service du fournisseur.

Observez pourquoi chaque levier de cocréation du tableau ci-dessous corrige un mode de défaillance précis entre RH, managers, salariés et IT :

| Levier de cocréation | Action concrète du fournisseur | Action concrète du consommateur | Fuite de valeur évitée |
|---|---|---|---|
| **Rythme de campagne convenu** | Publier les fenêtres de gel et assurer un tri des défauts le jour même | Imposer une coupure données T-48h et nommer un vérificateur préalable RH | Lignes obsolètes collées et approbations tardives corrompant la paie |
| **Confirmations fiables** | Afficher un seul statut final sans équivoque, date d'effet et voie de correction | Communiquer aux salariés la règle officielle de confirmation avant ouverture | Salariés inquiets envoyant des doublons et saturant le support |
| **Boucle rapide partagée** | Partager chaque jour la répartition des causes racines avec les RH | Ajuster rappels aux managers et modèles de saisie dans la semaine | Comptes rendus trimestriels séparés arrivant des mois après les erreurs de paie |
| **Mesure de résultat partagée** | Suivre ensemble les **inscriptions exactes du premier coup** (pas seulement le volume de tickets IT) | Porter la part qualité des données du même indicateur unique | Optimisation locale où l'IT ferme vite pendant que l'exactitude stagne |

### Inscrire les engagements du consommateur dans le manuel opérationnel

Les attentes informelles disparaissent sous la pression d'une campagne. Avant l'ouverture des inscriptions, le propriétaire du service consigne trois engagements explicites du consommateur aux côtés des SLA techniques :
1. **Porte de validation avant import** : Le coordinateur RH désigné lance un pré-contrôle automatique de format et d'éligibilité 48 heures avant l'ouverture et corrige les identifiants manquants avant l'import groupé.
2. **Fenêtre de validation managériale** : Les responsables de département bouclent les validations de couverture avant l'horodatage de gel publié plutôt que d'envoyer des exceptions par e-mail après clôture.
3. **Règle de confirmation officielle unique** : Les communications RH invitent les salariés à se fier uniquement au reçu final horodaté du portail et à utiliser le lien publié de modification si un choix évolue, supprimant les doubles envois par anxiété.

Lorsqu'un côté manque une étape, le journal des défauts enregistre le point exact de transfert (par exemple, validation tardive d'un manager contre libellé écran ambigu) afin de corriger le mécanisme plutôt que d'échanger des reproches après la paie.

### Comprendre pourquoi les correctifs techniques unilatéraux stagnent à 14 % d'erreurs

Examinez ce qui se passe lorsqu'une organisation répond aux défauts d'inscription uniquement au sein de l'ingénierie IT. Les ingénieurs ajoutent des réplicas de lecture en base, raccourcissent les délais d'API et instaurent un SLA de résolution de tickets de 4 heures. La latence serveur chute de 450 à 120 millisecondes. Pourtant, les anomalies de prélèvement de la première semaine restent bloquées à 14 %. Pourquoi ? Parce que des serveurs plus rapides traitent plus vite des tableurs périmés, et qu'un SLA court incite les agents à clôturer les doublons comme « Résolu (doublon) » sans corriger l'avis confus qui pousse l'employé à cliquer trois fois.

La cocréation authentique brise cette impasse en alignant quatre éléments entre les deux entités :
- **Calendrier partagé et discipline de gel** : L'IT publie l'heure limite de traitement par lots tandis que les RH chargent un coordinateur nommé de lancer la vérification préalable 48 heures avant pour bloquer toute ligne corrompue avant la file de paie.
- **Retour sans équivoque au point d'usage** : Le portail remplace trois e-mails contradictoires par un unique badge horodaté indiquant le cycle de paie applicable et un seul lien « modifier le choix ».
- **Propriété conjointe des causes racines** : Au lieu de séparer tickets IT et plaintes données RH, les deux équipes classent chaque défaut selon une taxonomie unique (ligne source périmée, signature manager tardive, état d'écran ambigu ou bogue de calcul).
- **Indicateur unique de résultat commun** : Le propriétaire du service IT et le directeur de campagne RH rendent tous deux compte des **inscriptions exactes du premier coup** lors du point hebdomadaire, empêchant quiconque de crier succès tant que des erreurs touchent les fiches de paie.

## Atelier interactif de décision : transformer la cocréation en rythme opératoire

Prenez deux décisions consécutives de gouvernance lors de la revue d'inscription pour éliminer les défauts récurrents et restaurer la confiance des employés.

```oca-lab
{
  "id": "itil-l-1-4b-cocreation-branch",
  "type": "branch",
  "title": "Opérationnaliser la cocréation de valeur pendant l'inscription aux avantages",
  "prompt": "Prenez deux décisions consécutives de gestion de service pour passer d'ajustements techniques unilatéraux à une cocréation efficace fournisseur-consommateur.",
  "trademark": "Illustrative governance exercise. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "start": "s1",
  "nodes": {
    "s1": {
      "prompt": "Étape 1 : Après deux mois d'optimisation serveur IT, les erreurs de la première semaine restent à 14 %. Les journaux montrent que la moitié vient d'imports RH périmés et de validations tardives, et l'autre moitié d'écrans de confirmation confus. Que doit proposer le propriétaire du service ?",
      "choices": [
        {
          "label": "Instaurer un rythme opérationnel conjoint de campagne : coupures écrites RH avec vérificateur nommé, confirmations finales réécrites et revue hebdomadaire partagée suivant les inscriptions exactes du premier coup",
          "outcome": "Véritable rythme conjoint de cocréation",
          "verdict": "best",
          "explain": "La cocréation de valeur exige des contributions observables du fournisseur et du consommateur pilotées par une métrique commune de résultat et une boucle rapide de retour.",
          "next": "s2"
        },
        {
          "label": "Demander à l'ingénierie IT d'ajouter de la capacité serveur et de resserrer le SLA de clôture de tickets de 8 heures à 4 heures",
          "outcome": "Optimisation locale unilatérale",
          "verdict": "avoid",
          "explain": "Des serveurs plus rapides et des clôtures plus rapides n'empêchent ni les imports périmés ni les confirmations confuses ; la fiabilité d'inscription restera inchangée."
        }
      ]
    },
    "s2": {
      "prompt": "Étape 2 : Durant la semaine de campagne, un développeur propose de retirer l'écran récapitulatif de confirmation finale pour gagner 90 secondes sur le traitement nocturne par lots, même si les employés ne verront plus clairement quel envoi fait foi. Comment le propriétaire doit-il trancher ?",
      "choices": [
        {
          "label": "Approuver la suppression pour maximiser le débit du traitement batch interne",
          "outcome": "Érode la confiance du consommateur et génère des doublons",
          "verdict": "avoid",
          "explain": "La confiance est au coeur de la valeur perçue. Des confirmations ambiguës en période sensible de paie provoquent des renvois en double et saturent le support."
        },
        {
          "label": "Maintenir visible l'état final sans ambiguïté pour les salariés et mesurer si les doublons diminuent",
          "outcome": "Protège la confiance au point d'usage",
          "verdict": "best",
          "explain": "Dans les moments critiques, un état final limpide et fiable protège la valeur perçue et évite des tickets en double bien plus sûrement que 90 secondes gagnées en traitement de fond."
        }
      ]
    }
  }
}
```

## Interpréter contournements et signaux de confiance

Chaque contournement dessine la carte exacte des fuites de cocréation. Lorsque des coordinateurs RH conservent des listes parallèles de secours ou que des salariés appellent leur interlocuteur paie habituel pour demander « mon changement a-t-il bien été pris en compte ? », le circuit officiel a échoué en utilité, clarté ou fiabilité. Interpréter ces appels comme de l'impatience manque la preuve réelle : les salariés réagissent rationnellement quand trois avis confus par e-mail laissent un doute sur la retenue appliquée au bulletin.

Tenez un bref **point hebdomadaire sur les défauts** pendant les pics de volume plutôt que d'attendre un comité trimestriel. Lire ensemble les premières causes permet au fournisseur d'éclaircir un écran pendant que le consommateur corrige une habitude de saisie la semaine même, prouvant que les deux camps apprennent du réel.

### Boucler le retour d'information en cinq jours ouvrés

Durant la semaine de campagne, le propriétaire du service IT et le responsable de campagne RH passent en revue un relevé quotidien concis sur trois chiffres : **taux d'inscription exacte du premier coup**, **nombre d'envois en double** et **exceptions pour dépôt tardif**. Au deuxième jour, si 40 doublons proviennent d'un intitulé confus d'option de couverture, l'IT corrige le libellé de confirmation durant la nuit tandis que les RH adressent dès le lendemain matin un rappel ciblé aux managers concernés.

```text
Journal opérationnel de cocréation des inscriptions (contrôle de la semaine 1) :
- Résultat partagé : les inscriptions correctes dès la première tentative sont passées de 86% à 97%
- Correction du fournisseur : badge de confirmation final unique et date de prise d’effet visibles avant le jour 3
- Correction du consommateur : contrôle RH préalable à T-48h ayant repéré 22 lignes obsolètes avant l’import
- Indicateur de confiance : les renvois en double par les salariés ont diminué de 70%
- Prochaine revue : rétrospective après campagne dans les 5 jours ouvrés suivant la clôture
```

Après la clôture, les deux équipes tiennent une rétrospective de 30 minutes sous cinq jours ouvrés tant que la mémoire est fraîche, inscrivant les pré-contrôles et modèles éprouvés dans le manuel annuel de référence.

### Différencier des options d'examen proches sur itil-1.4b

Les scénarios portant sur la pratique de cocréation tentent souvent les candidats avec des optimisations techniques rapides ou des cibles internes de tickets plus dures. Appliquez trois tests pour choisir la réponse la plus solide :
- Rejetez les choix où le fournisseur IT optimise seulement la rapidité serveur ou le SLA de fermeture des tickets sans traiter la qualité des entrées consommateur, les validations ou la clarté de confirmation.
- Préférez les choix instaurant des **engagements observables du consommateur** (vérificateurs nommés, heures limites, communication claire) couplés à des **boucles de retour courtes et conjointes**.
- Privilégiez les réponses mesurant le succès par une **métrique de résultat partagée** sous responsabilité commune fournisseur-consommateur plutôt que par des indicateurs cloisonnés.

:::predict Anticipez avant de vérifier : pourquoi mesurer la vitesse de résolution des tickets IT séparément de l'exactitude des données RH maintient-il les taux d'erreur d'inscription inchangés d'année en année ?
Parce que des métriques d'activité séparées récompensent chaque camp pour l'optimisation de son propre silo (l'IT ferme les tickets plus vite ; les RH bouclent les imports à temps) sans révéler comment transferts, approbations tardives et confirmations floues interagissent. Une **mesure de résultat partagée** unique (inscriptions exactes du premier coup) contraint les deux parties à corriger ensemble les causes profondes.
:::

:::exam-lens Points de contrôle pratiques de l'objectif itil-1.4 d'ITIL Foundation (Version 5)
- Traduisez la cocréation de valeur en **actions observables du consommateur** (coupures, vérificateurs, approbations) associées aux actions du fournisseur (confirmations nettes, tri rapide des défauts).
- Privilégiez les **boucles de retour courtes et partagées** gouvernées par une mesure commune unique plutôt que des rapports départementaux séparés et lents.
- Traitez les **contournements** et la **perte de confiance** (états finaux ambigus) comme des retours exploitables de conception plutôt que comme une erreur de l'utilisateur.
:::
