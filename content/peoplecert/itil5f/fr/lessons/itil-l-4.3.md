---
id: itil-l-4.3
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-4.3]
lang: fr
title: "La gouvernance et ses activités habilitantes"
summary: "Expliquer la gouvernance, son objectif et les activités qui la rendent possible."
origin: ai-draft
sources:
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["Alignment between governance, practices and continual improvement", "Holistic thinking across people, technology and partners"]
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["ITIL Value System", "value chain activities"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Audit de conformité chez un fournisseur régional d'énergie
Un audit interne chez un fournisseur d'énergie révèle deux années de décisions régionales non coordonnées : les directeurs régionaux ont signé des contrats fournisseurs indépendants, accordé des dérogations ponctuelles à la conservation des données clients et autorisé des changements risqués de facturation le week-end sans visibilité centrale. Chaque équipe régionale a agi avec de bonnes intentions, mais le conseil ne peut pas prouver aux régulateurs qui a accepté le risque global de l'entreprise. Rétablir la **gouvernance** exige une direction claire, des seuils décisionnels explicites et une assurance active sans traîner chaque ticket opérationnel courant devant un comité exécutif.
:::

## Évaluer, diriger et surveiller : ce que la gouvernance détient (et ce qu'elle ne détient pas)

La **gouvernance** est le système par lequel une organisation est **dirigée et contrôlée**. Au sein du système de valeur ITIL, la gouvernance s'exerce via trois devoirs essentiels :
- **Évaluer** : examiner les besoins des parties prenantes, les obligations réglementaires, la stratégie ainsi que les preuves actuelles de performance et de risque.
- **Diriger** : attribuer les responsabilités, fixer les politiques, définir l'appétit pour le risque et établir des **droits de décision et seuils** clairs.
- **Surveiller** : suivre la conformité, les résultats de performance et les tendances de dérogation pour vérifier que les politiques fonctionnent réellement en pratique.

Fait crucial, **la gouvernance n'est pas l'exécution opérationnelle quotidienne**. Lorsqu'un conseil de gouvernance tente de microgérer des tickets courants ou d'approuver des changements standard mineurs, les files s'encombrent et les équipes dissimulent le travail hors des canaux officiels. Inversement, lorsque la gouvernance s'efface, les équipes locales accumulent des risques d'entreprise invisibles.

Voyez pourquoi les deux extrêmes ont échoué chez le fournisseur régional d'énergie :
- Au cours des deux dernières années, l'absence de seuils clairs au titre de **Diriger** a laissé les responsables régionaux signer des accords fournisseurs non évalués et lever localement des règles de conservation de données clients, créant une responsabilité réglementaire que le conseil ne pouvait même pas inventorier.
- À l'inverse, réagir en portant chaque achat courant de 500 dollars ou chaque correctif pare-feu standard à l'ordre du jour du conseil exécutif central crée un goulet d'approbation de plusieurs semaines qui pousse les équipes à fractionner les factures ou à travailler officieusement hors système.

Un exercice efficace d'**évaluer, diriger et surveiller** maintient nets l'orientation stratégique et les bornes de risque au sommet tout en déléguant une exécution opérationnelle rapide à l'intérieur de garde-fous convenus d'avance.

## Transformer les politiques en réalité opérationnelle par les activités habilitantes et les seuils

Les politiques ne gouvernent les comportements quotidiens que si elles s'appuient sur des **activités habilitantes** concrètes et des **seuils numériques ou de risque explicites** que chaque équipe peut citer sans appeler un comité :

| Activité habilitante de gouvernance | Question pratique traitée | Contrôle concret chez le fournisseur d'énergie | Signal d'échec en cas d'absence |
|---|---|---|---|
| **Droits de décision et structures** | Qui peut décider aux niveaux régional, central et du conseil ? | Autorité régionale pour changements standard ; validation centrale pour schéma de facturation ; conseil pour exposition réglementaire | Approbations intraçables et contrats contradictoires |
| **Politiques et seuils de risque** | Où s'arrête l'autonomie locale et où commence l'escalade ? | Plafonds de dépense, durées de conservation, budgets d'erreur et seuils de changement de week-end | Soit goulots universels, soit risque local invisible |
| **Planification et priorisation** | Quelles demandes reçoivent financements et effectifs limités ? | Classement du portefeuille lié au risque réglementaire et client | Projets locaux favoris privant la conformité obligatoire de ressources |
| **Surveillance et assurance** | Les limites sont-elles respectées et produisent-elles les effets prévus ? | Revue mensuelle conjointe des résultats, registres de dérogations et preuves d'audit | Échecs imprévus lors d'audits réglementaires |
| **Apprentissage des politiques et seuils** | Nos garde-fous sont-ils devenus déconnectés du terrain ? | Revues programmées des seuils déclenchées par des motifs répétés de dérogation | Garde-fous obsolètes contournés en silence par les équipes |

## Équilibrer liberté et contrôle grâce à l'escalade fondée sur le risque

Une bonne gouvernance donne aux équipes une **autonomie rapide sous le seuil** et une **escalade rapide et documentée au-dessus du seuil** :
- **Sous le seuil** : le travail courant conforme à la politique avance aussitôt sans attendre de comités supérieurs.
- **Au-dessus du seuil** : les cas limites remontent vers un propriétaire de dérogation nommé avec justification écrite et date d'expiration.
- **Dérogations répétées** : lorsqu'une même politique engendre de fréquentes dérogations légitimes, la gouvernance traite ce motif comme un retour pour **revoir et ajuster le seuil lui-même**, au lieu d'imposer des contournements permanents.

```text
Réorganisation de la gouvernance chez un fournisseur d’énergie :
- Niveaux de décision : régional (opérations standard) | central (facturation/fournisseur > 50 k$) | conseil (réglementation/données)
- Règle d’exception : responsable nommé, risque documenté et revue obligatoire de l’expiration sous 90 jours
- Entretien des seuils : audit semestriel pour retirer les limites obsolètes et ajouter les nouvelles règles réglementaires
```

### Vérifier par audit si le cadre de gouvernance rétabli fonctionne en pratique

Publier une grille décisionnelle à trois niveaux ne prouve pas que la gouvernance est saine. Quatre-vingt-dix jours après l'entrée en vigueur de la réinitialisation chez le fournisseur d'énergie, le responsable de l'assurance interne contrôle quatre preuves opérationnelles :
1. **Test de clarté des seuils** : interrogez cinq responsables régionaux et vérifiez que chacun cite sans deviner le plafond fournisseur de 50 000 dollars, la limite de validation de facturation le week-end et le circuit d'escalade sur la conservation des données.
2. **Hygiène du registre des dérogations** : examinez les dérogations actives pour confirmer que chaque entrée porte un propriétaire de risque nommé, un contrôle compensatoire documenté et une date ferme d'expiration à 90 jours, en clôturant ou renouvelant formellement les dérogations échues plutôt que de les reconduire en silence.
3. **Vitesse sous le seuil** : mesurez le délai des changements régionaux standard courants pour vérifier que la supervision centrale n'a pas ralenti les opérations quotidiennes à faible risque.
4. **Boucle de retour vers la politique** : vérifiez si une politique a généré cinq dérogations légitimes ou plus sur un trimestre ; dans ce cas, déclenchez une révision du seuil plutôt que de sanctionner les équipes travaillant sous des règles inadaptées.

### Concevoir des paliers décisionnels pratiques pour fournisseurs, facturation et données

Voyez comment le modèle à trois paliers supprime les blocages tout en préservant la responsabilité d'entreprise au quotidien :
- **Palier régional (autonomie locale rapide)** : approuve les mises à jour tarifaires courantes, les notifications clients standard et les renouvellements fournisseurs sous 50 000 dollars dans le cadre contractuel convenu, gardant le service quotidien réactif sans file centrale.
- **Palier central (maîtrise du risque interrégional)** : examine les évolutions de schéma de facturation, les contrats fournisseurs multirégionaux au-dessus de 50 000 dollars et les fenêtres de maintenance de week-end comportant un risque de coupure client, garantissant une appréciation cohérente du risque entre régions.
- **Palier conseil exécutif (risque légal et d'entreprise)** : fixe les normes de conservation des données, arbitre les compromis de conformité réglementaire et examine les tendances semestrielles d'audit plutôt que des tickets courants.

Associer des seuils explicites à une expiration des dérogations à 90 jours ramène les risques à la lumière avant que des raccourcis provisoires ne deviennent des habitudes permanentes sans propriétaire. De plus, suivre quelles politiques produisent des dérogations répétées indique à l'équipe centrale d'assurance où les consignes deviennent irréalistes sous forte charge, permettant d'actualiser délibérément les seuils plutôt que d'éroder la confiance par des contournements silencieux.

### Différencier des options d'examen proches sur itil-4.3

Les questions d'examen sur la gouvernance testent la frontière entre **direction et supervision** et **exécution quotidienne**, ainsi que l'ajustement des seuils dans le temps :
- Attribuez la définition de l'appétit pour le risque, des droits de décision, des politiques et de l'assurance conformité à la **gouvernance** (**évaluer, diriger, surveiller**), et attribuez la livraison du travail courant dans ces limites aux équipes opérationnelles.
- Rejetez les réponses proposant soit une validation par le conseil central pour tout petit changement opérationnel, soit une autonomie locale illimitée sans seuils d'escalade.
- Préférez les réponses qui associent **paliers d'escalade clairs fondés sur le risque**, **dérogations documentées limitées dans le temps avec propriétaires nommés** et **revues périodiques des politiques et seuils** nourries par les tendances de dérogations.

:::predict Anticipez avant de vérifier : après qu'un audit a révélé des contrats régionaux non autorisés, un dirigeant propose d'exiger que le conseil central approuve personnellement chaque achat informatique et chaque demande de changement au-dessus de 500 dollars. Pourquoi cela va-t-il à l'encontre des principes de gouvernance ITIL ?
**Cela confond la supervision de gouvernance avec l'exécution opérationnelle.** Faire passer des décisions courantes à faible risque par un conseil central crée de lourdes files d'attente, ralentit la livraison de valeur et pousse les équipes à contourner les contrôles. Une gouvernance efficace utilise des **seuils fondés sur le risque** offrant une liberté locale dans des bornes nettes tout en réservant la revue centrale aux risques matériels.
:::

:::warning Modes d'échec de la gouvernance
- **Confondre supervision et exécution** : les conseils dirigent, fixent des limites et surveillent ; les équipes opérationnelles livrent dans ces limites.
- **Écrire des politiques sans seuils** : des consignes vagues (« soyez prudents avec les données ») laissent chacun ignorer quand escalader.
- **Laisser des seuils inchangés pendant des années** : des limites périmées étouffent l'exploitation normale ou laissent passer de nouveaux risques réglementaires.
- **Ignorer les dérogations répétées** : des dérogations fréquentes signalent une politique obsolète à actualiser, pas de simples rappels à l'ordre plus sévères.
:::

:::exam-lens Points de décision de l'objectif itil-4.3 d'ITIL Foundation (Version 5)
- Séparez la **gouvernance** (évaluer, diriger, surveiller, fixer droits de décision et limites) de l'**exécution opérationnelle**.
- Recherchez l'**escalade fondée sur le risque**, les **seuils explicites** et les **propriétaires de dérogation nommés** plutôt qu'une approbation centrale universelle ou une liberté locale totale.
- Reconnaissez que la gouvernance doit **surveiller et réviser ses propres seuils** à partir des tendances de dérogations et des preuves d'audit.
:::
