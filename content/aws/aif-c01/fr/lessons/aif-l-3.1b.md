---
id: aif-l-3.1b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-3.1
lang: fr
title: Génération augmentée par récupération (RAG) et magasins vectoriels sur AWS
summary: Comment la RAG ancre un modèle de fondation dans vos propres documents, comment Amazon Bedrock Knowledge Bases exécute le pipeline et
  quelles bases de données AWS stockent les embeddings (OpenSearch Service, Aurora et RDS for PostgreSQL avec pgvector, Neptune Analytics, S3
  Vectors).
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base.html
  title: Amazon Bedrock Knowledge Bases
  checked: 2026-11-24
  expect:
  - knowledge bases
  - retrieval augmented generation
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-setup.html
  title: Prerequisites for using a vector store you created for a knowledge base (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - neptune analytics
  - amazon s3 vectors
  - aurora
- url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/knn.html
  title: k-NN search (Amazon OpenSearch Service)
  checked: 2026-11-24
  expect:
  - vector
- url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/AuroraPostgreSQL.VectorDB.html
  title: Aurora PostgreSQL as a vector database (pgvector)
  checked: 2026-11-24
  expect:
  - pgvector
- url: https://docs.aws.amazon.com/neptune-analytics/latest/userguide/vector-index.html
  title: Vector indexing in Neptune Analytics
  checked: 2026-11-24
  expect:
  - vector search index
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-chunking.html
  title: How content chunking works for knowledge bases (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - chunking
  - semantic chunking
  - hierarchical chunking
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
Les ingénieurs de terrain d'une entreprise industrielle appellent le centre d'assistance des dizaines de fois par jour pour poser des questions telles que "quel est le couple de serrage des boulons M12 sur la pompe modèle P-400 ?". Les réponses figurent dans 9 000 manuels de maintenance PDF, bulletins techniques et feuilles de calcul stockés dans Amazon S3. Un chatbot pilote utilisant uniquement un modèle de fondation fournissait des valeurs de couple plausibles mais erronées, car le modèle n'avait jamais vu ces manuels. Le directeur de la maintenance ouvre un ticket de projet : "Les réponses doivent provenir de nos documents, indiquer le document source et rester à jour lorsque l'ingénierie publie un nouveau bulletin."
:::

## Ce qu'il faut savoir

### Qu'est-ce que la RAG ?

La **Retrieval Augmented Generation (RAG)** (génération augmentée par récupération) associe la recherche à la génération. Lorsqu'un utilisateur pose une question, le système **récupère** d'abord les passages les plus pertinents dans vos propres données, puis **augmente** le prompt avec ces passages, et le modèle **génère** une réponse à partir de ceux-ci. Les poids du modèle ne changent pas. Ses connaissances proviennent du texte récupéré au moment de la requête.

La RAG résout trois problèmes à la fois :

- **Connaissances privées** : le modèle peut répondre à partir de documents sur lesquels il n'a jamais été entraîné.
- **Fraîcheur** : mettez à jour les documents et la réponse suivante reflète le changement, sans réentraînement.
- **Traçabilité** : la réponse peut citer les passages sources, afin que les utilisateurs puissent vérifier.

Elle réduit également les hallucinations, car le modèle reçoit l'instruction de répondre uniquement à partir du texte fourni, même si elle ne les supprime pas complètement.

### Le pipeline RAG

**Ingestion (effectuée à l'avance, répétée en cas de modification) :**

1. Lire les documents depuis une source de données, telle qu'un bucket S3.
2. Les **analyser (parser)** en texte (PDF, Word, HTML, tableaux).
3. **Découper (chunker)** le texte en passages.
4. Créer un **embedding** pour chaque segment (chunk) à l'aide d'un modèle d'embeddings.
5. Stocker les vecteurs, le texte du segment et les métadonnées dans un **magasin vectoriel (vector store)**.

**Requête (à chaque demande) :**

1. Convertir la question de l'utilisateur en embedding avec le même modèle d'embeddings.
2. Rechercher dans le magasin vectoriel les segments les plus proches du vecteur de la question (souvent en combinant avec une recherche par mots-clés, appelée recherche hybride).
3. Filtrer éventuellement selon les métadonnées, comme le modèle de produit ou la date du document.
4. Placer les meilleurs segments dans le prompt avec pour instruction de répondre uniquement à partir de ceux-ci.
5. Le FM génère la réponse, avec des citations vers les segments.

### Amazon Bedrock Knowledge Bases

**Amazon Bedrock Knowledge Bases** est un service RAG géré. Vous l'orientez vers une source de données, choisissez un modèle d'embeddings et un magasin vectoriel, et il gère l'analyse, le découpage, la génération d'embeddings, le stockage et la récupération. Les applications l'appellent pour récupérer uniquement les segments, ou pour récupérer et générer une réponse avec citations en un seul appel. Les stratégies de découpage incluent le découpage à taille fixe, hiérarchique et sémantique, ou l'absence de découpage lorsque chaque fichier constitue déjà un passage unique. Les applications métier incluent les centres d'assistance internes, les assistants RH et de conformité, le libre-service client et la recherche dans les contrats ou travaux de recherche.

### Magasins vectoriels sur AWS

| Magasin | Ce que c'est | Raison typique de le choisir |
|---|---|---|
| Amazon OpenSearch Service et OpenSearch Serverless | Moteur de recherche avec recherche vectorielle k-NN et recherche plein texte | Recherche hybride par mots-clés et vecteurs à grande échelle ; Knowledge Bases peut créer l'index pour vous |
| Amazon Aurora PostgreSQL | Base de données relationnelle avec l'extension pgvector | Conserver les vecteurs à côté des données relationnelles et SQL ; équipe utilisant déjà PostgreSQL |
| Amazon RDS for PostgreSQL | PostgreSQL géré prenant également en charge pgvector | Même approche qu'Aurora sur RDS standard |
| Amazon Neptune Analytics | Moteur d'analytique de graphes doté d'un index de recherche vectorielle | Les relations comptent (GraphRAG) : pièces, assemblages, fournisseurs |
| Amazon S3 Vectors | Buckets et index vectoriels dans Amazon S3 | Grands ensembles de vecteurs avec requêtes peu fréquentes à faible coût |

Bedrock Knowledge Bases prend également en charge certains magasins tiers tels que Pinecone, Redis Enterprise Cloud et MongoDB Atlas.

Quelques éléments importants issus de la documentation AWS : la dimension vectorielle du magasin doit correspondre au modèle d'embeddings (par exemple 1 024 pour certains modèles d'embeddings de texte), un graphe Neptune Analytics ne peut avoir qu'un seul index vectoriel qui doit être créé avec le graphe, et S3 Vectors vise un stockage économique lorsque les requêtes ne sont pas constantes.

### Comparaison entre RAG et fine-tuning

| Critère | RAG | Fine-tuning |
|---|---|---|
| Le modèle change-t-il ? | Non | Oui, les poids sont mis à jour |
| Mises à jour des connaissances | Resynchroniser les documents | Réentraîner |
| Citations des sources | Naturelles | Non disponibles |
| Coût principal | Embeddings, magasin vectoriel, prompts plus longs | Tâches d'entraînement, stockage du modèle, hébergement |
| Idéal pour | Faits évolutifs, documents privés | Style, format, comportement lié à une tâche |

## Comment cela fonctionne en pratique

L'équipe cloud crée l'assistant pour manuels de maintenance avec Bedrock Knowledge Bases.

```text
Base de connaissances : field-service-kb (changement CHG-6120)

Source de données   s3://svc-manuals-prod/ (manuels PDF, bulletins, fiches techniques)
Fichiers métadonnées un par document : product_model, doc_type, published_date
Analyse (Parsing)   parseur de modèle de fondation pour les tableaux des fiches techniques
Découpage           hiérarchique (sections parentes avec segments enfants plus petits)
Embeddings          modèle d'embeddings texte, 1 024 dimensions
Magasin vectoriel   collection vectorielle OpenSearch Serverless (création rapide)
Synchronisation     nocturne, et à la demande lors de la publication d'un bulletin
Récupération        recherche hybride, 6 meilleurs segments, filtre product_model = sélection
Génération          FM avec instruction : répondre uniquement depuis les sources, citer document
                    et page, indiquer "non trouvé dans les manuels" si absent des sources
Accès               rôle IAM pour l'application ; bucket S3 privé ; chiffrement KMS
```

### Exemple de requête

```text
Question :   couple de serrage des boulons M12 sur la pompe P-400 ?
Filtre :     product_model = P-400
Récupéré :   P-400 Service Manual rev 7, section 5.3 (table 5-2)
             Bulletin SB-2026-14 (remplace table 5-2 pour numéro de série >= 40000)
Réponse :    Pour les numéros de série inférieurs à 40000, utilisez la valeur du
             tableau 5-2 du manuel P-400 Service Manual rev 7. À partir du numéro
             de série 40000, le bulletin SB-2026-14 fournit une valeur mise à jour.
             Quel est le numéro de série de la pompe ?
Sources :    [manual rev 7 p.88] [SB-2026-14 p.1]
```

Le modèle a trouvé à la fois le manuel et le bulletin le plus récent, et a demandé le numéro de série au lieu de deviner. C'est exactement le comportement souhaité par le directeur.

### Choisir le magasin vectoriel

L'équipe a choisi OpenSearch Serverless parce que la recherche hybride facilite la correspondance de références de pièces comme "M12" que les embeddings seuls peuvent moins bien retrouver, et parce que Knowledge Bases peut créer l'index vectoriel automatiquement. L'équipe fiabilité souhaite ensuite poser des questions du type "quelles pompes partagent ce joint avec le modèle défaillant ?". Pour cette question relationnelle, elle prévoit une deuxième base de connaissances sur Neptune Analytics.

:::predict Sur quels éléments l’assistance doit-elle s’appuyer si le manuel et un bulletin plus récent se contredisent pour un P-400 ?
Les extraits récupérés indiquent le modèle du produit, la révision du manuel, l’identifiant du bulletin et la plage de numéros de série concernée. Demandez le numéro de série de la pompe avant d’indiquer une valeur de couple. S’il est inférieur à 40000, citez le tableau du manuel ; s’il est égal ou supérieur à 40000, citez le bulletin. Si la récupération omet l’une des sources ou ne permet pas d’établir la plage, indiquez que les extraits disponibles ne permettent pas d’établir la réponse et transmettez le ticket pour vérification de la source. Cette décision s’appuie sur les métadonnées et le texte récupérés, et non sur la mémoire générale d’un modèle. Une citation n’est utile que si elle étaye la valeur indiquée et concerne exactement cette variante de l’équipement. L’opérateur doit aussi confirmer dans l’enregistrement de synchronisation de la base de connaissances que le document est à jour avant de s’y fier pour une intervention sur le terrain.
:::

:::warning Pièges courants
- **Attendre de la RAG qu'elle modifie le modèle.** La RAG ajoute du contexte au moment de la requête ; les poids du modèle restent inchangés.
- **Dimensions d'embeddings incompatibles.** La dimension de l'index vectoriel doit correspondre au modèle d'embeddings, sinon l'ingestion échoue.
- **Segments trop grands ou trop petits.** Des segments immenses diluent la pertinence et consomment des jetons ; des segments minuscules perdent le contexte. Testez la stratégie.
- **Absence d'instruction "Je ne sais pas".** Sans elle, le modèle risque de combler les lacunes par des suppositions lorsque la récupération ne trouve rien.
- **Oubli du contrôle d'accès.** Une base de connaissances peut exposer chaque document indexé. N'indexez que ce que les utilisateurs ont le droit de voir, ou filtrez par métadonnées.
:::

:::exam-lens Points clés de l'examen
- Définir la RAG et expliquer comment elle ancre les réponses dans les données de l'entreprise.
- Décrire Amazon Bedrock Knowledge Bases et ses usages métier.
- Identifier les magasins vectoriels AWS : OpenSearch Service, Aurora et RDS for PostgreSQL (pgvector), Neptune Analytics, ainsi que les autres options prises en charge par Knowledge Bases.
- Comparer la RAG au fine-tuning en matière de fraîcheur, de citations et de coût.
:::

## Résumé

- La RAG récupère des passages pertinents, les ajoute au prompt, et le modèle répond à partir de ceux-ci.
- L'ingestion analyse, découpe, génère les embeddings et stocke les documents ; les requêtes convertissent la question en embedding et recherchent par similarité.
- Bedrock Knowledge Bases gère l'ensemble du pipeline RAG et renvoie des citations.
- OpenSearch, Aurora ou RDS avec pgvector, Neptune Analytics et S3 Vectors peuvent stocker des embeddings.
- Utilisez la RAG pour des connaissances évolutives ou privées ; utilisez le fine-tuning pour le comportement.
