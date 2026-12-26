---
id: aif-l-5.1b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-5.1
lang: fr
title: 'Ingénierie des données sécurisée, traçabilité des données et ancrage : provenance, confidentialité et maîtrise des hallucinations'
summary: Comment documenter l'origine des données d'IA (traçabilité, catalogage, citation des sources, Model Cards), les bonnes pratiques d'ingénierie
  des données sécurisée (qualité, technologies renforçant la confidentialité, contrôle d'accès, intégrité), et comment détecter les hallucinations
  et ancrer les sorties avec la RAG, la validation et les scores de confiance.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/glue/latest/dg/catalog-and-crawler.html
  title: AWS Glue Data Catalog
  checked: 2026-11-24
  expect:
  - data catalog
- url: https://docs.aws.amazon.com/lake-formation/latest/dg/what-is-lake-formation.html
  title: What is AWS Lake Formation?
  checked: 2026-11-24
  expect:
  - lake formation
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-cards.html
  title: Amazon SageMaker Model Cards
  checked: 2026-11-24
  expect:
  - model cards
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-contextual-grounding-check.html
  title: Contextual grounding check (Amazon Bedrock Guardrails)
  checked: 2026-11-24
  expect:
  - contextual grounding
  - grounding score
- url: https://docs.aws.amazon.com/comprehend/latest/dg/how-pii.html
  title: Detecting PII entities (Amazon Comprehend)
  checked: 2026-11-24
  expect:
  - pii
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain5.html
  title: AIF-C01 exam guide, Domain 5 (AWS)
  checked: 2026-11-24
  expect:
  - data lineage
  - confidence scoring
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
L'assistant de recherche interne d'un laboratoire pharmaceutique répond aux questions des scientifiques à partir de rapports d'études et d'articles publiés. Un auditeur préparant une inspection réglementaire pose trois questions auxquelles l'équipe ne sait pas répondre : "À partir de quels documents la base de connaissances de ce modèle a-t-elle été construite, et qui les a approuvés ? Comment savez-vous que personne n'a modifié un rapport d'étude après approbation ? Et lorsque l'assistant donne une valeur de dosage, comment savez-vous qu'elle n'est pas inventée ?" La responsable de la plateforme de données dispose d'un mois pour mettre en place les contrôles de provenance, de protection des données et d'ancrage.
:::

## Ce qu'il faut savoir

### Citation des sources et documentation de l'origine des données

- La **traçabilité des données (data lineage)** enregistre d'où proviennent les données, chaque transformation appliquée et où elles ont été envoyées : rapport d'étude brut vers texte analysé, segments, embeddings et base de connaissances. La traçabilité permet de remonter d'une réponse jusqu'à sa source et d'identifier tout ce qui est affecté si une source s'avère erronée.
- Le **catalogage des données (data cataloging)** tient un inventaire des jeux de données avec leur schéma, propriétaire, classification et emplacement. **AWS Glue Data Catalog** stocke les métadonnées des données situées dans Amazon S3 et d'autres magasins ; **AWS Lake Formation** ajoute par-dessus des autorisations centralisées et granulaires.
- La **citation des sources** dans les réponses RAG indique quels documents et passages étayent chaque affirmation, afin que les utilisateurs puissent vérifier. Amazon Bedrock Knowledge Bases renvoie des citations avec les réponses générées.
- **Amazon SageMaker Model Cards** documente les sources de données d'entraînement d'un modèle, son usage prévu et son évaluation, reliant ainsi le modèle à sa traçabilité de données.

### Bonnes pratiques d'ingénierie des données sécurisée

- **Évaluer la qualité des données** : vérifier l'exhaustivité, l'exactitude, les doublons et la fraîcheur avant d'utiliser les données pour l'entraînement ou la récupération. Des données médiocres produisent des sorties médiocres et parfois dangereuses.
- **Technologies renforçant la confidentialité (privacy-enhancing technologies)** : réduire l'exposition des données personnelles tout en conservant l'utilité des données. Parmi les exemples figurent le masquage ou la biffure des PII (Amazon Comprehend peut détecter les entités PII ; Amazon Macie repère les données sensibles dans S3), la tokenisation ou pseudonymisation, l'agrégation et la confidentialité différentielle (differential privacy).
- **Contrôle d'accès aux données** : moindre privilège sur les buckets, catalogues et magasins vectoriels ; rôles distincts pour l'ingestion, l'entraînement et l'interrogation ; autorisations granulaires avec Lake Formation.
- **Intégrité des données** : garantir que les données ne sont pas modifiées sans détection. Utilisez le versioning, des sommes de contrôle ou empreintes (hashes) enregistrées lors de l'approbation, un stockage en écriture unique lorsque requis (comme S3 Object Lock) et des journaux d'audit des modifications.

### Détection des hallucinations et ancrage

Une **hallucination** est une sortie fluide qui n'est pas étayée par les faits ni par les sources. Techniques pour les réduire et les détecter :

| Technique | Comment cela fonctionne |
|---|---|
| Ancrage RAG | Récupérer des passages fiables et donner pour instruction au modèle de répondre uniquement à partir d'eux, avec citations |
| Vérification d'ancrage contextuel (Bedrock Guardrails) | Attribue à chaque réponse un score d'ancrage (étayée par la source) et de pertinence (répond à la requête) ; les réponses sous vos seuils sont bloquées ou signalées |
| Vérifications Automated Reasoning (Bedrock Guardrails) | Valide les réponses par rapport à un ensemble de règles logiques et signale les affirmations non étayées |
| Validation des sorties | Du code vérifie la réponse : les chiffres correspondent à la source, les champs requis existent, le format est valide |
| Score de confiance | Utiliser des scores (scores d'ancrage, scores de similarité de récupération) pour décider s'il faut répondre, ajouter un avertissement ou transmettre à un humain |
| Revue humaine | Des experts vérifient les réponses à haut risque avant utilisation |

Les seuils d'ancrage contextuel vont de 0 à 0.99. Un seuil plus élevé bloque davantage de contenu non ancré mais peut aussi bloquer certaines réponses acceptables ; calibrez-le donc sur des exemples réels.

### Qui est responsable de chaque contrôle

Les contrôles de provenance et d'ancrage échouent lorsque personne n'en est responsable. Désignez un responsable pour chacun : l'équipe AQ détient l'approbation des documents et le registre d'approbation, l'équipe plateforme de données gère le catalogue, les paramètres Object Lock et les vérifications d'empreintes, l'équipe sécurité suit les constats Macie et les revues d'accès, et l'équipe applicative règle les seuils de garde-fou et le validateur de sorties. Chaque responsable signale les exceptions selon un calendrier fixe, par exemple un bilan hebdomadaire des fichiers mis en quarantaine, des incohérences d'empreintes et des réponses bloquées. Les réponses bloquées méritent d'être lues : un pic peut révéler un document manquant, un mauvais réglage de découpage ou un nouveau type de question que le corpus ne couvre pas.

## Comment cela fonctionne en pratique

La responsable de la plateforme de données met en œuvre les contrôles.

```text
Assistant de recherche : contrôles de provenance et d'ancrage (AUD-512)

Traçabilité et catalogue
  s3://rd-approved-docs/ : uniquement des documents approuvés par l'AQ
  Chaque document : fichier métadonnées (doc_id, study_id, version, approver, approved_date, sha256)
  Table Glue Data Catalog "approved_docs" liste tous les fichiers avec propriétaire et classification
  Lake Formation : les scientifiques lisent le catalogue ; seul le rôle AQ écrit dans le préfixe approuvé
  La Model Card de l'assistant liste la base de connaissances, les sources de données et la fréquence de synchro

Intégrité
  S3 Versioning + Object Lock (mode conformité) sur le préfixe approuvé
  Tâche nocturne recalculant sha256 et comparant au registre d'approbation -> alerte si écart

Confidentialité
  Données au niveau patient exclues du corpus ; analyse Macie à chaque nouvel envoi
  Détection PII Comprehend sur le texte analysé ; toute détection -> quarantaine pour revue

Ancrage
  Bedrock Knowledge Base avec citations (doc_id, version, page)
  Ancrage contextuel Guardrail : seuil d'ancrage 0.85, pertinence 0.7
  Validateur de sortie : chaque nombre dans la réponse doit figurer dans un segment cité
  Si l'ancrage échoue ou aucune source trouvée -> "Aucune source approuvée ne répond à cette question."
```

### Ce que voit l'auditeur pour une réponse

```text
Question : dose quotidienne maximale testée dans l'étude RX-221 phase II ?
Réponse :  La dose quotidienne la plus élevée testée est la valeur du tableau 4 du
           rapport RX-221 phase II (version 3), page 37. [doc RX221-P2-CSR v3, p.37]
Score d'ancrage 0.94, pertinence 0.91 -> validé
Validateur : nombre trouvé dans le segment cité -> validé
Traçabilité : RX221-P2-CSR v3, approuvé par AQ le 2026-05-02, sha256 conforme au registre
```

Les trois questions de l'auditeur disposent désormais de preuves : le catalogue et la Model Card montrent quels documents ont été utilisés et qui les a approuvés ; Object Lock et les vérifications d'empreinte prouvent que les documents n'ont pas été altérés ; les citations, les scores d'ancrage et le validateur démontrent que la valeur provient de la source approuvée.

### Analyse guidée de la provenance d’une réponse sur une dose

Une fiche de réponse utile relie la question de l’utilisateur à la source approuvée exacte, et pas seulement au nom d’une base de connaissances. Un scientifique doit pouvoir voir quel rapport et quelle version étayent une affirmation, tandis que l’équipe de la plateforme peut suivre le rapport au fil de l’analyse, du découpage en fragments, de la création des représentations vectorielles, de l’indexation et de la recherche. Conservez un identifiant de document et une version stables dans les métadonnées afin qu’une citation reste identifiable après un nouvel envoi. Consignez avec la source le responsable approbateur, la date, la classification et la référence d’intégrité. Si une source est remplacée, le processus doit indiquer quand la nouvelle version a été ajoutée à l’index et quand l’ancienne version a cessé d’être admissible à la recherche.

Les contrôles d’ingénierie des données protègent à la fois la recherche scientifique et la vie privée. Vérifiez le type de document, les champs obligatoires, les doublons et l’actualité avant l’ingestion. Séparez le fichier brut approuvé du texte dérivé et des représentations vectorielles afin qu’un réviseur puisse reproduire le cheminement de traitement. Limitez les droits d’écriture au préfixe approuvé et accordez aux rôles de recherche uniquement les droits de lecture nécessaires. Si des rapports contiennent des données individuelles de patients qui ne relèvent pas du corpus prévu pour l’assistant, mettez-les en quarantaine ou excluez-les avant l’indexation. Une entrée du catalogue de données doit préciser le responsable, la classification, l’emplacement et l’usage autorisé. Les empreintes et le stockage immuable peuvent aider à détecter une modification non approuvée, mais une empreinte identique prouve l’égalité avec le fichier consigné, et non l’exactitude scientifique de la source.

L’ancrage repose sur une chaîne de vérifications. La recherche doit renvoyer des passages fiables accompagnés de références aux sources. Une vérification de l’ancrage contextuel peut comparer une réponse à ces passages, tandis qu’un validateur de sortie peut vérifier le format requis et si une affirmation numérique apparaît dans un fragment cité. Ces vérifications couvrent des modes de défaillance différents. Un score de similarité élevé ne prouve pas que la bonne version du document a été trouvée, et la présence d’un nombre dans un passage ne prouve pas que ce passage étaye la phrase qui l’entoure. La vérification humaine reste importante pour les réponses à risque élevé, surtout si la source est ambiguë ou si une valeur peut être prise pour une recommandation.

Les seuils doivent être réglés à partir d’exemples réels dont l’équipe applicative est responsable. Pour chaque question représentative, consignez la source attendue, la réponse acceptable, la citation, le score d’ancrage, le score de pertinence, le résultat de validation et la nécessité d’une vérification humaine. Incluez les cas sans source, les versions obsolètes, les documents contradictoires, les valeurs mal formées et les formulations qui ressemblent à une réponse sans être étayées. Un seuil bas peut laisser passer des réponses faiblement ancrées ; un seuil très élevé peut bloquer des réponses acceptables. Le système doit indiquer clairement que les éléments probants approuvés sont indisponibles, plutôt que de combler la lacune à partir de la mémoire du modèle.

Considérez les réponses bloquées comme des éléments probants opérationnels. Une hausse du taux de blocage peut indiquer que des sources manquent, que des fragments sont mal formés, que les permissions écartent les bons éléments ou que les utilisateurs posent un nouveau type de question. Désignez des responsables pour examiner ces tendances et publiez à intervalles définis un résumé des exceptions. Conservez la question et les métadonnées de diagnostic nécessaires, tout en réduisant au minimum le contenu sensible des requêtes dans les journaux. Les équipes de la plateforme de données, de la sécurité, de l’assurance qualité et de l’application doivent chacune savoir quel contrôle elles maintiennent et comment faire remonter un échec.

Une fiche de modèle complète la traçabilité des sources, mais ne la remplace pas. Elle peut préciser la base de connaissances, les types de sources de données, l’usage prévu, les résultats d’évaluation et les limites connues. Le catalogue et les fiches documentaires identifient les fichiers et les responsables réels. Reliez ces fiches par des identifiants stables et rendez visible le calendrier de synchronisation. Lorsqu’un rapport est retiré ou corrigé, le responsable doit pouvoir repérer les fragments indexés et les réponses antérieures susceptibles d’être concernés. Un journal des modifications et un processus de réindexation reproductible permettent à l’équipe de déterminer l’étendue des effets et de vérifier que seul le contenu corrigé est admissible.

:::predict Un scientifique demande une valeur de dose. Le score d’ancrage de la réponse est de 0.89, au-dessus du seuil configuré de 0.85, mais la vérification d’intégrité du rapport d’étude cité ne correspond pas à sa fiche d’approbation. L’assistant doit-il afficher la réponse ?
Non. Un score d’ancrage suffisant ne prouve pas que la source citée est le rapport approuvé et inchangé. Mettez la source non concordante en quarantaine ou retirez-la de la recherche, conservez les éléments attestant l’écart et demandez au responsable du document de vérifier la version approuvée avant une nouvelle ingestion. L’assistant doit retenir la valeur jusqu’à ce qu’il puisse citer une source admissible et réussir les vérifications d’intégrité et de sortie. Consignez la décision et retestez la réponse à partir de la version corrigée.
:::

```oca-lab
{
  "id": "aif-c01-provenance-grounding-review",
  "type": "branch",
  "title": "Vérifier l’intégrité de la source et l’appui de l’affirmation",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "L’assistant cite le rapport d’étude v2 pour répondre sur une dose, mais le catalogue indique que v2 a été retiré et que v3 est approuvé. Que doit faire le responsable des données ?",
      "choices": [
        {
          "label": "Retenir la réponse, conserver les éléments attestant l’écart de version et ne rendre le rapport approuvé admissible qu’après une synchronisation vérifiée.",
          "verdict": "best",
          "outcome": "L’assistant cesse de s’appuyer sur une source retirée pendant que le responsable répare et vérifie la version indexée.",
          "explain": "Une citation vers un rapport retiré ne constitue pas un chemin de preuve approuvé. Confirmez la fiche du document, retirez ou mettez en quarantaine l’ancienne version, synchronisez la source approuvée et retestez avant de présenter l’affirmation.",
          "next": "second"
        },
        {
          "label": "Conserver la réponse, car la citation est présente et le score d’ancrage est suffisant.",
          "verdict": "avoid",
          "outcome": "La réponse continue de s’appuyer sur une source qui n’est plus approuvée.",
          "explain": "Un score et une citation ne prévalent pas sur l’état du catalogue ni sur le contrôle d’intégrité de la source. Confirmez la version admissible avant d’autoriser sa recherche."
        }
      ]
    },
    "second": {
      "prompt": "Après l’indexation de la version approuvée, un nombre apparaît dans le passage cité, mais le texte autour décrit une autre condition d’étude. Quelle vérification doit déterminer si la réponse peut être diffusée ?",
      "choices": [
        {
          "label": "La diffuser, car le validateur de sortie a trouvé le nombre dans le passage.",
          "verdict": "avoid",
          "outcome": "Un nombre concordant peut tout de même être associé à la mauvaise condition ou à la mauvaise affirmation.",
          "explain": "La présence d’une valeur relève d’une vérification de format ou de preuve, et ne prouve pas que le passage étaye la phrase. Examinez le contexte environnant et la source clinique applicable."
        },
        {
          "label": "Vérifiez que le contexte cité étaye l’affirmation exacte et soumettez la réponse à risque élevé à une vérification humaine qualifiée si elle reste ambiguë.",
          "verdict": "best",
          "outcome": "Le sens et le contexte de la réponse sont évalués avant qu’elle puisse avoir une incidence sur le travail scientifique.",
          "explain": "L’ancrage et la validation de sortie couvrent des modes de défaillance différents. Un réviseur qualifié doit lever l’ambiguïté au lieu de considérer qu’un nombre concordant suffit à étayer l’affirmation."
        }
      ]
    }
  }
}
```

:::warning Pièges courants
- **Aucune traçabilité de la réponse vers la source.** Sans elle, vous ne pouvez ni prouver l'origine d'un fait ni corriger toutes les sorties concernées.
- **Supposer que la RAG supprime les hallucinations.** Elle les réduit ; ajoutez des vérifications d'ancrage et de la validation.
- **Régler les seuils d'ancrage sans tests.** Trop bas, des erreurs passent ; trop haut, de bonnes réponses sont bloquées.
- **Copier des données sensibles dans des jeux d'entraînement "temporairement".** Appliquez le masquage et le contrôle d'accès avant que les données ne quittent leur magasin gouverné.
- **Documents sources modifiables.** Si des documents approuvés peuvent changer silencieusement, chaque réponse construite dessus devient douteuse.
:::

:::exam-lens Points clés de l'examen
- Décrire la traçabilité des données, le catalogage des données, la citation des sources et les Model Cards pour documenter l'origine des données.
- Appliquer les pratiques d'ingénierie des données sécurisée : contrôles de qualité, technologies renforçant la confidentialité, contrôle d'accès et intégrité.
- Expliquer la détection des hallucinations et l'ancrage : ancrage RAG, vérifications d'ancrage contextuel, validation des sorties et scores de confiance.
:::

## Résumé

- La traçabilité et les catalogues montrent d'où proviennent les données d'IA et comment elles ont été transformées.
- Les citations et les Model Cards permettent aux utilisateurs et aux auditeurs de relier les réponses et les modèles aux sources.
- L'ingénierie des données sécurisée couvre la qualité, les technologies renforçant la confidentialité, l'accès au moindre privilège et l'intégrité.
- L'ancrage RAG, les scores d'ancrage, la validation et la revue humaine réduisent et interceptent les hallucinations.
- Calibrez les seuils d'ancrage sur des exemples réels et acheminez les réponses à faible confiance vers des personnes.
