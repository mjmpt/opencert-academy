---
id: itil-l-1.3
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.3]
lang: fr
title: "Offres de service et interactions de service"
summary: "Expliquez les offres de service et les interactions reliant fournisseur, consommateur et partenaires."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Discover how value is co-created", "Value co-creation"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["Who is ITIL (Version 5) aimed at overall", "continual improvement"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escalade sur les opérations de l'environnement de travail
Les responsables d'agences régionales remontent un blocage récurrent durant la semaine de paie : les équipes n'arrivent pas à s'authentifier sur les imprimantes partagées, les tickets rebondissent entre Services généraux, Identité IT et un prestataire externe d'impression, et ce dernier affirme que son contrat couvre uniquement la réparation matérielle. Chaque groupe soutient avoir traité sa file, mais les agences ne parviennent toujours pas à imprimer les dossiers de paie à temps. Votre mission consiste à définir une **offre de service** claire aux frontières explicites et à réparer les **interactions de service** rompues entre équipes.
:::

## Construire une offre de service autour des résultats consommateurs

Une **offre de service** est une description formelle d'un ou plusieurs services structurée pour répondre aux besoins d'un groupe précis de consommateurs. Une offre bien rédigée écarte les querelles de périmètre avant tout incident en précisant explicitement cinq éléments :

1. **Groupe consommateur cible** : qui dispose du droit d'utiliser l'offre (personnel des agences régionales).
2. **Résultat attendu** : ce que le consommateur obtient (authentification et impression fiables pendant la semaine de paie).
3. **Capacités incluses** : biens, accès aux ressources et actions de service réunis (dépannage d'identité, accès aux files d'impression, dépannage matériel géré).
4. **Exclusions explicites** : ce qui N'EST PAS inclus (par exemple, le support des imprimantes personnelles à domicile).
5. **Conditions d'utilisation** : prérequis et circuits d'escalade convenus.

Concevez l'offre autour de **l'intégralité du résultat pour le consommateur**, et non selon l'organigramme interne des équipes IT. Lorsqu'une offre manque d'exclusions, toute demande imprévue déclenche un renvoi de responsabilité ; lorsqu'elle découpe des étapes liées entre silos non coordonnés, les consommateurs doivent assembler le service eux-mêmes.

Voyez comment chacun des cinq éléments évite une défaillance opérationnelle précise en semaine de paie :
- Nommer le **groupe consommateur cible** empêche des demandes hors droit de saturer la capacité en période de pointe sans masquer les agences légitimes.
- Définir le **résultat attendu** contraint Identité, Services généraux et prestataire à optimiser l'impression ponctuelle des paies plutôt que de fermer des tâches isolées.
- Regrouper les **capacités incluses** dans une offre unique garantit que les employés ouvrent une seule demande au lieu de deviner si une panne de lecteur de badge relève d'Identité IT ou des Services généraux.
- Publier des **exclusions explicites** (imprimantes domestiques ou périphériques USB non standards) donne au centre de services l'autorité claire de refuser poliment les demandes hors périmètre en quelques minutes.
- Préciser les **conditions d'utilisation** (identifiants annuaire valides, matériel approuvé d'agence et délais d'escalade en semaine de paie) clarifie ce que le consommateur doit fournir pour permettre une prestation fluide.

## Tracer les interactions de service et les transferts responsables

La valeur ne vient pas d'une fiche statique de catalogue ; elle se réalise à travers les **interactions de service** (demandes, signalements d'incidents, changements, conseils et usage quotidien) reliant consommateur, fournisseur et prestataires d'appui. Les tickets rebondissent lorsque chaque équipe optimise sa propre file alors que personne ne porte le chemin de transfert.

Dans l'escalade des agences régionales, trois défauts d'interaction ont causé un retard de 48 heures alors même que chaque équipe respectait ses cibles internes :
1. **Entrée non structurée** : Le personnel appelait directement les Services généraux pour le matériel tout en écrivant à Identité IT pour la connexion, coupant un même incident en deux tickets sans lien.
2. **Perte de preuves au transfert** : Lorsque les Services généraux transféraient un ticket au prestataire d'impression, l'identifiant matériel de l'imprimante et les codes d'erreur du lecteur manquaient, entraînant le rejet de l'intervention.
3. **Absence de compteur de bout en bout** : Le prestataire suivait son SLA matériel de 4 heures à partir de l'acceptation valide du ticket, tandis que personne ne suivait le temps d'attente total subi par l'agence depuis le blocage des impressions.

Réparer les interactions exige de désigner **un propriétaire responsable du transfert** (ici, le centre de services) chargé de tenir la relation consommateur de l'ouverture à la vérification, de fixer les preuves minimales avant tout transfert et de mesurer le délai total de rétablissement face à l'échéance de paie.

```oca-walkthrough
{
  "id": "itil-l-1-3-interactions",
  "mode": "flow",
  "platform": "ITIL (Version 5) Service Interactions",
  "title": "Éliminer les tickets rebondissants grâce à un parcours d'interaction responsable",
  "caption": "La valeur circule lorsque rôles, preuves de transfert et responsabilité unique envers l'utilisateur relient fournisseur, équipes internes et prestataires.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    { "id": "user", "role": "Consommateur", "label": "Équipes régionales" },
    { "id": "desk", "role": "Propriétaire du transfert", "label": "Centre de services" },
    { "id": "idteam", "role": "Fournisseur interne", "label": "Équipe Identité" },
    { "id": "vendor", "role": "Fournisseur externe", "label": "Prestataire impression" }
  ],
  "edges": [
    { "from": "user", "to": "desk", "label": "guichet unique" },
    { "from": "desk", "to": "idteam", "label": "contrôle auth" },
    { "from": "idteam", "to": "vendor", "label": "envoi technicien" }
  ],
  "steps": [
    {
      "label": "1. Le consommateur entre par une frontière d'offre unique et claire",
      "note": "Le personnel régional signale un blocage d'impression de paie via une seule offre publiée au lieu d'hésiter entre IT et Services généraux.",
      "activeNodes": ["user", "desk"],
      "activeEdge": "user->desk",
      "states": { "user": "Paie bloquée", "desk": "Porte le parcours utilisateur" },
      "badge": "Le centre de services reste responsable de bout en bout"
    },
    {
      "label": "2. Des preuves structurées accompagnent le transfert interne",
      "note": "Le centre de services relève une seule fois l'ID utilisateur, l'ID imprimante et le code d'erreur puis transfère vers Identité avec un délai d'escalade défini.",
      "activeNodes": ["desk", "idteam"],
      "activeEdge": "desk->idteam",
      "states": { "idteam": "Vérifie badge et SSO" },
      "badge": "Des preuves claires évitent de répéter les questions aux utilisateurs"
    },
    {
      "label": "3. Le prestataire exécute la réparation matérielle encadrée",
      "note": "Une fois l'identité confirmée, l'intervention matérielle part sous contrat tandis que le centre de services suit le délai total de rétablissement.",
      "activeNodes": ["idteam", "vendor"],
      "activeEdge": "idteam->vendor",
      "states": { "vendor": "Répare le matériel" },
      "badge": "Le contrat matériel soutient l'offre ; le fournisseur porte le résultat"
    }
  ]
}
```

## Fournisseur et consommateur sont des rôles d'interaction, non des cases d'organigramme

Une même équipe interne agit couramment comme **fournisseur** dans une interaction et comme **consommateur** dans une autre :

| Contexte d'interaction | Rôle de l'IT environnement de travail | Rôle de l'équipe Identité | Rôle du prestataire externe d'impression |
|---|---|---|---|
| **Fournir l'impression en agence régionale** | **Fournisseur** (porte le résultat assemblé) | Fournisseur interne d'appui | **Fournisseur externe / Supplier** (délivre la réparation contractuelle) |
| **Consommer des jetons d'annuaire SSO** | **Consommateur** | **Fournisseur** | Non impliqué |
| **Provisionner des badges pour techniciens externes** | **Fournisseur** (accorde l'accès temporaire) | Autorité d'accès | **Consommateur** (consomme l'accès par identifiant) |

Fixer les rôles par interaction clarifie immédiatement les responsabilités : le prestataire fournit des réparations matérielles sous contrat, tandis que le fournisseur interne reste comptable de l'assemblage du résultat complet pour les employés.

```text
Fiche de l’offre publiée (connexion et impression dans les bureaux régionaux) :
- Consommateurs : employés des bureaux régionaux
- Résultat : le personnel se connecte et imprime les dossiers de paie sans délai
- Inclus : dépannage d’identité, accès à la file d’impression, intervention matérielle du fournisseur
- Exclu : imprimantes personnelles à domicile (hors périmètre)
- Responsable du transfert : le service desk gère les communications avec l’utilisateur de bout en bout et les délais d’escalade
```

### Vérifier l'offre corrigée lors de la semaine de paie suivante

Avant de clôturer l'escalade d'impression régionale, le responsable du service IT environnement de travail vérifie quatre signaux concrets durant la fenêtre mensuelle de paie suivante :
1. **Respect du point d'entrée unique** : Confirmez que 100 % des incidents régionaux de connexion et d'impression passent par l'offre publiée unique plutôt que par des boîtes privées d'équipe.
2. **Zéro ticket rebondissant** : Auditez les transferts entre centre de services, équipe Identité et prestataire externe pour vérifier que ID utilisateur, ID d'actif imprimante et codes d'erreur arrivent complets dès le premier envoi.
3. **Délai de rétablissement de bout en bout** : Comparez le chrono de réparation de 4 heures du prestataire avec le temps total écoulé pour le consommateur entre le signalement et l'impression réussie des paies.
4. **Clarté des exclusions** : Vérifiez que toute demande hors périmètre (comme une imprimante personnelle) a été fermée proprement en citant l'exclusion publiée plutôt que débattue au cas par cas.

Si les interventions du prestataire respectent le contrat alors que l'attente totale du consommateur dépasse encore l'échéance de paie, le propriétaire du service ajuste les délais internes de transfert avec Identité au lieu de blâmer le fournisseur externe.

### Différencier des options d'examen proches sur itil-1.3

Les questions portant sur les offres et interactions de service vérifient si vous confondez **organisation interne** et **rôles orientés consommateur**. Appliquez trois règles pour comparer les choix :
- Privilégiez les **offres de service groupées orientées résultat complet** avec exclusions explicites plutôt que des catalogues calqués sur les noms d'équipes IT internes.
- Placez la **responsabilité du résultat de bout en bout pour le consommateur** sur le fournisseur interne du service, même lorsqu'un prestataire externe réalise une partie technique sous contrat.
- Identifiez **fournisseur**, **consommateur** et **prestataire (supplier)** dynamiquement pour l'interaction précise décrite dans l'énoncé plutôt que de figer le titre d'un département.

:::predict Anticipez avant de vérifier : un prestataire externe d'imprimantes tient son SLA de réparation matérielle en 4 heures, mais les employés régionaux ont attendu 2 jours parce que le ticket a rebondi entre IT et Services généraux sans identifiant d'imprimante. Qui porte la responsabilité de corriger l'expérience utilisateur assemblée ?
**Le fournisseur interne du service (et son propriétaire de service nommé).** Le prestataire a rempli son livrable matériel encadré, mais assembler les capacités, les transferts et les résultats complets revient au fournisseur offrant le service de poste de travail.
:::

:::warning Erreurs fréquentes sur les offres et interactions de service
- **Publier des offres sans exclusions explicites** : des limites floues transforment chaque cas particulier en conflit de territoire entre services.
- **Concevoir des équipes sans transferts** : des équipes rapides isolément échouent lorsque les tickets rebondissent en perdant leur contexte entre files.
- **Confondre intitulés d'organigramme et rôles d'interaction** : une équipe peut fournir un service vers l'amont tout en consommant réseau ou identité vers l'aval.
- **Laisser un contrat étroit de prestataire définir le résultat consommateur** : des clauses matérielles ne remplacent jamais la responsabilité globale sur le poste de travail.
:::

:::exam-lens Points de contrôle de l'objectif itil-1.3 d'ITIL Foundation (Version 5)
- Définissez une **offre de service** avec groupe consommateur ciblé, résultat, capacités incluses et **exclusions explicites**.
- Reconnaissez que **la valeur se réalise par les interactions de service** ; tickets rebondissants et perte d'informations au transfert sont des défaillances d'interaction exigeant un responsable identifié.
- Attribuez **fournisseur**, **consommateur** et **prestataire** comme des **rôles dynamiques par interaction**, et non comme des titres permanents de département.
:::
