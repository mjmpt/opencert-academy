---
id: cisa-l-5B6
exam: cisa
lang: fr
title: Évaluer la collecte de preuves et l’analyse forensique numérique
summary: Un enquêteur copie des fichiers d’un poste partagé vers un disque personnel sans consigner méthode, heure, empreinte
  ni transfert de garde.
---
:::brief Scénario opérationnel
Un enquêteur copie des fichiers d’un poste partagé vers un disque personnel. Ses notes ne précisent ni méthode, ni heure, ni contrôle d’intégrité, ni transfert de garde. Un gestionnaire demande si les fichiers peuvent appuyer une mesure disciplinaire, mais l’organisation ne sait pas qui les a manipulés ni s’ils ont changé.
:::

## Préserver les preuves pour un but défini

L’analyse forensique numérique applique des méthodes structurées pour identifier, recueillir, préserver, examiner, analyser et rapporter les preuves. Avant la collecte, si possible, définir autorité, périmètre, rôles et traitement. Une réponse peut exiger une action immédiate, mais les intervenants doivent comprendre son effet sur les preuves et consigner leurs gestes.

Les preuves incluent fichiers, images système, journaux, dossiers réseau, activité infonuagique, appareils mobiles, messages, configuration et supports physiques. Des données volatiles disparaissent à l’arrêt d’un système, alors qu’une collecte en direct peut en modifier l’état. Le choix dépend de la question, du système, du risque et des compétences.

Le poste partagé soulève des doutes d’autorité, périmètre et conservation. Déterminer ce qui a été copié, pourquoi, par qui, depuis quelle source et avec quelle approbation. Ne pas présumer qu’un fichier est fiable parce qu’il semble pertinent.

## Planifier la collecte et protéger l’intégrité

La procédure identifie source, méthode, outils, date et heure, opérateur, périmètre et actions pouvant modifier la source. Au besoin, employer une image forensique ou un export maîtrisé et consigner les vérifications d’intégrité. Une empreinte détecte des changements ultérieurs, mais ne prouve ni l’exactitude de la source ni l’autorisation de la collecte.

Utiliser des outils fiables et consigner leur version et paramètres pertinents. Les enquêteurs sont formés. Pour un spécialiste ou fournisseur, examiner instructions, accès, transfert et documentation. Vérifier l’accès de l’organisation aux dossiers et sa capacité d’en expliquer la provenance.

Éviter de modifier inutilement la preuve originale. Protéger source et copie de travail par des contrôles d’accès. Documenter exceptions, échecs et limites. Si l’exploitation exige une modification en direct, consigner motif, action, heure et données touchées. La gestion des preuves soutient enquête et continuité sûre.

## Maintenir la chaîne de possession et les accès

La chaîne de possession indique qui a recueilli, détenu, transféré, stocké, examiné ou libéré la preuve et à quel moment. Le formalisme dépend du but et des exigences. Vérifier l’identification unique, la protection et le lieu de stockage approuvé.

Le disque personnel pose des risques d’accès, chiffrement, logiciel malveillant, perte et copies non consignées. Vérifier son autorisation et sa sécurité, les accès d’autres personnes et l’existence actuelle de la copie. Préserver les preuves disponibles et signaler honnêtement les lacunes. Ne pas inventer une chaîne après coup.

Limiter et journaliser l’accès aux rôles autorisés. La conservation et la destruction suivent les calendriers approuvés et éventuels gels. Examiner les échanges avec juridique, RH, enquêteurs externes, autorités ou police selon le cas. Les responsables qualifiés déterminent les procédures juridiques et de divulgation.

## Examiner et analyser avec prudence

L’analyse répond à une question définie et utilise des méthodes reproductibles si possible. Consigner étapes, outils, filtres, hypothèses de fuseau et résultats. Distinguer preuves originales, notes d’analyste et artefacts dérivés. Expliquer limites et interprétations alternatives.

Le temps compte dans la corrélation entre appareils, plateformes et journaux. Déterminer fuseau, précision d’horloge, heure de collecte et transformations. Un écart horaire peut inverser la séquence. Corroborer plusieurs sources; une seule entrée ne prouve pas une action humaine.

Examiner intégrité, exhaustivité et contexte. Une capture montre une valeur affichée, mais pas forcément ses métadonnées. Un journal identifie un compte, pas toujours son utilisateur. La récupération de données supprimées peut être partielle. Expliquer les conclusions possibles et impossibles. Conserver les preuves contradictoires ou disculpatoires avec celles soutenant l’hypothèse.

| Pratique | Élément à examiner | Importance |
| --- | --- | --- |
| Autorité et périmètre | Approbation et plan | Évite une collecte excessive ou non autorisée |
| Dossier d’acquisition | Méthode, outil, opérateur, heure | Soutient reproductibilité et provenance |
| Intégrité | Empreinte ou validation | Aide à repérer des changements après collecte |
| Garde | Transferts et stockage | Retrace manipulation et accès |
| Notes d’analyse | Étapes, heures, limites | Permet la revue des conclusions |

## Évaluer politique, compétence et préparation

Examiner politiques, guides, formation, outils, stockage et spécialistes externes. Déterminer si le personnel sait quand préserver des preuves et quand escalader. Couvrir données fournisseur et infonuagiques, mobiles, terminaux et systèmes sous contrôle limité.

Les exercices testent collecte et garde dans des conditions réalistes. Examiner objectifs, participants, dossiers, constats et corrections. Une discussion valide des décisions mais ne prouve pas la bonne acquisition. Les exercices pratiques sont autorisés et évitent de compromettre preuves réelles ou services métier.

Évaluer la coordination entre réponse et analyse forensique. Les intervenants peuvent contenir une menace pendant que les spécialistes préservent les preuves. Les responsables métier ont besoin d’un état de service, tandis que juridique ou RH peuvent nécessiter des résultats contrôlés. Des frontières et communications claires préviennent pertes et divulgations inappropriées.

## Formuler une conclusion défendable

Pour le poste, identifier source disponible, copie, notes, historique d’accès et analyses réalisées. Déterminer quelles affirmations restent possibles. L’absence de chaîne documentée ne prouve pas une modification, mais affaiblit l’assurance sur la manipulation et l’intégrité.

Rapporter précisément la lacune et son effet sur la confiance. Recommander stockage approuvé, formulaires de collecte, contrôles d’intégrité, dossiers de garde et formation par rôle. Un exercice contrôlé vérifie ensuite collecte, transfert, accès et documentation d’analyse.

## Préserver le contexte entre systèmes

L’analyse croisée dépend d’identifiants et d’heures cohérents. Consigner système source, compte, appareil, fuseau, point de collecte et transformation pour chaque artefact. Si un export change de format ou supprime des métadonnées, garder l’original si autorisé et décrire la conversion. Les réviseurs distinguent ainsi preuve source et matériel produit par l’analyste.

Un réviseur doit relier une conclusion aux preuves et étapes précises. Demander à une autre personne qualifiée de reproduire une recherche importante ou vérifier des résultats. Documenter source inaccessible, limite d’outil ou période manquante. Les limites rendent la conclusion plus fiable en montrant où la confiance est forte ou bornée.

:::exam-lens Protéger la provenance de la collecte à la conclusion
Évaluer autorité, méthode, intégrité, garde, accès, analyse, compétences et limites. Une conclusion forensique ne vaut que par l’historique des preuves et méthodes qui l’appuient.
:::
