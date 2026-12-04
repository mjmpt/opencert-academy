---
id: aif-l-4.2
exam: aif-c01
lang: fr
title: "Modèles transparents et explicables : outils, compromis et conception centrée sur l'humain"
summary: "La différence entre modèles transparents et opaques, les outils qui les documentent et les expliquent (SageMaker Model Cards, évaluations Bedrock, Clarify, modèles ouverts et licences), le compromis entre interprétabilité et performance, et la conception centrée sur l'humain pour une IA explicable."
---

## Scénario

Un organisme de crédit à la consommation refuse une demande de prêt en ligne. Le client se plaint auprès du régulateur : "un ordinateur a dit non et personne n'a su m'expliquer pourquoi". Le régulateur demande au prêteur de montrer comment le modèle de crédit prend ses décisions, sur quelles données il a été entraîné, comment il a été testé et ce qui est communiqué aux clients. L'équipe de gestion du risque modèle constate que la documentation du modèle consiste en une présentation vieille de deux ans et que la lettre envoyée au client indique uniquement "votre demande ne répondait pas à nos critères". La responsable du risque modèle doit corriger à la fois les preuves documentaires et l'expérience client.

## Ce qu'il faut savoir

### Transparent et explicable contre opaque

- Un modèle **transparent** est un modèle dont le fonctionnement peut être inspecté et compris : vous voyez comment les entrées conduisent aux sorties. Un arbre de décision court ou un modèle linéaire comportant peu de variables est transparent : chaque poids ou règle peut être lu.
- Un modèle **explicable** est un modèle pour lequel vous pouvez fournir une raison utile à une sortie donnée, même si le modèle lui-même est complexe. Les outils d'explication estiment quelles entrées ont le plus pesé dans une décision.
- Un modèle **opaque** (boîte noire), tel qu'un réseau de neurones profond ou un grand modèle de fondation, comporte des millions ou des milliards de paramètres. Personne ne peut lire directement son raisonnement.

La transparence couvre également le **processus** : quelles données ont été utilisées, qui a construit le modèle, comment il a été testé, quelles sont ses limites et qui l'a approuvé.

### Pourquoi cela compte

- **Réglementation** : les décisions liées au crédit, à l'assurance, à l'embauche et à la santé exigent souvent une justification compréhensible par la personne concernée.
- **Confiance** : les clients et les collaborateurs acceptent mieux les décisions qu'ils comprennent.
- **Débogage** : les explications révèlent lorsqu'un modèle s'appuie sur une variable erronée ou injuste.
- **Responsabilité (accountability)** : les modèles documentés ont des propriétaires et des approbations formelles.

### Outils pour la transparence et l'explicabilité

| Outil | Ce qu'il fournit |
|---|---|
| Amazon SageMaker Model Cards | Un endroit unique pour documenter un modèle : usage prévu, niveau de risque, détails d'entraînement, résultats d'évaluation, propriétaires, approbations |
| Amazon SageMaker Clarify | Attributions de variables basées sur SHAP (valeurs de Shapley) pour l'ensemble du modèle et pour chaque prédiction, plus des graphiques de dépendance partielle (n'est plus ouvert aux nouveaux clients) |
| Évaluations Amazon Bedrock | Résultats d'évaluation documentés et reproductibles pour les FM et les bases de connaissances |
| Modèles open source | Poids et architecture publiés que vous pouvez inspecter et tester |
| Données et documentation ouvertes | Informations publiées sur les sources des données d'entraînement |
| Licences | Conditions claires sur la façon dont un modèle et ses sorties peuvent être utilisés |

**SHAP** repose sur la valeur de Shapley issue de la théorie des jeux coopératifs. Il attribue à chaque variable une valeur d'importance pour une prédiction précise, par exemple "le ratio dette/revenu a le plus fait baisser ce score".

### Les compromis

- **Interprétabilité contre performance** : les modèles plus simples et transparents sont plus faciles à expliquer mais peuvent être moins précis sur des données complexes. Les modèles complexes peuvent obtenir de meilleurs scores mais sont plus difficiles à expliquer. Mesurez les deux : si un modèle transparent se situe dans une marge acceptable par rapport au modèle complexe, le modèle transparent peut être le meilleur choix pour une décision réglementée.
- **Sécurité contre transparence** : publier chaque détail des garde-fous d'un modèle ou de ses données d'entraînement peut aider des attaquants à les contourner ou exposer des données privées. Une partie de la transparence est destinée aux auditeurs plutôt qu'au grand public.
- **Les explications sont des approximations** : les attributions de variables décrivent le comportement du modèle ; elles ne prouvent pas une causalité.

### Conception centrée sur l'humain pour une IA explicable

- **Transparence des décisions de l'IA** : informez les personnes lorsque l'IA intervient et indiquez ce qu'elle a décidé, en langage clair, avec les principales raisons.
- **Explications exploitables (actionnables)** : précisez ce qui modifierait le résultat ("un solde de carte de crédit plus bas améliorerait votre résultat"), et non une liste d'éléments internes du modèle.
- **Mécanismes de retour utilisateur** : permettez aux utilisateurs de contester, corriger ou faire appel d'une décision, et acheminez ce retour vers un humain puis vers l'amélioration du modèle.
- **Niveau de détail adapté à chaque public** : les clients ont besoin de raisons simples ; les auditeurs ont besoin d'une documentation complète et des résultats de tests.
- **Supervision humaine** : une personne peut examiner et annuler les décisions à fort impact.

## Comment cela fonctionne en pratique

L'équipe de risque modèle reconstitue les preuves et le courrier destiné au client.

```text
Modèle de crédit : dossier de transparence (demande régulateur REG-88)

SageMaker Model Card : credit-score-v7
  Usage prévu        Prêts personnels non garantis jusqu'à 25 000 ; pas pour les prêts immobiliers
  Niveau de risque   Élevé
  Données d'entr.    Demandes 2019-2025, 1.2 M lignes ; sources et exclusions listées
  Variables          24 (aucun attribut protégé ; revue des variables proxy jointe)
  Algorithme         Arbres à gradient boosté (Gradient-boosted trees)
  Évaluation         AUC 0.81 sur jeu de test 2025 ; résultats par sous-groupes âge et genre
  Explicabilité      Attributions SHAP calculées par décision et conservées 7 ans
  Propriétaire       Modélisation risque crédit / Comité risque modèle, 2026-03-14
  Limites            Dossiers de crédit peu fournis moins fiables ; envoyés en revue manuelle

Comparaison conservée au dossier
  Régression logistique (transparente) : AUC 0.78
  Arbres boostés + SHAP (retenu) :       AUC 0.81
  Justification : gain jugé significatif ; explicabilité assurée via SHAP par décision
```

### Le nouveau courrier client

```text
Nous n'avons pas été en mesure d'approuver votre demande de prêt du 12 novembre.
Les principales raisons étaient :
  1. Vos soldes actuels de cartes de crédit sont élevés par rapport à vos revenus.
  2. Vous avez eu deux retards de paiement au cours des 12 derniers mois.
Ce qui pourrait aider : réduire les soldes de cartes ou disposer d'un historique plus
long de paiements à échéance.
Vous pouvez demander à un membre de notre équipe de réexaminer cette décision :
répondez à ce courrier ou appelez-nous. Une personne, et non l'ordinateur, étudiera votre dossier.
```

Les raisons proviennent des principales attributions SHAP pour cette demande, traduites en langage clair. La voie de recours constitue un mécanisme de retour utilisateur : chaque appel est consigné, examiné par une personne, et les résultats alimentent la revue trimestrielle du modèle.

### Ce que reçoit le régulateur

La Model Card, les résultats d'évaluation et par sous-groupes, un échantillon de décisions avec leurs attributions, le modèle de courrier et les statistiques de recours. Chaque élément répond à l'une des questions du régulateur.

## Pièges courants

- **Supposer qu'explicable signifie transparent.** Un modèle complexe peut être expliqué décision par décision sans être transparent dans son ensemble.
- **Choisir le modèle le plus précis sans évaluer l'explicabilité.** Dans les décisions réglementées, un léger gain de précision peut ne pas justifier un modèle opaque.
- **Explications remplies de jargon.** Les clients ont besoin de raisons simples et actionnables.
- **Absence de canal de retour.** Les utilisateurs doivent pouvoir contester et faire appel des décisions.
- **Documentation jamais mise à jour.** Tenez les Model Cards à jour à chaque version.

## Points clés de l'examen

- Distinguer les modèles transparents, explicables et opaques.
- Identifier les outils : SageMaker Model Cards, évaluations Bedrock, Clarify, modèles open source, documentation des données et licences.
- Expliquer les compromis entre interprétabilité et performance, ainsi qu'entre sécurité et transparence.
- Décrire les principes de conception centrée sur l'humain : transparence des décisions et mécanismes de retour utilisateur.

## Résumé

- Les modèles transparents peuvent être lus directement ; les modèles explicables peuvent fournir des raisons pour chaque sortie.
- Les Model Cards documentent en un seul endroit l'usage, les données, l'évaluation, les propriétaires et les limites.
- Les attributions de variables SHAP expliquent quelles entrées ont déterminé une prédiction.
- Mettez en balance l'interprétabilité face à la performance, et la transparence face à la sécurité.
- Informez les personnes lorsque l'IA décide, donnez des raisons simples et offrez une voie de recours.
