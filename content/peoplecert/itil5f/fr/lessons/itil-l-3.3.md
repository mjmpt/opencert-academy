---
id: itil-l-3.3
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.3]
lang: fr
title: "Activités d'acquisition et de construction"
summary: "Expliquez l'acquisition et la construction des offres, y compris les choix faire, acheter ou s'associer."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support", "management practices", "official practice guides support consistent"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Décision de remplacement de flotte logistique
Une entreprise logistique régionale doit remplacer son logiciel vieillissant de planification de tournées sur douze entrepôts. La finance compare trois propositions très contrastées : un outil SaaS standard affichant la redevance la plus basse en année un, un développement interne complet et une plateforme régionale d'un partenaire adaptée à trois entrepôts sous température dirigée. Choisir avec justesse dans **Acquérir et Construire** impose d'évaluer le coût complet sur tout le cycle de vie (intégration, formation, support et conditions de sortie), de préserver les mises à jour standards via la discipline de configuration et de prouver l'**opérabilité** avant la Transition.
:::

## Comparer Faire, Acheter et S'associer sur la valeur totale du cycle de vie

Le tarif initial de licence ou de développement ne raconte qu'une fraction de la réalité financière et opérationnelle. Un abonnement SaaS 40 % moins cher la première année devient souvent la piste la plus onéreuse dès la troisième année une fois ajoutés connecteurs spécifiques, formation en dépôt, frais de modification éditeur et pénalités de résiliation. Tout choix d'Acquérir ou Construire doit évaluer six facteurs ensemble sur la durée de vie utile :
1. **Adéquation au résultat** : Avec quelle justesse l'option couvre-t-elle contraintes de tournée, seuils thermiques et fiabilité de dispatch des douze entrepôts ?
2. **Coût complet de cycle de vie** : Additionnez licences ou développement, reprise de données, intégrations API, formation des équipes, masse salariale de support et **coût de sortie ou de remplacement** sur trois à cinq ans.
3. **Délai d'obtention de valeur** : À quelle vitesse les dépôts obtiennent-ils des gains mesurables sans attendre dix-huit mois un développement sur mesure ?
4. **Risque opérationnel et de livraison** : Que se passe-t-il si des développeurs clés quittent l'entreprise, ou si un éditeur SaaS relève ses prix ou supprime une règle locale ?
5. **Compétences internes requises** : L'entreprise dispose-t-elle réellement des compétences d'ingénierie produit, correctifs sécurité et astreinte 24/7 pour porter une application propre à long terme ?
6. **Souplesse d'évolution et de sortie** : L'entreprise peut-elle absorber les correctifs éditeur sans heurts et exporter l'historique des tournées sans frais prohibitifs en cas de changement ?

| Option d'approvisionnement | Atout majeur | Coût caché de cycle de vie à chiffrer d'avance | Discipline de gouvernance exigée |
|---|---|---|---|
| **Acquérir (Acheter standard)** | Délai court, feuille de route et support éditeur | Effort d'intégration, écarts fonctionnels, migration et verrouillage contractuel | Privilégier la **configuration** plutôt que la modification lourde du noyau pour garder les mises à jour |
| **Construire (Faire en interne)** | Adéquation exacte aux règles légales ou différenciantes uniques | Salaires continus d'ingénierie, correctifs sécurité, astreinte, risque de rotation | Intégrer l'**opérabilité** (supervision, procédures, repli, contrôle d'accès) dès le code |
| **S'associer (Coadapter)** | Savoir-faire métier et livraison régionale partagée | Dépendance partenaire, droits partagés sur évolutions, clauses de préavis | Encadrer strictement le périmètre adapté, la gouvernance conjointe et les clauses de sortie |

### Discipliner configuration contre personnalisation sur les outils acquis

Lorsque les dépôts réclament des adaptations sur un SaaS standard, séparez **configuration** (paramétrages natifs, règles métier et champs supportés) de **personnalisation** (réécriture du coeur logiciel ou branches dédiées). La configuration préserve les mises à jour automatiques de l'éditeur et les SLA standards. La personnalisation profonde casse la compatibilité ascendante, alourdit les tests de non-régression à chaque correctif de sécurité et enferme l'acheteur dans des contrats captifs. Réservez le code spécifique aux obligations légales prouvées ou aux vrais avantages concurrentiels, et simplifiez les vieilles habitudes locales dès lors que le résultat reste intact.

## Atelier interactif de décision : choisir et verrouiller l'étape du logiciel de tournées

Prenez deux décisions consécutives de gouvernance dans Acquérir et Construire pour le déploiement sur les douze entrepôts.

```oca-lab
{
  "id": "itil-l-3-3-acquire-branch",
  "type": "branch",
  "title": "Gouverner le choix faire, acheter ou s'associer pour la planification de tournées",
  "prompt": "Prenez deux décisions consécutives dans Acquérir et Construire protégeant la valeur totale du cycle de vie et la préparation opérationnelle.",
  "trademark": "Illustrative governance exercise. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "start": "a1",
  "nodes": {
    "a1": {
      "prompt": "Étape 1 : L'éditeur SaaS standard affiche la licence la moins chère la première année, mais les chefs d'entrepôt exigent de réécrire 14 modules centraux pour reproduire chaque particularité de leurs anciens tableurs. Que doit recommander le propriétaire de service ?",
      "choices": [
        {
          "label": "Comparer le coût complet de cycle de vie (intégration, formation, support, sortie) entre options, configurer le standard uniquement pour les règles légales ou de résultat prouvées et mener un pilote sur un entrepôt avant généralisation",
          "outcome": "Protège l'ajustement standard et la valeur du cycle de vie",
          "verdict": "best",
          "explain": "La configuration préserve le support éditeur et les futures montées de version tout en gardant un coût complet réaliste. Un pilote sur un site révèle les écarts avant d'engager toute la flotte.",
          "next": "a2"
        },
        {
          "label": "Signer aussitôt la licence SaaS la moins chère en année un et payer l'éditeur pour personnaliser en profondeur les 14 anciens flux locaux",
          "outcome": "Détruit la trajectoire de mise à jour et masque le coût de cycle de vie",
          "verdict": "avoid",
          "explain": "Modifier en profondeur un produit standard brise les évolutions futures, gonfle les frais continus de maintenance et annule l'intérêt d'un achat standard."
        }
      ]
    },
    "a2": {
      "prompt": "Étape 2 : Le développement termine les fonctions d'optimisation de tournées deux semaines en avance, mais les alertes de supervision, les guides d'exploitation dépôt et les procédures de retour arrière ne sont ni construits ni testés. L'ingénierie demande de passer en Transition dès lundi. Comment décidez-vous ?",
      "choices": [
        {
          "label": "Valider immédiatement la Transition puisque les tests unitaires fonctionnels sont verts et que le support rédigera les guides après lancement",
          "outcome": "Livre un service inopérable en Transition",
          "verdict": "avoid",
          "explain": "Une réalisation fonctionnellement achevée sans supervision, procédures, contrôle d'accès ni retour arrière testé transforme le lancement en usine à incidents."
        },
        {
          "label": "Bloquer le jalon de sortie tant que les livrables d'opérabilité (tableaux de supervision, repli testé, guides support et transfert formé) ne sont pas vérifiés aux côtés des fonctions",
          "outcome": "Impose l'opérabilité intégrée",
          "verdict": "best",
          "explain": "Les livrables d'Acquérir et Construire incluent dès le départ l'opérabilité et la préparation à la Transition, et non le seul code ou des écrans paramétrés."
        }
      ]
    }
  }
}
```

## L'opérabilité comme livrable non négociable de Construction

Que l'on achète, construise ou s'associe, **Construire n'est jamais fini quand le code compile**. L'opérabilité doit être conçue et testée dans Acquérir et Construire avant d'ouvrir la Transition :
- **Télémétrie et alertes** : Contrôles automatisés de santé, seuils de latence et alertes de rupture de flux visibles sur des tableaux partagés d'exploitation.
- **Déploiement et retour arrière éprouvés** : Procédures de repli documentées et répétées en préproduction pour annuler en quelques minutes une table défectueuse sans bloquer douze entrepôts.
- **Preuves sécurité, accès et reprise** : Droits par rôle par dépôt, tests de sauvegarde/restauration et fiches d'erreurs connues prêtes pour le niveau 1.
- **Passage de relais formé au support** : Équipes du centre de services et coordinateurs formés aux incidents courants de dispatch avant le premier pilote.

### Encadrer le déploiement sur douze dépôts par un pilote ciblé

Au lieu de signer un engagement figé sur douze entrepôts sur la foi d'une démonstration commerciale, le propriétaire du service logistique structure Acquérir et Construire autour d'un jalon mesurable de sortie :

```text
Compte rendu de sortie d’Acquérir et Construire (plateforme de planification des itinéraires) :
- Répartition des approvisionnements : cœur SaaS standard configuré pour 9 dépôts et module de chaîne du froid partenaire pour 3 dépôts
- Coût du cycle de vie : coût total de possession modélisé sur 3 ans (licences, intégration API, formation, clause d’export des données à la sortie)
- Personnalisation : 12 des 14 particularités héritées des feuilles de calcul abandonnées ; 2 règles légales de chaîne du froid configurées
- Exploitabilité : seuils d’alerte, retour arrière testé (< 15 min) et guides d’exploitation des dépôts vérifiés pendant le pilote
- Règle de passage : la transition multi-dépôts ne s’ouvre qu’après validation de l’exploitabilité et du SLA d’expédition pendant un pilote de 14 jours
```

Si le pilote révèle une alerte GPS manquante ou un cas thermique ambigu, la correction s'opère à bas coût dans Construire avant que onze autres entrepôts n'en dépendent.

### Encadrer dépendances partenaires et clauses de sortie avant signature

Lorsqu'une organisation s'associe avec un acteur régional pour des briques spécialisées, telles que les tournées sous température dirigée de trois des douze sites, la gouvernance d'Acquérir et Construire doit verrouiller les frontières commerciales et opérationnelles avant l'intégration technique :
- **Frontière d'adaptation** : Précisez quelles règles de chaîne du froid relèvent du paramétrage partenaire versus code spécifique, et qui maintient ces extensions lorsque les API centrales évoluent.
- **Protocole partagé d'incidents et changements** : Définissez délais de prise en charge et co-diagnostic quand une alerte thermique échoue entre le coeur SaaS et le module froid partenaire.
- **Sortie propre et portabilité des données** : Exigez formats standards d'export de l'historique de tournées, préavis de dépréciation d'API et tarifs d'accompagnement encadrés pour éviter tout verrouillage bloquant en année quatre.

### Vérifier l'opérabilité intégrée via un exercice réel à blanc

Les listes de contrôle sur papier ne prouvent jamais l'opérabilité. Avant de quitter Acquérir et Construire, l'équipe logistique exécute un exercice de panne en environnement de test : simulez un import corrompu de planning d'entrepôt, vérifiez le déclenchement de l'alerte automatique sous cinq minutes, confirmez que l'analyste retrouve la fiche exacte d'erreur connue, contrôlez la trace propre dans le journal d'audit des accès et exécutez le retour arrière complet en moins de quinze minutes. Réussir cet exercice réel garantit à la Transition un service exploitable plutôt qu'un simple jeu de fonctionnalités.

### Différencier des options d'examen proches sur itil-3.3

Les questions sur Acquérir et Construire testent réalisme financier, discipline d'évolution et opérabilité intégrée. Appliquez trois repères :
- Écartez les choix comparant les offres uniquement sur le **prix de licence année un** ou les **heures initiales de code** ; exigez le **coût complet du cycle de vie**, incluant intégration, support durable, formation et clauses de sortie.
- Préférez la **configuration standard** (et la simplification des anciens usages) à la personnalisation lourde des progiciels pour préserver support et mises à jour éditeur.
- Écartez les réponses transférant le code en Transition avant validation des **livrables d'opérabilité** (supervision, repli testé, sécurité, procédures et support formé).

:::predict Anticipez avant de vérifier : pourquoi ITIL met-il fortement en garde contre la personnalisation lourde d'un progiciel standard acquis lorsqu'une configuration native associée à une légère adaptation des habitudes atteint le même résultat métier ?
Parce que **la personnalisation lourde brise les montées de version standards**, multiplie les coûts de tests de non-régression à chaque correctif fournisseur et affaiblit le support éditeur, transformant un achat économique en dette de maintenance permanente.
:::

:::exam-lens Points de contrôle de l'objectif itil-3.3 d'ITIL Foundation (Version 5)
- Évaluez les choix **Faire, Acheter et S'associer** sur le **coût total du cycle de vie** (licence/build, intégration, formation, support et **conditions de sortie**), adéquation, délai, compétences et risque, jamais sur la seule année un.
- Privilégiez la **configuration** plutôt que la personnalisation profonde afin de préserver les mises à jour standards et le support fournisseur.
- Exigez les **livrables d'opérabilité** (supervision, repli testé, procédures, sécurité, support formé) comme **critères obligatoires de sortie d'Acquérir et Construire** avant d'entrer en Transition.
:::
