---
id: cisa-l-5A5
exam: cisa
lang: fr
title: Évaluer les contrôles de prévention des pertes de données
summary: Une analyste de paie envoie un tableur vers son courriel personnel pour travailler après les heures. Le tableau DLP
  ne signale rien, car le fichier a été exporté en image.
---
:::brief Scénario opérationnel
Une analyste de paie envoie un tableur vers son courriel personnel pour travailler après les heures. Le tableau DLP ne signale rien, car le fichier a été exporté en image. L’équipe de sécurité n’a pas vérifié si les règles couvrent les canaux et formats réellement utilisés.
:::

## Définir les informations à protéger

Les contrôles de prévention des pertes de données (DLP) aident à détecter, surveiller et restreindre le déplacement ou l’exposition inappropriés d’informations sensibles. Ils peuvent s’appliquer aux terminaux, réseaux, courriels, applications infonuagiques, stockages ou autres étapes. Le DLP n’est pas un seul paramètre produit. Son efficacité dépend de la classification, des règles, de la couverture, des utilisateurs, des exceptions et des réponses.

Commencer par les actifs informationnels et leur usage métier. Identifier les données sensibles, leur emplacement, leurs utilisateurs et les transferts permis. Les termes de classification ont un sens pratique et des responsables. Si les données de paie ne sont pas classifiées ou le sont de façon incohérente, la détection et l’application risquent d’être faibles.

Cartographier les flux légitimes avant d’évaluer les restrictions. La paie peut transmettre des fichiers à un fournisseur d’avantages, une banque, un auditeur ou une équipe interne approuvée. Définir canaux, destinataires, formats et conservation autorisés. Les contrôles réduisent les expositions sans empêcher le travail nécessaire. Un blocage large peut pousser les utilisateurs vers des contournements non surveillés.

## Examiner les politiques et la couverture

Revoir politiques DLP, méthodes de détection, mesures et responsabilités. Les règles peuvent utiliser motifs de contenu, étiquettes, activité de terminal, destination, contexte utilisateur ou combinaisons. Comprendre leur sélection et validation. Une règle détectant un échantillon peut manquer des données transformées, chiffrées, compressées, photographiées ou modifiées autrement.

Inventorier la couverture sur terminaux, courriels, Web, services infonuagiques, supports amovibles, impression et outils collaboratifs pertinents. Comparer à l’usage réel, aux dossiers réseau et applicatifs. Repérer les terminaux non gérés et canaux hors périmètre. L’image exportée montre la nécessité de tester des scénarios réels, pas seulement la présence d’un agent.

Déterminer les actions lorsqu’une règle se déclenche : blocage, avertissement, quarantaine, chiffrement, justification ou alerte. Confirmer l’adéquation au contexte et aux données. Un avertissement facilement ignoré peut sensibiliser sans empêcher un transfert très risqué. Un blocage peut interrompre un travail critique si les exceptions ne sont pas conçues et surveillées.

## Tester la détection et la réponse

Employer des scénarios autorisés avec des données et destinations représentatives. Définir avant l’essai la détection et l’action attendues. Inclure transferts légitimes, violations, correspondances proches, formats différents et cas limites. Protéger la production et obtenir les approbations requises. Consigner l’environnement et ses limites.

Suivre les alertes et incidents du déclenchement au triage, à l’enquête, à l’escalade, au confinement et à la clôture. Identifier qui interprète le contexte, contacte les utilisateurs et mobilise au besoin la confidentialité, le juridique, les RH ou les responsables métier. Un événement peut être accidentel, malveillant ou faux positif. La réponse préserve les preuves et traite équitablement les personnes conformément aux procédures.

Examiner les données d’événement : utilisateur, appareil, fichier ou classification, destination, règle, heure, action et motif si disponible. Confirmer la protection et la recherche des journaux. Tester si l’enquête peut reconstituer l’événement sans collecter des renseignements personnels sans rapport. Les responsables organisationnels appropriés examinent les obligations de confidentialité et de surveillance du personnel.

## Gérer les exceptions et flux métier

Une exception est approuvée pour un besoin, utilisateur ou groupe, type de données, destination et période précis. Examiner protections compensatoires et expiration. Les exceptions permanentes et larges peuvent neutraliser le contrôle. Comparer les exceptions aux paramètres et échantillonner des événements pour confirmer l’application prévue.

Un transfert de paie approuvé à la banque diffère de l’envoi du même fichier vers un compte personnel. Dans la mesure du possible, le contrôle distingue le contexte et soumet les cas ambigus à revue. Vérifier les solutions sûres, comme l’accès distant géré ou l’échange de fichiers approuvé. Les consignes expliquent la voie sûre et la demande de dérogation légitime.

Les règles évoluent avec les systèmes, formats, fournisseurs et flux métier. Examiner gouvernance des changements, tests, réglages et historique de version. De nombreux faux positifs épuisent les analystes. Des événements manqués révèlent des lacunes. Examiner les mesures avec des cas réels au lieu de supposer qu’une baisse d’alertes signifie un risque réduit.

| Preuve DLP | Test utile | Lacune possible |
| --- | --- | --- |
| Classification | Comparer les étiquettes aux échantillons | Identification incohérente des fichiers sensibles |
| Inventaire de canaux | Suivre les transferts courants | Applications non gérées hors surveillance |
| Configuration des règles | Tester des cas représentatifs | Contenu transformé non reconnu |
| Registre d’exceptions | Comparer approbation et application | Exceptions larges ou échues actives |
| Dossiers d’incident | Suivre les alertes jusqu’au traitement | Manque de contexte ou de revue responsable |

## Évaluer les résultats et l’assurance

Les mesures peuvent inclure violations confirmées, faux positifs, délai de réponse, âge des exceptions, couverture et récidive. Définir chaque indicateur et valider sa source. Un nombre élevé peut refléter meilleure détection, mauvais réglage ou activité modifiée. Un nombre faible indique une baisse du risque ou un angle mort.

Pour ce scénario, examiner l’export, la destination, les dossiers disponibles et le comportement de la règle. Tester ensuite un exemple d’image sûr et d’autres formats réalistes. Déterminer si la lacune vient de la couverture de canal, de l’identification du contenu ou d’une exception métier documentée. Ne pas attribuer une intention de divulgation sans preuve.

Rapporter si la couverture correspond aux risques et flux autorisés, si la détection et la réponse sont fiables et si les exceptions sont maîtrisées. Recommander des changements ciblés de classification, couverture, tests de règle, parcours utilisateur ou enquête. Le suivi reteste le scénario et confirme que l’équipe responsable reçoit assez de contexte pour agir.

## Distinguer une règle manquée de l’intention de l’utilisateur

L’enquête établit ce que la règle a détecté, l’action et le contexte disponible. Déterminer si le transfert répondait à un travail approuvé, à une erreur de destinataire ou à un contournement délibéré. Les conclusions et réponses diffèrent. Préserver les faits techniques et traiter les questions de personnel par les voies autorisées. Ne pas étendre la surveillance hors de son but approuvé.

Tester prévention et facilité d’usage. Si un flux de paie légitime est souvent bloqué, le personnel peut adopter des outils personnels. Demander une démonstration de la voie approuvée après les heures. Vérifier la revue des dérogations répétées et la capacité des responsables à régler rapidement les blocages sans créer d’exception permanente trop large.

## Valider les exceptions dans la pratique

Tester une exception approuvée avec l’utilisateur et la destination prévus, puis vérifier si le droit s’étend au-delà de l’approbation. Confirmer l’expiration ou la réévaluation périodique. Une dérogation étroite ne doit pas devenir une voie générale pour tous fichiers ou utilisateurs.

:::exam-lens Tester les vrais chemins des données
Évaluer classification, couverture des canaux, détection, application, exceptions, confidentialité et réponse. L’assurance DLP exige des scénarios réalistes reflétant le déplacement possible des renseignements sensibles.
:::
