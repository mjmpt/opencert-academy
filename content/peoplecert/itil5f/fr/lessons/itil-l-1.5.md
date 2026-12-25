---
id: itil-l-1.5
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.5]
lang: fr
title: "Relations de service et rôles des parties prenantes"
summary: "Expliquez les relations de service et les rôles qui assument la responsabilité en leur sein."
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

:::brief Audit IT clinique après fusion
Un groupe hospitalier a fusionné trois cliniques régionales au sein d'une organisation de services IT partagée. Six mois plus tard, des super-utilisateurs de clinique contournent toujours le centre de services pour appeler directement leur technicien local favori, la finance demande qui a autorisé un changement risqué de base de données durant le week-end ayant retardé les consultations du lundi, et un fournisseur externe invoque un « retard contractuel » anonyme sans aucune trace écrite. Avant qu'un autre changement du week-end ne perturbe le planning des patients, le directeur des services doit attribuer des **rôles de parties prenantes** clairement responsables au sein de la relation de service.
:::

## Comment les relations de service relient les rôles dans un flux de valeur

Une **relation de service** est la coopération continue entre un **fournisseur de services** et un **consommateur de services** (souvent soutenue par des équipes internes, des **fournisseurs externes / suppliers** et des **partenaires**) afin de cocréer de la valeur via la fourniture de services, la consommation de services et la gestion des relations.

Des relations saines se gèrent activement comme tout actif organisationnel. Après une fusion telle que le rapprochement des trois cliniques, les anciennes pratiques persistent souvent : des super-utilisateurs contactent encore des numéros directs, des responsables demandent officieusement des ajustements de base le week-end et des prestataires externes s'en tiennent à des clauses matérielles étroites en supposant que quelqu'un d'autre assume la stabilité du planning. Lorsque attentes, autorité de risque et chemins d'escalade restent implicites, les canaux parallèles personnels remplacent les flux officiels et personne ne peut expliquer qui a accepté un risque métier après un incident.

Établir une gouvernance nette des relations résout trois problèmes simultanément :
1. **Supprime les canaux parallèles de support** : Tous les incidents et changements passent par des circuits enregistrés afin que les perturbations récurrentes deviennent des tendances mesurables plutôt que des faveurs privées.
2. **Rattache l'acceptation du risque à une responsabilité nommée** : Chaque fois qu'un changement de week-end ou un contournement temporaire introduit un risque opérationnel ou de conformité, un seul rôle responsable l'approuve et le signe.
3. **Distingue la livraison fournisseur de la propriété du résultat** : Les vendeurs externes répondent de leurs livrables contractuels, tandis que le fournisseur interne répond de l'assemblage d'un environnement de planification clinique sûr et fiable.

## Rôles clés des parties prenantes et limites décisionnelles

Une même personne peut porter plusieurs casquettes dans une petite clinique, mais consigner par écrit **quel rôle** détient l'autorité pour chaque acte évite les décisions sans traçabilité :

| Rôle de partie prenante | Devoir principal dans la relation | Limite d'autorité | Confusion fréquente à éviter |
|---|---|---|---|
| **Consommateur de service** | Utilise le service, fournit les intrants opérationnels et juge les résultats obtenus | Signale expérience et impact sur les résultats | Supposer que tout consommateur dispose aussi du pouvoir budgétaire |
| **Fournisseur de service** | Construit, exploite et soutient les capacités du service | Délivre selon les offres et niveaux de service convenus | Supposer que les techniciens peuvent accepter seuls un risque clinique |
| **Fournisseur externe (Supplier)** | Fournit matériel, logiciel ou support spécialisé sous contrat | Exécute les livrables contractuels définis et signale les défauts | Traiter un prestataire sous contrat comme propriétaire du résultat complet |
| **Sponsor** | Autorise le budget et porte l'investissement stratégique au niveau exécutif | Approuve le financement et le périmètre stratégique | Attendre du sponsor exécutif qu'il gère le risque opérationnel quotidien |
| **Propriétaire de service (Service Owner)** | Porte la responsabilité globale du résultat et du risque opérationnel d'un service nommé | Accepte les contournements opérationnels et autorise les arbitrages de risque | Laisser l'acceptation de risque se diluer dans des échanges informels |
| **Rôle de relation métier** | Traduit entre contraintes du fournisseur et priorités du consommateur | Anime les revues de service, l'alignement de la demande et les plans conjoints d'amélioration | Transformer les revues en séances unilatérales de défense des SLA |

## Gérer activement des intérêts divergents

Les différentes parties prenantes optimisent naturellement des priorités distinctes : les fournisseurs protègent l'effort opérationnel et la stabilité, les consommateurs poussent pour des résultats plus rapides avec moins de friction et les sponsors veillent au retour sur investissement. Ces intérêts convergent en partie, mais s'alignent rarement d'eux-mêmes.

Une **gestion active des relations** fait émerger les tensions tôt grâce à :
- **Des revues de service courtes et récurrentes** examinant des preuves partagées de résultat plutôt que des cérémonies contractuelles annuelles.
- **Des enregistrements explicites d'acceptation de risque** nommant le Propriétaire de service ayant validé un contournement ou une fenêtre de changement du week-end.
- **Des fiches de relation publiées** mises à jour dès qu'évoluent périmètre clinique, contrats ou interlocuteurs clés, mettant fin aux « versions privées de la vérité ».

```text
Carte consolidée des rôles du service de planification clinique :
- Service : environnement de travail clinique et support à la planification des patients
- Consommateurs : personnel des cliniques régionales et responsables de cabinet
- Fournisseur : organisation consolidée des services informatiques hospitaliers
- Fournisseurs externes : opérateur réseau et fournisseur des postes médicaux
- Sponsor : directeur des opérations (autorise le financement annuel)
- Responsable de service : responsable des systèmes cliniques (seule autorité habilitée à accepter le risque opérationnel d’un changement)
- Cadence de revue : revue partagée des résultats toutes les deux semaines et approbations de changements du week-end consignées
```

### Auditer la carte des rôles post-fusion avant le prochain changement du week-end

Pour prouver que la carte des rôles fonctionne sous contrainte réelle et ne reste pas un schéma mural, le directeur des services réalise trois contrôles opérationnels avant la prochaine fenêtre planifiée de maintenance de base de données :

1. **Contrôle du respect des canaux** : Examinez les deux dernières semaines de tickets cliniques et confirmez que les demandes des super-utilisateurs sont passées par le centre de services plutôt que par les téléphones mobiles de techniciens locaux. Toute demande hors circuit est consignée rétroactivement et réorientée vers l'entrée standard.
2. **Traçabilité du changement et signature du risque** : Inspectez le prochain ticket de maintenance du week-end pour vérifier que l'impact sur les consultations du lundi matin figure au dossier, que le délai de retour arrière est précisé et que le **Propriétaire des systèmes cliniques** (et non un technicien ou un commercial fournisseur) a signé l'acceptation du risque opérationnel.
3. **Alignement des frontières fournisseurs** : Vérifiez que le fournisseur de postes médicaux et l'opérateur réseau disposent de contacts d'escalade écrits et d'engagements de réponse liés à l'ordre du jour bimensuel, supprimant l'excuse vague de « retard contractuel ».

Lorsque le directeur des opérations (sponsor), les responsables cliniques (consommateurs), le Propriétaire des systèmes cliniques (responsabilité fournisseur) et les vendeurs (suppliers) agissent chacun dans leur mandat défini, la maintenance du week-end cesse de provoquer des surprises le lundi matin.

### Prévenir les trois ruptures relationnelles les plus fréquentes après fusion

Les organisations de services fusionnées échouent rarement par manque de compétence technique ; elles cèdent lorsque d'anciennes habitudes informelles heurtent la nouvelle gouvernance partagée. Trois garde-fous pratiques comblent aussitôt ces brèches :
- **Retirer en toute transparence les contournements directs vers les techniciens** : Associez un briefing de 15 minutes en clinique à un formulaire d'urgence en un clic afin que les super-utilisateurs obtiennent une aide officielle plus rapide qu'un appel sur portable privé.
- **Imposer des journaux de transfert visibles aux fournisseurs** : Exigez du vendeur matériel et de l'opérateur réseau qu'ils consignent chaque horodatage d'intervention et statut d'anomalie dans l'outil partagé de tickets plutôt que dans des fils e-mail privés.
- **Publier une matrice d'autorité d'une page** : Indiquez clairement quels changements un technicien peut exécuter selon des critères standards préapprobés par rapport aux arbitrages de risque exigeant l'accord écrit du Propriétaire de service.

### Différencier des options d'examen proches sur itil-1.5

Les questions d'examen sur les relations de service vérifient si vous confiez l'autorité au rôle ITIL exact qui la détient :
- Attribuez **l'autorisation budgétaire et le parrainage stratégique** au **Sponsor**, **l'usage quotidien et le retour d'expérience sur les résultats** aux **Consommateurs**, et **la livraison des composants sous contrat** aux **Fournisseurs externes (Suppliers)**.
- Attribuez **la responsabilité de bout en bout du résultat et l'acceptation du risque opérationnel** (contournements ou changements risqués) au **Propriétaire de service** nommé, jamais à un vendeur externe ni à un technicien de terrain.
- Retenez **des revues de service régulières fondées sur des preuves** et **des fiches de relation documentées** plutôt que la confiance informelle, les contacts privilégiés ou des points contractuels uniquement annuels.

:::predict Anticipez avant de vérifier : un vendredi après-midi lors d'une panne, un fournisseur externe de postes de travail propose un contournement temporaire qui contourne la journalisation d'audit normale jusqu'au lundi matin. Le responsable de compte du fournisseur peut-il autoriser ce contournement au nom de l'hôpital ?
**Non.** Le fournisseur externe peut proposer des options et expliquer l'impact technique, mais **seul le Propriétaire de service interne responsable** (après consultation clinique ou conformité le cas échéant) détient l'autorité d'accepter un risque opérationnel et réglementaire au nom du consommateur.
:::

:::warning Schémas d'échec dans la gouvernance des relations
- **S'appuyer sur des circuits parallèles du « technicien favori »** : les faveurs informelles détruisent la visibilité, vident les données de tendance et laissent zéro piste d'audit en cas d'incident.
- **Laisser l'acceptation de risque anonyme** : changements de week-end et contournements temporaires doivent nommer le rôle responsable ayant accepté l'impact consommateur.
- **Confondre livrables fournisseur et propriété de service** : les éléments sous contrat soutiennent le service, tandis que le fournisseur interne porte le résultat assemblé.
- **Tenir des revues uniquement annuelles** : attendre douze mois pour vérifier les attentes laisse les décalages silencieux dégénérer en litiges formels.
:::

:::exam-lens Points de contrôle de l'objectif itil-1.5 d'ITIL Foundation (Version 5)
- Identifiez les **rôles exacts de parties prenantes** présents dans un scénario (consommateur, fournisseur, fournisseur externe/supplier, sponsor, propriétaire de service, rôle de relation métier) avant de choisir une action.
- Attribuez **l'acceptation du risque opérationnel** pour changements et contournements au **Propriétaire de service** nommé, jamais à un contact informel ni à un prestataire externe.
- Préférez des **revues de service actives et régulières** appuyées sur des dossiers partagés plutôt que des suppositions tacites ou des rituels contractuels annuels.
:::
