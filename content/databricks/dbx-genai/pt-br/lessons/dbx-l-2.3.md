---
id: dbx-l-2.3
exam: dbx-genai
lang: pt-br
title: "Escolher pacotes Python para extrair conteúdo de documentos por formato de origem"
summary: "['O formato decide o extrator porque formatos armazenam conteúdo de modos diferentes.', 'A extração deve preservar estrutura e metadados, e não apenas caracteres.', 'Páginas digitalizadas precisam de detecção explícita e tratamento de reconhecimento.', 'Normalize na borda para que etapas posteriores permaneçam agnósticas ao formato.', 'Metadados de extração por documento transformam falhas silenciosas em dados visíveis.']"
---
## Cenário

A ingestão recebe PDFs da engenharia, exportações HTML da central de ajuda e documentos de processador de texto dos donos de políticas. Um leitor único de texto simples deturpa tabelas nos PDFs e perde a estrutura de títulos no HTML, então fragmentos chegam sem a estrutura de que etapas posteriores precisam. O engenheiro deve escolher abordagens de extração por formato de origem e preservar títulos, listas e texto de tabelas em uma forma que o fragmentador possa respeitar.

## O que você precisa saber

### Combine o extrator com o formato de origem

Cada formato armazena conteúdo de modo diferente, então cada um precisa de um extrator que entenda suas convenções. Um extrator de PDF deve recuperar ordem de leitura, páginas e texto de tabelas de um formato orientado a layout. Um parser HTML deve respeitar tags de título, listas e links. Um leitor de processador de texto deve preservar estilos que marcam títulos e parágrafos. Usar um despejo genérico de texto para os três descarta exatamente a estrutura de que a etapa de fragmentação depende. Enunciados de exame apresentam a mistura de formatos deliberadamente a você. Quando um enunciado lista vários formatos e um comportamento quebrado de extração, a escolha correta mapeia um pacote Python ou parser adequado a cada formato, em vez de padronizar pelo denominador comum mais fraco.

### Preserve estrutura, e não apenas caracteres

O sucesso da extração não se mede por contagem de caracteres. Um PDF que entrega cada caractere mas embaralha uma tabela entre páginas falhou no pipeline, porque o fragmentador incorporará números sem seus significados de coluna. Estilos de título convertidos em marcadores estilo markdown ou mantidos como metadados permitem fragmentação estrutural posterior. A estrutura de listas importa para procedimentos, onde a ordem das etapas é conhecimento. Decida no momento da extração quais sinais estruturais manter, como níveis de título, números de página e limites de tabela, e represente-os no texto de saída ou em campos de metadados. Enunciados que descrevem títulos perdidos ou tabelas quebradas apontam para este requisito de preservação.

### Trate páginas digitalizadas e baseadas em imagem explicitamente

Alguns PDFs contêm páginas digitalizadas sem camada de texto embutida. Um extrator de texto retorna nada para essas páginas, o que parece um documento vazio, e não uma falha de extração, a menos que contagens de páginas sejam verificadas. O reconhecimento ótico de caracteres é a etapa adicional para páginas baseadas em imagem, com seu próprio perfil de erros que revisão posterior deve considerar. O hábito de desenho é registrar contagens de páginas e contagens de caracteres extraídos por documento, para vazios silenciosos se tornarem dados operacionais visíveis. Uma opção de exame que aplica um extrator de texto simples a páginas digitalizadas e espera sucesso testa se você nota a camada de texto ausente.

### Normalize saídas em uma única forma amigável ao fragmentador

Extratores diferentes podem alimentar um pipeline se suas saídas convergirem para uma representação comum. Uma convergência prática é texto com marcadores de título mais metadados por documento, como caminho da origem, formato, contagem de páginas e avisos de extração. A normalização pertence entre extração e fragmentação, para etapas posteriores nunca precisarem saber de qual formato um fragmento veio. Ela também cria um único lugar para medir a qualidade da extração, como documentos vazios, páginas ausentes e taxas de perda de títulos por formato. Quando um enunciado pergunta onde a lógica específica de formato deve viver, a resposta é nas bordas, em extração e normalização, e não espalhada no código de recuperação.

## Como funciona na prática

O exemplo roteia cada formato para um parser adequado e registra metadados de extração de cada documento. Os nomes de pacotes mostrados são as escolhas conhecidas que um notebook Databricks pode instalar para esses formatos.

```python
def extract(path):
    if path.endswith('.pdf'):
        from pypdf import PdfReader
        reader = PdfReader(path)
        pages = [(page.extract_text() or '') for page in reader.pages]
        return {'text': '\n'.join(pages), 'pages': len(pages)}
    if path.endswith('.html'):
        from bs4 import BeautifulSoup
        soup = BeautifulSoup(open(path, encoding='utf-8'), 'html.parser')
        return {'text': soup.get_text('\n'), 'pages': 0}
    if path.endswith('.docx'):
        import docx
        document = docx.Document(path)
        return {'text': '\n'.join(p.text for p in document.paragraphs), 'pages': 0}
    raise ValueError(f'unsupported format: {path}')
```

A estrutura de roteamento é a lição. O código específico de formato fica na borda, cada ramo retorna o mesmo formato de dicionário e metadados como contagem de páginas viajam com o texto. Um ramo PDF que retorna strings vazias para páginas digitalizadas produz uma contagem de páginas visível sem caracteres, que uma verificação operacional pode sinalizar para tratamento de reconhecimento. O ramo HTML neste exemplo simplificado achata tags de título, então uma versão de produção preservaria marcadores de título para o fragmentador estrutural da lição anterior. Apresente a tabela de roteamento em uma revisão de desenho e a questão do formato se resolve rápido. Uma falha de recuperação encontrada tarde nesta etapa raramente é falha de modelo. Inspecione o fragmento que chegou ao prompt, seu documento de origem e os metadados anexados antes de mudar qualquer configuração de modelo. Essa ordem importa porque um modelo perfeito não pode recuperar evidência nunca recuperada, e uma janela de contexto maior apenas esconde um parser quebrado por um tempo. Escreva no ticket a consulta com falha, o fragmento esperado e o fragmento realmente retornado, e o próximo experimento se desenha sozinho. A disciplina de atualidade merece um calendário, além de um pipeline. Fontes mudam em ritmos diferentes, e um corpus atualizado em bloco ensina operadores a ignorar a desatualização até os usuários perceberem. Escale verificações pela volatilidade da fonte, registre as últimas datas verificadas no registro de fontes e alerte quando uma fonte volátil passar de sua janela esperada de atualização. Fluxos de exclusão e correção precisam do mesmo ensaio que fluxos de ingestão, porque remover evidência com segurança é mais difícil do que adicioná-la. Uma equipe que ensaia retirada de documentos trimestralmente executará um takedown com calma. Uma equipe que nunca testou improvisará durante o incidente que mais importa. Verificações de qualidade da extração devem incluir uma checagem estrutural pontual, e não apenas contagens de caracteres. Amostre um documento por formato e verifique que títulos sobreviveram como títulos, listas mantêm sua ordem e tabelas mantêm linhas sob seus cabeçalhos na saída normalizada. Essas três propriedades são o que o fragmentador consome, então sua perda prevê dano de recuperação antes de qualquer consulta rotulada ser executada. Registre o resultado da checagem pontual por formato no registro de ingestão, porque uma regressão específica de formato após atualização de biblioteca de outro modo se apresenta como queda misteriosa de qualidade de recuperação semanas depois. Tabelas de roteamento por formato e amostras estruturais juntas tornam a extração uma etapa testável com seus próprios sinais de falha.

### Comparação

| Formato de origem | Preocupação da extração | Saída a preservar |
| --- | --- | --- |
| PDF com camada de texto | Ordem de leitura e tabelas | Texto da página mais contagem de páginas |
| Páginas digitalizadas de PDF | Sem texto embutido para extrair | Contagem de páginas com texto vazio sinalizado para reconhecimento |
| Exportações HTML | Tags de título e lista | Texto estruturado com marcadores de título |
| Arquivos de processador de texto | Títulos baseados em estilo | Texto de parágrafo com níveis de estilo mantidos |

Um leitor genérico para cada formato perde a estrutura de que fragmentação e recuperação dependem.

## Armadilhas comuns

- Usar um despejo de texto simples para PDFs e perder ordem de leitura e estrutura de tabelas.
- Ignorar páginas digitalizadas porque o extrator não retornou erro, apenas texto vazio.
- Achatar títulos HTML e depois culpar o fragmentador por fragmentos sem estrutura.
- Espalhar lógica específica de formato por etapas posteriores em vez de na borda.
- Pular metadados de extração por documento que exporiam falhas silenciosas.

## Foco do exame

- Mapeie cada formato de origem para um extrator ou parser Python adequado.
- Preserve títulos, listas, tabelas e informações de página por toda a extração.
- Detecte páginas digitalizadas sem camada de texto e roteie-as adequadamente.
- Normalize saídas de extratores em uma única forma para a etapa de fragmentação.

## Resumo

- O formato decide o extrator porque formatos armazenam conteúdo de modos diferentes.
- A extração deve preservar estrutura e metadados, e não apenas caracteres.
- Páginas digitalizadas precisam de detecção explícita e tratamento de reconhecimento.
- Normalize na borda para que etapas posteriores permaneçam agnósticas ao formato.
- Metadados de extração por documento transformam falhas silenciosas em dados visíveis.
