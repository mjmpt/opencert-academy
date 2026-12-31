---
id: ctfl-l-3.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-3.1]
lang: fr
title: "Bases des tests statiques : produits d’activité, valeur et différence avec les tests dynamiques"
summary: "Reconnaître les produits d’activité adaptés aux revues manuelles et à l’analyse statique automatisée, expliquer la valeur économique et qualitative des tests statiques, et les distinguer des tests dynamiques pour l’examen ISTQB CTFL v4.0."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Static Testing
  - url: https://owasp.org/www-community/Source_Code_Analysis_Tools
    title: "Source Code Analysis Tools (OWASP)"
    checked: '2026-12-30'
    expect:
      - static analysis
      - source code
      - false positive
  - url: https://owasp.org/www-community/Vulnerability_Scanning_Tools
    title: "Vulnerability Scanning Tools (OWASP)"
    checked: '2026-12-30'
    expect:
      - dynamic
      - automated
      - vulnerabilities
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Un défaut de règle de facturation détecté avant la première ligne de code
Pendant le raffinement du sprint d’une plateforme de facturation régionale, une testeuse lit un brouillon de récit utilisateur sur l’arrondi de la taxe sur la valeur ajoutée. Un paragraphe indique que la taxe est arrondie à la moitié supérieure pour chaque ligne ; une note de bas de page demande un arrondi au pair sur le total de la facture. Aucun code applicatif n’a encore été écrit et aucun environnement de test n’est prêt. Détecter la contradiction pendant le raffinement du backlog demande quinze minutes de discussion, au lieu de plusieurs jours de débogage de différences d’un centime sur des milliers de factures en production.
:::

## Définition des tests statiques

Le test statique évalue un produit d’activité logiciel sans exécuter le logiciel testé. Au lieu de fournir des entrées et d’observer les sorties à l’exécution, l’équipe examine directement les artefacts par deux approches complémentaires : l’examen manuel, sous forme de revues, et l’évaluation assistée par outil, appelée analyse statique.

Les revues manuelles s’appuient sur le jugement humain pour évaluer la clarté, l’exactitude, l’exhaustivité, la cohérence, la lisibilité et la testabilité. L’analyse statique utilise des outils automatisés qui analysent des artefacts structurés comme le code source, les modèles d’infrastructure, les schémas d’API ou les modèles formels à l’aide de règles. Les correcteurs orthographiques et analyseurs de lisibilité font aussi partie de l’analyse statique : ils examinent automatiquement la structure d’un document sans exécuter de programme.

Le test statique soutient à la fois la **vérification**, qui contrôle la conformité du produit d’activité aux exigences et normes spécifiées, et la **validation**, qui vérifie que le produit répond aux besoins réels des parties prenantes. Les testeurs participent souvent aux ateliers de cartographie d’exemples, à la rédaction collaborative des récits et au raffinement du backlog avec les responsables produit, analystes métier et développeurs. Ils vérifient que les éléments du backlog satisfont la définition de prêt de l’équipe et comprennent des critères d’acceptation testables avant le codage.

Dans les pipelines de livraison modernes, l’analyse statique s’exécute automatiquement dans les flux d’intégration continue (CI) à chaque pull request. Les équipes configurent linters, vérificateurs de types, analyseurs de complexité et outils SAST de test statique de sécurité applicative pour signaler immédiatement les défauts, problèmes de maintenabilité et faiblesses de sécurité après une modification.

## Produits d’activité pouvant faire l’objet de tests statiques (FL-3.1.1)

Presque tout produit d’activité lisible peut faire l’objet de tests statiques, mais les revues manuelles et l’analyse automatisée imposent des prérequis différents sur son format. Une personne peut examiner pratiquement tout artefact qu’elle sait lire et interpréter. L’analyse statique exige une structure ou syntaxe formelle que les règles logicielles peuvent analyser de façon fiable.

| Produit d’activité | Revue manuelle adaptée ? | Analyse statique adaptée ? | Défauts typiques détectés |
|---|---|---|---|
| Spécifications d’exigences et récits utilisateur | Oui | Partiellement, pour lisibilité, orthographe et format | Ambiguïtés, contradictions, critères manquants, déclarations impossibles à tester |
| Code source et code de test unitaire | Oui | Oui, avec linters, SAST et vérificateurs de types | Variables non déclarées, code inaccessible, complexité élevée, points d’injection |
| Modèles d’architecture et de conception | Oui | Oui, s’ils utilisent une syntaxe formelle de modélisation | Modularisation médiocre, schémas de données inefficaces, contrats d’interface rompus |
| Plans de test, cas de test et chartes de test | Oui | Partiellement, pour modèles et grammaire | Couverture de la base de test manquante, résultats attendus flous, cas en double |
| Éléments de backlog et contrats | Oui | Partiellement, pour orthographe et structure | Lacunes de portée, obligations légales ou SLA contradictoires, hypothèses irréalistes |
| Exécutables compilés de tiers | Non, difficiles à interpréter | Généralement non, souvent interdit par licence | Ne convient pas aux tests statiques standard |
| Charges utiles chiffrées brutes ou binaires opaques | Non | Non | Ni lisibilité humaine ni analyse structurelle autorisée |

Quand une question d’examen demande si un document peut être testé statiquement, appliquez deux filtres. Premièrement, une partie prenante compétente peut-elle le lire et l’évaluer ? Si oui, une revue est possible. Deuxièmement, le document suit-il une syntaxe formelle qu’un analyseur peut inspecter légalement ? Si oui, l’analyse statique convient aussi. Les exécutables tiers opaques échouent aux deux critères : ils sont difficiles à lire pour une personne et les licences interdisent souvent leur rétro-ingénierie ou leur inspection par outil.

:::predict Une équipe hérite d’un SDK de paiement tiers non maintenu, fourni uniquement sous forme de bibliothèque binaire signée avec un contrat de licence interdisant la décompilation. Quelle technique de test statique devrait-elle appliquer au SDK lui-même ?
Aucune revue manuelle ni analyse statique ne convient au binaire tiers lui-même. Une personne ne peut pas interpréter de façon fiable du code machine compilé et les conditions juridiques interdisent la décompilation ou l’analyse du binaire. L’équipe peut toutefois tester statiquement son propre code enveloppe et ses contrats d’intégration, puis exécuter des tests dynamiques, comme des tests d’intégration et de contrat d’API, contre le SDK.
:::

## Valeur pratique des tests statiques (FL-3.1.2)

Les équipes hésitent parfois à planifier des revues formelles ou à maintenir des règles d’analyse statique parce qu’elles demandent des heures d’ingénierie visibles au départ. Pourtant, dans les projets réels, les tests statiques génèrent généralement des économies nettes en délais, nombre de défauts et effort de maintenance.

Cinq avantages expliquent pourquoi ils compensent leur investissement :
1. **Détecter tôt les défauts dans le SDLC** : les revues trouvent les exigences incorrectes, les conceptions fautives et les critères d’acceptation flous avant l’existence du code. Cela applique directement le principe fondamental de test précoce et empêche les défauts de se propager dans l’implémentation et les artefacts de test en aval.
2. **Détecter des défauts invisibles aux tests dynamiques** : exécuter un programme ne révèle pas les défauts des documents non exécutables, comme les contrats ou diagrammes d’architecture. Même dans du code exécutable, les tests dynamiques repèrent difficilement le code mort ou inaccessible, les écarts aux normes et les motifs architecturaux mal implémentés.
3. **Évaluer la qualité et renforcer la confiance** : les parties prenantes vérifient que les spécifications représentent les besoins réels des utilisateurs, plutôt que des suppositions. Des contrôles statiques réussis renforcent la confiance dans les exigences et le code avant de réserver des environnements système coûteux.
4. **Créer une compréhension commune et mieux communiquer** : faire participer développeurs, testeurs, analystes métier, opérations et sécurité aux revues crée un vocabulaire commun et expose tôt les hypothèses cachées.
5. **Réduire le coût total et les reprises** : corriger une ambiguïté pendant le raffinement prend quelques minutes, au lieu de réécrire des services intégrés, migrer des données corrompues et refaire des tests après les tests système. L’analyse statique automatisée repère aussi des défauts de codage précis plus vite et avec moins d’effort que l’écriture de suites complètes de tests dynamiques.

:::warning Les alertes statiques nécessitent encore un triage humain
Les outils d’analyse statique produisent souvent des **faux positifs** : ils signalent des motifs syntaxiques risqués alors que le contexte à l’exécution les rend sûrs. Bloquer automatiquement une livraison sur chaque alerte, sans triage, apprend aux développeurs à ignorer l’outil. Les équipes doivent ajuster les règles, établir une base pour les résultats historiques et réserver l’examen humain aux catégories graves.
:::

## Tests statiques et tests dynamiques (FL-3.1.3)

Les tests statiques et dynamiques ont un objectif commun : détecter les défauts et améliorer la qualité logicielle. Ils sont **complémentaires** et ne sont pas interchangeables. Une stratégie de qualité mature combine les deux, car chacun révèle des catégories de problèmes différentes.

| Dimension | Test statique | Test dynamique |
|---|---|---|
| **Exécution nécessaire ?** | Non, le produit d’activité n’est pas exécuté | Oui, le logiciel doit être compilé, déployé ou exécuté |
| **Comment les défauts apparaissent** | Détecte directement les défauts dans l’artefact | Provoque des défaillances ; le débogage localise ensuite le défaut sous-jacent |
| **Étendue des artefacts** | Produits d’activité exécutables et non exécutables | Logiciel exécutable uniquement |
| **Parcours difficiles à atteindre** | Examine facilement les gestionnaires d’erreurs rares et le code mort | Exige des entrées de test et des états d’environnement particuliers |
| **Caractéristiques de qualité mesurées** | Lisibilité, maintenabilité, complexité, conformité aux normes | Performance, mémoire, concurrence réelle et utilisabilité |
| **Éléments d’entrée nécessaires** | Produit d’activité, normes, listes de contrôle et règles d’analyse | Build exécutable, environnement, données et cas de test |

Savoir ce que les tests statiques trouvent **directement** et ce que les tests dynamiques révèlent **indirectement** évite une confusion courante. Une personne lit `if (discount > 100)` et repère une erreur logique : elle a identifié le défaut lui-même. Un test de bout en bout applique un coupon et reçoit un total de facture négatif : le test observe une **défaillance**. Un ingénieur doit ensuite déboguer le système pour remonter au défaut responsable.

### Défauts souvent plus faciles ou moins coûteux à trouver statiquement

Le syllabus CTFL v4.0 distingue des catégories de défauts où les tests statiques surpassent les tests dynamiques en rapidité, fiabilité ou couverture :
- **Défauts d’exigences** : contradictions, ambiguïtés, omissions, doublons, inexactitudes et incohérences entre récits et spécifications.
- **Défauts de conception** : modularisation médiocre, couplage étroit, dépendances circulaires ou structures de base inefficaces visibles dans les diagrammes et schémas.
- **Défauts précis de codage** : variables indéfinies ou non déclarées, code inaccessible, logique dupliquée et complexité cyclomatique excessive.
- **Écarts aux normes** : violations des conventions de nommage, de mise en forme, des modèles de documentation ou de motifs d’API obligatoires.
- **Spécifications d’interface incorrectes** : nombre de paramètres différent, types incompatibles ou ordre inversé des arguments entre appelant et appelé.
- **Certaines vulnérabilités de sécurité** : motifs comme dépassements de tampon, secrets codés en dur, concaténation de chaînes SQL ou désérialisation non sûre.
- **Lacunes de couverture de la base de test** : cas de test manquants pour un critère d’acceptation, une clause réglementaire ou une valeur limite repérée pendant la revue des produits de test.

Les tests dynamiques restent indispensables pour valider le comportement sous charge réaliste, confirmer le verrouillage de base en cas de trafic concurrent, mesurer la latence, vérifier le rendu navigateur et exercer des intégrations externes lorsque le code source n’est pas disponible.

### Associer les deux dans un même processus

Considérez une pull request qui ajoute une boucle de nouvelle tentative pour une API fiscale externe. L’analyse statique automatisée signale immédiatement un délai d’attente de repli codé en dur, un bloc `catch` inaccessible et une variable d’exception non journalisée. Une personne en revue remarque une lacune de spécification : la logique ignore les en-têtes HTTP `429 Retry-After`. Une fois les problèmes corrigés, des tests dynamiques d’intégration lancent une API simulée qui renvoie `429`, `503` et des réponses lentes afin de vérifier que les délais réels de reprise respectent les limites du SLA. Aucune des deux méthodes ne détecte seule efficacement les quatre défauts.

:::exam-lens Reconnaître la formulation statique ou dynamique à l’examen CTFL v4.0
Les questions **FL-3.1.1** à **FL-3.1.3** décrivent généralement un défaut ou une activité et vous demandent de la classer :
- Les termes *code inaccessible*, *violation de norme*, *exigence ambiguë*, *trouvée directement*, *document non exécutable* et *maintenabilité* indiquent un **test statique**.
- *Défaillance à l’exécution*, *temps de réponse*, *charge*, *cas de test exécuté* et *débogage nécessaire pour localiser le défaut* indiquent un **test dynamique**.
- Le **test statique détecte directement les défauts**, tandis que le **test dynamique provoque des défaillances** qu’il faut analyser pour trouver les défauts sous-jacents.
- Les revues exigent seulement qu’une personne puisse interpréter le produit. L’analyse statique exige une syntaxe formelle et une autorisation légale d’inspection.
:::

## Liste pratique pour adopter les tests statiques

Une équipe peut démarrer progressivement sans bloquer la livraison :
- Activer dans CI le formatage, les linters et les règles SAST automatisés afin d’exécuter en continu les contrôles de syntaxe et de sécurité de base avant de solliciter une revue humaine.
- Ajouter une vérification de cinq minutes des exigences pendant le raffinement du backlog pour repérer les contradictions, les cas négatifs oubliés et les formulations impossibles à tester.
- Garder les différences de pull request assez petites pour que les réviseurs puissent examiner soigneusement la logique et les contrats d’interface au lieu de parcourir rapidement des centaines de lignes.
- Associer les résultats statiques à des tests dynamiques ciblés chaque fois que le temps d’exécution, la concurrence, les services externes ou les parcours utilisateur déterminent la correction.
