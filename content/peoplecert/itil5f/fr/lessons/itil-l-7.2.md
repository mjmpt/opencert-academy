---
id: itil-l-7.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-7.2]
lang: fr
title: "ITIL, PRINCE2 et la gestion de projets"
summary: "Expliquez pourquoi la gestion de projets compte dans ITIL et comment PRINCE2 complète le cycle de vie des produits et des services."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "FAQ ITIL (PeopleCert)"
    checked: 2026-12-11
    expect: ["works alongside frameworks such as PRINCE2", "governance, project management, and delivery frameworks", "What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Déception après le lancement d'un système de gestion de dossiers
Un conseil municipal modernise son système de gestion des dossiers dans le cadre d'un projet de neuf mois au budget fixe. Le projet respecte les jalons et le budget, clôture le comité de projet, puis l'équipe se disperse. Trois mois plus tard, les opérations de première ligne peinent avec des flux de travail incompatibles avec les horaires d'équipe. Le support n'a pas reçu la formation supprimée en fin de projet pour tenir le budget. Personne ne sait si les économies promises dans le dossier d'affaires se sont réalisées. Le projet a livré ses résultats, mais le service n'a pas atteint ses objectifs : **la gestion de projets (PRINCE2)** et **la gestion des services (ITIL)** étaient déconnectées au moment du transfert.
:::

## Pourquoi la gestion de projets et PRINCE2 complètent ITIL

Les nouvelles offres, les remplacements de plateforme et les changements réglementaires complexes se réalisent rarement par les seules activités quotidiennes. Ils nécessitent une organisation de projet temporaire, avec financement borné, jalons clairs et contrôle formel du risque. C'est le rôle de **PRINCE2**, en complément du cycle de vie continu des produits et services **ITIL**.

| Couture du cycle de vie | Gestion de projet PRINCE2 | Gestion de produit et service ITIL | Pourquoi les deux sont nécessaires |
|---|---|---|---|
| **Démarrage et dossier d'affaires** | Organisation temporaire, viabilité du dossier d'affaires, rôles de direction, gestion et livraison, tolérances de coût, délai, périmètre, qualité, risque et bénéfices | **Découvrir** la demande, établir une mesure de référence du service et définir des résultats mesurables | Relier le financement aux mesures de départ et aux résultats attendus après lancement |
| **Livraison contrôlée** | **Gestion par étapes**, gestion par exception dans les tolérances et revues de passage de jalon | **Concevoir, acquérir/construire et transiter**, avec préparation opérationnelle, guides, formation et couverture fournisseur | Maîtriser la dérive du périmètre sans couper les produits nécessaires à l'exploitation |
| **Transfert et clôture** | **Clôturer un projet** : transférer officiellement les résultats, la documentation, les risques ouverts et les leçons | Acceptation par le **responsable de service**, Early Life Support, gestion des incidents et problèmes et exploitation continue | Éviter qu'un résultat orphelin arrive dans une équipe de support non préparée |
| **Réalisation de la valeur** | Transfert de responsabilité du **plan de revue des bénéfices** après projet | Mesurer résultats réels, expérience et coûts par rapport à la référence, puis alimenter l'**amélioration continue** | Vérifier si la valeur promise est apparue après la fin de l'organisation temporaire |

## Protéger le passage de relais après la mise en service

Le point de rupture le plus fréquent entre équipe projet et équipe de service survient à la **clôture du projet** :

- Un projet se termine lorsque ses **résultats** (logiciel configuré, données migrées, guides, personnel formé) sont acceptés pour l'usage réel.
- La **valeur et les bénéfices** apparaissent après la clôture, quand les utilisateurs font fonctionner le service modifié pendant plusieurs mois sous les pratiques ITIL.

Supprimer la formation, la surveillance ou les guides au huitième mois pour garder le projet « dans le vert » transfère des coûts cachés bien plus élevés aux opérations. Faire des livrables de préparation opérationnelle des produits obligatoires aux jalons PRINCE2 et les faire accepter par le responsable de service receveur ferme cette brèche.

### Les tolérances et jalons PRINCE2 préviennent les coupes d'exploitabilité

Dans la modernisation du système municipal, la gestion par exception de PRINCE2 et la responsabilité ITIL du cycle de vie se renforcent :

- Au démarrage, le **dossier d'affaires** s'appuie sur la référence **Découvrir** d'ITIL : délai moyen actuel de traitement, heures supplémentaires et taux d'erreur de reprise, et non sur les estimations optimistes du fournisseur.
- Aux frontières d'étape, le **responsable de service receveur** vérifie les livrables de préparation opérationnelle : compatibilité avec les horaires, personnel de support formé, retour arrière testé et données migrées rapprochées, avant d'autoriser l'étape finale de bascule.
- Si la pression budgétaire du huitième mois menace la formation, les **tolérances PRINCE2** empêchent de la supprimer en silence pour paraître « dans le budget ». Une réduction au-delà des tolérances déclenche un **rapport d'exception** au comité de projet. Celui-ci examine ouvertement les économies de construction et les effets sur plusieurs années de support.
- À **Clôturer un projet**, le transfert formel remet au responsable de service les risques résiduels, erreurs connues et le **plan de revue des bénéfices**, à vérifier 90 et 180 jours après le lancement.

```text
Passage de gouvernance PRINCE2 et ITIL intégré (modernisation du système) :
- Dossier d'affaires : référence du délai et du coût actuels, liée aux résultats du service en production
- Jalons : formation, guides de support et compatibilité avec les horaires comme livrables obligatoires
- Tolérances : seuils de coût, délai et périmètre déclenchant l'escalade avant une coupe d'exploitabilité
- Clôture : transfert officiel du service, des risques ouverts et du plan de revue au responsable de service
- Après clôture : revues de bénéfices à 90 et 180 jours, leçons vers l'amélioration continue
```

### Auditer la revue des bénéfices 90 jours après la clôture

Trois mois après la dissolution du comité de projet, le **responsable de service** et le sponsor métier examinent les bénéfices par rapport à la référence de départ :

1. **Comparer les résultats.** Comparer le délai de traitement et le taux d'erreur en service aux mesures consignées au démarrage pour vérifier les économies promises.
2. **Contrôler le coût et la stabilité opérationnels.** Vérifier les files de tickets, les frictions d'horaires et les heures supplémentaires. Ils ne doivent pas dépasser les prévisions après la clôture.
3. **Transmettre à l'amélioration continue.** Inscrire les frictions restantes relevées pendant Early Life Support et la revue à 90 jours dans le registre d'amélioration continue ITIL, avec des responsables nommés.

### Éviter le piège du service orphelin après le projet

Quand l'équipe temporaire se dissout dès la mise en service, la principale victime n'est souvent pas le code, mais la responsabilité opérationnelle. Six mois plus tard, un nouveau formulaire légal arrive, une licence de base de données doit être renouvelée ou les équipes de première ligne changent d'horaires, sans que personne ne sache qui finance ou met à jour le système. Relier **Clôturer un projet** dans PRINCE2 à la **propriété du service** dans ITIL garantit que budget, contrats fournisseurs, erreurs connues et éléments à surveiller pendant Early Life Support sont transférés à un responsable permanent avant la clôture finale.

### Distinguer les réponses d'examen proches pour itil-7.2

- ITIL et PRINCE2 sont complémentaires. PRINCE2 gouverne le projet temporaire par le dossier d'affaires, la gestion par étapes, les tolérances et des rôles de direction, gestion et livraison. ITIL gouverne le cycle de vie continu du produit et du service.
- Rejetez les réponses qui déclarent la valeur réalisée le jour de la clôture ou autorisent la suppression silencieuse de la formation, des guides ou des tests de retour arrière pour tenir le budget.
- Préférez l'acceptation de la préparation opérationnelle par le responsable de service aux jalons, le transfert formel des risques, documents et plan de bénéfices, puis une revue après lancement comparée à une référence.

:::predict Prédisez avant de vérifier : un chef de projet PRINCE2 livre une nouvelle plateforme de paie RH deux semaines en avance et 5 % sous le budget, mais reporte la formation du service desk et supprime les tests de retour arrière. L'organisation peut-elle déclarer la valeur pleinement réalisée à la clôture ?
**Non.** Livrer le logiciel à temps et sous le budget prouve seulement la livraison des résultats du projet. Sans préparation opérationnelle acceptée par le responsable de service et revue des bénéfices après lancement comparée à la référence de départ, la valeur n'est pas démontrée. Couper l'exploitabilité transfère le risque aux opérations quotidiennes.
:::

:::warning Échecs fréquents au passage de relais entre projet et service
- Déclarer la valeur réalisée le jour du lancement. Le projet livre des résultats ; l'exploitation continue du service réalise et prouve les bénéfices au fil du temps.
- Couper formation ou guides pour rester dans le budget. Une économie de construction mineure peut coûter des années de support et d'incidents.
- Séparer complètement les gouvernances projet et service. Une logique d'investissement commune doit considérer ensemble coût de construction et coût d'exploitation pluriannuel.
- Oublier la référence de départ. Sans mesures avant projet, la revue après clôture ne peut pas prouver l'amélioration des résultats.
:::

:::exam-lens Repères pour l'objectif itil-7.2 d'ITIL Foundation (Version 5)
- ITIL fonctionne avec PRINCE2 et les cadres de gestion de projet : le projet livre un changement borné, tandis qu'ITIL gouverne le cycle de vie continu.
- Connaissez les apports PRINCE2 : justification par dossier d'affaires, gestion par étapes, gestion par exception à l'aide des tolérances et rôles de direction, gestion et livraison.
- Regardez au-delà de la clôture : transfert formel à un responsable de service nommé, livrables de préparation opérationnelle, revue des bénéfices comparée à la référence et leçons intégrées à l'amélioration continue.
:::
