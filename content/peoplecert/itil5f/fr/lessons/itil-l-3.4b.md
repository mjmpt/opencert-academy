---
id: itil-l-3.4b
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.4]
lang: fr
title: "Activités d'exploitation, de délivrance et de support"
summary: "Expliquez comment exploiter, délivrer et supporter les services après la transition."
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

:::brief Revue de crise du service d'eau durant une semaine d'intempéries
Une régie régionale des eaux gère alertes de fuite, notifications SMS aux habitants et envoi d'équipes terrain sur une même plateforme numérique. Lors d'une semaine de tempête sévère, le trafic d'alertes triple : les serveurs affichent 99,98 % de disponibilité, mais deux files d'envoi non coordonnées déclenchent des interventions en double sur le terrain et des modèles SMS ambigus provoquent une vague d'appels répétés. Expliquer pourquoi un « tableau serveurs 100 % vert » coïncide avec des usagers furieux exige de séparer les activités **Exploiter (Operate)**, **Délivrer (Deliver)** et **Supporter (Support)**.
:::

## Tracer des frontières nettes : Exploiter vs Délivrer vs Supporter

Dès qu'un service franchit la Transition vers l'usage actif, trois activités opérationnelles distinctes protègent la valeur au quotidien. Chacune porte un objet différent et un jeu spécifique de mesures de performance :

| Activité en production | Objet sous responsabilité | Question clé | Constat en semaine de tempête |
|---|---|---|---|
| **Exploiter (Operate)** | Capacités techniques et infrastructure en fonctionnement | Les composants sont-ils disponibles, sécurisés, patchés et dans leurs seuils de capacité ? | Disponibilité plateforme 99,98 %, réserve de capacité cloud maintenue |
| **Délivrer (Deliver)** | Remise continue du résultat convenu aux consommateurs | Les résultats exacts arrivent-ils proprement et à temps aux habitants et équipes ? | **Échec** : deux files concurrentes ont envoyé des interventions doublons ; hausse des visites manquées |
| **Supporter (Support)** | Rétablir et guider les personnes lors d'incidents ou d'incompréhensions | Les habitants et agents touchés sont-ils informés, aidés et dépannés rapidement ? | **Échec** : des modèles SMS flous ont causé appels répétés et longues attentes |

Voyez pourquoi mélanger ces trois volets masque des dommages concrets : célébrer des indicateurs verts sur **Exploiter** (disponibilité) cache des flux défaillants de **Délivrer** (doublons terrain) et des messages défectueux de **Supporter** (avis confus). Chaque volet réclame aussi ses propres métriques pour que la direction voie les trois nettement en régime normal comme en crise :
- **Métriques d'Exploiter** : Disponibilité infrastructure, marge d'autoscale cloud, conformité des correctifs sécurité et latence d'envoi de la passerelle SMS externe.
- **Métriques de Délivrer** : Taux de réparation réussie en première visite, part d'ordres d'intervention sans doublon et respect des délais d'isolement de fuite.
- **Métriques de Supporter** : Délai jusqu'au premier message clair aux riverains, taux d'abandon téléphonique, volume de rappels de suivi et délai moyen de rétablissement du guidage utilisateur.

Lorsque ces trois groupes d'indicateurs s'affichent côte à côte sur un même tableau de pilotage, une courbe serveur verte ne peut plus masquer des tournées en double ni un centre d'appels débordé.

## Faire du Support un capteur du cycle de vie plutôt qu'un puits à défauts

Les équipes support entendent la première vérité honnête sur chaque produit et service. Si tendances d'incidents, appels répétés et bricolages d'équipes restent enfermés dans les KPI d'assistance, **Concevoir** et **Construire** livrent exactement les mêmes défauts à la version suivante. Réduire le support à une file passive contraint les agents à s'excuser plus vite pour le même SMS incompréhensible à chaque épisode orageux.

Les organisations matures câblent un **circuit structuré de remontée** depuis Supporter vers la **Gestion des problèmes** et les backlogs produit :
- Quantifiez les motifs récurrents (par exemple 420 rappels liés à une formulation SMS ambiguë et 68 interventions doublons issues de deux files d'entrée non fusionnées).
- Transférez les causes profondes vérifiées (double file et modèles flous) directement vers l'ingénierie et la conception de service avec preuves de tickets et codes postaux affectés.
- Associez toute solution de contournement (tel le dédoublonnage manuel) à un responsable de correction durable et un sprint cible afin qu'un palliatif temporaire ne devienne pas une charge permanente.
- Suivez la part de défauts récurrents réellement convertis en correctifs définitifs pour réduire les pannes subies par les usagers plutôt que d'accélérer seulement les excuses.

## Coordonner les déclencheurs de mode pointe sur les trois activités

Tempêtes, échéances fiscales et pics commerciaux saisonniers sollicitent simultanément **Exploiter**, **Délivrer** et **Supporter**. Au lieu d'improviser dans l'urgence, prévoyez des **déclencheurs de mode pointe** convenus d'avance qui basculent les trois activités ensemble :

```text
Déclencheur du mode tempête pour le service d’eau (taux d’alerte > 2x la référence) :
- Exploiter : vérifier la capacité de mise à l’échelle automatique et le débit de la passerelle SMS du fournisseur
- Fournir : imposer une seule file consolidée d’affectation des équipes avec dédoublonnage
- Soutenir : activer les modèles SMS de tempête en langage clair (prochaine étape et heure estimée) et la rotation d’appels renforcée
- Preuve : l’exactitude des réparations dès la première visite est maintenue ; les appels répétés de suivi diminuent de moitié
```

### Passer en revue le rétablissement post-tempête sur les trois activités actives

Une fois l'épisode orageux passé, le propriétaire du service d'eau mène une revue d'exploitation de 45 minutes vérifiant ensemble les trois piliers avant la prochaine alerte météo :
1. **Contrôle Exploiter** : Confirmez que l'autoscale a absorbé le triple de trafic sans bridage de passerelle SMS ni verrouillage base de données.
2. **Contrôle Délivrer** : Auditez les journaux de dispatch terrain pour prouver que la règle de dédoublonnage a supprimé les envois doubles et préservé l'achèvement en première visite.
3. **Contrôle Supporter et remontée** : Vérifiez la baisse des rappels après passage aux SMS clairs avec heure estimée, et confirmez que les deux fiches de cause racine figurent au backlog d'ingénierie avec échéances cibles.

### Empêcher les contournements opérationnels temporaires de devenir une charge permanente

Pendant la tempête, les superviseurs terrain tiennent souvent grâce à un tri manuel sur tableur toutes les deux heures pour éviter que deux équipes ne roulent vers la même canalisation rompue. Ce palliatif protège les habitants le mardi, mais devient une dette organisationnelle risquée s'il survit au retour du beau temps.

En exploitation saine, chaque contournement temporaire déclenche trois suites dans Supporter et Gestion des problèmes :
1. **Documenter proprement l'erreur connue** : Publiez la marche temporaire de dédoublonnage et la signature du symptôme dans la base de connaissances support afin que chaque vacation applique la même règle durant le développement du correctif.
2. **Chiffrer la charge humaine cachée** : Consignez les heures de supervision et les retards absorbés sur la semaine pour que les propriétaires produit arbitrent justement la fusion des files face aux demandes de nouvelles fonctions.
3. **Vérifier la fermeture définitive en production** : Une fois les deux files fusionnées en ingénierie, auditez la prochaine alerte de fortes pluies pour confirmer zéro doublon, vérifier l'envoi unique auprès des équipes et retirer officiellement le tableur manuel des fiches de poste.

### Différencier des options d'examen proches sur itil-3.4b

Les questions sur Exploiter, Délivrer et Supporter testent votre capacité à distinguer santé technique, remise du résultat et accompagnement humain :
- Attribuez santé d'infrastructure, capacité, correctifs et surveillance sécurité à **Exploiter**, remise exacte et ponctuelle du résultat au consommateur à **Délivrer**, et rétablissement/guidage des personnes touchées à **Supporter**.
- Rejetez les choix affirmant qu'un service fonctionne bien uniquement parce que la disponibilité **Exploiter** atteint 99,98 % alors que **Délivrer** échoue ou que les files **Supporter** saturent.
- Préférez les choix reliant incidents récurrents et contournements de **Supporter** vers **Gestion des problèmes** et backlogs **Concevoir/Construire** sous un Propriétaire de service unique.

:::predict Anticipez avant de vérifier : lors d'une panne hivernale, les ingénieurs rétablissent la base de données principale en 20 minutes, mais la satisfaction client chute car les habitants n'ont reçu aucune nouvelle pendant deux heures et ont saturé le centre d'appels. Quelles deux activités en production ont divergé ?
**Exploiter** a réussi vite (remise en état technique en 20 minutes), tandis que **Supporter** (et la communication consommateur) a échoué à guider les personnes touchées durant l'incident. Dans ITIL, restaurer les composants techniques et assister les personnes affectées sont deux obligations distinctes qui doivent avancer de pair.
:::

:::warning Antipatrons en exploitation de production
- **Présenter la disponibilité serveur comme le succès global du service** : les clients jugent les interventions accomplies et la clarté des avis, non des courbes CPU vertes.
- **Confondre agitation et délivrance** : envoyer deux équipes sur une même fuite gonfle le volume d'activité tout en dégradant le résultat réel.
- **Corriger la cause technique sans mettre à jour les messages support** : des consignes limpides préservent la confiance tant que les équipes sont encore en trajet.
- **Traiter Supporter comme une voie sans issue** : incidents récurrents et contournements doivent alimenter Gestion des problèmes et backlogs de Conception.
:::

:::exam-lens Points de contrôle exploitation en production de l'objectif itil-3.4 d'ITIL Foundation (Version 5)
- Séparez **Exploiter** (santé et capacité techniques), **Délivrer** (remise exacte et ponctuelle du résultat consommateur) et **Supporter** (rétablir et guider les personnes face aux incidents et demandes).
- Évaluez **Délivrer** par l'exactitude et la ponctualité du résultat consommateur, jamais par le volume interne d'activité ni par la seule disponibilité serveur.
- Acheminez les tendances récurrentes et contournements de **Supporter** vers la **Gestion des problèmes** et les backlogs **Concevoir/Construire** comme intrants permanents du cycle de vie.
:::
