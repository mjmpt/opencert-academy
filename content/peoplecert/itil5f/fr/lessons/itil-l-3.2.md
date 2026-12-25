---
id: itil-l-3.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.2]
lang: fr
title: "Activités de découverte et de conception"
summary: "Expliquez comment découvrir la demande et concevoir des produits et des services adaptés aux résultats."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["A shared understanding of how value is defined and delivered", "Measurable performance and informed decision-making"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Note préalable aux achats du portail municipal des autorisations
Une municipalité souhaite réunir six anciens sites d'autorisations d'urbanisme et de voirie, quatre boîtes mail partagées et une ligne téléphonique saturée au sein d'un portail citoyen unique. Un éditeur remet en 48 heures un devis séduisant, mais le service juridique avertit que les délais légaux d'instruction varient fortement selon la demande et les agents d'accueil signalent de fortes pointes après les élections locales. Avant de signer le moindre contrat d'achat, les activités de **Découvrir** et **Concevoir** doivent prouver la demande réelle, qualifier la fiabilité des preuves et figer contraintes et exclusions de périmètre.
:::

## Découvrir : prouver le problème, la demande et la solidité des preuves

**Découvrir** répond à la question « quel problème réel de consommateur vaut la peine d'être résolu, pour qui et sous quelles contraintes ? » avant que quiconque ne chiffre un logiciel ou ne choisisse un fournisseur. Une découverte rigoureuse rassemble des faits opérationnels solides plutôt qu'une seule anecdote frappante de direction :

- **Volume de demande et d'échecs** : 12 mois d'historique de dossiers, pointes saisonnières, abandons en attente téléphonique et taux de reprise par catégorie d'autorisation.
- **Contournements observés sur le terrain** : immersion aux côtés des agents en semaine de pointe pour repérer les exceptions légales cachées et les tableurs informels.
- **Contraintes dures** : délais légaux d'instruction, obligations d'accessibilité, durées de conservation des données et limites réalistes d'effectifs.

Point décisif, une découverte disciplinée **qualifie le niveau de preuve** et consigne ce qui reste incertain. La conception s'engage fermement là où les faits sont établis (délais légaux validés par les juristes) et garde de la souplesse là où l'incertitude demeure (vitesse à laquelle les habitants basculeront du téléphone vers le formulaire en ligne). Attribuer des niveaux de confiance, par exemple Élevé pour les obligations légales vérifiées, Moyen pour la répartition historique des canaux et Faible pour les projections d'adoption, empêche des hypothèses non vérifiées de se figer en clauses contractuelles rigides.

Constatez comment l'omission de Découvrir crée des surcoûts majeurs sur le portail municipal :
- Un vendeur chiffrant en 48 heures tarifie le parcours idéal en ignorant six compteurs légaux distincts entre permis de construire, manifestations et stationnement.
- Sans observation des agents après les élections, les concepteurs manquent les vérifications manuelles d'exception menées sur les dossiers patrimoniaux incomplets.
- Sans tester tôt les lecteurs d'écran, les défauts d'accessibilité apparaissent seulement en recette finale, quand refondre l'interface coûte dix fois plus cher.

## Concevoir : façonner l'offre entière, pas seulement les maquettes d'écran

**Concevoir** traduit les constats validés de découverte en plan d'action couvrant les quatre dimensions. Les maquettes d'écran ne représentent qu'une fraction de la conception ; un dossier complet de décision de conception fixe :

| Domaine de conception | Ce qu'il tranche avant l'achat | Défaillance tardive évitée |
|---|---|---|
| **Résultats et exclusions de périmètre** | Familles exactes d'autorisations incluses, exclusions explicites et résultats ciblés pour les habitants | Dérive incontrôlée du périmètre en milieu de développement |
| **Contraintes légales et d'accessibilité** | Compteurs réglementaires obligatoires, traces d'audit et conformité aux aides techniques | Lancement d'un portail esthétique qui manque les délais légaux ou échoue à l'audit d'accessibilité |
| **Modèle opératoire et rôles** | Transferts des agents d'accueil, responsables d'escalade, renforts en période de pointe et limites fournisseurs | Construction d'un logiciel sans effectifs ni formation pour l'exploiter |
| **Prototypes des parcours difficiles** | Prototypes légers testés avec de vrais habitants et agents sur les deux flux les plus complexes | Découverte de cas limites impossibles après avoir dépensé tout le budget de build |

### Prototyper d'abord les parcours les plus ardus

Les équipes perdent souvent leurs premières semaines de conception à polir les écrans de connexion et fiches simples tout en repoussant les exceptions légales complexes à la fin. Une conception solide inverse cet ordre : réalisez des prototypes cliquables simples des deux parcours les plus difficiles, notamment les autorisations multi-acteurs d'événements à règles sonores croisées et les renouvellements d'enseignes commerciales après élection, et observez de vrais résidents et agents d'accueil les parcourir avec lecteur d'écran actif. Voir cinq usagers bloquer sur une question réglementaire ambiguë révèle davantage en deux après-midis qu'un cahier des charges de 60 pages relu en salle.

## Maintenir la découverte ouverte après validation du design

Découvrir ne s'arrête pas net le jour où un dossier de conception est signé. Les premiers prototypes, contraintes techniques des prestataires et premiers tickets en production mettent invariablement au jour des détails de demande manqués lors des entretiens initiaux. Traiter la découverte comme un **canal continu de retour** permet d'ajuster à bas coût tant que les changements sont modestes, au lieu de défendre des hypothèses erronées jusqu'à l'échec du lancement.

De même, impliquez **tôt** habitants, agents de guichet, juristes et spécialistes de l'accessibilité et consignez les avis divergents au relevé de décision. Consulter les équipes concernées *après* la signature du marché transforme la concertation en simple annonce unilatérale.

```text
Compte rendu de décision Découvrir et Concevoir avant l’approvisionnement :
- Preuves de découverte : volumes de permis sur 12 mois, causes d’échec et profil de pointe après les élections
- Fiabilité des preuves : élevée pour les échéances légales (vérifiées par le juridique) ; moyenne pour le taux de transfert en ligne
- Limites de conception : permis de construire, d’événement et de stationnement inclus ; recours patrimoniaux exclus (phase 2)
- Preuve du prototype : 2 parcours de permis les plus complexes testés avec des habitants, des agents et des lecteurs d’écran
- Passage à Acquérir : responsable nommé, modèle opérationnel, validation d’accessibilité et risques non résolus consignés
```

### Franchir le jalon préalable aux achats vers Acquérir et Construire

Avant que la ville ne publie l'appel d'offres ou ne signe un contrat de réalisation, le propriétaire de service contrôle quatre points concrets face au dossier ci-dessus :
1. **Périmètre vérifié** : Permis de construire, manifestations et stationnement entrent dans le périmètre avec leurs compteurs légaux documentés, tandis que les recours patrimoniaux figurent explicitement dans les exclusions de phase deux.
2. **Hypothèses qualifiées par preuve** : Toute estimation incertaine de volume (telle la part d'appels téléphoniques basculant vers le web) porte un indice de confiance Moyen et une marge souple de licences ou de support.
3. **Modèle opératoire signé** : Responsables d'accueil, juristes conformité et support ont validé la couverture en semaine de pointe et les circuits d'exception.
4. **Journal des réserves et risques** : Les réserves en suspens d'agents ou de testeurs d'accessibilité restent consignées avec propriétaires nommés au lieu d'être lissées pour profiter d'une remise fournisseur valable jusqu'à vendredi.

### Relier les choix de Découvrir et Concevoir aux résultats mesurables

Avant d'ouvrir l'étape Acquérir et Construire, l'équipe du portail municipal traduit ses décisions de conception en métriques de référence précises afin que construction et transition sachent mesurer la réussite :
- **Respect des délais légaux** : Zéro échéance réglementaire dépassée sur les familles construction, événements et stationnement pendant les pointes post-électorales.
- **Complétude dès le premier dépôt** : Baisse des dossiers incomplets (aujourd'hui source de reprises en guichet) grâce aux aides de saisie validées sur prototype.
- **Validation d'accès assisté** : Achèvement confirmé au lecteur d'écran et au clavier seul sur les deux parcours les plus ardus avant rédaction du cahier des charges définitif.

### Différencier des options d'examen proches sur itil-3.2

Les questions sur Découvrir et Concevoir évaluent la discipline de séquence et la netteté de périmètre. Appliquez trois filtres lors du choix :
- Placez **Découvrir** (preuves de demande, contournements, contraintes légales, qualification des preuves) strictement avant tout chiffrage ferme ou engagement fournisseur.
- Rejetez les réponses réduisant **Concevoir** à des maquettes d'écran ; exigez rôles opératoires, obligations légales/accessibilité, métriques et **exclusions explicites de périmètre**.
- Préférez les réponses impliquant habitants, agents terrain et spécialistes **avant** la signature contractuelle et maintenant les boucles de découverte ouvertes en exploitation.

:::predict Anticipez avant de vérifier : un éditeur propose 20 % de remise si la ville signe ce vendredi un marché à périmètre figé avant d'observer les agents de guichet ou de vérifier les délais légaux propres à chaque permis. Pourquoi le sponsor doit-il suspendre l'achat ?
**Chiffrer et signer une réalisation avant Découvrir et Concevoir enferme la ville dans le prix d'un problème non vérifié.** Les délais réglementaires cachés, exigences d'accessibilité et contraintes d'accueil en pointe ressurgiront en cours de projet sous forme d'avenants coûteux ou d'un portail non conforme dès le premier jour.
:::

:::warning Pièges fréquents de Découvrir et Concevoir
- **Passer directement aux devis fournisseurs** : un prix exact sur le mauvais périmètre reste une dépense gâchée.
- **Réduire la conception à la finition graphique** : de belles interfaces ne remplacent ni conformité légale, ni rôles, ni capacité opératoire, ni exclusions.
- **Prendre une anecdote frappante pour une demande validée** : qualifiez la fiabilité des preuves et consignez explicitement ce qui reste inconnu.
- **Oublier les exclusions explicites de périmètre** : sans frontières écrites, chaque partie prenante suppose son cas particulier inclus.
- **Consulter le terrain après signature du contrat** : une consultation tardive annonce des faits accomplis au lieu de détecter les défauts à moindre coût.
:::

:::exam-lens Points de contrôle de l'objectif itil-3.2 d'ITIL Foundation (Version 5)
- Situez les **preuves de demande, volume, contournements et contraintes (Découvrir)** strictement avant tarification ou sélection fournisseur.
- Jugez la complétude de **Concevoir** sur résultats, rôles opératoires, contraintes légales/accessibilité, mesures et **exclusions explicites**, jamais sur les seuls écrans.
- Impliquez tôt consommateurs, équipes terrain et spécialistes, prototypez d'abord les flux difficiles et gardez les retours de découverte ouverts vers la construction et l'exploitation.
:::
