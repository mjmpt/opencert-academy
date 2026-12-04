---
id: cdl-l-4.1
exam: gcp-cdl
lang: fr
title: "Migrer vers le cloud : vocabulaire de migration et bases du calcul"
summary: "Charges de travail, découverte et évaluation, approches de migration de retire à reimagine, et termes du calcul (VM, conteneurs, microservices, serverless, Spot VM, Kubernetes, autoscaling, équilibrage de charge, services gérés)."
---

## Scénario

Une entreprise industrielle exploite 220 serveurs dans deux anciennes salles serveurs. Certains font tourner le progiciel de gestion (ERP), d'autres un outil de reporting d'atelier que personne n'a ouvert depuis un an, et d'autres encore un portail de commandes développé sur mesure il y a dix ans. Le DSI a signé un plan pour quitter ces salles serveurs dans les deux ans. Le premier ticket du responsable de migration se lit ainsi : « Inventorier chaque charge de travail et décider du sort de chacune. Utiliser les mêmes mots que le fournisseur cloud pour que la finance et le partenaire nous comprennent. »

## Ce qu'il faut savoir

### Charges de travail et découverte

Une **charge de travail** est une application ou un service ainsi que les ressources dont il a besoin, comme ses serveurs, ses bases de données et son stockage. Les plans de migration se font par charge de travail, et non par serveur.

La **découverte et l'évaluation** constituent la première phase. Vous identifiez chaque charge de travail, mesurez son utilisation, cartographiez ses dépendances (quelles applications parlent à quelles bases de données), et estimez le coût et l'effort dans le cloud. Sur Google Cloud, **Migration Center** aide à collecter les données d'inventaire, à les analyser et à estimer le coût de leur exécution sur Google Cloud. Sauter cette étape provoque des surprises plus tard, comme une application oubliée qui dépend d'un serveur que vous venez d'arrêter.

### Les approches de migration

Le guide de l'examen énumère les termes ci-dessous. Apprenez ce que signifie chacun et quand il convient.

- **Retire** : arrêter la charge de travail parce que plus personne n'en a besoin. L'outil de reporting inutilisé en est un candidat. Il fait économiser de l'argent immédiatement.
- **Retain** : garder la charge de travail là où elle se trouve pour l'instant, parce qu'elle ne peut pas ou ne doit pas encore bouger (règle d'un régulateur, contrat, mainframe).
- **Rehost (lift and shift)** : déplacer la charge de travail vers des VM cloud avec peu ou pas de modifications. C'est le moyen le plus rapide de sortir d'un centre de données. Vous obtenez une infrastructure cloud, mais peu de nouveaux avantages.
- **Replatform (move and improve)** : déplacer avec une certaine optimisation pour utiliser des services cloud, par exemple migrer la base de données vers un service géré, sans réécrire l'application.
- **Refactor** : modifier le code et l'architecture de l'application pour utiliser des fonctions natives du cloud, par exemple la découper en services ou en conteneurs.
- **Reimagine** : repenser le processus métier et le reconstruire avec des services modernes de cloud, de données et d'IA, en remplaçant parfois complètement l'application.

Notez une différence de vocabulaire : le Cloud Architecture Center de Google décrit le replatform comme « lift and optimize » et utilise « move and improve » pour le refactor. Le guide de l'examen associe « move and improve » au replatform. À l'examen, suivez la formulation du guide ; dans les projets réels, convenez des définitions avec votre partenaire dès le départ.

| Approche | Modification de l'application | Rapidité | Avantage cloud |
|---|---|---|---|
| Retire | Arrêtée | Immédiate | Coût économisé |
| Retain | Aucune, reste en place | Sans objet | Aucun pour l'instant |
| Rehost | Faible ou nulle | Rapide | Faible à moyen |
| Replatform | Certains composants remplacés par des services gérés | Moyenne | Moyen |
| Refactor | Code et architecture modifiés | Plus lente | Élevé |
| Reimagine | Processus et application redessinés | La plus lente | Le plus élevé |

### Termes du calcul

- **Machine virtuelle (VM)** : un ordinateur logiciel avec son propre système d'exploitation, qui tourne sur un hôte physique. Compute Engine fournit des VM.
- **Conteneurs et conteneurisation** : empaqueter une application avec ses dépendances dans une unité légère et portable, qui partage le noyau du système d'exploitation de l'hôte. Les conteneurs démarrent vite et fonctionnent de la même façon sur un ordinateur portable, sur site ou dans le cloud.
- **Applications et microservices** : une application monolithique est une seule grande unité. Une architecture en microservices la découpe en petits services indépendants, qui communiquent par des API et peuvent être déployés et mis à l'échelle séparément.
- **Calcul serverless** : vous exécutez du code ou des conteneurs sans gérer de serveurs. Le fournisseur gère le provisionnement et la mise à l'échelle, souvent jusqu'à zéro, et vous payez ce que vous utilisez. Cloud Run en est un exemple.
- **Spot VM** : des VM proposées à forte remise à partir de la capacité disponible. Compute Engine peut les préempter (les arrêter ou les supprimer) à tout moment pour récupérer de la capacité ; elles conviennent donc aux travaux tolérants aux pannes, comme les traitements par lots et le rendu, et non à une base de données qui doit toujours être disponible.
- **Kubernetes** : un système open source de déploiement, de mise à l'échelle et de gestion des conteneurs. Google Kubernetes Engine (GKE) est le service Kubernetes géré de Google.
- **Autoscaling** : ajouter ou retirer automatiquement des ressources selon la charge. Les groupes d'instances gérés peuvent ajouter des VM quand l'utilisation du CPU augmente et les retirer quand elle baisse.
- **Équilibrage de charge** : répartir le trafic entrant entre de nombreux backends, en n'envoyant le trafic qu'aux backends sains. Cloud Load Balancing le fait.
- **Services gérés** : services pour lesquels le fournisseur exploite l'infrastructure, les correctifs, les sauvegardes et la mise à l'échelle, comme Cloud SQL ou BigQuery. Votre équipe se concentre sur leur utilisation.

## Comment cela fonctionne en pratique

Après quatre semaines de découverte avec Migration Center, le responsable de migration présente le plan.

```text
Charge de travail         Utilisateurs  Décision     Cible
Reporting d'atelier (ancien) 0          Retire       aucune, archiver les données dans Cloud Storage
Paie mainframe            RH            Retain       revoir en année 2
ERP (certifié éditeur)    600           Rehost       VM Compute Engine
Base de l'ERP            ERP           Replatform   Cloud SQL (géré)
Portail de commandes (monolithe) 2 000  Refactor    conteneurs sur GKE, découpé en services
Processus de devis (email+xls) ventes  Reimagine    nouvelle appli sur Cloud Run + rédaction par Gemini
Rendus nocturnes par lots engineering  Rehost       Spot VM dans un groupe d'instances géré
```

### Pourquoi ces décisions

L'éditeur de l'ERP ne prend en charge que certains systèmes d'exploitation ; le rehost est donc le choix le plus sûr. Migrer sa base vers Cloud SQL supprime le travail de correctifs et de sauvegardes sans modifier le code : c'est la partie « improve ». Le portail de commandes connaît des périodes de forte activité et des mises en production fréquentes ; le découper en services conteneurisés sur GKE permet à chaque partie d'être mise à l'échelle et livrée séparément. Le processus de devis est lent et manuel ; l'équipe le redessine au lieu de le copier. Les rendus par lots peuvent redémarrer en cas d'interruption ; les Spot VM réduisent donc leur coût.

### Vagues

Le responsable regroupe les charges de travail en vagues : d'abord les rehosts faciles, pour développer les compétences et la confiance, puis les replatforms, puis les projets de refactor et de reimagine. Chaque vague dispose d'un plan de retour arrière et d'une fenêtre de bascule convenue avec le métier.

## Pièges courants

- **Sauter la découverte.** Des dépendances inconnues font échouer les applications après la bascule. Inventoriez d'abord.
- **Migrer tout tel quel.** Certaines charges de travail devraient être arrêtées ; d'autres méritent d'être repensées.
- **Utiliser des Spot VM pour des systèmes critiques et toujours actifs.** Elles peuvent être préemptées à tout moment.
- **Croire que conteneurs et VM sont la même chose.** Les conteneurs partagent le noyau de l'hôte et sont plus légers ; chaque VM a son propre système d'exploitation complet.
- **Attendre de gros bénéfices d'un simple rehost.** C'est rapide, mais cela change peu ; prévoyez une optimisation ultérieure.

## Points clés de l'examen

- Définir une charge de travail et expliquer la découverte et l'évaluation.
- Choisir retire, retain, rehost, replatform, refactor ou reimagine pour une charge de travail décrite.
- Définir VM, conteneurs, microservices, serverless, Spot VM, Kubernetes, autoscaling, équilibrage de charge et services gérés.
- Expliquer le compromis entre la rapidité de la migration et l'avantage cloud obtenu.

## Résumé

- Planifiez les migrations par charge de travail, en commençant par la découverte et l'évaluation.
- Retire et retain décident de ce qu'on ne migre pas ; rehost, replatform, refactor et reimagine décident de la façon de migrer.
- Plus on change, plus cela prend du temps, mais plus l'avantage cloud est grand.
- Les conteneurs sont légers et portables ; Kubernetes et GKE les exécutent à grande échelle.
- Les Spot VM sont peu coûteuses, mais peuvent être préemptées ; utilisez-les pour des travaux tolérants aux pannes.
- L'autoscaling et l'équilibrage de charge gardent les applications réactives et résilientes.
