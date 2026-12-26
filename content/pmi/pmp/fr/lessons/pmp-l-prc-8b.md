---
id: pmp-l-prc-8b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-8]
lang: fr
title: "Planifier et gérer le calendrier : analyser et contrôler"
summary: "Exécuter le plan de gestion du calendrier, analyser la variation et récupérer le chemin critique."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "New PMP exam (PMI)"
    checked: 2026-12-11
    expect: ["July 2026"]
  - url: https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701
    title: "Scheduling 101 (PMI)"
    checked: 2026-12-24
    expect: ["longest path through the project", "critical path"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scénario du projet
À la fin de la semaine d’état 30, l’équipe du terminal examine deux retards. La fabrication des grues finit en semaine 30, puis leur transport dure six semaines. En parallèle, le quai, prévu prêt en semaine 36, est maintenant attendu en semaine 38, soit deux semaines de retard. Le montage attend la fin des deux prédécesseurs, prend six semaines, puis la mise en service deux semaines. Le dragage et les postes forment un autre chemin de 42 semaines; son transfert accuse trois jours ouvrables de retard. La porte approuvée est la semaine 48. Le modèle utilise cinq jours ouvrables par semaine, des liens fin-début, aucun décalage ni nivellement. Le chef de projet distingue la marge du réseau de celle disponible avant la porte.
:::

## Analyser les écarts et contrôler l’échéancier

### L’analyse du chemin critique montre où le retard compte

La logique réseau prime sur l’activité la plus bruyante. La fabrication finit semaine 30 et le transport semaine 36. Le quai, prédécesseur parallèle, glisse de sa référence semaine 36 à la prévision semaine 38. Le montage attend les deux prédécesseurs : il commence semaine 38, finit semaine 44, puis la mise en service finit semaine 46. Le chemin de référence était 30 + 6 + 6 + 2 = 44 semaines. Le quai commande maintenant la prévision semaine 46. Le transport garde deux semaines, soit 10 jours ouvrables, de marge réseau avant le quai. La porte semaine 48 demeure atteignable avec 10 jours ouvrables de marge. Le retard a consommé 10 des 20 jours initiaux, sans déplacer la porte. Dix jours supplémentaires amèneraient à la semaine 48; tout retard au-delà la manquerait sans reprise ou changement approuvé. Le retard du dragage n’altère pas cette prévision tant que sa marge reste positive.

Jugez l’analyse selon le calcul de l’effet sur le réseau, chemin par chemin.

### La marge est partagée et doit être consommée consciemment

Nommez la référence de chaque marge. Le chemin grues-quai finit semaine 46, soit 10 jours ouvrables avant la porte semaine 48. Le transport finit semaine 36, deux semaines avant le quai semaine 38; ces 10 jours sont sa marge réseau. Ce n’est pas la marge avant la porte. Le chemin du poste, prévu semaine 42 et retardé de trois jours, prévoit semaine 42,6 : il garde 27 jours ouvrables avant la porte et 17 jours avant la fin semaine 46 qui commande actuellement le projet. Le retard consomme trois jours de chacune de ces marges. Comparez les chemins chaque semaine; la marge est calculée selon le réseau, elle n’appartient pas séparément à chaque équipe.

Jugez la gestion de marge selon son suivi par chemin et les seuils de surveillance convenus.

### Chiffrer les options de récupération par rapport à la porte

La prévision étant semaine 46, ne prétendez pas que la porte a déjà bougé. Comparez un second quart pour le quai, une préparation anticipée compatible avec la logique de démarrage, une mise en service par phases si les critères le permettent, ou un changement de date approuvé. Chaque option précise jours protégés, ressources, coût, qualité et sécurité. Le fast tracking ne permet pas de lancer le montage avant la fin des deux prédécesseurs. Accélérer la cure du béton sans examiner le risque qualité ne ferait que remplacer un problème par un défaut. Présentez des compromis chiffrés aux opérations.

Jugez la reprise selon la présence de l’effet sur la porte, du coût et du risque qualité avant décision.

### Exécuter le plan pour garder les écarts visibles chaque semaine

Le retard prévisionnel de deux semaines du quai dépasse le seuil d’escalade de cinq jours du plan. En semaine 30, consignez la fin prévue en semaine 38, vérifiez transport et ressources, puis signalez la marge restante de 10 jours ouvrables. Recalculez chaque semaine depuis les dates réelles. Un prédécesseur fini tôt hors séquence ne tire pas automatiquement ses successeurs vers l’avant sans vérification des ressources. Une reprise ne modifie la référence qu’après contrôle de changement; l’écart initial reste disponible pour l’apprentissage.

Jugez l’exécution selon le lancement d’une décision de reprise dès le cycle suivant le dépassement du seuil.

## Utiliser l’accélération et le chevauchement avec prudence

1. Recalculez les chemins depuis les réalisés et identifiez le chemin critique.
2. Évaluez séparément les retards du quai et du dragage.
3. Suivez la marge de chaque chemin et surveillez les chemins presque critiques.
4. Chiffrez travail de nuit, préparation parallèle, phases et changement de date.
5. Présentez coûts, risques, qualité et effet sur la marge aux opérations.
6. Consignez l’option retenue, mettez à jour chaque semaine et préservez l’écart de référence.

```text
vérification du chemin critique (cas calculé)
date d’état : fin semaine 30; porte approuvée : semaine 48
calendrier : 5 jours ouvrables/semaine; fin-début; aucun décalage; aucun nivellement
fabrication : fin semaine 30; transport : 6 semaines, fin semaine 36
quai : référence semaine 36; prévision semaine 38, retard 2 semaines
montage après transport et quai : 6 semaines, semaine 38 à 44
mise en service : 2 semaines; fin déterminante actuelle semaine 46
chemin de référence : 30 + max(6 transport, 6 quai) + 6 montage + 2 mise en service = 44 semaines
marge initiale porte : 48 - 44 = 4 semaines = 20 jours ouvrables
marge actuelle porte : 48 - 46 = 2 semaines = 10 jours; retard consommé 10/20
10 jours de plus atteignent semaine 48; tout retard supplémentaire manque la porte sans reprise/changement
marge réseau transport : semaine 38 - semaine 36 = 2 semaines = 10 jours ouvrables
poste : référence semaine 42 + 3 jours = semaine 42,6
marge poste porte : 48 - 42,6 = 5,4 semaines = 27 jours ouvrables
marge relative poste : 46 - 42,6 = 3,4 semaines = 17 jours ouvrables
```

Le quai consomme la moitié de la marge initiale mais ne déplace pas encore le jalon externe. Les deux semaines entre les fins de transport et de quai sont la marge réseau du transport. Le poste garde 27 jours jusqu’à la porte et 17 par rapport à la fin semaine 46. Toute reprise requiert encore une revue de ressources et de qualité.

| Chemin | Dates | Effet |
|---|---|---|
| Transport et quai parallèles | Transport S36, quai S38 | Transport : 10 jours de marge relative |
| Montage et mise en service | S38 à S46 | 10 jours avant porte S48 |
| Poste | Référence S42, prévision S42,6 | 17 jours relatifs, 27 avant porte |
| Logiciel | Incréments alignés sur l’intégration | Option de phases |

### Décider si une livraison express vaut son prix

Le transporteur propose de gagner une semaine moyennant un supplément. Avant de soumettre la dépense au comité, comparez les deux dates nécessaires pour lancer le montage. Même si les pièces arrivent en semaine 35 au lieu de la semaine 36, le quai ne sera prêt qu’en semaine 38. Le montage commencera donc à la même date. La livraison express augmente la marge du transport sans avancer la mise en service.

Demandez plutôt au responsable du quai quelle tâche limite son avancement. Si une équipe supplémentaire peut terminer le quai en semaine 37 sans compromettre les contrôles de sécurité, le montage pourrait commencer une semaine plus tôt. Vérifiez la disponibilité des monteurs et le créneau des essais avant de retenir cette option. Présentez son coût, les risques résiduels et la date prévue au comité. Consignez sa décision sans effacer la référence initiale.

## Erreurs courantes à éviter

- **Suivre le retard le plus bruyant.** Remplacez le volume des plaintes par la logique réseau.
- **Consommer la marge en silence.** Un chemin sain peut devenir critique sans avertissement.
- **Accélérer sans chiffrer.** Le risque d’échéancier peut se transformer en risque qualité.
- **Mettre à jour mensuellement seulement.** Une escalade tardive coûte une fenêtre de reprise.
- **Effacer l’écart par rebaselining.** On perd responsabilité et apprentissage.

```oca-walkthrough
{
  "id": "pmp-l-prc-8b-schedule-control",
  "mode": "flow",
  "platform": "PMI Schedule Control",
  "title": "Suivre le chemin critique et choisir une compression maîtrisée",
  "caption": "Protéger les jalons en suivant marges et écarts, puis les options contrôlées.",
  "trademark": "Simulation illustrative fondée sur l’ECO PMP (mise à jour de juillet 2026). PMP et PMI sont des marques déposées du Project Management Institute, Inc. OpenCert Academy n’est ni affiliée au PMI ni approuvée par celui-ci.",
  "nodes": [{"id":"cp","label":"Chemin critique","sub":"Chemin et marge de porte"},{"id":"var","label":"Écart d’échéancier","sub":"Réalisé vs référence"},{"id":"comp","label":"Options de compression","sub":"Accélérer ou chevaucher"},{"id":"upd","label":"Suivre et communiquer","sub":"Risque et coût"}],
  "steps": [{"label":"1. Suivre le chemin critique","note":"Comparez le chemin prévisionnel à la porte semaine 48; la fin semaine 46 laisse 10 jours ouvrables.","activeNodes":["cp"]},{"label":"2. Mesurer l’écart","note":"En semaine 30, comparez le quai prévu semaine 38 à la référence semaine 36 et actualisez le réseau.","activeNodes":["var"]},{"label":"3. Évaluer la compression","note":"Vérifiez logique, ressources, coût et risque de reprise avant accélération ou chevauchement.","activeNodes":["comp"]},{"label":"4. Mettre à jour et communiquer","note":"La prévision semaine 46 reste face à la porte semaine 48; escaladez si la marge approche de zéro.","activeNodes":["upd"]}]
}
```

:::predict Le commanditaire exige de récupérer deux semaines. Vous voulez faire la revue de sécurité en parallèle du codage (**fast tracking**). Quel compromis signalez-vous ?
Le chevauchement évite le coût immédiat de personnel additionnel du **crashing**, mais accroît le risque de reprise, de défauts et de constats de conformité manqués. Documentez ce risque et obtenez l’accord avant d’avancer.
:::

:::warning Comprimer uniquement les activités du chemin critique
Ajouter des heures ou ressources à une activité qui a beaucoup de marge coûte davantage sans raccourcir la fin du projet.
:::

### Communiquer honnêtement les options de récupération

Présentez au commanditaire des options concrètes : coût supplémentaire par accélération, risque de reprise par chevauchement, périmètre livré par phases ou nouvelle date de référence. Des compromis transparents évitent un calendrier irréalisable.

:::exam-lens Ce que l’ECO de juillet 2026 évalue
- Analyser les écarts par logique réseau et longueurs calculées.
- Suivre chaque marge comme ressource partagée, avec seuils.
- Chiffrer les reprises selon coût et risque qualité.
- Mettre à jour chaque semaine depuis les réalisés et conserver l’écart de référence.
:::

## Note sur les sources

Le guide PMI [Scheduling 101](https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701) décrit le chemin le plus long du réseau et l’examen des chemins à faible marge. Durées et porte sont des hypothèses pédagogiques. Validez calendriers, liens, contraintes et ressources dans l’échéancier approuvé avant tout engagement de date.
