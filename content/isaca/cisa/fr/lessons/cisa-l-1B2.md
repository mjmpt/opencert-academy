---
id: cisa-l-1B2
exam: cisa
lang: fr
title: Concevoir des tests et échantillons qui étayent la conclusion
summary: Un prêteur en ligne a traité 18 000 changements d’accès client en un trimestre. L’auditeur doit examiner les approbations
  et dérogations privilégiées, sans inspecter chaque dossier manuellement.
---
:::brief Scénario opérationnel
Un prêteur en ligne a traité 18 000 changements d’accès client en un trimestre. L’auditeur doit examiner les approbations et dérogations privilégiées, sans inspecter chaque dossier manuellement.
:::

## Définir la population avant l’échantillon

L’échantillonnage consiste à examiner une partie de la population pour tirer une conclusion sur l’ensemble. Il ne corrige pas une population médiocre. Avant de choisir les dossiers, l’auditeur détermine ce qui constitue un élément, d’où viennent les dossiers et si la population couvre toute la période et le périmètre système. Si elle exclut les comptes de service ou changements manuels, un échantillon de l’export ne permet pas de conclure sur ces événements omis.

L’export du prêteur contient 18 000 changements. L’auditeur vérifie qu’il inclut les créations, modifications, retraits, actions d’urgence et changements effectués par le support fournisseur. Il rapproche les totaux d’une autre source, par exemple un rapport d’événements système ou le registre du centre de service. Il enquête sur les écarts avant de choisir les éléments. Une population complète doit aussi comporter des identifiants stables, horodatages, acteurs et détails suffisants pour appliquer les critères.

Définissez l’objectif du test avant de choisir des dossiers. L’auditeur peut vérifier l’approbation préalable des changements, la journalisation et revue indépendante des dérogations privilégiées, ou le retrait rapide des accès après un départ. Chaque objectif porte sur un attribut différent et peut exiger une population distincte. Mélanger des transactions dissemblables dans un échantillon peut masquer les exceptions et produire un résultat ambigu.

:::brief Un export qui omet la voie risquée
L’administrateur d’accès exporte les changements ordinaires depuis le système d’identité. Les changements d’administrateur d’urgence se trouvent dans un journal distinct. Si l’auditeur tire un échantillon aléatoire du seul export, aucune dérogation ne peut y apparaître. Il faut d’abord regrouper les populations ou les tester séparément, puis documenter leur périmètre et leur rapprochement.
:::

## Déterminer si l’échantillonnage répond à la question

L’échantillonnage est utile pour une grande population lorsque l’auditeur peut sélectionner les éléments selon une méthode définie. Il n’est pas toujours nécessaire. Pour un petit nombre de transactions à fort impact, l’examen complet peut être pratique. L’auditeur peut aussi cibler des dossiers inhabituels pour enquêter sur un problème connu. Une sélection ciblée peut révéler des problèmes, mais ne permet pas à elle seule d’estimer statistiquement l’ensemble.

L’unité d’échantillonnage doit correspondre au test. Pour l’approbation d’accès, ce peut être un changement d’accès. Pour le retrait d’un utilisateur, ce peut être un événement de départ. Pour un traitement par lots, l’unité peut être une exécution planifiée ou une configuration. Si elle n’est pas claire, l’auditeur peut compter la mauvaise chose ou ne tester qu’une partie du contrôle.

Tenez compte des preuves et de la fréquence du contrôle. Un rapprochement quotidien peut produire 90 exécutions par trimestre. Une revue d’accès peut avoir lieu deux fois par an. Une population d’événements n’est pas nécessairement une population d’opérations de contrôle. Si la conclusion porte sur la tenue de la revue, échantillonner les cycles de revue peut être plus pertinent que les comptes recensés dans une seule revue.

## Choisir une méthode adaptée au risque

L’échantillonnage statistique utilise une sélection probabiliste et une évaluation statistique. S’il est correctement conçu et appliqué, il peut appuyer des estimations sur la population avec un niveau de risque d’échantillonnage précisé. L’échantillonnage non statistique repose sur le jugement professionnel plutôt que sur la théorie des probabilités. Il convient à des tests ciblés, mais ses résultats ne doivent pas être présentés comme une projection statistique.

L’échantillonnage par attributs vérifie la présence d’une caractéristique, comme une approbation documentée. L’échantillonnage en unités monétaires sélectionne des valeurs et sert souvent à examiner la surévaluation d’un montant enregistré. L’échantillonnage de découverte peut aider à rechercher une exception rare. Ces méthodes ont des objectifs distincts. Choisissez selon l’affirmation et le risque, pas parce qu’un tableur propose une option par défaut.

Le risque influe sur la conception de l’échantillon. Des conséquences graves, des écarts attendus, un historique faible ou une tolérance basse peuvent exiger des preuves plus convaincantes. La taille dépend aussi de la population, du niveau de confiance souhaité et des écarts attendus avec une méthode statistique. Il n’existe pas de taille universelle. Copier un nombre fixe d’un audit antérieur peut être inapproprié après un changement de processus ou d’objectif.

| Choix de planification | Question à résoudre | Exemple pour les changements d’accès |
| --- | --- | --- |
| Population | Quel ensemble complet soutient l’objectif ? | Changements d’employés et dérogations privilégiées consignées séparément |
| Unité | Quel élément unique sera sélectionné et évalué ? | Événement avec acteur, heure, cible et approbation |
| Méthode | Faut-il projeter, tester de façon ciblée ou détecter un événement rare ? | Échantillon probabiliste pour estimer un taux, dossiers ciblés pour un contournement connu |
| Attribut | Que faut-il pour qu’un élément réussisse ? | Approbation valide avant mise en œuvre par une personne autorisée |
| Tolérance | Quel nombre ou taux d’écarts la conclusion peut-elle accepter ? | À définir selon l’objectif et le risque, pas après les résultats |

## Sélectionner les éléments sans biais

En échantillonnage probabiliste, chaque élément doit avoir une chance connue d’être sélectionné selon la méthode choisie. Un générateur de nombres aléatoires peut convenir si la population est stable et les éléments munis d’identifiants uniques. Une sélection systématique est possible si le point de départ est randomisé et si l’ordre ne crée pas de motif caché. Une sélection au jugé n’est pas aléatoire. Choisir les dossiers faciles à obtenir peut favoriser les cas propres et bien documentés.

La stratification sépare les éléments ayant des caractéristiques de risque différentes. L’auditeur peut analyser séparément les changements privilégiés et courants, ou diviser les transactions par service, site ou mois. Cela améliore le ciblage, mais les strates et conclusions doivent être documentées. Si les cas risqués sont suréchantillonnés, ne combinez pas les taux de réussite comme si tous les éléments avaient la même probabilité.

La sélection ciblée convient à des tests fondés sur le jugement. L’auditeur peut choisir des changements d’urgence, autour d’une livraison, des dossiers incomplets ou des actions de comptes inhabituels. Elle sert à enquêter sur des indicateurs de risque, pas à estimer le taux d’erreur général. Précisez cette distinction dans le rapport.

## Définir le critère de réussite avant l’examen

Définissez avant le test les critères de réussite. Pour une approbation, précisez l’approbateur autorisé, les preuves acceptables et si l’approbation doit précéder la mise en œuvre. Un ticket créé après le changement peut le documenter, mais ne satisfait pas une exigence d’approbation préalable. Le nom d’un superviseur dans un commentaire ne prouve pas qu’il a approuvé l’action concernée.

Définissez le traitement des preuves indisponibles. L’absence d’approbation peut être un écart, une lacune de conservation ou un problème de population. Ne classez pas le cas comme réussi uniquement parce que le responsable affirme que l’approbation a eu lieu. Cherchez une corroboration et appliquez les critères documentés de façon cohérente. Si une autre source valide existe, justifiez sa fiabilité.

## Évaluer les exceptions et élargir les tests avec soin

Décrivez précisément une exception. Identifiez l’élément choisi, l’attribut non satisfait, la preuve examinée et le critère applicable. Déterminez ensuite si elle est isolée ou liée à une cause commune. Une approbation tardive, un compte partagé et un dossier manquant peuvent révéler des faiblesses différentes. Évitez de réunir des exceptions distinctes sous une formule vague comme « processus non suivi ».

Si l’échantillon révèle plus d’écarts que prévu, faites une pause et réévaluez la situation. Il peut falloir augmenter les tests, examiner un sous-ensemble ciblé, étudier une lacune de conception ou réviser l’évaluation du risque. Les éléments supplémentaires doivent répondre à une question définie. Ajouter des dossiers jusqu’à obtenir un résultat favorable est inacceptable. Si la population change après l’extraction, conservez la population initiale et expliquez la création du nouvel ensemble.

Pour un échantillon statistique, appliquez les règles d’évaluation choisies, y compris le traitement des non-réponses et écarts. Tenez compte du risque d’échantillonnage et du niveau de confiance nécessaire. Pour un échantillon raisonné, décrivez le motif de sélection sans projeter statistiquement. Dans les deux cas, reliez le résultat à la population et à la portée testées.

## Parcourir le test du prêteur

L’auditeur obtient d’abord les populations de changements employés et privilégiés pour le trimestre. Il rapproche les totaux avec les événements du système d’identité et les dossiers du centre de service. Ensuite, il sépare les changements ordinaires et privilégiés, car leurs voies d’approbation diffèrent. Il définit une approbation préalable comme une décision consignée d’un approbateur autorisé avant la mise en œuvre. Pour les changements privilégiés, il teste aussi la journalisation des urgences et leur revue ultérieure.

L’auditeur sélectionne des dossiers selon la méthode documentée, conserve la liste et consigne les preuves de chaque élément. Si le système montre un changement antérieur à l’approbation, l’auditeur marque un écart et vérifie si une voie d’urgence valide s’appliquait. Si le ticket manque, il recherche des preuves système et de flux de travail sans laisser le propriétaire redéfinir le critère. Il évalue les résultats par population et rapporte la méthode et les limites.

Cette démarche soutient une conclusion sur l’approbation et la supervision. Elle ne prouve pas automatiquement que chaque droit est approprié, que chaque utilisateur est autorisé ou que le service d’identité est sûr. Ces questions exigent des objectifs et tests distincts.

## Limiter la conclusion à la portée de l’échantillon

Le rapport précise la population, la période, la méthode de sélection, la taille, les critères, les écarts et l’approche d’évaluation. Pour une sélection raisonnée, indiquez qu’elle est ciblée et ne fournit pas d’estimation statistique. Pour un travail statistique, expliquez projection et incertitude au niveau adapté. Signalez une population incomplète, des preuves manquantes ou un échantillon ajusté.

Le responsable conserve un dossier reproductible. Un autre réviseur doit pouvoir identifier la population, voir comment les éléments ont été choisis, examiner les critères de réussite et suivre chaque exception jusqu’à sa preuve. Conservez la requête, la méthode d’aléa, les filtres et les rapprochements. Un tableur avec un tri inexpliqué ne constitue pas un dossier d’échantillonnage défendable.

## Ce que cet objectif évalue

Repérez l’exhaustivité de la population, une unité définie, une méthode adaptée et des critères fixés avant les tests. Distinguez projection statistique et sélection raisonnée. Lorsqu’un écart apparaît, enquêtez et évaluez son effet sans changer les critères après coup. La meilleure réponse soutient la conclusion visée et indique les limites de l’échantillon.

:::exam-lens Un échantillon dépend de la qualité de sa population
Choisissez l’action qui établit quels éléments étaient admissibles, les sélectionne selon une méthode adaptée à l’objectif et évalue les écarts selon des critères préalables. Évitez les conclusions générales à partir d’un ensemble incomplet ou choisi par commodité.
:::
