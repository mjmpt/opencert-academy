---
id: aif-l-4.1
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-4.1
lang: fr
title: 'IA responsable : caractéristiques, outils, risques juridiques, jeux de données et biais'
summary: Les caractéristiques de l'IA responsable (biais, équité, inclusivité, robustesse, sécurité, véracité), les outils qui aident à les appliquer
  tels qu'Amazon Bedrock Guardrails, le choix durable de modèles, les risques juridiques de l'IA générative, les caractéristiques des jeux de
  données, le biais et la variance, ainsi que la surveillance des biais.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails.html
  title: Amazon Bedrock Guardrails
  checked: 2026-11-24
  expect:
  - guardrails
  - denied topics
  - sensitive information filters
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/clarify-configure-processing-jobs.html
  title: SageMaker Clarify processing jobs (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - clarify
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/a2i-use-augmented-ai-a2i-human-review-loops.html
  title: Amazon Augmented AI for human review (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - human review
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain4.html
  title: AIF-C01 exam guide, Domain 4 (AWS)
  checked: 2026-11-24
  expect:
  - veracity
  - subgroup analysis
- url: https://docs.aws.amazon.com/wellarchitected/latest/sustainability-pillar/sustainability-pillar.html
  title: Sustainability Pillar (AWS Well-Architected)
  checked: 2026-11-24
  expect:
  - sustainability
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scénario
Une plateforme de recrutement utilise le ML pour classer les candidats à un emploi et un assistant d'IA générative pour rédiger des retours aux candidats non retenus. Un journaliste contacte l'entreprise avec une analyse : les candidats de plus de 50 ans apparaissent beaucoup moins souvent en tête du classement, et une candidate refusée a reçu un retour mentionnant un "manque de diplôme récent", qui ne figurait pas dans sa candidature. Le directeur des risques ouvre un incident et demande au responsable IA une revue complète d'IA responsable : ce qui a mal tourné, quelle est l'exposition juridique et quels contrôles la plateforme doit mettre en place.
:::

## Ce qu'il faut savoir

### Caractéristiques de l'IA responsable

Le guide d'examen recense les caractéristiques à connaître :

- **Biais (bias)** : décalage systématique dans les données ou les sorties du modèle qui désavantage certaines personnes ou certains cas.
- **Équité (fairness)** : les résultats ne désavantagent pas certains groupes (par exemple selon l'âge, le genre ou l'origine ethnique) sans raison valable liée au poste.
- **Inclusivité** : le système fonctionne pour l'ensemble des personnes qui l'utilisent : langues, aptitudes, accents, parcours.
- **Robustesse** : le système continue de fonctionner correctement lorsque les entrées sont bruitées, inhabituelles ou légèrement modifiées, et résiste aux manipulations.
- **Sécurité (safety)** : le système évite les sorties nuisibles et les actions dangereuses.
- **Véracité (veracity)** : les sorties sont fidèles à la vérité et exactes ; le système n'invente pas de faits.

D'autres dimensions souvent mentionnées à leurs côtés sont l'explicabilité, la transparence, la confidentialité et la sécurité des données, la gouvernance et la contrôlabilité.

### Outils qui aident

- **Amazon Bedrock Guardrails** applique des garde-fous configurables aux prompts et aux réponses : filtres de contenu (haine, insultes, contenu sexuel, violence, comportement répréhensible, attaque de prompt), sujets interdits (denied topics), filtres de mots, filtres d'informations sensibles (blocage ou masquage des PII), vérifications d'ancrage contextuel (détection de réponses non fondées ou hors sujet) et vérifications Automated Reasoning. Il peut être appliqué lors de l'invocation du modèle ou via l'API `ApplyGuardrail`.
- **Amazon SageMaker Clarify** détecte les biais dans les données et les modèles et explique les prédictions par l'attribution de caractéristiques. AWS précise que Clarify n'est plus ouvert aux nouveaux clients ; les clients existants continuent de l'utiliser.
- **Amazon Augmented AI (Amazon A2I)** ajoute des boucles de révision humaine pour les prédictions à faible confiance ou sensibles.
- **Les évaluations Amazon Bedrock** peuvent inclure des métriques telles que la toxicité et la robustesse lors de l'évaluation de modèles.

### Choix responsable du modèle

Choisir un modèle est aussi une décision de responsabilité. Tenez compte de **l'impact environnemental et de la durabilité** : les grands modèles consomment davantage d'énergie à l'entraînement et à l'exécution. Si un modèle plus petit atteint le seuil de qualité requis, il consomme moins de ressources par requête. Le pilier Durabilité (Sustainability Pillar) d'AWS Well-Architected encourage le juste dimensionnement et l'utilisation efficace des services gérés. Examinez également la documentation du fournisseur concernant les données d'entraînement, les tests de sécurité et les licences.

### Risques juridiques de l'IA générative

| Risque | Exemple |
|---|---|
| Réclamations pour atteinte à la propriété intellectuelle | Texte ou images générés trop proches d'œuvres protégées par le droit d'auteur |
| Sorties de modèle biaisées | Retours ou décisions qui discriminent un groupe protégé |
| Perte de confiance des clients | Signalements publics de résultats injustes ou erronés |
| Risque pour l'utilisateur final | Des utilisateurs agissent sur de mauvais conseils et subissent un préjudice |
| Hallucinations | Déclarations fausses sur des personnes réelles ou des faits, pouvant être diffamatoires ou trompeuses |

### Caractéristiques des bons jeux de données

- **Inclusivité et diversité** : les données couvrent les groupes et les situations que le modèle rencontrera.
- **Sources de données sélectionnées (curated)** : origines connues et fiables avec collecte documentée.
- **Jeux de données équilibrés** : aucun groupe ni aucune classe n'est si rare que le modèle en apprenne trop peu, ni si dominant qu'il fausse les résultats.
- **Représentativité du monde réel**, et non simple copie de décisions passées qui étaient elles-mêmes biaisées.

### Biais et variance

- Un **biais élevé** (au sens statistique) signifie que le modèle est trop simple et souffre de sous-apprentissage (underfitting) : il est inexact pour tout le monde, et souvent pire pour les schémas minoritaires qu'il n'a jamais appris.
- Une **variance élevée** signifie que le modèle est trop sensible aux données d'entraînement et souffre de surapprentissage (overfitting) : il fonctionne bien sur les données d'entraînement et mal sur de nouvelles données.
- Les deux peuvent **affecter les groupes démographiques** différemment. Un modèle entraîné principalement sur un groupe peut être exact dans l'ensemble tout en étant inexact pour d'autres.

### Détecter et surveiller les biais, la fiabilité et la véracité

- **Analyser la qualité des étiquettes** : vérifier si les étiquettes encodent d'anciens biais humains, tels que des décisions de recrutement historiques.
- **Audits humains** : des experts examinent des échantillons de décisions et de sorties selon un calendrier régulier.
- **Analyse par sous-groupes** : calculer les métriques (taux de sélection, précision, rappel) séparément par groupe et les comparer.
- **Surveillance en production** : suivre dans le temps la dérive de ces métriques par sous-groupe.

## Comment cela fonctionne en pratique

L'analyse du responsable IA aboutit à des constats et des actions.

```text
Revue IA responsable : incident RISK-219

Constat 1 : modèle de classement
  Analyse par sous-groupes (6 derniers mois, 48 000 candidats)
  Tranche d'âge  Candidats  Présélectionnés  Taux de sélection
  Moins de 30    14 200     2 130            15.0%
  30 à 49        25 600     3 580            14.0%
  50 et plus      8 200       490             6.0%
  Ratio 50+ vs groupe le plus élevé : 6.0 / 15.0 = 0.40 (très inférieur à la parité)
  Cause racine : étiquettes = anciennes présélections ; variable "années depuis le diplôme"
  Action : supprimer les variables proxy d'âge, réentraîner sur des étiquettes liées au poste,
           recalculer les métriques par sous-groupe avant publication, audit humain trimestriel

Constat 2 : assistant de rédaction des retours
  A inventé "manque de diplôme récent" (absent de la candidature)
  Action : ancrer le retour uniquement sur les critères notés passés dans le prompt
           Bedrock Guardrails : vérification d'ancrage contextuel sur les réponses,
           sujet interdit "âge, genre, origine ethnique, santé",
           filtre d'informations sensibles masquant les données personnelles dans les journaux
           Revue humaine A2I pour tous les retours pendant 60 jours de remédiation

Constat 3 : exposition juridique
  Risque de plainte pour discrimination, perte de confiance des clients
  Action : revue juridique, notification des clients concernés, déclaration d'équité publiée
```

### Pourquoi les variables proxy comptent

Le modèle n'a jamais vu de colonne "âge". Il a appris l'âge à partir de la variable "années depuis le diplôme", qui est corrélée à l'âge. Supprimer un attribut protégé ne suffit pas ; il faut également identifier et tester les variables proxy. C'est l'analyse par sous-groupes qui a révélé le problème.

### Vérifier le correctif

Après le réentraînement, l'équipe relance l'analyse par sous-groupes sur un jeu de test réservé avant la mise en production. La porte de validation impose que les taux de sélection entre tranches d'âge restent dans une plage convenue et que la précision par groupe soit comparable, afin que le correctif ne se contente pas de présélectionner plus de personnes au hasard.

### Étude de cas sur l’examen des sous-groupes

Un examen responsable de l’IA commence par préciser la décision que le système appuie, les personnes susceptibles d’être touchées et les éléments de preuve disponibles à chaque étape. Un modèle de classement ne prend pas forcément la décision finale d’embauche, mais sa position peut influencer les candidatures qu’un recruteur consulte. Un assistant de rédaction ne choisit peut-être pas les candidats, mais des commentaires inventés peuvent nuire à la réputation d’une personne et entraîner des risques juridiques. L’examen doit donc couvrir le classement automatisé et les communications générées. Pour chaque étape, consignez le responsable, l’usage prévu, la population concernée, les données d’entrée, le résultat et le contrôle humain. Ne considérez pas la présence d’une personne dans la boucle comme une protection suffisante si elle ne peut pas consulter les éléments de preuve, n’a pas le temps de les contester ou ne peut pas modifier le résultat sans pénalité.

Utilisez un ensemble d’évaluation mis de côté qui ressemble à la population et aux conditions d’exploitation prévues en production. Présentez ensemble les performances globales et les résultats par sous-groupe. Le taux de sélection peut indiquer si les groupes accèdent à l’étape suivante à des taux différents. La précision et le rappel aident à montrer ce qui se passe après la sélection ou l’exclusion d’un groupe. Un seul taux global de justesse peut masquer des écarts entre groupes, surtout lorsqu’un groupe domine l’échantillon. Vérifiez la taille de l’échantillon et l’incertitude avant de comparer de petits groupes. Si les résultats sont instables, recueillez des données représentatives ou prévoyez un examen humain prudent au lieu d’affirmer qu’une mesure bruitée prouve l’équité.

L’examen du jeu de données doit porter sur les étiquettes et les caractéristiques. Les résultats historiques peuvent refléter d’anciennes préférences humaines, tandis que des champs apparemment neutres peuvent servir d’indicateurs indirects de caractéristiques protégées. Supprimer une colonne protégée n’élimine pas tous les signaux corrélés. Demandez comment chaque caractéristique a été recueillie, si elle est liée au poste et si son usage a été approuvé pour la décision. Examinez les valeurs manquantes et la couverture par groupe. Un modèle entraîné sur des personnes auparavant sélectionnées peut être particulièrement peu informatif sur celles que l’ancien processus a exclues. Conservez la traçabilité des données et la justification des étiquettes avec le dossier d’évaluation afin que les personnes chargées des examens ultérieurs puissent distinguer un problème de modèle d’un problème de données sources.

La surveillance en production doit reprendre les mesures pertinentes par sous-groupe utilisées lors de l’évaluation et désigner un responsable de l’enquête. Comparez des éléments comparables dans le temps, signalez les changements de bassin de candidatures ou de processus et définissez une réponse documentée lorsqu’un garde-fou convenu est dépassé. Un constat ne prouve pas automatiquement une discrimination, mais il exige un examen. La réponse peut consister à suspendre une étape automatisée, vérifier si une caractéristique ou une étiquette a changé, faire examiner un échantillon par des personnes qualifiées et consulter les équipes juridiques ou de conformité. Conservez la version du modèle concernée et les éléments de preuve de la décision pour que l’équipe puisse reconstituer les faits. Si le problème concerne du texte généré, conservez les entrées de requête et les champs sources nécessaires à l’examen conformément à la politique de confidentialité, et n’exposez pas de données personnelles inutiles dans des journaux largement accessibles.

Le dossier de mise en production doit aussi préciser quels garde-fous et quelles étapes d’examen étaient actifs pour la version exacte. Un filtre de contenu peut réduire certains résultats nuisibles ou sensibles, et un contrôle d’ancrage peut signaler un texte non étayé par les éléments fournis, mais aucun des deux n’établit l’équité d’un classement. Conservez leurs résultats avec les mesures par sous-groupe au lieu de les fusionner en un seul score dit « responsable ». Si une personne candidate conteste un commentaire, préservez les critères sources, le texte généré et le résultat de l’examen dans le dossier approuvé afin que l’équipe puisse déterminer si le système a introduit une fausse affirmation. Limitez l’accès à ce dossier, car il peut contenir des renseignements sur les candidatures.

:::predict Un modèle d’embauche réentraîné affiche une justesse globale comparable à celle de son prédécesseur, mais l’examen sur les données mises de côté révèle une précision plus faible pour les candidatures de personnes de plus de 50 ans, alors que les taux de sélection sont plus proches entre les groupes. Le critère de mise en production est-il satisfait et quelle devrait être la prochaine action de l’équipe d’examen ?
Non. Une justesse globale comparable et un meilleur équilibre des taux de sélection ne démontrent pas que le modèle mis à jour respecte tous les critères de qualité convenus pour chaque groupe. Examinez la taille de l’échantillon du groupe concerné, ses étiquettes, les effets des caractéristiques et les types d’erreurs. Comparez le résultat à celui de la version précédente sur les mêmes données mises de côté, puis faites intervenir le responsable du modèle et les personnes chargées de l’examen avant la mise en production. Suspendez le classement automatisé ou maintenez le processus d’examen humain approuvé jusqu’à ce que l’écart soit compris et que les critères soient remplis. Consignez la décision et les éléments de preuve au lieu de présenter une mesure comme preuve d’équité.
:::

:::warning Pièges courants
- **Supprimer l'attribut protégé et s'arrêter là.** Des variables proxy comme le code postal ou l'année d'obtention du diplôme peuvent véhiculer le même biais.
- **Utiliser d'anciennes décisions humaines comme étiquettes sans les vérifier.** Le modèle apprend l'ancien biais.
- **Mesurer uniquement l'exactitude globale.** Calculez les métriques par sous-groupe.
- **Compter uniquement sur les prompts pour la sécurité.** Utilisez les filtres et vérifications d'ancrage de Guardrails, plus une revue humaine pour les sorties à fort impact.
- **Ignorer la taille du modèle et l'énergie.** Un modèle plus petit qui répond au besoin est le choix le plus responsable.
:::

:::exam-lens Points clés de l'examen
- Définir biais, équité, inclusivité, robustesse, sécurité et véracité.
- Identifier des outils tels qu'Amazon Bedrock Guardrails, SageMaker Clarify et A2I ainsi que le rôle de chacun.
- Reconnaître les risques juridiques de l'IA générative : atteintes à la PI, sorties biaisées, perte de confiance, risque pour l'utilisateur final et hallucinations.
- Décrire les caractéristiques des bons jeux de données et les effets du biais et de la variance sur les groupes.
- Décrire les méthodes de détection et de surveillance des biais : analyse de qualité des étiquettes, audits humains et analyse par sous-groupes.
:::

## Résumé

- L'IA responsable couvre l'équité, l'inclusivité, la robustesse, la sécurité, la véracité et d'autres dimensions clés.
- Bedrock Guardrails filtre les contenus nuisibles, sujets interdits et PII, et vérifie l'ancrage.
- Les jeux de données doivent être diversifiés, sélectionnés, équilibrés et représentatifs.
- Les erreurs de biais et de variance peuvent toucher certains groupes plus durement ; l'analyse par sous-groupes le révèle.
- Les risques juridiques incluent les litiges de propriété intellectuelle, la discrimination et les préjudices liés aux hallucinations ; la revue humaine permet de les limiter.
