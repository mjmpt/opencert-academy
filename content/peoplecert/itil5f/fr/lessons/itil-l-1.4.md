---
id: itil-l-1.4
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.4]
lang: fr
title: "Valeur et cocréation de valeur"
summary: "Expliquez la valeur, ses composantes et la manière dont fournisseur et consommateur cocréent de la valeur."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Discover how value is co-created", "Value co-creation"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["A shared understanding of how value is defined and delivered", "Measurable performance and informed decision-making"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revue mensuelle de reporting
Une équipe d'analytique a livré un tableau de bord financier conforme à chaque ligne de la spécification d'origine. Trois mois plus tard, les chefs de département continuent d'exporter les chiffres bruts vers des tableurs privés, ajustent les totaux à la main et envoient par e-mail des montants divergents au directeur financier des heures après l'échéance. La réalisation a passé chaque test technique, mais l'organisation n'en retire presque aucune valeur. Votre rôle consiste à diagnostiquer pourquoi le respect du cahier des charges n'a pas produit de valeur et comment fournisseur et consommateur cocréent ou détruisent la valeur en usage réel.
:::

## La valeur pèse le bénéfice perçu face au coût et au risque

Dans ITIL Foundation (Version 5), la **valeur** désigne le bénéfice, l'utilité et l'importance perçus d'une chose, évalués en continu face au **coût**, au **risque**, à l'**expérience** et à la **durabilité**. La valeur n'est jamais prouvée par un extrant technique isolé ni par le prix d'une licence :

| Composante de la valeur | Contribution du fournisseur | Contribution du consommateur | Ce qui détruit la valeur |
|---|---|---|---|
| **Bénéfice (Résultat)** | Capacités fiables, calculs exacts et guidage clair | Appliquer directement le tableau de bord aux décisions ponctuelles de direction | Logiciel exact qui laisse pourtant le dossier de direction en retard et contesté |
| **Coût** | Construction, licences, hébergement et capacité continue de support | Temps d'apprentissage, saisie des entrées et maintien des pratiques | Licences bon marché annulées par 25 heures/mois de rapprochement manuel caché sur tableur |
| **Risque** | Maîtrise des défauts, sécurité, disponibilité des données et avis de changement | Soumission ponctuelle des données sources, contrôles convenus et signalement honnête des défauts | Entrées tardives ou non vérifiées générant des totaux contradictoires au comité |

## La valeur est cocréée durant l'usage actif, non livrée à sens unique

On parlait autrefois de l'informatique qui « livre de la valeur » comme si un fournisseur remettait un colis fermé par-dessus un comptoir. La gestion moderne des services reconnaît la **cocréation de valeur** : la valeur n'émerge que lorsque le **fournisseur** et le **consommateur** assument tous deux leur rôle lors de l'usage réel du service.

- Le **fournisseur** apporte des capacités de plateforme fiables, des règles de calcul transparentes, des définitions de données documentées et un support réactif en semaine de clôture.
- Le **consommateur** apporte des données d'entrée propres et ponctuelles, suit les procédures opérationnelles convenues, participe aux vérifications brèves de préparation et signale les écarts au lieu de les contourner en silence.

Si l'équipe d'analytique publie un tableau de bord irréprochable tandis que les responsables régionaux transmettent des écritures tardives et refusent d'harmoniser les définitions, la valeur s'effondre. De même, si les responsables remettent des données exactes à temps mais que des formules opaques imposent une double vérification manuelle, la valeur s'effondre aussi. Les deux parties participent au résultat.

Voyez comment la cocréation transforme les revues d'incidents et d'amélioration. Au lieu de demander uniquement « l'IT a-t-elle respecté la spécification ? », la revue mensuelle conjointe pose trois questions opérationnelles :
1. **Les capacités et consignes du fournisseur correspondaient-elles au flux réel de clôture ?** Vérifiez si les règles d'arrondi à l'export et la traçabilité des formules apparaissent directement dans le tableau de bord plutôt qu'enfouies dans des notes techniques.
2. **Les entrées du consommateur sont-elles arrivées complètes et à l'heure ?** Contrôlez si les chefs de service ont respecté la coupure T-2 et utilisé les codes analytiques partagés au lieu d'envoyer des corrections manuelles tardives.
3. **Où la confiance s'est-elle rompue entre les deux camps ?** Chaque tableur privé exporté depuis le tableau de bord marque l'endroit exact où la clarté du fournisseur ou la discipline du consommateur a cédé.

## La valeur s'érode dans le temps et ne se prouve pas par les connexions

La valeur est dynamique, jamais figée. Une offre très créatrice de valeur au lancement peut perdre discrètement sa pertinence en un an lorsque règles métier, exigences de conformité ou pratiques évoluent. Deux erreurs de mesure faussent fréquemment les revues de valeur :

1. **Prendre le dossier d'affaires du lancement pour un acquis permanent** : les besoins évoluent, la réglementation change et la fiabilité dérive. La valeur doit être réévaluée régulièrement face aux résultats, coûts et risques actuels plutôt que supposée d'après une présentation vieille de deux ans.
2. **Assimiler un fort volume de connexions à une forte valeur** : les outils internes obligatoires génèrent un trafic élevé même quand les équipes s'en méfient. Une hausse des connexions doublée de tableurs privés parallèles révèle un **usage captif**, non une création saine de valeur.
3. **Ignorer le travail manuel caché du consommateur dans le calcul des coûts** : licences logicielles et factures cloud figurent nettement sur les lignes IT, alors que 25 heures mensuelles de ressaisie et réconciliation par des contrôleurs financiers restent noyées dans la masse salariale des services. Une gouvernance fidèle additionne effort fournisseur et effort consommateur pour juger du bénéfice net.

```text
Diagnostic de valeur du reporting (enregistrement partagé fournisseur et consommateur) :
- Résultat visé : un dossier mensuel fiable remis au comité dans les délais
- Actions du fournisseur : publier la traçabilité des formules, corriger l’arrondi à l’export et renforcer le support la semaine de clôture
- Actions du consommateur : imposer la date limite de saisie T-2 et retirer les feuilles d’ajustement privées
- Preuve de valeur : aucun total contradictoire et aucun dossier parallèle pendant 2 cycles
```

### Combler l'écart de valeur lors de la revue mensuelle de reporting

Pour passer de la simple conformité aux spécifications à une valeur vérifiée, le propriétaire du service d'analytique et le directeur financier conduisent un réajustement conjoint sur deux cycles consigné dans le diagnostic ci-dessus :

- **Semaine 1 (Transparence et correction d'arrondi)** : Le fournisseur publie la traçabilité cliquable des formules à côté de chaque indicateur du comité et corrige l'écart d'arrondi d'export CSV qui provoquait des retouches manuelles. Chaque KPI affiche désormais sa table source du grand livre, l'horodatage d'actualisation et la règle d'arrondi en infobulle afin que les responsables cessent de douter d'un sous-total.
- **Semaine 2 (Discipline des entrées)** : La finance impose la coupure T-2 aux responsables régionaux et signale visiblement les écritures tardives pour qu'une donnée source manquante ne soit plus prise pour un bogue de l'outil. Un analyste financier nommé vérifie les tables de correspondance des centres de coûts avant l'ouverture de la clôture afin d'obtenir des codes normalisés plutôt que du texte libre.
- **Points de contrôle Mois 1 et Mois 2** : Les deux parties comparent les totaux du dossier final aux chiffres officiels du grand livre et confirment le retrait des tableurs parallèles d'ajustement. Le fournisseur suit aussi ses délais de réponse pendant la clôture tandis que la finance mesure les heures de réconciliation économisées. Ce n'est qu'après deux clôtures propres consécutives sans retraitement manuel que le propriétaire annonce le rétablissement de la valeur.

### Différencier des options d'examen proches sur itil-1.4

Les questions sur la valeur et sa cocréation opposent souvent la livraison IT unilatérale traditionnelle à la responsabilité partagée moderne. Utilisez ces repères pour écarter les distracteurs :
- Rejetez les choix affirmant que le rôle du fournisseur s'achève dès que le logiciel répond à la spécification fonctionnelle initiale ; la valeur se juge aux résultats du consommateur en usage actif.
- Rejetez les choix utilisant connexions, pages vues ou économies brutes de licence comme preuve autonome de valeur sans peser retravail manuel, risque et expérience.
- Préférez les choix qui associent **actions explicites du fournisseur** et **responsabilités explicites du consommateur** sous une cible commune de résultat.

:::predict Anticipez avant de vérifier : un nouvel outil de notes de frais affiche 98 % d'adoption de connexion et réduit la dépense de licence de 15 %, mais les comptables passent désormais 40 heures supplémentaires par mois à corriger des justificatifs mal classés parce que les employés jugent les écrans confus. La valeur totale a-t-elle clairement augmenté ?
**Non.** La baisse du coût de licence et l'adoption contrainte ne sont que des indicateurs partiels. En pesant le coût caché du retravail manuel consommateur, les retards de validation et la mauvaise expérience face à l'économie de licence, la valeur nette a probablement reculé tant que guidage et usage ne progressent pas ensemble.
:::

:::warning Antipatrons courants d'évaluation de la valeur
- **Confondre respect de la spécification et valeur** : livrer chaque fonctionnalité demandée dans les temps crée une valeur nulle si les consommateurs ne peuvent pas se fier au résultat.
- **Imputer 100 % de la responsabilité au fournisseur** : négliger la qualité des données d'entrée, les délais et les pratiques du consommateur brise la cocréation.
- **Dissimuler les coûts humains du consommateur** : les corrections manuelles sur tableur constituent de vrais coûts organisationnels même absentes des factures IT.
- **Célébrer des métriques d'usage obligatoire** : associez toujours les volumes d'usage à la ponctualité des résultats, aux taux d'erreur et à la suppression des contournements.
:::

:::exam-lens Points de contrôle de l'objectif itil-1.4 d'ITIL Foundation (Version 5)
- Évaluez la **valeur** en mettant en balance **bénéfice/résultat** perçu, **coût**, **risque** et **expérience** côté fournisseur comme côté consommateur.
- Identifiez explicitement la **cocréation de valeur** : recherchez les contributions actives exigées à la fois du fournisseur et du consommateur durant l'usage réel.
- Rejetez les réponses traitant la livraison technique initiale ou le volume brut de connexions comme preuve suffisante de valeur durable.
:::
