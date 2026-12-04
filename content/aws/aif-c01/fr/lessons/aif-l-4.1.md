---
id: aif-l-4.1
exam: aif-c01
lang: fr
title: "IA responsable : caractéristiques, outils, risques juridiques, jeux de données et biais"
summary: "Les caractéristiques de l'IA responsable (biais, équité, inclusivité, robustesse, sécurité, véracité), les outils qui aident à les appliquer tels qu'Amazon Bedrock Guardrails, le choix durable de modèles, les risques juridiques de l'IA générative, les caractéristiques des jeux de données, le biais et la variance, ainsi que la surveillance des biais."
---

## Scénario

Une plateforme de recrutement utilise le ML pour classer les candidats à un emploi et un assistant d'IA générative pour rédiger des retours aux candidats non retenus. Un journaliste contacte l'entreprise avec une analyse : les candidats de plus de 50 ans apparaissent beaucoup moins souvent en tête du classement, et une candidate refusée a reçu un retour mentionnant un "manque de diplôme récent", qui ne figurait pas dans sa candidature. Le directeur des risques ouvre un incident et demande au responsable IA une revue complète d'IA responsable : ce qui a mal tourné, quelle est l'exposition juridique et quels contrôles la plateforme doit mettre en place.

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

## Pièges courants

- **Supprimer l'attribut protégé et s'arrêter là.** Des variables proxy comme le code postal ou l'année d'obtention du diplôme peuvent véhiculer le même biais.
- **Utiliser d'anciennes décisions humaines comme étiquettes sans les vérifier.** Le modèle apprend l'ancien biais.
- **Mesurer uniquement l'exactitude globale.** Calculez les métriques par sous-groupe.
- **Compter uniquement sur les prompts pour la sécurité.** Utilisez les filtres et vérifications d'ancrage de Guardrails, plus une revue humaine pour les sorties à fort impact.
- **Ignorer la taille du modèle et l'énergie.** Un modèle plus petit qui répond au besoin est le choix le plus responsable.

## Points clés de l'examen

- Définir biais, équité, inclusivité, robustesse, sécurité et véracité.
- Identifier des outils tels qu'Amazon Bedrock Guardrails, SageMaker Clarify et A2I ainsi que le rôle de chacun.
- Reconnaître les risques juridiques de l'IA générative : atteintes à la PI, sorties biaisées, perte de confiance, risque pour l'utilisateur final et hallucinations.
- Décrire les caractéristiques des bons jeux de données et les effets du biais et de la variance sur les groupes.
- Décrire les méthodes de détection et de surveillance des biais : analyse de qualité des étiquettes, audits humains et analyse par sous-groupes.

## Résumé

- L'IA responsable couvre l'équité, l'inclusivité, la robustesse, la sécurité, la véracité et d'autres dimensions clés.
- Bedrock Guardrails filtre les contenus nuisibles, sujets interdits et PII, et vérifie l'ancrage.
- Les jeux de données doivent être diversifiés, sélectionnés, équilibrés et représentatifs.
- Les erreurs de biais et de variance peuvent toucher certains groupes plus durement ; l'analyse par sous-groupes le révèle.
- Les risques juridiques incluent les litiges de propriété intellectuelle, la discrimination et les préjudices liés aux hallucinations ; la revue humaine permet de les limiter.
