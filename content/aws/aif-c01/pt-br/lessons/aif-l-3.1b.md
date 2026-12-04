---
id: aif-l-3.1b
exam: aif-c01
lang: pt-br
title: "Retrieval Augmented Generation e bancos vetoriais na AWS"
summary: "Como o RAG fundamenta um modelo de fundação nos seus próprios documentos, como o Amazon Bedrock Knowledge Bases executa o pipeline, e quais bancos de dados da AWS armazenam embeddings (OpenSearch Service, Aurora e RDS for PostgreSQL com pgvector, Neptune Analytics, S3 Vectors)."
---

## Cenário

As equipes de campo de uma empresa industrial telefonam para a central de ajuda dezenas de vezes por dia com perguntas como "qual torque para os parafusos M12 da bomba modelo P-400?". As respostas estão em 9.000 manuais de serviço em PDF, boletins e planilhas guardados no Amazon S3. Um chatbot piloto que usava um modelo de fundação sozinho deu valores de torque confiantes, mas errados, porque o modelo nunca tinha visto os manuais. O diretor de serviços abre um chamado de projeto: "As respostas precisam vir dos nossos documentos, mostrar de qual documento vieram e continuar atuais quando a engenharia publicar um novo boletim."

## O que você precisa saber

### O que é RAG

O **Retrieval Augmented Generation (RAG)** combina busca com geração. Quando um usuário faz uma pergunta, o sistema primeiro **recupera** os trechos mais relevantes dos seus próprios dados, depois **aumenta** o prompt com esses trechos, e o modelo **gera** uma resposta com base neles. Os pesos do modelo não mudam. O conhecimento dele vem do texto recuperado no momento da solicitação.

O RAG resolve três problemas ao mesmo tempo:

- **Conhecimento privado**: o modelo pode responder a partir de documentos com os quais nunca foi treinado.
- **Atualidade**: atualize os documentos e a próxima resposta reflete a mudança, sem retreinamento.
- **Rastreabilidade**: a resposta pode citar os trechos de origem, para que o usuário possa conferir.

Ele também reduz alucinações, porque o modelo é instruído a responder a partir do texto fornecido, embora não as elimine por completo.

### O pipeline do RAG

**Ingestão (feita antecipadamente, repetida quando algo muda):**

1. Ler os documentos de uma fonte de dados, como um bucket do S3.
2. **Analisar** (parsear) os documentos e convertê-los em texto (PDF, Word, HTML, tabelas).
3. **Fragmentar** o texto em trechos.
4. Criar um **embedding** para cada fragmento com um modelo de embeddings.
5. Armazenar os vetores, o texto dos fragmentos e os metadados em um **banco vetorial**.

**Consulta (em cada solicitação):**

1. Gerar o embedding da pergunta do usuário com o mesmo modelo de embeddings.
2. Pesquisar no banco vetorial os fragmentos mais próximos do vetor da pergunta (muitas vezes combinado com busca por palavras-chave, chamada de busca híbrida).
3. Opcionalmente filtrar por metadados, como modelo do produto ou data do documento.
4. Colocar os melhores fragmentos no prompt, com instruções para responder somente a partir deles.
5. O FM gera a resposta, com citações dos fragmentos.

### Amazon Bedrock Knowledge Bases

O **Amazon Bedrock Knowledge Bases** é um serviço gerenciado de RAG. Você aponta para uma fonte de dados, escolhe um modelo de embeddings e um banco vetorial, e ele cuida da análise, fragmentação, geração de embeddings, armazenamento e recuperação. As aplicações o chamam para recuperar apenas os fragmentos, ou para recuperar e gerar uma resposta com citações em uma única chamada. As estratégias de fragmentação incluem tamanho fixo, hierárquica e semântica, ou nenhuma fragmentação quando cada arquivo já é um único trecho. Aplicações de negócio incluem centrais de ajuda internas, assistentes de políticas e RH, autoatendimento de clientes e busca em contratos ou pesquisas.

### Bancos vetoriais na AWS

| Armazenamento | O que é | Motivo típico para escolher |
|---|---|---|
| Amazon OpenSearch Service e OpenSearch Serverless | Mecanismo de busca com busca vetorial k-NN mais busca de texto completo | Busca híbrida, por palavra-chave e vetorial, em escala; o Knowledge Bases pode criar o índice para você |
| Amazon Aurora PostgreSQL | Banco relacional com a extensão pgvector | Manter os vetores junto aos dados relacionais e ao SQL; a equipe já usa PostgreSQL |
| Amazon RDS for PostgreSQL | PostgreSQL gerenciado que também suporta pgvector | A mesma ideia do Aurora, no RDS padrão |
| Amazon Neptune Analytics | Mecanismo de análise de grafos com um índice de busca vetorial | Relações importam (GraphRAG): peças, conjuntos montados, fornecedores |
| Amazon S3 Vectors | Buckets e índices vetoriais no Amazon S3 | Grandes conjuntos de vetores com consultas pouco frequentes e a baixo custo |

O Bedrock Knowledge Bases também oferece suporte a alguns armazenamentos de terceiros, como Pinecone, Redis Enterprise Cloud e MongoDB Atlas.

Alguns fatos úteis da documentação da AWS: a dimensão dos vetores do armazenamento precisa coincidir com a do modelo de embeddings (por exemplo, 1.024 para alguns modelos de embeddings de texto), um grafo do Neptune Analytics pode ter apenas um índice vetorial e ele precisa ser criado junto com o grafo, e o S3 Vectors é voltado ao armazenamento de baixo custo quando as consultas não são constantes.

### RAG comparado com fine-tuning

| Pergunta | RAG | Fine-tuning |
|---|---|---|
| O modelo muda? | Não | Sim, os pesos são atualizados |
| Atualização de conhecimento | Ressincronizar os documentos | Retreinar |
| Citações das fontes | Natural | Não disponível |
| Custo principal | Embeddings, banco vetorial, prompts mais longos | Jobs de treinamento, armazenamento do modelo, hospedagem |
| Melhor para | Fatos que mudam, documentos privados | Estilo, formato, comportamento na tarefa |

## Como funciona na prática

A equipe de nuvem constrói o assistente de manuais de serviço com o Bedrock Knowledge Bases.

```text
Base de conhecimento: field-service-kb (mudança CHG-6120)

Fonte de dados     s3://svc-manuals-prod/ (manuais em PDF, boletins, fichas técnicas)
Arquivos de metadados  um por documento: product_model, doc_type, published_date
Análise            modelo de fundação para extrair tabelas das fichas técnicas
Fragmentação       hierárquica (seções pai com fragmentos filhos menores)
Embeddings         modelo de embeddings de texto, 1.024 dimensões
Banco vetorial     coleção vetorial do OpenSearch Serverless (criação rápida)
Sincronização      todo dia à noite, e sob demanda quando a engenharia publicar um boletim
Recuperação        busca híbrida, 6 melhores fragmentos, filtro product_model = seleção do usuário
Geração            FM com instrução: responder somente com as fontes, citar documento e página,
                   dizer "não encontrado nos manuais" se as fontes não contiverem a resposta
Acesso             função IAM para a aplicação; bucket do S3 privado; criptografia com KMS
```

### Uma solicitação de exemplo

```text
Pergunta: torque dos parafusos M12 da bomba P-400?
Filtro:   product_model = P-400
Recuperado: Manual de Serviço P-400 rev. 7, seção 5.3 (tabela 5-2)
            Boletim SB-2026-14 (substitui a tabela 5-2 para série >= 40000)
Resposta:   Para números de série abaixo de 40000, use o valor da tabela 5-2 do
            Manual de Serviço P-400 rev. 7. Para a série 40000 em diante, o boletim
            SB-2026-14 traz um valor atualizado. Qual é o número de série da bomba?
Fontes:     [manual rev. 7 p.88] [SB-2026-14 p.1]
```

O modelo encontrou tanto o manual quanto o boletim mais novo, e pediu o número de série em vez de adivinhar. Esse é o comportamento que o diretor queria.

### Escolhendo o banco vetorial

A equipe escolheu o OpenSearch Serverless porque a busca híbrida ajuda com códigos de peça como "M12", que os embeddings sozinhos podem não casar bem, e porque o Knowledge Bases pode criar o índice vetorial automaticamente. A equipe de confiabilidade quer depois perguntar "quais bombas compartilham este selo com o modelo que está falhando?". Para essa pergunta de relações, eles planejam uma segunda base de conhecimento no Neptune Analytics.

## Armadilhas comuns

- **Esperar que o RAG altere o modelo.** O RAG acrescenta contexto no momento da solicitação; os pesos do modelo continuam iguais.
- **Dimensões de embedding incompatíveis.** A dimensão do índice vetorial precisa coincidir com a do modelo de embeddings; caso contrário, a ingestão falha.
- **Fragmentos grandes ou pequenos demais.** Fragmentos enormes diluem a relevância e gastam tokens; fragmentos minúsculos perdem contexto. Teste a estratégia.
- **Não incluir a instrução de "não sei".** Sem ela, o modelo pode preencher lacunas com palpites quando a recuperação não encontra nada.
- **Esquecer o controle de acesso.** Uma base de conhecimento pode expor todos os documentos que indexou. Indexe apenas o que os usuários podem ver, ou filtre por metadados.

## Foco do exame

- Defina RAG e explique como ele fundamenta as respostas nos dados da empresa.
- Descreva o Amazon Bedrock Knowledge Bases e seus usos de negócio.
- Identifique os bancos vetoriais da AWS: OpenSearch Service, Aurora e RDS for PostgreSQL (pgvector), Neptune Analytics e outros que o Knowledge Bases suporta.
- Compare RAG com fine-tuning em atualidade, citações e custo.

## Resumo

- O RAG recupera trechos relevantes, adiciona-os ao prompt, e o modelo responde a partir deles.
- A ingestão analisa, fragmenta, gera embeddings e armazena os documentos; as consultas geram o embedding da pergunta e buscam por similaridade.
- O Bedrock Knowledge Bases gerencia o pipeline completo de RAG e retorna citações.
- OpenSearch, Aurora ou RDS com pgvector, Neptune Analytics e S3 Vectors podem armazenar embeddings.
- Use RAG para conhecimento que muda ou é privado; faça fine-tuning para comportamento.
